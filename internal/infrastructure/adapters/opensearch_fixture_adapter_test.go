package adapters

import (
	"strings"
	"testing"
	"time"

	"aegis-core/internal/domain"
)

// SYNTHETIC fixture, shape TBD-verify RL06

const loopbackTwoHitsJSON = `{"hits":{"hits":[` +
	`{"_source":{"schemaVersion":"0.1","sourceType":"suricata",` +
	`"sensorId":"suricata","vendorEventId":"987654321",` +
	`"disposition":"PREVENTED","eventId":"evt-1",` +
	`"eventTimeObserved":"2026-12-15T00:00:00Z",` +
	`"eventTimeIngested":"2026-12-15T00:00:00Z","flowId":"flow-1",` +
	`"assetRef":"host-a","ruleId":"2021001","ruleVersion":"2",` +
	`"vendorSeverityRaw":"1","srcIp":"192.0.2.10","dstIp":"198.51.113.20",` +
	`"srcPort":12345,"dstPort":443,"protocol":"tcp"}},` +
	`{"_source":{"schemaVersion":"0.1","sourceType":"suricata",` +
	`"sensorId":"suricata","vendorEventId":"987654322",` +
	`"disposition":"DETECTED","eventId":"evt-2",` +
	`"eventTimeObserved":"2026-12-15T00:01:00Z",` +
	`"eventTimeIngested":"2026-12-15T00:01:00Z","flowId":"flow-1",` +
	`"ruleId":"2021002","severityRaw":"2"}}` +
	`]}}`

func openSearchTestEvent(eventID, tenantID string) domain.NormalizedEvent {
	observed := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	sourceType := "suricata"
	sensorID := "suricata"
	srcPort := 12345
	dstPort := 443
	return domain.NormalizedEvent{
		SchemaVersion:     "0.1",
		SourceType:        &sourceType,
		SensorID:          &sensorID,
		VendorEventID:     "987654321",
		Disposition:       domain.DispositionPrevented,
		EventID:           eventID,
		EventTimeObserved: observed,
		EventTimeIngested: observed,
		FlowID:            "flow-1",
		RuleID:            "2021001",
		RuleVersion:       "2",
		VendorSeverityRaw: "1",
		SrcIP:             "192.0.2.10",
		DstIP:             "198.51.113.20",
		SrcPort:           &srcPort,
		DstPort:           &dstPort,
		Protocol:          "tcp",
		TenantID:          tenantID,
	}
}

func deref(t *testing.T, value *string, label string) string {
	t.Helper()
	if value == nil {
		t.Fatalf("%s = nil, want non-nil", label)
	}
	return *value
}

func TestOpenSearchIndexPutsNonNullFieldsAndReturnsResponseVerbatim(t *testing.T) {
	transport := &adapterFakeTransport{response: "{}"}
	adapter, err := NewOpenSearchFixtureAdapter(transport)
	if err != nil {
		t.Fatalf("NewOpenSearchFixtureAdapter() error = %v", err)
	}
	event := openSearchTestEvent("evt-1", "tenant-a")
	response, err := adapter.IndexEvent(&event)
	if err != nil || response != "{}" {
		t.Fatalf("IndexEvent() = %q, %v; want {}", response, err)
	}
	if transport.method != "PUT" || transport.uri != "/aegis-tenant-a/_doc/evt-1" {
		t.Fatalf("transport = %s %s", transport.method, transport.uri)
	}
	if transport.body == nil {
		t.Fatalf("transport body = nil, want JSON document")
	}
	body := *transport.body
	for _, fragment := range []string{
		`"eventId":"evt-1"`, `"disposition":"PREVENTED"`, `"flowId":"flow-1"`,
		`"tenantId":"tenant-a"`, `"severityRaw":"1"`, `"schemaVersion":"0.1"`,
		`"sourceType":"suricata"`, `"sensorId":"suricata"`, `"vendorEventId":"987654321"`,
		`"ruleId":"2021001"`, `"ruleVersion":"2"`,
	} {
		if !strings.Contains(body, fragment) {
			t.Fatalf("body = %s, want %s", body, fragment)
		}
	}
	for _, absent := range []string{"assetRef", "indicatorRef"} {
		if strings.Contains(body, absent) {
			t.Fatalf("body = %s, want %s omitted", body, absent)
		}
	}
}

func TestOpenSearchSearchPostsTermQueryAndParsesHitsPreservingDispositionAndFlowID(t *testing.T) {
	transport := &adapterFakeTransport{response: loopbackTwoHitsJSON}
	adapter, err := NewOpenSearchFixtureAdapter(transport)
	if err != nil {
		t.Fatalf("NewOpenSearchFixtureAdapter() error = %v", err)
	}
	events, err := adapter.SearchByFlowID("tenant-a", "flow-1")
	if err != nil {
		t.Fatalf("SearchByFlowID() error = %v", err)
	}
	if transport.method != "POST" || transport.uri != "/aegis-tenant-a/_search" {
		t.Fatalf("transport = %s %s", transport.method, transport.uri)
	}
	if transport.body == nil ||
		!strings.Contains(*transport.body, `"flowId":"flow-1"`) ||
		!strings.Contains(*transport.body, `"tenantId":"tenant-a"`) {
		t.Fatalf("body = %v", transport.body)
	}
	if len(events) != 2 {
		t.Fatalf("events len = %d, want 2", len(events))
	}
	first := events[0]
	if first.EventID != "evt-1" || first.Disposition != domain.DispositionPrevented ||
		first.FlowID != "flow-1" || first.AssetRef != "host-a" || first.RuleID != "2021001" ||
		first.VendorSeverityRaw != "1" ||
		!first.EventTimeObserved.Equal(time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)) ||
		first.SrcIP != "192.0.2.10" || first.DstPort == nil || *first.DstPort != 443 {
		t.Fatalf("first = %+v", first)
	}
	if deref(t, first.SourceType, "first.SourceType") != "suricata" {
		t.Fatalf("first.SourceType = %q", *first.SourceType)
	}
	second := events[1]
	if second.EventID != "evt-2" || second.Disposition != domain.DispositionDetected ||
		second.FlowID != "flow-1" || second.VendorSeverityRaw != "2" ||
		second.SrcIP != "" || second.DstPort != nil {
		t.Fatalf("second = %+v", second)
	}
	if second.SourceType == nil || *second.SourceType != "suricata" {
		t.Fatalf("second.SourceType = %v", second.SourceType)
	}
}

func TestOpenSearchMalformedSearchResponseIsQuarantined(t *testing.T) {
	cases := []struct {
		name     string
		response string
		fragment string
	}{
		{"malformed", "{not json", "malformed OpenSearch search response JSON"},
		{"nil", "", "OpenSearch search response must not be null"},
		{"array", "[]", "OpenSearch search response must be a JSON object"},
		{"blank", "   ", "OpenSearch search response must be a JSON object"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			adapter, err := NewOpenSearchFixtureAdapter(&adapterFakeTransport{response: tc.response})
			if err != nil {
				t.Fatalf("NewOpenSearchFixtureAdapter() error = %v", err)
			}
			_, err = adapter.SearchByFlowID("tenant-a", "flow-1")
			if !domain.IsQuarantine(err) || !strings.Contains(err.Error(), tc.fragment) {
				t.Fatalf("SearchByFlowID() error = %v, want quarantine %q", err, tc.fragment)
			}
		})
	}
}

func TestOpenSearchTolerantHitsParsingDefaults(t *testing.T) {
	response := `{"hits":{"hits":[` +
		`{"_source":{"eventId":"evt-x","disposition":"weird","severityRaw":"7","srcPort":"8443"}},` +
		`{"_source":{"eventId":"evt-y","disposition":null,"eventTimeObserved":"not-a-time"}},` +
		`"not-an-object",{"no_source":true}` +
		`]}}`
	adapter, err := NewOpenSearchFixtureAdapter(&adapterFakeTransport{response: response})
	if err != nil {
		t.Fatalf("NewOpenSearchFixtureAdapter() error = %v", err)
	}
	events, err := adapter.SearchByFlowID("tenant-a", "flow-1")
	if err != nil {
		t.Fatalf("SearchByFlowID() error = %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("events len = %d, want 2", len(events))
	}
	if events[0].Disposition != domain.DispositionUnresolved || events[0].VendorSeverityRaw != "7" ||
		events[0].SrcPort == nil || *events[0].SrcPort != 8443 || events[0].SourceType != nil {
		t.Fatalf("first = %+v", events[0])
	}
	if events[1].Disposition != domain.DispositionUnresolved ||
		events[1].VendorSeverityRaw != "" || !events[1].EventTimeObserved.IsZero() {
		t.Fatalf("second = %+v", events[1])
	}
}

func TestOpenSearchMissingHitsYieldEmptyList(t *testing.T) {
	for _, response := range []string{"{}", `{"hits":"nope"}`, `{"hits":{"hits":{}}}`} {
		adapter, err := NewOpenSearchFixtureAdapter(&adapterFakeTransport{response: response})
		if err != nil {
			t.Fatalf("NewOpenSearchFixtureAdapter() error = %v", err)
		}
		events, err := adapter.SearchByFlowID("tenant-a", "flow-1")
		if err != nil || len(events) != 0 {
			t.Fatalf("SearchByFlowID(%s) = %+v, %v; want empty", response, events, err)
		}
	}
}

func TestOpenSearchSameEventIDInDifferentTenantsProducesDifferentURIs(t *testing.T) {
	transport := &adapterFakeTransport{response: "{}"}
	adapter, err := NewOpenSearchFixtureAdapter(transport)
	if err != nil {
		t.Fatalf("NewOpenSearchFixtureAdapter() error = %v", err)
	}
	first := openSearchTestEvent("evt-1", "tenant-a")
	if _, err := adapter.IndexEvent(&first); err != nil {
		t.Fatalf("IndexEvent(tenant-a) error = %v", err)
	}
	firstURI := transport.uri
	second := openSearchTestEvent("evt-1", "tenant-b")
	if _, err := adapter.IndexEvent(&second); err != nil {
		t.Fatalf("IndexEvent(tenant-b) error = %v", err)
	}
	if firstURI != "/aegis-tenant-a/_doc/evt-1" || transport.uri != "/aegis-tenant-b/_doc/evt-1" {
		t.Fatalf("uris = %q / %q", firstURI, transport.uri)
	}
}

func TestOpenSearchTenantIDIsSanitizedForIndexName(t *testing.T) {
	transport := &adapterFakeTransport{response: "{}"}
	adapter, err := NewOpenSearchFixtureAdapter(transport)
	if err != nil {
		t.Fatalf("NewOpenSearchFixtureAdapter() error = %v", err)
	}
	event := openSearchTestEvent("evt-1", "Tenant_A.1")
	if _, err := adapter.IndexEvent(&event); err != nil {
		t.Fatalf("IndexEvent() error = %v", err)
	}
	if transport.uri != "/aegis-tenant-a-1/_doc/evt-1" {
		t.Fatalf("uri = %q", transport.uri)
	}
	if transport.body == nil || !strings.Contains(*transport.body, `"tenantId":"Tenant_A.1"`) {
		t.Fatalf("body = %v", transport.body)
	}
}

func TestOpenSearchBlankTenantIsRejectedForIndexAndSearch(t *testing.T) {
	transport := &adapterFakeTransport{response: "{}"}
	adapter, err := NewOpenSearchFixtureAdapter(transport)
	if err != nil {
		t.Fatalf("NewOpenSearchFixtureAdapter() error = %v", err)
	}
	blankTenant := openSearchTestEvent("evt-1", " ")
	underscoreTenant := openSearchTestEvent("evt-1", "___")
	nilTenant := openSearchTestEvent("evt-1", "")
	cases := []struct {
		event *domain.NormalizedEvent
		msg   string
	}{
		{&blankTenant, "tenantId must not be blank"},
		{&nilTenant, "tenantId must not be blank"},
		{&underscoreTenant, "tenantId must not be blank after sanitization"},
		{nil, "event must not be null"},
	}
	for _, tc := range cases {
		_, err := adapter.IndexEvent(tc.event)
		if !domain.IsValidationError(err) || err.Error() != tc.msg {
			t.Fatalf("IndexEvent() error = %v, want %q", err, tc.msg)
		}
	}
	if _, err := adapter.SearchByFlowID(" ", "flow-1"); !domain.IsValidationError(err) ||
		err.Error() != "tenantId must not be blank" {
		t.Fatalf("SearchByFlowID(blank tenant) error = %v", err)
	}
	if _, err := adapter.SearchByFlowID("___", "flow-1"); !domain.IsValidationError(err) ||
		err.Error() != "tenantId must not be blank after sanitization" {
		t.Fatalf("SearchByFlowID(underscore tenant) error = %v", err)
	}
	if _, err := adapter.SearchByFlowID("tenant-a", " "); !domain.IsValidationError(err) ||
		err.Error() != "flowId must not be blank" {
		t.Fatalf("SearchByFlowID(blank flow) error = %v", err)
	}
	if transport.calls != 0 {
		t.Fatalf("transport calls = %d, want 0", transport.calls)
	}
}

func TestOpenSearchConstructorRejectsNilTransport(t *testing.T) {
	if _, err := NewOpenSearchFixtureAdapter(nil); !domain.IsValidationError(err) ||
		err.Error() != "transport must not be null" {
		t.Fatalf("NewOpenSearchFixtureAdapter(nil) error = %v", err)
	}
}
