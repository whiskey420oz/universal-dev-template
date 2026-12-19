package adapters

import (
	"strings"
	"testing"
	"time"

	"aegis-core/internal/application"
	"aegis-core/internal/domain"
)

// SYNTHETIC fixture, shape TBD-verify RL06

const blockedAlert = `{"timestamp":"2026-12-15T00:00:00+00:00","event_type":"alert",` +
	`"src_ip":"192.0.2.10","dest_ip":"198.51.113.20","src_port":12345,` +
	`"dest_port":443,"protocol":"TCP","flow_id":987654321,` +
	`"community_id":"1:abc123communityid",` +
	`"alert":{"action":"blocked","signature_id":2021001,"rev":2,"severity":1}}`

const allowedAlert = `{"timestamp":"2026-12-15T00:01:00+00:00","event_type":"alert",` +
	`"src_ip":"192.0.2.10","dest_ip":"198.51.113.20","src_port":12346,` +
	`"dest_port":80,"protocol":"TCP","flow_id":987654322,` +
	`"community_id":"1:def456communityid",` +
	`"alert":{"action":"allowed","signature_id":2021002,"rev":3,"severity":2}}`

const flowEvent = `{"timestamp":"2026-12-15T00:02:00+00:00","event_type":"flow",` +
	`"src_ip":"192.0.2.10","dest_ip":"198.51.113.20","src_port":12347,` +
	`"dest_port":53,"protocol":"UDP","flow_id":111222333,` +
	`"community_id":"1:flowcommunityid","flow":{"pkts_toserver":1}}`

const nestedAlertTuple = `{"timestamp":"2026-12-15T00:03:00+00:00","event_type":"alert",` +
	`"flow_id":"flow-text-1","community_id":"1:nestedcommunityid",` +
	`"alert":{"action":"dropped","signature_id":"sig-9","rev":"7",` +
	`"severity":"high","src_ip":"203.0.113.5","dest_ip":"198.51.113.99",` +
	`"src_port":5555,"dest_port":22,"protocol":"TCP"}}`

func mustPort(t *testing.T, port *int, want int, label string) {
	t.Helper()
	if port == nil {
		t.Fatalf("%s = nil, want %d", label, want)
	}
	if *port != want {
		t.Fatalf("%s = %d, want %d", label, *port, want)
	}
}

func TestBlockedAlertMapsToDropWithTupleRuleAndFlowIDs(t *testing.T) {
	parser, err := NewSuricataEveParser("tenant-a")
	if err != nil {
		t.Fatalf("NewSuricataEveParser: %v", err)
	}
	event, err := parser.Parse(blockedAlert)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if event.TenantID != "tenant-a" {
		t.Errorf("tenantId = %q, want tenant-a", event.TenantID)
	}
	if event.SourceType != "suricata" || event.SensorID != "suricata" {
		t.Errorf("source/sensor = %q/%q, want suricata/suricata", event.SourceType, event.SensorID)
	}
	if event.VendorEventID != "987654321" {
		t.Errorf("vendorEventId = %q, want 987654321", event.VendorEventID)
	}
	if !event.ObservedAt.Equal(time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("observedAt = %v, want 2026-12-15T00:00:00Z", event.ObservedAt)
	}
	if event.VerdictAction != "drop" {
		t.Errorf("verdictAction = %q, want drop", event.VerdictAction)
	}
	if event.FlowID != "1:abc123communityid" {
		t.Errorf("flowId = %q, want 1:abc123communityid", event.FlowID)
	}
	if event.RuleID != "2021001" || event.RuleVersion != "2" || event.SeverityRaw != "1" {
		t.Errorf("rule/rev/severity = %q/%q/%q, want 2021001/2/1", event.RuleID, event.RuleVersion, event.SeverityRaw)
	}
	if event.AssetRef != "" || event.IndicatorRef != "" {
		t.Errorf("assetRef/indicatorRef = %q/%q, want empty", event.AssetRef, event.IndicatorRef)
	}
	if event.SrcIP != "192.0.2.10" || event.DstIP != "198.51.113.20" {
		t.Errorf("src/dst = %q/%q", event.SrcIP, event.DstIP)
	}
	mustPort(t, event.SrcPort, 12345, "srcPort")
	mustPort(t, event.DstPort, 443, "dstPort")
	if event.Protocol != "TCP" {
		t.Errorf("protocol = %q, want TCP", event.Protocol)
	}
}

func TestBlockedAlertPipelineNormalizesToPreventedWithTuplePreserved(t *testing.T) {
	parser, _ := NewSuricataEveParser("tenant-a")
	vendor, err := parser.Parse(blockedAlert)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	normalized, err := application.NewNormalizationService().Normalize(vendor)
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if normalized.Disposition != domain.DispositionPrevented {
		t.Errorf("disposition = %q, want PREVENTED", normalized.Disposition)
	}
	if normalized.VendorEventID != "987654321" || normalized.FlowID != "1:abc123communityid" || normalized.RuleID != "2021001" {
		t.Errorf("normalized fields = %q/%q/%q", normalized.VendorEventID, normalized.FlowID, normalized.RuleID)
	}
	if normalized.SrcIP != "192.0.2.10" || normalized.DstIP != "198.51.113.20" {
		t.Errorf("normalized tuple ips = %q/%q", normalized.SrcIP, normalized.DstIP)
	}
	mustPort(t, normalized.SrcPort, 12345, "normalized srcPort")
	mustPort(t, normalized.DstPort, 443, "normalized dstPort")
	if normalized.Protocol != "tcp" {
		t.Errorf("protocol = %q, want tcp (lower-cased by normalization for COR-2)", normalized.Protocol)
	}
}

func TestAllowedAlertMapsToAllowAndNormalizesToAllowed(t *testing.T) {
	parser, _ := NewSuricataEveParser("tenant-a")
	event, err := parser.Parse(allowedAlert)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if event.VerdictAction != "allow" {
		t.Errorf("verdictAction = %q, want allow", event.VerdictAction)
	}
	normalized, err := application.NewNormalizationService().Normalize(event)
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if normalized.Disposition != domain.DispositionAllowed {
		t.Errorf("disposition = %q, want ALLOWED", normalized.Disposition)
	}
	if normalized.VendorEventID != "987654322" || normalized.FlowID != "1:def456communityid" {
		t.Errorf("normalized ids = %q/%q", normalized.VendorEventID, normalized.FlowID)
	}
}

func TestDroppedAndRejectActionsAlsoMapToDrop(t *testing.T) {
	parser, _ := NewSuricataEveParser("tenant-a")
	for _, action := range []string{"dropped", "reject"} {
		line := strings.Replace(blockedAlert, `"blocked"`, `"`+action+`"`, 1)
		event, err := parser.Parse(line)
		if err != nil {
			t.Fatalf("Parse(%s): %v", action, err)
		}
		if event.VerdictAction != "drop" {
			t.Errorf("action=%s verdictAction = %q, want drop", action, event.VerdictAction)
		}
	}
}

func TestFlowEventWithoutAlertIsObservationalNullVerdictAndUnresolved(t *testing.T) {
	parser, _ := NewSuricataEveParser("tenant-a")
	event, err := parser.Parse(flowEvent)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if event.VerdictAction != "" || event.RuleID != "" || event.RuleVersion != "" || event.SeverityRaw != "" {
		t.Errorf("flow event verdict/rule fields = %q/%q/%q/%q, want empty", event.VerdictAction, event.RuleID, event.RuleVersion, event.SeverityRaw)
	}
	if event.VendorEventID != "111222333" || event.FlowID != "1:flowcommunityid" {
		t.Errorf("flow event ids = %q/%q", event.VendorEventID, event.FlowID)
	}
	normalized, err := application.NewNormalizationService().Normalize(event)
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if normalized.Disposition != domain.DispositionUnresolved {
		t.Errorf("disposition = %q, want UNRESOLVED", normalized.Disposition)
	}
	if normalized.SrcIP != "192.0.2.10" || normalized.DstIP != "198.51.113.20" {
		t.Errorf("normalized ips = %q/%q", normalized.SrcIP, normalized.DstIP)
	}
	mustPort(t, normalized.SrcPort, 12347, "normalized srcPort")
	mustPort(t, normalized.DstPort, 53, "normalized dstPort")
	if normalized.Protocol != "udp" {
		t.Errorf("protocol = %q, want udp", normalized.Protocol)
	}
}

func TestNestedAlertTupleIsUsedWhenTopLevelTupleAbsent(t *testing.T) {
	parser, _ := NewSuricataEveParser("tenant-a")
	event, err := parser.Parse(nestedAlertTuple)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if event.VerdictAction != "drop" {
		t.Errorf("verdictAction = %q, want drop", event.VerdictAction)
	}
	if event.VendorEventID != "flow-text-1" {
		t.Errorf("vendorEventId = %q, want flow-text-1", event.VendorEventID)
	}
	if event.RuleID != "sig-9" || event.RuleVersion != "7" || event.SeverityRaw != "high" {
		t.Errorf("rule/rev/severity = %q/%q/%q", event.RuleID, event.RuleVersion, event.SeverityRaw)
	}
	if event.SrcIP != "203.0.113.5" || event.DstIP != "198.51.113.99" {
		t.Errorf("ips = %q/%q", event.SrcIP, event.DstIP)
	}
	mustPort(t, event.SrcPort, 5555, "srcPort")
	mustPort(t, event.DstPort, 22, "dstPort")
	if event.Protocol != "TCP" {
		t.Errorf("protocol = %q, want TCP", event.Protocol)
	}
}

func TestMalformedJSONAndMissingTimestampAreQuarantined(t *testing.T) {
	parser, _ := NewSuricataEveParser("tenant-a")
	for _, line := range []string{"{not json", "[1,2,3]", `{"event_type":"alert","flow_id":1}`} {
		if _, err := parser.Parse(line); !domain.IsQuarantine(err) {
			t.Errorf("Parse(%q) error = %v, want quarantine error", line, err)
		}
	}
}

func TestSuricataParserRequiresTenant(t *testing.T) {
	if _, err := NewSuricataEveParser("  "); err == nil {
		t.Fatal("NewSuricataEveParser(blank) succeeded, want error")
	}
}
