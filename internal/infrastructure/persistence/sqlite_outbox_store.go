package persistence

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"

	"aegis-core/internal/domain"
)

const outboxColumns = "message_id, tenant_id, event_id, payload_json, state, attempts, last_error," +
	" enqueued_at, updated_at"

const createOutboxTableSQL = "CREATE TABLE IF NOT EXISTS outbox(" +
	"seq INTEGER PRIMARY KEY AUTOINCREMENT, " +
	"message_id TEXT NOT NULL UNIQUE, " +
	"tenant_id TEXT NOT NULL, " +
	"event_id TEXT NOT NULL, " +
	"payload_json TEXT, " +
	"state TEXT, " +
	"attempts INTEGER, " +
	"last_error TEXT, " +
	"enqueued_at TEXT, " +
	"updated_at TEXT, " +
	"UNIQUE(tenant_id, event_id))"

const insertOutboxSQL = "INSERT INTO outbox (" + outboxColumns + ") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)"

const updateOutboxSQL = "UPDATE outbox SET tenant_id = ?, event_id = ?, payload_json = ?, state = ?," +
	" attempts = ?, last_error = ?, enqueued_at = ?, updated_at = ? WHERE message_id = ?"

const selectOutboxByTenantAndEventSQL = "SELECT " + outboxColumns +
	" FROM outbox WHERE tenant_id = ? AND event_id = ? ORDER BY seq ASC LIMIT 1"

const selectOutboxByMessageIDSQL = "SELECT " + outboxColumns +
	" FROM outbox WHERE message_id = ? ORDER BY seq ASC LIMIT 1"

const selectOutboxByTenantAndStateSQL = "SELECT " + outboxColumns +
	" FROM outbox WHERE tenant_id = ? AND state = ? ORDER BY seq ASC"

const selectOutboxByStateSQL = "SELECT " + outboxColumns +
	" FROM outbox WHERE state = ? ORDER BY seq ASC"

const countOutboxSQL = "SELECT COUNT(*) FROM outbox"

// SQLiteOutboxStore is the SQLite-backed outbox store: queued records survive
// a restart, so a (tenantId, eventId) pair is deduped and a QUEUED record
// remains flushable across process restarts.
//
// The outbox table keys records by message_id (unique) with a UNIQUE
// constraint on (tenant_id, event_id) and orders rows by the autoincrement seq
// column, which gives the insertion order the OutboxStore port promises.
// Every SQL failure surfaces as a domain.StateError wrapping the SQLite error;
// Update of an unknown message id returns a domain.ValidationError.
type SQLiteOutboxStore struct {
	mu     sync.Mutex
	db     *sql.DB
	closed bool
}

// NewSQLiteOutboxStore opens (creating if needed) the SQLite database at
// dbFile and ensures the outbox schema is at the supported version.
func NewSQLiteOutboxStore(dbFile string) (*SQLiteOutboxStore, error) {
	db, err := openSQLiteStore(dbFile, "outbox", outboxMigration())
	if err != nil {
		return nil, err
	}
	return &SQLiteOutboxStore{db: db}, nil
}

func outboxMigration() sqliteComponent {
	return sqliteComponent{
		name: "outbox",
		migrations: []sqliteMigration{
			{version: 1, statements: []string{createOutboxTableSQL}},
		},
	}
}

// FindByTenantAndEvent returns the record for the exact (tenantID, eventID)
// pair, if one is stored. A blank tenant or event id matches nothing.
func (s *SQLiteOutboxStore) FindByTenantAndEvent(tenantID, eventID string) (domain.OutboxRecord, bool, error) {
	if blankText(tenantID) || blankText(eventID) {
		return domain.OutboxRecord{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	record, err := scanOutboxRecord(s.db.QueryRow(selectOutboxByTenantAndEventSQL, tenantID, eventID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.OutboxRecord{}, false, nil
	}
	if err != nil {
		return domain.OutboxRecord{}, false, sqliteStateError("failed to query outbox record from SQLite outbox database", err)
	}
	return record, true, nil
}

// FindByMessageID returns the record stored under messageID, if one is stored.
// A blank message id matches nothing.
func (s *SQLiteOutboxStore) FindByMessageID(messageID string) (domain.OutboxRecord, bool, error) {
	if blankText(messageID) {
		return domain.OutboxRecord{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	record, err := scanOutboxRecord(s.db.QueryRow(selectOutboxByMessageIDSQL, messageID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.OutboxRecord{}, false, nil
	}
	if err != nil {
		return domain.OutboxRecord{}, false, sqliteStateError("failed to query outbox record from SQLite outbox database", err)
	}
	return record, true, nil
}

// Insert stores record as-is at the next insertion-order position and returns
// it. A duplicate message id or (tenantId, eventId) pair violates a SQLite
// UNIQUE constraint and surfaces as a domain.StateError.
func (s *SQLiteOutboxStore) Insert(record domain.OutboxRecord) (domain.OutboxRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.db.Exec(insertOutboxSQL, outboxArgs(record)...); err != nil {
		return domain.OutboxRecord{}, sqliteStateError("failed to insert outbox record into SQLite outbox database", err)
	}
	return record, nil
}

// Update replaces the record stored under record.MessageID, keeping its
// insertion-order position. An unknown message id returns a
// domain.ValidationError; a duplicate (tenantId, eventId) pair returns a
// domain.StateError.
func (s *SQLiteOutboxStore) Update(record domain.OutboxRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	result, err := s.db.Exec(
		updateOutboxSQL,
		record.TenantID,
		record.EventID,
		nullableText(record.PayloadJSON),
		nullableText(string(record.State)),
		record.Attempts,
		nullableText(record.LastError),
		formatInstant(record.EnqueuedAt),
		formatInstant(record.UpdatedAt),
		record.MessageID,
	)
	if err != nil {
		return sqliteStateError("failed to update outbox record in SQLite outbox database", err)
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return sqliteStateError("failed to update outbox record in SQLite outbox database", err)
	}
	if updated == 0 {
		return domain.NewValidationError("unknown messageId: %s", record.MessageID)
	}
	return nil
}

// FindByTenantAndState returns a copy of the tenantID records in state, in
// insertion order. A blank tenant or blank state matches nothing (fail-closed).
func (s *SQLiteOutboxStore) FindByTenantAndState(tenantID string, state domain.OutboxState) ([]domain.OutboxRecord, error) {
	matches := make([]domain.OutboxRecord, 0)
	if blankText(tenantID) || blankText(string(state)) {
		return matches, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(selectOutboxByTenantAndStateSQL, tenantID, string(state))
	if err != nil {
		return nil, sqliteStateError("failed to query outbox records from SQLite outbox database", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		record, err := scanOutboxRecord(rows)
		if err != nil {
			return nil, sqliteStateError("failed to query outbox records from SQLite outbox database", err)
		}
		matches = append(matches, record)
	}
	if err := rows.Err(); err != nil {
		return nil, sqliteStateError("failed to query outbox records from SQLite outbox database", err)
	}
	return matches, nil
}

// FindByState returns a copy of all records in state across tenants, in
// insertion order. A blank state matches nothing.
func (s *SQLiteOutboxStore) FindByState(state domain.OutboxState) ([]domain.OutboxRecord, error) {
	matches := make([]domain.OutboxRecord, 0)
	if blankText(string(state)) {
		return matches, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(selectOutboxByStateSQL, string(state))
	if err != nil {
		return nil, sqliteStateError("failed to query outbox records from SQLite outbox database", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		record, err := scanOutboxRecord(rows)
		if err != nil {
			return nil, sqliteStateError("failed to query outbox records from SQLite outbox database", err)
		}
		matches = append(matches, record)
	}
	if err := rows.Err(); err != nil {
		return nil, sqliteStateError("failed to query outbox records from SQLite outbox database", err)
	}
	return matches, nil
}

// CountAll returns the total number of stored records across all tenants and
// states.
func (s *SQLiteOutboxStore) CountAll() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var count int
	if err := s.db.QueryRow(countOutboxSQL).Scan(&count); err != nil {
		return 0, sqliteStateError("failed to count outbox records in SQLite outbox database", err)
	}
	return count, nil
}

// Close closes the underlying connection. Idempotent: subsequent calls are
// no-ops.
func (s *SQLiteOutboxStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("failed to close SQLite outbox database connection: %w", err)
	}
	return nil
}

func outboxArgs(record domain.OutboxRecord) []any {
	return []any{
		record.MessageID,
		record.TenantID,
		record.EventID,
		nullableText(record.PayloadJSON),
		nullableText(string(record.State)),
		record.Attempts,
		nullableText(record.LastError),
		formatInstant(record.EnqueuedAt),
		formatInstant(record.UpdatedAt),
	}
}
