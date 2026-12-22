package persistence

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"

	"aegis-core/internal/domain"
)

const incidentColumns = "incident_id, tenant_id, group_key, state, assignee, created_at, updated_at"

const createIncidentsTableSQL = "CREATE TABLE IF NOT EXISTS incidents(" +
	"incident_id TEXT PRIMARY KEY, " +
	"tenant_id TEXT, " +
	"group_key TEXT, " +
	"state TEXT, " +
	"assignee TEXT, " +
	"created_at TEXT, " +
	"updated_at TEXT)"

const createIncidentsTenantIndexSQL = "CREATE INDEX IF NOT EXISTS idx_incidents_tenant_id ON incidents(tenant_id)"

const createIncidentConstituentsTableSQL = "CREATE TABLE IF NOT EXISTS incident_constituents(" +
	"incident_id TEXT, " +
	"position INTEGER, " +
	"event_id TEXT, " +
	"PRIMARY KEY(incident_id, position))"

const createIncidentReasonsTableSQL = "CREATE TABLE IF NOT EXISTS incident_reasons(" +
	"incident_id TEXT, " +
	"position INTEGER, " +
	"reason TEXT, " +
	"PRIMARY KEY(incident_id, position))"

const saveIncidentSQL = "INSERT INTO incidents (" + incidentColumns + ") VALUES (?, ?, ?, ?, ?, ?, ?) " +
	"ON CONFLICT(incident_id) DO UPDATE SET " +
	"tenant_id = excluded.tenant_id, " +
	"group_key = excluded.group_key, " +
	"state = excluded.state, " +
	"assignee = excluded.assignee, " +
	"created_at = excluded.created_at, " +
	"updated_at = excluded.updated_at"

const selectIncidentSQL = "SELECT " + incidentColumns + " FROM incidents WHERE incident_id = ?"
const selectIncidentsByTenantSQL = "SELECT " + incidentColumns +
	" FROM incidents WHERE tenant_id = ? ORDER BY rowid ASC"
const countIncidentsSQL = "SELECT COUNT(*) FROM incidents"

const deleteIncidentConstituentsSQL = "DELETE FROM incident_constituents WHERE incident_id = ?"
const insertIncidentConstituentSQL = "INSERT INTO incident_constituents (incident_id, position, event_id) VALUES (?, ?, ?)"
const selectIncidentConstituentsSQL = "SELECT event_id FROM incident_constituents WHERE incident_id = ? ORDER BY position ASC"

const deleteIncidentReasonsSQL = "DELETE FROM incident_reasons WHERE incident_id = ?"
const insertIncidentReasonSQL = "INSERT INTO incident_reasons (incident_id, position, reason) VALUES (?, ?, ?)"
const selectIncidentReasonsSQL = "SELECT reason FROM incident_reasons WHERE incident_id = ? ORDER BY position ASC"

// SQLiteIncidentStore is the SQLite-backed incident store: records survive a
// restart keyed by incident_id alone in insertion order. Constituent event ids
// and reasons live in child tables keyed by (incident_id, position), replaced
// together with the main row in one transaction so no stale child rows remain.
type SQLiteIncidentStore struct {
	mu     sync.Mutex
	db     *sql.DB
	closed bool
}

// NewSQLiteIncidentStore opens (creating if needed) the SQLite database at
// dbFile and ensures the incident schema is at the supported version.
func NewSQLiteIncidentStore(dbFile string) (*SQLiteIncidentStore, error) {
	db, err := openSQLiteStore(dbFile, "incident", sqliteComponent{
		name: "incident",
		migrations: []sqliteMigration{
			{version: 1, statements: []string{
				createIncidentsTableSQL,
				createIncidentsTenantIndexSQL,
				createIncidentConstituentsTableSQL,
				createIncidentReasonsTableSQL,
			}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &SQLiteIncidentStore{db: db}, nil
}

// FindByIncidentID returns the record stored under incidentID, if one is
// stored. A blank incident id matches nothing.
func (s *SQLiteIncidentStore) FindByIncidentID(incidentID string) (domain.IncidentRecord, bool, error) {
	if blankText(incidentID) {
		return domain.IncidentRecord{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	record, err := scanIncidentRow(s.db.QueryRow(selectIncidentSQL, incidentID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.IncidentRecord{}, false, nil
	}
	if err != nil {
		return domain.IncidentRecord{}, false, sqliteStateError("failed to query incident from SQLite incident database", err)
	}
	complete, found, err := s.withChildren(record)
	if err != nil {
		return domain.IncidentRecord{}, false, err
	}
	return complete, found, nil
}

// Save inserts record under its incident id, or replaces the record already
// stored under that id in place, and returns it. The main row and its child
// lists are replaced in one transaction. A blank incident id returns a
// domain.ValidationError.
func (s *SQLiteIncidentStore) Save(record domain.IncidentRecord) (domain.IncidentRecord, error) {
	if err := requireNonBlankField(record.IncidentID, "incidentId"); err != nil {
		return domain.IncidentRecord{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return domain.IncidentRecord{}, sqliteStateError("failed to save incident into SQLite incident database", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(
		saveIncidentSQL,
		record.IncidentID,
		nullableText(record.TenantID),
		nullableText(record.GroupKey),
		nullableText(string(record.State)),
		nullableText(record.Assignee),
		formatInstant(record.CreatedAt),
		formatInstant(record.UpdatedAt),
	); err != nil {
		return domain.IncidentRecord{}, sqliteStateError("failed to save incident into SQLite incident database", err)
	}
	if _, err := tx.Exec(deleteIncidentConstituentsSQL, record.IncidentID); err != nil {
		return domain.IncidentRecord{}, sqliteStateError("failed to save incident into SQLite incident database", err)
	}
	for position, eventID := range record.ConstituentEventIDs {
		if _, err := tx.Exec(insertIncidentConstituentSQL, record.IncidentID, position, eventID); err != nil {
			return domain.IncidentRecord{}, sqliteStateError("failed to save incident into SQLite incident database", err)
		}
	}
	if _, err := tx.Exec(deleteIncidentReasonsSQL, record.IncidentID); err != nil {
		return domain.IncidentRecord{}, sqliteStateError("failed to save incident into SQLite incident database", err)
	}
	for position, reason := range record.Reasons {
		if _, err := tx.Exec(insertIncidentReasonSQL, record.IncidentID, position, reason); err != nil {
			return domain.IncidentRecord{}, sqliteStateError("failed to save incident into SQLite incident database", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return domain.IncidentRecord{}, sqliteStateError("failed to save incident into SQLite incident database", err)
	}
	copied := record.Clone()
	return copied, nil
}

// FindByTenant returns all records belonging to tenantID in insertion order,
// as a defensive copy; a blank tenant matches nothing.
func (s *SQLiteIncidentStore) FindByTenant(tenantID string) ([]domain.IncidentRecord, error) {
	matches := make([]domain.IncidentRecord, 0)
	if blankText(tenantID) {
		return matches, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(selectIncidentsByTenantSQL, tenantID)
	if err != nil {
		return nil, sqliteStateError("failed to query incidents by tenant from SQLite incident database", err)
	}
	mainRows := make([]domain.IncidentRecord, 0)
	for rows.Next() {
		record, err := scanIncidentRow(rows)
		if err != nil {
			_ = rows.Close()
			return nil, sqliteStateError("failed to query incidents by tenant from SQLite incident database", err)
		}
		mainRows = append(mainRows, record)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, sqliteStateError("failed to query incidents by tenant from SQLite incident database", err)
	}
	if err := rows.Close(); err != nil {
		return nil, sqliteStateError("failed to query incidents by tenant from SQLite incident database", err)
	}
	for _, mainRow := range mainRows {
		complete, found, err := s.withChildren(mainRow)
		if err != nil {
			return nil, err
		}
		if !found {
			continue
		}
		matches = append(matches, complete)
	}
	return matches, nil
}

// CountAll returns the total number of stored records across all tenants.
func (s *SQLiteIncidentStore) CountAll() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var count int
	if err := s.db.QueryRow(countIncidentsSQL).Scan(&count); err != nil {
		return 0, sqliteStateError("failed to count incidents in SQLite incident database", err)
	}
	return count, nil
}

// Close closes the underlying connection. Idempotent: subsequent calls are
// no-ops.
func (s *SQLiteIncidentStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("failed to close SQLite incident database connection: %w", err)
	}
	return nil
}

func (s *SQLiteIncidentStore) withChildren(mainRow domain.IncidentRecord) (domain.IncidentRecord, bool, error) {
	constituents, err := s.loadConstituentEventIDs(mainRow.IncidentID)
	if err != nil {
		return domain.IncidentRecord{}, false, sqliteStateError(
			"failed to query incident from SQLite incident database", err)
	}
	reasons, err := s.loadReasons(mainRow.IncidentID)
	if err != nil {
		return domain.IncidentRecord{}, false, sqliteStateError(
			"failed to query incident from SQLite incident database", err)
	}
	return domain.NewIncidentRecord(
		mainRow.IncidentID,
		mainRow.TenantID,
		mainRow.GroupKey,
		constituents,
		reasons,
		mainRow.State,
		mainRow.Assignee,
		mainRow.CreatedAt,
		mainRow.UpdatedAt,
	), true, nil
}

func (s *SQLiteIncidentStore) loadConstituentEventIDs(incidentID string) ([]string, error) {
	rows, err := s.db.Query(selectIncidentConstituentsSQL, incidentID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	eventIDs := make([]string, 0)
	for rows.Next() {
		var eventID sql.NullString
		if err := rows.Scan(&eventID); err != nil {
			return nil, err
		}
		eventIDs = append(eventIDs, eventID.String)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return eventIDs, nil
}

func (s *SQLiteIncidentStore) loadReasons(incidentID string) ([]string, error) {
	rows, err := s.db.Query(selectIncidentReasonsSQL, incidentID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	reasons := make([]string, 0)
	for rows.Next() {
		var reason sql.NullString
		if err := rows.Scan(&reason); err != nil {
			return nil, err
		}
		reasons = append(reasons, reason.String)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return reasons, nil
}

func scanIncidentRow(scanner rowScanner) (domain.IncidentRecord, error) {
	var (
		incidentID sql.NullString
		tenantID   sql.NullString
		groupKey   sql.NullString
		state      sql.NullString
		assignee   sql.NullString
		createdAt  sql.NullString
		updatedAt  sql.NullString
	)
	if err := scanner.Scan(
		&incidentID, &tenantID, &groupKey, &state, &assignee, &createdAt, &updatedAt,
	); err != nil {
		return domain.IncidentRecord{}, err
	}
	created, err := parseTableInstant(createdAt, "incidents")
	if err != nil {
		return domain.IncidentRecord{}, err
	}
	updated, err := parseTableInstant(updatedAt, "incidents")
	if err != nil {
		return domain.IncidentRecord{}, err
	}
	return domain.IncidentRecord{
		IncidentID: incidentID.String,
		TenantID:   tenantID.String,
		GroupKey:   groupKey.String,
		State:      domain.IncidentState(state.String),
		Assignee:   assignee.String,
		CreatedAt:  created,
		UpdatedAt:  updated,
	}, nil
}
