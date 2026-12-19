package application

import (
	"reflect"
	"testing"
	"time"

	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/stubs"
)

var enrolmentTestAT = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

// enrolmentAdminIdentityPort allows the admin operator actor for
// enrolment.manage only; everyone else is denied.
type enrolmentAdminIdentityPort struct{}

func (enrolmentAdminIdentityPort) Authenticate(subjectRef string) bool {
	return subjectRef == "admin"
}

func (enrolmentAdminIdentityPort) Authorize(subjectRef, action string) bool {
	return subjectRef == "admin" && action == "enrolment.manage"
}

func newTestEnrolmentService(
	t *testing.T,
	identity domain.IdentityPort,
	enrolmentStore domain.EnrolmentStore,
	auditStore domain.AuditStore,
) *EnrolmentService {
	t.Helper()
	service, err := NewEnrolmentService(identity, enrolmentStore, auditStore)
	if err != nil {
		t.Fatalf("NewEnrolmentService returned error: %v", err)
	}
	return service
}

func enrolmentAuditActions(t *testing.T, service *EnrolmentService) []string {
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

func activeTestEndpoint(
	t *testing.T,
	service *EnrolmentService,
	endpointID string,
	at time.Time,
) domain.EnrolmentRecord {
	t.Helper()
	mustNoErr := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("transition returned error: %v", err)
		}
	}
	_, err := service.Discover(endpointID, "agent-1", "vault/agent-1", "tenant-a", "admin", at)
	mustNoErr(err)
	_, err = service.BeginEnrolment(endpointID, "admin", at.Add(time.Second))
	mustNoErr(err)
	_, err = service.StartEnrolment(endpointID, "admin", at.Add(2*time.Second))
	mustNoErr(err)
	_, err = service.MarkAuthenticated(endpointID, "admin", at.Add(3*time.Second))
	mustNoErr(err)
	_, err = service.MarkConfigured(endpointID, "admin", at.Add(4*time.Second))
	mustNoErr(err)
	record, err := service.MarkActive(endpointID, "admin", at.Add(5*time.Second))
	mustNoErr(err)
	return record
}

func TestEnrolmentLifecycleHappyPathDiscoverToActiveIsAuditedInOrder(t *testing.T) {
	service := newTestEnrolmentService(t,
		enrolmentAdminIdentityPort{}, stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.Discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", enrolmentTestAT); err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}
	if _, err := service.BeginEnrolment("ep-1", "admin", enrolmentTestAT.Add(time.Second)); err != nil {
		t.Fatalf("BeginEnrolment returned error: %v", err)
	}
	if _, err := service.StartEnrolment("ep-1", "admin", enrolmentTestAT.Add(2*time.Second)); err != nil {
		t.Fatalf("StartEnrolment returned error: %v", err)
	}
	if _, err := service.MarkAuthenticated("ep-1", "admin", enrolmentTestAT.Add(3*time.Second)); err != nil {
		t.Fatalf("MarkAuthenticated returned error: %v", err)
	}
	if _, err := service.MarkConfigured("ep-1", "admin", enrolmentTestAT.Add(4*time.Second)); err != nil {
		t.Fatalf("MarkConfigured returned error: %v", err)
	}
	active, err := service.MarkActive("ep-1", "admin", enrolmentTestAT.Add(5*time.Second))
	if err != nil {
		t.Fatalf("MarkActive returned error: %v", err)
	}

	if active.State != domain.EnrolmentStateActive {
		t.Fatalf("active.state = %s, want ACTIVE", active.State)
	}
	stored, err := service.Get("ep-1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.State != domain.EnrolmentStateActive {
		t.Fatalf("stored.state = %s, want ACTIVE", stored.State)
	}
	if !active.LastSeenAt.Equal(enrolmentTestAT.Add(5 * time.Second)) {
		t.Fatalf("active.lastSeenAt = %v, want %v", active.LastSeenAt, enrolmentTestAT.Add(5*time.Second))
	}
	if active.AgentName != "agent-1" {
		t.Fatalf("active.agentName = %q, want agent-1", active.AgentName)
	}
	if active.CredentialRef != "vault/agent-1" {
		t.Fatalf("active.credentialRef = %q, want vault/agent-1", active.CredentialRef)
	}
	wantActions := []string{
		"DISCOVER", "BEGIN_ENROLMENT", "START_ENROLMENT", "AUTHENTICATED", "CONFIGURED", "ACTIVE",
	}
	if got := enrolmentAuditActions(t, service); !reflect.DeepEqual(got, wantActions) {
		t.Fatalf("audit actions = %v, want %v", got, wantActions)
	}
}

func TestEnrolmentLifecycleIllegalSkipFromDiscoveredToActiveIsRejectedAndStateUnchanged(t *testing.T) {
	service := newTestEnrolmentService(t,
		enrolmentAdminIdentityPort{}, stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.Discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", enrolmentTestAT); err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	_, err := service.MarkActive("ep-1", "admin", enrolmentTestAT.Add(time.Second))
	requireStateError(t, err, "endpoint must be [CONFIGURED] for ACTIVE")

	stored, err := service.Get("ep-1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.State != domain.EnrolmentStateDiscovered {
		t.Fatalf("stored.state = %s, want DISCOVERED", stored.State)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 1 {
		t.Fatalf("audit trail length = %d, want 1", len(trail))
	}
}

func TestEnrolmentLifecycleDuplicateDiscoverReturnsExistingRecordUnchanged(t *testing.T) {
	service := newTestEnrolmentService(t,
		enrolmentAdminIdentityPort{}, stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore())
	first, err := service.Discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", enrolmentTestAT)
	if err != nil {
		t.Fatalf("first Discover returned error: %v", err)
	}

	again, err := service.Discover(
		"ep-1", "agent-other", "vault/other", "tenant-a", "admin", enrolmentTestAT.Add(time.Second))
	if err != nil {
		t.Fatalf("second Discover returned error: %v", err)
	}

	if !reflect.DeepEqual(first, again) {
		t.Fatalf("second Discover = %+v, want %+v", again, first)
	}
	if again.AgentName != "agent-1" {
		t.Fatalf("again.agentName = %q, want agent-1", again.AgentName)
	}
	if again.CredentialRef != "vault/agent-1" {
		t.Fatalf("again.credentialRef = %q, want vault/agent-1", again.CredentialRef)
	}
	if again.State != domain.EnrolmentStateDiscovered {
		t.Fatalf("again.state = %s, want DISCOVERED", again.State)
	}
	endpoints, err := service.Endpoints()
	if err != nil {
		t.Fatalf("Endpoints returned error: %v", err)
	}
	if len(endpoints) != 1 {
		t.Fatalf("endpoints length = %d, want 1", len(endpoints))
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 1 {
		t.Fatalf("audit trail length = %d, want 1", len(trail))
	}
	if trail[0].Action != "DISCOVER" {
		t.Fatalf("trail[0].action = %q, want DISCOVER", trail[0].Action)
	}
}

func TestEnrolmentLifecycleDeniedActorDiscoverIsRejectedAuditedAndStoresNothing(t *testing.T) {
	service := newTestEnrolmentService(t,
		stubs.NewStubIdentityPort(), stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore())

	_, err := service.Discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "intruder", enrolmentTestAT)
	requireStateError(t, err, "unauthorized")

	endpoints, err := service.Endpoints()
	if err != nil {
		t.Fatalf("Endpoints returned error: %v", err)
	}
	if len(endpoints) != 0 {
		t.Fatalf("endpoints = %+v, want empty", endpoints)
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
	if trail[0].Actor != "intruder" {
		t.Fatalf("audit.actor = %q, want intruder", trail[0].Actor)
	}
	if trail[0].TargetID != "ep-1" {
		t.Fatalf("audit.targetId = %q, want ep-1", trail[0].TargetID)
	}
	if !trail[0].At.Equal(enrolmentTestAT) {
		t.Fatalf("audit.at = %v, want %v", trail[0].At, enrolmentTestAT)
	}
}

func TestEnrolmentLifecycleDeniedActorTransitionLeavesStateUnchanged(t *testing.T) {
	service := newTestEnrolmentService(t,
		enrolmentAdminIdentityPort{}, stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.Discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", enrolmentTestAT); err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	_, err := service.BeginEnrolment("ep-1", "intruder", enrolmentTestAT.Add(time.Second))
	requireStateError(t, err, "unauthorized")

	stored, err := service.Get("ep-1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.State != domain.EnrolmentStateDiscovered {
		t.Fatalf("stored.state = %s, want DISCOVERED", stored.State)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	last := trail[len(trail)-1]
	if last.Action != "AUTH_DENIED" {
		t.Fatalf("last.action = %q, want AUTH_DENIED", last.Action)
	}
	if last.Actor != "intruder" {
		t.Fatalf("last.actor = %q, want intruder", last.Actor)
	}
}

func TestEnrolmentLifecycleBlankActorIsIllegalArgumentBeforeAuthorization(t *testing.T) {
	service := newTestEnrolmentService(t,
		stubs.NewStubIdentityPort(), stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore())

	_, err := service.Discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "  ", enrolmentTestAT)
	requireValidationError(t, err, "actor")

	endpoints, err := service.Endpoints()
	if err != nil {
		t.Fatalf("Endpoints returned error: %v", err)
	}
	if len(endpoints) != 0 {
		t.Fatalf("endpoints = %+v, want empty", endpoints)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 0 {
		t.Fatalf("audit trail = %+v, want empty", trail)
	}
}

func TestEnrolmentLifecycleDegradeThenHeartbeatRecoversToActive(t *testing.T) {
	service := newTestEnrolmentService(t,
		enrolmentAdminIdentityPort{}, stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore())
	activeTestEndpoint(t, service, "ep-1", enrolmentTestAT)

	if _, err := service.Degrade("ep-1", "admin", enrolmentTestAT.Add(10*time.Second)); err != nil {
		t.Fatalf("Degrade returned error: %v", err)
	}
	stored, err := service.Get("ep-1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.State != domain.EnrolmentStateDegraded {
		t.Fatalf("stored.state = %s, want DEGRADED", stored.State)
	}

	recovered, err := service.Heartbeat("ep-1", "admin", enrolmentTestAT.Add(20*time.Second))
	if err != nil {
		t.Fatalf("Heartbeat returned error: %v", err)
	}
	if recovered.State != domain.EnrolmentStateActive {
		t.Fatalf("recovered.state = %s, want ACTIVE", recovered.State)
	}
	if !recovered.LastSeenAt.Equal(enrolmentTestAT.Add(20 * time.Second)) {
		t.Fatalf("recovered.lastSeenAt = %v, want %v", recovered.LastSeenAt, enrolmentTestAT.Add(20*time.Second))
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if got := trail[len(trail)-1].Action; got != "HEARTBEAT" {
		t.Fatalf("last audit action = %q, want HEARTBEAT", got)
	}

	auditSize := len(trail)
	stillActive, err := service.Heartbeat("ep-1", "admin", enrolmentTestAT.Add(30*time.Second))
	if err != nil {
		t.Fatalf("second Heartbeat returned error: %v", err)
	}
	if stillActive.State != domain.EnrolmentStateActive {
		t.Fatalf("stillActive.state = %s, want ACTIVE", stillActive.State)
	}
	if !stillActive.LastSeenAt.Equal(enrolmentTestAT.Add(30 * time.Second)) {
		t.Fatalf("stillActive.lastSeenAt = %v, want %v", stillActive.LastSeenAt, enrolmentTestAT.Add(30*time.Second))
	}
	trail, err = service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != auditSize {
		t.Fatalf("audit trail length = %d, want %d (no audit on active heartbeat)", len(trail), auditSize)
	}
}

func TestEnrolmentLifecycleActiveToStaleThenDecommissionFromStale(t *testing.T) {
	service := newTestEnrolmentService(t,
		enrolmentAdminIdentityPort{}, stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore())
	activeTestEndpoint(t, service, "ep-1", enrolmentTestAT)

	stale, err := service.MarkStale("ep-1", "admin", enrolmentTestAT.Add(10*time.Second))
	if err != nil {
		t.Fatalf("MarkStale returned error: %v", err)
	}
	if stale.State != domain.EnrolmentStateStale {
		t.Fatalf("stale.state = %s, want STALE", stale.State)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if got := trail[len(trail)-1].Action; got != "STALE" {
		t.Fatalf("last audit action = %q, want STALE", got)
	}
	_, err = service.Heartbeat("ep-1", "admin", enrolmentTestAT.Add(11*time.Second))
	requireStateError(t, err, "endpoint must be ACTIVE or DEGRADED for HEARTBEAT")
	stored, err := service.Get("ep-1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.State != domain.EnrolmentStateStale {
		t.Fatalf("stored.state = %s, want STALE", stored.State)
	}

	decommissioned, err := service.Decommission("ep-1", "admin", enrolmentTestAT.Add(12*time.Second))
	if err != nil {
		t.Fatalf("Decommission returned error: %v", err)
	}
	if decommissioned.State != domain.EnrolmentStateDecommissioned {
		t.Fatalf("decommissioned.state = %s, want DECOMMISSIONED", decommissioned.State)
	}
}

func TestEnrolmentLifecycleRevokeIsTerminalThenDecommissionFromRevoked(t *testing.T) {
	service := newTestEnrolmentService(t,
		enrolmentAdminIdentityPort{}, stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore())
	activeTestEndpoint(t, service, "ep-1", enrolmentTestAT)

	revoked, err := service.Revoke("ep-1", "admin", enrolmentTestAT.Add(10*time.Second))
	if err != nil {
		t.Fatalf("Revoke returned error: %v", err)
	}
	if revoked.State != domain.EnrolmentStateRevoked {
		t.Fatalf("revoked.state = %s, want REVOKED", revoked.State)
	}
	_, err = service.MarkActive("ep-1", "admin", enrolmentTestAT.Add(11*time.Second))
	requireStateError(t, err, "endpoint must be")
	_, err = service.Revoke("ep-1", "admin", enrolmentTestAT.Add(12*time.Second))
	requireStateError(t, err, "endpoint must be")
	stored, err := service.Get("ep-1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.State != domain.EnrolmentStateRevoked {
		t.Fatalf("stored.state = %s, want REVOKED", stored.State)
	}

	decommissioned, err := service.Decommission("ep-1", "admin", enrolmentTestAT.Add(13*time.Second))
	if err != nil {
		t.Fatalf("Decommission returned error: %v", err)
	}
	if decommissioned.State != domain.EnrolmentStateDecommissioned {
		t.Fatalf("decommissioned.state = %s, want DECOMMISSIONED", decommissioned.State)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if got := trail[len(trail)-1].Action; got != "DECOMMISSION" {
		t.Fatalf("last audit action = %q, want DECOMMISSION", got)
	}
}

func TestEnrolmentLifecycleRejectFromDiscoveredIsTerminal(t *testing.T) {
	service := newTestEnrolmentService(t,
		enrolmentAdminIdentityPort{}, stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.Discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", enrolmentTestAT); err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	rejected, err := service.Reject("ep-1", "admin", enrolmentTestAT.Add(time.Second))
	if err != nil {
		t.Fatalf("Reject returned error: %v", err)
	}

	if rejected.State != domain.EnrolmentStateRejected {
		t.Fatalf("rejected.state = %s, want REJECTED", rejected.State)
	}
	_, err = service.BeginEnrolment("ep-1", "admin", enrolmentTestAT.Add(2*time.Second))
	requireStateError(t, err, "endpoint must be [DISCOVERED]")
	stored, err := service.Get("ep-1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.State != domain.EnrolmentStateRejected {
		t.Fatalf("stored.state = %s, want REJECTED", stored.State)
	}
}

func TestEnrolmentLifecycleUnknownEndpointAndBlankEndpointIDAreIllegalArgument(t *testing.T) {
	service := newTestEnrolmentService(t,
		enrolmentAdminIdentityPort{}, stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore())

	_, err := service.Get("missing")
	requireValidationError(t, err, "unknown endpointId")
	_, err = service.BeginEnrolment("missing", "admin", enrolmentTestAT)
	requireValidationError(t, err, "unknown endpointId")
	_, err = service.Discover(" ", "agent-1", "", "tenant-a", "admin", enrolmentTestAT)
	requireValidationError(t, err, "endpointId")
	_, err = service.Discover("", "agent-1", "", "tenant-a", "admin", enrolmentTestAT)
	requireValidationError(t, err, "endpointId")
	_, err = service.Get("")
	requireValidationError(t, err, "endpointId")
}

func TestEnrolmentLifecycleEndpointsAndAuditTrailAreDefensiveCopies(t *testing.T) {
	service := newTestEnrolmentService(t,
		enrolmentAdminIdentityPort{}, stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore())
	activeTestEndpoint(t, service, "ep-1", enrolmentTestAT)

	endpoints, err := service.Endpoints()
	if err != nil {
		t.Fatalf("Endpoints returned error: %v", err)
	}
	_ = append(endpoints, domain.EnrolmentRecord{
		EndpointID: "ep-2", State: domain.EnrolmentStateDiscovered, TenantID: "tenant-a",
	})
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	_ = append(trail, domain.AuditRecord{
		Actor: "admin", Action: "X", TargetID: "ep-1", At: enrolmentTestAT, TenantID: "tenant-a",
	})
	endpointsAgain, err := service.Endpoints()
	if err != nil {
		t.Fatalf("Endpoints returned error: %v", err)
	}
	if len(endpointsAgain) != 1 {
		t.Fatalf("endpoints length = %d, want 1", len(endpointsAgain))
	}
	trailAgain, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trailAgain) == 0 {
		t.Fatal("audit trail unexpectedly empty")
	}
	for _, record := range trailAgain {
		if record.Action == "X" {
			t.Fatal("mutating returned trail changed service audit trail")
		}
	}
}
