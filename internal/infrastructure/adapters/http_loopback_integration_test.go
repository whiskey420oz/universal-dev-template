package adapters

import (
	"strings"
	"testing"
	"time"

	"aegis-core/internal/application"
	"aegis-core/internal/domain"
)

// SYNTHETIC fixture, shape TBD-verify RL06

var loopbackNow = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

func TestMispOverLoopbackFeedsThreatIntelServiceAsFresh(t *testing.T) {
	server := newRecordingHTTPServer(t)
	transport, err := NewHTTPTransport(server.server.URL)
	if err != nil {
		t.Fatalf("NewHTTPTransport() error = %v", err)
	}
	adapter, err := NewMispFixtureAdapter(transport)
	if err != nil {
		t.Fatalf("NewMispFixtureAdapter() error = %v", err)
	}
	indicators, err := adapter.FetchIndicators(loopbackNow)
	if err != nil {
		t.Fatalf("FetchIndicators() error = %v", err)
	}
	if len(indicators) != 2 {
		t.Fatalf("indicators len = %d, want 2", len(indicators))
	}
	recorded := server.last(t)
	if recorded.method != "GET" || recorded.path != "/attributes" {
		t.Fatalf("recorded = %+v", recorded)
	}
	service := application.NewThreatIntelService(24 * time.Hour)
	refreshed, err := service.Refresh(indicators)
	if err != nil || refreshed != 2 {
		t.Fatalf("Refresh() = %d, %v; want 2", refreshed, err)
	}
	for _, indicator := range indicators {
		lookup, found, err := service.Lookup(indicator.Type, indicator.Value, domain.GlobalTenantID, loopbackNow)
		if err != nil || !found || lookup.State != domain.IntelStateFresh {
			t.Fatalf("Lookup(%s, %s) = %+v, %v, %v", indicator.Type, indicator.Value, lookup, found, err)
		}
	}
}

func TestOpenSearchIndexAndSearchOverLoopback(t *testing.T) {
	server := newRecordingHTTPServer(t)
	transport, err := NewHTTPTransport(server.server.URL)
	if err != nil {
		t.Fatalf("NewHTTPTransport() error = %v", err)
	}
	adapter, err := NewOpenSearchFixtureAdapter(transport)
	if err != nil {
		t.Fatalf("NewOpenSearchFixtureAdapter() error = %v", err)
	}
	event := openSearchTestEvent("evt-1", "tenant-a")
	response, err := adapter.IndexEvent(&event)
	if err != nil || response != "{}" {
		t.Fatalf("IndexEvent() = %q, %v; want {}", response, err)
	}
	recorded := server.last(t)
	if recorded.method != "PUT" || recorded.path != "/aegis-tenant-a/_doc/evt-1" {
		t.Fatalf("index request = %+v", recorded)
	}
	if !strings.Contains(recorded.body, `"tenantId":"tenant-a"`) ||
		!strings.Contains(recorded.body, `"disposition":"PREVENTED"`) {
		t.Fatalf("index body = %s", recorded.body)
	}
	events, err := adapter.SearchByFlowID("tenant-a", "flow-1")
	if err != nil {
		t.Fatalf("SearchByFlowID() error = %v", err)
	}
	recorded = server.last(t)
	if recorded.method != "POST" || recorded.path != "/aegis-tenant-a/_search" {
		t.Fatalf("search request = %+v", recorded)
	}
	if len(events) != 2 {
		t.Fatalf("events len = %d, want 2", len(events))
	}
	if events[0].EventID != "evt-1" || events[0].Disposition != domain.DispositionPrevented ||
		events[0].FlowID != "flow-1" {
		t.Fatalf("first = %+v", events[0])
	}
	if events[1].EventID != "evt-2" || events[1].Disposition != domain.DispositionDetected {
		t.Fatalf("second = %+v", events[1])
	}
}
