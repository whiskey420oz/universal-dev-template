package application

import (
	"reflect"
	"testing"
	"time"

	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/stubs"
)

// Ported from Java AuditCompletenessTest (ST-3): every successful mutation on
// the enrolment and policy happy chains produces exactly one audit record, in
// transition order, and a denied enrolment attempt produces an AUTH_DENIED
// record with no state change.
var auditCompletenessTestAT = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

func assertLastAudit(t *testing.T, trail []domain.AuditRecord, expectedAction string, expectedSize int) {
	t.Helper()
	if len(trail) != expectedSize {
		t.Fatalf("audit trail length = %d, want %d (%s)", len(trail), expectedSize, expectedAction)
	}
	if trail[len(trail)-1].Action != expectedAction {
		t.Fatalf("last audit action = %q, want %q", trail[len(trail)-1].Action, expectedAction)
	}
}

func TestAuditCompletenessEnrolmentHappyChainProducesExactlyOneAuditRecordPerTransition(t *testing.T) {
	service := newTestEnrolmentService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore())

	if _, err := service.Discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", auditCompletenessTestAT); err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	assertLastAudit(t, trail, "DISCOVER", 1)

	if _, err := service.BeginEnrolment("ep-1", "admin", auditCompletenessTestAT.Add(time.Second)); err != nil {
		t.Fatalf("BeginEnrolment returned error: %v", err)
	}
	trail, err = service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	assertLastAudit(t, trail, "BEGIN_ENROLMENT", 2)

	if _, err := service.StartEnrolment("ep-1", "admin", auditCompletenessTestAT.Add(2*time.Second)); err != nil {
		t.Fatalf("StartEnrolment returned error: %v", err)
	}
	trail, err = service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	assertLastAudit(t, trail, "START_ENROLMENT", 3)

	if _, err := service.MarkAuthenticated("ep-1", "admin", auditCompletenessTestAT.Add(3*time.Second)); err != nil {
		t.Fatalf("MarkAuthenticated returned error: %v", err)
	}
	trail, err = service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	assertLastAudit(t, trail, "AUTHENTICATED", 4)

	if _, err := service.MarkConfigured("ep-1", "admin", auditCompletenessTestAT.Add(4*time.Second)); err != nil {
		t.Fatalf("MarkConfigured returned error: %v", err)
	}
	trail, err = service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	assertLastAudit(t, trail, "CONFIGURED", 5)

	if _, err := service.MarkActive("ep-1", "admin", auditCompletenessTestAT.Add(5*time.Second)); err != nil {
		t.Fatalf("MarkActive returned error: %v", err)
	}
	trail, err = service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	assertLastAudit(t, trail, "ACTIVE", 6)

	stored, err := service.Get("ep-1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.State != domain.EnrolmentStateActive {
		t.Fatalf("stored.state = %s, want ACTIVE", stored.State)
	}
	wantActions := []string{
		"DISCOVER", "BEGIN_ENROLMENT", "START_ENROLMENT", "AUTHENTICATED", "CONFIGURED", "ACTIVE",
	}
	if got := enrolmentAuditActions(t, service); !reflect.DeepEqual(got, wantActions) {
		t.Fatalf("audit actions = %v, want %v", got, wantActions)
	}
}

func TestAuditCompletenessPolicyChainViaApproveExceptionProducesExactlyOneAuditRecordPerTransition(t *testing.T) {
	service := newTestPolicyService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryPolicyStore(), stubs.NewInMemoryAuditStore())

	if _, err := service.Propose(policyDraft("policy-1"), "analyst", auditCompletenessTestAT); err != nil {
		t.Fatalf("Propose returned error: %v", err)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	assertLastAudit(t, trail, "PROPOSE", 1)

	if _, err := service.Review("policy-1", "analyst", auditCompletenessTestAT.Add(time.Second)); err != nil {
		t.Fatalf("Review returned error: %v", err)
	}
	trail, err = service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	assertLastAudit(t, trail, "REVIEW", 2)

	if _, err := service.ApproveException(
		"policy-1", "soc-lead", "high-risk allow",
		auditCompletenessTestAT.Add(3600*time.Second), auditCompletenessTestAT.Add(2*time.Second),
	); err != nil {
		t.Fatalf("ApproveException returned error: %v", err)
	}
	trail, err = service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	assertLastAudit(t, trail, "APPROVE_EXCEPTION", 3)

	if _, err := service.Deploy("policy-1", "soc-lead", auditCompletenessTestAT.Add(3*time.Second)); err != nil {
		t.Fatalf("Deploy returned error: %v", err)
	}
	trail, err = service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	assertLastAudit(t, trail, "DEPLOY", 4)

	stored, err := service.GetPolicy("policy-1")
	if err != nil {
		t.Fatalf("GetPolicy returned error: %v", err)
	}
	if stored.State != domain.PolicyStateDeployed {
		t.Fatalf("stored.state = %s, want DEPLOYED", stored.State)
	}
	deployed, found, err := service.DeployedPolicy()
	if err != nil {
		t.Fatalf("DeployedPolicy returned error: %v", err)
	}
	if !found || deployed.PolicyID != "policy-1" {
		t.Fatalf("deployed policy = (%+v, %v), want policy-1", deployed, found)
	}
	wantActions := []string{"PROPOSE", "REVIEW", "APPROVE_EXCEPTION", "DEPLOY"}
	if got := policyAuditActions(t, service); !reflect.DeepEqual(got, wantActions) {
		t.Fatalf("audit actions = %v, want %v", got, wantActions)
	}
	if trail[2].Detail != "high-risk allow" {
		t.Fatalf("trail[2].detail = %q, want high-risk allow", trail[2].Detail)
	}
}

func TestAuditCompletenessDeniedEnrolmentDiscoverAddsAuthDeniedAndStoresNothing(t *testing.T) {
	service := newTestEnrolmentService(t,
		stubs.NewStubIdentityPort(), stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore())

	_, err := service.Discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "intruder", auditCompletenessTestAT)
	requireStateError(t, err, "unauthorized")

	endpoints, err := service.Endpoints()
	if err != nil {
		t.Fatalf("Endpoints returned error: %v", err)
	}
	if len(endpoints) != 0 {
		t.Fatalf("endpoints = %+v, want empty", endpoints)
	}
	_, err = service.Get("ep-1")
	requireValidationError(t, err, "unknown endpointId")
	wantActions := []string{"AUTH_DENIED"}
	if got := enrolmentAuditActions(t, service); !reflect.DeepEqual(got, wantActions) {
		t.Fatalf("audit actions = %v, want %v", got, wantActions)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if trail[0].Actor != "intruder" {
		t.Fatalf("trail[0].actor = %q, want intruder", trail[0].Actor)
	}
	if trail[0].TargetID != "ep-1" {
		t.Fatalf("trail[0].targetId = %q, want ep-1", trail[0].TargetID)
	}
}

func TestAuditCompletenessDeniedEnrolmentTransitionAddsAuthDeniedAndLeavesStateUnchanged(t *testing.T) {
	service := newTestEnrolmentService(t,
		adminOnlyIdentityPort{}, stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.Discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", auditCompletenessTestAT); err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	_, err := service.BeginEnrolment("ep-1", "intruder", auditCompletenessTestAT.Add(time.Second))
	requireStateError(t, err, "unauthorized")

	stored, err := service.Get("ep-1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.State != domain.EnrolmentStateDiscovered {
		t.Fatalf("stored.state = %s, want DISCOVERED", stored.State)
	}
	wantActions := []string{"DISCOVER", "AUTH_DENIED"}
	if got := enrolmentAuditActions(t, service); !reflect.DeepEqual(got, wantActions) {
		t.Fatalf("audit actions = %v, want %v", got, wantActions)
	}
}
