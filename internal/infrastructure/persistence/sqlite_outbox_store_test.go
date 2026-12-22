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

// SQLite outbox store: field round-trip, update-in-place, tenant/state
// filtering in insertion order, the UNIQUE(tenant_id, event_id) constraint
// surfacing as a domain.StateError, close/reopen persistence, and queue
// survival across a service restart.

func maximalOutboxRecord() domain.OutboxRecord {
	return domain.OutboxRecord{
		MessageID:   "outbox-7",
		TenantID:    "tenant-a",
		EventID:     "evt-max",
		PayloadJSON: `{"eventId":"evt-max"}`,
		State:       domain.OutboxStateDead,
		Attempts:    3,
		LastError:   "http 500",
		EnqueuedAt:  time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC),
		UpdatedAt:   time.Date(2026, 12, 15, 0, 0, 1, 987654321, time.UTC),
	}
}

func outboxRecord(messageID, tenantID, eventID string, state domain.OutboxState, attempts int, lastError string) domain.OutboxRecord {
	return domain.OutboxRecord{
		MessageID:   messageID,
		TenantID:    tenantID,
		EventID:     eventID,
		PayloadJSON: `{"eventId":"` + eventID + `"}`,
		State:       state,
		Attempts:    attempts,
		LastError:   lastError,
		EnqueuedAt:  testAT,
		UpdatedAt:   testAT,
	}
}

func TestSQLiteOutboxStoreInsertFindRoundTripAllFields(t *testing.T) {
	maximal := maximalOutboxRecord()
	minimal := domain.OutboxRecord{
		MessageID: "outbox-8",
		TenantID:  "tenant-b",
		EventID:   "evt-min",
		State:     domain.OutboxStateQueued,
	}
	store, err := NewSQLiteOutboxStore(filepath.Join(t.TempDir(), "outbox.db"))
	if err != nil {
		t.Fatalf("NewSQLiteOutboxStore: %v", err)
	}
	defer func() {
		if err := store.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	}()
	if stored, err := store.Insert(maximal); err != nil || !reflect.DeepEqual(stored, maximal) {
		t.Fatalf("Insert(maximal) = %+v, %v", stored, err)
	}
	if stored, err := store.Insert(minimal); err != nil || !reflect.DeepEqual(stored, minimal) {
		t.Fatalf("Insert(minimal) = %+v, %v", stored, err)
	}

	found, ok, err := store.FindByTenantAndEvent("tenant-a", "evt-max")
	if err != nil || !ok || !reflect.DeepEqual(found, maximal) {
		t.Fatalf("FindByTenantAndEvent = %+v, %v, %v", found, ok, err)
	}
	if found.MessageID != "outbox-7" || found.TenantID != "tenant-a" || found.EventID != "evt-max" ||
		found.PayloadJSON != `{"eventId":"evt-max"}` || found.State != domain.OutboxStateDead ||
		found.Attempts != 3 || found.LastError != "http 500" {
		t.Errorf("fields = %+v", found)
	}
	if want := time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC); !found.EnqueuedAt.Equal(want) {
		t.Errorf("EnqueuedAt = %v, want %v", found.EnqueuedAt, want)
	}
	if want := time.Date(2026, 12, 15, 0, 0, 1, 987654321, time.UTC); !found.UpdatedAt.Equal(want) {
		t.Errorf("UpdatedAt = %v, want %v", found.UpdatedAt, want)
	}

	if byID, ok, err := store.FindByMessageID("outbox-7"); err != nil || !ok || !reflect.DeepEqual(byID, maximal) {
		t.Errorf("FindByMessageID(outbox-7) = %+v, %v, %v", byID, ok, err)
	}
	if byID, ok, err := store.FindByMessageID("outbox-8"); err != nil || !ok || !reflect.DeepEqual(byID, minimal) {
		t.Errorf("FindByMessageID(outbox-8) = %+v, %v, %v", byID, ok, err)
	}
	if byEvent, ok, err := store.FindByTenantAndEvent("tenant-b", "evt-min"); err != nil || !ok || !reflect.DeepEqual(byEvent, minimal) {
		t.Errorf("FindByTenantAndEvent(tenant-b) = %+v, %v, %v", byEvent, ok, err)
	}
	for _, tc := range []struct {
		tenant, event string
	}{
		{"tenant-b", "evt-max"},
		{"tenant-a", "evt-missing"},
		{"", "evt-max"},
		{"tenant-a", ""},
		{" ", "evt-max"},
	} {
		if _, ok, err := store.FindByTenantAndEvent(tc.tenant, tc.event); err != nil || ok {
			t.Errorf("FindByTenantAndEvent(%q, %q) = ok %v, %v; want false, nil", tc.tenant, tc.event, ok, err)
		}
	}
	for _, messageID := range []string{"missing", "", " "} {
		if _, ok, err := store.FindByMessageID(messageID); err != nil || ok {
			t.Errorf("FindByMessageID(%q) = ok %v, %v; want false, nil", messageID, ok, err)
		}
	}
	if count, err := store.CountAll(); err != nil || count != 2 {
		t.Errorf("CountAll = %d, %v; want 2", count, err)
	}
}

func TestSQLiteOutboxStoreUpdatePersistsStateAttemptsAndLastError(t *testing.T) {
	queued := outboxRecord("outbox-1", "tenant-a", "evt-1", domain.OutboxStateQueued, 0, "")
	store, err := NewSQLiteOutboxStore(filepath.Join(t.TempDir(), "outbox.db"))
	if err != nil {
		t.Fatalf("NewSQLiteOutboxStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if _, err := store.Insert(queued); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	updated := queued.WithState(domain.OutboxStateDead, 3, "http 500", testAT.Add(30*time.Second))
	if err := store.Update(updated); err != nil {
		t.Fatalf("Update: %v", err)
	}
	found, ok, err := store.FindByMessageID("outbox-1")
	if err != nil || !ok || !reflect.DeepEqual(found, updated) {
		t.Fatalf("found = %+v, %v, %v; want %+v", found, ok, err, updated)
	}
	if found.State != domain.OutboxStateDead || found.Attempts != 3 || found.LastError != "http 500" ||
		!found.UpdatedAt.Equal(testAT.Add(30*time.Second)) {
		t.Errorf("updated fields = %+v", found)
	}
	if found.PayloadJSON != queued.PayloadJSON || !found.EnqueuedAt.Equal(queued.EnqueuedAt) {
		t.Errorf("identity/payload/enqueuedAt not preserved: %+v", found)
	}
	err = store.Update(outboxRecord("missing", "tenant-a", "evt-2", domain.OutboxStateSent, 0, ""))
	requireValidationError(t, err, "Update(missing)")
	if err.Error() != "unknown messageId: missing" {
		t.Errorf("error = %q, want unknown messageId: missing", err.Error())
	}
	if count, _ := store.CountAll(); count != 1 {
		t.Errorf("CountAll = %d, want 1", count)
	}
}

func TestSQLiteOutboxStoreFiltersInInsertionOrder(t *testing.T) {
	a1 := outboxRecord("outbox-1", "tenant-a", "evt-1", domain.OutboxStateQueued, 0, "")
	b1 := outboxRecord("outbox-2", "tenant-b", "evt-1", domain.OutboxStateQueued, 0, "")
	a2 := outboxRecord("outbox-3", "tenant-a", "evt-2", domain.OutboxStateDead, 3, "http 500")
	a3 := outboxRecord("outbox-4", "tenant-a", "evt-3", domain.OutboxStateQueued, 1, "http 500")
	b2 := outboxRecord("outbox-5", "tenant-b", "evt-2", domain.OutboxStateDead, 3, "http 500")
	store, err := NewSQLiteOutboxStore(filepath.Join(t.TempDir(), "outbox.db"))
	if err != nil {
		t.Fatalf("NewSQLiteOutboxStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	for _, record := range []domain.OutboxRecord{a1, b1, a2, a3, b2} {
		if _, err := store.Insert(record); err != nil {
			t.Fatalf("Insert(%s): %v", record.MessageID, err)
		}
	}
	assertRecords := func(label string, got []domain.OutboxRecord, err error, want []domain.OutboxRecord) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		if len(got) == 0 && len(want) == 0 {
			return
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s = %+v, want %+v", label, got, want)
		}
	}
	got, err := store.FindByTenantAndState("tenant-a", domain.OutboxStateQueued)
	assertRecords("tenant-a QUEUED", got, err, []domain.OutboxRecord{a1, a3})
	got, err = store.FindByTenantAndState("tenant-a", domain.OutboxStateDead)
	assertRecords("tenant-a DEAD", got, err, []domain.OutboxRecord{a2})
	got, err = store.FindByTenantAndState("tenant-b", domain.OutboxStateQueued)
	assertRecords("tenant-b QUEUED", got, err, []domain.OutboxRecord{b1})
	got, err = store.FindByState(domain.OutboxStateQueued)
	assertRecords("all QUEUED", got, err, []domain.OutboxRecord{a1, b1, a3})
	got, err = store.FindByState(domain.OutboxStateDead)
	assertRecords("all DEAD", got, err, []domain.OutboxRecord{a2, b2})
	got, err = store.FindByState(domain.OutboxStateSent)
	assertRecords("all SENT", got, err, nil)
	got, err = store.FindByTenantAndState("tenant-a", domain.OutboxStateSent)
	assertRecords("tenant-a SENT", got, err, nil)

	got, err = store.FindByTenantAndState("", domain.OutboxStateQueued)
	assertRecords("blank tenant", got, err, nil)
	got, err = store.FindByTenantAndState(" ", domain.OutboxStateQueued)
	assertRecords("space tenant", got, err, nil)
	got, err = store.FindByTenantAndState("tenant-a", "")
	assertRecords("blank state", got, err, nil)
	got, err = store.FindByState("")
	assertRecords("blank all state", got, err, nil)

	a1Sent := a1.WithState(domain.OutboxStateSent, 0, "", testAT.Add(60*time.Second))
	if err := store.Update(a1Sent); err != nil {
		t.Fatalf("Update(a1Sent): %v", err)
	}
	got, err = store.FindByState(domain.OutboxStateSent)
	assertRecords("all SENT after update", got, err, []domain.OutboxRecord{a1Sent})
	got, err = store.FindByState(domain.OutboxStateQueued)
	assertRecords("all QUEUED after update", got, err, []domain.OutboxRecord{b1, a3})
	got, err = store.FindByTenantAndState("tenant-a", domain.OutboxStateQueued)
	assertRecords("tenant-a QUEUED after update", got, err, []domain.OutboxRecord{a3})
	if count, _ := store.CountAll(); count != 5 {
		t.Errorf("CountAll = %d, want 5", count)
	}
}

func TestSQLiteOutboxStoreDuplicateConstraintsSurfaceAsStateErrors(t *testing.T) {
	store, err := NewSQLiteOutboxStore(filepath.Join(t.TempDir(), "outbox.db"))
	if err != nil {
		t.Fatalf("NewSQLiteOutboxStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if _, err := store.Insert(outboxRecord("outbox-1", "tenant-a", "evt-1", domain.OutboxStateQueued, 0, "")); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	_, err = store.Insert(outboxRecord("outbox-2", "tenant-a", "evt-1", domain.OutboxStateQueued, 0, ""))
	requireStateError(t, err, "duplicate tenant/event")
	if count, _ := store.CountAll(); count != 1 {
		t.Errorf("CountAll after duplicate tenant/event = %d, want 1", count)
	}
	_, err = store.Insert(outboxRecord("outbox-1", "tenant-a", "evt-2", domain.OutboxStateQueued, 0, ""))
	requireStateError(t, err, "duplicate message id")
	if count, _ := store.CountAll(); count != 1 {
		t.Errorf("CountAll after duplicate message = %d, want 1", count)
	}
	if _, err := store.Insert(outboxRecord("outbox-3", "tenant-b", "evt-1", domain.OutboxStateQueued, 0, "")); err != nil {
		t.Fatalf("same event under another tenant: %v", err)
	}
	if count, _ := store.CountAll(); count != 2 {
		t.Errorf("CountAll = %d, want 2", count)
	}
}

func TestSQLiteOutboxStoreCloseAndReopenPreservesRecords(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "outbox.db")
	original := outboxRecord("outbox-1", "tenant-a", "evt-1", domain.OutboxStateQueued, 1, "http 500")
	first, err := NewSQLiteOutboxStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteOutboxStore: %v", err)
	}
	if _, err := first.Insert(original); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	reopened, err := NewSQLiteOutboxStore(dbFile)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	if found, ok, err := reopened.FindByMessageID("outbox-1"); err != nil || !ok || !reflect.DeepEqual(found, original) {
		t.Errorf("FindByMessageID after reopen = %+v, %v, %v", found, ok, err)
	}
	if found, ok, err := reopened.FindByTenantAndEvent("tenant-a", "evt-1"); err != nil || !ok || !reflect.DeepEqual(found, original) {
		t.Errorf("FindByTenantAndEvent after reopen = %+v, %v, %v", found, ok, err)
	}
	if count, err := reopened.CountAll(); err != nil || count != 1 {
		t.Errorf("CountAll = %d, %v; want 1", count, err)
	}
}

func TestSQLiteOutboxQueuedRecordSurvivesServiceRestartAndFlushesSent(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "nested", "outbox.db")
	auditDbFile := filepath.Join(dir, "nested", "outbox-audit.db")
	firstTransport := &successTransport{}
	firstStore, err := NewSQLiteOutboxStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteOutboxStore: %v", err)
	}
	firstAuditStore, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "outbox")
	if err != nil {
		t.Fatalf("NewSQLiteAuditStoreWithNamespace: %v", err)
	}
	firstService, err := application.NewOutboxService(allowAllIdentityPort{}, firstTransport, firstStore, firstAuditStore)
	if err != nil {
		t.Fatalf("NewOutboxService: %v", err)
	}
	event := persistenceEvent("evt-restart", "suricata", "tenant-a", domain.DispositionPrevented)
	queued, err := firstService.Enqueue(&event, "admin", testAT)
	if err != nil {
		t.Fatalf("Enqueue: %v", err)
	}
	if queued.MessageID != "outbox-1" || queued.State != domain.OutboxStateQueued || firstTransport.calls() != 0 {
		t.Fatalf("queued = %+v, transport calls = %d", queued, firstTransport.calls())
	}
	trailBeforeRestart, err := firstService.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail: %v", err)
	}
	if err := firstStore.Close(); err != nil {
		t.Fatalf("close outbox: %v", err)
	}
	if err := firstAuditStore.Close(); err != nil {
		t.Fatalf("close audit: %v", err)
	}

	secondTransport := &successTransport{}
	reopened, err := NewSQLiteOutboxStore(dbFile)
	if err != nil {
		t.Fatalf("reopen outbox: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	reopenedAudit, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "outbox")
	if err != nil {
		t.Fatalf("reopen audit: %v", err)
	}
	defer func() { _ = reopenedAudit.Close() }()
	secondService, err := application.NewOutboxService(allowAllIdentityPort{}, secondTransport, reopened, reopenedAudit)
	if err != nil {
		t.Fatalf("NewOutboxService after restart: %v", err)
	}
	if trail, err := secondService.AuditTrail(); err != nil || !reflect.DeepEqual(trail, trailBeforeRestart) {
		t.Errorf("AuditTrail after restart = %+v, %v; want %+v", trail, err, trailBeforeRestart)
	}
	if got, err := secondService.Get("outbox-1"); err != nil || !reflect.DeepEqual(got, queued) {
		t.Errorf("Get after restart = %+v, %v; want %+v", got, err, queued)
	}
	if pending, err := secondService.Pending("tenant-a"); err != nil || !reflect.DeepEqual(pending, []domain.OutboxRecord{queued}) {
		t.Errorf("Pending after restart = %+v, %v", pending, err)
	}
	stats, err := secondService.FlushTenant("tenant-a", "admin", testAT.Add(time.Second))
	if err != nil {
		t.Fatalf("FlushTenant: %v", err)
	}
	if stats != (domain.FlushStats{Attempted: 1, Sent: 1, Failed: 0, DeadLettered: 0}) {
		t.Errorf("stats = %+v", stats)
	}
	if secondTransport.calls() != 1 || secondTransport.methods[0] != "PUT" ||
		secondTransport.uris[0] != "/tenants/tenant-a/events/evt-restart" ||
		!strings.Contains(secondTransport.bodies[0], `"eventId":"evt-restart"`) {
		t.Errorf("transport = %+v", secondTransport)
	}
	sent, err := secondService.Get("outbox-1")
	if err != nil || sent.State != domain.OutboxStateSent || !sent.UpdatedAt.Equal(testAT.Add(time.Second)) {
		t.Errorf("sent = %+v, %v", sent, err)
	}
	if pending, err := secondService.Pending("tenant-a"); err != nil || len(pending) != 0 {
		t.Errorf("Pending after flush = %+v, %v", pending, err)
	}
	nextEvent := persistenceEvent("evt-next", "suricata", "tenant-a", domain.DispositionPrevented)
	next, err := secondService.Enqueue(&nextEvent, "admin", testAT.Add(2*time.Second))
	if err != nil || next.MessageID != "outbox-2" {
		t.Errorf("next enqueue = %+v, %v; want outbox-2", next, err)
	}
}

func TestSQLiteOutboxStoreRejectsBlankDBFile(t *testing.T) {
	_, err := NewSQLiteOutboxStore("")
	if err == nil || err.Error() != "dbFile must not be null" {
		t.Fatalf("error = %v, want dbFile must not be null", err)
	}
}

func TestSQLiteOutboxStoreStateErrorWrapsCause(t *testing.T) {
	store, err := NewSQLiteOutboxStore(filepath.Join(t.TempDir(), "outbox.db"))
	if err != nil {
		t.Fatalf("NewSQLiteOutboxStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if _, err := store.Insert(outboxRecord("outbox-1", "tenant-a", "evt-1", domain.OutboxStateQueued, 0, "")); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	_, err = store.Insert(outboxRecord("outbox-2", "tenant-a", "evt-1", domain.OutboxStateQueued, 0, ""))
	requireStateError(t, err, "duplicate")
	if !strings.Contains(err.Error(), "UNIQUE constraint failed") {
		t.Errorf("expected the SQLite constraint cause to stay wrapped: %v", err)
	}
}
