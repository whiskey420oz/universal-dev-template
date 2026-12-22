package persistence

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"

	"aegis-core/internal/domain"
)

const sessionColumns = "session_id, subject_ref, created_at, expires_at, revoked, tenant_id"

const createSessionsTableSQL = "CREATE TABLE IF NOT EXISTS sessions(" +
	"session_id TEXT PRIMARY KEY, " +
	"subject_ref TEXT, " +
	"created_at TEXT, " +
	"expires_at TEXT, " +
	"revoked INTEGER, " +
	"tenant_id TEXT)"

const saveSessionSQL = "INSERT INTO sessions (" + sessionColumns + ") VALUES (?, ?, ?, ?, ?, ?) " +
	"ON CONFLICT(session_id) DO UPDATE SET " +
	"subject_ref = excluded.subject_ref, " +
	"created_at = excluded.created_at, " +
	"expires_at = excluded.expires_at, " +
	"revoked = excluded.revoked, " +
	"tenant_id = excluded.tenant_id"

const selectSessionSQL = "SELECT " + sessionColumns + " FROM sessions WHERE session_id = ?"
const deleteSessionSQL = "DELETE FROM sessions WHERE session_id = ?"

// SQLiteSessionStore is the SQLite-backed session store: records survive a
// restart keyed by session_id, which holds only the SHA-256 hex digest of the
// issued raw token (never the raw token itself).
type SQLiteSessionStore struct {
	mu     sync.Mutex
	db     *sql.DB
	closed bool
}

// NewSQLiteSessionStore opens (creating if needed) the SQLite database at
// dbFile and ensures the session schema is at the supported version.
func NewSQLiteSessionStore(dbFile string) (*SQLiteSessionStore, error) {
	db, err := openSQLiteStore(dbFile, "session", sqliteComponent{
		name: "session",
		migrations: []sqliteMigration{
			{version: 1, statements: []string{createSessionsTableSQL}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &SQLiteSessionStore{db: db}, nil
}

// FindBySessionID returns the record stored under the token digest
// sessionIDDigest, if one is stored. A blank digest matches nothing.
func (s *SQLiteSessionStore) FindBySessionID(sessionIDDigest string) (domain.SessionRecord, bool, error) {
	if blankText(sessionIDDigest) {
		return domain.SessionRecord{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	record, err := scanSessionRow(s.db.QueryRow(selectSessionSQL, sessionIDDigest))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.SessionRecord{}, false, nil
	}
	if err != nil {
		return domain.SessionRecord{}, false, sqliteStateError("failed to query session from SQLite session database", err)
	}
	return record, true, nil
}

// Save inserts record under its sessionId digest, or replaces the record
// already stored under that digest in place, and returns it.
func (s *SQLiteSessionStore) Save(record domain.SessionRecord) (domain.SessionRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.db.Exec(
		saveSessionSQL,
		record.SessionID,
		nullableText(record.SubjectRef),
		formatInstant(record.CreatedAt),
		formatInstant(record.ExpiresAt),
		boolToSQLite(record.Revoked),
		nullableText(record.TenantID),
	); err != nil {
		return domain.SessionRecord{}, sqliteStateError("failed to save session into SQLite session database", err)
	}
	return record, nil
}

// DeleteBySessionID removes and returns the record stored under the token
// digest sessionIDDigest, or false when no such record exists (including a
// blank digest).
func (s *SQLiteSessionStore) DeleteBySessionID(sessionIDDigest string) (domain.SessionRecord, bool, error) {
	if blankText(sessionIDDigest) {
		return domain.SessionRecord{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	record, err := scanSessionRow(s.db.QueryRow(selectSessionSQL, sessionIDDigest))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.SessionRecord{}, false, nil
	}
	if err != nil {
		return domain.SessionRecord{}, false, sqliteStateError("failed to delete session from SQLite session database", err)
	}
	if _, err := s.db.Exec(deleteSessionSQL, sessionIDDigest); err != nil {
		return domain.SessionRecord{}, false, sqliteStateError("failed to delete session from SQLite session database", err)
	}
	return record, true, nil
}

// Close closes the underlying connection. Idempotent: subsequent calls are
// no-ops.
func (s *SQLiteSessionStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("failed to close SQLite session database connection: %w", err)
	}
	return nil
}

func scanSessionRow(scanner rowScanner) (domain.SessionRecord, error) {
	var (
		sessionID  sql.NullString
		subjectRef sql.NullString
		createdAt  sql.NullString
		expiresAt  sql.NullString
		revoked    sql.NullInt64
		tenantID   sql.NullString
	)
	if err := scanner.Scan(&sessionID, &subjectRef, &createdAt, &expiresAt, &revoked, &tenantID); err != nil {
		return domain.SessionRecord{}, err
	}
	created, err := parseTableInstant(createdAt, "sessions")
	if err != nil {
		return domain.SessionRecord{}, err
	}
	expires, err := parseTableInstant(expiresAt, "sessions")
	if err != nil {
		return domain.SessionRecord{}, err
	}
	return domain.SessionRecord{
		SessionID:  sessionID.String,
		SubjectRef: subjectRef.String,
		CreatedAt:  created,
		ExpiresAt:  expires,
		Revoked:    revoked.Int64 != 0,
		TenantID:   tenantID.String,
	}, nil
}
