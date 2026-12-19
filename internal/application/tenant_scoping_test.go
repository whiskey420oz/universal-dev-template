package application

import (
	"reflect"
	"testing"
	"time"

	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/stubs"
)

// Ported from Java TenantScopingTest (ADR-0009 section 4 tenant reservation):
// per-tenant repository dedupe/isolation, correlation partitioning,
// normalization quarantine on a missing tenant, scoped policy/enrolment
// lookups, and private-vs-global threat-intel visibility. Repository-level
// cases live in internal/infrastructure/stubs/in_memory_event_repository_test.go.
var (
	tenantScopingAT      = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	tenantScopingFetched = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
)

func tenantScopedCorrelatedEvent(eventID, tenantID string) domain.NormalizedEvent {
	return testEvent(eventID).
		tenantID(tenantID).
		flowID("flow-1").
		observed(tenantScopingAT).
		tuple("192.0.2.10", "198.51.113.20", intPtr(12345), intPtr(443), "tcp").
		build()
}

func tenantScopedVendorEvent(tenantID string) domain.VendorEvent {
	return domain.VendorEvent{
		SourceType:    "suricata",
		SensorID:      "sensor-1",
		VendorEventID: "vendor-1",
		ObservedAt:    tenantScopingAT,
		VerdictAction: "drop",
		TenantID:      tenantID,
	}
}

func tenantScopedIndicator(
	indicatorID, value, sourceRecordID, tenantID string,
	fetchedAt time.Time,
) domain.Indicator {
	return domain.Indicator{
		IndicatorID:    indicatorID,
		Type:           "ip",
		Value:          value,
		SourceFeed:     "feed-a",
		SourceRecordID: sourceRecordID,
		FetchedAt:      fetchedAt,
		ValidUntil:     time.Time{},
		Revoked:        false,
		TenantID:       tenantID,
	}
}

func TestTenantScopingIdenticalFlowAndTupleAcrossTenantsIsNotMergedButSameTenantIsMerged(t *testing.T) {
	service := NewCorrelationService()
	tenantAFirst := tenantScopedCorrelatedEvent("core-a1", "tenant-a")
	tenantB := tenantScopedCorrelatedEvent("core-b", "tenant-b")
	tenantASecond := tenantScopedCorrelatedEvent("core-a2", "tenant-a")

	crossTenant := service.CorrelateWithin([]domain.NormalizedEvent{tenantAFirst, tenantB}, 5*time.Minute)
	if len(crossTenant) != 2 {
		t.Fatalf("cross-tenant groups = %d, want 2", len(crossTenant))
	}
	if !reflect.DeepEqual(crossTenant[0].Events, []domain.NormalizedEvent{tenantAFirst}) {
		t.Fatalf("crossTenant[0].events = %+v, want [tenantAFirst]", crossTenant[0].Events)
	}
	if !reflect.DeepEqual(crossTenant[1].Events, []domain.NormalizedEvent{tenantB}) {
		t.Fatalf("crossTenant[1].events = %+v, want [tenantB]", crossTenant[1].Events)
	}

	// Positive control: the same hints within one tenant merge into one group.
	sameTenant := service.CorrelateWithin([]domain.NormalizedEvent{tenantAFirst, tenantASecond}, 5*time.Minute)
	if len(sameTenant) != 1 {
		t.Fatalf("same-tenant groups = %d, want 1", len(sameTenant))
	}
	if !reflect.DeepEqual(sameTenant[0].Events, []domain.NormalizedEvent{tenantAFirst, tenantASecond}) {
		t.Fatalf("sameTenant[0].events = %+v, want [tenantAFirst tenantASecond]", sameTenant[0].Events)
	}
}

func TestTenantScopingUnscopedTenantEventNeverMerges(t *testing.T) {
	service := NewCorrelationService()
	tenantA := tenantScopedCorrelatedEvent("core-a", "tenant-a")
	unscoped := tenantScopedCorrelatedEvent("core-u", "")

	groups := service.CorrelateWithin([]domain.NormalizedEvent{tenantA, unscoped}, 5*time.Minute)

	if len(groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(groups))
	}
	if !reflect.DeepEqual(groups[0].Events, []domain.NormalizedEvent{tenantA}) {
		t.Fatalf("groups[0].events = %+v, want [tenantA]", groups[0].Events)
	}
	if !reflect.DeepEqual(groups[1].Events, []domain.NormalizedEvent{unscoped}) {
		t.Fatalf("groups[1].events = %+v, want [unscoped]", groups[1].Events)
	}
}

func TestTenantScopingVendorEventWithBlankTenantIsQuarantined(t *testing.T) {
	service := NewNormalizationService()

	for _, tenantID := range []string{"", "  "} {
		event := tenantScopedVendorEvent(tenantID)
		_, err := service.Normalize(event)
		if err == nil {
			t.Fatalf("Normalize(tenant %q) returned nil error, want QuarantineError", tenantID)
		}
		if !domain.IsQuarantine(err) {
			t.Fatalf("Normalize(tenant %q) error = %T: %v, want QuarantineError", tenantID, err, err)
		}
	}
	valid := tenantScopedVendorEvent("tenant-a")
	normalized, err := service.Normalize(valid)
	if err != nil {
		t.Fatalf("Normalize(tenant-a) returned error: %v", err)
	}
	if normalized.TenantID != "tenant-a" {
		t.Fatalf("normalized.tenantId = %q, want tenant-a", normalized.TenantID)
	}
}

func TestTenantScopingScopedPolicyGetRejectsTenantMismatchIndistinguishablyFromUnknownID(t *testing.T) {
	service := newTestPolicyService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryPolicyStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.Propose(policyDraft("policy-1"), "analyst", tenantScopingAT); err != nil {
		t.Fatalf("Propose returned error: %v", err)
	}

	got, err := service.GetPolicyForTenant("policy-1", "tenant-a")
	if err != nil {
		t.Fatalf("GetPolicyForTenant returned error: %v", err)
	}
	if got.State != domain.PolicyStateDraft {
		t.Fatalf("state = %s, want DRAFT", got.State)
	}

	_, mismatchErr := service.GetPolicyForTenant("policy-1", "tenant-b")
	requireValidationError(t, mismatchErr, "")
	_, unknownErr := service.GetPolicyForTenant("missing", "tenant-a")
	requireValidationError(t, unknownErr, "")

	if unknownErr.Error() != "unknown policyId: missing" {
		t.Fatalf("unknown error = %q, want unknown policyId: missing", unknownErr.Error())
	}
	if mismatchErr.Error() != "unknown policyId: policy-1" {
		t.Fatalf("mismatch error = %q, want unknown policyId: policy-1", mismatchErr.Error())
	}
}

func TestTenantScopingScopedDeployedPolicyIsOnlyVisibleToItsTenant(t *testing.T) {
	service := newTestPolicyService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryPolicyStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.Propose(policyDraft("policy-1"), "analyst", tenantScopingAT); err != nil {
		t.Fatalf("Propose returned error: %v", err)
	}
	if _, err := service.Review("policy-1", "analyst", tenantScopingAT.Add(time.Second)); err != nil {
		t.Fatalf("Review returned error: %v", err)
	}
	if _, err := service.Approve("policy-1", "security-admin", tenantScopingAT.Add(2*time.Second)); err != nil {
		t.Fatalf("Approve returned error: %v", err)
	}
	if _, err := service.Deploy("policy-1", "security-admin", tenantScopingAT.Add(3*time.Second)); err != nil {
		t.Fatalf("Deploy returned error: %v", err)
	}

	deployed, found, err := service.DeployedPolicyForTenant("tenant-a")
	if err != nil {
		t.Fatalf("DeployedPolicyForTenant(tenant-a) returned error: %v", err)
	}
	if !found || deployed.PolicyID != "policy-1" {
		t.Fatalf("deployedPolicy(tenant-a) = (%+v, %v), want policy-1", deployed, found)
	}
	_, found, err = service.DeployedPolicyForTenant("tenant-b")
	if err != nil {
		t.Fatalf("DeployedPolicyForTenant(tenant-b) returned error: %v", err)
	}
	if found {
		t.Fatal("deployedPolicy(tenant-b) found = true, want false")
	}
}

func TestTenantScopingScopedEnrolmentGetRejectsTenantMismatchAndEndpointsFilterByTenant(t *testing.T) {
	service := newTestEnrolmentService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryEnrolmentStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.Discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", tenantScopingAT); err != nil {
		t.Fatalf("Discover returned error: %v", err)
	}

	got, err := service.GetForTenant("ep-1", "tenant-a")
	if err != nil {
		t.Fatalf("GetForTenant(ep-1, tenant-a) returned error: %v", err)
	}
	if got.TenantID != "tenant-a" {
		t.Fatalf("tenantId = %q, want tenant-a", got.TenantID)
	}
	_, mismatchErr := service.GetForTenant("ep-1", "tenant-b")
	requireValidationError(t, mismatchErr, "")
	_, unknownErr := service.GetForTenant("missing", "tenant-a")
	requireValidationError(t, unknownErr, "")

	if unknownErr.Error() != "unknown endpointId: missing" {
		t.Fatalf("unknown error = %q, want unknown endpointId: missing", unknownErr.Error())
	}
	if mismatchErr.Error() != "unknown endpointId: ep-1" {
		t.Fatalf("mismatch error = %q, want unknown endpointId: ep-1", mismatchErr.Error())
	}

	endpointsA, err := service.EndpointsForTenant("tenant-a")
	if err != nil {
		t.Fatalf("EndpointsForTenant(tenant-a) returned error: %v", err)
	}
	if len(endpointsA) != 1 {
		t.Fatalf("endpoints(tenant-a) = %d, want 1", len(endpointsA))
	}
	endpointsB, err := service.EndpointsForTenant("tenant-b")
	if err != nil {
		t.Fatalf("EndpointsForTenant(tenant-b) returned error: %v", err)
	}
	if len(endpointsB) != 0 {
		t.Fatalf("endpoints(tenant-b) = %d, want 0", len(endpointsB))
	}
}

func TestTenantScopingPrivateIndicatorIsInvisibleToOtherTenantAndGlobalIsVisibleToBoth(t *testing.T) {
	service := NewThreatIntelService(24 * time.Hour)
	if _, err := service.Refresh([]domain.Indicator{
		tenantScopedIndicator("ind-private-a", "203.0.113.10", "record-private", "tenant-a", tenantScopingFetched),
		tenantScopedIndicator("ind-global", "203.0.113.11", "record-global", "global", tenantScopingFetched),
	}); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	now := tenantScopingFetched.Add(time.Hour)

	_, found, err := service.Lookup("ip", "203.0.113.10", "tenant-b", now)
	if err != nil {
		t.Fatalf("Lookup(tenant-b private) returned error: %v", err)
	}
	if found {
		t.Fatal("private indicator visible to tenant-b, want not found")
	}
	lookup, found, err := service.Lookup("ip", "203.0.113.10", "tenant-a", now)
	if err != nil || !found {
		t.Fatalf("Lookup(tenant-a private) = (found %v, err %v), want found", found, err)
	}
	if lookup.Indicator.IndicatorID != "ind-private-a" {
		t.Fatalf("private indicatorId = %q, want ind-private-a", lookup.Indicator.IndicatorID)
	}
	lookup, found, err = service.Lookup("ip", "203.0.113.11", "tenant-a", now)
	if err != nil || !found {
		t.Fatalf("Lookup(tenant-a global) = (found %v, err %v), want found", found, err)
	}
	if lookup.Indicator.IndicatorID != "ind-global" {
		t.Fatalf("global indicatorId (tenant-a) = %q, want ind-global", lookup.Indicator.IndicatorID)
	}
	lookup, found, err = service.Lookup("ip", "203.0.113.11", "tenant-b", now)
	if err != nil || !found {
		t.Fatalf("Lookup(tenant-b global) = (found %v, err %v), want found", found, err)
	}
	if lookup.Indicator.IndicatorID != "ind-global" {
		t.Fatalf("global indicatorId (tenant-b) = %q, want ind-global", lookup.Indicator.IndicatorID)
	}
}

func TestTenantScopingExactTenantIndicatorWinsOverGlobal(t *testing.T) {
	service := NewThreatIntelService(24 * time.Hour)
	// Same (sourceFeed, sourceRecordId) under both tenants: stored as two cache entries.
	upserted, err := service.Refresh([]domain.Indicator{
		tenantScopedIndicator("ind-exact-a", "203.0.113.12", "record-shared", "tenant-a", tenantScopingFetched),
		tenantScopedIndicator(
			"ind-global-newer", "203.0.113.12", "record-shared", "global",
			tenantScopingFetched.Add(2*time.Hour)),
	})
	if err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	if upserted != 2 {
		t.Fatalf("upserted = %d, want 2", upserted)
	}
	now := tenantScopingFetched.Add(3 * time.Hour)

	lookupA, found, err := service.Lookup("ip", "203.0.113.12", "tenant-a", now)
	if err != nil || !found {
		t.Fatalf("Lookup(tenant-a) = (found %v, err %v), want found", found, err)
	}
	if lookupA.Indicator.IndicatorID != "ind-exact-a" {
		t.Fatalf("tenant-a indicatorId = %q, want ind-exact-a", lookupA.Indicator.IndicatorID)
	}
	lookupB, found, err := service.Lookup("ip", "203.0.113.12", "tenant-b", now)
	if err != nil || !found {
		t.Fatalf("Lookup(tenant-b) = (found %v, err %v), want found", found, err)
	}
	if lookupB.Indicator.IndicatorID != "ind-global-newer" {
		t.Fatalf("tenant-b indicatorId = %q, want ind-global-newer", lookupB.Indicator.IndicatorID)
	}
}

func TestTenantScopingRefreshRejectsBlankTenantAndLookupRejectsBlankTenantParam(t *testing.T) {
	service := NewThreatIntelService(24 * time.Hour)

	_, err := service.Refresh([]domain.Indicator{
		tenantScopedIndicator("ind-blank", "203.0.113.13", "record-blank", "  ", tenantScopingFetched),
	})
	requireValidationError(t, err, "tenantId")
	_, _, err = service.Lookup("ip", "203.0.113.13", "  ", tenantScopingFetched)
	requireValidationError(t, err, "tenantId")
	_, _, err = service.Lookup("ip", "203.0.113.13", "", tenantScopingFetched)
	requireValidationError(t, err, "tenantId")
}
