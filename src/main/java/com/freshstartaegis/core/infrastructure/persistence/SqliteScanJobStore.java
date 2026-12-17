package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.domain.ScanJob;
import com.freshstartaegis.core.domain.ScanJobState;
import com.freshstartaegis.core.domain.ScanJobStore;
import com.freshstartaegis.core.domain.ScanKind;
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
 * SQLite-backed scan job store: scan job records survive a restart, so a submitted job (with its
 * lifecycle state and result summary) stays intact across process restarts.
 *
 * <p>The {@code scan_jobs} table keys records by {@code job_id} alone, regardless of tenant: this
 * mirrors the service's current global keying exactly (see the keying-gap note on {@link
 * ScanJobStore}). {@code tenant_id} and {@code idempotency_key} are plain indexed columns, not part
 * of the primary key, so the store does not enforce idempotency-key uniqueness (the service does,
 * through the global {@link ScanJobStore#findByIdempotencyKey(String)} lookup). Rows are listed in
 * {@code rowid} order, which gives the insertion order the {@link ScanJobStore} port promises: an
 * upsert that replaces an existing row keeps its rowid (and therefore its position). {@link
 * ScanJob} carries no findings/results collection -- every component is a scalar (two enums, one
 * instant, the rest strings) -- so a single table round-trips a record losslessly and no child
 * table is needed.
 *
 * <p>This is a stub-grade single-connection implementation: every public method is {@code
 * synchronized} because the one JDBC connection it holds is not safe for concurrent use. It does
 * not coordinate concurrent instances or processes beyond SQLite locking ({@code busy_timeout}).
 *
 * <p>Every {@link SQLException} raised by the underlying connection (and any I/O failure creating
 * the parent directory in the constructor) is wrapped in an {@link IllegalStateException} with the
 * cause attached, so callers of {@link ScanJobStore} only see unchecked exceptions.
 */
public final class SqliteScanJobStore implements ScanJobStore, AutoCloseable {

  private static final String SCAN_JOB_COLUMNS =
      "job_id, kind, target, state, submitted_at, submitted_by, idempotency_key, result_summary,"
          + " tenant_id";

  private static final String CREATE_TABLE_SQL =
      "CREATE TABLE IF NOT EXISTS scan_jobs("
          + "job_id TEXT PRIMARY KEY, "
          + "kind TEXT, "
          + "target TEXT, "
          + "state TEXT, "
          + "submitted_at TEXT, "
          + "submitted_by TEXT, "
          + "idempotency_key TEXT, "
          + "result_summary TEXT, "
          + "tenant_id TEXT)";

  private static final String CREATE_TENANT_INDEX_SQL =
      "CREATE INDEX IF NOT EXISTS idx_scan_jobs_tenant_id ON scan_jobs(tenant_id)";

  private static final String CREATE_IDEMPOTENCY_INDEX_SQL =
      "CREATE INDEX IF NOT EXISTS idx_scan_jobs_idempotency_key" + " ON scan_jobs(idempotency_key)";

  private static final String SAVE_SQL =
      "INSERT INTO scan_jobs ("
          + SCAN_JOB_COLUMNS
          + ") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) "
          + "ON CONFLICT(job_id) DO UPDATE SET "
          + "kind = excluded.kind, "
          + "target = excluded.target, "
          + "state = excluded.state, "
          + "submitted_at = excluded.submitted_at, "
          + "submitted_by = excluded.submitted_by, "
          + "idempotency_key = excluded.idempotency_key, "
          + "result_summary = excluded.result_summary, "
          + "tenant_id = excluded.tenant_id";

  private static final String SELECT_SQL =
      "SELECT " + SCAN_JOB_COLUMNS + " FROM scan_jobs WHERE job_id = ?";

  private static final String SELECT_BY_IDEMPOTENCY_KEY_SQL =
      "SELECT "
          + SCAN_JOB_COLUMNS
          + " FROM scan_jobs WHERE idempotency_key = ? ORDER BY rowid ASC LIMIT 1";

  private static final String SELECT_BY_TENANT_SQL =
      "SELECT " + SCAN_JOB_COLUMNS + " FROM scan_jobs WHERE tenant_id = ? ORDER BY rowid ASC";

  private static final String SELECT_ALL_SQL =
      "SELECT " + SCAN_JOB_COLUMNS + " FROM scan_jobs ORDER BY rowid ASC";

  private static final String COUNT_SQL = "SELECT COUNT(*) FROM scan_jobs";

  private final Connection connection;
  private boolean closed;

  /**
   * Opens (creating if needed) the SQLite database at {@code dbFile} and ensures the {@code
   * scan_jobs} table and its tenant and idempotency-key indexes exist.
   *
   * @throws IllegalArgumentException if {@code dbFile} is null
   * @throws IllegalStateException if the database cannot be opened or initialized
   */
  public SqliteScanJobStore(Path dbFile) {
    if (dbFile == null) {
      throw new IllegalArgumentException("dbFile must not be null");
    }
    Path parent = dbFile.getParent();
    if (parent != null) {
      try {
        Files.createDirectories(parent);
      } catch (IOException e) {
        throw new IllegalStateException(
            "Failed to create parent directory for SQLite scan job database: " + dbFile, e);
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
        statement.execute(CREATE_IDEMPOTENCY_INDEX_SQL);
      }
    } catch (SQLException e) {
      if (opened != null) {
        try {
          opened.close();
        } catch (SQLException closeException) {
          e.addSuppressed(closeException);
        }
      }
      throw new IllegalStateException("Failed to open SQLite scan job database: " + dbFile, e);
    }
    this.connection = opened;
  }

  /** Returns the record stored under {@code jobId}, if one is stored. */
  @Override
  public synchronized Optional<ScanJob> findByJobId(String jobId) {
    if (isBlank(jobId)) {
      return Optional.empty();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_SQL)) {
      statement.setString(1, jobId);
      try (ResultSet resultSet = statement.executeQuery()) {
        return resultSet.next() ? Optional.of(mapScanJob(resultSet)) : Optional.empty();
      }
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to query scan job from SQLite scan job database", e);
    }
  }

  /**
   * Returns the first-inserted record carrying {@code idempotencyKey} across all tenants, if one is
   * stored.
   */
  @Override
  public synchronized Optional<ScanJob> findByIdempotencyKey(String idempotencyKey) {
    if (isBlank(idempotencyKey)) {
      return Optional.empty();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_BY_IDEMPOTENCY_KEY_SQL)) {
      statement.setString(1, idempotencyKey);
      try (ResultSet resultSet = statement.executeQuery()) {
        return resultSet.next() ? Optional.of(mapScanJob(resultSet)) : Optional.empty();
      }
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to query scan job by idempotency key from SQLite scan job database", e);
    }
  }

  /**
   * Stores {@code record} under its job id, replacing any record already stored under that job id
   * in place, and returns it.
   *
   * @throws IllegalArgumentException if {@code record} is null or its {@code jobId} is null or
   *     blank
   */
  @Override
  public synchronized ScanJob save(ScanJob record) {
    requireSaveable(record);
    try (PreparedStatement statement = connection.prepareStatement(SAVE_SQL)) {
      statement.setString(1, record.jobId());
      statement.setString(2, record.kind() == null ? null : record.kind().name());
      statement.setString(3, record.target());
      statement.setString(4, record.state() == null ? null : record.state().name());
      setInstant(statement, 5, record.submittedAt());
      statement.setString(6, record.submittedBy());
      statement.setString(7, record.idempotencyKey());
      statement.setString(8, record.resultSummary());
      statement.setString(9, record.tenantId());
      statement.executeUpdate();
      return record;
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to save scan job into SQLite scan job database", e);
    }
  }

  /** Returns all records belonging to {@code tenantId} in insertion order, as a defensive copy. */
  @Override
  public synchronized List<ScanJob> findByTenant(String tenantId) {
    if (isBlank(tenantId)) {
      return new ArrayList<>();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_BY_TENANT_SQL)) {
      statement.setString(1, tenantId);
      List<ScanJob> jobs = new ArrayList<>();
      try (ResultSet resultSet = statement.executeQuery()) {
        while (resultSet.next()) {
          jobs.add(mapScanJob(resultSet));
        }
      }
      return jobs;
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to query scan jobs by tenant from SQLite scan job database", e);
    }
  }

  /** Returns a copy of all stored records in insertion order. */
  @Override
  public synchronized List<ScanJob> findAll() {
    try (PreparedStatement statement = connection.prepareStatement(SELECT_ALL_SQL)) {
      List<ScanJob> jobs = new ArrayList<>();
      try (ResultSet resultSet = statement.executeQuery()) {
        while (resultSet.next()) {
          jobs.add(mapScanJob(resultSet));
        }
      }
      return jobs;
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to query scan jobs from SQLite scan job database", e);
    }
  }

  /** Returns the total number of stored records across all tenants. */
  @Override
  public synchronized int countAll() {
    try (PreparedStatement statement = connection.prepareStatement(COUNT_SQL);
        ResultSet resultSet = statement.executeQuery()) {
      return resultSet.next() ? resultSet.getInt(1) : 0;
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to count scan jobs in SQLite scan job database", e);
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
      throw new IllegalStateException("Failed to close SQLite scan job database connection", e);
    }
  }

  private static void requireSaveable(ScanJob record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    requireNonBlank(record.jobId(), "jobId");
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

  private static ScanJob mapScanJob(ResultSet resultSet) throws SQLException {
    String jobId = resultSet.getString("job_id");
    String kindText = resultSet.getString("kind");
    ScanKind kind = kindText == null ? null : ScanKind.valueOf(kindText);
    String target = resultSet.getString("target");
    String stateText = resultSet.getString("state");
    ScanJobState state = stateText == null ? null : ScanJobState.valueOf(stateText);
    Instant submittedAt = parseInstant(resultSet.getString("submitted_at"));
    String submittedBy = resultSet.getString("submitted_by");
    String idempotencyKey = resultSet.getString("idempotency_key");
    String resultSummary = resultSet.getString("result_summary");
    String tenantId = resultSet.getString("tenant_id");
    return new ScanJob(
        jobId,
        kind,
        target,
        state,
        submittedAt,
        submittedBy,
        idempotencyKey,
        resultSummary,
        tenantId);
  }

  private static Instant parseInstant(String text) {
    return text == null ? null : Instant.parse(text);
  }
}
