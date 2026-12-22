package persistence

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"aegis-core/internal/application"
	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/stubs"
)

// SQLite enrolment store: field round-trip keyed by endpoint id alone,
// upsert-in-place (the heartbeat save), insertion-ordered tenant/all listings,
// fail-closed blank lookups, close/reopen persistence, idempotent discovery
// across a service restart, and lifecycle plus heartbeat state and the audit
// trail surviving a service restart.

func maximalEnrolmentRecord() domain.EnrolmentRecord {
	return domain.EnrolmentRecord{
		EndpointID:    "ep-1",
		AgentName:     "agent-1",
		State:         domain.EnrolmentStateActive,
		LastSeenAt:    time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC),
		CredentialRef: "vault/agent-1",
		TenantID:      "tenant-a",
	}
}

func testEnrolment(endpointID, tenantID string) domain.EnrolmentRecord {
	return domain.EnrolmentRecord{
		EndpointID:    endpointID,
		AgentName:     "agent-1",
		State:         domain.EnrolmentStateDiscovered,
		CredentialRef: "vault/agent-1",
		TenantID:      tenantID,
	}
}

func markTestEndpointActive(t *testing.T, service *application.EnrolmentService, endpointID string, at time.Time) domain.EnrolmentRecord {
	t.Helper()
	if _, err := service.Discover(endpointID, "agent-1", "vault/agent-1", "tenant-a", "admin", at); err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if _, err := service.BeginEnrolment(endpointID, "admin", at.Add(time.Second)); err != nil {
		t.Fatalf("BeginEnrolment: %v", err)
	}
	if _, err := service.StartEnrolment(endpointID, "admin", at.Add(2*time.Second)); err != nil {
		t.Fatalf("StartEnrolment: %v", err)
	}
	if _, err := service.MarkAuthenticated(endpointID, "admin", at.Add(3*time.Second)); err != nil {
		t.Fatalf("MarkAuthenticated: %v", err)
	}
	if _, err := service.MarkConfigured(endpointID, "admin", at.Add(4*time.Second)); err != nil {
		t.Fatalf("MarkConfigured: %v", err)
	}
	active, err := service.MarkActive(endpointID, "admin", at.Add(5*time.Second))
	if err != nil {
		t.Fatalf("MarkActive: %v", err)
	}
	return active
}

func TestSQLiteEnrolmentStoreSaveAndFindRoundTripAllFields(t *testing.T) {
	maximal := maximalEnrolmentRecord()
	minimal := domain.EnrolmentRecord{EndpointID: "ep-2"}
	store, err := NewSQLiteEnrolmentStore(filepath.Join(t.TempDir(), "enrolments.db"))
	if err != nil {
		t.Fatalf("NewSQLiteEnrolmentStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if stored, err := store.Save(maximal); err != nil || !reflect.DeepEqual(stored, maximal) {
		t.Fatalf("Save(maximal) = %+v, %v", stored, err)
	}
	if stored, err := store.Save(minimal); err != nil || !reflect.DeepEqual(stored, minimal) {
		t.Fatalf("Save(minimal) = %+v, %v", stored, err)
	}
	found, ok, err := store.FindByEndpointID("ep-1")
	if err != nil || !ok || !reflect.DeepEqual(found, maximal) {
		t.Fatalf("FindByEndpointID = %+v, %v, %v", found, ok, err)
	}
	if found.AgentName != "agent-1" || found.State != domain.EnrolmentStateActive ||
		!found.LastSeenAt.Equal(time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC)) ||
		found.CredentialRef != "vault/agent-1" || found.TenantID != "tenant-a" {
		t.Errorf("enrolment fields = %+v", found)
	}
	if foundMinimal, ok, err := store.FindByEndpointID("ep-2"); err != nil || !ok || !reflect.DeepEqual(foundMinimal, minimal) {
		t.Errorf("FindByEndpointID(ep-2) = %+v, %v, %v", foundMinimal, ok, err)
	}
	if _, ok, err := store.FindByEndpointID("missing"); err != nil || ok {
		t.Errorf("FindByEndpointID(missing) = ok %v, %v", ok, err)
	}
}

func TestSQLiteEnrolmentStoreSaveReplacesExistingRecordInPlace(t *testing.T) {
	degraded := domain.EnrolmentRecord{
		EndpointID:    "ep-1",
		AgentName:     "agent-1",
		State:         domain.EnrolmentStateDegraded,
		LastSeenAt:    testAT,
		CredentialRef: "vault/agent-1",
		TenantID:      "tenant-a",
	}
	otherTenant := domain.EnrolmentRecord{
		EndpointID:    "ep-2",
		AgentName:     "agent-2",
		State:         domain.EnrolmentStateDiscovered,
		CredentialRef: "vault/agent-2",
		TenantID:      "tenant-b",
	}
	store, err := NewSQLiteEnrolmentStore(filepath.Join(t.TempDir(), "enrolments.db"))
	if err != nil {
		t.Fatalf("NewSQLiteEnrolmentStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	for _, record := range []domain.EnrolmentRecord{degraded, otherTenant} {
		if _, err := store.Save(record); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}
	recovered := degraded.WithState(domain.EnrolmentStateActive).WithLastSeen(testAT.Add(20 * time.Second))
	if stored, err := store.Save(recovered); err != nil || !reflect.DeepEqual(stored, recovered) {
		t.Fatalf("Save(recovered) = %+v, %v", stored, err)
	}
	if found, _, _ := store.FindByEndpointID("ep-1"); !reflect.DeepEqual(found, recovered) {
		t.Errorf("FindByEndpointID = %+v, want %+v", found, recovered)
	}
	if all, _ := store.FindAll(); !reflect.DeepEqual(all, []domain.EnrolmentRecord{recovered, otherTenant}) {
		t.Errorf("FindAll = %+v", all)
	}
	if byTenant, _ := store.FindByTenant("tenant-a"); !reflect.DeepEqual(byTenant, []domain.EnrolmentRecord{recovered}) {
		t.Errorf("FindByTenant = %+v", byTenant)
	}
}

func TestSQLiteEnrolmentStoreListsKeepInsertionOrderAcrossTenants(t *testing.T) {
	tenantAFirst := testEnrolment("ep-1", "tenant-a")
	tenantBOnly := testEnrolment("ep-2", "tenant-b")
	tenantASecond := testEnrolment("ep-3", "tenant-a")
	store, err := NewSQLiteEnrolmentStore(filepath.Join(t.TempDir(), "enrolments.db"))
	if err != nil {
		t.Fatalf("NewSQLiteEnrolmentStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	for _, record := range []domain.EnrolmentRecord{tenantAFirst, tenantBOnly, tenantASecond} {
		if _, err := store.Save(record); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}
	if all, _ := store.FindAll(); !reflect.DeepEqual(all, []domain.EnrolmentRecord{tenantAFirst, tenantBOnly, tenantASecond}) {
		t.Errorf("FindAll = %+v", all)
	}
	if got, _ := store.FindByTenant("tenant-a"); !reflect.DeepEqual(got, []domain.EnrolmentRecord{tenantAFirst, tenantASecond}) {
		t.Errorf("FindByTenant(tenant-a) = %+v", got)
	}
	if got, _ := store.FindByTenant("tenant-b"); !reflect.DeepEqual(got, []domain.EnrolmentRecord{tenantBOnly}) {
		t.Errorf("FindByTenant(tenant-b) = %+v", got)
	}
	if got, _ := store.FindByTenant("tenant-c"); len(got) != 0 {
		t.Errorf("FindByTenant(tenant-c) = %+v", got)
	}
	copyResult, _ := store.FindByTenant("tenant-a")
	copyResult[0].AgentName = "mutated"
	if got, _ := store.FindByTenant("tenant-a"); len(got) != 2 || got[0].AgentName != "agent-1" {
		t.Errorf("FindByTenant result not defensive: %+v", got)
	}
}

func TestSQLiteEnrolmentStoreBlankLookupsFailClosedAndSaveRejectsBlankID(t *testing.T) {
	stored := testEnrolment("ep-1", "tenant-a")
	store, err := NewSQLiteEnrolmentStore(filepath.Join(t.TempDir(), "enrolments.db"))
	if err != nil {
		t.Fatalf("NewSQLiteEnrolmentStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if _, err := store.Save(stored); err != nil {
		t.Fatalf("Save: %v", err)
	}
	for _, id := range []string{"", " "} {
		if _, ok, err := store.FindByEndpointID(id); err != nil || ok {
			t.Errorf("FindByEndpointID(%q) = ok %v, %v", id, ok, err)
		}
		if got, err := store.FindByTenant(id); err != nil || len(got) != 0 {
			t.Errorf("FindByTenant(%q) = %+v, %v", id, got, err)
		}
	}
	if got, err := store.FindByTenant("tenant-b"); err != nil || len(got) != 0 {
		t.Errorf("FindByTenant(tenant-b) = %+v, %v", got, err)
	}
	if found, _, _ := store.FindByEndpointID("ep-1"); !reflect.DeepEqual(found, stored) {
		t.Errorf("stored record changed: %+v", found)
	}
	for _, id := range []string{"", " "} {
		record := domain.EnrolmentRecord{EndpointID: id, AgentName: "agent-1", State: domain.EnrolmentStateDiscovered, TenantID: "tenant-a"}
		_, err := store.Save(record)
		requireValidationError(t, err, "Save(blank endpointId)")
	}
}

func TestSQLiteEnrolmentStoreCloseAndReopenPreservesEnrolments(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "enrolments.db")
	stored := maximalEnrolmentRecord()
	first, err := NewSQLiteEnrolmentStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteEnrolmentStore: %v", err)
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
	reopened, err := NewSQLiteEnrolmentStore(dbFile)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	if found, ok, err := reopened.FindByEndpointID("ep-1"); err != nil || !ok || !reflect.DeepEqual(found, stored) {
		t.Errorf("FindByEndpointID after reopen = %+v, %v, %v", found, ok, err)
	}
	if all, err := reopened.FindAll(); err != nil || !reflect.DeepEqual(all, []domain.EnrolmentRecord{stored}) {
		t.Errorf("FindAll after reopen = %+v, %v", all, err)
	}
}

func TestSQLiteEnrolmentIdempotentDiscoverySurvivesServiceRestart(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "nested", "enrolments.db")
	auditDbFile := filepath.Join(dir, "nested", "enrolment-audit.db")
	firstStore, err := NewSQLiteEnrolmentStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteEnrolmentStore: %v", err)
	}
	firstAuditStore, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "enrolment")
	if err != nil {
		t.Fatalf("NewSQLiteAuditStoreWithNamespace: %v", err)
	}
	firstService, err := application.NewEnrolmentService(allowAllIdentityPort{}, firstStore, firstAuditStore)
	if err != nil {
		t.Fatalf("NewEnrolmentService: %v", err)
	}
	discovered, err := firstService.Discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", testAT)
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}
	trailBeforeRestart, err := firstService.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail: %v", err)
	}
	_ = firstStore.Close()
	_ = firstAuditStore.Close()

	reopened, err := NewSQLiteEnrolmentStore(dbFile)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	reopenedAudit, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "enrolment")
	if err != nil {
		t.Fatalf("reopen audit: %v", err)
	}
	defer func() { _ = reopenedAudit.Close() }()
	secondService, err := application.NewEnrolmentService(allowAllIdentityPort{}, reopened, reopenedAudit)
	if err != nil {
		t.Fatalf("NewEnrolmentService after restart: %v", err)
	}
	if got, err := secondService.GetForTenant("ep-1", "tenant-a"); err != nil || !reflect.DeepEqual(got, discovered) {
		t.Errorf("GetForTenant = %+v, %v; want %+v", got, err, discovered)
	}
	if trail, err := secondService.AuditTrail(); err != nil || !reflect.DeepEqual(trail, trailBeforeRestart) {
		t.Errorf("AuditTrail after restart = %+v, %v", trail, err)
	}
	again, err := secondService.Discover("ep-1", "agent-other", "vault/other", "tenant-a", "admin", testAT.Add(time.Second))
	if err != nil || !reflect.DeepEqual(again, discovered) || again.AgentName != "agent-1" || again.CredentialRef != "vault/agent-1" {
		t.Errorf("re-discovery = %+v, %v; want %+v", again, err, discovered)
	}
	if endpoints, _ := secondService.Endpoints(); len(endpoints) != 1 {
		t.Errorf("Endpoints size = %d, want 1", len(endpoints))
	}
	if trail, _ := secondService.AuditTrail(); !reflect.DeepEqual(trail, trailBeforeRestart) {
		t.Errorf("re-discovery appended audit: %+v", trail)
	}
	crossTenant, err := secondService.Discover("ep-1", "agent-other", "vault/other", "tenant-b", "admin", testAT.Add(2*time.Second))
	if err != nil || !reflect.DeepEqual(crossTenant, discovered) || crossTenant.TenantID != "tenant-a" {
		t.Errorf("cross-tenant discovery = %+v, %v", crossTenant, err)
	}
	if got, _ := secondService.EndpointsForTenant("tenant-a"); len(got) != 1 {
		t.Errorf("EndpointsForTenant(tenant-a) size = %d, want 1", len(got))
	}
	for _, tenant := range []string{"tenant-b", "", " "} {
		if got, _ := secondService.EndpointsForTenant(tenant); len(got) != 0 {
			t.Errorf("EndpointsForTenant(%q) = %+v, want empty", tenant, got)
		}
	}
	_, mismatchErr := secondService.GetForTenant("ep-1", "tenant-b")
	_, unknownErr := secondService.GetForTenant("missing", "tenant-a")
	requireValidationError(t, mismatchErr, "GetForTenant mismatch")
	requireValidationError(t, unknownErr, "GetForTenant unknown")
	if strings.ReplaceAll(unknownErr.Error(), "missing", "ep-1") != mismatchErr.Error() {
		t.Errorf("mismatch error %q should be indistinguishable from unknown error %q", mismatchErr, unknownErr)
	}
}

func TestSQLiteEnrolmentLifecycleTransitionAndHeartbeatSurviveRestart(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "enrolments.db")
	auditDbFile := filepath.Join(dir, "enrolment-audit.db")
	firstStore, err := NewSQLiteEnrolmentStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteEnrolmentStore: %v", err)
	}
	firstAuditStore, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "enrolment")
	if err != nil {
		t.Fatalf("NewSQLiteAuditStoreWithNamespace: %v", err)
	}
	firstService, err := application.NewEnrolmentService(allowAllIdentityPort{}, firstStore, firstAuditStore)
	if err != nil {
		t.Fatalf("NewEnrolmentService: %v", err)
	}
	markTestEndpointActive(t, firstService, "ep-1", testAT)
	if _, err := firstService.Degrade("ep-1", "admin", testAT.Add(10*time.Second)); err != nil {
		t.Fatalf("Degrade: %v", err)
	}
	trailBeforeRestart, err := firstService.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail: %v", err)
	}
	_ = firstStore.Close()
	_ = firstAuditStore.Close()

	secondStore, err := NewSQLiteEnrolmentStore(dbFile)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	secondAuditStore, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "enrolment")
	if err != nil {
		t.Fatalf("reopen audit: %v", err)
	}
	secondService, err := application.NewEnrolmentService(allowAllIdentityPort{}, secondStore, secondAuditStore)
	if err != nil {
		t.Fatalf("NewEnrolmentService second: %v", err)
	}
	degraded, err := secondService.GetForTenant("ep-1", "tenant-a")
	if err != nil || degraded.State != domain.EnrolmentStateDegraded || !degraded.LastSeenAt.Equal(testAT.Add(5*time.Second)) {
		t.Errorf("degraded after restart = %+v, %v", degraded, err)
	}
	if trail, err := secondService.AuditTrail(); err != nil || !reflect.DeepEqual(trail, trailBeforeRestart) {
		t.Errorf("AuditTrail after restart = %+v, %v", trail, err)
	}
	recovered, err := secondService.Heartbeat("ep-1", "admin", testAT.Add(20*time.Second))
	if err != nil {
		t.Fatalf("Heartbeat: %v", err)
	}
	if recovered.State != domain.EnrolmentStateActive || !recovered.LastSeenAt.Equal(testAT.Add(20*time.Second)) {
		t.Errorf("recovered = %+v", recovered)
	}
	trailAfterHeartbeat, err := secondService.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail after heartbeat: %v", err)
	}
	_ = secondStore.Close()
	_ = secondAuditStore.Close()

	reopened, err := NewSQLiteEnrolmentStore(dbFile)
	if err != nil {
		t.Fatalf("reopen third: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	reopenedAudit, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "enrolment")
	if err != nil {
		t.Fatalf("reopen audit third: %v", err)
	}
	defer func() { _ = reopenedAudit.Close() }()
	thirdService, err := application.NewEnrolmentService(allowAllIdentityPort{}, reopened, reopenedAudit)
	if err != nil {
		t.Fatalf("NewEnrolmentService third: %v", err)
	}
	if trail, err := thirdService.AuditTrail(); err != nil || !reflect.DeepEqual(trail, trailAfterHeartbeat) {
		t.Errorf("AuditTrail after second restart = %+v, %v", trail, err)
	}
	persisted, err := thirdService.Get("ep-1")
	if err != nil || persisted.State != domain.EnrolmentStateActive ||
		!persisted.LastSeenAt.Equal(testAT.Add(20*time.Second)) || persisted.AgentName != "agent-1" ||
		persisted.CredentialRef != "vault/agent-1" || persisted.TenantID != "tenant-a" {
		t.Errorf("persisted after second restart = %+v, %v", persisted, err)
	}
}

func TestSQLiteEnrolmentStoreRejectsBlankDBFileAndNilServiceDependencies(t *testing.T) {
	if _, err := NewSQLiteEnrolmentStore(""); err == nil || err.Error() != "dbFile must not be null" {
		t.Errorf("NewSQLiteEnrolmentStore(\"\") error = %v", err)
	}
	if _, err := application.NewEnrolmentService(nil, stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore()); err == nil {
		t.Error("NewEnrolmentService(nil identity) succeeded")
	}
	if _, err := application.NewEnrolmentService(allowAllIdentityPort{}, nil, stubs.NewInMemoryAuditStore()); err == nil {
		t.Error("NewEnrolmentService(nil store) succeeded")
	}
	if _, err := application.NewEnrolmentService(allowAllIdentityPort{}, stubs.NewInMemoryEnrolmentStore(), nil); err == nil {
		t.Error("NewEnrolmentService(nil audit) succeeded")
	}
}
