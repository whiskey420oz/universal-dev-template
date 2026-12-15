package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.domain.OutboxRecord;
import com.freshstartaegis.core.domain.OutboxState;
import com.freshstartaegis.core.domain.OutboxStore;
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
 * SQLite-backed outbox store: queued records survive a restart, so a {@code (tenantId, eventId)}
 * pair is deduped and a {@code QUEUED} record remains flushable across process restarts.
 *
 * <p>The {@code outbox} table keys records by {@code message_id} (unique) with a {@code UNIQUE}
 * constraint on {@code (tenant_id, event_id)}, and orders rows by the autoincrement {@code seq}
 * column, which gives the insertion order the {@link OutboxStore} port promises ({@code seq} is the
 * rowid alias: an {@code INTEGER PRIMARY KEY AUTOINCREMENT} column alongside the unique {@code
 * message_id} text column).
 *
 * <p>This is a stub-grade single-connection implementation: every public method is {@code
 * synchronized} because the one JDBC connection it holds is not safe for concurrent use. It does
 * not coordinate concurrent instances or processes beyond SQLite locking ({@code busy_timeout}).
 *
 * <p>Every {@link SQLException} raised by the underlying connection (and any I/O failure creating
 * the parent directory in the constructor) is wrapped in an {@link IllegalStateException} with the
 * cause attached, so callers of {@link OutboxStore} only see unchecked exceptions — except {@link
 * #update} of an unknown message id, which raises {@link IllegalArgumentException} as the port
 * contract requires. A duplicate {@code (tenantId, eventId)} insert therefore surfaces as an {@link
 * IllegalStateException} caused by the SQLite UNIQUE-constraint {@link SQLException}.
 */
public final class SqliteOutboxStore implements OutboxStore, AutoCloseable {

  private static final String OUTBOX_COLUMNS =
      "message_id, tenant_id, event_id, payload_json, state, attempts, last_error, enqueued_at,"
          + " updated_at";

  private static final String CREATE_TABLE_SQL =
      "CREATE TABLE IF NOT EXISTS outbox("
          + "seq INTEGER PRIMARY KEY AUTOINCREMENT, "
          + "message_id TEXT NOT NULL UNIQUE, "
          + "tenant_id TEXT NOT NULL, "
          + "event_id TEXT NOT NULL, "
          + "payload_json TEXT, "
          + "state TEXT, "
          + "attempts INTEGER, "
          + "last_error TEXT, "
          + "enqueued_at TEXT, "
          + "updated_at TEXT, "
          + "UNIQUE(tenant_id, event_id))";

  private static final String INSERT_SQL =
      "INSERT INTO outbox (" + OUTBOX_COLUMNS + ") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)";

  private static final String UPDATE_SQL =
      "UPDATE outbox SET tenant_id = ?, event_id = ?, payload_json = ?, state = ?, attempts = ?,"
          + " last_error = ?, enqueued_at = ?, updated_at = ? WHERE message_id = ?";

  private static final String SELECT_BY_TENANT_AND_EVENT_SQL =
      "SELECT "
          + OUTBOX_COLUMNS
          + " FROM outbox WHERE tenant_id = ? AND event_id = ?"
          + " ORDER BY seq ASC LIMIT 1";

  private static final String SELECT_BY_MESSAGE_ID_SQL =
      "SELECT " + OUTBOX_COLUMNS + " FROM outbox WHERE message_id = ? ORDER BY seq ASC LIMIT 1";

  private static final String SELECT_BY_TENANT_AND_STATE_SQL =
      "SELECT "
          + OUTBOX_COLUMNS
          + " FROM outbox WHERE tenant_id = ? AND state = ?"
          + " ORDER BY seq ASC";

  private static final String SELECT_BY_STATE_SQL =
      "SELECT " + OUTBOX_COLUMNS + " FROM outbox WHERE state = ? ORDER BY seq ASC";

  private static final String COUNT_SQL = "SELECT COUNT(*) FROM outbox";

  private final Connection connection;
  private boolean closed;

  /**
   * Opens (creating if needed) the SQLite database at {@code dbFile} and ensures the {@code outbox}
   * table exists.
   *
   * @throws IllegalArgumentException if {@code dbFile} is null
   * @throws IllegalStateException if the database cannot be opened or initialized
   */
  public SqliteOutboxStore(Path dbFile) {
    if (dbFile == null) {
      throw new IllegalArgumentException("dbFile must not be null");
    }
    Path parent = dbFile.getParent();
    if (parent != null) {
      try {
        Files.createDirectories(parent);
      } catch (IOException e) {
        throw new IllegalStateException(
            "Failed to create parent directory for SQLite outbox database: " + dbFile, e);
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
      throw new IllegalStateException("Failed to open SQLite outbox database: " + dbFile, e);
    }
    this.connection = opened;
  }

  /**
   * Returns the record for the exact {@code (tenantId, eventId)} pair, if one is stored. A null
   * tenant or event id matches nothing.
   */
  @Override
  public synchronized Optional<OutboxRecord> findByTenantAndEvent(String tenantId, String eventId) {
    if (tenantId == null || eventId == null) {
      return Optional.empty();
    }
    try (PreparedStatement statement =
        connection.prepareStatement(SELECT_BY_TENANT_AND_EVENT_SQL)) {
      statement.setString(1, tenantId);
      statement.setString(2, eventId);
      try (ResultSet resultSet = statement.executeQuery()) {
        return resultSet.next() ? Optional.of(mapRow(resultSet)) : Optional.empty();
      }
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to query outbox record from SQLite outbox database", e);
    }
  }

  /** Returns the record stored under {@code messageId}, if one is stored. */
  @Override
  public synchronized Optional<OutboxRecord> findByMessageId(String messageId) {
    if (messageId == null) {
      return Optional.empty();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_BY_MESSAGE_ID_SQL)) {
      statement.setString(1, messageId);
      try (ResultSet resultSet = statement.executeQuery()) {
        return resultSet.next() ? Optional.of(mapRow(resultSet)) : Optional.empty();
      }
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to query outbox record from SQLite outbox database", e);
    }
  }

  /**
   * Stores {@code record} as-is at the next insertion-order position and returns it.
   *
   * @throws IllegalArgumentException if {@code record} is null
   * @throws IllegalStateException if the message id or {@code (tenantId, eventId)} pair is already
   *     stored (the wrapped {@link SQLException} cause is the UNIQUE-constraint violation)
   */
  @Override
  public synchronized OutboxRecord insert(OutboxRecord record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    try (PreparedStatement statement = connection.prepareStatement(INSERT_SQL)) {
      bindRecord(statement, record);
      statement.executeUpdate();
      return record;
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to insert outbox record into SQLite outbox database", e);
    }
  }

  /**
   * Replaces the record stored under {@code record.messageId()}, keeping its insertion-order
   * position.
   *
   * @throws IllegalArgumentException if {@code record} is null or its message id is unknown
   * @throws IllegalStateException if the replacement would duplicate another record's {@code
   *     (tenantId, eventId)} pair
   */
  @Override
  public synchronized void update(OutboxRecord record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    try (PreparedStatement statement = connection.prepareStatement(UPDATE_SQL)) {
      statement.setString(1, record.tenantId());
      statement.setString(2, record.eventId());
      statement.setString(3, record.payloadJson());
      statement.setString(4, record.state() == null ? null : record.state().name());
      statement.setInt(5, record.attempts());
      statement.setString(6, record.lastError());
      setInstant(statement, 7, record.enqueuedAt());
      setInstant(statement, 8, record.updatedAt());
      statement.setString(9, record.messageId());
      int updated = statement.executeUpdate();
      if (updated == 0) {
        throw new IllegalArgumentException("unknown messageId: " + record.messageId());
      }
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to update outbox record in SQLite outbox database", e);
    }
  }

  /**
   * Returns a copy of the {@code tenantId} records in {@code state}, in insertion order. A
   * null/blank tenant or a null state matches nothing (fail-closed).
   */
  @Override
  public synchronized List<OutboxRecord> findByTenantAndState(String tenantId, OutboxState state) {
    if (tenantId == null || tenantId.isBlank() || state == null) {
      return List.of();
    }
    try (PreparedStatement statement =
        connection.prepareStatement(SELECT_BY_TENANT_AND_STATE_SQL)) {
      statement.setString(1, tenantId);
      statement.setString(2, state.name());
      List<OutboxRecord> matches = new ArrayList<>();
      try (ResultSet resultSet = statement.executeQuery()) {
        while (resultSet.next()) {
          matches.add(mapRow(resultSet));
        }
      }
      return matches;
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to query outbox records from SQLite outbox database", e);
    }
  }

  /**
   * Returns a copy of all records in {@code state} across tenants, in insertion order. A null state
   * matches nothing.
   */
  @Override
  public synchronized List<OutboxRecord> findByState(OutboxState state) {
    if (state == null) {
      return List.of();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_BY_STATE_SQL)) {
      statement.setString(1, state.name());
      List<OutboxRecord> matches = new ArrayList<>();
      try (ResultSet resultSet = statement.executeQuery()) {
        while (resultSet.next()) {
          matches.add(mapRow(resultSet));
        }
      }
      return matches;
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to query outbox records from SQLite outbox database", e);
    }
  }

  /** Returns the total number of stored records across all tenants and states. */
  @Override
  public synchronized int countAll() {
    try (PreparedStatement statement = connection.prepareStatement(COUNT_SQL);
        ResultSet resultSet = statement.executeQuery()) {
      return resultSet.next() ? resultSet.getInt(1) : 0;
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to count outbox records in SQLite outbox database", e);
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
      throw new IllegalStateException("Failed to close SQLite outbox database connection", e);
    }
  }

  private static void bindRecord(PreparedStatement statement, OutboxRecord record)
      throws SQLException {
    statement.setString(1, record.messageId());
    statement.setString(2, record.tenantId());
    statement.setString(3, record.eventId());
    statement.setString(4, record.payloadJson());
    statement.setString(5, record.state() == null ? null : record.state().name());
    statement.setInt(6, record.attempts());
    statement.setString(7, record.lastError());
    setInstant(statement, 8, record.enqueuedAt());
    setInstant(statement, 9, record.updatedAt());
  }

  private static void setInstant(PreparedStatement statement, int index, Instant instant)
      throws SQLException {
    statement.setString(index, instant == null ? null : instant.toString());
  }

  private static OutboxRecord mapRow(ResultSet resultSet) throws SQLException {
    String messageId = resultSet.getString("message_id");
    String tenantId = resultSet.getString("tenant_id");
    String eventId = resultSet.getString("event_id");
    String payloadJson = resultSet.getString("payload_json");
    String stateText = resultSet.getString("state");
    OutboxState state = stateText == null ? null : OutboxState.valueOf(stateText);
    int attempts = resultSet.getInt("attempts");
    String lastError = resultSet.getString("last_error");
    Instant enqueuedAt = parseInstant(resultSet.getString("enqueued_at"));
    Instant updatedAt = parseInstant(resultSet.getString("updated_at"));
    return new OutboxRecord(
        messageId,
        tenantId,
        eventId,
        payloadJson,
        state,
        attempts,
        lastError,
        enqueuedAt,
        updatedAt);
  }

  private static Instant parseInstant(String text) {
    return text == null ? null : Instant.parse(text);
  }
}
