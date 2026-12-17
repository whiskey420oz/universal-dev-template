package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.domain.IncidentRecord;
import com.freshstartaegis.core.domain.IncidentState;
import com.freshstartaegis.core.domain.IncidentStore;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Statement;
import java.time.Instant;
import java.util.ArrayList;
import java.util.List;
import java.util.Optional;

/**
 * SQLite-backed incident store: incident records survive a restart, so a created incident (with its
 * state, assignee and constituent events) stays intact across process restarts.
 *
 * <p>The {@code incidents} table keys records by {@code incident_id} alone, regardless of tenant:
 * this mirrors the service's current global keying exactly (see the keying-gap note on {@link
 * IncidentStore}). {@code tenant_id} is a plain column, indexed for the per-tenant listing, and is
 * not part of the primary key. Rows are listed in {@code rowid} order, which gives the insertion
 * order the {@link IncidentStore} port promises: an upsert that replaces an existing row keeps its
 * rowid (and therefore its position).
 *
 * <p>{@code constituentEventIds} and {@code reasons} live in the child tables {@code
 * incident_constituents} and {@code incident_reasons}, keyed by {@code (incident_id, position)}: a
 * save deletes the incident's child rows and reinserts them in position order, so a replacement
 * never leaves stale rows behind. Child tables (rather than a comma-joined column) are required for
 * a lossless round-trip: nothing in {@code IncidentService} or {@code NormalizedEvent} forbids a
 * comma in an event id, so joining would corrupt such ids and could not represent an empty list
 * unambiguously.
 *
 * <p>This is a stub-grade single-connection implementation: every public method is {@code
 * synchronized} because the one JDBC connection it holds is not safe for concurrent use. It does
 * not coordinate concurrent instances or processes beyond SQLite locking ({@code busy_timeout}). A
 * {@link #save} runs its row upsert plus both child-table replacements in one transaction, so an
 * incident row and its constituents/reasons are never left half-written.
 *
 * <p>Every {@link SQLException} raised by the underlying connection (and any I/O failure creating
 * the parent directory in the constructor) is wrapped in an {@link IllegalStateException} with the
 * cause attached, so callers of {@link IncidentStore} only see unchecked exceptions.
 */
public final class SqliteIncidentStore implements IncidentStore, AutoCloseable {

  private static final String INCIDENT_COLUMNS =
      "incident_id, tenant_id, group_key, state, assignee, created_at, updated_at";

  private static final String CREATE_TABLE_SQL =
      "CREATE TABLE IF NOT EXISTS incidents("
          + "incident_id TEXT PRIMARY KEY, "
          + "tenant_id TEXT, "
          + "group_key TEXT, "
          + "state TEXT, "
          + "assignee TEXT, "
          + "created_at TEXT, "
          + "updated_at TEXT)";

  private static final String CREATE_TENANT_INDEX_SQL =
      "CREATE INDEX IF NOT EXISTS idx_incidents_tenant_id ON incidents(tenant_id)";

  private static final String CREATE_CONSTITUENTS_TABLE_SQL =
      "CREATE TABLE IF NOT EXISTS incident_constituents("
          + "incident_id TEXT, "
          + "position INTEGER, "
          + "event_id TEXT, "
          + "PRIMARY KEY(incident_id, position))";

  private static final String CREATE_REASONS_TABLE_SQL =
      "CREATE TABLE IF NOT EXISTS incident_reasons("
          + "incident_id TEXT, "
          + "position INTEGER, "
          + "reason TEXT, "
          + "PRIMARY KEY(incident_id, position))";

  private static final String SAVE_SQL =
      "INSERT INTO incidents ("
          + INCIDENT_COLUMNS
          + ") VALUES (?, ?, ?, ?, ?, ?, ?) "
          + "ON CONFLICT(incident_id) DO UPDATE SET "
          + "tenant_id = excluded.tenant_id, "
          + "group_key = excluded.group_key, "
          + "state = excluded.state, "
          + "assignee = excluded.assignee, "
          + "created_at = excluded.created_at, "
          + "updated_at = excluded.updated_at";

  private static final String SELECT_SQL =
      "SELECT " + INCIDENT_COLUMNS + " FROM incidents WHERE incident_id = ?";

  private static final String SELECT_BY_TENANT_SQL =
      "SELECT " + INCIDENT_COLUMNS + " FROM incidents WHERE tenant_id = ? ORDER BY rowid ASC";

  private static final String COUNT_SQL = "SELECT COUNT(*) FROM incidents";

  private static final String DELETE_CONSTITUENTS_SQL =
      "DELETE FROM incident_constituents WHERE incident_id = ?";

  private static final String INSERT_CONSTITUENT_SQL =
      "INSERT INTO incident_constituents (incident_id, position, event_id) VALUES (?, ?, ?)";

  private static final String SELECT_CONSTITUENTS_SQL =
      "SELECT event_id FROM incident_constituents WHERE incident_id = ? ORDER BY position ASC";

  private static final String DELETE_REASONS_SQL =
      "DELETE FROM incident_reasons WHERE incident_id = ?";

  private static final String INSERT_REASON_SQL =
      "INSERT INTO incident_reasons (incident_id, position, reason) VALUES (?, ?, ?)";

  private static final String SELECT_REASONS_SQL =
      "SELECT reason FROM incident_reasons WHERE incident_id = ? ORDER BY position ASC";

  private final Connection connection;
  private boolean closed;

  /**
   * Opens (creating if needed) the SQLite database at {@code dbFile} and ensures the {@code
   * incidents}, {@code incident_constituents} and {@code incident_reasons} tables and the tenant
   * index exist.
   *
   * @throws IllegalArgumentException if {@code dbFile} is null
   * @throws IllegalStateException if the database cannot be opened or initialized
   */
  public SqliteIncidentStore(Path dbFile) {
    if (dbFile == null) {
      throw new IllegalArgumentException("dbFile must not be null");
    }
    Path parent = dbFile.getParent();
    if (parent != null) {
      try {
        Files.createDirectories(parent);
      } catch (IOException e) {
        throw new IllegalStateException(
            "Failed to create parent directory for SQLite incident database: " + dbFile, e);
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
        statement.execute(CREATE_TENANT_INDEX_SQL);
        statement.execute(CREATE_CONSTITUENTS_TABLE_SQL);
        statement.execute(CREATE_REASONS_TABLE_SQL);
      }
    } catch (SQLException e) {
      if (opened != null) {
        try {
          opened.close();
        } catch (SQLException closeException) {
          e.addSuppressed(closeException);
        }
      }
      throw new IllegalStateException("Failed to open SQLite incident database: " + dbFile, e);
    }
    this.connection = opened;
  }

  /** Returns the record stored under {@code incidentId}, if one is stored. */
  @Override
  public synchronized Optional<IncidentRecord> findByIncidentId(String incidentId) {
    if (isBlank(incidentId)) {
      return Optional.empty();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_SQL)) {
      statement.setString(1, incidentId);
      IncidentRecord mainRow;
      try (ResultSet resultSet = statement.executeQuery()) {
        if (!resultSet.next()) {
          return Optional.empty();
        }
        mainRow = mapIncident(resultSet);
      }
      return Optional.of(withConstituentsAndReasons(mainRow));
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to query incident from SQLite incident database", e);
    }
  }

  /**
   * Stores {@code record} under its incident id, replacing any record already stored under that
   * incident id in place, and returns it. The incident's constituent and reason rows are deleted
   * and reinserted (in list order) in the same transaction, so a replacement stores exactly the new
   * lists and retains no stale rows.
   *
   * @throws IllegalArgumentException if {@code record} is null or its {@code incidentId} is null or
   *     blank
   */
  @Override
  public synchronized IncidentRecord save(IncidentRecord record) {
    requireSaveable(record);
    SQLException failure = null;
    try {
      connection.setAutoCommit(false);
      saveIncidentRow(record);
      replaceConstituents(record);
      replaceReasons(record);
      connection.commit();
    } catch (SQLException e) {
      failure = e;
      try {
        connection.rollback();
      } catch (SQLException rollbackException) {
        e.addSuppressed(rollbackException);
      }
    } finally {
      try {
        connection.setAutoCommit(true);
      } catch (SQLException e) {
        if (failure == null) {
          failure = e;
        } else {
          failure.addSuppressed(e);
        }
      }
    }
    if (failure != null) {
      throw new IllegalStateException(
          "Failed to save incident into SQLite incident database", failure);
    }
    return record;
  }

  /** Returns all records belonging to {@code tenantId} in insertion order, as a defensive copy. */
  @Override
  public synchronized List<IncidentRecord> findByTenant(String tenantId) {
    if (isBlank(tenantId)) {
      return new ArrayList<>();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_BY_TENANT_SQL)) {
      statement.setString(1, tenantId);
      List<IncidentRecord> mainRows = new ArrayList<>();
      try (ResultSet resultSet = statement.executeQuery()) {
        while (resultSet.next()) {
          mainRows.add(mapIncident(resultSet));
        }
      }
      List<IncidentRecord> incidents = new ArrayList<>();
      for (IncidentRecord mainRow : mainRows) {
        incidents.add(withConstituentsAndReasons(mainRow));
      }
      return incidents;
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to query incidents by tenant from SQLite incident database", e);
    }
  }

  /** Returns the total number of stored records across all tenants. */
  @Override
  public synchronized int countAll() {
    try (PreparedStatement statement = connection.prepareStatement(COUNT_SQL);
        ResultSet resultSet = statement.executeQuery()) {
      return resultSet.next() ? resultSet.getInt(1) : 0;
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to count incidents in SQLite incident database", e);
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
      throw new IllegalStateException("Failed to close SQLite incident database connection", e);
    }
  }

  private void saveIncidentRow(IncidentRecord record) throws SQLException {
    try (PreparedStatement statement = connection.prepareStatement(SAVE_SQL)) {
      statement.setString(1, record.incidentId());
      statement.setString(2, record.tenantId());
      statement.setString(3, record.groupKey());
      statement.setString(4, record.state() == null ? null : record.state().name());
      statement.setString(5, record.assignee());
      setInstant(statement, 6, record.createdAt());
      setInstant(statement, 7, record.updatedAt());
      statement.executeUpdate();
    }
  }

  private void replaceConstituents(IncidentRecord record) throws SQLException {
    try (PreparedStatement delete = connection.prepareStatement(DELETE_CONSTITUENTS_SQL);
        PreparedStatement insert = connection.prepareStatement(INSERT_CONSTITUENT_SQL)) {
      delete.setString(1, record.incidentId());
      delete.executeUpdate();
      int position = 0;
      for (String eventId : record.constituentEventIds()) {
        insert.setString(1, record.incidentId());
        insert.setInt(2, position++);
        insert.setString(3, eventId);
        insert.executeUpdate();
      }
    }
  }

  private void replaceReasons(IncidentRecord record) throws SQLException {
    try (PreparedStatement delete = connection.prepareStatement(DELETE_REASONS_SQL);
        PreparedStatement insert = connection.prepareStatement(INSERT_REASON_SQL)) {
      delete.setString(1, record.incidentId());
      delete.executeUpdate();
      int position = 0;
      for (String reason : record.reasons()) {
        insert.setString(1, record.incidentId());
        insert.setInt(2, position++);
        insert.setString(3, reason);
        insert.executeUpdate();
      }
    }
  }

  private IncidentRecord withConstituentsAndReasons(IncidentRecord mainRow) throws SQLException {
    return new IncidentRecord(
        mainRow.incidentId(),
        mainRow.tenantId(),
        mainRow.groupKey(),
        loadConstituentEventIds(mainRow.incidentId()),
        loadReasons(mainRow.incidentId()),
        mainRow.state(),
        mainRow.assignee(),
        mainRow.createdAt(),
        mainRow.updatedAt());
  }

  private List<String> loadConstituentEventIds(String incidentId) throws SQLException {
    List<String> eventIds = new ArrayList<>();
    try (PreparedStatement statement = connection.prepareStatement(SELECT_CONSTITUENTS_SQL)) {
      statement.setString(1, incidentId);
      try (ResultSet resultSet = statement.executeQuery()) {
        while (resultSet.next()) {
          eventIds.add(resultSet.getString("event_id"));
        }
      }
    }
    return eventIds;
  }

  private List<String> loadReasons(String incidentId) throws SQLException {
    List<String> reasons = new ArrayList<>();
    try (PreparedStatement statement = connection.prepareStatement(SELECT_REASONS_SQL)) {
      statement.setString(1, incidentId);
      try (ResultSet resultSet = statement.executeQuery()) {
        while (resultSet.next()) {
          reasons.add(resultSet.getString("reason"));
        }
      }
    }
    return reasons;
  }

  private static void requireSaveable(IncidentRecord record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    requireNonBlank(record.incidentId(), "incidentId");
  }

  private static void requireNonBlank(String value, String fieldName) {
    if (isBlank(value)) {
      throw new IllegalArgumentException(fieldName + " must not be null or blank");
    }
  }

  private static boolean isBlank(String value) {
    return value == null || value.isBlank();
  }

  private static void setInstant(PreparedStatement statement, int index, Instant instant)
      throws SQLException {
    statement.setString(index, instant == null ? null : instant.toString());
  }

  // Constituent/reason lists are loaded separately (see withConstituentsAndReasons): the
  // placeholder empty lists here are replaced before the record leaves this store.
  private static IncidentRecord mapIncident(ResultSet resultSet) throws SQLException {
    String incidentId = resultSet.getString("incident_id");
    String tenantId = resultSet.getString("tenant_id");
    String groupKey = resultSet.getString("group_key");
    String stateText = resultSet.getString("state");
    IncidentState state = stateText == null ? null : IncidentState.valueOf(stateText);
    String assignee = resultSet.getString("assignee");
    Instant createdAt = parseInstant(resultSet.getString("created_at"));
    Instant updatedAt = parseInstant(resultSet.getString("updated_at"));
    return new IncidentRecord(
        incidentId,
        tenantId,
        groupKey,
        List.of(),
        List.of(),
        state,
        assignee,
        createdAt,
        updatedAt);
  }

  private static Instant parseInstant(String text) {
    return text == null ? null : Instant.parse(text);
  }
}
