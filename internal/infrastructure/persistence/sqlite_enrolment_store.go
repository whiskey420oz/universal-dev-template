package persistence

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"

	"aegis-core/internal/domain"
)

const enrolmentColumns = "endpoint_id, agent_name, state, last_seen_at, credential_ref, tenant_id"

const createEnrolmentsTableSQL = "CREATE TABLE IF NOT EXISTS enrolments(" +
	"endpoint_id TEXT PRIMARY KEY, " +
	"agent_name TEXT, " +
	"state TEXT, " +
	"last_seen_at TEXT, " +
	"credential_ref TEXT, " +
	"tenant_id TEXT)"

const createEnrolmentsTenantIndexSQL = "CREATE INDEX IF NOT EXISTS idx_enrolments_tenant_id ON enrolments(tenant_id)"

const saveEnrolmentSQL = "INSERT INTO enrolments (" + enrolmentColumns + ") VALUES (?, ?, ?, ?, ?, ?) " +
	"ON CONFLICT(endpoint_id) DO UPDATE SET " +
	"agent_name = excluded.agent_name, " +
	"state = excluded.state, " +
	"last_seen_at = excluded.last_seen_at, " +
	"credential_ref = excluded.credential_ref, " +
	"tenant_id = excluded.tenant_id"

const selectEnrolmentSQL = "SELECT " + enrolmentColumns + " FROM enrolments WHERE endpoint_id = ?"
const selectEnrolmentsByTenantSQL = "SELECT " + enrolmentColumns +
	" FROM enrolments WHERE tenant_id = ? ORDER BY rowid ASC"
const selectAllEnrolmentsSQL = "SELECT " + enrolmentColumns + " FROM enrolments ORDER BY rowid ASC"

// SQLiteEnrolmentStore is the SQLite-backed enrolment store: records survive a
// restart keyed by endpoint_id alone (global keying mirroring the service) in
// insertion order, with tenant_id indexed for the per-tenant listing.
type SQLiteEnrolmentStore struct {
	mu     sync.Mutex
	db     *sql.DB
	closed bool
}

// NewSQLiteEnrolmentStore opens (creating if needed) the SQLite database at
// dbFile and ensures the enrolment schema is at the supported version.
func NewSQLiteEnrolmentStore(dbFile string) (*SQLiteEnrolmentStore, error) {
	db, err := openSQLiteStore(dbFile, "enrolment", sqliteComponent{
		name: "enrolment",
		migrations: []sqliteMigration{
			{version: 1, statements: []string{createEnrolmentsTableSQL, createEnrolmentsTenantIndexSQL}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &SQLiteEnrolmentStore{db: db}, nil
}

// FindByEndpointID returns the record stored under endpointID, if one is
// stored. A blank endpoint id matches nothing.
func (s *SQLiteEnrolmentStore) FindByEndpointID(endpointID string) (domain.EnrolmentRecord, bool, error) {
	if blankText(endpointID) {
		return domain.EnrolmentRecord{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	record, err := scanEnrolmentRow(s.db.QueryRow(selectEnrolmentSQL, endpointID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.EnrolmentRecord{}, false, nil
	}
	if err != nil {
		return domain.EnrolmentRecord{}, false, sqliteStateError("failed to query enrolment from SQLite enrolment database", err)
	}
	return record, true, nil
}

// Save inserts record under its endpoint id, or replaces the record already
// stored under that id in place, and returns it. A blank endpoint id returns a
// domain.ValidationError.
func (s *SQLiteEnrolmentStore) Save(record domain.EnrolmentRecord) (domain.EnrolmentRecord, error) {
	if err := requireNonBlankField(record.EndpointID, "endpointId"); err != nil {
		return domain.EnrolmentRecord{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.db.Exec(
		saveEnrolmentSQL,
		record.EndpointID,
		nullableText(record.AgentName),
		nullableText(string(record.State)),
		formatInstant(record.LastSeenAt),
		nullableText(record.CredentialRef),
		nullableText(record.TenantID),
	); err != nil {
		return domain.EnrolmentRecord{}, sqliteStateError("failed to save enrolment into SQLite enrolment database", err)
	}
	return record, nil
}

// FindByTenant returns all records belonging to tenantID in insertion order,
// as a defensive copy; a blank tenant matches nothing.
func (s *SQLiteEnrolmentStore) FindByTenant(tenantID string) ([]domain.EnrolmentRecord, error) {
	matches := make([]domain.EnrolmentRecord, 0)
	if blankText(tenantID) {
		return matches, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(selectEnrolmentsByTenantSQL, tenantID)
	if err != nil {
		return nil, sqliteStateError("failed to query enrolments by tenant from SQLite enrolment database", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		record, err := scanEnrolmentRow(rows)
		if err != nil {
			return nil, sqliteStateError("failed to query enrolments by tenant from SQLite enrolment database", err)
		}
		matches = append(matches, record)
	}
	if err := rows.Err(); err != nil {
		return nil, sqliteStateError("failed to query enrolments by tenant from SQLite enrolment database", err)
	}
	return matches, nil
}

// FindAll returns a copy of all stored records in insertion order.
func (s *SQLiteEnrolmentStore) FindAll() ([]domain.EnrolmentRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(selectAllEnrolmentsSQL)
	if err != nil {
		return nil, sqliteStateError("failed to query enrolments from SQLite enrolment database", err)
	}
	defer func() { _ = rows.Close() }()
	records := make([]domain.EnrolmentRecord, 0)
	for rows.Next() {
		record, err := scanEnrolmentRow(rows)
		if err != nil {
			return nil, sqliteStateError("failed to query enrolments from SQLite enrolment database", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return nil, sqliteStateError("failed to query enrolments from SQLite enrolment database", err)
	}
	return records, nil
}

// Close closes the underlying connection. Idempotent: subsequent calls are
// no-ops.
func (s *SQLiteEnrolmentStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("failed to close SQLite enrolment database connection: %w", err)
	}
	return nil
}

func scanEnrolmentRow(scanner rowScanner) (domain.EnrolmentRecord, error) {
	var (
		endpointID    sql.NullString
		agentName     sql.NullString
		state         sql.NullString
		lastSeenAt    sql.NullString
		credentialRef sql.NullString
		tenantID      sql.NullString
	)
	if err := scanner.Scan(
		&endpointID, &agentName, &state, &lastSeenAt, &credentialRef, &tenantID,
	); err != nil {
		return domain.EnrolmentRecord{}, err
	}
	lastSeen, err := parseTableInstant(lastSeenAt, "enrolments")
	if err != nil {
		return domain.EnrolmentRecord{}, err
	}
	return domain.EnrolmentRecord{
		EndpointID:    endpointID.String,
		AgentName:     agentName.String,
		State:         domain.EnrolmentState(state.String),
		LastSeenAt:    lastSeen,
		CredentialRef: credentialRef.String,
		TenantID:      tenantID.String,
	}, nil
}
