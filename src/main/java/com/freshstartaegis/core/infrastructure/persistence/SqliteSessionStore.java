package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.domain.SessionRecord;
import com.freshstartaegis.core.domain.SessionStore;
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
import java.util.Optional;

/**
 * SQLite-backed session store: sessions survive a restart, so a still-valid session stays valid
 * (and a revoked session stays revoked) across process restarts.
 *
 * <p>The {@code sessions} table keys records by {@code session_id}, which holds only the SHA-256
 * hex digest of the issued raw token — never the raw token itself (see {@code SessionService}): a
 * raw token presented to {@code SessionService} is hashed and looked up by digest, and no other
 * component of {@link SessionRecord} carries credential material. An upsert that replaces an
 * existing row keeps its rowid, so replacement is in place.
 *
 * <p>This is a stub-grade single-connection implementation: every public method is {@code
 * synchronized} because the one JDBC connection it holds is not safe for concurrent use. It does
 * not coordinate concurrent instances or processes beyond SQLite locking ({@code busy_timeout}).
 *
 * <p>Every {@link SQLException} raised by the underlying connection (and any I/O failure creating
 * the parent directory in the constructor) is wrapped in an {@link IllegalStateException} with the
 * cause attached, so callers of {@link SessionStore} only see unchecked exceptions.
 */
public final class SqliteSessionStore implements SessionStore, AutoCloseable {

  private static final String SESSION_COLUMNS =
      "session_id, subject_ref, created_at, expires_at, revoked, tenant_id";

  private static final String CREATE_TABLE_SQL =
      "CREATE TABLE IF NOT EXISTS sessions("
          + "session_id TEXT PRIMARY KEY, "
          + "subject_ref TEXT, "
          + "created_at TEXT, "
          + "expires_at TEXT, "
          + "revoked INTEGER, "
          + "tenant_id TEXT)";

  private static final String SAVE_SQL =
      "INSERT INTO sessions ("
          + SESSION_COLUMNS
          + ") VALUES (?, ?, ?, ?, ?, ?) "
          + "ON CONFLICT(session_id) DO UPDATE SET "
          + "subject_ref = excluded.subject_ref, "
          + "created_at = excluded.created_at, "
          + "expires_at = excluded.expires_at, "
          + "revoked = excluded.revoked, "
          + "tenant_id = excluded.tenant_id";

  private static final String SELECT_SQL =
      "SELECT " + SESSION_COLUMNS + " FROM sessions WHERE session_id = ?";

  private static final String DELETE_SQL = "DELETE FROM sessions WHERE session_id = ?";

  private final Connection connection;
  private boolean closed;

  /**
   * Opens (creating if needed) the SQLite database at {@code dbFile} and ensures the {@code
   * sessions} table exists.
   *
   * @throws IllegalArgumentException if {@code dbFile} is null
   * @throws IllegalStateException if the database cannot be opened or initialized
   */
  public SqliteSessionStore(Path dbFile) {
    if (dbFile == null) {
      throw new IllegalArgumentException("dbFile must not be null");
    }
    Path parent = dbFile.getParent();
    if (parent != null) {
      try {
        Files.createDirectories(parent);
      } catch (IOException e) {
        throw new IllegalStateException(
            "Failed to create parent directory for SQLite session database: " + dbFile, e);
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
      throw new IllegalStateException("Failed to open SQLite session database: " + dbFile, e);
    }
    this.connection = opened;
  }

  /** Returns the record stored under the token digest {@code sessionIdDigest}, if one is stored. */
  @Override
  public synchronized Optional<SessionRecord> findBySessionId(String sessionIdDigest) {
    if (sessionIdDigest == null || sessionIdDigest.isBlank()) {
      return Optional.empty();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_SQL)) {
      statement.setString(1, sessionIdDigest);
      try (ResultSet resultSet = statement.executeQuery()) {
        return resultSet.next() ? Optional.of(mapSession(resultSet)) : Optional.empty();
      }
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to query session from SQLite session database", e);
    }
  }

  /**
   * Stores {@code record} under its {@code sessionId} digest, replacing any record already stored
   * under that digest in place, and returns it.
   *
   * @throws IllegalArgumentException if {@code record} is null
   */
  @Override
  public synchronized SessionRecord save(SessionRecord record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    try (PreparedStatement statement = connection.prepareStatement(SAVE_SQL)) {
      statement.setString(1, record.sessionId());
      statement.setString(2, record.subjectRef());
      setInstant(statement, 3, record.createdAt());
      setInstant(statement, 4, record.expiresAt());
      statement.setBoolean(5, record.revoked());
      statement.setString(6, record.tenantId());
      statement.executeUpdate();
      return record;
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to save session into SQLite session database", e);
    }
  }

  /**
   * Removes and returns the record stored under the token digest {@code sessionIdDigest}, or {@link
   * Optional#empty()} when no such record exists (including a null/blank digest).
   */
  @Override
  public synchronized Optional<SessionRecord> deleteBySessionId(String sessionIdDigest) {
    if (sessionIdDigest == null || sessionIdDigest.isBlank()) {
      return Optional.empty();
    }
    try {
      Optional<SessionRecord> removed = findBySessionId(sessionIdDigest);
      if (removed.isEmpty()) {
        return removed;
      }
      try (PreparedStatement statement = connection.prepareStatement(DELETE_SQL)) {
        statement.setString(1, sessionIdDigest);
        statement.executeUpdate();
      }
      return removed;
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to delete session from SQLite session database", e);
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
      throw new IllegalStateException("Failed to close SQLite session database connection", e);
    }
  }

  private static void setInstant(PreparedStatement statement, int index, Instant instant)
      throws SQLException {
    statement.setString(index, instant == null ? null : instant.toString());
  }

  private static SessionRecord mapSession(ResultSet resultSet) throws SQLException {
    String sessionId = resultSet.getString("session_id");
    String subjectRef = resultSet.getString("subject_ref");
    Instant createdAt = parseInstant(resultSet.getString("created_at"));
    Instant expiresAt = parseInstant(resultSet.getString("expires_at"));
    boolean revoked = resultSet.getBoolean("revoked");
    String tenantId = resultSet.getString("tenant_id");
    return new SessionRecord(sessionId, subjectRef, createdAt, expiresAt, revoked, tenantId);
  }

  private static Instant parseInstant(String text) {
    return text == null ? null : Instant.parse(text);
  }
}
