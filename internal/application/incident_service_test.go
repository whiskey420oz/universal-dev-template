package application

import (
	"reflect"
	"testing"
	"time"

	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/stubs"
)

var incidentTestAT = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

// triageOnlyIdentityPort authorizes triage only, so incident.confirm is denied.
type triageOnlyIdentityPort struct{}

func (triageOnlyIdentityPort) Authenticate(string) bool { return true }
func (triageOnlyIdentityPort) Authorize(_ string, action string) bool {
	return action == "incident.triage"
}

func newTestIncidentService(
	t *testing.T,
	identity domain.IdentityPort,
	incidentStore domain.IncidentStore,
	auditStore domain.AuditStore,
) *IncidentService {
	t.Helper()
	service, err := NewIncidentService(identity, incidentStore, auditStore)
	if err != nil {
		t.Fatalf("NewIncidentService returned error: %v", err)
	}
	return service
}

func incidentTestEvent(eventID, tenantID string) domain.NormalizedEvent {
	return testEvent(eventID).tenantID(tenantID).build()
}

func incidentTestCandidateGroup(tenantID, groupKey string) domain.CorrelationGroup {
	events := []domain.NormalizedEvent{
		testEvent("evt-1").tenantID(tenantID).sourceType("suricata").
			disposition(domain.DispositionPrevented).build(),
		testEvent("evt-2").tenantID(tenantID).sourceType("zeek").sensorID("sensor-2").
			disposition(domain.DispositionDetected).build(),
	}
	return domain.NewCorrelationGroup(groupKey, events)
}

func createTestCandidate(
	t *testing.T,
	service *IncidentService,
	tenantID, groupKey string,
) domain.IncidentRecord {
	t.Helper()
	group := incidentTestCandidateGroup(tenantID, groupKey)
	promo, err := NewPromotionService().Promote(&group)
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	record, err := service.CreateCandidate(&promo, &group, tenantID, "analyst", incidentTestAT)
	if err != nil {
		t.Fatalf("CreateCandidate returned error: %v", err)
	}
	return record
}

func incidentAuditActions(t *testing.T, service *IncidentService) []string {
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

func TestIncidentServiceHappyChainCandidateToClosedIsAuditedInOrder(t *testing.T) {
	service := newTestIncidentService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryIncidentStore(), stubs.NewInMemoryAuditStore())
	candidate := createTestCandidate(t, service, "tenant-a", "flow-1")

	if candidate.IncidentID != "inc-1" {
		t.Fatalf("incidentId = %q, want inc-1", candidate.IncidentID)
	}
	if candidate.TenantID != "tenant-a" {
		t.Fatalf("tenantId = %q, want tenant-a", candidate.TenantID)
	}
	if candidate.GroupKey != "flow-1" {
		t.Fatalf("groupKey = %q, want flow-1", candidate.GroupKey)
	}
	if !reflect.DeepEqual(candidate.ConstituentEventIDs, []string{"evt-1", "evt-2"}) {
		t.Fatalf("constituentEventIds = %v, want [evt-1 evt-2]", candidate.ConstituentEventIDs)
	}
	if !reflect.DeepEqual(candidate.Reasons, []string{"CORROBORATED_PREVENTED"}) {
		t.Fatalf("reasons = %v, want [CORROBORATED_PREVENTED]", candidate.Reasons)
	}
	if candidate.State != domain.IncidentStateCandidate {
		t.Fatalf("state = %s, want CANDIDATE", candidate.State)
	}
	if candidate.Assignee != "" {
		t.Fatalf("assignee = %q, want blank", candidate.Assignee)
	}
	if !candidate.CreatedAt.Equal(incidentTestAT) {
		t.Fatalf("createdAt = %v, want %v", candidate.CreatedAt, incidentTestAT)
	}
	if !candidate.UpdatedAt.Equal(incidentTestAT) {
		t.Fatalf("updatedAt = %v, want %v", candidate.UpdatedAt, incidentTestAT)
	}

	if _, err := service.Triage("inc-1", "analyst", incidentTestAT.Add(time.Second)); err != nil {
		t.Fatalf("Triage returned error: %v", err)
	}
	if _, err := service.Confirm("inc-1", "analyst", incidentTestAT.Add(2*time.Second)); err != nil {
		t.Fatalf("Confirm returned error: %v", err)
	}
	investigating, err := service.StartInvestigation("inc-1", "analyst", incidentTestAT.Add(3*time.Second))
	if err != nil {
		t.Fatalf("StartInvestigation returned error: %v", err)
	}
	if investigating.State != domain.IncidentStateUnderInvestigation {
		t.Fatalf("investigating.state = %s, want UNDER_INVESTIGATION", investigating.State)
	}
	if investigating.Assignee != "analyst" {
		t.Fatalf("investigating.assignee = %q, want analyst", investigating.Assignee)
	}
	if _, err := service.ProposeContainment("inc-1", "analyst", "isolate host", incidentTestAT.Add(4*time.Second)); err != nil {
		t.Fatalf("ProposeContainment returned error: %v", err)
	}
	if _, err := service.ApproveContainment("inc-1", "analyst", incidentTestAT.Add(5*time.Second)); err != nil {
		t.Fatalf("ApproveContainment returned error: %v", err)
	}
	if _, err := service.ExecuteResponse("inc-1", "analyst", incidentTestAT.Add(6*time.Second)); err != nil {
		t.Fatalf("ExecuteResponse returned error: %v", err)
	}
	if _, err := service.Verify("inc-1", "analyst", incidentTestAT.Add(7*time.Second)); err != nil {
		t.Fatalf("Verify returned error: %v", err)
	}
	if _, err := service.Resolve("inc-1", "analyst", incidentTestAT.Add(8*time.Second)); err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}
	closed, err := service.Close("inc-1", "analyst", incidentTestAT.Add(9*time.Second))
	if err != nil {
		t.Fatalf("Close returned error: %v", err)
	}

	if closed.State != domain.IncidentStateClosed {
		t.Fatalf("closed.state = %s, want CLOSED", closed.State)
	}
	if closed.Assignee != "analyst" {
		t.Fatalf("closed.assignee = %q, want analyst", closed.Assignee)
	}
	if !closed.CreatedAt.Equal(incidentTestAT) {
		t.Fatalf("closed.createdAt = %v, want %v", closed.CreatedAt, incidentTestAT)
	}
	if !closed.UpdatedAt.Equal(incidentTestAT.Add(9 * time.Second)) {
		t.Fatalf("closed.updatedAt = %v, want %v", closed.UpdatedAt, incidentTestAT.Add(9*time.Second))
	}
	stored, err := service.Get("inc-1", "tenant-a")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.State != domain.IncidentStateClosed {
		t.Fatalf("stored.state = %s, want CLOSED", stored.State)
	}
	wantActions := []string{
		"INCIDENT_CANDIDATE_CREATED",
		"TRIAGE",
		"CONFIRM",
		"INVESTIGATION_STARTED",
		"CONTAINMENT_PROPOSED",
		"CONTAINMENT_APPROVED",
		"RESPONSE_EXECUTED",
		"VERIFYING",
		"RESOLVED",
		"CLOSED",
	}
	if got := incidentAuditActions(t, service); !reflect.DeepEqual(got, wantActions) {
		t.Fatalf("audit actions = %v, want %v", got, wantActions)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if trail[0].Detail != "INCIDENT" {
		t.Fatalf("trail[0].detail = %q, want INCIDENT", trail[0].Detail)
	}
	if trail[4].Detail != "isolate host" {
		t.Fatalf("trail[4].detail = %q, want isolate host", trail[4].Detail)
	}
	for i, audit := range trail {
		if audit.TenantID != "tenant-a" {
			t.Fatalf("trail[%d].tenantId = %q, want tenant-a", i, audit.TenantID)
		}
	}
}

func TestIncidentServiceDismissAndUnresolvedBranches(t *testing.T) {
	service := newTestIncidentService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryIncidentStore(), stubs.NewInMemoryAuditStore())
	dismissed := createTestCandidate(t, service, "tenant-a", "flow-dismiss")
	unresolved := createTestCandidate(t, service, "tenant-a", "flow-unresolved")

	if _, err := service.Triage(dismissed.IncidentID, "analyst", incidentTestAT.Add(time.Second)); err != nil {
		t.Fatalf("Triage(dismissed) returned error: %v", err)
	}
	dismissedRecord, err := service.Dismiss(dismissed.IncidentID, "analyst", incidentTestAT.Add(2*time.Second))
	if err != nil {
		t.Fatalf("Dismiss returned error: %v", err)
	}
	if dismissedRecord.State != domain.IncidentStateDismissedFalsePositive {
		t.Fatalf("dismissed.state = %s, want DISMISSED_FALSE_POSITIVE", dismissedRecord.State)
	}

	if _, err := service.Triage(unresolved.IncidentID, "analyst", incidentTestAT.Add(3*time.Second)); err != nil {
		t.Fatalf("Triage(unresolved) returned error: %v", err)
	}
	unresolvedRecord, err := service.MarkUnresolved(unresolved.IncidentID, "analyst", incidentTestAT.Add(4*time.Second))
	if err != nil {
		t.Fatalf("MarkUnresolved returned error: %v", err)
	}
	if unresolvedRecord.State != domain.IncidentStateUnresolved {
		t.Fatalf("unresolved.state = %s, want UNRESOLVED", unresolvedRecord.State)
	}
	investigating, err := service.StartInvestigation(unresolved.IncidentID, "analyst", incidentTestAT.Add(5*time.Second))
	if err != nil {
		t.Fatalf("StartInvestigation returned error: %v", err)
	}
	if investigating.State != domain.IncidentStateUnderInvestigation {
		t.Fatalf("investigating.state = %s, want UNDER_INVESTIGATION", investigating.State)
	}
	if investigating.Assignee != "analyst" {
		t.Fatalf("investigating.assignee = %q, want analyst", investigating.Assignee)
	}
}

func TestIncidentServiceCrossTenantConstituentRejectedAtCreateAndNothingStored(t *testing.T) {
	service := newTestIncidentService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryIncidentStore(), stubs.NewInMemoryAuditStore())
	group := domain.NewCorrelationGroup("flow-1", []domain.NormalizedEvent{
		incidentTestEvent("evt-1", "tenant-a"),
		incidentTestEvent("evt-2", "tenant-b"),
	})
	promo, err := NewPromotionService().Promote(&group)
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}

	_, err = service.CreateCandidate(&promo, &group, "tenant-a", "analyst", incidentTestAT)
	requireValidationError(t, err, "cross-tenant constituent")

	incidents, err := service.Incidents("tenant-a")
	if err != nil {
		t.Fatalf("Incidents returned error: %v", err)
	}
	if len(incidents) != 0 {
		t.Fatalf("incidents = %v, want empty", incidents)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 0 {
		t.Fatalf("audit trail = %v, want empty", trail)
	}
}

func TestIncidentServiceDeniedActorCreateIsRejectedAuditedAndStoresNothing(t *testing.T) {
	service := newTestIncidentService(t,
		stubs.NewStubIdentityPort(), stubs.NewInMemoryIncidentStore(), stubs.NewInMemoryAuditStore())
	group := domain.NewCorrelationGroup("flow-1", []domain.NormalizedEvent{
		incidentTestEvent("evt-1", "tenant-a"),
	})
	promo, err := NewPromotionService().Promote(&group)
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}

	_, err = service.CreateCandidate(&promo, &group, "tenant-a", "intruder", incidentTestAT)
	requireStateError(t, err, "unauthorized")

	incidents, err := service.Incidents("tenant-a")
	if err != nil {
		t.Fatalf("Incidents returned error: %v", err)
	}
	if len(incidents) != 0 {
		t.Fatalf("incidents = %v, want empty", incidents)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 1 {
		t.Fatalf("audit trail length = %d, want 1", len(trail))
	}
	if trail[0].Action != "AUTH_DENIED" {
		t.Fatalf("audit.action = %q, want AUTH_DENIED", trail[0].Action)
	}
	if trail[0].Detail != "incident.triage" {
		t.Fatalf("audit.detail = %q, want incident.triage", trail[0].Detail)
	}
	if trail[0].TenantID != "tenant-a" {
		t.Fatalf("audit.tenantId = %q, want tenant-a", trail[0].TenantID)
	}
	if trail[0].Actor != "intruder" {
		t.Fatalf("audit.actor = %q, want intruder", trail[0].Actor)
	}
}

func TestIncidentServiceDeniedConfirmLeavesStateTriagedAndAuditsAuthDenied(t *testing.T) {
	service := newTestIncidentService(t,
		triageOnlyIdentityPort{}, stubs.NewInMemoryIncidentStore(), stubs.NewInMemoryAuditStore())
	candidate := createTestCandidate(t, service, "tenant-a", "flow-1")
	if _, err := service.Triage(candidate.IncidentID, "analyst", incidentTestAT.Add(time.Second)); err != nil {
		t.Fatalf("Triage returned error: %v", err)
	}

	_, err := service.Confirm(candidate.IncidentID, "analyst", incidentTestAT.Add(2*time.Second))
	requireStateError(t, err, "unauthorized")

	stored, err := service.Get(candidate.IncidentID, "tenant-a")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.State != domain.IncidentStateTriaged {
		t.Fatalf("stored.state = %s, want TRIAGED", stored.State)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	last := trail[len(trail)-1]
	if last.Action != "AUTH_DENIED" {
		t.Fatalf("last.action = %q, want AUTH_DENIED", last.Action)
	}
	if last.Detail != "incident.confirm" {
		t.Fatalf("last.detail = %q, want incident.confirm", last.Detail)
	}
	if last.TenantID != "tenant-a" {
		t.Fatalf("last.tenantId = %q, want tenant-a", last.TenantID)
	}
	if last.TargetID != candidate.IncidentID {
		t.Fatalf("last.targetId = %q, want %q", last.TargetID, candidate.IncidentID)
	}
}

func TestIncidentServiceIllegalSkipCandidateToConfirmIsRejectedAndStateUnchanged(t *testing.T) {
	service := newTestIncidentService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryIncidentStore(), stubs.NewInMemoryAuditStore())
	candidate := createTestCandidate(t, service, "tenant-a", "flow-1")

	_, err := service.Confirm(candidate.IncidentID, "analyst", incidentTestAT.Add(time.Second))
	requireStateError(t, err, "incident must be [TRIAGED] for CONFIRM")

	stored, err := service.Get(candidate.IncidentID, "tenant-a")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.State != domain.IncidentStateCandidate {
		t.Fatalf("stored.state = %s, want CANDIDATE", stored.State)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 1 {
		t.Fatalf("audit trail length = %d, want 1", len(trail))
	}
}

func TestIncidentServiceScopedGetAndIncidentsFilterByTenant(t *testing.T) {
	service := newTestIncidentService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryIncidentStore(), stubs.NewInMemoryAuditStore())
	tenantA := createTestCandidate(t, service, "tenant-a", "flow-a")
	tenantB := createTestCandidate(t, service, "tenant-b", "flow-b")

	gotA, err := service.Get(tenantA.IncidentID, "tenant-a")
	if err != nil {
		t.Fatalf("Get(tenantA, tenant-a) returned error: %v", err)
	}
	if !reflect.DeepEqual(gotA, tenantA) {
		t.Fatalf("Get(tenantA) = %+v, want %+v", gotA, tenantA)
	}
	_, err = service.Get(tenantA.IncidentID, "tenant-b")
	requireValidationError(t, err, "unknown incidentId")
	_, err = service.Get(tenantA.IncidentID, " ")
	requireValidationError(t, err, "unknown incidentId")
	_, err = service.Get("inc-999", "tenant-a")
	requireValidationError(t, err, "unknown incidentId")

	listA, err := service.Incidents("tenant-a")
	if err != nil {
		t.Fatalf("Incidents(tenant-a) returned error: %v", err)
	}
	if !reflect.DeepEqual(listA, []domain.IncidentRecord{tenantA}) {
		t.Fatalf("Incidents(tenant-a) = %+v, want [tenantA]", listA)
	}
	listB, err := service.Incidents("tenant-b")
	if err != nil {
		t.Fatalf("Incidents(tenant-b) returned error: %v", err)
	}
	if !reflect.DeepEqual(listB, []domain.IncidentRecord{tenantB}) {
		t.Fatalf("Incidents(tenant-b) = %+v, want [tenantB]", listB)
	}
	listBlank, err := service.Incidents(" ")
	if err != nil {
		t.Fatalf("Incidents(blank) returned error: %v", err)
	}
	if len(listBlank) != 0 {
		t.Fatalf("Incidents(blank) = %+v, want empty", listBlank)
	}
	listEmpty, err := service.Incidents("")
	if err != nil {
		t.Fatalf("Incidents(empty) returned error: %v", err)
	}
	if len(listEmpty) != 0 {
		t.Fatalf("Incidents(empty) = %+v, want empty", listEmpty)
	}
}

func TestIncidentServiceEmptyGroupCreateIsIllegalArgument(t *testing.T) {
	service := newTestIncidentService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryIncidentStore(), stubs.NewInMemoryAuditStore())
	group := domain.NewCorrelationGroup("flow-empty", []domain.NormalizedEvent{})
	promo := domain.NewPromotionResult(
		"flow-empty", domain.DispositionUnresolved, []string{"EMPTY_GROUP"})

	_, err := service.CreateCandidate(&promo, &group, "tenant-a", "analyst", incidentTestAT)
	requireValidationError(t, err, "group events must not be empty")
	incidents, err := service.Incidents("tenant-a")
	if err != nil {
		t.Fatalf("Incidents returned error: %v", err)
	}
	if len(incidents) != 0 {
		t.Fatalf("incidents = %+v, want empty", incidents)
	}
}

func TestIncidentServiceBlankTenantCreateIsIllegalArgument(t *testing.T) {
	service := newTestIncidentService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryIncidentStore(), stubs.NewInMemoryAuditStore())
	group := domain.NewCorrelationGroup("flow-1", []domain.NormalizedEvent{
		incidentTestEvent("evt-1", "tenant-a"),
	})
	promo, err := NewPromotionService().Promote(&group)
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}

	_, err = service.CreateCandidate(&promo, &group, "  ", "analyst", incidentTestAT)
	requireValidationError(t, err, "tenantId")
	_, err = service.CreateCandidate(&promo, &group, "", "analyst", incidentTestAT)
	requireValidationError(t, err, "tenantId")
	incidents, err := service.Incidents("tenant-a")
	if err != nil {
		t.Fatalf("Incidents returned error: %v", err)
	}
	if len(incidents) != 0 {
		t.Fatalf("incidents = %+v, want empty", incidents)
	}
}

func TestIncidentServiceBlankActorCreateIsIllegalArgumentBeforeAuthorization(t *testing.T) {
	service := newTestIncidentService(t,
		stubs.NewStubIdentityPort(), stubs.NewInMemoryIncidentStore(), stubs.NewInMemoryAuditStore())
	group := domain.NewCorrelationGroup("flow-1", []domain.NormalizedEvent{
		incidentTestEvent("evt-1", "tenant-a"),
	})
	promo, err := NewPromotionService().Promote(&group)
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}

	_, err = service.CreateCandidate(&promo, &group, "tenant-a", "  ", incidentTestAT)
	requireValidationError(t, err, "actor")
	incidents, err := service.Incidents("tenant-a")
	if err != nil {
		t.Fatalf("Incidents returned error: %v", err)
	}
	if len(incidents) != 0 {
		t.Fatalf("incidents = %+v, want empty", incidents)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 0 {
		t.Fatalf("audit trail = %+v, want empty", trail)
	}
}
