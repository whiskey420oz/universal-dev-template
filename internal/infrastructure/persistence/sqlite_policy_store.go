package persistence

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"

	"aegis-core/internal/domain"
)

const policyColumns = "tenant_id, policy_id, version, action, indicator_ref, state"

const createPoliciesTableSQL = "CREATE TABLE IF NOT EXISTS policies(" +
	"tenant_id TEXT NOT NULL, " +
	"policy_id TEXT NOT NULL, " +
	"version TEXT NOT NULL, " +
	"action TEXT, " +
	"indicator_ref TEXT, " +
	"state TEXT, " +
	"PRIMARY KEY(tenant_id, policy_id, version))"

// idx_policies_single_deployed enforces the single-DEPLOYED invariant at the
// database level (ADR-0011 A7 remediation): at most one row may carry state
// 'DEPLOYED'. The service supersedes the displaced policy before saving the
// new one, so both Deploy and Rollback stay within the invariant.
const createSingleDeployedIndexSQL = "CREATE UNIQUE INDEX IF NOT EXISTS idx_policies_single_deployed" +
	" ON policies(state) WHERE state = 'DEPLOYED'"

const createRollbackPointerTableSQL = "CREATE TABLE IF NOT EXISTS policy_rollback_pointer(" +
	"singleton INTEGER PRIMARY KEY, " +
	"rollback_policy_id TEXT)"

const savePolicySQL = "INSERT INTO policies (" + policyColumns + ") VALUES (?, ?, ?, ?, ?, ?) " +
	"ON CONFLICT(tenant_id, policy_id, version) DO UPDATE SET " +
	"action = excluded.action, " +
	"indicator_ref = excluded.indicator_ref, " +
	"state = excluded.state"

const saveRollbackTargetSQL = "INSERT INTO policy_rollback_pointer (singleton, rollback_policy_id) VALUES (1, ?) " +
	"ON CONFLICT(singleton) DO UPDATE SET rollback_policy_id = excluded.rollback_policy_id"

const selectPolicySQL = "SELECT " + policyColumns +
	" FROM policies WHERE tenant_id = ? AND policy_id = ? AND version = ?"

const selectPolicyByPolicyIDSQL = "SELECT " + policyColumns +
	" FROM policies WHERE policy_id = ? ORDER BY rowid ASC LIMIT 1"

const selectPolicyVersionsSQL = "SELECT " + policyColumns +
	" FROM policies WHERE tenant_id = ? AND policy_id = ? ORDER BY rowid ASC"

const selectDeployedPolicySQL = "SELECT " + policyColumns +
	" FROM policies WHERE state = ? ORDER BY rowid ASC LIMIT 1"

const selectDeployedPolicyByTenantSQL = "SELECT " + policyColumns +
	" FROM policies WHERE state = ? AND tenant_id = ? ORDER BY rowid ASC LIMIT 1"

const selectRollbackTargetSQL = "SELECT rollback_policy_id FROM policy_rollback_pointer WHERE singleton = 1"

// SQLitePolicyStore is the SQLite-backed policy store: policy records keyed
// by (tenant_id, policy_id, version), the DEPLOYED record and the single
// global rollback target survive a restart. A partial unique index guarantees
// at most one DEPLOYED row exists.
type SQLitePolicyStore struct {
	mu     sync.Mutex
	db     *sql.DB
	closed bool
}

// NewSQLitePolicyStore opens (creating if needed) the SQLite database at
// dbFile and ensures the policy schema is at the supported version.
func NewSQLitePolicyStore(dbFile string) (*SQLitePolicyStore, error) {
	db, err := openSQLiteStore(dbFile, "policy", sqliteComponent{
		name: "policy",
		migrations: []sqliteMigration{
			{version: 1, statements: []string{
				createPoliciesTableSQL,
				createSingleDeployedIndexSQL,
				createRollbackPointerTableSQL,
			}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &SQLitePolicyStore{db: db}, nil
}

// Find returns the record stored under (tenantID, policyID, version), if one
// is stored. Blank components match nothing.
func (s *SQLitePolicyStore) Find(tenantID, policyID, version string) (domain.Policy, bool, error) {
	if blankText(tenantID) || blankText(policyID) || blankText(version) {
		return domain.Policy{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	policy, err := scanPolicyRow(s.db.QueryRow(selectPolicySQL, tenantID, policyID, version))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Policy{}, false, nil
	}
	if err != nil {
		return domain.Policy{}, false, sqliteStateError("failed to query policy from SQLite policy database", err)
	}
	return policy, true, nil
}

// FindByPolicyID returns the first-inserted record stored under policyID, if
// one is stored. A blank policy id matches nothing.
func (s *SQLitePolicyStore) FindByPolicyID(policyID string) (domain.Policy, bool, error) {
	if blankText(policyID) {
		return domain.Policy{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	policy, err := scanPolicyRow(s.db.QueryRow(selectPolicyByPolicyIDSQL, policyID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Policy{}, false, nil
	}
	if err != nil {
		return domain.Policy{}, false, sqliteStateError("failed to query policy from SQLite policy database", err)
	}
	return policy, true, nil
}

// Save inserts record under its composite key, or replaces the record already
// stored under that key in place, and returns it. A blank tenantID, policyID
// or version returns a domain.ValidationError; a second DEPLOYED record
// violates the single-DEPLOYED index and returns a domain.StateError.
func (s *SQLitePolicyStore) Save(record domain.Policy) (domain.Policy, error) {
	if err := requireNonBlankField(record.TenantID, "tenantId"); err != nil {
		return domain.Policy{}, err
	}
	if err := requireNonBlankField(record.PolicyID, "policyId"); err != nil {
		return domain.Policy{}, err
	}
	if err := requireNonBlankField(record.Version, "version"); err != nil {
		return domain.Policy{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.db.Exec(
		savePolicySQL,
		record.TenantID,
		record.PolicyID,
		record.Version,
		nullableText(record.Action),
		nullableText(record.IndicatorRef),
		nullableText(string(record.State)),
	); err != nil {
		return domain.Policy{}, sqliteStateError("failed to save policy into SQLite policy database", err)
	}
	return record, nil
}

// ListVersions returns all versions of policyID stored under tenantID in
// insertion order, as a defensive copy; blank components match nothing.
func (s *SQLitePolicyStore) ListVersions(tenantID, policyID string) ([]domain.Policy, error) {
	versions := make([]domain.Policy, 0)
	if blankText(tenantID) || blankText(policyID) {
		return versions, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(selectPolicyVersionsSQL, tenantID, policyID)
	if err != nil {
		return nil, sqliteStateError("failed to query policies from SQLite policy database", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		policy, err := scanPolicyRow(rows)
		if err != nil {
			return nil, sqliteStateError("failed to query policies from SQLite policy database", err)
		}
		versions = append(versions, policy)
	}
	if err := rows.Err(); err != nil {
		return nil, sqliteStateError("failed to query policies from SQLite policy database", err)
	}
	return versions, nil
}

// FindDeployed returns the first DEPLOYED record in insertion order, if one is
// stored.
func (s *SQLitePolicyStore) FindDeployed() (domain.Policy, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	policy, err := scanPolicyRow(s.db.QueryRow(selectDeployedPolicySQL, string(domain.PolicyStateDeployed)))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Policy{}, false, nil
	}
	if err != nil {
		return domain.Policy{}, false, sqliteStateError("failed to query policies from SQLite policy database", err)
	}
	return policy, true, nil
}

// FindDeployedByTenant returns the first DEPLOYED record belonging to tenantID
// in insertion order, if one is stored. A blank tenant id matches nothing.
func (s *SQLitePolicyStore) FindDeployedByTenant(tenantID string) (domain.Policy, bool, error) {
	if blankText(tenantID) {
		return domain.Policy{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	policy, err := scanPolicyRow(s.db.QueryRow(
		selectDeployedPolicyByTenantSQL,
		string(domain.PolicyStateDeployed),
		tenantID,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Policy{}, false, nil
	}
	if err != nil {
		return domain.Policy{}, false, sqliteStateError("failed to query policies from SQLite policy database", err)
	}
	return policy, true, nil
}

// FindRollbackTargetID returns the single global rollback target policy id, or
// "" when none is known.
func (s *SQLitePolicyStore) FindRollbackTargetID() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var targetID sql.NullString
	err := s.db.QueryRow(selectRollbackTargetSQL).Scan(&targetID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", sqliteStateError("failed to query policies from SQLite policy database", err)
	}
	if blankText(targetID.String) {
		return "", nil
	}
	return targetID.String, nil
}

// SaveRollbackTargetID stores policyID as the single global rollback target,
// replacing any previously stored one; a blank policyID clears the target.
func (s *SQLitePolicyStore) SaveRollbackTargetID(policyID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var target any
	if !blankText(policyID) {
		target = policyID
	}
	if _, err := s.db.Exec(saveRollbackTargetSQL, target); err != nil {
		return sqliteStateError("failed to save policy into SQLite policy database", err)
	}
	return nil
}

// Close closes the underlying connection. Idempotent: subsequent calls are
// no-ops.
func (s *SQLitePolicyStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("failed to close SQLite policy database connection: %w", err)
	}
	return nil
}

func requireNonBlankField(value, fieldName string) error {
	if blankText(value) {
		return domain.NewValidationError("%s must not be null or blank", fieldName)
	}
	return nil
}

func scanPolicyRow(scanner rowScanner) (domain.Policy, error) {
	var (
		tenantID     sql.NullString
		policyID     sql.NullString
		version      sql.NullString
		action       sql.NullString
		indicatorRef sql.NullString
		state        sql.NullString
	)
	if err := scanner.Scan(&tenantID, &policyID, &version, &action, &indicatorRef, &state); err != nil {
		return domain.Policy{}, err
	}
	return domain.Policy{
		PolicyID:     policyID.String,
		Version:      version.String,
		Action:       action.String,
		IndicatorRef: indicatorRef.String,
		State:        domain.PolicyState(state.String),
		TenantID:     tenantID.String,
	}, nil
}
