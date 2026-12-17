package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.AuditStore;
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
import java.util.regex.Pattern;

/**
 * SQLite-backed audit store: audit records survive a restart, so a service's trail (including
 * {@code AUTH_DENIED} attempts) stays intact across process restarts when this store is wired.
 *
 * <p>Namespace/table choice: one database file may host several services' trails without
 * intermixing. Each instance writes to its own table, {@code audit_<namespace>}, where {@code
 * namespace} is validated against {@code [A-Za-z][A-Za-z0-9_-]{0,63}} and sanitized by replacing
 * {@code '-'} with {@code '_'} before it is used as an identifier (the validated name is also
 * quoted, so no caller input can inject SQL). This matters because {@link AuditRecord} has no
 * "source service" component: filtering a shared trail by action-name heuristics would be fragile
 * (actions collide across services, e.g. {@code AUTH_DENIED}), whereas a per-service table keeps
 * each service's {@code auditTrail()} exactly as it was when the trail was a private list. Pick
 * distinct namespaces whose sanitized forms differ (names differing only by {@code '-'} vs {@code
 * '_'} sanitize to the same table and would collide). The {@link #SqliteAuditStore(Path)}
 * convenience constructor uses the {@code default} namespace and is only safe when the database
 * file is dedicated to a single service; a file shared by several services must pass a distinct
 * namespace per service. Consolidation path: a future union read can {@code UNION ALL} the {@code
 * audit_*} tables (each row already carries actor/action/target/instant/detail/tenant), optionally
 * adding a real source column then; no such read exists today because no caller needs a
 * cross-service trail.
 *
 * <p>The table is append-only at the schema level too: {@code seq INTEGER PRIMARY KEY
 * AUTOINCREMENT} gives the insertion order {@link #findAll()} promises, and this class issues only
 * {@code INSERT}/{@code SELECT} against it (the {@link AuditStore} port has no update or delete
 * operation). Every {@link AuditRecord} component is mapped: strings and the {@code Instant}
 * (ISO-8601 TEXT) column are stored null-safely, so a null {@code tenantId} (or null {@code
 * detail}/{@code at}) round-trips as null and stays distinct from a blank string.
 *
 * <p>This is a stub-grade single-connection implementation: every public method is {@code
 * synchronized} because the one JDBC connection it holds is not safe for concurrent use. It does
 * not coordinate concurrent instances or processes beyond SQLite locking ({@code busy_timeout}).
 *
 * <p>Every {@link SQLException} raised by the underlying connection (and any I/O failure creating
 * the parent directory in the constructor) is wrapped in an {@link IllegalStateException} with the
 * cause attached, so callers of {@link AuditStore} only see unchecked exceptions.
 */
public final class SqliteAuditStore implements AuditStore, AutoCloseable {

  private static final Pattern NAMESPACE_PATTERN = Pattern.compile("[A-Za-z][A-Za-z0-9_-]{0,63}");
  private static final String DEFAULT_NAMESPACE = "default";

  private static final String AUDIT_COLUMNS = "actor, action, target_id, at, detail, tenant_id";

  private final String tableName;
  private final String insertSql;
  private final String selectSql;
  private final String countSql;
  private final Connection connection;
  private boolean closed;

  /**
   * Opens (creating if needed) the SQLite database at {@code dbFile} dedicated to a single
   * service's audit trail, using the {@code default} namespace (table {@code audit_default}). Only
   * safe when no other service shares {@code dbFile}; for a shared file use {@link
   * #SqliteAuditStore(Path, String)} with a distinct namespace per service.
   *
   * @throws IllegalArgumentException if {@code dbFile} is null
   * @throws IllegalStateException if the database cannot be opened or initialized
   */
  public SqliteAuditStore(Path dbFile) {
    this(dbFile, DEFAULT_NAMESPACE);
  }

  /**
   * Opens (creating if needed) the SQLite database at {@code dbFile} and ensures this instance's
   * namespaced audit table ({@code audit_<namespace>}) exists, so several services can share one
   * file with disjoint trails.
   *
   * @throws IllegalArgumentException if {@code dbFile} is null, or {@code namespace} is null or
   *     does not match {@code [A-Za-z][A-Za-z0-9_-]{0,63}}
   * @throws IllegalStateException if the database cannot be opened or initialized
   */
  public SqliteAuditStore(Path dbFile, String namespace) {
    if (dbFile == null) {
      throw new IllegalArgumentException("dbFile must not be null");
    }
    this.tableName = tableNameFor(namespace);
    this.insertSql =
        "INSERT INTO \"" + tableName + "\" (" + AUDIT_COLUMNS + ") VALUES (?, ?, ?, ?, ?, ?)";
    this.selectSql = "SELECT " + AUDIT_COLUMNS + " FROM \"" + tableName + "\" ORDER BY seq ASC";
    this.countSql = "SELECT COUNT(*) FROM \"" + tableName + "\"";
    Path parent = dbFile.getParent();
    if (parent != null) {
      try {
        Files.createDirectories(parent);
      } catch (IOException e) {
        throw new IllegalStateException(
            "Failed to create parent directory for SQLite audit database: " + dbFile, e);
      }
    }
    String createTableSql =
        "CREATE TABLE IF NOT EXISTS \""
            + tableName
            + "\"("
            + "seq INTEGER PRIMARY KEY AUTOINCREMENT, "
            + "actor TEXT, "
            + "action TEXT, "
            + "target_id TEXT, "
            + "at TEXT, "
            + "detail TEXT, "
            + "tenant_id TEXT)";
    Connection opened = null;
    try {
      opened = DriverManager.getConnection("jdbc:sqlite:" + dbFile.toAbsolutePath());
      try (Statement statement = opened.createStatement()) {
        statement.execute("PRAGMA journal_mode=WAL");
        statement.execute("PRAGMA busy_timeout=5000");
        statement.execute("PRAGMA synchronous=FULL");
        statement.execute(createTableSql);
      }
    } catch (SQLException e) {
      if (opened != null) {
        try {
          opened.close();
        } catch (SQLException closeException) {
          e.addSuppressed(closeException);
        }
      }
      throw new IllegalStateException("Failed to open SQLite audit database: " + dbFile, e);
    }
    this.connection = opened;
  }

  /**
   * Appends {@code record} to the end of this namespace's trail. There is no update or delete path:
   * an appended record is never rewritten.
   *
   * @throws IllegalArgumentException if {@code record} is null
   */
  @Override
  public synchronized void append(AuditRecord record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    try (PreparedStatement statement = connection.prepareStatement(insertSql)) {
      statement.setString(1, record.actor());
      statement.setString(2, record.action());
      statement.setString(3, record.targetId());
      setInstant(statement, 4, record.at());
      statement.setString(5, record.detail());
      statement.setString(6, record.tenantId());
      statement.executeUpdate();
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to append audit record into SQLite audit database", e);
    }
  }

  /** Returns all records in this namespace in insertion order, as a defensive copy. */
  @Override
  public synchronized List<AuditRecord> findAll() {
    try (PreparedStatement statement = connection.prepareStatement(selectSql)) {
      List<AuditRecord> records = new ArrayList<>();
      try (ResultSet resultSet = statement.executeQuery()) {
        while (resultSet.next()) {
          records.add(mapAuditRecord(resultSet));
        }
      }
      return records;
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to query audit records from SQLite audit database", e);
    }
  }

  /** Returns the total number of records in this namespace. */
  @Override
  public synchronized int count() {
    try (PreparedStatement statement = connection.prepareStatement(countSql);
        ResultSet resultSet = statement.executeQuery()) {
      return resultSet.next() ? resultSet.getInt(1) : 0;
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to count audit records in SQLite audit database", e);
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
      throw new IllegalStateException("Failed to close SQLite audit database connection", e);
    }
  }

  private static String tableNameFor(String namespace) {
    if (namespace == null || !NAMESPACE_PATTERN.matcher(namespace).matches()) {
      throw new IllegalArgumentException(
          "namespace must match [A-Za-z][A-Za-z0-9_-]{0,63}: " + namespace);
    }
    return "audit_" + namespace.replace('-', '_');
  }

  private static void setInstant(PreparedStatement statement, int index, Instant instant)
      throws SQLException {
    statement.setString(index, instant == null ? null : instant.toString());
  }

  private static AuditRecord mapAuditRecord(ResultSet resultSet) throws SQLException {
    String actor = resultSet.getString("actor");
    String action = resultSet.getString("action");
    String targetId = resultSet.getString("target_id");
    Instant at = parseInstant(resultSet.getString("at"));
    String detail = resultSet.getString("detail");
    String tenantId = resultSet.getString("tenant_id");
    return new AuditRecord(actor, action, targetId, at, detail, tenantId);
  }

  private static Instant parseInstant(String text) {
    return text == null ? null : Instant.parse(text);
  }
}
