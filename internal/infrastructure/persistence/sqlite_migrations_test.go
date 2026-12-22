package persistence

import (
	"database/sql"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"aegis-core/internal/application"
	"aegis-core/internal/domain"
)

// ADR-0011 section 7 remediation tests: per-component schema versioning and
// migrations, the unified event+outbox transaction, the consistent SQLite
// snapshot backup, and single-DEPLOYED policy enforcement at the database
// level.

func TestSchemaMigrationsAreRecordedPerComponentAndIdempotent(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "nested", "migrations.db")
	first, err := NewSQLiteOutboxStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteOutboxStore: %v", err)
	}
	record := outboxRecord("outbox-1", "tenant-a", "evt-1", domain.OutboxStateQueued, 0, "")
	if _, err := first.Insert(record); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Reopening the same component must not re-run migration v1 or disturb data.
	second, err := NewSQLiteOutboxStore(dbFile)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if got, ok, err := second.FindByMessageID("outbox-1"); err != nil || !ok || !reflect.DeepEqual(got, record) {
		t.Errorf("FindByMessageID after reopen = %+v, %v, %v", got, ok, err)
	}
	if err := second.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}

	db, err := sql.Open("sqlite", mustAbs(t, dbFile))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer func() { _ = db.Close() }()
	rows, err := db.Query("SELECT component, version FROM schema_migrations ORDER BY component, version")
	if err != nil {
		t.Fatalf("query schema_migrations: %v", err)
	}
	defer func() { _ = rows.Close() }()
	got := map[string][]int{}
	for rows.Next() {
		var component string
		var version int
		if err := rows.Scan(&component, &version); err != nil {
			t.Fatalf("scan: %v", err)
		}
		got[component] = append(got[component], version)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	if !reflect.DeepEqual(got["outbox"], []int{1}) {
		t.Errorf("outbox migrations = %v, want [1]", got["outbox"])
	}
	// Another component sharing the file keeps its own version sequence.
	tenantStore, err := NewSQLiteTenantStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteTenantStore on shared file: %v", err)
	}
	_ = tenantStore.Close()
	rows2, err := db.Query("SELECT version FROM schema_migrations WHERE component = 'tenant'")
	if err != nil {
		t.Fatalf("query tenant migrations: %v", err)
	}
	defer func() { _ = rows2.Close() }()
	if !rows2.Next() {
		t.Fatal("tenant component migration not recorded")
	}
	var tenantVersion int
	if err := rows2.Scan(&tenantVersion); err != nil || tenantVersion != 1 {
		t.Errorf("tenant migration version = %d, %v", tenantVersion, err)
	}
}

func TestOpenSQLiteStoreRefusesSchemaNewerThanSupported(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "future.db")
	store, err := NewSQLiteOutboxStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteOutboxStore: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	db, err := sql.Open("sqlite", mustAbs(t, dbFile))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	if _, err := db.Exec("INSERT INTO schema_migrations(component, version) VALUES ('outbox', 2)"); err != nil {
		t.Fatalf("insert future migration row: %v", err)
	}
	_ = db.Close()
	_, err = NewSQLiteOutboxStore(dbFile)
	if err == nil || !strings.Contains(err.Error(), "schema version 2 for outbox is newer than supported version 1") {
		t.Fatalf("reopen with newer schema error = %v", err)
	}
}

func TestOpenSQLiteStoreRejectsNonContiguousMigrationsAndRollsBack(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "bad-migrations.db")
	db, err := openSQLiteStore(dbFile, "test", sqliteComponent{
		name: "bad",
		migrations: []sqliteMigration{
			{version: 1, statements: []string{"CREATE TABLE bad_one(id INTEGER PRIMARY KEY)"}},
			{version: 3, statements: []string{"CREATE TABLE bad_three(id INTEGER PRIMARY KEY)"}},
		},
	})
	if err == nil {
		if db != nil {
			_ = db.Close()
		}
		t.Fatal("openSQLiteStore accepted non-contiguous migration versions")
	}
	if !strings.Contains(err.Error(), "contiguous from 1") {
		t.Errorf("error = %v, want contiguous-from-1 message", err)
	}
	db, err = sql.Open("sqlite", mustAbs(t, dbFile))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer func() { _ = db.Close() }()
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE component = 'bad'").Scan(&count); err != nil {
		t.Fatalf("count schema_migrations: %v", err)
	}
	if count != 0 {
		t.Errorf("failed migration batch recorded %d versions, want 0", count)
	}
	var tableName string
	err = db.QueryRow("SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'bad_one'").Scan(&tableName)
	if err == nil {
		t.Error("statement from failed migration batch was not rolled back")
	}
}

func TestOpenSQLiteStoreMigrationDrillPreservesExistingRows(t *testing.T) {
	// Simulates a v1 database opened by a binary that adds migration v2: the
	// pending migration runs once, existing rows stay intact, and the version
	// table shows both versions.
	dbFile := filepath.Join(t.TempDir(), "drill.db")
	db, err := openSQLiteStore(dbFile, "v1", sqliteComponent{
		name: "drill",
		migrations: []sqliteMigration{
			{version: 1, statements: []string{
				"CREATE TABLE drill(id TEXT PRIMARY KEY, value TEXT)",
				"INSERT INTO drill(id, value) VALUES ('row-1', 'kept')",
			}},
		},
	})
	if err != nil {
		t.Fatalf("open v1: %v", err)
	}
	_ = db.Close()
	db, err = openSQLiteStore(dbFile, "v2", sqliteComponent{
		name: "drill",
		migrations: []sqliteMigration{
			{version: 1, statements: []string{
				"CREATE TABLE drill(id TEXT PRIMARY KEY, value TEXT)",
				"INSERT INTO drill(id, value) VALUES ('row-1', 'kept')",
			}},
			{version: 2, statements: []string{
				"ALTER TABLE drill ADD COLUMN note TEXT",
				"UPDATE drill SET note = 'migrated' WHERE id = 'row-1'",
			}},
		},
	})
	if err != nil {
		t.Fatalf("open v2: %v", err)
	}
	defer func() { _ = db.Close() }()
	var value, note string
	if err := db.QueryRow("SELECT value, note FROM drill WHERE id = 'row-1'").Scan(&value, &note); err != nil {
		t.Fatalf("query migrated row: %v", err)
	}
	if value != "kept" || note != "migrated" {
		t.Errorf("row = (%q, %q), want (kept, migrated)", value, note)
	}
	var versionCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE component = 'drill'").Scan(&versionCount); err != nil || versionCount != 2 {
		t.Errorf("recorded versions = %d, %v; want 2", versionCount, err)
	}
}

func TestSQLiteEventOutboxWriterStoresEventAndOutboxAtomically(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "nested", "pipeline.db")
	writer, err := NewSQLiteEventOutboxWriter(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteEventOutboxWriter: %v", err)
	}
	event := persistenceEvent("evt-1", "suricata", "tenant-a", domain.DispositionPrevented)
	record := outboxRecord("outbox-1", "tenant-a", "evt-1", domain.OutboxStateQueued, 0, "")
	outcome, stored, err := writer.SaveEventAndOutbox(&event, record)
	if err != nil {
		t.Fatalf("SaveEventAndOutbox: %v", err)
	}
	if !outcome.Stored || !reflect.DeepEqual(outcome.Event, event) {
		t.Errorf("outcome = %+v, want stored event %+v", outcome, event)
	}
	if !reflect.DeepEqual(stored, record) {
		t.Errorf("stored record = %+v, want %+v", stored, record)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Both rows are visible when reopening through the separate single-purpose
	// stores over the same file (shared schema, per-component versioning).
	repo, err := NewSQLiteEventRepository(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteEventRepository: %v", err)
	}
	defer func() { _ = repo.Close() }()
	events, err := repo.FindByTenant("tenant-a")
	if err != nil || !reflect.DeepEqual(events, []domain.NormalizedEvent{event}) {
		t.Errorf("events = %+v, %v", events, err)
	}
	outbox, err := NewSQLiteOutboxStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteOutboxStore: %v", err)
	}
	defer func() { _ = outbox.Close() }()
	if got, ok, err := outbox.FindByMessageID("outbox-1"); err != nil || !ok || !reflect.DeepEqual(got, record) {
		t.Errorf("outbox record = %+v, %v, %v", got, ok, err)
	}
}

func TestSQLiteEventOutboxWriterDedupesEventAndOutboxIdempotently(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "pipeline.db")
	writer, err := NewSQLiteEventOutboxWriter(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteEventOutboxWriter: %v", err)
	}
	defer func() { _ = writer.Close() }()
	event := persistenceEvent("evt-1", "suricata", "tenant-a", domain.DispositionPrevented)
	record := outboxRecord("outbox-1", "tenant-a", "evt-1", domain.OutboxStateQueued, 0, "")
	if _, _, err := writer.SaveEventAndOutbox(&event, record); err != nil {
		t.Fatalf("first SaveEventAndOutbox: %v", err)
	}
	changed := event
	changed.VendorSeverityRaw = "late-change"
	duplicateRecord := record
	duplicateRecord.MessageID = "outbox-9"
	duplicateRecord.PayloadJSON = `{"eventId":"evt-1","changed":true}`
	outcome, stored, err := writer.SaveEventAndOutbox(&changed, duplicateRecord)
	if err != nil {
		t.Fatalf("second SaveEventAndOutbox: %v", err)
	}
	if outcome.Stored || !reflect.DeepEqual(outcome.Event, event) {
		t.Errorf("dedupe outcome = %+v, want stored=false with original %+v", outcome, event)
	}
	if !reflect.DeepEqual(stored, record) {
		t.Errorf("dedupe outbox record = %+v, want original %+v", stored, record)
	}

	// A duplicate dedupe key carrying a different event id must not queue an
	// outbox row for an unstored event.
	otherEvent := persistenceEvent("evt-2", "suricata", "tenant-a", domain.DispositionPrevented)
	otherEvent.VendorEventID = event.VendorEventID
	otherRecord := outboxRecord("outbox-2", "tenant-a", "evt-2", domain.OutboxStateQueued, 0, "")
	_, _, err = writer.SaveEventAndOutbox(&otherEvent, otherRecord)
	requireValidationError(t, err, "dedupe key with mismatched event id")
	// Validation failures leave the database untouched.
	raw, err := sql.Open("sqlite", mustAbs(t, dbFile))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer func() { _ = raw.Close() }()
	if count, err := rawTableCount(raw, "outbox"); err != nil || count != 1 {
		t.Errorf("outbox rows = %d, %v; want 1", count, err)
	}
	if count, err := rawTableCount(raw, "events"); err != nil || count != 1 {
		t.Errorf("events rows = %d, %v; want 1", count, err)
	}
}

func TestSQLiteEventOutboxWriterRollsBackBothWritesOnOutboxFailure(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "pipeline.db")
	writer, err := NewSQLiteEventOutboxWriter(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteEventOutboxWriter: %v", err)
	}
	defer func() { _ = writer.Close() }()
	firstEvent := persistenceEvent("evt-1", "suricata", "tenant-a", domain.DispositionPrevented)
	firstRecord := outboxRecord("outbox-1", "tenant-a", "evt-1", domain.OutboxStateQueued, 0, "")
	if _, _, err := writer.SaveEventAndOutbox(&firstEvent, firstRecord); err != nil {
		t.Fatalf("first SaveEventAndOutbox: %v", err)
	}
	// Reusing the existing message id for a different event forces the outbox
	// INSERT to fail after the event row was inserted inside the transaction.
	secondEvent := persistenceEvent("evt-2", "zeek", "tenant-a", domain.DispositionDetected)
	secondRecord := outboxRecord("outbox-1", "tenant-a", "evt-2", domain.OutboxStateQueued, 0, "")
	_, _, err = writer.SaveEventAndOutbox(&secondEvent, secondRecord)
	requireStateError(t, err, "duplicate message id in unified transaction")
	raw, err := sql.Open("sqlite", mustAbs(t, dbFile))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer func() { _ = raw.Close() }()
	if count, err := rawTableCount(raw, "events"); err != nil || count != 1 {
		t.Errorf("event count after rollback = %d, %v; want 1", count, err)
	}
	if count, err := rawTableCount(raw, "outbox"); err != nil || count != 1 {
		t.Errorf("outbox count after rollback = %d, %v; want 1", count, err)
	}
}

func rawTableCount(db *sql.DB, table string) (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count)
	return count, err
}

func TestOutboxServiceEnqueueAndStoreUsesUnifiedTransaction(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "pipeline.db")
	writer, err := NewSQLiteEventOutboxWriter(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteEventOutboxWriter: %v", err)
	}
	defer func() { _ = writer.Close() }()
	outbox, err := NewSQLiteOutboxStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteOutboxStore: %v", err)
	}
	defer func() { _ = outbox.Close() }()
	repo, err := NewSQLiteEventRepository(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteEventRepository: %v", err)
	}
	defer func() { _ = repo.Close() }()
	audit, err := NewSQLiteAuditStoreWithNamespace(filepath.Join(dir, "outbox-audit.db"), "outbox")
	if err != nil {
		t.Fatalf("NewSQLiteAuditStoreWithNamespace: %v", err)
	}
	defer func() { _ = audit.Close() }()
	transport := &successTransport{}
	service, err := application.NewOutboxServiceWithEventWriter(allowAllIdentityPort{}, transport, outbox, audit, writer)
	if err != nil {
		t.Fatalf("NewOutboxServiceWithEventWriter: %v", err)
	}
	event := persistenceEvent("evt-1", "suricata", "tenant-a", domain.DispositionPrevented)
	outcome, queued, err := service.EnqueueAndStore(&event, "admin", testAT)
	if err != nil {
		t.Fatalf("EnqueueAndStore: %v", err)
	}
	if !outcome.Stored || queued.MessageID != "outbox-1" || queued.State != domain.OutboxStateQueued {
		t.Fatalf("outcome = %+v, queued = %+v", outcome, queued)
	}
	if storedEvents, err := repo.FindByTenant("tenant-a"); err != nil || !reflect.DeepEqual(storedEvents, []domain.NormalizedEvent{event}) {
		t.Errorf("events stored = %+v, %v", storedEvents, err)
	}
	if storedOutbox, ok, err := outbox.FindByMessageID("outbox-1"); err != nil || !ok || !reflect.DeepEqual(storedOutbox, queued) {
		t.Errorf("outbox stored = %+v, %v, %v", storedOutbox, ok, err)
	}
	// Re-enqueueing the same event is idempotent through the writer too.
	againOutcome, againQueued, err := service.EnqueueAndStore(&event, "admin", testAT.Add(time.Second))
	if err != nil {
		t.Fatalf("second EnqueueAndStore: %v", err)
	}
	if againOutcome.Stored || !reflect.DeepEqual(againOutcome.Event, event) || !reflect.DeepEqual(againQueued, queued) {
		t.Errorf("second EnqueueAndStore = %+v, %+v", againOutcome, againQueued)
	}
	trail, err := service.AuditTrail()
	if err != nil || len(trail) != 2 || trail[0].Action != "ENQUEUED" || trail[1].Action != "ENQUEUE_DEDUPED" {
		t.Errorf("audit trail = %+v, %v", trail, err)
	}
	stats, err := service.FlushTenant("tenant-a", "admin", testAT.Add(2*time.Second))
	if err != nil || stats.Sent != 1 {
		t.Errorf("FlushTenant = %+v, %v", stats, err)
	}
	_, err = application.NewOutboxServiceWithEventWriter(allowAllIdentityPort{}, transport, outbox, audit, nil)
	requireValidationError(t, err, "nil event writer")
}

func TestSQLiteBackupRestoresConsistentSnapshot(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "live.db")
	backupFile := filepath.Join(dir, "backups", "snapshot.db")
	store, err := NewSQLiteOutboxStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteOutboxStore: %v", err)
	}
	for i, id := range []string{"outbox-1", "outbox-2"} {
		if _, err := store.Insert(outboxRecord(id, "tenant-a", "evt-"+string(rune('1'+i)), domain.OutboxStateQueued, 0, "")); err != nil {
			t.Fatalf("Insert(%s): %v", id, err)
		}
	}
	// Keep the store open: the backup must include committed WAL content while
	// the live writer still holds its connection.
	if err := BackupSQLiteDatabase(dbFile, backupFile); err != nil {
		t.Fatalf("BackupSQLiteDatabase: %v", err)
	}
	if _, err := store.Insert(outboxRecord("outbox-3", "tenant-a", "evt-3", domain.OutboxStateQueued, 0, "")); err != nil {
		t.Fatalf("Insert after backup: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	restored, err := NewSQLiteOutboxStore(backupFile)
	if err != nil {
		t.Fatalf("open backup: %v", err)
	}
	defer func() { _ = restored.Close() }()
	if count, err := restored.CountAll(); err != nil || count != 2 {
		t.Errorf("backup count = %d, %v; want 2", count, err)
	}
	if _, ok, err := restored.FindByMessageID("outbox-3"); err != nil || ok {
		t.Errorf("post-backup record leaked into snapshot: ok %v, %v", ok, err)
	}
	// Backup refuses to overwrite an existing file and rejects blank paths.
	if err := BackupSQLiteDatabase(dbFile, backupFile); err == nil || !strings.Contains(err.Error(), "backupFile already exists") {
		t.Errorf("overwrite error = %v", err)
	}
	if err := BackupSQLiteDatabase(dbFile, dbFile); err == nil || !strings.Contains(err.Error(), "must differ") {
		t.Errorf("same-file error = %v", err)
	}
	if err := BackupSQLiteDatabase("", backupFile); err == nil || err.Error() != "dbFile must not be null" {
		t.Errorf("blank dbFile error = %v", err)
	}
	if err := BackupSQLiteDatabase(dbFile, ""); err == nil || err.Error() != "backupFile must not be null" {
		t.Errorf("blank backupFile error = %v", err)
	}
}
