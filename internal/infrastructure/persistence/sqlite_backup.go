package persistence

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

// BackupSQLiteDatabase creates a consistent single-file snapshot of the SQLite
// database at dbFile at backupFile using VACUUM INTO (ADR-0011 section 7
// remediation for D6). Unlike a plain main-file copy, VACUUM INTO reads through
// the live connection so committed pages still in the WAL sidecar are included
// in the backup and the result is a compact, self-contained database file.
//
// The backup file must not already exist (VACUUM INTO refuses to overwrite);
// parent directories are created if needed. The database at dbFile is only
// read, never modified.
func BackupSQLiteDatabase(dbFile, backupFile string) error {
	if strings.TrimSpace(dbFile) == "" {
		return errors.New("dbFile must not be null")
	}
	if strings.TrimSpace(backupFile) == "" {
		return errors.New("backupFile must not be null")
	}
	absoluteDB, err := filepath.Abs(dbFile)
	if err != nil {
		return fmt.Errorf("failed to resolve SQLite database path: %s: %w", dbFile, err)
	}
	absoluteBackup, err := filepath.Abs(backupFile)
	if err != nil {
		return fmt.Errorf("failed to resolve SQLite backup path: %s: %w", backupFile, err)
	}
	if absoluteDB == absoluteBackup {
		return errors.New("backupFile must differ from dbFile")
	}
	if _, err := os.Stat(absoluteBackup); err == nil {
		return fmt.Errorf("backupFile already exists: %s", backupFile)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to inspect SQLite backup path: %s: %w", backupFile, err)
	}
	if parent := filepath.Dir(absoluteBackup); parent != "" {
		if err := os.MkdirAll(parent, 0o755); err != nil {
			return fmt.Errorf("failed to create parent directory for SQLite backup: %s: %w", backupFile, err)
		}
	}
	db, err := sql.Open("sqlite", absoluteDB)
	if err != nil {
		return fmt.Errorf("failed to open SQLite database for backup: %s: %w", dbFile, err)
	}
	defer func() { _ = db.Close() }()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA busy_timeout=5000"); err != nil {
		return fmt.Errorf("failed to configure SQLite backup connection: %w", err)
	}
	quoted := strings.ReplaceAll(absoluteBackup, "'", "''")
	if _, err := db.Exec("VACUUM INTO '" + quoted + "'"); err != nil {
		_ = os.Remove(absoluteBackup)
		return fmt.Errorf("failed to back up SQLite database to %s: %w", backupFile, err)
	}
	return nil
}
