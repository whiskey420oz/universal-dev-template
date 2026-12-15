package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.domain.EnrolmentRecord;
import com.freshstartaegis.core.domain.EnrolmentState;
import com.freshstartaegis.core.domain.EnrolmentStore;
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
 * SQLite-backed enrolment store: enrolment records survive a restart, so a discovered endpoint
 * stays discovered (and an ACTIVE endpoint stays ACTIVE) across process restarts.
 *
 * <p>The {@code enrolments} table keys records by {@code endpoint_id} alone, regardless of tenant:
 * this mirrors the service's current global keying exactly (see the keying-gap note on {@link
 * EnrolmentStore}). {@code tenant_id} is a plain column, indexed for the per-tenant listing, and is
 * not part of the primary key. Rows are listed in {@code rowid} order, which gives the insertion
 * order the {@link EnrolmentStore} port promises: an upsert that replaces an existing row keeps its
 * rowid (and therefore its position).
 *
 * <p>This is a stub-grade single-connection implementation: every public method is {@code
 * synchronized} because the one JDBC connection it holds is not safe for concurrent use. It does
 * not coordinate concurrent instances or processes beyond SQLite locking ({@code busy_timeout}).
 *
 * <p>Every {@link SQLException} raised by the underlying connection (and any I/O failure creating
 * the parent directory in the constructor) is wrapped in an {@link IllegalStateException} with the
 * cause attached, so callers of {@link EnrolmentStore} only see unchecked exceptions.
 */
public final class SqliteEnrolmentStore implements EnrolmentStore, AutoCloseable {

  private static final String ENROLMENT_COLUMNS =
      "endpoint_id, agent_name, state, last_seen_at, credential_ref, tenant_id";

  private static final String CREATE_TABLE_SQL =
      "CREATE TABLE IF NOT EXISTS enrolments("
          + "endpoint_id TEXT PRIMARY KEY, "
          + "agent_name TEXT, "
          + "state TEXT, "
          + "last_seen_at TEXT, "
          + "credential_ref TEXT, "
          + "tenant_id TEXT)";

  private static final String CREATE_TENANT_INDEX_SQL =
      "CREATE INDEX IF NOT EXISTS idx_enrolments_tenant_id ON enrolments(tenant_id)";

  private static final String SAVE_SQL =
      "INSERT INTO enrolments ("
          + ENROLMENT_COLUMNS
          + ") VALUES (?, ?, ?, ?, ?, ?) "
          + "ON CONFLICT(endpoint_id) DO UPDATE SET "
          + "agent_name = excluded.agent_name, "
          + "state = excluded.state, "
          + "last_seen_at = excluded.last_seen_at, "
          + "credential_ref = excluded.credential_ref, "
          + "tenant_id = excluded.tenant_id";

  private static final String SELECT_SQL =
      "SELECT " + ENROLMENT_COLUMNS + " FROM enrolments WHERE endpoint_id = ?";

  private static final String SELECT_BY_TENANT_SQL =
      "SELECT " + ENROLMENT_COLUMNS + " FROM enrolments WHERE tenant_id = ? ORDER BY rowid ASC";

  private static final String SELECT_ALL_SQL =
      "SELECT " + ENROLMENT_COLUMNS + " FROM enrolments ORDER BY rowid ASC";

  private final Connection connection;
  private boolean closed;

  /**
   * Opens (creating if needed) the SQLite database at {@code dbFile} and ensures the {@code
   * enrolments} table and its tenant index exist.
   *
   * @throws IllegalArgumentException if {@code dbFile} is null
   * @throws IllegalStateException if the database cannot be opened or initialized
   */
  public SqliteEnrolmentStore(Path dbFile) {
    if (dbFile == null) {
      throw new IllegalArgumentException("dbFile must not be null");
    }
    Path parent = dbFile.getParent();
    if (parent != null) {
      try {
        Files.createDirectories(parent);
      } catch (IOException e) {
        throw new IllegalStateException(
            "Failed to create parent directory for SQLite enrolment database: " + dbFile, e);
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
      }
    } catch (SQLException e) {
      if (opened != null) {
        try {
          opened.close();
        } catch (SQLException closeException) {
          e.addSuppressed(closeException);
        }
      }
      throw new IllegalStateException("Failed to open SQLite enrolment database: " + dbFile, e);
    }
    this.connection = opened;
  }

  /** Returns the record stored under {@code endpointId}, if one is stored. */
  @Override
  public synchronized Optional<EnrolmentRecord> findByEndpointId(String endpointId) {
    if (isBlank(endpointId)) {
      return Optional.empty();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_SQL)) {
      statement.setString(1, endpointId);
      try (ResultSet resultSet = statement.executeQuery()) {
        return resultSet.next() ? Optional.of(mapEnrolment(resultSet)) : Optional.empty();
      }
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to query enrolment from SQLite enrolment database", e);
    }
  }

  /**
   * Stores {@code record} under its endpoint id, replacing any record already stored under that
   * endpoint id in place, and returns it.
   *
   * @throws IllegalArgumentException if {@code record} is null or its {@code endpointId} is null or
   *     blank
   */
  @Override
  public synchronized EnrolmentRecord save(EnrolmentRecord record) {
    requireSaveable(record);
    try (PreparedStatement statement = connection.prepareStatement(SAVE_SQL)) {
      statement.setString(1, record.endpointId());
      statement.setString(2, record.agentName());
      statement.setString(3, record.state() == null ? null : record.state().name());
      setInstant(statement, 4, record.lastSeenAt());
      statement.setString(5, record.credentialRef());
      statement.setString(6, record.tenantId());
      statement.executeUpdate();
      return record;
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to save enrolment into SQLite enrolment database", e);
    }
  }

  /** Returns all records belonging to {@code tenantId} in insertion order, as a defensive copy. */
  @Override
  public synchronized List<EnrolmentRecord> findByTenant(String tenantId) {
    if (isBlank(tenantId)) {
      return new ArrayList<>();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_BY_TENANT_SQL)) {
      statement.setString(1, tenantId);
      List<EnrolmentRecord> enrolments = new ArrayList<>();
      try (ResultSet resultSet = statement.executeQuery()) {
        while (resultSet.next()) {
          enrolments.add(mapEnrolment(resultSet));
        }
      }
      return enrolments;
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to query enrolments by tenant from SQLite enrolment database", e);
    }
  }

  /** Returns a copy of all stored records in insertion order. */
  @Override
  public synchronized List<EnrolmentRecord> findAll() {
    try (PreparedStatement statement = connection.prepareStatement(SELECT_ALL_SQL)) {
      List<EnrolmentRecord> enrolments = new ArrayList<>();
      try (ResultSet resultSet = statement.executeQuery()) {
        while (resultSet.next()) {
          enrolments.add(mapEnrolment(resultSet));
        }
      }
      return enrolments;
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to query enrolments from SQLite enrolment database", e);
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
      throw new IllegalStateException("Failed to close SQLite enrolment database connection", e);
    }
  }

  private static void requireSaveable(EnrolmentRecord record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    requireNonBlank(record.endpointId(), "endpointId");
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

  private static EnrolmentRecord mapEnrolment(ResultSet resultSet) throws SQLException {
    String endpointId = resultSet.getString("endpoint_id");
    String agentName = resultSet.getString("agent_name");
    String stateText = resultSet.getString("state");
    EnrolmentState state = stateText == null ? null : EnrolmentState.valueOf(stateText);
    Instant lastSeenAt = parseInstant(resultSet.getString("last_seen_at"));
    String credentialRef = resultSet.getString("credential_ref");
    String tenantId = resultSet.getString("tenant_id");
    return new EnrolmentRecord(endpointId, agentName, state, lastSeenAt, credentialRef, tenantId);
  }

  private static Instant parseInstant(String text) {
    return text == null ? null : Instant.parse(text);
  }
}
