package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.EventRepository;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.SaveOutcome;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Statement;
import java.sql.Types;
import java.time.Instant;
import java.util.ArrayList;
import java.util.List;

/**
 * SQLite-backed event repository with first-wins dedupe by {@code (tenantId, sourceType, sensorId,
 * vendorEventId)} (ADR-0009 section 4): the same vendor event id under different tenants is stored
 * separately per tenant, so tenants never dedupe against (or leak through) each other.
 *
 * <p>This is a stub-grade single-connection implementation: every public method is {@code
 * synchronized} because the one JDBC connection it holds is not safe for concurrent use. It does
 * not coordinate concurrent instances or processes beyond SQLite locking ({@code busy_timeout}).
 *
 * <p>Every {@link SQLException} raised by the underlying connection (and any I/O failure creating
 * the parent directory in the constructor) is wrapped in an {@link IllegalStateException} with the
 * cause attached, so callers of {@link EventRepository} only see unchecked exceptions.
 */
public final class SqliteEventRepository implements EventRepository, AutoCloseable {

  private static final String EVENT_COLUMNS =
      "tenant_id, source_type, sensor_id, vendor_event_id, schema_version, event_id, disposition,"
          + " event_time_observed, event_time_ingested, flow_id, asset_ref, rule_id, rule_version,"
          + " vendor_severity_raw, src_ip, dst_ip, src_port, dst_port, protocol, indicator_ref";

  private static final String CREATE_TABLE_SQL =
      "CREATE TABLE IF NOT EXISTS events("
          + "seq INTEGER PRIMARY KEY AUTOINCREMENT, "
          + "tenant_id TEXT NOT NULL, "
          + "source_type TEXT, "
          + "sensor_id TEXT, "
          + "vendor_event_id TEXT NOT NULL, "
          + "schema_version TEXT, "
          + "event_id TEXT, "
          + "disposition TEXT, "
          + "event_time_observed TEXT, "
          + "event_time_ingested TEXT, "
          + "flow_id TEXT, "
          + "asset_ref TEXT, "
          + "rule_id TEXT, "
          + "rule_version TEXT, "
          + "vendor_severity_raw TEXT, "
          + "src_ip TEXT, "
          + "dst_ip TEXT, "
          + "src_port INTEGER, "
          + "dst_port INTEGER, "
          + "protocol TEXT, "
          + "indicator_ref TEXT, "
          + "UNIQUE(tenant_id, source_type, sensor_id, vendor_event_id))";

  private static final String INSERT_SQL =
      "INSERT INTO events (tenant_id, source_type, sensor_id, vendor_event_id, schema_version,"
          + " event_id, disposition, event_time_observed, event_time_ingested, flow_id, asset_ref,"
          + " rule_id, rule_version, vendor_severity_raw, src_ip, dst_ip, src_port, dst_port,"
          + " protocol, indicator_ref)"
          + " VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"
          + " ON CONFLICT(tenant_id, source_type, sensor_id, vendor_event_id) DO NOTHING";

  // IS (not =) for source_type/sensor_id: null-safe equality, so a null component still
  // matches the row stored under the same null component (see EventRepository contract).
  private static final String SELECT_BY_KEY_SQL =
      "SELECT "
          + EVENT_COLUMNS
          + " FROM events WHERE tenant_id = ? AND source_type IS ? AND sensor_id IS ?"
          + " AND vendor_event_id = ? ORDER BY seq ASC LIMIT 1";

  private static final String SELECT_BY_TENANT_SQL =
      "SELECT " + EVENT_COLUMNS + " FROM events WHERE tenant_id = ? ORDER BY seq ASC";

  private static final String COUNT_BY_TENANT_SQL =
      "SELECT COUNT(*) FROM events WHERE tenant_id = ?";

  private static final String COUNT_SQL = "SELECT COUNT(*) FROM events";

  private final Connection connection;
  private boolean closed;

  /**
   * Opens (creating if needed) the SQLite database at {@code dbFile} and ensures the {@code events}
   * table exists.
   *
   * @throws IllegalArgumentException if {@code dbFile} is null
   * @throws IllegalStateException if the database cannot be opened or initialized
   */
  public SqliteEventRepository(Path dbFile) {
    if (dbFile == null) {
      throw new IllegalArgumentException("dbFile must not be null");
    }
    Path parent = dbFile.getParent();
    if (parent != null) {
      try {
        Files.createDirectories(parent);
      } catch (IOException e) {
        throw new IllegalStateException(
            "Failed to create parent directory for SQLite event database: " + dbFile, e);
      }
    }
    Connection opened = null;
    try {
      opened = DriverManager.getConnection("jdbc:sqlite:" + dbFile.toAbsolutePath());
      try (Statement statement = opened.createStatement()) {
        statement.execute("PRAGMA journal_mode=WAL");
        statement.execute("PRAGMA busy_timeout=5000");
        statement.execute("PRAGMA synchronous=FULL");
        statement.execute(CREATE_TABLE_SQL);
      }
    } catch (SQLException e) {
      if (opened != null) {
        try {
          opened.close();
        } catch (SQLException closeException) {
          e.addSuppressed(closeException);
        }
      }
      throw new IllegalStateException("Failed to open SQLite event database: " + dbFile, e);
    }
    this.connection = opened;
  }

  /**
   * Saves {@code event}, or reports the previously stored event for the same dedupe key.
   *
   * <p>Validation and messages mirror {@code InMemoryEventRepository} exactly; see {@link
   * EventRepository#save} for the full contract.
   */
  @Override
  public synchronized SaveOutcome save(NormalizedEvent event) {
    if (event == null) {
      throw new IllegalArgumentException("event must not be null");
    }
    if (event.tenantId() == null || event.tenantId().isBlank()) {
      throw new IllegalArgumentException(
          "tenantId is required for tenant-scoped storage; unscoped events belong in quarantine");
    }
    if (event.vendorEventId() == null || event.vendorEventId().isBlank()) {
      throw new IllegalArgumentException(
          "vendorEventId is required for dedupe; malformed events belong in quarantine");
    }
    try {
      // SQLite UNIQUE treats NULLs as distinct, so ON CONFLICT alone would never fire for a
      // null sourceType/sensorId; pre-check with IS-based equality to keep first-wins there.
      if (event.sourceType() == null || event.sensorId() == null) {
        NormalizedEvent existing = selectByKey(event);
        if (existing != null) {
          return new SaveOutcome(existing, false);
        }
      }
      int updated;
      try (PreparedStatement statement = connection.prepareStatement(INSERT_SQL)) {
        bindEvent(statement, event);
        updated = statement.executeUpdate();
      }
      if (updated == 1) {
        return new SaveOutcome(event, true);
      }
      NormalizedEvent existing = selectByKey(event);
      if (existing == null) {
        throw new IllegalStateException(
            "Insert reported a duplicate key but no existing event was found for tenantId="
                + event.tenantId()
                + ", vendorEventId="
                + event.vendorEventId());
      }
      return new SaveOutcome(existing, false);
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to save event to SQLite event database", e);
    }
  }

  /**
   * Returns the events stored for {@code tenantId}, in insertion order, as a defensive copy.
   *
   * <p>A null/blank tenant matches nothing (fail-closed: {@link #save} stores no unscoped event),
   * so this returns an empty list rather than leaking another tenant's events.
   */
  @Override
  public synchronized List<NormalizedEvent> findByTenant(String tenantId) {
    if (tenantId == null || tenantId.isBlank()) {
      return List.of();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_BY_TENANT_SQL)) {
      statement.setString(1, tenantId);
      List<NormalizedEvent> matches = new ArrayList<>();
      try (ResultSet resultSet = statement.executeQuery()) {
        while (resultSet.next()) {
          matches.add(mapRow(resultSet));
        }
      }
      return matches;
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to query events from SQLite event database", e);
    }
  }

  /** Returns how many events are stored for {@code tenantId} (0 for a null/blank tenant). */
  @Override
  public synchronized int countByTenant(String tenantId) {
    if (tenantId == null || tenantId.isBlank()) {
      return 0;
    }
    try {
      return queryCount(COUNT_BY_TENANT_SQL, tenantId);
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to count events in SQLite event database", e);
    }
  }

  /** Returns the total number of stored events across all tenants. Diagnostics only. */
  @Override
  public synchronized int count() {
    try {
      return queryCount(COUNT_SQL, null);
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to count events in SQLite event database", e);
    }
  }

  /** Closes the underlying connection. Idempotent: subsequent calls are no-ops. */
  @Override
  public synchronized void close() {
    if (closed) {
      return;
    }
    closed = true;
    try {
      connection.close();
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to close SQLite event database connection", e);
    }
  }

  private NormalizedEvent selectByKey(NormalizedEvent event) throws SQLException {
    try (PreparedStatement statement = connection.prepareStatement(SELECT_BY_KEY_SQL)) {
      statement.setString(1, event.tenantId());
      statement.setString(2, event.sourceType());
      statement.setString(3, event.sensorId());
      statement.setString(4, event.vendorEventId());
      try (ResultSet resultSet = statement.executeQuery()) {
        return resultSet.next() ? mapRow(resultSet) : null;
      }
    }
  }

  private int queryCount(String sql, String tenantId) throws SQLException {
    try (PreparedStatement statement = connection.prepareStatement(sql)) {
      if (tenantId != null) {
        statement.setString(1, tenantId);
      }
      try (ResultSet resultSet = statement.executeQuery()) {
        return resultSet.next() ? resultSet.getInt(1) : 0;
      }
    }
  }

  private static void bindEvent(PreparedStatement statement, NormalizedEvent event)
      throws SQLException {
    statement.setString(1, event.tenantId());
    statement.setString(2, event.sourceType());
    statement.setString(3, event.sensorId());
    statement.setString(4, event.vendorEventId());
    statement.setString(5, event.schemaVersion());
    statement.setString(6, event.eventId());
    statement.setString(7, event.disposition() == null ? null : event.disposition().name());
    setInstant(statement, 8, event.eventTimeObserved());
    setInstant(statement, 9, event.eventTimeIngested());
    statement.setString(10, event.flowId());
    statement.setString(11, event.assetRef());
    statement.setString(12, event.ruleId());
    statement.setString(13, event.ruleVersion());
    statement.setString(14, event.vendorSeverityRaw());
    statement.setString(15, event.srcIp());
    statement.setString(16, event.dstIp());
    setPort(statement, 17, event.srcPort());
    setPort(statement, 18, event.dstPort());
    statement.setString(19, event.protocol());
    statement.setString(20, event.indicatorRef());
  }

  private static void setInstant(PreparedStatement statement, int index, Instant instant)
      throws SQLException {
    statement.setString(index, instant == null ? null : instant.toString());
  }

  private static void setPort(PreparedStatement statement, int index, Integer port)
      throws SQLException {
    if (port == null) {
      statement.setNull(index, Types.INTEGER);
    } else {
      statement.setInt(index, port);
    }
  }

  private static NormalizedEvent mapRow(ResultSet resultSet) throws SQLException {
    String schemaVersion = resultSet.getString("schema_version");
    String sourceType = resultSet.getString("source_type");
    String sensorId = resultSet.getString("sensor_id");
    String vendorEventId = resultSet.getString("vendor_event_id");
    String dispositionText = resultSet.getString("disposition");
    Disposition disposition = dispositionText == null ? null : Disposition.valueOf(dispositionText);
    String eventId = resultSet.getString("event_id");
    Instant eventTimeObserved = parseInstant(resultSet.getString("event_time_observed"));
    Instant eventTimeIngested = parseInstant(resultSet.getString("event_time_ingested"));
    String flowId = resultSet.getString("flow_id");
    String assetRef = resultSet.getString("asset_ref");
    String ruleId = resultSet.getString("rule_id");
    String ruleVersion = resultSet.getString("rule_version");
    String vendorSeverityRaw = resultSet.getString("vendor_severity_raw");
    String srcIp = resultSet.getString("src_ip");
    String dstIp = resultSet.getString("dst_ip");
    int srcPortValue = resultSet.getInt("src_port");
    Integer srcPort = resultSet.wasNull() ? null : srcPortValue;
    int dstPortValue = resultSet.getInt("dst_port");
    Integer dstPort = resultSet.wasNull() ? null : dstPortValue;
    String protocol = resultSet.getString("protocol");
    String indicatorRef = resultSet.getString("indicator_ref");
    String tenantId = resultSet.getString("tenant_id");
    return new NormalizedEvent(
        schemaVersion,
        sourceType,
        sensorId,
        vendorEventId,
        disposition,
        eventId,
        eventTimeObserved,
        eventTimeIngested,
        flowId,
        assetRef,
        ruleId,
        ruleVersion,
        vendorSeverityRaw,
        srcIp,
        dstIp,
        srcPort,
        dstPort,
        protocol,
        indicatorRef,
        tenantId);
  }

  private static Instant parseInstant(String text) {
    return text == null ? null : Instant.parse(text);
  }
}
