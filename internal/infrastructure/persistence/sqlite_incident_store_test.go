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

// SQLite incident store: field round-trip keyed by incident id alone
// (constituent and reason lists preserved losslessly, in order, including ids
// containing commas and empty lists), upsert replacing constituents/reasons
// exactly with no stale rows, tenant isolation, fail-closed blank lookups,
// close/reopen persistence, and incident state plus the generated-id sequence
// and the audit trail surviving a service restart.

func maximalIncidentRecord() domain.IncidentRecord {
	return domain.NewIncidentRecord(
		"inc-1",
		"tenant-a",
		"flow-1",
		[]string{"evt,with,commas", "evt-2", "evt,with,commas"},
		[]string{"CORROBORATED_PREVENTED", "SECOND_REASON"},
		domain.IncidentStateUnderInvestigation,
		"analyst",
		time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC),
		time.Date(2026, 12, 15, 0, 0, 1, 987654321, time.UTC),
	)
}

func testIncident(incidentID, tenantID string, constituentEventIDs []string) domain.IncidentRecord {
	return domain.NewIncidentRecord(
		incidentID,
		tenantID,
		"flow-"+incidentID,
		constituentEventIDs,
		[]string{"CORROBORATED_PREVENTED"},
		domain.IncidentStateCandidate,
		"",
		testAT,
		testAT,
	)
}

func createTestCandidate(
	t *testing.T,
	service *application.IncidentService,
	groupKey, firstEventID, secondEventID string,
) domain.IncidentRecord {
	t.Helper()
	first := persistenceEvent(firstEventID, "suricata", "tenant-a", domain.DispositionPrevented)
	second := persistenceEvent(secondEventID, "zeek", "tenant-a", domain.DispositionDetected)
	group := domain.NewCorrelationGroup(groupKey, []domain.NormalizedEvent{first, second})
	promo, err := application.NewPromotionService().Promote(&group)
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	candidate, err := service.CreateCandidate(&promo, &group, "tenant-a", "analyst", testAT)
	if err != nil {
		t.Fatalf("CreateCandidate: %v", err)
	}
	return candidate
}

func TestSQLiteIncidentStoreSaveAndFindRoundTripAllFields(t *testing.T) {
	maximal := maximalIncidentRecord()
	minimal := domain.NewIncidentRecord("inc-2", "", "", nil, nil, "", "", time.Time{}, time.Time{})
	store, err := NewSQLiteIncidentStore(filepath.Join(t.TempDir(), "incidents.db"))
	if err != nil {
		t.Fatalf("NewSQLiteIncidentStore: %v", err)
	}
	defer func() {
		if err := store.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	}()
	if stored, err := store.Save(maximal); err != nil || !reflect.DeepEqual(stored, maximal) {
		t.Fatalf("Save(maximal) = %+v, %v", stored, err)
	}
	if stored, err := store.Save(minimal); err != nil || !reflect.DeepEqual(stored, minimal) {
		t.Fatalf("Save(minimal) = %+v, %v", stored, err)
	}
	found, ok, err := store.FindByIncidentID("inc-1")
	if err != nil || !ok || !reflect.DeepEqual(found, maximal) {
		t.Fatalf("FindByIncidentID = %+v, %v, %v; want %+v", found, ok, err, maximal)
	}
	if found.IncidentID != "inc-1" || found.TenantID != "tenant-a" || found.GroupKey != "flow-1" {
		t.Errorf("scalar fields = %+v", found)
	}
	if want := []string{"evt,with,commas", "evt-2", "evt,with,commas"}; !reflect.DeepEqual(found.ConstituentEventIDs, want) {
		t.Errorf("ConstituentEventIDs = %v, want %v", found.ConstituentEventIDs, want)
	}
	if want := []string{"CORROBORATED_PREVENTED", "SECOND_REASON"}; !reflect.DeepEqual(found.Reasons, want) {
		t.Errorf("Reasons = %v, want %v", found.Reasons, want)
	}
	if found.State != domain.IncidentStateUnderInvestigation || found.Assignee != "analyst" {
		t.Errorf("state/assignee = %v / %q", found.State, found.Assignee)
	}
	if want := time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC); !found.CreatedAt.Equal(want) {
		t.Errorf("CreatedAt = %v, want %v", found.CreatedAt, want)
	}
	if want := time.Date(2026, 12, 15, 0, 0, 1, 987654321, time.UTC); !found.UpdatedAt.Equal(want) {
		t.Errorf("UpdatedAt = %v, want %v", found.UpdatedAt, want)
	}

	foundMinimal, ok, err := store.FindByIncidentID("inc-2")
	if err != nil || !ok || !reflect.DeepEqual(foundMinimal, minimal) {
		t.Errorf("FindByIncidentID(inc-2) = %+v, %v, %v", foundMinimal, ok, err)
	}
	if len(foundMinimal.ConstituentEventIDs) != 0 || len(foundMinimal.Reasons) != 0 {
		t.Errorf("minimal lists = %v / %v, want empty", foundMinimal.ConstituentEventIDs, foundMinimal.Reasons)
	}
	if _, ok, err := store.FindByIncidentID("missing"); err != nil || ok {
		t.Errorf("FindByIncidentID(missing) = ok %v, %v", ok, err)
	}
	if count, err := store.CountAll(); err != nil || count != 2 {
		t.Errorf("CountAll = %d, %v; want 2", count, err)
	}
}

func TestSQLiteIncidentStoreSaveReplacesExistingRecordAndConstituentsExactly(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "incidents.db")
	original := domain.NewIncidentRecord(
		"inc-1", "tenant-a", "flow-1",
		[]string{"evt-1", "evt-2", "evt-3"}, []string{"R1", "R2"},
		domain.IncidentStateCandidate, "", testAT, testAT,
	)
	tenantASecond := testIncident("inc-3", "tenant-a", []string{"evt-a3"})
	replacement := domain.NewIncidentRecord(
		"inc-1", "tenant-a", "flow-1",
		[]string{"evt-9"}, []string{"R9"},
		domain.IncidentStateTriaged, "", testAT, testAT.Add(5*time.Second),
	)
	firstStore, err := NewSQLiteIncidentStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteIncidentStore: %v", err)
	}
	if _, err := firstStore.Save(original); err != nil {
		t.Fatalf("Save(original): %v", err)
	}
	if _, err := firstStore.Save(tenantASecond); err != nil {
		t.Fatalf("Save(tenantASecond): %v", err)
	}
	if stored, err := firstStore.Save(replacement); err != nil || !reflect.DeepEqual(stored, replacement) {
		t.Fatalf("Save(replacement) = %+v, %v", stored, err)
	}
	if found, _, _ := firstStore.FindByIncidentID("inc-1"); !reflect.DeepEqual(found, replacement) {
		t.Errorf("FindByIncidentID = %+v, want %+v", found, replacement)
	}
	if got, _ := firstStore.FindByTenant("tenant-a"); !reflect.DeepEqual(got, []domain.IncidentRecord{replacement, tenantASecond}) {
		t.Errorf("FindByTenant = %+v", got)
	}
	if count, _ := firstStore.CountAll(); count != 2 {
		t.Errorf("CountAll = %d, want 2", count)
	}
	if err := firstStore.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := NewSQLiteIncidentStore(dbFile)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	found, ok, err := reopened.FindByIncidentID("inc-1")
	if err != nil || !ok || !reflect.DeepEqual(found, replacement) {
		t.Fatalf("FindByIncidentID after reopen = %+v, %v, %v", found, ok, err)
	}
	if want := []string{"evt-9"}; !reflect.DeepEqual(found.ConstituentEventIDs, want) {
		t.Errorf("ConstituentEventIDs = %v, want %v (stale child rows?)", found.ConstituentEventIDs, want)
	}
	if want := []string{"R9"}; !reflect.DeepEqual(found.Reasons, want) {
		t.Errorf("Reasons = %v, want %v (stale child rows?)", found.Reasons, want)
	}
	if count, _ := reopened.CountAll(); count != 2 {
		t.Errorf("CountAll after reopen = %d, want 2", count)
	}
}

func TestSQLiteIncidentStoreFindByTenantKeepsInsertionOrderAndIsolatesTenants(t *testing.T) {
	tenantAFirst := testIncident("inc-1", "tenant-a", []string{"evt-1"})
	tenantBOnly := testIncident("inc-2", "tenant-b", []string{"evt-2"})
	tenantASecond := testIncident("inc-3", "tenant-a", []string{"evt-3"})
	store, err := NewSQLiteIncidentStore(filepath.Join(t.TempDir(), "incidents.db"))
	if err != nil {
		t.Fatalf("NewSQLiteIncidentStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	for _, record := range []domain.IncidentRecord{tenantAFirst, tenantBOnly, tenantASecond} {
		if _, err := store.Save(record); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}
	if got, _ := store.FindByTenant("tenant-a"); !reflect.DeepEqual(got, []domain.IncidentRecord{tenantAFirst, tenantASecond}) {
		t.Errorf("FindByTenant(tenant-a) = %+v", got)
	}
	if got, _ := store.FindByTenant("tenant-b"); !reflect.DeepEqual(got, []domain.IncidentRecord{tenantBOnly}) {
		t.Errorf("FindByTenant(tenant-b) = %+v", got)
	}
	if got, _ := store.FindByTenant("tenant-c"); len(got) != 0 {
		t.Errorf("FindByTenant(tenant-c) = %+v, want empty", got)
	}
	if count, _ := store.CountAll(); count != 3 {
		t.Errorf("CountAll = %d, want 3", count)
	}
	copyResult, _ := store.FindByTenant("tenant-a")
	copyResult[0].ConstituentEventIDs[0] = "mutated"
	copyResult[0].Reasons[0] = "mutated"
	copyResult[0] = domain.IncidentRecord{}
	if got, _ := store.FindByTenant("tenant-a"); len(got) != 2 || got[0].ConstituentEventIDs[0] != "evt-1" || got[0].Reasons[0] != "CORROBORATED_PREVENTED" {
		t.Errorf("FindByTenant result not defensive: %+v", got)
	}
}

func TestSQLiteIncidentStoreBlankLookupsFailClosedAndSaveRejectsBlankID(t *testing.T) {
	stored := testIncident("inc-1", "tenant-a", []string{"evt-1"})
	store, err := NewSQLiteIncidentStore(filepath.Join(t.TempDir(), "incidents.db"))
	if err != nil {
		t.Fatalf("NewSQLiteIncidentStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if _, err := store.Save(stored); err != nil {
		t.Fatalf("Save: %v", err)
	}
	for _, id := range []string{"", " "} {
		if _, ok, err := store.FindByIncidentID(id); err != nil || ok {
			t.Errorf("FindByIncidentID(%q) = ok %v, %v", id, ok, err)
		}
		if got, err := store.FindByTenant(id); err != nil || len(got) != 0 {
			t.Errorf("FindByTenant(%q) = %+v, %v", id, got, err)
		}
	}
	if got, err := store.FindByTenant("tenant-b"); err != nil || len(got) != 0 {
		t.Errorf("FindByTenant(tenant-b) = %+v, %v", got, err)
	}
	if found, ok, err := store.FindByIncidentID("inc-1"); err != nil || !ok || !reflect.DeepEqual(found, stored) {
		t.Errorf("stored record changed: %+v, %v, %v", found, ok, err)
	}
	for _, id := range []string{"", " "} {
		record := domain.NewIncidentRecord(
			id, "tenant-a", "flow-1", nil, nil,
			domain.IncidentStateCandidate, "", testAT, testAT,
		)
		_, err := store.Save(record)
		requireValidationError(t, err, "Save(blank incidentId)")
	}
	if count, _ := store.CountAll(); count != 1 {
		t.Errorf("CountAll = %d, want 1", count)
	}
}

func TestSQLiteIncidentStoreCloseAndReopenPreservesIncidents(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "incidents.db")
	stored := maximalIncidentRecord()
	first, err := NewSQLiteIncidentStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteIncidentStore: %v", err)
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
	reopened, err := NewSQLiteIncidentStore(dbFile)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	if found, ok, err := reopened.FindByIncidentID("inc-1"); err != nil || !ok || !reflect.DeepEqual(found, stored) {
		t.Errorf("FindByIncidentID after reopen = %+v, %v, %v", found, ok, err)
	}
	if got, err := reopened.FindByTenant("tenant-a"); err != nil || !reflect.DeepEqual(got, []domain.IncidentRecord{stored}) {
		t.Errorf("FindByTenant after reopen = %+v, %v", got, err)
	}
	if count, err := reopened.CountAll(); err != nil || count != 1 {
		t.Errorf("CountAll after reopen = %d, %v", count, err)
	}
}

func TestSQLiteIncidentStoreIncidentAndTransitionsSurviveServiceRestart(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "nested", "incidents.db")
	auditDbFile := filepath.Join(dir, "nested", "incident-audit.db")
	firstStore, err := NewSQLiteIncidentStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteIncidentStore: %v", err)
	}
	firstAuditStore, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "incident")
	if err != nil {
		t.Fatalf("NewSQLiteAuditStoreWithNamespace: %v", err)
	}
	firstService, err := application.NewIncidentService(allowAllIdentityPort{}, firstStore, firstAuditStore)
	if err != nil {
		t.Fatalf("NewIncidentService: %v", err)
	}
	candidate := createTestCandidate(t, firstService, "flow-1", "evt-1", "evt-2")
	if candidate.IncidentID != "inc-1" || !reflect.DeepEqual(candidate.ConstituentEventIDs, []string{"evt-1", "evt-2"}) {
		t.Fatalf("candidate = %+v", candidate)
	}
	triaged, err := firstService.Triage(candidate.IncidentID, "analyst", testAT.Add(time.Second))
	if err != nil {
		t.Fatalf("Triage: %v", err)
	}
	trailBeforeRestart, err := firstService.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail: %v", err)
	}
	_ = firstStore.Close()
	_ = firstAuditStore.Close()

	secondStore, err := NewSQLiteIncidentStore(dbFile)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	secondAuditStore, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "incident")
	if err != nil {
		t.Fatalf("reopen audit: %v", err)
	}
	secondService, err := application.NewIncidentService(allowAllIdentityPort{}, secondStore, secondAuditStore)
	if err != nil {
		t.Fatalf("NewIncidentService second: %v", err)
	}
	got, err := secondService.Get("inc-1", "tenant-a")
	if err != nil || !reflect.DeepEqual(got, triaged) {
		t.Fatalf("Get after restart = %+v, %v; want %+v", got, err, triaged)
	}
	if !reflect.DeepEqual(got.ConstituentEventIDs, []string{"evt-1", "evt-2"}) {
		t.Errorf("constituents after restart = %v", got.ConstituentEventIDs)
	}
	if trail, err := secondService.AuditTrail(); err != nil || !reflect.DeepEqual(trail, trailBeforeRestart) {
		t.Errorf("AuditTrail after restart = %+v, %v; want %+v", trail, err, trailBeforeRestart)
	}
	_, mismatchErr := secondService.Get("inc-1", "tenant-b")
	_, unknownErr := secondService.Get("missing", "tenant-a")
	requireValidationError(t, mismatchErr, "cross-tenant Get")
	requireValidationError(t, unknownErr, "unknown Get")
	if strings.ReplaceAll(unknownErr.Error(), "missing", "inc-1") != mismatchErr.Error() {
		t.Errorf("mismatch error %q should be indistinguishable from unknown error %q", mismatchErr, unknownErr)
	}
	confirmed, err := secondService.Confirm("inc-1", "analyst", testAT.Add(2*time.Second))
	if err != nil || confirmed.State != domain.IncidentStateConfirmed {
		t.Fatalf("Confirm = %+v, %v", confirmed, err)
	}
	secondCandidate := createTestCandidate(t, secondService, "flow-2", "evt-3", "evt-4")
	if secondCandidate.IncidentID != "inc-2" {
		t.Errorf("second candidate id = %q, want inc-2", secondCandidate.IncidentID)
	}
	if got, err := secondService.Incidents("tenant-a"); err != nil || !reflect.DeepEqual(got, []domain.IncidentRecord{confirmed, secondCandidate}) {
		t.Errorf("Incidents = %+v, %v", got, err)
	}
	trailAfterSecondPhase, err := secondService.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail second: %v", err)
	}
	_ = secondStore.Close()
	_ = secondAuditStore.Close()

	reopened, err := NewSQLiteIncidentStore(dbFile)
	if err != nil {
		t.Fatalf("reopen third store: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	reopenedAudit, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "incident")
	if err != nil {
		t.Fatalf("reopen third audit: %v", err)
	}
	defer func() { _ = reopenedAudit.Close() }()
	thirdService, err := application.NewIncidentService(allowAllIdentityPort{}, reopened, reopenedAudit)
	if err != nil {
		t.Fatalf("NewIncidentService third: %v", err)
	}
	if trail, err := thirdService.AuditTrail(); err != nil || !reflect.DeepEqual(trail, trailAfterSecondPhase) {
		t.Errorf("AuditTrail after second restart = %+v, %v", trail, err)
	}
	if got, err := thirdService.Get("inc-1", "tenant-a"); err != nil || !reflect.DeepEqual(got, confirmed) {
		t.Errorf("inc-1 after second restart = %+v, %v; want %+v", got, err, confirmed)
	} else if !reflect.DeepEqual(got.ConstituentEventIDs, []string{"evt-1", "evt-2"}) ||
		!reflect.DeepEqual(got.Reasons, []string{"CORROBORATED_PREVENTED"}) {
		t.Errorf("inc-1 lists after second restart = %v / %v", got.ConstituentEventIDs, got.Reasons)
	}
	if got, err := thirdService.Get("inc-2", "tenant-a"); err != nil || !reflect.DeepEqual(got.ConstituentEventIDs, []string{"evt-3", "evt-4"}) {
		t.Errorf("inc-2 after second restart = %+v, %v", got, err)
	}
	investigating, err := thirdService.StartInvestigation("inc-1", "analyst", testAT.Add(3*time.Second))
	if err != nil || investigating.State != domain.IncidentStateUnderInvestigation || investigating.Assignee != "analyst" {
		t.Errorf("StartInvestigation = %+v, %v", investigating, err)
	}
}

func TestSQLiteIncidentStoreRejectsBlankDBFileAndNilServiceDependencies(t *testing.T) {
	if _, err := NewSQLiteIncidentStore(""); err == nil || err.Error() != "dbFile must not be null" {
		t.Errorf("NewSQLiteIncidentStore(\"\") error = %v, want dbFile must not be null", err)
	}
	if _, err := application.NewIncidentService(nil, stubs.NewInMemoryIncidentStore(), stubs.NewInMemoryAuditStore()); err == nil {
		t.Error("NewIncidentService(nil identity) succeeded")
	}
	if _, err := application.NewIncidentService(allowAllIdentityPort{}, nil, stubs.NewInMemoryAuditStore()); err == nil {
		t.Error("NewIncidentService(nil store) succeeded")
	}
	if _, err := application.NewIncidentService(allowAllIdentityPort{}, stubs.NewInMemoryIncidentStore(), nil); err == nil {
		t.Error("NewIncidentService(nil audit) succeeded")
	}
}
