package application

import (
	"testing"
	"time"

	"aegis-core/internal/domain"
)

// Ported from Java CorrelationTest.

func TestSameFlowIDFormsOneGroupOfTwo(t *testing.T) {
	service := NewCorrelationService()
	first := testEvent("core-1").vendorEventID("vendor-1").flowID("flow-1").build()
	second := testEvent("core-2").vendorEventID("vendor-2").flowID("flow-1").build()

	groups := service.Correlate([]domain.NormalizedEvent{first, second})

	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(groups))
	}
	if groups[0].Key != "flow-1" {
		t.Errorf("key = %q, want flow-1", groups[0].Key)
	}
	assertEventsEqual(t, groups[0].Events, []domain.NormalizedEvent{first, second})
}

func TestDistinctFlowIDsNeverMerge(t *testing.T) {
	service := NewCorrelationService()
	first := flowTestEvent("core-1", "flow-1")
	second := flowTestEvent("core-2", "flow-2")

	groups := service.Correlate([]domain.NormalizedEvent{first, second})

	if len(groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(groups))
	}
	if groups[0].Key != "flow-1" || groups[1].Key != "flow-2" {
		t.Errorf("keys = %q/%q, want flow-1/flow-2", groups[0].Key, groups[1].Key)
	}
	assertEventsEqual(t, groups[0].Events, []domain.NormalizedEvent{first})
	assertEventsEqual(t, groups[1].Events, []domain.NormalizedEvent{second})
}

func TestNullFlowIDsFormSingletonsKeyedByEventID(t *testing.T) {
	service := NewCorrelationService()
	first := flowTestEvent("core-1", "")
	second := flowTestEvent("core-2", "")

	groups := service.Correlate([]domain.NormalizedEvent{first, second})

	if len(groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(groups))
	}
	if groups[0].Key != "core-1" || groups[1].Key != "core-2" {
		t.Errorf("keys = %q/%q, want core-1/core-2", groups[0].Key, groups[1].Key)
	}
	assertEventsEqual(t, groups[0].Events, []domain.NormalizedEvent{first})
	assertEventsEqual(t, groups[1].Events, []domain.NormalizedEvent{second})
}

func TestBlankFlowIDFormsSingleton(t *testing.T) {
	service := NewCorrelationService()
	only := flowTestEvent("core-1", "  ")

	groups := service.Correlate([]domain.NormalizedEvent{only})

	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(groups))
	}
	if groups[0].Key != "core-1" {
		t.Errorf("key = %q, want core-1", groups[0].Key)
	}
	assertEventsEqual(t, groups[0].Events, []domain.NormalizedEvent{only})
}

func TestGroupOrderFollowsFirstAppearance(t *testing.T) {
	service := NewCorrelationService()
	flowFirst := flowTestEvent("core-1", "flow-1")
	singleton := flowTestEvent("core-2", "")
	flowSecond := flowTestEvent("core-3", "flow-1")
	otherFlow := flowTestEvent("core-4", "flow-2")

	groups := service.Correlate([]domain.NormalizedEvent{flowFirst, singleton, flowSecond, otherFlow})

	if len(groups) != 3 {
		t.Fatalf("groups = %d, want 3", len(groups))
	}
	if groups[0].Key != "flow-1" {
		t.Errorf("groups[0].key = %q, want flow-1", groups[0].Key)
	}
	assertEventsEqual(t, groups[0].Events, []domain.NormalizedEvent{flowFirst, flowSecond})
	if groups[1].Key != "core-2" {
		t.Errorf("groups[1].key = %q, want core-2", groups[1].Key)
	}
	if groups[2].Key != "flow-2" {
		t.Errorf("groups[2].key = %q, want flow-2", groups[2].Key)
	}
}

func TestEmptyInputYieldsEmptyResult(t *testing.T) {
	service := NewCorrelationService()
	if groups := service.Correlate([]domain.NormalizedEvent{}); len(groups) != 0 {
		t.Errorf("empty Correlate yielded %d groups, want 0", len(groups))
	}
}

func TestNilInputYieldsEmptyResult(t *testing.T) {
	service := NewCorrelationService()
	if groups := service.Correlate(nil); len(groups) != 0 {
		t.Errorf("nil Correlate yielded %d groups, want 0", len(groups))
	}
	if groups := service.CorrelateWithin(nil, 5*time.Minute); len(groups) != 0 {
		t.Errorf("nil CorrelateWithin yielded %d groups, want 0", len(groups))
	}
}

func flowTestEvent(eventID, flowID string) domain.NormalizedEvent {
	return testEvent(eventID).flowID(flowID).build()
}

// Ported from Java CorrelationRulesTest.

var correlationT0 = time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)

const (
	correlationWindow = 5 * time.Minute
	tupleSrcIP        = "192.0.2.1"
	tupleDstIP        = "198.51.100.10"
)

func correlationEvent(eventID string) *eventBuilder {
	return testEvent(eventID).observed(correlationT0)
}

func TestCOR2SameTupleDifferentSourcesWithinWindowGroups(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").
		sourceType("suricata").sensorID("sensor-1").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	second := correlationEvent("core-2").
		sourceType("zeek").sensorID("sensor-2").
		observed(correlationT0.Add(2*time.Minute)).
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{first, second}, correlationWindow)

	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(groups))
	}
	if groups[0].Key != "core-1" {
		t.Errorf("key = %q, want core-1", groups[0].Key)
	}
	assertEventsEqual(t, groups[0].Events, []domain.NormalizedEvent{first, second})
}

func TestCOR2SameTupleSameSourceTypeDifferentSensorWithinWindowGroups(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").
		sourceType("suricata").sensorID("sensor-1").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	second := correlationEvent("core-2").
		sourceType("suricata").sensorID("sensor-2").
		observed(correlationT0.Add(time.Minute)).
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{first, second}, correlationWindow)

	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(groups))
	}
	assertEventsEqual(t, groups[0].Events, []domain.NormalizedEvent{first, second})
}

func TestCOR2SameTupleDifferentSourceTypeSameSensorWithinWindowGroups(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").
		sourceType("suricata").sensorID("sensor-1").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	second := correlationEvent("core-2").
		sourceType("zeek").sensorID("sensor-1").
		observed(correlationT0.Add(time.Minute)).
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{first, second}, correlationWindow)

	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(groups))
	}
	assertEventsEqual(t, groups[0].Events, []domain.NormalizedEvent{first, second})
}

func TestCOR2SameTupleDifferentSourcesOutsideWindowStaySeparate(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").
		sourceType("suricata").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	second := correlationEvent("core-2").
		sourceType("zeek").sensorID("sensor-2").
		observed(correlationT0.Add(6*time.Minute)).
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{first, second}, correlationWindow)

	if len(groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(groups))
	}
	assertEventsEqual(t, groups[0].Events, []domain.NormalizedEvent{first})
	assertEventsEqual(t, groups[1].Events, []domain.NormalizedEvent{second})
}

func TestCOR2SameSourceSameTupleWithinWindowDoesNotMerge(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").
		sourceType("suricata").sensorID("sensor-1").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	second := correlationEvent("core-2").
		sourceType("suricata").sensorID("sensor-1").
		observed(correlationT0.Add(time.Minute)).
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{first, second}, correlationWindow)

	if len(groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(groups))
	}
	if groups[0].Key != "core-1" || groups[1].Key != "core-2" {
		t.Errorf("keys = %q/%q, want core-1/core-2", groups[0].Key, groups[1].Key)
	}
}

func TestCOR2IncompleteTupleDoesNotMerge(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").
		sourceType("suricata").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	second := correlationEvent("core-2").
		sourceType("zeek").sensorID("sensor-2").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), nil, "tcp").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{first, second}, correlationWindow)

	if len(groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(groups))
	}
}

func TestCOR2DistinctTupleDoesNotMerge(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").
		sourceType("suricata").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	second := correlationEvent("core-2").
		sourceType("zeek").sensorID("sensor-2").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(8443), "tcp").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{first, second}, correlationWindow)

	if len(groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(groups))
	}
}

func TestCOR3SameAssetDifferentTuplesWithinWindowGroups(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").
		assetRef("asset-1").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	second := correlationEvent("core-2").
		observed(correlationT0.Add(3*time.Minute)).
		assetRef("asset-1").
		tuple("192.0.2.2", "198.51.100.20", intPtr(54321), intPtr(80), "udp").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{first, second}, correlationWindow)

	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(groups))
	}
	assertEventsEqual(t, groups[0].Events, []domain.NormalizedEvent{first, second})
}

func TestCOR3SameAssetOutsideWindowStaysSeparate(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").assetRef("asset-1").build()
	second := correlationEvent("core-2").
		observed(correlationT0.Add(6 * time.Minute)).
		assetRef("asset-1").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{first, second}, correlationWindow)

	if len(groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(groups))
	}
}

func TestCOR4SameIndicatorWithinWindowGroups(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").
		indicatorRef("indicator-1").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	second := correlationEvent("core-2").
		observed(correlationT0.Add(4*time.Minute)).
		indicatorRef("indicator-1").
		tuple("192.0.2.2", "198.51.100.20", intPtr(54321), intPtr(80), "udp").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{first, second}, correlationWindow)

	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(groups))
	}
	assertEventsEqual(t, groups[0].Events, []domain.NormalizedEvent{first, second})
}

func TestCOR4SameIndicatorOutsideWindowStaysSeparate(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").indicatorRef("indicator-1").build()
	second := correlationEvent("core-2").
		observed(correlationT0.Add(6 * time.Minute)).
		indicatorRef("indicator-1").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{first, second}, correlationWindow)

	if len(groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(groups))
	}
}

func TestDistinctTuplesAssetsAndIndicatorsStaySeparate(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").
		sourceType("suricata").
		assetRef("asset-1").
		indicatorRef("indicator-1").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	second := correlationEvent("core-2").
		sourceType("zeek").sensorID("sensor-2").
		observed(correlationT0.Add(time.Minute)).
		assetRef("asset-2").
		indicatorRef("indicator-2").
		tuple("192.0.2.2", "198.51.100.20", intPtr(54321), intPtr(80), "udp").build()
	third := correlationEvent("core-3").
		sourceType("wazuh").sensorID("sensor-3").
		observed(correlationT0.Add(2*time.Minute)).
		assetRef("asset-3").
		indicatorRef("indicator-3").
		tuple("203.0.113.5", "203.0.113.9", intPtr(1111), intPtr(22), "tcp").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{first, second, third}, correlationWindow)

	if len(groups) != 3 {
		t.Fatalf("groups = %d, want 3", len(groups))
	}
	assertEventsEqual(t, groups[0].Events, []domain.NormalizedEvent{first})
	assertEventsEqual(t, groups[1].Events, []domain.NormalizedEvent{second})
	assertEventsEqual(t, groups[2].Events, []domain.NormalizedEvent{third})
}

func TestNullHintsNeverMergeEvenWithinWindow(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").sourceType("suricata").build()
	second := correlationEvent("core-2").sourceType("zeek").sensorID("sensor-2").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{first, second}, correlationWindow)

	if len(groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(groups))
	}
}

func TestNilSensorIDEventStillParticipatesInFlowCorrelation(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").flowID("flow-1").nilSensorID().build()
	second := correlationEvent("core-2").flowID("flow-1").build()

	groups := service.Correlate([]domain.NormalizedEvent{first, second})

	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(groups))
	}
	if groups[0].Events[0].SensorID != nil {
		t.Errorf("sensorId = %v, want nil preserved", *groups[0].Events[0].SensorID)
	}
}

func TestCOR1MergesRegardlessOfWindow(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").
		flowID("flow-1").
		assetRef("asset-1").
		indicatorRef("indicator-1").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	second := correlationEvent("core-2").
		sourceType("zeek").sensorID("sensor-2").
		observed(correlationT0.Add(24*time.Hour)).
		flowID("flow-1").
		assetRef("asset-2").
		indicatorRef("indicator-2").
		tuple("192.0.2.2", "198.51.100.20", intPtr(54321), intPtr(80), "udp").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{first, second}, correlationWindow)

	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(groups))
	}
	if groups[0].Key != "flow-1" {
		t.Errorf("key = %q, want flow-1", groups[0].Key)
	}
	assertEventsEqual(t, groups[0].Events, []domain.NormalizedEvent{first, second})
}

func TestTransitiveMergesViaDifferentRulesFormOneGroup(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").
		sourceType("suricata").sensorID("sensor-1").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	second := correlationEvent("core-2").
		sourceType("zeek").sensorID("sensor-2").
		observed(correlationT0.Add(2*time.Minute)).
		assetRef("asset-1").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	third := correlationEvent("core-3").
		sourceType("suricata").sensorID("sensor-1").
		observed(correlationT0.Add(4*time.Minute)).
		assetRef("asset-1").
		tuple("192.0.2.2", "198.51.100.20", intPtr(54321), intPtr(80), "udp").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{first, second, third}, correlationWindow)

	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(groups))
	}
	assertEventsEqual(t, groups[0].Events, []domain.NormalizedEvent{first, second, third})
}

func TestGroupOrderFollowsFirstAppearanceForCOR2Group(t *testing.T) {
	service := NewCorrelationService()
	unrelated := correlationEvent("core-0").build()
	first := correlationEvent("core-1").
		sourceType("suricata").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	second := correlationEvent("core-2").
		sourceType("zeek").sensorID("sensor-2").
		observed(correlationT0.Add(time.Minute)).
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{unrelated, first, second}, correlationWindow)

	if len(groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(groups))
	}
	if groups[0].Key != "core-0" {
		t.Errorf("groups[0].key = %q, want core-0", groups[0].Key)
	}
	assertEventsEqual(t, groups[0].Events, []domain.NormalizedEvent{unrelated})
	if groups[1].Key != "core-1" {
		t.Errorf("groups[1].key = %q, want core-1", groups[1].Key)
	}
	assertEventsEqual(t, groups[1].Events, []domain.NormalizedEvent{first, second})
}

func TestZeroWindowMergesOnlySameInstant(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").
		sourceType("suricata").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	sameInstant := correlationEvent("core-2").
		sourceType("zeek").sensorID("sensor-2").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	oneMinuteLater := correlationEvent("core-3").
		sourceType("zeek").sensorID("sensor-2").
		observed(correlationT0.Add(time.Minute)).
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()

	if groups := service.CorrelateWithin([]domain.NormalizedEvent{first, sameInstant}, 0); len(groups) != 1 {
		t.Errorf("same-instant zero-window groups = %d, want 1", len(groups))
	}
	if groups := service.CorrelateWithin([]domain.NormalizedEvent{first, oneMinuteLater}, 0); len(groups) != 2 {
		t.Errorf("one-minute zero-window groups = %d, want 2", len(groups))
	}
	if groups := service.Correlate([]domain.NormalizedEvent{first, sameInstant}); len(groups) != 1 {
		t.Errorf("one-arg Correlate same-instant groups = %d, want 1", len(groups))
	}
	if groups := service.Correlate([]domain.NormalizedEvent{first, oneMinuteLater}); len(groups) != 2 {
		t.Errorf("one-arg Correlate one-minute groups = %d, want 2", len(groups))
	}
}

func TestNegativeWindowMergesNothingUnderTimeBoundRules(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").
		sourceType("suricata").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()
	sameInstant := correlationEvent("core-2").
		sourceType("zeek").sensorID("sensor-2").
		tuple(tupleSrcIP, tupleDstIP, intPtr(12345), intPtr(443), "tcp").build()

	groups := service.CorrelateWithin([]domain.NormalizedEvent{first, sameInstant}, -time.Minute)

	if len(groups) != 2 {
		t.Fatalf("negative-window groups = %d, want 2", len(groups))
	}
}

func TestCOR1StillMergesUnderZeroWindow(t *testing.T) {
	service := NewCorrelationService()
	first := correlationEvent("core-1").flowID("flow-1").build()
	second := correlationEvent("core-2").
		observed(correlationT0.Add(24 * time.Hour)).
		flowID("flow-1").build()

	groups := service.Correlate([]domain.NormalizedEvent{first, second})

	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(groups))
	}
}

// Ported from Java TenantScopingTest (correlation partition).

func correlatedEventForTenant(eventID, tenantID string) domain.NormalizedEvent {
	return testEvent(eventID).
		tenantID(tenantID).
		flowID("flow-1").
		observed(correlationT0).
		tuple("192.0.2.10", "198.51.113.20", intPtr(12345), intPtr(443), "tcp").
		build()
}

func TestIdenticalFlowAndTupleAcrossTenantsIsNotMergedButSameTenantIsMerged(t *testing.T) {
	service := NewCorrelationService()
	tenantAFirst := correlatedEventForTenant("core-a1", "tenant-a")
	tenantB := correlatedEventForTenant("core-b", "tenant-b")
	tenantASecond := correlatedEventForTenant("core-a2", "tenant-a")

	crossTenant := service.Correlate([]domain.NormalizedEvent{tenantAFirst, tenantB})
	if len(crossTenant) != 2 {
		t.Fatalf("cross-tenant groups = %d, want 2", len(crossTenant))
	}
	assertEventsEqual(t, crossTenant[0].Events, []domain.NormalizedEvent{tenantAFirst})
	assertEventsEqual(t, crossTenant[1].Events, []domain.NormalizedEvent{tenantB})

	sameTenant := service.Correlate([]domain.NormalizedEvent{tenantAFirst, tenantASecond})
	if len(sameTenant) != 1 {
		t.Fatalf("same-tenant groups = %d, want 1", len(sameTenant))
	}
	assertEventsEqual(t, sameTenant[0].Events, []domain.NormalizedEvent{tenantAFirst, tenantASecond})
}

func TestNullOrBlankTenantEventNeverMerges(t *testing.T) {
	service := NewCorrelationService()
	tenantA := correlatedEventForTenant("core-a", "tenant-a")
	for _, tenantID := range []string{"", "  "} {
		unscoped := correlatedEventForTenant("core-u", tenantID)
		groups := service.Correlate([]domain.NormalizedEvent{tenantA, unscoped})
		if len(groups) != 2 {
			t.Fatalf("tenant=%q groups = %d, want 2", tenantID, len(groups))
		}
		assertEventsEqual(t, groups[0].Events, []domain.NormalizedEvent{tenantA})
		assertEventsEqual(t, groups[1].Events, []domain.NormalizedEvent{unscoped})
	}
}
