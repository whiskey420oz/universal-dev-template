package application

import (
	"reflect"
	"testing"
	"time"

	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/stubs"
)

var policyTestAT = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

// adminOnlyIdentityPort allows the admin operator actor only; everyone else is
// denied.
type adminOnlyIdentityPort struct{}

func (adminOnlyIdentityPort) Authenticate(subjectRef string) bool { return subjectRef == "admin" }
func (adminOnlyIdentityPort) Authorize(subjectRef, _ string) bool { return subjectRef == "admin" }

func policyDraft(policyID string) *domain.Policy {
	return &domain.Policy{
		PolicyID:     policyID,
		Version:      "1.0",
		Action:       "BLOCK",
		IndicatorRef: "",
		State:        domain.PolicyStateDraft,
		TenantID:     "tenant-a",
	}
}

func newTestPolicyService(
	t *testing.T,
	identity domain.IdentityPort,
	policyStore domain.PolicyStore,
	auditStore domain.AuditStore,
) *PolicyLifecycleService {
	t.Helper()
	service, err := NewPolicyLifecycleService(identity, policyStore, auditStore)
	if err != nil {
		t.Fatalf("NewPolicyLifecycleService returned error: %v", err)
	}
	return service
}

func policyAuditActions(t *testing.T, service *PolicyLifecycleService) []string {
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

func TestPolicyLifecycleHappyPathProposeReviewApproveDeployIsAudited(t *testing.T) {
	service := newTestPolicyService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryPolicyStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.Propose(policyDraft("policy-1"), "analyst", policyTestAT); err != nil {
		t.Fatalf("Propose returned error: %v", err)
	}
	if _, err := service.Review("policy-1", "analyst", policyTestAT.Add(time.Second)); err != nil {
		t.Fatalf("Review returned error: %v", err)
	}
	if _, err := service.Approve("policy-1", "security-admin", policyTestAT.Add(2*time.Second)); err != nil {
		t.Fatalf("Approve returned error: %v", err)
	}
	deployed, err := service.Deploy("policy-1", "security-admin", policyTestAT.Add(3*time.Second))
	if err != nil {
		t.Fatalf("Deploy returned error: %v", err)
	}

	if deployed.State != domain.PolicyStateDeployed {
		t.Fatalf("deployed.state = %s, want DEPLOYED", deployed.State)
	}
	stored, err := service.GetPolicy("policy-1")
	if err != nil {
		t.Fatalf("GetPolicy returned error: %v", err)
	}
	if stored.State != domain.PolicyStateDeployed {
		t.Fatalf("stored.state = %s, want DEPLOYED", stored.State)
	}
	active, found, err := service.DeployedPolicy()
	if err != nil {
		t.Fatalf("DeployedPolicy returned error: %v", err)
	}
	if !found || active.PolicyID != "policy-1" {
		t.Fatalf("deployedPolicy = (%+v, %v), want policy-1", active, found)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 4 {
		t.Fatalf("trail length = %d, want 4", len(trail))
	}
	wantActions := []string{"PROPOSE", "REVIEW", "APPROVE", "DEPLOY"}
	if got := policyAuditActions(t, service); !reflect.DeepEqual(got, wantActions) {
		t.Fatalf("audit actions = %v, want %v", got, wantActions)
	}
}

func TestPolicyLifecycleDeployFromDraftIsRejected(t *testing.T) {
	service := newTestPolicyService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryPolicyStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.Propose(policyDraft("policy-1"), "analyst", policyTestAT); err != nil {
		t.Fatalf("Propose returned error: %v", err)
	}

	_, err := service.Deploy("policy-1", "security-admin", policyTestAT)
	requireStateError(t, err, "policy must be APPROVED to deploy")
	stored, err := service.GetPolicy("policy-1")
	if err != nil {
		t.Fatalf("GetPolicy returned error: %v", err)
	}
	if stored.State != domain.PolicyStateDraft {
		t.Fatalf("stored.state = %s, want DRAFT", stored.State)
	}
}

func TestPolicyLifecycleRollbackAfterSecondDeployRestoresFirst(t *testing.T) {
	service := newTestPolicyService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryPolicyStore(), stubs.NewInMemoryAuditStore())
	approvePolicy(t, service, "policy-1")
	if _, err := service.Deploy("policy-1", "security-admin", policyTestAT.Add(10*time.Second)); err != nil {
		t.Fatalf("first Deploy returned error: %v", err)
	}
	approvePolicy(t, service, "policy-2")
	if _, err := service.Deploy("policy-2", "security-admin", policyTestAT.Add(20*time.Second)); err != nil {
		t.Fatalf("second Deploy returned error: %v", err)
	}

	first, err := service.GetPolicy("policy-1")
	if err != nil {
		t.Fatalf("GetPolicy(policy-1) returned error: %v", err)
	}
	if first.State != domain.PolicyStateSuperseded {
		t.Fatalf("policy-1 state = %s, want SUPERSEDED", first.State)
	}
	active, found, err := service.DeployedPolicy()
	if err != nil {
		t.Fatalf("DeployedPolicy returned error: %v", err)
	}
	if !found || active.PolicyID != "policy-2" {
		t.Fatalf("deployedPolicy = (%+v, %v), want policy-2", active, found)
	}

	restored, err := service.Rollback("security-admin", policyTestAT.Add(30*time.Second))
	if err != nil {
		t.Fatalf("Rollback returned error: %v", err)
	}

	if restored.PolicyID != "policy-1" {
		t.Fatalf("restored.policyId = %q, want policy-1", restored.PolicyID)
	}
	first, err = service.GetPolicy("policy-1")
	if err != nil {
		t.Fatalf("GetPolicy(policy-1) returned error: %v", err)
	}
	if first.State != domain.PolicyStateDeployed {
		t.Fatalf("policy-1 state = %s, want DEPLOYED", first.State)
	}
	second, err := service.GetPolicy("policy-2")
	if err != nil {
		t.Fatalf("GetPolicy(policy-2) returned error: %v", err)
	}
	if second.State != domain.PolicyStateSuperseded {
		t.Fatalf("policy-2 state = %s, want SUPERSEDED", second.State)
	}
	active, found, err = service.DeployedPolicy()
	if err != nil {
		t.Fatalf("DeployedPolicy returned error: %v", err)
	}
	if !found || active.PolicyID != "policy-1" {
		t.Fatalf("deployedPolicy after rollback = (%+v, %v), want policy-1", active, found)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	last := trail[len(trail)-1]
	if last.Action != "ROLLBACK" {
		t.Fatalf("last audit action = %q, want ROLLBACK", last.Action)
	}
	if last.TargetID != "policy-1" {
		t.Fatalf("last audit targetId = %q, want policy-1", last.TargetID)
	}
}

func TestPolicyLifecycleApproveExceptionBlankJustificationIsRejected(t *testing.T) {
	service := newTestPolicyService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryPolicyStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.Propose(policyDraft("policy-1"), "analyst", policyTestAT); err != nil {
		t.Fatalf("Propose returned error: %v", err)
	}
	if _, err := service.Review("policy-1", "analyst", policyTestAT.Add(time.Second)); err != nil {
		t.Fatalf("Review returned error: %v", err)
	}

	_, err := service.ApproveException(
		"policy-1", "soc-lead", "  ", policyTestAT.Add(3600*time.Second), policyTestAT.Add(2*time.Second))
	requireValidationError(t, err, "exception approval")
	_, err = service.ApproveException(
		"policy-1", "soc-lead", "", policyTestAT.Add(3600*time.Second), policyTestAT.Add(2*time.Second))
	requireValidationError(t, err, "exception approval")
	stored, err := service.GetPolicy("policy-1")
	if err != nil {
		t.Fatalf("GetPolicy returned error: %v", err)
	}
	if stored.State != domain.PolicyStateInReview {
		t.Fatalf("stored.state = %s, want IN_REVIEW", stored.State)
	}
}

func TestPolicyLifecycleApproveExceptionExpiredIsRejected(t *testing.T) {
	service := newTestPolicyService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryPolicyStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.Propose(policyDraft("policy-1"), "analyst", policyTestAT); err != nil {
		t.Fatalf("Propose returned error: %v", err)
	}
	if _, err := service.Review("policy-1", "analyst", policyTestAT.Add(time.Second)); err != nil {
		t.Fatalf("Review returned error: %v", err)
	}

	_, err := service.ApproveException(
		"policy-1", "soc-lead", "risk accepted", policyTestAT.Add(2*time.Second), policyTestAT.Add(2*time.Second))
	requireValidationError(t, err, "exception approval")
	_, err = service.ApproveException(
		"policy-1", "soc-lead", "risk accepted", policyTestAT.Add(time.Second), policyTestAT.Add(2*time.Second))
	requireValidationError(t, err, "exception approval")
	stored, err := service.GetPolicy("policy-1")
	if err != nil {
		t.Fatalf("GetPolicy returned error: %v", err)
	}
	if stored.State != domain.PolicyStateInReview {
		t.Fatalf("stored.state = %s, want IN_REVIEW", stored.State)
	}
}

func TestPolicyLifecycleApproveExceptionWithJustificationAndFutureExpiryApprovesAndAuditsJustification(t *testing.T) {
	service := newTestPolicyService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryPolicyStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.Propose(policyDraft("policy-1"), "analyst", policyTestAT); err != nil {
		t.Fatalf("Propose returned error: %v", err)
	}
	if _, err := service.Review("policy-1", "analyst", policyTestAT.Add(time.Second)); err != nil {
		t.Fatalf("Review returned error: %v", err)
	}

	approved, err := service.ApproveException(
		"policy-1", "soc-lead", "high-risk allow",
		policyTestAT.Add(3600*time.Second), policyTestAT.Add(2*time.Second))
	if err != nil {
		t.Fatalf("ApproveException returned error: %v", err)
	}

	if approved.State != domain.PolicyStateApproved {
		t.Fatalf("approved.state = %s, want APPROVED", approved.State)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	last := trail[len(trail)-1]
	if last.Action != "APPROVE_EXCEPTION" {
		t.Fatalf("last audit action = %q, want APPROVE_EXCEPTION", last.Action)
	}
	if last.Detail != "high-risk allow" {
		t.Fatalf("last audit detail = %q, want %q", last.Detail, "high-risk allow")
	}
}

func TestPolicyLifecycleRejectFromReviewEndsInRejected(t *testing.T) {
	service := newTestPolicyService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryPolicyStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.Propose(policyDraft("policy-1"), "analyst", policyTestAT); err != nil {
		t.Fatalf("Propose returned error: %v", err)
	}
	if _, err := service.Review("policy-1", "analyst", policyTestAT.Add(time.Second)); err != nil {
		t.Fatalf("Review returned error: %v", err)
	}

	rejected, err := service.Reject("policy-1", "security-admin", policyTestAT.Add(2*time.Second))
	if err != nil {
		t.Fatalf("Reject returned error: %v", err)
	}

	if rejected.State != domain.PolicyStateRejected {
		t.Fatalf("rejected.state = %s, want REJECTED", rejected.State)
	}
	stored, err := service.GetPolicy("policy-1")
	if err != nil {
		t.Fatalf("GetPolicy returned error: %v", err)
	}
	if stored.State != domain.PolicyStateRejected {
		t.Fatalf("stored.state = %s, want REJECTED", stored.State)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if got := trail[len(trail)-1].Action; got != "REJECT" {
		t.Fatalf("last audit action = %q, want REJECT", got)
	}
}

func TestPolicyLifecycleUnknownIDIsRejected(t *testing.T) {
	service := newTestPolicyService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryPolicyStore(), stubs.NewInMemoryAuditStore())

	_, err := service.GetPolicy("missing")
	requireValidationError(t, err, "unknown policyId")
	_, err = service.Review("missing", "analyst", policyTestAT)
	requireValidationError(t, err, "unknown policyId")
	_, err = service.Deploy("missing", "security-admin", policyTestAT)
	requireValidationError(t, err, "unknown policyId")
}

func TestPolicyLifecycleDeniedActorCannotPropose(t *testing.T) {
	deniedService := newTestPolicyService(t,
		stubs.NewStubIdentityPort(), stubs.NewInMemoryPolicyStore(), stubs.NewInMemoryAuditStore())

	_, err := deniedService.Propose(policyDraft("policy-1"), "intruder", policyTestAT)
	requireStateError(t, err, "unauthorized")

	_, err = deniedService.GetPolicy("policy-1")
	requireValidationError(t, err, "unknown policyId")
	trail, auditErr := deniedService.AuditTrail()
	if auditErr != nil {
		t.Fatalf("AuditTrail returned error: %v", auditErr)
	}
	if len(trail) != 1 {
		t.Fatalf("audit trail length = %d, want 1", len(trail))
	}
	audit := trail[0]
	if audit.Action != "AUTH_DENIED" {
		t.Fatalf("audit.action = %q, want AUTH_DENIED", audit.Action)
	}
	if audit.Actor != "intruder" {
		t.Fatalf("audit.actor = %q, want intruder", audit.Actor)
	}
	if audit.TargetID != "policy-1" {
		t.Fatalf("audit.targetId = %q, want policy-1", audit.TargetID)
	}
	if audit.Detail != "PROPOSE" {
		t.Fatalf("audit.detail = %q, want PROPOSE", audit.Detail)
	}
}

func TestPolicyLifecycleDeniedDeployLeavesStateApproved(t *testing.T) {
	selectiveService := newTestPolicyService(t,
		adminOnlyIdentityPort{}, stubs.NewInMemoryPolicyStore(), stubs.NewInMemoryAuditStore())
	if _, err := selectiveService.Propose(policyDraft("policy-1"), "admin", policyTestAT); err != nil {
		t.Fatalf("Propose returned error: %v", err)
	}
	if _, err := selectiveService.Review("policy-1", "admin", policyTestAT.Add(time.Second)); err != nil {
		t.Fatalf("Review returned error: %v", err)
	}
	if _, err := selectiveService.Approve("policy-1", "admin", policyTestAT.Add(2*time.Second)); err != nil {
		t.Fatalf("Approve returned error: %v", err)
	}

	_, err := selectiveService.Deploy("policy-1", "intruder", policyTestAT.Add(3*time.Second))
	requireStateError(t, err, "unauthorized")

	stored, err := selectiveService.GetPolicy("policy-1")
	if err != nil {
		t.Fatalf("GetPolicy returned error: %v", err)
	}
	if stored.State != domain.PolicyStateApproved {
		t.Fatalf("stored.state = %s, want APPROVED", stored.State)
	}
	trail, err := selectiveService.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	last := trail[len(trail)-1]
	if last.Action != "AUTH_DENIED" {
		t.Fatalf("last audit action = %q, want AUTH_DENIED", last.Action)
	}
	if last.Detail != "DEPLOY" {
		t.Fatalf("last audit detail = %q, want DEPLOY", last.Detail)
	}
}

func TestPolicyLifecycleBlankActorRejected(t *testing.T) {
	service := newTestPolicyService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryPolicyStore(), stubs.NewInMemoryAuditStore())

	_, err := service.Propose(policyDraft("policy-1"), " ", policyTestAT)
	requireValidationError(t, err, "actor")

	trail, auditErr := service.AuditTrail()
	if auditErr != nil {
		t.Fatalf("AuditTrail returned error: %v", auditErr)
	}
	if len(trail) != 0 {
		t.Fatalf("audit trail length = %d, want 0", len(trail))
	}
}

func approvePolicy(t *testing.T, service *PolicyLifecycleService, policyID string) {
	t.Helper()
	if _, err := service.Propose(policyDraft(policyID), "analyst", policyTestAT); err != nil {
		t.Fatalf("Propose(%s) returned error: %v", policyID, err)
	}
	if _, err := service.Review(policyID, "analyst", policyTestAT.Add(time.Second)); err != nil {
		t.Fatalf("Review(%s) returned error: %v", policyID, err)
	}
	if _, err := service.Approve(policyID, "security-admin", policyTestAT.Add(2*time.Second)); err != nil {
		t.Fatalf("Approve(%s) returned error: %v", policyID, err)
	}
}
