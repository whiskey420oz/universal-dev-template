package persistence

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

// TestModerncSQLiteDriverSmoke pins the pure-Go SQLite driver chosen in M0
// (ADR-0012): open a temp-file database with the required pragmas (WAL,
// busy_timeout, synchronous=FULL), create a table, and round-trip a row
// without cgo.
func TestModerncSQLiteDriverSmoke(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "smoke.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Errorf("close: %v", err)
		}
	}()
	db.SetMaxOpenConns(1)

	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA busy_timeout=5000",
		"PRAGMA synchronous=FULL",
	} {
		if _, err := db.Exec(pragma); err != nil {
			t.Fatalf("%s: %v", pragma, err)
		}
	}

	var journalMode string
	if err := db.QueryRow("PRAGMA journal_mode").Scan(&journalMode); err != nil {
		t.Fatalf("read journal_mode: %v", err)
	}
	if journalMode != "wal" {
		t.Fatalf("journal_mode = %q, want wal", journalMode)
	}

	if _, err := db.Exec(`CREATE TABLE smoke(id TEXT PRIMARY KEY, payload TEXT NOT NULL)`); err != nil {
		t.Fatalf("create table: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO smoke(id, payload) VALUES (?, ?)`, "k1", "v1"); err != nil {
		t.Fatalf("insert: %v", err)
	}
	var payload string
	if err := db.QueryRow(`SELECT payload FROM smoke WHERE id = ?`, "k1").Scan(&payload); err != nil {
		t.Fatalf("select: %v", err)
	}
	if payload != "v1" {
		t.Fatalf("payload = %q, want v1", payload)
	}
}
