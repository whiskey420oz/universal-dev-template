package application

import (
	"reflect"
	"testing"
	"time"

	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/adapters"
	"aegis-core/internal/infrastructure/stubs"
)

// Ported from Java GoldenPathIntegrationTest core slice (M1): blocked Suricata
// EVE + Zeek conn for the same 5-tuple -> ingestion -> COR-2 (flowIds differ) ->
// corroborated-prevented incident input. Incident/report lifecycle steps are
// M2 scope. Fixtures are SYNTHETIC (shapes TBD-verify RL06), verbatim from the
// Java golden-path test.
const (
	goldenEVEBlockedAlert = `{"timestamp":"2026-12-15T00:00:00+00:00","event_type":"alert",` +
		`"src_ip":"192.0.2.10","dest_ip":"198.51.113.20","src_port":12345,` +
		`"dest_port":443,"protocol":"TCP","flow_id":987654321,` +
		`"community_id":"1:abc123communityid",` +
		`"alert":{"action":"blocked","signature_id":2021001,"rev":2,"severity":1}}`

	// Zeek ts is rebased to T+30s (2026-12-15T00:00:30Z) so it falls inside the
	// 5-minute correlation window; uid "zeek-uid-1" keeps flowIds distinct.
	goldenZeekConn = `{"ts":1797292830.0,"uid":"zeek-uid-1","conn_state":"SF",` +
		`"id":{"orig_h":"192.0.2.10","resp_h":"198.51.113.20","orig_p":12345,` +
		`"resp_p":443,"proto":"tcp"},"service":"ssl"}`
)

func goldenPipelineForTenant(t *testing.T, tenantID string, repository domain.EventRepository) *IngestionPipelineService {
	t.Helper()
	suricata, err := adapters.NewSuricataEveParser(tenantID)
	if err != nil {
		t.Fatalf("NewSuricataEveParser: %v", err)
	}
	zeek, err := adapters.NewZeekLogParser(tenantID)
	if err != nil {
		t.Fatalf("NewZeekLogParser: %v", err)
	}
	wazuh, err := adapters.NewWazuhAlertParser(tenantID)
	if err != nil {
		t.Fatalf("NewWazuhAlertParser: %v", err)
	}
	pipeline, err := NewIngestionPipelineService(
		suricata, zeek, wazuh, NewNormalizationService(), repository)
	if err != nil {
		t.Fatalf("NewIngestionPipelineService: %v", err)
	}
	return pipeline
}

func TestGoldenPathBlockedSuricataAndZeekConnCorrelateAndPromoteToIncidentInput(t *testing.T) {
	const tenantA = "tenant-a"
	repository := stubs.NewInMemoryEventRepository()
	pipeline := goldenPipelineForTenant(t, tenantA, repository)

	suricataStats, err := pipeline.IngestSuricata([]string{goldenEVEBlockedAlert})
	if err != nil {
		t.Fatalf("IngestSuricata: %v", err)
	}
	zeekStats, err := pipeline.IngestZeek([]string{goldenZeekConn})
	if err != nil {
		t.Fatalf("IngestZeek: %v", err)
	}

	if suricataStats.SourceType != "suricata" || suricataStats.TotalLines != 1 ||
		suricataStats.Stored != 1 || suricataStats.Duplicates != 0 || suricataStats.Quarantined != 0 {
		t.Errorf("suricata stats = %+v, want suricata 1/1/0/0", suricataStats)
	}
	if zeekStats.SourceType != "zeek" || zeekStats.TotalLines != 1 ||
		zeekStats.Stored != 1 || zeekStats.Duplicates != 0 || zeekStats.Quarantined != 0 {
		t.Errorf("zeek stats = %+v, want zeek 1/1/0/0", zeekStats)
	}

	events, err := repository.FindByTenant(tenantA)
	if err != nil {
		t.Fatalf("FindByTenant: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("events = %d, want 2", len(events))
	}
	// COR-1 cannot be the merge reason: the flowIds differ by design
	// (EVE community_id vs Zeek uid).
	if events[0].FlowID == events[1].FlowID {
		t.Errorf("flowIds equal (%q); golden path requires distinct flowIds", events[0].FlowID)
	}
	if events[0].Disposition != domain.DispositionPrevented ||
		events[1].Disposition != domain.DispositionUnresolved {
		t.Errorf("dispositions = %q/%q, want PREVENTED/UNRESOLVED",
			events[0].Disposition, events[1].Disposition)
	}

	groups := NewCorrelationService().CorrelateWithin(events, 5*time.Minute)
	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(groups))
	}
	group := groups[0]
	if len(group.Events) != 2 {
		t.Errorf("group events = %d, want 2", len(group.Events))
	}
	assertEventsEqual(t, group.Events, events)
	if group.Key != "1:abc123communityid" {
		t.Errorf("group key = %q, want 1:abc123communityid", group.Key)
	}

	promotion, err := NewPromotionService().Promote(&group)
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	if promotion.GroupKey != group.Key {
		t.Errorf("promotion groupKey = %q, want %q", promotion.GroupKey, group.Key)
	}
	if promotion.Disposition != domain.DispositionIncident {
		t.Errorf("promotion disposition = %q, want INCIDENT", promotion.Disposition)
	}
	if !reflect.DeepEqual(promotion.Reasons, []string{"CORROBORATED_PREVENTED"}) {
		t.Errorf("promotion reasons = %v, want [CORROBORATED_PREVENTED]", promotion.Reasons)
	}
}

func TestGoldenPathTenantBZeekSameTupleStaysOutOfTenantACorrelation(t *testing.T) {
	const (
		tenantA = "tenant-a"
		tenantB = "tenant-b"
	)
	repository := stubs.NewInMemoryEventRepository()
	pipelineA := goldenPipelineForTenant(t, tenantA, repository)
	if _, err := pipelineA.IngestSuricata([]string{goldenEVEBlockedAlert}); err != nil {
		t.Fatalf("tenant-a IngestSuricata: %v", err)
	}
	if _, err := pipelineA.IngestZeek([]string{goldenZeekConn}); err != nil {
		t.Fatalf("tenant-a IngestZeek: %v", err)
	}

	// Same Zeek line (same uid and tuple) ingested under tenant-b into the same
	// repository: the tenant is part of the dedupe key, so this is stored
	// separately, not a duplicate.
	pipelineB := goldenPipelineForTenant(t, tenantB, repository)
	zeekTenantBStats, err := pipelineB.IngestZeek([]string{goldenZeekConn})
	if err != nil {
		t.Fatalf("tenant-b IngestZeek: %v", err)
	}
	if zeekTenantBStats.Stored != 1 || zeekTenantBStats.Duplicates != 0 {
		t.Errorf("tenant-b zeek stats = %+v, want stored 1 duplicates 0", zeekTenantBStats)
	}
	if count, err := repository.Count(); err != nil || count != 3 {
		t.Errorf("count = %d, %v; want 3", count, err)
	}
	if count, err := repository.CountByTenant(tenantA); err != nil || count != 2 {
		t.Errorf("countByTenant(tenant-a) = %d, %v; want 2", count, err)
	}
	if count, err := repository.CountByTenant(tenantB); err != nil || count != 1 {
		t.Errorf("countByTenant(tenant-b) = %d, %v; want 1", count, err)
	}

	tenantAEvents, err := repository.FindByTenant(tenantA)
	if err != nil {
		t.Fatalf("FindByTenant(tenant-a): %v", err)
	}
	groupsA := NewCorrelationService().CorrelateWithin(tenantAEvents, 5*time.Minute)
	if len(groupsA) != 1 {
		t.Fatalf("tenant-a groups = %d, want 1", len(groupsA))
	}
	if len(groupsA[0].Events) != 2 {
		t.Errorf("tenant-a group events = %d, want 2", len(groupsA[0].Events))
	}
	assertEventsEqual(t, groupsA[0].Events, tenantAEvents)

	tenantBEvents, err := repository.FindByTenant(tenantB)
	if err != nil {
		t.Fatalf("FindByTenant(tenant-b): %v", err)
	}
	groupsB := NewCorrelationService().CorrelateWithin(tenantBEvents, 5*time.Minute)
	if len(groupsB) != 1 {
		t.Fatalf("tenant-b groups = %d, want 1", len(groupsB))
	}
	if len(groupsB[0].Events) != 1 || groupsB[0].Events[0].Disposition != domain.DispositionUnresolved {
		t.Errorf("tenant-b group = %+v, want single UNRESOLVED event", groupsB[0])
	}
}
