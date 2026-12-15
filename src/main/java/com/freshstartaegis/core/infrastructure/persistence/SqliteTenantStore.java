package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.domain.ApplianceBinding;
import com.freshstartaegis.core.domain.TenantRecord;
import com.freshstartaegis.core.domain.TenantState;
import com.freshstartaegis.core.domain.TenantStore;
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
 * SQLite-backed tenant store: tenants and appliance bindings survive a restart, so an appliance
 * stays bound to its tenant (and a SUSPENDED tenant stays suspended) across process restarts.
 *
 * <p>The {@code tenants} table keys records by {@code tenant_id} and the {@code appliance_bindings}
 * table by {@code appliance_id}; each is the primary key, so an appliance is bound to at most one
 * tenant at a time. Rows are listed in {@code rowid} order, which gives the insertion order the
 * {@link TenantStore} port promises: an upsert that replaces an existing row keeps its rowid (and
 * therefore its position), while a delete followed by an insert takes a new rowid at the end.
 *
 * <p>This is a stub-grade single-connection implementation: every public method is {@code
 * synchronized} because the one JDBC connection it holds is not safe for concurrent use. It does
 * not coordinate concurrent instances or processes beyond SQLite locking ({@code busy_timeout}).
 *
 * <p>Every {@link SQLException} raised by the underlying connection (and any I/O failure creating
 * the parent directory in the constructor) is wrapped in an {@link IllegalStateException} with the
 * cause attached, so callers of {@link TenantStore} only see unchecked exceptions.
 */
public final class SqliteTenantStore implements TenantStore, AutoCloseable {

  private static final String TENANT_COLUMNS =
      "tenant_id, display_name, state, created_at, updated_at";

  private static final String BINDING_COLUMNS = "appliance_id, tenant_id, credential_ref, bound_at";

  private static final String CREATE_TENANTS_TABLE_SQL =
      "CREATE TABLE IF NOT EXISTS tenants("
          + "tenant_id TEXT PRIMARY KEY, "
          + "display_name TEXT, "
          + "state TEXT, "
          + "created_at TEXT, "
          + "updated_at TEXT)";

  private static final String CREATE_BINDINGS_TABLE_SQL =
      "CREATE TABLE IF NOT EXISTS appliance_bindings("
          + "appliance_id TEXT PRIMARY KEY, "
          + "tenant_id TEXT NOT NULL, "
          + "credential_ref TEXT, "
          + "bound_at TEXT)";

  private static final String SAVE_TENANT_SQL =
      "INSERT INTO tenants ("
          + TENANT_COLUMNS
          + ") VALUES (?, ?, ?, ?, ?) "
          + "ON CONFLICT(tenant_id) DO UPDATE SET "
          + "display_name = excluded.display_name, "
          + "state = excluded.state, "
          + "created_at = excluded.created_at, "
          + "updated_at = excluded.updated_at";

  private static final String SAVE_BINDING_SQL =
      "INSERT INTO appliance_bindings ("
          + BINDING_COLUMNS
          + ") VALUES (?, ?, ?, ?) "
          + "ON CONFLICT(appliance_id) DO UPDATE SET "
          + "tenant_id = excluded.tenant_id, "
          + "credential_ref = excluded.credential_ref, "
          + "bound_at = excluded.bound_at";

  private static final String SELECT_TENANT_SQL =
      "SELECT " + TENANT_COLUMNS + " FROM tenants WHERE tenant_id = ?";

  private static final String SELECT_BINDING_SQL =
      "SELECT " + BINDING_COLUMNS + " FROM appliance_bindings WHERE appliance_id = ?";

  private static final String DELETE_BINDING_SQL =
      "DELETE FROM appliance_bindings WHERE appliance_id = ?";

  private static final String SELECT_ALL_TENANTS_SQL =
      "SELECT " + TENANT_COLUMNS + " FROM tenants ORDER BY rowid ASC";

  private static final String SELECT_ALL_BINDINGS_SQL =
      "SELECT " + BINDING_COLUMNS + " FROM appliance_bindings ORDER BY rowid ASC";

  private final Connection connection;
  private boolean closed;

  /**
   * Opens (creating if needed) the SQLite database at {@code dbFile} and ensures the {@code
   * tenants} and {@code appliance_bindings} tables exist.
   *
   * @throws IllegalArgumentException if {@code dbFile} is null
   * @throws IllegalStateException if the database cannot be opened or initialized
   */
  public SqliteTenantStore(Path dbFile) {
    if (dbFile == null) {
      throw new IllegalArgumentException("dbFile must not be null");
    }
    Path parent = dbFile.getParent();
    if (parent != null) {
      try {
        Files.createDirectories(parent);
      } catch (IOException e) {
        throw new IllegalStateException(
            "Failed to create parent directory for SQLite tenant database: " + dbFile, e);
      }
    }
    Connection opened = null;
    try {
      opened = DriverManager.getConnection("jdbc:sqlite:" + dbFile.toAbsolutePath());
      try (Statement statement = opened.createStatement()) {
        statement.execute("PRAGMA journal_mode=WAL");
        statement.execute("PRAGMA busy_timeout=5000");
        statement.execute("PRAGMA synchronous=FULL");
        statement.execute(CREATE_TENANTS_TABLE_SQL);
        statement.execute(CREATE_BINDINGS_TABLE_SQL);
      }
    } catch (SQLException e) {
      if (opened != null) {
        try {
          opened.close();
        } catch (SQLException closeException) {
          e.addSuppressed(closeException);
        }
      }
      throw new IllegalStateException("Failed to open SQLite tenant database: " + dbFile, e);
    }
    this.connection = opened;
  }

  /** Returns the tenant stored under {@code tenantId}, if one is stored. */
  @Override
  public synchronized Optional<TenantRecord> findTenant(String tenantId) {
    if (tenantId == null || tenantId.isBlank()) {
      return Optional.empty();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_TENANT_SQL)) {
      statement.setString(1, tenantId);
      try (ResultSet resultSet = statement.executeQuery()) {
        return resultSet.next() ? Optional.of(mapTenant(resultSet)) : Optional.empty();
      }
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to query tenant from SQLite tenant database", e);
    }
  }

  /**
   * Stores {@code record} under its tenant id, replacing any tenant already stored under that id in
   * place, and returns it.
   *
   * @throws IllegalArgumentException if {@code record} is null
   */
  @Override
  public synchronized TenantRecord saveTenant(TenantRecord record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    try (PreparedStatement statement = connection.prepareStatement(SAVE_TENANT_SQL)) {
      statement.setString(1, record.tenantId());
      statement.setString(2, record.displayName());
      statement.setString(3, record.state() == null ? null : record.state().name());
      setInstant(statement, 4, record.createdAt());
      setInstant(statement, 5, record.updatedAt());
      statement.executeUpdate();
      return record;
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to save tenant into SQLite tenant database", e);
    }
  }

  /** Returns the binding stored under {@code applianceId}, if one is stored. */
  @Override
  public synchronized Optional<ApplianceBinding> findBindingByApplianceId(String applianceId) {
    if (applianceId == null || applianceId.isBlank()) {
      return Optional.empty();
    }
    try (PreparedStatement statement = connection.prepareStatement(SELECT_BINDING_SQL)) {
      statement.setString(1, applianceId);
      try (ResultSet resultSet = statement.executeQuery()) {
        return resultSet.next() ? Optional.of(mapBinding(resultSet)) : Optional.empty();
      }
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to query appliance binding from SQLite tenant database", e);
    }
  }

  /**
   * Stores {@code binding} under its appliance id, replacing any binding already stored under that
   * appliance id in place, and returns it.
   *
   * @throws IllegalArgumentException if {@code binding} is null
   */
  @Override
  public synchronized ApplianceBinding saveBinding(ApplianceBinding binding) {
    if (binding == null) {
      throw new IllegalArgumentException("binding must not be null");
    }
    try (PreparedStatement statement = connection.prepareStatement(SAVE_BINDING_SQL)) {
      statement.setString(1, binding.applianceId());
      statement.setString(2, binding.tenantId());
      statement.setString(3, binding.credentialRef());
      setInstant(statement, 4, binding.boundAt());
      statement.executeUpdate();
      return binding;
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to save appliance binding into SQLite tenant database", e);
    }
  }

  /**
   * Removes and returns the binding stored under {@code applianceId}, or {@link Optional#empty()}
   * when no such binding exists (including a null/blank appliance id).
   */
  @Override
  public synchronized Optional<ApplianceBinding> deleteBinding(String applianceId) {
    if (applianceId == null || applianceId.isBlank()) {
      return Optional.empty();
    }
    try {
      Optional<ApplianceBinding> removed = findBindingByApplianceId(applianceId);
      if (removed.isEmpty()) {
        return removed;
      }
      try (PreparedStatement statement = connection.prepareStatement(DELETE_BINDING_SQL)) {
        statement.setString(1, applianceId);
        statement.executeUpdate();
      }
      return removed;
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to delete appliance binding from SQLite tenant database", e);
    }
  }

  /** Returns a copy of all stored tenants in insertion order. */
  @Override
  public synchronized List<TenantRecord> findAllTenants() {
    try (PreparedStatement statement = connection.prepareStatement(SELECT_ALL_TENANTS_SQL)) {
      List<TenantRecord> tenants = new ArrayList<>();
      try (ResultSet resultSet = statement.executeQuery()) {
        while (resultSet.next()) {
          tenants.add(mapTenant(resultSet));
        }
      }
      return tenants;
    } catch (SQLException e) {
      throw new IllegalStateException("Failed to query tenants from SQLite tenant database", e);
    }
  }

  /** Returns a copy of all stored appliance bindings in insertion order. */
  @Override
  public synchronized List<ApplianceBinding> findAllBindings() {
    try (PreparedStatement statement = connection.prepareStatement(SELECT_ALL_BINDINGS_SQL)) {
      List<ApplianceBinding> bindings = new ArrayList<>();
      try (ResultSet resultSet = statement.executeQuery()) {
        while (resultSet.next()) {
          bindings.add(mapBinding(resultSet));
        }
      }
      return bindings;
    } catch (SQLException e) {
      throw new IllegalStateException(
          "Failed to query appliance bindings from SQLite tenant database", e);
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
      throw new IllegalStateException("Failed to close SQLite tenant database connection", e);
    }
  }

  private static void setInstant(PreparedStatement statement, int index, Instant instant)
      throws SQLException {
    statement.setString(index, instant == null ? null : instant.toString());
  }

  private static TenantRecord mapTenant(ResultSet resultSet) throws SQLException {
    String tenantId = resultSet.getString("tenant_id");
    String displayName = resultSet.getString("display_name");
    String stateText = resultSet.getString("state");
    TenantState state = stateText == null ? null : TenantState.valueOf(stateText);
    Instant createdAt = parseInstant(resultSet.getString("created_at"));
    Instant updatedAt = parseInstant(resultSet.getString("updated_at"));
    return new TenantRecord(tenantId, displayName, state, createdAt, updatedAt);
  }

  private static ApplianceBinding mapBinding(ResultSet resultSet) throws SQLException {
    String applianceId = resultSet.getString("appliance_id");
    String tenantId = resultSet.getString("tenant_id");
    String credentialRef = resultSet.getString("credential_ref");
    Instant boundAt = parseInstant(resultSet.getString("bound_at"));
    return new ApplianceBinding(tenantId, applianceId, credentialRef, boundAt);
  }

  private static Instant parseInstant(String text) {
    return text == null ? null : Instant.parse(text);
  }
}
