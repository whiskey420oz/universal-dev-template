package application

import (
	"reflect"
	"testing"
	"time"

	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/stubs"
)

var scanTestAT = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

func newTestScanService(t *testing.T, identity domain.IdentityPort) *ExposureScanService {
	t.Helper()
	service, err := NewExposureScanService(
		identity, stubs.NewFakeScanRunner(), stubs.NewInMemoryScanJobStore(), stubs.NewInMemoryAuditStore())
	if err != nil {
		t.Fatalf("NewExposureScanService returned error: %v", err)
	}
	return service
}

func scanAuditActions(t *testing.T, service *ExposureScanService) []string {
	t.Helper()
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	actions := make([]string, len(trail))
	for i, record := range trail {
		actions[i] = record.Action
	}
	return actions
}

func TestScanJobSubmitThenPollCompletesWithResultSummary(t *testing.T) {
	service := newTestScanService(t, allowAllIdentityPort{})

	submitted, err := service.Submit(domain.ScanKindAmass, "example.com", "tenant-a", "key-1", "admin", scanTestAT)
	if err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if submitted.JobID != "scan-1" {
		t.Fatalf("jobId = %q, want scan-1", submitted.JobID)
	}
	if submitted.Kind != domain.ScanKindAmass {
		t.Fatalf("kind = %s, want AMASS", submitted.Kind)
	}
	if submitted.Target != "example.com" {
		t.Fatalf("target = %q, want example.com", submitted.Target)
	}
	if submitted.State != domain.ScanJobStateQueued {
		t.Fatalf("state = %s, want QUEUED", submitted.State)
	}
	if !submitted.SubmittedAt.Equal(scanTestAT) {
		t.Fatalf("submittedAt = %v, want %v", submitted.SubmittedAt, scanTestAT)
	}
	if submitted.SubmittedBy != "admin" {
		t.Fatalf("submittedBy = %q, want admin", submitted.SubmittedBy)
	}
	if submitted.IdempotencyKey != "key-1" {
		t.Fatalf("idempotencyKey = %q, want key-1", submitted.IdempotencyKey)
	}
	if submitted.TenantID != "tenant-a" {
		t.Fatalf("tenantId = %q, want tenant-a", submitted.TenantID)
	}
	if submitted.ResultSummary != "" {
		t.Fatalf("resultSummary = %q, want blank", submitted.ResultSummary)
	}

	polled, err := service.Poll("scan-1", "admin", scanTestAT.Add(time.Second))
	if err != nil {
		t.Fatalf("Poll returned error: %v", err)
	}
	if polled.State != domain.ScanJobStateCompleted {
		t.Fatalf("polled.state = %s, want COMPLETED", polled.State)
	}
	if polled.ResultSummary != "amass:ok:example.com" {
		t.Fatalf("polled.resultSummary = %q, want amass:ok:example.com", polled.ResultSummary)
	}
	stored, err := service.Get("scan-1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.State != domain.ScanJobStateCompleted {
		t.Fatalf("stored.state = %s, want COMPLETED", stored.State)
	}
	wantActions := []string{"SUBMIT", "RUNNING", "COMPLETED"}
	if got := scanAuditActions(t, service); !reflect.DeepEqual(got, wantActions) {
		t.Fatalf("audit actions = %v, want %v", got, wantActions)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if trail[2].Detail != "amass:ok:example.com" {
		t.Fatalf("trail[2].detail = %q, want amass:ok:example.com", trail[2].Detail)
	}
}

func TestScanJobIdempotentResubmitReturnsSameJobWithoutNewJob(t *testing.T) {
	service := newTestScanService(t, allowAllIdentityPort{})
	first, err := service.Submit(domain.ScanKindNuclei, "example.com", "tenant-a", "key-1", "admin", scanTestAT)
	if err != nil {
		t.Fatalf("first Submit returned error: %v", err)
	}

	again, err := service.Submit(
		domain.ScanKindNuclei, "example.com", "tenant-a", "key-1", "admin", scanTestAT.Add(time.Second))
	if err != nil {
		t.Fatalf("second Submit returned error: %v", err)
	}

	if !reflect.DeepEqual(first, again) {
		t.Fatalf("second Submit = %+v, want %+v", again, first)
	}
	if again.JobID != "scan-1" {
		t.Fatalf("again.jobId = %q, want scan-1", again.JobID)
	}
	jobs, err := service.Jobs()
	if err != nil {
		t.Fatalf("Jobs returned error: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("jobs length = %d, want 1", len(jobs))
	}
	wantActions := []string{"SUBMIT", "SUBMIT_DEDUPED"}
	if got := scanAuditActions(t, service); !reflect.DeepEqual(got, wantActions) {
		t.Fatalf("audit actions = %v, want %v", got, wantActions)
	}
}

func TestScanJobSameKeyWithDifferentTargetOrKindIsConflictAndStoresNothingNew(t *testing.T) {
	service := newTestScanService(t, allowAllIdentityPort{})
	if _, err := service.Submit(domain.ScanKindAmass, "example.com", "tenant-a", "key-1", "admin", scanTestAT); err != nil {
		t.Fatalf("first Submit returned error: %v", err)
	}

	_, err := service.Submit(domain.ScanKindAmass, "other.example", "tenant-a", "key-1", "admin", scanTestAT)
	requireValidationError(t, err, "idempotency key conflict")
	_, err = service.Submit(domain.ScanKindNaabu, "example.com", "tenant-a", "key-1", "admin", scanTestAT)
	requireValidationError(t, err, "idempotency key conflict")

	jobs, err := service.Jobs()
	if err != nil {
		t.Fatalf("Jobs returned error: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("jobs length = %d, want 1", len(jobs))
	}
	stored, err := service.Get("scan-1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.State != domain.ScanJobStateQueued {
		t.Fatalf("stored.state = %s, want QUEUED", stored.State)
	}
	if stored.Target != "example.com" {
		t.Fatalf("stored.target = %q, want example.com", stored.Target)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 1 {
		t.Fatalf("audit trail length = %d, want 1", len(trail))
	}
}

func TestScanJobRunnerFailureTargetEndsFailedAfterPollWithBlankResult(t *testing.T) {
	service := newTestScanService(t, allowAllIdentityPort{})
	if _, err := service.Submit(domain.ScanKindNaabu, "fail.example", "tenant-a", "key-1", "admin", scanTestAT); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	polled, err := service.Poll("scan-1", "admin", scanTestAT.Add(time.Second))
	if err != nil {
		t.Fatalf("Poll returned error: %v", err)
	}

	if polled.State != domain.ScanJobStateFailed {
		t.Fatalf("polled.state = %s, want FAILED", polled.State)
	}
	if polled.ResultSummary != "" {
		t.Fatalf("polled.resultSummary = %q, want blank", polled.ResultSummary)
	}
	stored, err := service.Get("scan-1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.State != domain.ScanJobStateFailed {
		t.Fatalf("stored.state = %s, want FAILED", stored.State)
	}
	wantActions := []string{"SUBMIT", "RUNNING", "FAILED"}
	if got := scanAuditActions(t, service); !reflect.DeepEqual(got, wantActions) {
		t.Fatalf("audit actions = %v, want %v", got, wantActions)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if trail[2].Detail != "simulated scan failure" {
		t.Fatalf("trail[2].detail = %q, want simulated scan failure", trail[2].Detail)
	}

	auditSize := len(trail)
	again, err := service.Poll("scan-1", "admin", scanTestAT.Add(2*time.Second))
	if err != nil {
		t.Fatalf("second Poll returned error: %v", err)
	}
	if again.State != domain.ScanJobStateFailed {
		t.Fatalf("again.state = %s, want FAILED", again.State)
	}
	trail, err = service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != auditSize {
		t.Fatalf("audit trail length = %d, want %d", len(trail), auditSize)
	}
}

func TestScanJobCancelQueuedWorksAndPollAfterwardsIsUnchanged(t *testing.T) {
	service := newTestScanService(t, allowAllIdentityPort{})
	if _, err := service.Submit(domain.ScanKindNuclei, "example.com", "tenant-a", "key-1", "admin", scanTestAT); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	cancelled, err := service.Cancel("scan-1", "admin", scanTestAT.Add(time.Second))
	if err != nil {
		t.Fatalf("Cancel returned error: %v", err)
	}
	if cancelled.State != domain.ScanJobStateCancelled {
		t.Fatalf("cancelled.state = %s, want CANCELLED", cancelled.State)
	}
	if cancelled.ResultSummary != "" {
		t.Fatalf("cancelled.resultSummary = %q, want blank", cancelled.ResultSummary)
	}
	wantActions := []string{"SUBMIT", "CANCEL"}
	if got := scanAuditActions(t, service); !reflect.DeepEqual(got, wantActions) {
		t.Fatalf("audit actions = %v, want %v", got, wantActions)
	}

	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	auditSize := len(trail)
	polled, err := service.Poll("scan-1", "admin", scanTestAT.Add(2*time.Second))
	if err != nil {
		t.Fatalf("Poll returned error: %v", err)
	}
	if polled.State != domain.ScanJobStateCancelled {
		t.Fatalf("polled.state = %s, want CANCELLED", polled.State)
	}
	trail, err = service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != auditSize {
		t.Fatalf("audit trail length = %d, want %d", len(trail), auditSize)
	}

	_, err = service.Cancel("scan-1", "admin", scanTestAT.Add(3*time.Second))
	requireStateError(t, err, "")
}

func TestScanJobCancelCompletedIsRejected(t *testing.T) {
	service := newTestScanService(t, allowAllIdentityPort{})
	if _, err := service.Submit(domain.ScanKindAmass, "example.com", "tenant-a", "key-1", "admin", scanTestAT); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if _, err := service.Poll("scan-1", "admin", scanTestAT.Add(time.Second)); err != nil {
		t.Fatalf("Poll returned error: %v", err)
	}

	_, err := service.Cancel("scan-1", "admin", scanTestAT.Add(2*time.Second))
	requireStateError(t, err, "")

	stored, err := service.Get("scan-1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.State != domain.ScanJobStateCompleted {
		t.Fatalf("stored.state = %s, want COMPLETED", stored.State)
	}
	if stored.ResultSummary != "amass:ok:example.com" {
		t.Fatalf("stored.resultSummary = %q, want amass:ok:example.com", stored.ResultSummary)
	}
}

func TestScanJobPollCompletedAgainReturnsUnchangedWithoutAudit(t *testing.T) {
	service := newTestScanService(t, allowAllIdentityPort{})
	if _, err := service.Submit(domain.ScanKindAmass, "example.com", "tenant-a", "key-1", "admin", scanTestAT); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}
	if _, err := service.Poll("scan-1", "admin", scanTestAT.Add(time.Second)); err != nil {
		t.Fatalf("Poll returned error: %v", err)
	}
	trailBefore, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	auditSize := len(trailBefore)

	again, err := service.Poll("scan-1", "admin", scanTestAT.Add(2*time.Second))
	if err != nil {
		t.Fatalf("second Poll returned error: %v", err)
	}

	if again.State != domain.ScanJobStateCompleted {
		t.Fatalf("again.state = %s, want COMPLETED", again.State)
	}
	trailAfter, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trailAfter) != auditSize {
		t.Fatalf("audit trail length = %d, want %d", len(trailAfter), auditSize)
	}
}

func TestScanJobUnknownJobIDIsIllegalArgumentForPollCancelAndGet(t *testing.T) {
	service := newTestScanService(t, allowAllIdentityPort{})

	_, err := service.Poll("missing", "admin", scanTestAT)
	requireValidationError(t, err, "unknown jobId")
	_, err = service.Cancel("missing", "admin", scanTestAT)
	requireValidationError(t, err, "unknown jobId")
	_, err = service.Get("missing")
	requireValidationError(t, err, "unknown jobId")
	_, err = service.Get("")
	requireValidationError(t, err, "jobId")
}

func TestScanJobDeniedActorSubmitIsRejectedAuditedAndStoresNothing(t *testing.T) {
	service := newTestScanService(t, stubs.NewStubIdentityPort())

	_, err := service.Submit(domain.ScanKindAmass, "example.com", "tenant-a", "key-1", "intruder", scanTestAT)
	requireStateError(t, err, "unauthorized")

	jobs, err := service.Jobs()
	if err != nil {
		t.Fatalf("Jobs returned error: %v", err)
	}
	if len(jobs) != 0 {
		t.Fatalf("jobs = %+v, want empty", jobs)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 1 {
		t.Fatalf("audit trail length = %d, want 1", len(trail))
	}
	if trail[0].Action != "AUTH_DENIED" {
		t.Fatalf("trail[0].action = %q, want AUTH_DENIED", trail[0].Action)
	}
	if trail[0].Actor != "intruder" {
		t.Fatalf("trail[0].actor = %q, want intruder", trail[0].Actor)
	}
	if trail[0].Detail != "SUBMIT" {
		t.Fatalf("trail[0].detail = %q, want SUBMIT", trail[0].Detail)
	}
	if trail[0].TargetID != "key-1" {
		t.Fatalf("trail[0].targetId = %q, want key-1", trail[0].TargetID)
	}
	if !trail[0].At.Equal(scanTestAT) {
		t.Fatalf("trail[0].at = %v, want %v", trail[0].At, scanTestAT)
	}
}

func TestScanJobDeniedActorPollAndCancelAreAlsoGated(t *testing.T) {
	// A denied poll/cancel must audit AUTH_DENIED before any unknown-id check.
	denied := newTestScanService(t, stubs.NewStubIdentityPort())
	_, err := denied.Poll("scan-1", "intruder", scanTestAT)
	requireStateError(t, err, "unauthorized")
	_, err = denied.Cancel("scan-1", "intruder", scanTestAT)
	requireStateError(t, err, "unauthorized")
	trail, err := denied.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	details := make([]string, len(trail))
	for i, record := range trail {
		details[i] = record.Detail
	}
	wantDetails := []string{"POLL", "CANCEL"}
	if !reflect.DeepEqual(details, wantDetails) {
		t.Fatalf("audit details = %v, want %v", details, wantDetails)
	}
	jobs, err := denied.Jobs()
	if err != nil {
		t.Fatalf("Jobs returned error: %v", err)
	}
	if len(jobs) != 0 {
		t.Fatalf("jobs = %+v, want empty", jobs)
	}
}

func TestScanJobBlankActorIsIllegalArgumentBeforeAuthorizationAndWritesNoAudit(t *testing.T) {
	service := newTestScanService(t, stubs.NewStubIdentityPort())

	_, err := service.Submit(domain.ScanKindAmass, "example.com", "tenant-a", "key-1", "  ", scanTestAT)
	requireValidationError(t, err, "actor")

	jobs, err := service.Jobs()
	if err != nil {
		t.Fatalf("Jobs returned error: %v", err)
	}
	if len(jobs) != 0 {
		t.Fatalf("jobs = %+v, want empty", jobs)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 0 {
		t.Fatalf("audit trail = %+v, want empty", trail)
	}
}

func TestScanJobBlankFieldsAndBlankKindAreIllegalArgumentAfterGate(t *testing.T) {
	service := newTestScanService(t, allowAllIdentityPort{})

	_, err := service.Submit(domain.ScanKindAmass, " ", "tenant-a", "key-1", "admin", scanTestAT)
	requireValidationError(t, err, "target")
	_, err = service.Submit(domain.ScanKindAmass, "", "tenant-a", "key-1", "admin", scanTestAT)
	requireValidationError(t, err, "target")
	_, err = service.Submit(domain.ScanKindAmass, "example.com", "tenant-a", " ", "admin", scanTestAT)
	requireValidationError(t, err, "idempotencyKey")
	_, err = service.Submit(domain.ScanKindAmass, "example.com", "tenant-a", "", "admin", scanTestAT)
	requireValidationError(t, err, "idempotencyKey")
	_, err = service.Submit("", "example.com", "tenant-a", "key-1", "admin", scanTestAT)
	requireValidationError(t, err, "kind")

	jobs, err := service.Jobs()
	if err != nil {
		t.Fatalf("Jobs returned error: %v", err)
	}
	if len(jobs) != 0 {
		t.Fatalf("jobs = %+v, want empty", jobs)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 0 {
		t.Fatalf("audit trail = %+v, want empty", trail)
	}
}

func TestScanJobIDsAreDeterministicAndOnlyNewJobsConsumeSequence(t *testing.T) {
	service := newTestScanService(t, allowAllIdentityPort{})
	if _, err := service.Submit(domain.ScanKindAmass, "a.example", "tenant-a", "key-1", "admin", scanTestAT); err != nil {
		t.Fatalf("first Submit returned error: %v", err)
	}
	if _, err := service.Submit(domain.ScanKindAmass, "a.example", "tenant-a", "key-1", "admin", scanTestAT); err != nil {
		t.Fatalf("dedupe Submit returned error: %v", err)
	}
	_, err := service.Submit(domain.ScanKindAmass, "b.example", "tenant-a", "key-1", "admin", scanTestAT)
	requireValidationError(t, err, "idempotency key conflict")

	second, err := service.Submit(domain.ScanKindNaabu, "b.example", "tenant-a", "key-2", "admin", scanTestAT)
	if err != nil {
		t.Fatalf("second Submit returned error: %v", err)
	}

	if second.JobID != "scan-2" {
		t.Fatalf("second.jobId = %q, want scan-2", second.JobID)
	}
	jobs, err := service.Jobs()
	if err != nil {
		t.Fatalf("Jobs returned error: %v", err)
	}
	ids := make([]string, len(jobs))
	for i, job := range jobs {
		ids[i] = job.JobID
	}
	wantIDs := []string{"scan-1", "scan-2"}
	if !reflect.DeepEqual(ids, wantIDs) {
		t.Fatalf("job ids = %v, want %v", ids, wantIDs)
	}
}

func TestScanJobNullConstructorArgumentsAreIllegalArgument(t *testing.T) {
	_, err := NewExposureScanService(nil, stubs.NewFakeScanRunner(), stubs.NewInMemoryScanJobStore(), stubs.NewInMemoryAuditStore())
	requireValidationError(t, err, "identityPort")
	_, err = NewExposureScanService(allowAllIdentityPort{}, nil, stubs.NewInMemoryScanJobStore(), stubs.NewInMemoryAuditStore())
	requireValidationError(t, err, "scanRunnerPort")
	_, err = NewExposureScanService(allowAllIdentityPort{}, stubs.NewFakeScanRunner(), nil, stubs.NewInMemoryAuditStore())
	requireValidationError(t, err, "scanJobStore")
	_, err = NewExposureScanService(allowAllIdentityPort{}, stubs.NewFakeScanRunner(), stubs.NewInMemoryScanJobStore(), nil)
	requireValidationError(t, err, "auditStore")
}

func TestScanJobJobsAndAuditTrailAreDefensiveCopies(t *testing.T) {
	service := newTestScanService(t, allowAllIdentityPort{})
	if _, err := service.Submit(domain.ScanKindAmass, "example.com", "tenant-a", "key-1", "admin", scanTestAT); err != nil {
		t.Fatalf("Submit returned error: %v", err)
	}

	jobs, err := service.Jobs()
	if err != nil {
		t.Fatalf("Jobs returned error: %v", err)
	}
	_ = append(jobs, domain.ScanJob{
		JobID: "scan-9", Kind: domain.ScanKindNaabu, Target: "x.example",
		State: domain.ScanJobStateQueued, SubmittedAt: scanTestAT, SubmittedBy: "admin",
		IdempotencyKey: "key-9", TenantID: "tenant-a",
	})
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	_ = append(trail, domain.AuditRecord{
		Actor: "admin", Action: "X", TargetID: "scan-1", At: scanTestAT, TenantID: "tenant-a",
	})
	jobsAgain, err := service.Jobs()
	if err != nil {
		t.Fatalf("Jobs returned error: %v", err)
	}
	if len(jobsAgain) != 1 {
		t.Fatalf("jobs length = %d, want 1", len(jobsAgain))
	}
	trailAgain, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	for _, record := range trailAgain {
		if record.Action == "X" {
			t.Fatal("mutating returned audit trail changed service audit trail")
		}
	}
}
