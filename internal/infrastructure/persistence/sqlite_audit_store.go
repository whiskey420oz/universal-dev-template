package persistence

import (
	"database/sql"
	"fmt"
	"strings"
	"sync"

	"aegis-core/internal/domain"
)

const (
	defaultAuditNamespace = "default"
	auditTablePrefix      = "audit_"
)

// SQLiteAuditStore is the SQLite-backed audit store: an append-only trail
// that survives a restart, one namespaced table per store instance
// (audit_<namespace>, namespace validated against
// [A-Za-z][A-Za-z0-9_-]{0,63} and sanitized by replacing '-' with '_').
//
// Append-only is enforced at the schema level as well as the port level
// (ADR-0011 A7 remediation): the table carries BEFORE UPDATE and BEFORE DELETE
// triggers that abort with 'audit table is append-only', and this class issues
// only INSERT/SELECT statements. seq is an autoincrement primary key giving
// insertion order; every component is stored null-safely (an empty Go string
// represents an absent/null value).
type SQLiteAuditStore struct {
	mu        sync.Mutex
	db        *sql.DB
	tableName string
	insertSQL string
	selectSQL string
	countSQL  string
	closed    bool
}

// NewSQLiteAuditStore opens (creating if needed) the SQLite database at
// dbFile using the default namespace (table audit_default). Only safe when the
// file is dedicated to a single service's trail; a file shared by several
// services must use NewSQLiteAuditStoreWithNamespace with a distinct namespace
// per service.
func NewSQLiteAuditStore(dbFile string) (*SQLiteAuditStore, error) {
	return NewSQLiteAuditStoreWithNamespace(dbFile, defaultAuditNamespace)
}

// NewSQLiteAuditStoreWithNamespace opens (creating if needed) the SQLite
// database at dbFile and ensures this instance's namespaced audit table
// (audit_<namespace>) exists, so several services can share one file with
// disjoint trails. A namespace that does not match
// [A-Za-z][A-Za-z0-9_-]{0,63} returns a domain.ValidationError.
func NewSQLiteAuditStoreWithNamespace(dbFile, namespace string) (*SQLiteAuditStore, error) {
	tableName, err := auditTableName(namespace)
	if err != nil {
		return nil, err
	}
	quoted := quoteIdentifier(tableName)
	db, err := openSQLiteStore(dbFile, "audit", sqliteComponent{
		name: tableName,
		migrations: []sqliteMigration{
			{version: 1, statements: []string{
				"CREATE TABLE IF NOT EXISTS " + quoted + "(" +
					"seq INTEGER PRIMARY KEY AUTOINCREMENT, " +
					"actor TEXT, " +
					"action TEXT, " +
					"target_id TEXT, " +
					"at TEXT, " +
					"detail TEXT, " +
					"tenant_id TEXT)",
				"CREATE TRIGGER IF NOT EXISTS " + quoteIdentifier(tableName+"_no_update") +
					" BEFORE UPDATE ON " + quoted +
					" BEGIN SELECT RAISE(ABORT, 'audit table is append-only'); END",
				"CREATE TRIGGER IF NOT EXISTS " + quoteIdentifier(tableName+"_no_delete") +
					" BEFORE DELETE ON " + quoted +
					" BEGIN SELECT RAISE(ABORT, 'audit table is append-only'); END",
			}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &SQLiteAuditStore{
		db:        db,
		tableName: tableName,
		insertSQL: "INSERT INTO " + quoted +
			" (actor, action, target_id, at, detail, tenant_id) VALUES (?, ?, ?, ?, ?, ?)",
		selectSQL: "SELECT actor, action, target_id, at, detail, tenant_id FROM " + quoted +
			" ORDER BY seq ASC",
		countSQL: "SELECT COUNT(*) FROM " + quoted,
	}, nil
}

// Append appends record to the end of this namespace's trail. There is no
// update or delete path: an appended record is never rewritten.
func (s *SQLiteAuditStore) Append(record domain.AuditRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.db.Exec(
		s.insertSQL,
		nullableText(record.Actor),
		nullableText(record.Action),
		nullableText(record.TargetID),
		formatInstant(record.At),
		nullableText(record.Detail),
		nullableText(record.TenantID),
	); err != nil {
		return sqliteStateError("failed to append audit record into SQLite audit database", err)
	}
	return nil
}

// FindAll returns all records in this namespace in insertion order, as a
// defensive copy.
func (s *SQLiteAuditStore) FindAll() ([]domain.AuditRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(s.selectSQL)
	if err != nil {
		return nil, sqliteStateError("failed to query audit records from SQLite audit database", err)
	}
	defer func() { _ = rows.Close() }()
	records := make([]domain.AuditRecord, 0)
	for rows.Next() {
		var (
			actor    sql.NullString
			action   sql.NullString
			targetID sql.NullString
			at       sql.NullString
			detail   sql.NullString
			tenantID sql.NullString
		)
		if err := rows.Scan(&actor, &action, &targetID, &at, &detail, &tenantID); err != nil {
			return nil, sqliteStateError("failed to query audit records from SQLite audit database", err)
		}
		instant, err := parseTableInstant(at, s.tableName)
		if err != nil {
			return nil, sqliteStateError("failed to query audit records from SQLite audit database", err)
		}
		records = append(records, domain.AuditRecord{
			Actor:    actor.String,
			Action:   action.String,
			TargetID: targetID.String,
			At:       instant,
			Detail:   detail.String,
			TenantID: tenantID.String,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, sqliteStateError("failed to query audit records from SQLite audit database", err)
	}
	return records, nil
}

// Count returns the total number of records in this namespace.
func (s *SQLiteAuditStore) Count() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var count int
	if err := s.db.QueryRow(s.countSQL).Scan(&count); err != nil {
		return 0, sqliteStateError("failed to count audit records in SQLite audit database", err)
	}
	return count, nil
}

// Close closes the underlying connection. Idempotent: subsequent calls are
// no-ops.
func (s *SQLiteAuditStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("failed to close SQLite audit database connection: %w", err)
	}
	return nil
}

// auditTableName validates namespace against
// [A-Za-z][A-Za-z0-9_-]{0,63} and returns the sanitized table name
// audit_<namespace> with '-' replaced by '_'.
func auditTableName(namespace string) (string, error) {
	if !isValidAuditNamespace(namespace) {
		return "", domain.NewValidationError(
			"namespace must match [A-Za-z][A-Za-z0-9_-]{0,63}: %s", namespace)
	}
	return auditTablePrefix + strings.ReplaceAll(namespace, "-", "_"), nil
}

func isValidAuditNamespace(namespace string) bool {
	if len(namespace) < 1 || len(namespace) > 64 {
		return false
	}
	for index := 0; index < len(namespace); index++ {
		character := namespace[index]
		switch {
		case character >= 'A' && character <= 'Z':
		case character >= 'a' && character <= 'z':
		case index > 0 && character >= '0' && character <= '9':
		case index > 0 && (character == '_' || character == '-'):
		default:
			return false
		}
	}
	return true
}

// quoteIdentifier wraps an already-validated SQLite identifier in double
// quotes.
func quoteIdentifier(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}
