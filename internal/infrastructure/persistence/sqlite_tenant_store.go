package persistence

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"

	"aegis-core/internal/domain"
)

const tenantColumns = "tenant_id, display_name, state, created_at, updated_at"
const bindingColumns = "appliance_id, tenant_id, credential_ref, bound_at"

const createTenantsTableSQL = "CREATE TABLE IF NOT EXISTS tenants(" +
	"tenant_id TEXT PRIMARY KEY, " +
	"display_name TEXT, " +
	"state TEXT, " +
	"created_at TEXT, " +
	"updated_at TEXT)"

const createBindingsTableSQL = "CREATE TABLE IF NOT EXISTS appliance_bindings(" +
	"appliance_id TEXT PRIMARY KEY, " +
	"tenant_id TEXT NOT NULL, " +
	"credential_ref TEXT, " +
	"bound_at TEXT)"

const saveTenantSQL = "INSERT INTO tenants (" + tenantColumns + ") VALUES (?, ?, ?, ?, ?) " +
	"ON CONFLICT(tenant_id) DO UPDATE SET " +
	"display_name = excluded.display_name, " +
	"state = excluded.state, " +
	"created_at = excluded.created_at, " +
	"updated_at = excluded.updated_at"

const saveBindingSQL = "INSERT INTO appliance_bindings (" + bindingColumns + ") VALUES (?, ?, ?, ?) " +
	"ON CONFLICT(appliance_id) DO UPDATE SET " +
	"tenant_id = excluded.tenant_id, " +
	"credential_ref = excluded.credential_ref, " +
	"bound_at = excluded.bound_at"

const selectTenantSQL = "SELECT " + tenantColumns + " FROM tenants WHERE tenant_id = ?"
const selectBindingSQL = "SELECT " + bindingColumns + " FROM appliance_bindings WHERE appliance_id = ?"
const deleteBindingSQL = "DELETE FROM appliance_bindings WHERE appliance_id = ?"
const selectAllTenantsSQL = "SELECT " + tenantColumns + " FROM tenants ORDER BY rowid ASC"
const selectAllBindingsSQL = "SELECT " + bindingColumns + " FROM appliance_bindings ORDER BY rowid ASC"

// SQLiteTenantStore is the SQLite-backed tenant store: tenants and appliance
// bindings survive a restart. Tenants are keyed by tenant_id and bindings by
// appliance_id (one tenant per appliance), listed in rowid insertion order;
// upserts replace rows in place.
type SQLiteTenantStore struct {
	mu     sync.Mutex
	db     *sql.DB
	closed bool
}

// NewSQLiteTenantStore opens (creating if needed) the SQLite database at
// dbFile and ensures the tenant schema is at the supported version.
func NewSQLiteTenantStore(dbFile string) (*SQLiteTenantStore, error) {
	db, err := openSQLiteStore(dbFile, "tenant", sqliteComponent{
		name: "tenant",
		migrations: []sqliteMigration{
			{version: 1, statements: []string{createTenantsTableSQL, createBindingsTableSQL}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &SQLiteTenantStore{db: db}, nil
}

// FindTenant returns the tenant stored under tenantID, if one is stored. A
// blank tenant id matches nothing.
func (s *SQLiteTenantStore) FindTenant(tenantID string) (domain.TenantRecord, bool, error) {
	if blankText(tenantID) {
		return domain.TenantRecord{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	record, err := scanTenantRow(s.db.QueryRow(selectTenantSQL, tenantID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.TenantRecord{}, false, nil
	}
	if err != nil {
		return domain.TenantRecord{}, false, sqliteStateError("failed to query tenant from SQLite tenant database", err)
	}
	return record, true, nil
}

// SaveTenant inserts record under its tenant id, or replaces the tenant
// already stored under that id in place, and returns it.
func (s *SQLiteTenantStore) SaveTenant(record domain.TenantRecord) (domain.TenantRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.db.Exec(
		saveTenantSQL,
		record.TenantID,
		nullableText(record.DisplayName),
		nullableText(string(record.State)),
		formatInstant(record.CreatedAt),
		formatInstant(record.UpdatedAt),
	); err != nil {
		return domain.TenantRecord{}, sqliteStateError("failed to save tenant into SQLite tenant database", err)
	}
	return record, nil
}

// FindBindingByApplianceID returns the binding stored under applianceID, if
// one is stored. A blank appliance id matches nothing.
func (s *SQLiteTenantStore) FindBindingByApplianceID(applianceID string) (domain.ApplianceBinding, bool, error) {
	if blankText(applianceID) {
		return domain.ApplianceBinding{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	binding, err := scanBindingRow(s.db.QueryRow(selectBindingSQL, applianceID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ApplianceBinding{}, false, nil
	}
	if err != nil {
		return domain.ApplianceBinding{}, false, sqliteStateError("failed to query appliance binding from SQLite tenant database", err)
	}
	return binding, true, nil
}

// SaveBinding inserts binding under its appliance id, or replaces the binding
// already stored under that appliance id in place, and returns it.
func (s *SQLiteTenantStore) SaveBinding(binding domain.ApplianceBinding) (domain.ApplianceBinding, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.db.Exec(
		saveBindingSQL,
		binding.ApplianceID,
		binding.TenantID,
		nullableText(binding.CredentialRef),
		formatInstant(binding.BoundAt),
	); err != nil {
		return domain.ApplianceBinding{}, sqliteStateError("failed to save appliance binding into SQLite tenant database", err)
	}
	return binding, nil
}

// DeleteBinding removes and returns the binding stored under applianceID, or
// false when no such binding exists (including a blank appliance id).
func (s *SQLiteTenantStore) DeleteBinding(applianceID string) (domain.ApplianceBinding, bool, error) {
	if blankText(applianceID) {
		return domain.ApplianceBinding{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	binding, err := scanBindingRow(s.db.QueryRow(selectBindingSQL, applianceID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ApplianceBinding{}, false, nil
	}
	if err != nil {
		return domain.ApplianceBinding{}, false, sqliteStateError("failed to delete appliance binding from SQLite tenant database", err)
	}
	if _, err := s.db.Exec(deleteBindingSQL, applianceID); err != nil {
		return domain.ApplianceBinding{}, false, sqliteStateError("failed to delete appliance binding from SQLite tenant database", err)
	}
	return binding, true, nil
}

// FindAllTenants returns a copy of all stored tenants in insertion order.
func (s *SQLiteTenantStore) FindAllTenants() ([]domain.TenantRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(selectAllTenantsSQL)
	if err != nil {
		return nil, sqliteStateError("failed to query tenants from SQLite tenant database", err)
	}
	defer func() { _ = rows.Close() }()
	tenants := make([]domain.TenantRecord, 0)
	for rows.Next() {
		tenant, err := scanTenantRow(rows)
		if err != nil {
			return nil, sqliteStateError("failed to query tenants from SQLite tenant database", err)
		}
		tenants = append(tenants, tenant)
	}
	if err := rows.Err(); err != nil {
		return nil, sqliteStateError("failed to query tenants from SQLite tenant database", err)
	}
	return tenants, nil
}

// FindAllBindings returns a copy of all stored appliance bindings in insertion
// order.
func (s *SQLiteTenantStore) FindAllBindings() ([]domain.ApplianceBinding, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(selectAllBindingsSQL)
	if err != nil {
		return nil, sqliteStateError("failed to query appliance bindings from SQLite tenant database", err)
	}
	defer func() { _ = rows.Close() }()
	bindings := make([]domain.ApplianceBinding, 0)
	for rows.Next() {
		binding, err := scanBindingRow(rows)
		if err != nil {
			return nil, sqliteStateError("failed to query appliance bindings from SQLite tenant database", err)
		}
		bindings = append(bindings, binding)
	}
	if err := rows.Err(); err != nil {
		return nil, sqliteStateError("failed to query appliance bindings from SQLite tenant database", err)
	}
	return bindings, nil
}

// Close closes the underlying connection. Idempotent: subsequent calls are
// no-ops.
func (s *SQLiteTenantStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("failed to close SQLite tenant database connection: %w", err)
	}
	return nil
}

func scanTenantRow(scanner rowScanner) (domain.TenantRecord, error) {
	var (
		tenantID    sql.NullString
		displayName sql.NullString
		state       sql.NullString
		createdAt   sql.NullString
		updatedAt   sql.NullString
	)
	if err := scanner.Scan(&tenantID, &displayName, &state, &createdAt, &updatedAt); err != nil {
		return domain.TenantRecord{}, err
	}
	created, err := parseTableInstant(createdAt, "tenants")
	if err != nil {
		return domain.TenantRecord{}, err
	}
	updated, err := parseTableInstant(updatedAt, "tenants")
	if err != nil {
		return domain.TenantRecord{}, err
	}
	return domain.TenantRecord{
		TenantID:    tenantID.String,
		DisplayName: displayName.String,
		State:       domain.TenantState(state.String),
		CreatedAt:   created,
		UpdatedAt:   updated,
	}, nil
}

func scanBindingRow(scanner rowScanner) (domain.ApplianceBinding, error) {
	var (
		applianceID   sql.NullString
		tenantID      sql.NullString
		credentialRef sql.NullString
		boundAt       sql.NullString
	)
	if err := scanner.Scan(&applianceID, &tenantID, &credentialRef, &boundAt); err != nil {
		return domain.ApplianceBinding{}, err
	}
	bound, err := parseTableInstant(boundAt, "appliance_bindings")
	if err != nil {
		return domain.ApplianceBinding{}, err
	}
	return domain.ApplianceBinding{
		TenantID:      tenantID.String,
		ApplianceID:   applianceID.String,
		CredentialRef: credentialRef.String,
		BoundAt:       bound,
	}, nil
}
