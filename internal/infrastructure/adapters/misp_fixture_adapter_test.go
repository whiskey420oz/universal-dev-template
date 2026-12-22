package adapters

import (
	"strings"
	"testing"
	"time"

	"aegis-core/internal/application"
	"aegis-core/internal/domain"
)

// SYNTHETIC fixture, shape TBD-verify RL06

var mispNow = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

const mispTwoAttributesJSON = `{"Attribute":[` +
	`{"uuid":"11111111-1111-1111-1111-111111111111","type":"ip-dst",` +
	`"value":"203.0.113.10","timestamp":"1765785600","to_ids":true},` +
	`{"uuid":"22222222-2222-2222-2222-222222222222","type":"domain",` +
	`"value":"example.test","timestamp":1765785600,"to_ids":false}` +
	`]}`

type adapterFakeTransport struct {
	response string
	err      error
	calls    int
	method   string
	uri      string
	body     *string
}

func (f *adapterFakeTransport) Send(method, uri string, body *string) (string, error) {
	f.calls++
	f.method = method
	f.uri = uri
	f.body = body
	if f.err != nil {
		return "", f.err
	}
	return f.response, nil
}

func TestMispFixtureFetchParsesAttributesWithFixtureProvenance(t *testing.T) {
	transport := &adapterFakeTransport{response: mispTwoAttributesJSON}
	adapter, err := NewMispFixtureAdapter(transport)
	if err != nil {
		t.Fatalf("NewMispFixtureAdapter() error = %v", err)
	}
	indicators, err := adapter.FetchIndicators(mispNow)
	if err != nil {
		t.Fatalf("FetchIndicators() error = %v", err)
	}
	if transport.method != "GET" || transport.uri != "/attributes" || transport.body != nil {
		t.Fatalf("transport = %+v", transport)
	}
	if len(indicators) != 2 {
		t.Fatalf("indicators len = %d, want 2", len(indicators))
	}
	first := indicators[0]
	if first.IndicatorID != "misp-11111111-1111-1111-1111-111111111111" ||
		first.SourceRecordID != "11111111-1111-1111-1111-111111111111" ||
		first.Type != "ip-dst" || first.Value != "203.0.113.10" ||
		first.SourceFeed != "misp-fixture" || !first.FetchedAt.Equal(mispNow) ||
		!first.ValidUntil.IsZero() || first.Revoked || first.TenantID != domain.GlobalTenantID {
		t.Fatalf("first = %+v", first)
	}
	second := indicators[1]
	if second.SourceRecordID != "22222222-2222-2222-2222-222222222222" ||
		second.Type != "domain" || second.Value != "example.test" || second.Revoked {
		t.Fatalf("second = %+v", second)
	}
}

func TestMispFetchedIndicatorsAreFreshInThreatIntelServiceWithinTTL(t *testing.T) {
	adapter, err := NewMispFixtureAdapter(&adapterFakeTransport{response: mispTwoAttributesJSON})
	if err != nil {
		t.Fatalf("NewMispFixtureAdapter() error = %v", err)
	}
	indicators, err := adapter.FetchIndicators(mispNow)
	if err != nil {
		t.Fatalf("FetchIndicators() error = %v", err)
	}
	service := application.NewThreatIntelService(24 * time.Hour)
	stored, err := service.Refresh(indicators)
	if err != nil || stored != 2 {
		t.Fatalf("Refresh() = %d, %v; want 2", stored, err)
	}
	first, found, err := service.Lookup("ip-dst", "203.0.113.10", "tenant-a", mispNow)
	if err != nil || !found || first.State != domain.IntelStateFresh {
		t.Fatalf("first lookup = %+v, %v, %v", first, found, err)
	}
	second, found, err := service.Lookup("domain", "example.test", "tenant-a", mispNow.Add(time.Hour))
	if err != nil || !found || second.State != domain.IntelStateFresh {
		t.Fatalf("second lookup = %+v, %v, %v", second, found, err)
	}
}

func TestMispEntriesMissingTypeOrValueAreSkipped(t *testing.T) {
	response := `{"Attribute":[` +
		`{"uuid":"33333333-3333-3333-3333-333333333333","type":"ip-dst"},` +
		`{"uuid":"44444444-4444-4444-4444-444444444444","value":"203.0.113.11"}` +
		`]}`
	adapter, err := NewMispFixtureAdapter(&adapterFakeTransport{response: response})
	if err != nil {
		t.Fatalf("NewMispFixtureAdapter() error = %v", err)
	}
	indicators, err := adapter.FetchIndicators(mispNow)
	if err != nil || len(indicators) != 0 {
		t.Fatalf("FetchIndicators() = %+v, %v; want empty", indicators, err)
	}
}

func TestMispMalformedNonObjectAndNilResponsesAreQuarantined(t *testing.T) {
	cases := []struct {
		name     string
		response string
		fragment string
	}{
		{"malformed", "{not json", "malformed MISP attributes response JSON"},
		{"nil", "", "MISP attributes response must not be null"},
		{"array", "[]", "MISP attributes response must be a JSON object"},
		{"blank", "   ", "MISP attributes response must be a JSON object"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			adapter, err := NewMispFixtureAdapter(&adapterFakeTransport{response: tc.response})
			if err != nil {
				t.Fatalf("NewMispFixtureAdapter() error = %v", err)
			}
			_, err = adapter.FetchIndicators(mispNow)
			if !domain.IsQuarantine(err) || !strings.Contains(err.Error(), tc.fragment) {
				t.Fatalf("FetchIndicators() error = %v, want quarantine %q", err, tc.fragment)
			}
		})
	}
}

func TestMispMissingAttributeArrayYieldsEmptyList(t *testing.T) {
	for _, response := range []string{"{}", `{"Attribute":"nope"}`} {
		adapter, err := NewMispFixtureAdapter(&adapterFakeTransport{response: response})
		if err != nil {
			t.Fatalf("NewMispFixtureAdapter() error = %v", err)
		}
		indicators, err := adapter.FetchIndicators(mispNow)
		if err != nil || len(indicators) != 0 {
			t.Fatalf("FetchIndicators(%s) = %+v, %v; want empty", response, indicators, err)
		}
	}
}

func TestMispConstructorRejectsNilTransport(t *testing.T) {
	if _, err := NewMispFixtureAdapter(nil); !domain.IsValidationError(err) || err.Error() != "transport must not be null" {
		t.Fatalf("NewMispFixtureAdapter(nil) error = %v", err)
	}
}

func TestMispTransportErrorPropagates(t *testing.T) {
	transportErr := domain.NewStateError("http 500")
	adapter, err := NewMispFixtureAdapter(&adapterFakeTransport{err: transportErr})
	if err != nil {
		t.Fatalf("NewMispFixtureAdapter() error = %v", err)
	}
	if _, err := adapter.FetchIndicators(mispNow); err == nil || !domain.IsStateError(err) {
		t.Fatalf("FetchIndicators() error = %v, want transport state error", err)
	}
}
