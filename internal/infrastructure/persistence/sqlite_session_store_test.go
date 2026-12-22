package persistence

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"aegis-core/internal/application"
	"aegis-core/internal/domain"
)

// SQLite session store: field round-trip keyed by token digest,
// upsert-in-place, fail-closed blank lookups and deletion, close/reopen
// persistence, session survival across a SessionService restart (the stored
// sessionId is the SHA-256 digest, never the raw token), and revocation
// persistence across a restart. Synthetic tokens only.

const testSessionTTL = 30 * time.Minute

func maximalSessionRecord() domain.SessionRecord {
	return domain.SessionRecord{
		SessionID:  sha256Hex("tok-maximal"),
		SubjectRef: "admin",
		CreatedAt:  time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC),
		ExpiresAt:  time.Date(2026, 12, 15, 0, 30, 0, 987654321, time.UTC),
		Revoked:    true,
		TenantID:   "tenant-a",
	}
}

func TestSQLiteSessionStoreSaveAndFindRoundTripAllFields(t *testing.T) {
	maximal := maximalSessionRecord()
	minimal := domain.SessionRecord{SessionID: sha256Hex("tok-minimal")}
	store, err := NewSQLiteSessionStore(filepath.Join(t.TempDir(), "sessions.db"))
	if err != nil {
		t.Fatalf("NewSQLiteSessionStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if stored, err := store.Save(maximal); err != nil || !reflect.DeepEqual(stored, maximal) {
		t.Fatalf("Save(maximal) = %+v, %v", stored, err)
	}
	if stored, err := store.Save(minimal); err != nil || !reflect.DeepEqual(stored, minimal) {
		t.Fatalf("Save(minimal) = %+v, %v", stored, err)
	}
	found, ok, err := store.FindBySessionID(maximal.SessionID)
	if err != nil || !ok || !reflect.DeepEqual(found, maximal) {
		t.Fatalf("FindBySessionID = %+v, %v, %v; want %+v", found, ok, err, maximal)
	}
	if found.SessionID != sha256Hex("tok-maximal") || found.SubjectRef != "admin" || !found.Revoked ||
		found.TenantID != "tenant-a" {
		t.Errorf("session fields = %+v", found)
	}
	if !found.CreatedAt.Equal(time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC)) ||
		!found.ExpiresAt.Equal(time.Date(2026, 12, 15, 0, 30, 0, 987654321, time.UTC)) {
		t.Errorf("session instants = %v / %v", found.CreatedAt, found.ExpiresAt)
	}
	if foundMinimal, ok, err := store.FindBySessionID(minimal.SessionID); err != nil || !ok || !reflect.DeepEqual(foundMinimal, minimal) {
		t.Errorf("FindBySessionID(minimal) = %+v, %v, %v", foundMinimal, ok, err)
	}
	if _, ok, err := store.FindBySessionID(sha256Hex("missing")); err != nil || ok {
		t.Errorf("FindBySessionID(missing) = ok %v, %v", ok, err)
	}
}

func TestSQLiteSessionStoreSaveReplacesExistingRecord(t *testing.T) {
	original := domain.SessionRecord{
		SessionID:  sha256Hex("tok-1"),
		SubjectRef: "admin",
		CreatedAt:  testAT,
		ExpiresAt:  testAT.Add(testSessionTTL),
		Revoked:    false,
		TenantID:   "tenant-a",
	}
	store, err := NewSQLiteSessionStore(filepath.Join(t.TempDir(), "sessions.db"))
	if err != nil {
		t.Fatalf("NewSQLiteSessionStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if _, err := store.Save(original); err != nil {
		t.Fatalf("Save: %v", err)
	}
	revoked := original.WithRevoked()
	if stored, err := store.Save(revoked); err != nil || !reflect.DeepEqual(stored, revoked) {
		t.Fatalf("Save(revoked) = %+v, %v", stored, err)
	}
	if found, _, _ := store.FindBySessionID(original.SessionID); !reflect.DeepEqual(found, revoked) {
		t.Errorf("FindBySessionID = %+v, want %+v", found, revoked)
	}
	replaced := domain.SessionRecord{
		SessionID:  original.SessionID,
		SubjectRef: "operator",
		CreatedAt:  testAT.Add(5 * time.Second),
		ExpiresAt:  testAT.Add(testSessionTTL),
		Revoked:    false,
		TenantID:   "tenant-b",
	}
	if stored, err := store.Save(replaced); err != nil || !reflect.DeepEqual(stored, replaced) {
		t.Fatalf("Save(replaced) = %+v, %v", stored, err)
	}
	if found, _, _ := store.FindBySessionID(original.SessionID); !reflect.DeepEqual(found, replaced) {
		t.Errorf("FindBySessionID = %+v, want %+v", found, replaced)
	}
}

func TestSQLiteSessionStoreBlankLookupsFailClosedAndDeleteRemoves(t *testing.T) {
	stored := domain.SessionRecord{
		SessionID:  sha256Hex("tok-1"),
		SubjectRef: "admin",
		CreatedAt:  testAT,
		ExpiresAt:  testAT.Add(testSessionTTL),
		Revoked:    false,
		TenantID:   "tenant-a",
	}
	store, err := NewSQLiteSessionStore(filepath.Join(t.TempDir(), "sessions.db"))
	if err != nil {
		t.Fatalf("NewSQLiteSessionStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if _, err := store.Save(stored); err != nil {
		t.Fatalf("Save: %v", err)
	}
	for _, digest := range []string{"", " "} {
		if _, ok, err := store.FindBySessionID(digest); err != nil || ok {
			t.Errorf("FindBySessionID(%q) = ok %v, %v", digest, ok, err)
		}
		if _, ok, err := store.DeleteBySessionID(digest); err != nil || ok {
			t.Errorf("DeleteBySessionID(%q) = ok %v, %v", digest, ok, err)
		}
	}
	if _, ok, err := store.DeleteBySessionID(sha256Hex("missing")); err != nil || ok {
		t.Errorf("DeleteBySessionID(missing) = ok %v, %v", ok, err)
	}
	if found, ok, err := store.FindBySessionID(stored.SessionID); err != nil || !ok || !reflect.DeepEqual(found, stored) {
		t.Errorf("stored record should be untouched: %+v, %v, %v", found, ok, err)
	}
	deleted, ok, err := store.DeleteBySessionID(stored.SessionID)
	if err != nil || !ok || !reflect.DeepEqual(deleted, stored) {
		t.Fatalf("DeleteBySessionID = %+v, %v, %v", deleted, ok, err)
	}
	if _, ok, _ := store.FindBySessionID(stored.SessionID); ok {
		t.Error("session still found after delete")
	}
	if _, ok, _ := store.DeleteBySessionID(stored.SessionID); ok {
		t.Error("second delete reported a record")
	}
}

func TestSQLiteSessionStoreCloseAndReopenPreservesSessions(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "sessions.db")
	stored := maximalSessionRecord()
	first, err := NewSQLiteSessionStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteSessionStore: %v", err)
	}
	if _, err := first.Save(stored); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	reopened, err := NewSQLiteSessionStore(dbFile)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	if found, ok, err := reopened.FindBySessionID(stored.SessionID); err != nil || !ok || !reflect.DeepEqual(found, stored) {
		t.Errorf("FindBySessionID after reopen = %+v, %v, %v", found, ok, err)
	}
}

func TestSQLiteSessionSurvivesServiceRestartStoredByDigestNotRawToken(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "nested", "sessions.db")
	rawToken := "raw-token-A1B2C3-never-stored-9f8e7d"
	expectedDigest := sha256Hex(rawToken)
	firstStore, err := NewSQLiteSessionStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteSessionStore: %v", err)
	}
	firstService, err := application.NewSessionService(allowAllIdentityPort{}, func() string { return rawToken }, firstStore)
	if err != nil {
		t.Fatalf("NewSessionService: %v", err)
	}
	created, err := firstService.CreateSession("admin", "tenant-a", testAT, testSessionTTL)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if created.SessionID != rawToken {
		t.Fatalf("created.SessionID = %q, want raw token", created.SessionID)
	}
	if err := firstStore.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	databaseText := readDatabaseText(t, dbFile)
	if strings.Contains(databaseText, rawToken) {
		t.Error("raw token appears in database file or WAL")
	}
	if !strings.Contains(databaseText, expectedDigest) {
		t.Error("digest missing from database")
	}

	reopened, err := NewSQLiteSessionStore(dbFile)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	secondService, err := application.NewSessionService(allowAllIdentityPort{}, func() string { return "tok-after-restart" }, reopened)
	if err != nil {
		t.Fatalf("NewSessionService after restart: %v", err)
	}
	if !secondService.Validate(rawToken, testAT.Add(time.Second)) {
		t.Error("Validate(rawToken) = false after restart")
	}
	stored, err := secondService.Get(rawToken)
	if err != nil {
		t.Fatalf("Get(rawToken): %v", err)
	}
	if stored.SessionID != expectedDigest || stored.SessionID == rawToken || stored.SubjectRef != "admin" ||
		!stored.CreatedAt.Equal(testAT) || !stored.ExpiresAt.Equal(testAT.Add(testSessionTTL)) ||
		stored.Revoked || stored.TenantID != "tenant-a" {
		t.Errorf("stored = %+v", stored)
	}
	if secondService.Validate(expectedDigest, testAT.Add(time.Second)) {
		t.Error("Validate(digest) = true, want false (digest is not a usable credential)")
	}
	_, err = secondService.Get(expectedDigest)
	requireValidationError(t, err, "Get(digest)")
}

func TestSQLiteSessionRevokedStaysRevokedAcrossServiceRestart(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "sessions.db")
	rawToken := "raw-token-revoked-B4C5D6"
	firstStore, err := NewSQLiteSessionStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteSessionStore: %v", err)
	}
	firstService, err := application.NewSessionService(allowAllIdentityPort{}, func() string { return rawToken }, firstStore)
	if err != nil {
		t.Fatalf("NewSessionService: %v", err)
	}
	if _, err := firstService.CreateSession("admin", "tenant-a", testAT, testSessionTTL); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	loggedOut, err := firstService.Logout(rawToken)
	if err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if !loggedOut.Revoked || loggedOut.SessionID != sha256Hex(rawToken) {
		t.Errorf("loggedOut = %+v", loggedOut)
	}
	if err := firstStore.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := NewSQLiteSessionStore(dbFile)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	secondService, err := application.NewSessionService(allowAllIdentityPort{}, func() string { return "tok-after-restart" }, reopened)
	if err != nil {
		t.Fatalf("NewSessionService after restart: %v", err)
	}
	if secondService.Validate(rawToken, testAT.Add(time.Second)) {
		t.Error("revoked session validated after restart")
	}
	stored, err := secondService.Get(rawToken)
	if err != nil {
		t.Fatalf("Get(rawToken): %v", err)
	}
	if !stored.Revoked || stored.SessionID != sha256Hex(rawToken) || stored.SessionID == rawToken {
		t.Errorf("stored after restart = %+v", stored)
	}
}

func TestSQLiteSessionStoreRejectsBlankDBFile(t *testing.T) {
	_, err := NewSQLiteSessionStore("")
	if err == nil || err.Error() != "dbFile must not be null" {
		t.Fatalf("error = %v, want dbFile must not be null", err)
	}
}
