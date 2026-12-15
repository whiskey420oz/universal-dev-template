package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.domain.Policy;
import com.freshstartaegis.core.domain.PolicyState;
import com.freshstartaegis.core.domain.PolicyStore;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Statement;
import java.util.ArrayList;
import java.util.List;
import java.util.Optional;

/**
 * SQLite-backed policy store: policy records, the record in {@code DEPLOYED} state, and the single
 * global rollback target survive a restart, so the deployed policy and its rollback target stay
 * deployable/rollback-able across process restarts.
 *
 * <p>The {@code policies} table keys records by {@code (tenant_id, policy_id, version)}; its {@code
 * state} column carries deployment (the deployed record is the first {@code DEPLOYED} row by {@code
 * rowid}). The {@code policy_rollback_pointer} table holds the one global rollback target in a
 * singleton row, mirroring the single {@code previousDeployedId} the former in-memory service kept:
 * {@code rollback} has no tenant/policy selector, so the pointer is deliberately not per tenant or
 * per policy. Rows are listed in {@code rowid} order, which gives the insertion order the {@link
 * PolicyStore} port promises: an upsert that replaces an existing row keeps its rowid (and
 * therefore its position).
 *
 * <p>This is a stub-grade single-connection implementation: every public method is {@code
 * synchronized} because the one JDBC connection it holds is not safe for concurrent use. It does
 * not coordinate concurrent instances or processes beyond SQLite locking ({@code busy_timeout}).
 *
 * <p>Every {@link SQLException} raised by the underlying connection (and any I/O failure creating
 * the parent directory in the constructor) is wrapped in an {@link IllegalStateException} with the
 * cause attached, so callers of {@link PolicyStore} only see unchecked exceptions.
 */
public final class SqlitePolicyStore implements PolicyStore, AutoCloseable {

  private static final String POLICY_COLUMNS =
      "tenant_id, policy_id, version, action, indicator_ref, state";

  private static final String CREATE_POLICIES_TABLE_SQL =
      "CREATE TABLE IF NOT EXISTS policies("
          + "tenant_id TEXT NOT NULL, "
          + "policy_id TEXT NOT NULL, "
          + "version TEXT NOT NULL, "
          + "action TEXT, "
          + "indicator_ref TEXT, "
          + "state TEXT, "
          + "PRIMARY KEY(tenant_id, policy_id, version))";

  private static final String CREATE_ROLLBACK_POINTER_TABLE_SQL =
      "CREATE TABLE IF NOT EXISTS policy_rollback_pointer("
          + "singleton INTEGER PRIMARY KEY, "
          + "rollback_policy_id TEXT)";

  private static final String SAVE_POLICY_SQL =
      "INSERT INTO policies ("
          + POLICY_COLUMNS
          + ") VALUES (?, ?, ?, ?, ?, ?) "
          + "ON CONFLICT(tenant_id, policy_id, version) DO UPDATE SET "
          + "action = excluded.action, "
          + "indicator_ref = excluded.indicator_ref, "
          + "state = excluded.state";

  private static final String SAVE_ROLLBACK_TARGET_SQL =
      "INSERT INTO policy_rollback_pointer (singleton, rollback_policy_id) VALUES (1, ?) "
          + "ON CONFLICT(singleton) DO UPDATE SET "
          + "rollback_policy_id = excluded.rollback_policy_id";

  private static final String SELECT_POLICY_SQL =
      "SELECT "
          + POLICY_COLUMNS
          + " FROM policies "
          + "WHERE tenant_id = ? AND policy_id = ? AND version = ?";

  private static final String SELECT_BY_POLICY_ID_SQL =
      "SELECT " + POLICY_COLUMNS + " FROM policies WHERE policy_id = ? ORDER BY rowid ASC LIMIT 1";

  private static final String SELECT_VERSIONS_SQL =
      "SELECT "
          + POLICY_COLUMNS
          + " FROM policies "
          + "WHERE tenant_id = ? AND policy_id = ? ORDER BY rowid ASC";

  private static final String SELECT_DEPLOYED_SQL =
      "SELECT " + POLICY_COLUMNS + " FROM policies WHERE state = ? ORDER BY rowid ASC LIMIT 1";

  private static final String SELECT_DEPLOYED_BY_TENANT_SQL =
      "SELECT "
          + POLICY_COLUMNS
          + " FROM policies "
          + "WHERE state = ? AND tenant_id = ? ORDER BY rowid ASC LIMIT 1";

  private static final String SELECT_ROLLBACK_TARGET_SQL =
      "SELECT rollback_policy_id FROM policy_rollback_pointer WHERE singleton = 1";

  private final Connection connection;
  private boolean closed;

  /**
   * Opens (creating if needed) the SQLite database at {@code dbFile} and ensures the {@code
   * policies} and {@code policy_rollback_pointer} tables exist.
   *
   * @throws IllegalArgumentException if {@code dbFile} is null
   * @throws IllegalStateException if the database cannot be opened or initialized
   */
  public SqlitePolicyStore(Path dbFile) {
    if (dbFile == null) {
      throw new IllegalArgumentException("dbFile must not be null");
    }
    Path parent = dbFile.getParent();
    if (parent != null) {
      try {
        Files.createDirectories(parent);
      } catch (IOException e) {
        throw new IllegalStateException(
            "Failed to create parent directory for SQLite policy database: " + dbFile, e);
      }
    }
    Connection opened = null;
    try {
      opened = DriverManager.getConnection("jdbc:sqlite:" + dbFile.toAbsolutePath());
      try (Statement statement = opened.createStatement()) {
        statement.execute("PRAGMA journal_mode=WAL");
        statement.execute("PRAGMA busy_timeout=5000");
        statement.execute("PRAGMA synchronous=FULL");
        statement.execute(CREATE_POLICIES_TABLE_SQL);
        statement.execute(CREATE_ROLLBACK_POINTER_TABLE_SQL);
      }
    } catch (SQLException e) {
      if (opened != null) {
        try {
          opened.close();
        } catch (SQLException closeException) {
          e.addSuppressed(closeException);
        }
      }
      throw new IllegalStateException("Failed to open SQLite policy database: " + dbFile, e);
    }
    this.connection = opened;
  }

  /** Returns the record stored under {@code (tenantId, policyId, version)}, if one is stored. */
  @Override
  public synchronized Optional<Policy> find(String tenantId, String policyId, String version) {
    if (isBlank(tenantId) || isBlank(policyId) || isBlank(version)) {
      return Optional.empty();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_POLICY_SQL)) {
      statement.setString(1, tenantId);
      statement.setString(2, policyId);
      statement.setString(3, version);
      try (ResultSet resultSet = statement.executeQuery()) {
        return resultSet.next() ? Optional.of(mapPolicy(resultSet)) : Optional.empty();
      }
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to query policy from SQLite policy database", e);
    }
  }

  /** Returns the first-inserted record stored under {@code policyId}, if one is stored. */
  @Override
  public synchronized Optional<Policy> findByPolicyId(String policyId) {
    if (isBlank(policyId)) {
      return Optional.empty();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_BY_POLICY_ID_SQL)) {
      statement.setString(1, policyId);
      try (ResultSet resultSet = statement.executeQuery()) {
        return resultSet.next() ? Optional.of(mapPolicy(resultSet)) : Optional.empty();
      }
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to query policy from SQLite policy database", e);
    }
  }

  /**
   * Stores {@code record} under its {@code (tenantId, policyId, version)} key, replacing any record
   * already stored under that key in place, and returns it.
   *
   * @throws IllegalArgumentException if {@code record} is null or a key component is null or blank
   */
  @Override
  public synchronized Policy save(Policy record) {
    requireSaveable(record);
    try (PreparedStatement statement = connection.prepareStatement(SAVE_POLICY_SQL)) {
      statement.setString(1, record.tenantId());
      statement.setString(2, record.policyId());
      statement.setString(3, record.version());
      statement.setString(4, record.action());
      statement.setString(5, record.indicatorRef());
      statement.setString(6, record.state() == null ? null : record.state().name());
      statement.executeUpdate();
      return record;
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to save policy into SQLite policy database", e);
    }
  }

  /**
   * Returns all versions of {@code policyId} stored under {@code tenantId} in insertion order, as a
   * defensive copy.
   */
  @Override
  public synchronized List<Policy> listVersions(String tenantId, String policyId) {
    if (isBlank(tenantId) || isBlank(policyId)) {
      return new ArrayList<>();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_VERSIONS_SQL)) {
      statement.setString(1, tenantId);
      statement.setString(2, policyId);
      List<Policy> versions = new ArrayList<>();
      try (ResultSet resultSet = statement.executeQuery()) {
        while (resultSet.next()) {
          versions.add(mapPolicy(resultSet));
        }
      }
      return versions;
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to query policies from SQLite policy database", e);
    }
  }

  /** Returns the first deployed record in insertion order, if one is stored. */
  @Override
  public synchronized Optional<Policy> findDeployed() {
    try (PreparedStatement statement = connection.prepareStatement(SELECT_DEPLOYED_SQL)) {
      statement.setString(1, PolicyState.DEPLOYED.name());
      try (ResultSet resultSet = statement.executeQuery()) {
        return resultSet.next() ? Optional.of(mapPolicy(resultSet)) : Optional.empty();
      }
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to query policies from SQLite policy database", e);
    }
  }

  /** Returns the first deployed record belonging to {@code tenantId}, if one is stored. */
  @Override
  public synchronized Optional<Policy> findDeployed(String tenantId) {
    if (isBlank(tenantId)) {
      return Optional.empty();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_DEPLOYED_BY_TENANT_SQL)) {
      statement.setString(1, PolicyState.DEPLOYED.name());
      statement.setString(2, tenantId);
      try (ResultSet resultSet = statement.executeQuery()) {
        return resultSet.next() ? Optional.of(mapPolicy(resultSet)) : Optional.empty();
      }
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to query policies from SQLite policy database", e);
    }
  }

  /** Returns the single global rollback target policy id, if one is stored. */
  @Override
  public synchronized Optional<String> findRollbackTargetId() {
    try (PreparedStatement statement = connection.prepareStatement(SELECT_ROLLBACK_TARGET_SQL)) {
      try (ResultSet resultSet = statement.executeQuery()) {
        if (!resultSet.next()) {
          return Optional.empty();
        }
        String targetId = resultSet.getString("rollback_policy_id");
        return isBlank(targetId) ? Optional.empty() : Optional.of(targetId);
      }
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to query policies from SQLite policy database", e);
    }
  }

  /**
   * Stores {@code policyId} as the single global rollback target, replacing any previously stored
   * one; a null or blank {@code policyId} clears the target.
   */
  @Override
  public synchronized void saveRollbackTargetId(String policyId) {
    String targetId = isBlank(policyId) ? null : policyId;
    try (PreparedStatement statement = connection.prepareStatement(SAVE_ROLLBACK_TARGET_SQL)) {
      statement.setString(1, targetId);
      statement.executeUpdate();
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to save policy into SQLite policy database", e);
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
      throw new IllegalStateException("Failed to close SQLite policy database connection", e);
    }
  }

  private static void requireSaveable(Policy record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    requireNonBlank(record.tenantId(), "tenantId");
    requireNonBlank(record.policyId(), "policyId");
    requireNonBlank(record.version(), "version");
  }

  private static void requireNonBlank(String value, String fieldName) {
    if (isBlank(value)) {
      throw new IllegalArgumentException(fieldName + " must not be null or blank");
    }
  }

  private static boolean isBlank(String value) {
    return value == null || value.isBlank();
  }

  private static Policy mapPolicy(ResultSet resultSet) throws SQLException {
    String tenantId = resultSet.getString("tenant_id");
    String policyId = resultSet.getString("policy_id");
    String version = resultSet.getString("version");
    String action = resultSet.getString("action");
    String indicatorRef = resultSet.getString("indicator_ref");
    String stateText = resultSet.getString("state");
    PolicyState state = stateText == null ? null : PolicyState.valueOf(stateText);
    return new Policy(policyId, version, action, indicatorRef, state, tenantId);
  }
}
