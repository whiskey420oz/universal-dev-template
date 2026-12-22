package persistence

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"aegis-core/internal/domain"
)

// createSchemaMigrationsSQL stores one row per applied migration per store
// component. A single database file may host several components (for example
// events + outbox or several audit namespaces), so versioning is per component
// rather than a single database-wide PRAGMA user_version (ADR-0011 A7
// remediation: schema versioning).
const createSchemaMigrationsSQL = "CREATE TABLE IF NOT EXISTS schema_migrations(" +
	"component TEXT NOT NULL, " +
	"version INTEGER NOT NULL, " +
	"PRIMARY KEY(component, version))"

type sqliteMigration struct {
	version    int
	statements []string
}

type sqliteComponent struct {
	name       string
	migrations []sqliteMigration
}

// openSQLiteStore opens (creating parent directories and the file if needed)
// the SQLite database at dbFile with the standard pragmas and applies every
// pending migration for the supplied components. An existing schema newer than
// the binary knows is refused rather than silently misread.
func openSQLiteStore(dbFile, label string, components ...sqliteComponent) (*sql.DB, error) {
	if dbFile == "" {
		return nil, errors.New("dbFile must not be null")
	}
	absolute, err := filepath.Abs(dbFile)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve SQLite %s database path: %s: %w", label, dbFile, err)
	}
	if parent := filepath.Dir(absolute); parent != "" {
		if err := os.MkdirAll(parent, 0o755); err != nil {
			return nil, fmt.Errorf("failed to create parent directory for SQLite %s database: %s: %w", label, dbFile, err)
		}
	}
	db, err := sql.Open("sqlite", absolute)
	if err != nil {
		return nil, fmt.Errorf("failed to open SQLite %s database: %s: %w", label, dbFile, err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	db.SetConnMaxIdleTime(0)
	initStatements := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA busy_timeout=5000",
		"PRAGMA synchronous=FULL",
		createSchemaMigrationsSQL,
	}
	for _, statement := range initStatements {
		if _, err := db.Exec(statement); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("failed to open SQLite %s database: %s: %w", label, dbFile, err)
		}
	}
	for _, component := range components {
		if err := applyMigrations(db, component); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("failed to open SQLite %s database: %s: %w", label, dbFile, err)
		}
	}
	return db, nil
}

// applyMigrations runs pending migrations for component in one transaction and
// records each applied version. Re-running with the same migrations is a no-op.
func applyMigrations(db *sql.DB, component sqliteComponent) error {
	if strings.TrimSpace(component.name) == "" {
		return errors.New("migration component must not be blank")
	}
	if len(component.migrations) == 0 {
		return fmt.Errorf("migration list for %s must not be empty", component.name)
	}
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin schema migration for %s: %w", component.name, err)
	}
	defer func() { _ = tx.Rollback() }()

	var applied int
	if err := tx.QueryRow(
		"SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE component = ?",
		component.name,
	).Scan(&applied); err != nil {
		return fmt.Errorf("read schema version for %s: %w", component.name, err)
	}
	if applied > len(component.migrations) {
		return fmt.Errorf(
			"schema version %d for %s is newer than supported version %d",
			applied, component.name, len(component.migrations))
	}
	for index, migration := range component.migrations {
		expected := index + 1
		if migration.version != expected {
			return fmt.Errorf(
				"migration versions for %s must be contiguous from 1: got %d at position %d",
				component.name, migration.version, index)
		}
		if migration.version <= applied {
			continue
		}
		for _, statement := range migration.statements {
			if _, err := tx.Exec(statement); err != nil {
				return fmt.Errorf(
					"apply schema migration %d for %s: %w", migration.version, component.name, err)
			}
		}
		if _, err := tx.Exec(
			"INSERT INTO schema_migrations(component, version) VALUES (?, ?)",
			component.name, migration.version,
		); err != nil {
			return fmt.Errorf(
				"record schema migration %d for %s: %w", migration.version, component.name, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit schema migration for %s: %w", component.name, err)
	}
	return nil
}

// sqliteStateError wraps a SQLite failure as a domain.StateError while keeping
// the cause reachable through errors.Is/errors.As (mirrors Java
// IllegalStateException wrapping SQLException).
func sqliteStateError(message string, cause error) error {
	return fmt.Errorf("%w: %w", domain.NewStateError("%s", message), cause)
}

// parseTableInstant parses a stored RFC3339Nano timestamp; a NULL column is
// the zero time (absent instant).
func parseTableInstant(value sql.NullString, table string) (time.Time, error) {
	if !value.Valid {
		return time.Time{}, nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, value.String)
	if err != nil {
		return time.Time{}, fmt.Errorf("unparseable timestamp in %s table: %w", table, err)
	}
	return parsed.UTC(), nil
}

func boolToSQLite(value bool) int {
	if value {
		return 1
	}
	return 0
}

func blankText(value string) bool {
	return strings.TrimSpace(value) == ""
}

// queryOutboxRecord scans one outbox row. Callers translate sql.ErrNoRows.
func scanOutboxRecord(scanner rowScanner) (domain.OutboxRecord, error) {
	var (
		messageID   sql.NullString
		tenantID    sql.NullString
		eventID     sql.NullString
		payloadJSON sql.NullString
		state       sql.NullString
		attempts    sql.NullInt64
		lastError   sql.NullString
		enqueuedAt  sql.NullString
		updatedAt   sql.NullString
	)
	if err := scanner.Scan(
		&messageID,
		&tenantID,
		&eventID,
		&payloadJSON,
		&state,
		&attempts,
		&lastError,
		&enqueuedAt,
		&updatedAt,
	); err != nil {
		return domain.OutboxRecord{}, err
	}
	enqueued, err := parseTableInstant(enqueuedAt, "outbox")
	if err != nil {
		return domain.OutboxRecord{}, err
	}
	updated, err := parseTableInstant(updatedAt, "outbox")
	if err != nil {
		return domain.OutboxRecord{}, err
	}
	return domain.OutboxRecord{
		MessageID:   messageID.String,
		TenantID:    tenantID.String,
		EventID:     eventID.String,
		PayloadJSON: payloadJSON.String,
		State:       domain.OutboxState(state.String),
		Attempts:    int(attempts.Int64),
		LastError:   lastError.String,
		EnqueuedAt:  enqueued,
		UpdatedAt:   updated,
	}, nil
}
