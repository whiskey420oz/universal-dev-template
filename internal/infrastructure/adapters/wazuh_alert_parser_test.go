package adapters

import (
	"testing"
	"time"

	"aegis-core/internal/application"
	"aegis-core/internal/domain"
)

// SYNTHETIC fixtures, shape TBD-verify RL06

const wazuhAlert = `{"timestamp":"2026-12-15T00:00:00Z","agent":{"id":"007","name":"host-a"},` +
	`"rule":{"id":"1001","level":7,"description":"synthetic description"},` +
	`"data":{"srcip":"192.0.2.10"}}`

const wazuhAlertWithID = `{"id":"wazuh-alert-1","timestamp":"2026-12-15T00:01:00+00:00",` +
	`"agent":{"name":"host-b"},"rule":{"id":1002,"level":"high"}}`

func TestWazuhAlertMapsAgentRuleAndSeverityWithNullVerdict(t *testing.T) {
	parser, err := NewWazuhAlertParser("tenant-a")
	if err != nil {
		t.Fatalf("NewWazuhAlertParser: %v", err)
	}
	event, err := parser.Parse(wazuhAlert)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if event.TenantID != "tenant-a" || event.SourceType != "wazuh" {
		t.Errorf("tenant/source = %q/%q, want tenant-a/wazuh", event.TenantID, event.SourceType)
	}
	if event.SensorID != "007" {
		t.Errorf("sensorId = %q, want 007", event.SensorID)
	}
	if event.VendorEventID != "007-2026-12-15T00:00:00Z" {
		t.Errorf("vendorEventId = %q, want 007-2026-12-15T00:00:00Z", event.VendorEventID)
	}
	wantTime := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	if !event.ObservedAt.Equal(wantTime) {
		t.Errorf("observedAt = %v, want %v", event.ObservedAt, wantTime)
	}
	if event.VerdictAction != "" {
		t.Errorf("verdictAction = %q, want empty", event.VerdictAction)
	}
	if event.AssetRef != "007" {
		t.Errorf("assetRef = %q, want 007", event.AssetRef)
	}
	if event.RuleID != "1001" || event.RuleVersion != "" || event.SeverityRaw != "7" {
		t.Errorf("rule/rev/severity = %q/%q/%q, want 1001//7", event.RuleID, event.RuleVersion, event.SeverityRaw)
	}
	if event.FlowID != "" || event.SrcIP != "" || event.DstIP != "" || event.SrcPort != nil ||
		event.DstPort != nil || event.Protocol != "" || event.IndicatorRef != "" {
		t.Errorf("flow/tuple/indicator fields must be absent: %+v", event)
	}
}

func TestWazuhAlertPipelineNormalizesToUnresolvedWithAssetRuleAndSeverity(t *testing.T) {
	parser, _ := NewWazuhAlertParser("tenant-a")
	vendor, err := parser.Parse(wazuhAlert)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	normalized, err := application.NewNormalizationService().Normalize(vendor)
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if normalized.Disposition != domain.DispositionUnresolved {
		t.Errorf("disposition = %q, want UNRESOLVED", normalized.Disposition)
	}
	if normalized.SourceType == nil || *normalized.SourceType != "wazuh" {
		t.Errorf("sourceType = %v, want wazuh", normalized.SourceType)
	}
	if normalized.SensorID == nil || *normalized.SensorID != "007" {
		t.Errorf("sensorId = %v, want 007", normalized.SensorID)
	}
	if normalized.AssetRef != "007" || normalized.RuleID != "1001" || normalized.VendorSeverityRaw != "7" {
		t.Errorf("asset/rule/severity = %q/%q/%q", normalized.AssetRef, normalized.RuleID, normalized.VendorSeverityRaw)
	}
}

func TestWazuhTopLevelIDWinsAndOffsetTimestampAndAgentNameFallbackApply(t *testing.T) {
	parser, _ := NewWazuhAlertParser("tenant-a")
	event, err := parser.Parse(wazuhAlertWithID)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if event.VendorEventID != "wazuh-alert-1" {
		t.Errorf("vendorEventId = %q, want wazuh-alert-1", event.VendorEventID)
	}
	if event.SensorID != "wazuh" {
		t.Errorf("sensorId = %q, want wazuh", event.SensorID)
	}
	wantTime := time.Date(2026, 12, 15, 0, 1, 0, 0, time.UTC)
	if !event.ObservedAt.Equal(wantTime) {
		t.Errorf("observedAt = %v, want %v", event.ObservedAt, wantTime)
	}
	if event.AssetRef != "host-b" {
		t.Errorf("assetRef = %q, want host-b", event.AssetRef)
	}
	if event.RuleID != "1002" || event.SeverityRaw != "high" {
		t.Errorf("rule/severity = %q/%q, want 1002/high", event.RuleID, event.SeverityRaw)
	}
}

func TestWazuhMalformedJSONAndMissingTimestampAreQuarantined(t *testing.T) {
	parser, _ := NewWazuhAlertParser("tenant-a")
	for _, line := range []string{
		"{not json",
		"[1,2,3]",
		`{"agent":{"id":"007"},"rule":{"id":"1001"}}`,
		`{"timestamp":"not-a-time"}`,
	} {
		if _, err := parser.Parse(line); !domain.IsQuarantine(err) {
			t.Errorf("Parse(%q) error = %v, want quarantine error", line, err)
		}
	}
}

func TestWazuhParserRequiresTenant(t *testing.T) {
	if _, err := NewWazuhAlertParser(" "); err == nil {
		t.Fatal("NewWazuhAlertParser(blank) succeeded, want error")
	}
}
