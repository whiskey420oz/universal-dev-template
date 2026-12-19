package application

import (
	"testing"
	"time"

	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/stubs"
)

var observedTime = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

func vendorEventForVerdict(verdictAction string) domain.VendorEvent {
	return domain.VendorEvent{
		SourceType:    "suricata",
		SensorID:      "sensor-1",
		VendorEventID: "vendor-1",
		ObservedAt:    observedTime,
		VerdictAction: verdictAction,
		FlowID:        "flow-1",
		AssetRef:      "asset-1",
		RuleID:        "rule-1",
		RuleVersion:   "1.0",
		SeverityRaw:   "high",
		TenantID:      "tenant-a",
	}
}

func vendorWith(sourceType, sensorID, vendorEventID string, observedAt time.Time) domain.VendorEvent {
	return domain.VendorEvent{
		SourceType:    sourceType,
		SensorID:      sensorID,
		VendorEventID: vendorEventID,
		ObservedAt:    observedAt,
		VerdictAction: "drop",
		TenantID:      "tenant-a",
	}
}

func TestAllowedVerdictsMapToAllowed(t *testing.T) {
	service := NewNormalizationService()
	for _, verdict := range []string{"allow", "allowed", "pass"} {
		normalized, err := service.Normalize(vendorEventForVerdict(verdict))
		if err != nil {
			t.Fatalf("verdict=%s: %v", verdict, err)
		}
		if normalized.Disposition != domain.DispositionAllowed {
			t.Errorf("verdict=%s disposition=%q, want ALLOWED", verdict, normalized.Disposition)
		}
	}
}

func TestDetectedVerdictsMapToDetected(t *testing.T) {
	service := NewNormalizationService()
	for _, verdict := range []string{"alert", "detected", "detect"} {
		normalized, err := service.Normalize(vendorEventForVerdict(verdict))
		if err != nil {
			t.Fatalf("verdict=%s: %v", verdict, err)
		}
		if normalized.Disposition != domain.DispositionDetected {
			t.Errorf("verdict=%s disposition=%q, want DETECTED", verdict, normalized.Disposition)
		}
	}
}

func TestPreventedVerdictsMapToPrevented(t *testing.T) {
	service := NewNormalizationService()
	for _, verdict := range []string{"drop", "prevented", "silent-drop", "block"} {
		normalized, err := service.Normalize(vendorEventForVerdict(verdict))
		if err != nil {
			t.Fatalf("verdict=%s: %v", verdict, err)
		}
		if normalized.Disposition != domain.DispositionPrevented {
			t.Errorf("verdict=%s disposition=%q, want PREVENTED", verdict, normalized.Disposition)
		}
	}
}

func TestIncidentVerdictMapsToIncident(t *testing.T) {
	normalized, err := NewNormalizationService().Normalize(vendorEventForVerdict("incident"))
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if normalized.Disposition != domain.DispositionIncident {
		t.Errorf("disposition=%q, want INCIDENT", normalized.Disposition)
	}
}

func TestUnknownAndNullVerdictsMapToUnresolvedNeverAllowed(t *testing.T) {
	service := NewNormalizationService()
	for _, verdict := range []string{"something-unknown", "", "   "} {
		normalized, err := service.Normalize(vendorEventForVerdict(verdict))
		if err != nil {
			t.Fatalf("verdict=%q: %v", verdict, err)
		}
		if normalized.Disposition != domain.DispositionUnresolved {
			t.Errorf("verdict=%q disposition=%q, want UNRESOLVED", verdict, normalized.Disposition)
		}
	}
}

func TestVerdictMatchingTrimsAndIgnoresCase(t *testing.T) {
	service := NewNormalizationService()
	detected, err := service.Normalize(vendorEventForVerdict("  Alert "))
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if detected.Disposition != domain.DispositionDetected {
		t.Errorf("disposition = %q, want DETECTED", detected.Disposition)
	}
	prevented, err := service.Normalize(vendorEventForVerdict("DROP"))
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if prevented.Disposition != domain.DispositionPrevented {
		t.Errorf("disposition = %q, want PREVENTED", prevented.Disposition)
	}
}

func TestBlankVendorEventIDIsQuarantined(t *testing.T) {
	service := NewNormalizationService()
	for _, vendorEventID := range []string{"  ", ""} {
		if _, err := service.Normalize(vendorWith("suricata", "sensor-1", vendorEventID, observedTime)); !domain.IsQuarantine(err) {
			t.Errorf("vendorEventId=%q error = %v, want quarantine", vendorEventID, err)
		}
	}
}

func TestBlankSourceOrSensorAndMissingObservedAtAreQuarantined(t *testing.T) {
	service := NewNormalizationService()
	cases := []domain.VendorEvent{
		vendorWith("", "sensor-1", "vendor-1", observedTime),
		vendorWith("suricata", "", "vendor-1", observedTime),
		vendorWith("suricata", "sensor-1", "vendor-1", time.Time{}),
	}
	for i, input := range cases {
		if _, err := service.Normalize(input); !domain.IsQuarantine(err) {
			t.Errorf("case %d error = %v, want quarantine", i, err)
		}
	}
}

func TestEventIDIsDeterministicForSameInput(t *testing.T) {
	service := NewNormalizationService()
	first, err := service.Normalize(vendorEventForVerdict("drop"))
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	second, err := service.Normalize(vendorEventForVerdict("drop"))
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if first.EventID == "" {
		t.Fatal("eventId is empty")
	}
	if first.EventID != second.EventID {
		t.Errorf("eventId differs: %q vs %q", first.EventID, second.EventID)
	}
	// Deterministic UUIDv3 (MD5, IETF variant) for
	// "tenant-a|suricata|sensor-1|vendor-1", matching java.util.UUID.nameUUIDFromBytes.
	const wantEventID = "e37ba6a0-8690-3e5f-be1e-bcc2d0099b27"
	if first.EventID != wantEventID {
		t.Errorf("eventId = %q, want %q", first.EventID, wantEventID)
	}
}

func TestSameVendorEventUnderDifferentTenantsYieldsDifferentEventIDs(t *testing.T) {
	service := NewNormalizationService()
	tenantA := vendorEventForVerdict("drop")
	tenantB := tenantA
	tenantB.TenantID = "tenant-b"
	first, err := service.Normalize(tenantA)
	if err != nil {
		t.Fatalf("Normalize(tenant-a): %v", err)
	}
	second, err := service.Normalize(tenantB)
	if err != nil {
		t.Fatalf("Normalize(tenant-b): %v", err)
	}
	if first.EventID == second.EventID {
		t.Errorf("eventIds equal across tenants: %q", first.EventID)
	}
}

func TestProtocolIsTrimmedAndLowercased(t *testing.T) {
	service := NewNormalizationService()
	input := vendorEventForVerdict("drop")
	input.Protocol = "  TCP  "
	normalized, err := service.Normalize(input)
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if normalized.Protocol != "tcp" {
		t.Errorf("protocol = %q, want tcp", normalized.Protocol)
	}
	absent := vendorEventForVerdict("drop")
	normalizedAbsent, err := service.Normalize(absent)
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if normalizedAbsent.Protocol != "" {
		t.Errorf("protocol = %q, want empty/absent", normalizedAbsent.Protocol)
	}
	if normalizedAbsent.SrcPort != nil || normalizedAbsent.DstPort != nil {
		t.Errorf("absent ports = %v/%v, want nil", normalizedAbsent.SrcPort, normalizedAbsent.DstPort)
	}
}

func TestBlankTenantIsQuarantined(t *testing.T) {
	service := NewNormalizationService()
	for _, tenantID := range []string{"", "  "} {
		input := vendorEventForVerdict("drop")
		input.TenantID = tenantID
		if _, err := service.Normalize(input); !domain.IsQuarantine(err) {
			t.Errorf("tenantId=%q error = %v, want quarantine", tenantID, err)
		}
	}
	input := vendorEventForVerdict("drop")
	input.TenantID = "tenant-b"
	normalized, err := service.Normalize(input)
	if err != nil {
		t.Fatalf("Normalize(tenant-b): %v", err)
	}
	if normalized.TenantID != "tenant-b" {
		t.Errorf("tenantId = %q, want tenant-b", normalized.TenantID)
	}
}

func TestFieldsArePreservedAndSchemaAndTimesAreSet(t *testing.T) {
	normalized, err := NewNormalizationService().Normalize(vendorEventForVerdict("drop"))
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if normalized.SchemaVersion != "0.1" {
		t.Errorf("schemaVersion = %q, want 0.1", normalized.SchemaVersion)
	}
	if derefString(t, normalized.SourceType, "sourceType") != "suricata" {
		t.Errorf("sourceType = %q, want suricata", derefString(t, normalized.SourceType, "sourceType"))
	}
	if derefString(t, normalized.SensorID, "sensorId") != "sensor-1" {
		t.Errorf("sensorId = %q, want sensor-1", derefString(t, normalized.SensorID, "sensorId"))
	}
	if normalized.VendorEventID != "vendor-1" || normalized.FlowID != "flow-1" ||
		normalized.AssetRef != "asset-1" || normalized.RuleID != "rule-1" ||
		normalized.RuleVersion != "1.0" || normalized.VendorSeverityRaw != "high" ||
		normalized.TenantID != "tenant-a" {
		t.Errorf("normalized fields not preserved: %+v", normalized)
	}
	if !normalized.EventTimeObserved.Equal(observedTime) || !normalized.EventTimeIngested.Equal(observedTime) {
		t.Errorf("times = %v/%v, want %v", normalized.EventTimeObserved, normalized.EventTimeIngested, observedTime)
	}
}

func TestRedeliveryIsDedupedByRepository(t *testing.T) {
	repository := stubs.NewInMemoryEventRepository()
	service := NewNormalizationService()
	first, _ := service.Normalize(vendorEventForVerdict("drop"))
	redelivered, _ := service.Normalize(vendorEventForVerdict("drop"))

	firstOutcome, err := repository.Save(&first)
	if err != nil {
		t.Fatalf("Save(first): %v", err)
	}
	if !firstOutcome.Stored || firstOutcome.Event.EventID != first.EventID {
		t.Fatalf("first outcome = %+v, want stored first event", firstOutcome)
	}
	redeliveredOutcome, err := repository.Save(&redelivered)
	if err != nil {
		t.Fatalf("Save(redelivered): %v", err)
	}
	if redeliveredOutcome.Stored {
		t.Fatal("redelivered outcome stored = true, want false")
	}
	if redeliveredOutcome.Event.EventID != first.EventID {
		t.Errorf("redelivered event id = %q, want %q", redeliveredOutcome.Event.EventID, first.EventID)
	}
	count, _ := repository.Count()
	if count != 1 {
		t.Errorf("count = %d, want 1", count)
	}
}
