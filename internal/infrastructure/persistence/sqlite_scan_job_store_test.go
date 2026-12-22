package persistence

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"aegis-core/internal/application"
	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/stubs"
)

// SQLite scan-job store: field round-trip, idempotency-key lookup, upsert in
// place including moving a job to another tenant, ordered tenant/all listings
// with defensive copies, fail-closed blank lookups, save validation,
// close/reopen persistence, and jobs plus the generated-id sequence and the
// audit trail surviving an ExposureScanService restart.

func maximalScanJob() domain.ScanJob {
	return domain.ScanJob{
		JobID:          "scan-1",
		Kind:           domain.ScanKindAmass,
		Target:         "example.com",
		State:          domain.ScanJobStateCompleted,
		SubmittedAt:    time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC),
		SubmittedBy:    "admin",
		IdempotencyKey: "key-1",
		ResultSummary:  "amass:ok:example.com,with,commas",
		TenantID:       "tenant-a",
	}
}

func testScanJob(jobID, tenantID, idempotencyKey string) domain.ScanJob {
	return domain.ScanJob{
		JobID:          jobID,
		Kind:           domain.ScanKindNuclei,
		Target:         "target-" + jobID,
		State:          domain.ScanJobStateQueued,
		SubmittedAt:    testAT,
		SubmittedBy:    "admin",
		IdempotencyKey: idempotencyKey,
		TenantID:       tenantID,
	}
}

func TestSQLiteScanJobStoreSaveAndFindRoundTripAllFields(t *testing.T) {
	maximal := maximalScanJob()
	minimal := domain.ScanJob{JobID: "scan-2"}
	store, err := NewSQLiteScanJobStore(filepath.Join(t.TempDir(), "scan-jobs.db"))
	if err != nil {
		t.Fatalf("NewSQLiteScanJobStore: %v", err)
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
	found, ok, err := store.FindByJobID("scan-1")
	if err != nil || !ok || !reflect.DeepEqual(found, maximal) {
		t.Fatalf("FindByJobID = %+v, %v, %v; want %+v", found, ok, err, maximal)
	}
	if found.Kind != domain.ScanKindAmass || found.Target != "example.com" ||
		found.State != domain.ScanJobStateCompleted || found.SubmittedBy != "admin" ||
		found.IdempotencyKey != "key-1" || found.ResultSummary != "amass:ok:example.com,with,commas" ||
		found.TenantID != "tenant-a" {
		t.Errorf("scan job fields = %+v", found)
	}
	if want := time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC); !found.SubmittedAt.Equal(want) {
		t.Errorf("SubmittedAt = %v, want %v", found.SubmittedAt, want)
	}
	if foundMinimal, ok, err := store.FindByJobID("scan-2"); err != nil || !ok || !reflect.DeepEqual(foundMinimal, minimal) {
		t.Errorf("FindByJobID(scan-2) = %+v, %v, %v", foundMinimal, ok, err)
	}
	if byKey, ok, err := store.FindByIdempotencyKey("key-1"); err != nil || !ok || !reflect.DeepEqual(byKey, maximal) {
		t.Errorf("FindByIdempotencyKey(key-1) = %+v, %v, %v", byKey, ok, err)
	}
	if _, ok, err := store.FindByJobID("missing"); err != nil || ok {
		t.Errorf("FindByJobID(missing) = ok %v, %v", ok, err)
	}
	if _, ok, err := store.FindByIdempotencyKey("missing-key"); err != nil || ok {
		t.Errorf("FindByIdempotencyKey(missing) = ok %v, %v", ok, err)
	}
	if count, err := store.CountAll(); err != nil || count != 2 {
		t.Errorf("CountAll = %d, %v; want 2", count, err)
	}
}

func TestSQLiteScanJobStoreIdempotencyKeyLookupReturnsFirstInsertedAcrossTenants(t *testing.T) {
	first := testScanJob("scan-1", "tenant-a", "shared-key")
	second := testScanJob("scan-2", "tenant-b", "shared-key")
	store, err := NewSQLiteScanJobStore(filepath.Join(t.TempDir(), "scan-jobs.db"))
	if err != nil {
		t.Fatalf("NewSQLiteScanJobStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if _, err := store.Save(first); err != nil {
		t.Fatalf("Save(first): %v", err)
	}
	if _, err := store.Save(second); err != nil {
		t.Fatalf("Save(second): %v", err)
	}
	got, ok, err := store.FindByIdempotencyKey("shared-key")
	if err != nil || !ok || !reflect.DeepEqual(got, first) {
		t.Errorf("FindByIdempotencyKey = %+v, %v, %v; want first inserted %+v", got, ok, err, first)
	}
}

func TestSQLiteScanJobStoreSaveReplacesRecordInPlace(t *testing.T) {
	store, err := NewSQLiteScanJobStore(filepath.Join(t.TempDir(), "scan-jobs.db"))
	if err != nil {
		t.Fatalf("NewSQLiteScanJobStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	original := testScanJob("scan-1", "tenant-a", "key-1")
	other := testScanJob("scan-2", "tenant-a", "key-2")
	if _, err := store.Save(original); err != nil {
		t.Fatalf("Save(original): %v", err)
	}
	if _, err := store.Save(other); err != nil {
		t.Fatalf("Save(other): %v", err)
	}
	completed := original.WithStateAndResult(domain.ScanJobStateCompleted, "nuclei:ok:target-scan-1")
	if stored, err := store.Save(completed); err != nil || !reflect.DeepEqual(stored, completed) {
		t.Fatalf("Save(completed) = %+v, %v", stored, err)
	}
	if found, _, _ := store.FindByJobID("scan-1"); !reflect.DeepEqual(found, completed) {
		t.Errorf("FindByJobID = %+v, want %+v", found, completed)
	}
	if got, _ := store.FindByTenant("tenant-a"); !reflect.DeepEqual(got, []domain.ScanJob{completed, other}) {
		t.Errorf("FindByTenant after update = %+v", got)
	}
	if count, _ := store.CountAll(); count != 2 {
		t.Errorf("CountAll = %d, want 2", count)
	}
	moved := completed
	moved.TenantID = "tenant-b"
	if stored, err := store.Save(moved); err != nil || !reflect.DeepEqual(stored, moved) {
		t.Fatalf("Save(moved) = %+v, %v", stored, err)
	}
	if got, _ := store.FindByTenant("tenant-a"); !reflect.DeepEqual(got, []domain.ScanJob{other}) {
		t.Errorf("FindByTenant(tenant-a) after move = %+v", got)
	}
	if got, _ := store.FindByTenant("tenant-b"); !reflect.DeepEqual(got, []domain.ScanJob{moved}) {
		t.Errorf("FindByTenant(tenant-b) after move = %+v", got)
	}
	if count, _ := store.CountAll(); count != 2 {
		t.Errorf("CountAll after move = %d, want 2", count)
	}
}

func TestSQLiteScanJobStoreListsKeepInsertionOrderAcrossTenants(t *testing.T) {
	tenantAFirst := testScanJob("scan-1", "tenant-a", "key-1")
	tenantBOnly := testScanJob("scan-2", "tenant-b", "key-2")
	tenantASecond := testScanJob("scan-3", "tenant-a", "key-3")
	store, err := NewSQLiteScanJobStore(filepath.Join(t.TempDir(), "scan-jobs.db"))
	if err != nil {
		t.Fatalf("NewSQLiteScanJobStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	for _, record := range []domain.ScanJob{tenantAFirst, tenantBOnly, tenantASecond} {
		if _, err := store.Save(record); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}
	if got, _ := store.FindAll(); !reflect.DeepEqual(got, []domain.ScanJob{tenantAFirst, tenantBOnly, tenantASecond}) {
		t.Errorf("FindAll = %+v", got)
	}
	if got, _ := store.FindByTenant("tenant-a"); !reflect.DeepEqual(got, []domain.ScanJob{tenantAFirst, tenantASecond}) {
		t.Errorf("FindByTenant(tenant-a) = %+v", got)
	}
	if got, _ := store.FindByTenant("tenant-b"); !reflect.DeepEqual(got, []domain.ScanJob{tenantBOnly}) {
		t.Errorf("FindByTenant(tenant-b) = %+v", got)
	}
	if got, _ := store.FindByTenant("tenant-c"); len(got) != 0 {
		t.Errorf("FindByTenant(tenant-c) = %+v, want empty", got)
	}
	copyResult, _ := store.FindByTenant("tenant-a")
	copyResult[0].Target = "mutated"
	if got, _ := store.FindByTenant("tenant-a"); len(got) != 2 || got[0].Target != "target-scan-1" {
		t.Errorf("FindByTenant result not defensive: %+v", got)
	}
	allResult, _ := store.FindAll()
	allResult[0].Target = "mutated"
	if got, _ := store.FindAll(); len(got) != 3 || got[0].Target != "target-scan-1" {
		t.Errorf("FindAll result not defensive: %+v", got)
	}
}

func TestSQLiteScanJobStoreBlankLookupsFailClosedAndSaveRejectsBlankID(t *testing.T) {
	stored := testScanJob("scan-1", "tenant-a", "key-1")
	store, err := NewSQLiteScanJobStore(filepath.Join(t.TempDir(), "scan-jobs.db"))
	if err != nil {
		t.Fatalf("NewSQLiteScanJobStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if _, err := store.Save(stored); err != nil {
		t.Fatalf("Save: %v", err)
	}
	for _, id := range []string{"", " "} {
		if _, ok, err := store.FindByJobID(id); err != nil || ok {
			t.Errorf("FindByJobID(%q) = ok %v, %v", id, ok, err)
		}
		if _, ok, err := store.FindByIdempotencyKey(id); err != nil || ok {
			t.Errorf("FindByIdempotencyKey(%q) = ok %v, %v", id, ok, err)
		}
		if got, err := store.FindByTenant(id); err != nil || len(got) != 0 {
			t.Errorf("FindByTenant(%q) = %+v, %v", id, got, err)
		}
	}
	if found, _, _ := store.FindByJobID("scan-1"); !reflect.DeepEqual(found, stored) {
		t.Errorf("stored record changed: %+v", found)
	}
	for _, id := range []string{"", " "} {
		record := testScanJob(id, "tenant-a", "key-x")
		_, err := store.Save(record)
		requireValidationError(t, err, "Save(blank jobId)")
		if err != nil && err.Error() != "jobId must not be null or blank" {
			t.Errorf("Save(blank jobId) error = %q", err.Error())
		}
	}
	if count, _ := store.CountAll(); count != 1 {
		t.Errorf("CountAll = %d, want 1", count)
	}
}

func TestSQLiteScanJobStoreCloseAndReopenPreservesScanJobs(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "scan-jobs.db")
	stored := maximalScanJob()
	first, err := NewSQLiteScanJobStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteScanJobStore: %v", err)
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
	reopened, err := NewSQLiteScanJobStore(dbFile)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	if found, ok, err := reopened.FindByJobID("scan-1"); err != nil || !ok || !reflect.DeepEqual(found, stored) {
		t.Errorf("FindByJobID after reopen = %+v, %v, %v", found, ok, err)
	}
	if got, err := reopened.FindByTenant("tenant-a"); err != nil || !reflect.DeepEqual(got, []domain.ScanJob{stored}) {
		t.Errorf("FindByTenant after reopen = %+v, %v", got, err)
	}
	if count, err := reopened.CountAll(); err != nil || count != 1 {
		t.Errorf("CountAll after reopen = %d, %v", count, err)
	}
}

func TestSQLiteScanJobStoreScanJobsSurviveServiceRestartAndIDCounterContinues(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "nested", "scan-jobs.db")
	auditDbFile := filepath.Join(dir, "nested", "scan-audit.db")
	firstStore, err := NewSQLiteScanJobStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteScanJobStore: %v", err)
	}
	firstAuditStore, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "scan")
	if err != nil {
		t.Fatalf("NewSQLiteAuditStoreWithNamespace: %v", err)
	}
	firstService, err := application.NewExposureScanService(allowAllIdentityPort{}, stubs.NewFakeScanRunner(), firstStore, firstAuditStore)
	if err != nil {
		t.Fatalf("NewExposureScanService: %v", err)
	}
	first, err := firstService.Submit(domain.ScanKindAmass, "example.com", "tenant-a", "key-1", "admin", testAT)
	if err != nil || first.JobID != "scan-1" {
		t.Fatalf("Submit first = %+v, %v", first, err)
	}
	queuedSecond, err := firstService.Submit(domain.ScanKindNuclei, "other.example", "tenant-a", "key-2", "admin", testAT)
	if err != nil || queuedSecond.JobID != "scan-2" {
		t.Fatalf("Submit second = %+v, %v", queuedSecond, err)
	}
	polledFirst, err := firstService.Poll("scan-1", "admin", testAT.Add(time.Second))
	if err != nil || polledFirst.State != domain.ScanJobStateCompleted || polledFirst.ResultSummary != "amass:ok:example.com" {
		t.Fatalf("Poll first = %+v, %v", polledFirst, err)
	}
	trailBeforeRestart, err := firstService.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail: %v", err)
	}
	_ = firstStore.Close()
	_ = firstAuditStore.Close()

	secondStore, err := NewSQLiteScanJobStore(dbFile)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	secondAuditStore, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "scan")
	if err != nil {
		t.Fatalf("reopen audit: %v", err)
	}
	secondService, err := application.NewExposureScanService(allowAllIdentityPort{}, stubs.NewFakeScanRunner(), secondStore, secondAuditStore)
	if err != nil {
		t.Fatalf("NewExposureScanService second: %v", err)
	}
	if got, err := secondService.Get("scan-1"); err != nil || !reflect.DeepEqual(got, polledFirst) {
		t.Errorf("Get(scan-1) after restart = %+v, %v; want %+v", got, err, polledFirst)
	}
	if got, err := secondService.Get("scan-2"); err != nil || !reflect.DeepEqual(got, queuedSecond) {
		t.Errorf("Get(scan-2) after restart = %+v, %v; want %+v", got, err, queuedSecond)
	}
	if got, err := secondService.Jobs(); err != nil || !reflect.DeepEqual(got, []domain.ScanJob{polledFirst, queuedSecond}) {
		t.Errorf("Jobs after restart = %+v, %v", got, err)
	}
	if trail, err := secondService.AuditTrail(); err != nil || !reflect.DeepEqual(trail, trailBeforeRestart) {
		t.Errorf("AuditTrail after restart = %+v, %v; want %+v", trail, err, trailBeforeRestart)
	}
	deduped, err := secondService.Submit(domain.ScanKindAmass, "example.com", "tenant-a", "key-1", "admin", testAT.Add(2*time.Second))
	if err != nil || !reflect.DeepEqual(deduped, polledFirst) {
		t.Errorf("deduped submit after restart = %+v, %v; want %+v", deduped, err, polledFirst)
	}
	if jobs, _ := secondService.Jobs(); len(jobs) != 2 {
		t.Errorf("Jobs after dedupe = %d, want 2", len(jobs))
	}
	_, conflictErr := secondService.Submit(domain.ScanKindAmass, "example.com", "tenant-b", "key-1", "admin", testAT)
	requireValidationError(t, conflictErr, "conflicting idempotency key across tenants")
	if conflictErr.Error() != "idempotency key conflict" {
		t.Errorf("conflict error = %q, want idempotency key conflict", conflictErr.Error())
	}
	polledSecond, err := secondService.Poll("scan-2", "admin", testAT.Add(3*time.Second))
	if err != nil || polledSecond.State != domain.ScanJobStateCompleted || polledSecond.ResultSummary != "nuclei:ok:other.example" {
		t.Fatalf("Poll(scan-2) = %+v, %v", polledSecond, err)
	}
	third, err := secondService.Submit(domain.ScanKindNaabu, "third.example", "tenant-a", "key-3", "admin", testAT.Add(4*time.Second))
	if err != nil || third.JobID != "scan-3" {
		t.Fatalf("third submit = %+v, %v; want scan-3", third, err)
	}
	if jobs, _ := secondService.Jobs(); len(jobs) != 3 || jobs[0].JobID != "scan-1" || jobs[1].JobID != "scan-2" || jobs[2].JobID != "scan-3" {
		t.Errorf("Jobs = %+v", jobs)
	}
	trailAfterSecondPhase, err := secondService.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail second: %v", err)
	}
	_ = secondStore.Close()
	_ = secondAuditStore.Close()

	reopened, err := NewSQLiteScanJobStore(dbFile)
	if err != nil {
		t.Fatalf("reopen third store: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	reopenedAudit, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "scan")
	if err != nil {
		t.Fatalf("reopen third audit: %v", err)
	}
	defer func() { _ = reopenedAudit.Close() }()
	thirdService, err := application.NewExposureScanService(allowAllIdentityPort{}, stubs.NewFakeScanRunner(), reopened, reopenedAudit)
	if err != nil {
		t.Fatalf("NewExposureScanService third: %v", err)
	}
	if trail, err := thirdService.AuditTrail(); err != nil || !reflect.DeepEqual(trail, trailAfterSecondPhase) {
		t.Errorf("AuditTrail after second restart = %+v, %v", trail, err)
	}
	if got, err := thirdService.Get("scan-2"); err != nil || !reflect.DeepEqual(got, polledSecond) {
		t.Errorf("scan-2 after second restart = %+v, %v", got, err)
	}
	if got, err := thirdService.Get("scan-3"); err != nil || !reflect.DeepEqual(got, third) || got.State != domain.ScanJobStateQueued || got.ResultSummary != "" {
		t.Errorf("scan-3 after second restart = %+v, %v", got, err)
	}
}

func TestSQLiteScanJobStoreRejectsBlankDBFileAndNilServiceDependencies(t *testing.T) {
	if _, err := NewSQLiteScanJobStore(""); err == nil || err.Error() != "dbFile must not be null" {
		t.Errorf("NewSQLiteScanJobStore(\"\") error = %v, want dbFile must not be null", err)
	}
	fakeRunner := stubs.NewFakeScanRunner()
	if _, err := application.NewExposureScanService(nil, fakeRunner, stubs.NewInMemoryScanJobStore(), stubs.NewInMemoryAuditStore()); err == nil {
		t.Error("NewExposureScanService(nil identity) succeeded")
	}
	if _, err := application.NewExposureScanService(allowAllIdentityPort{}, nil, stubs.NewInMemoryScanJobStore(), stubs.NewInMemoryAuditStore()); err == nil {
		t.Error("NewExposureScanService(nil runner) succeeded")
	}
	if _, err := application.NewExposureScanService(allowAllIdentityPort{}, fakeRunner, nil, stubs.NewInMemoryAuditStore()); err == nil {
		t.Error("NewExposureScanService(nil store) succeeded")
	}
	if _, err := application.NewExposureScanService(allowAllIdentityPort{}, fakeRunner, stubs.NewInMemoryScanJobStore(), nil); err == nil {
		t.Error("NewExposureScanService(nil audit) succeeded")
	}
}
