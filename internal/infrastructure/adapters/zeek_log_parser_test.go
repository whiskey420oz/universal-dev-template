package adapters

import (
	"testing"
	"time"

	"aegis-core/internal/application"
	"aegis-core/internal/domain"
)

// SYNTHETIC fixture, shape TBD-verify RL06

const zeekConn = `{"ts":1765785600.25,"uid":"C12345AbCdef","conn_state":"SF",` +
	`"id":{"orig_h":"192.0.2.10","resp_h":"198.51.113.20","orig_p":12345,` +
	`"resp_p":443,"proto":"tcp"},"service":"ssl"}`

func TestZeekConnMapsTupleProtoAndUIDWithNullVerdict(t *testing.T) {
	parser, err := NewZeekLogParser("tenant-a")
	if err != nil {
		t.Fatalf("NewZeekLogParser: %v", err)
	}
	event, err := parser.Parse(zeekConn)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if event.TenantID != "tenant-a" {
		t.Errorf("tenantId = %q, want tenant-a", event.TenantID)
	}
	if event.SourceType != "zeek" || event.SensorID != "zeek" {
		t.Errorf("source/sensor = %q/%q, want zeek/zeek", event.SourceType, event.SensorID)
	}
	if event.VendorEventID != "C12345AbCdef" || event.FlowID != "C12345AbCdef" {
		t.Errorf("ids = %q/%q, want C12345AbCdef", event.VendorEventID, event.FlowID)
	}
	wantTime := time.Date(2025, 12, 15, 8, 0, 0, 250000000, time.UTC)
	if !event.ObservedAt.Equal(wantTime) {
		t.Errorf("observedAt = %v, want %v", event.ObservedAt, wantTime)
	}
	if event.VerdictAction != "" || event.RuleID != "" || event.RuleVersion != "" || event.SeverityRaw != "" || event.AssetRef != "" || event.IndicatorRef != "" {
		t.Errorf("zeek verdict/rule fields must be absent: %+v", event)
	}
	if event.SrcIP != "192.0.2.10" || event.DstIP != "198.51.113.20" {
		t.Errorf("ips = %q/%q", event.SrcIP, event.DstIP)
	}
	mustPort(t, event.SrcPort, 12345, "srcPort")
	mustPort(t, event.DstPort, 443, "dstPort")
	if event.Protocol != "tcp" {
		t.Errorf("protocol = %q, want tcp", event.Protocol)
	}
}

func TestZeekConnPipelineNormalizesToUnresolvedWithTuplePreserved(t *testing.T) {
	parser, _ := NewZeekLogParser("tenant-a")
	vendor, err := parser.Parse(zeekConn)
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
	if normalized.SourceType == nil || *normalized.SourceType != "zeek" {
		t.Errorf("sourceType = %v, want zeek", normalized.SourceType)
	}
	if normalized.VendorEventID != "C12345AbCdef" || normalized.FlowID != "C12345AbCdef" {
		t.Errorf("ids = %q/%q", normalized.VendorEventID, normalized.FlowID)
	}
	wantTime := time.Date(2025, 12, 15, 8, 0, 0, 250000000, time.UTC)
	if !normalized.EventTimeObserved.Equal(wantTime) {
		t.Errorf("eventTimeObserved = %v, want %v", normalized.EventTimeObserved, wantTime)
	}
	if normalized.SrcIP != "192.0.2.10" || normalized.DstIP != "198.51.113.20" {
		t.Errorf("ips = %q/%q", normalized.SrcIP, normalized.DstIP)
	}
	mustPort(t, normalized.SrcPort, 12345, "srcPort")
	mustPort(t, normalized.DstPort, 443, "dstPort")
	if normalized.Protocol != "tcp" {
		t.Errorf("protocol = %q, want tcp", normalized.Protocol)
	}
}

func TestZeekMalformedJSONAndMissingTsAreQuarantined(t *testing.T) {
	parser, _ := NewZeekLogParser("tenant-a")
	for _, line := range []string{"{not json", "[1,2,3]", `{"uid":"C12345AbCdef"}`, `{"ts":"1765785600","uid":"u"}`} {
		if _, err := parser.Parse(line); !domain.IsQuarantine(err) {
			t.Errorf("Parse(%q) error = %v, want quarantine error", line, err)
		}
	}
}

func TestZeekParserRequiresTenant(t *testing.T) {
	if _, err := NewZeekLogParser(""); err == nil {
		t.Fatal("NewZeekLogParser(blank) succeeded, want error")
	}
}
