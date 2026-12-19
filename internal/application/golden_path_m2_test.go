package application

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/stubs"
)

// Ported from Java GoldenPathIntegrationTest full lifecycle (M2): blocked
// Suricata EVE + Zeek conn for the same 5-tuple -> ingestion -> COR-2 ->
// corroborated-prevented promotion -> incident lifecycle to CLOSED -> tenant
// posture report. Fixtures are SYNTHETIC (shapes TBD-verify RL06), verbatim
// from the Java golden-path test.
var goldenPathM2TestT = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

func goldenReportService(
	t *testing.T,
	identity domain.IdentityPort,
	repository domain.EventRepository,
	incidents *IncidentService,
	auditStore domain.AuditStore,
) *ReportService {
	t.Helper()
	service, err := NewReportService(identity, repository, incidents, auditStore)
	if err != nil {
		t.Fatalf("NewReportService: %v", err)
	}
	return service
}

func goldenIncidentService(
	t *testing.T,
	identity domain.IdentityPort,
	incidentStore domain.IncidentStore,
	auditStore domain.AuditStore,
) *IncidentService {
	t.Helper()
	service, err := NewIncidentService(identity, incidentStore, auditStore)
	if err != nil {
		t.Fatalf("NewIncidentService: %v", err)
	}
	return service
}

func TestGoldenPathFullLifecycleBlockedSuricataAndZeekConnCloseAsIncidentInPostureReport(t *testing.T) {
	const (
		tenantA = "tenant-a"
		admin   = "admin"
	)
	at := goldenPathM2TestT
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
		t.Fatalf("suricata stats = %+v, want 1/1/0/0", suricataStats)
	}
	if zeekStats.SourceType != "zeek" || zeekStats.TotalLines != 1 ||
		zeekStats.Stored != 1 || zeekStats.Duplicates != 0 || zeekStats.Quarantined != 0 {
		t.Fatalf("zeek stats = %+v, want 1/1/0/0", zeekStats)
	}

	events, err := repository.FindByTenant(tenantA)
	if err != nil {
		t.Fatalf("FindByTenant: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("events = %d, want 2", len(events))
	}
	if events[0].FlowID == events[1].FlowID {
		t.Fatalf("flowIds must differ by design: %q", events[0].FlowID)
	}

	groups := NewCorrelationService().CorrelateWithin(events, 5*time.Minute)
	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(groups))
	}
	group := groups[0]
	if len(group.Events) != 2 {
		t.Fatalf("group events = %d, want 2", len(group.Events))
	}
	assertEventsEqual(t, group.Events, events)
	if group.Key != "1:abc123communityid" {
		t.Fatalf("group key = %q, want 1:abc123communityid", group.Key)
	}

	promotion, err := NewPromotionService().Promote(&group)
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	if promotion.GroupKey != group.Key {
		t.Fatalf("promotion groupKey = %q, want %q", promotion.GroupKey, group.Key)
	}
	if promotion.Disposition != domain.DispositionIncident {
		t.Fatalf("promotion disposition = %q, want INCIDENT", promotion.Disposition)
	}
	if !reflect.DeepEqual(promotion.Reasons, []string{"CORROBORATED_PREVENTED"}) {
		t.Fatalf("promotion reasons = %v, want [CORROBORATED_PREVENTED]", promotion.Reasons)
	}

	identityPort := allowAllIdentityPort{}
	incidents := goldenIncidentService(t, identityPort,
		stubs.NewInMemoryIncidentStore(), stubs.NewInMemoryAuditStore())
	candidate, err := incidents.CreateCandidate(&promotion, &group, tenantA, admin, at.Add(60*time.Second))
	if err != nil {
		t.Fatalf("CreateCandidate: %v", err)
	}
	if candidate.State != domain.IncidentStateCandidate {
		t.Fatalf("candidate.state = %s, want CANDIDATE", candidate.State)
	}
	if candidate.TenantID != tenantA {
		t.Fatalf("candidate.tenantId = %q, want tenant-a", candidate.TenantID)
	}
	if candidate.GroupKey != group.Key {
		t.Fatalf("candidate.groupKey = %q, want %q", candidate.GroupKey, group.Key)
	}
	wantConstituents := make([]string, len(events))
	for i, event := range events {
		wantConstituents[i] = event.EventID
	}
	if !reflect.DeepEqual(candidate.ConstituentEventIDs, wantConstituents) {
		t.Fatalf("candidate.constituentEventIds = %v, want %v", candidate.ConstituentEventIDs, wantConstituents)
	}
	incidentID := candidate.IncidentID

	if _, err := incidents.Triage(incidentID, admin, at.Add(61*time.Second)); err != nil {
		t.Fatalf("Triage: %v", err)
	}
	if _, err := incidents.Confirm(incidentID, admin, at.Add(62*time.Second)); err != nil {
		t.Fatalf("Confirm: %v", err)
	}
	if _, err := incidents.StartInvestigation(incidentID, admin, at.Add(63*time.Second)); err != nil {
		t.Fatalf("StartInvestigation: %v", err)
	}
	if _, err := incidents.ProposeContainment(incidentID, admin, "block source", at.Add(64*time.Second)); err != nil {
		t.Fatalf("ProposeContainment: %v", err)
	}
	if _, err := incidents.ApproveContainment(incidentID, admin, at.Add(65*time.Second)); err != nil {
		t.Fatalf("ApproveContainment: %v", err)
	}
	if _, err := incidents.ExecuteResponse(incidentID, admin, at.Add(66*time.Second)); err != nil {
		t.Fatalf("ExecuteResponse: %v", err)
	}
	if _, err := incidents.Verify(incidentID, admin, at.Add(67*time.Second)); err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if _, err := incidents.Resolve(incidentID, admin, at.Add(68*time.Second)); err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	closed, err := incidents.Close(incidentID, admin, at.Add(69*time.Second))
	if err != nil {
		t.Fatalf("Close: %v", err)
	}

	if closed.State != domain.IncidentStateClosed {
		t.Fatalf("closed.state = %s, want CLOSED", closed.State)
	}
	stored, err := incidents.Get(incidentID, tenantA)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if stored.State != domain.IncidentStateClosed {
		t.Fatalf("stored.state = %s, want CLOSED", stored.State)
	}
	wantActions := []string{
		"INCIDENT_CANDIDATE_CREATED",
		"TRIAGE",
		"CONFIRM",
		"INVESTIGATION_STARTED",
		"CONTAINMENT_PROPOSED",
		"CONTAINMENT_APPROVED",
		"RESPONSE_EXECUTED",
		"VERIFYING",
		"RESOLVED",
		"CLOSED",
	}
	trail, err := incidents.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail: %v", err)
	}
	actions := make([]string, len(trail))
	for i, record := range trail {
		actions[i] = record.Action
	}
	if !reflect.DeepEqual(actions, wantActions) {
		t.Fatalf("incident audit actions = %v, want %v", actions, wantActions)
	}
	if trail[4].Detail != "block source" {
		t.Fatalf("trail[4].detail = %q, want block source", trail[4].Detail)
	}

	reports := goldenReportService(t, identityPort, repository, incidents, stubs.NewInMemoryAuditStore())
	report, err := reports.Generate(domain.ReportKindPosture, tenantA, admin, at.Add(120*time.Second))
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	if report.TenantID != tenantA {
		t.Fatalf("report.tenantId = %q, want tenant-a", report.TenantID)
	}
	if report.Kind != domain.ReportKindPosture {
		t.Fatalf("report.kind = %s, want POSTURE", report.Kind)
	}
	if report.EventCount != 2 {
		t.Fatalf("report.eventCount = %d, want 2", report.EventCount)
	}
	if report.IncidentCount != 1 {
		t.Fatalf("report.incidentCount = %d, want 1", report.IncidentCount)
	}
	for _, fragment := range []string{
		"events=2",
		"disposition.PREVENTED=1",
		"disposition.UNRESOLVED=1",
		"incidentState.CLOSED=1",
	} {
		if !strings.Contains(report.Content, fragment) {
			t.Fatalf("report.content missing %q:\n%s", fragment, report.Content)
		}
	}
	if !strings.HasPrefix(report.SHA256Hex, "72d81724dd0e") {
		t.Fatalf("report.sha256Hex = %q, want prefix 72d81724dd0e", report.SHA256Hex)
	}
	if want := independentSHA256Hex([]byte(report.Content)); report.SHA256Hex != want {
		t.Fatalf("report.sha256Hex = %q, want %q", report.SHA256Hex, want)
	}
}

func TestGoldenPathTenantBZeekSameTupleStaysOutOfTenantACorrelationAndPosture(t *testing.T) {
	const (
		tenantA = "tenant-a"
		tenantB = "tenant-b"
		admin   = "admin"
	)
	at := goldenPathM2TestT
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
		t.Fatalf("tenant-b zeek stats = %+v, want stored 1 duplicates 0", zeekTenantBStats)
	}
	count, err := repository.Count()
	if err != nil || count != 3 {
		t.Fatalf("count = %d, err %v; want 3", count, err)
	}
	countA, err := repository.CountByTenant(tenantA)
	if err != nil || countA != 2 {
		t.Fatalf("countByTenant(tenant-a) = %d, err %v; want 2", countA, err)
	}
	countB, err := repository.CountByTenant(tenantB)
	if err != nil || countB != 1 {
		t.Fatalf("countByTenant(tenant-b) = %d, err %v; want 1", countB, err)
	}

	tenantAEvents, err := repository.FindByTenant(tenantA)
	if err != nil {
		t.Fatalf("FindByTenant(tenant-a): %v", err)
	}
	groups := NewCorrelationService().CorrelateWithin(tenantAEvents, 5*time.Minute)
	if len(groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(groups))
	}
	if len(groups[0].Events) != 2 {
		t.Fatalf("group events = %d, want 2", len(groups[0].Events))
	}
	assertEventsEqual(t, groups[0].Events, tenantAEvents)

	identityPort := allowAllIdentityPort{}
	incidents := goldenIncidentService(t, identityPort,
		stubs.NewInMemoryIncidentStore(), stubs.NewInMemoryAuditStore())
	reports := goldenReportService(t, identityPort, repository, incidents, stubs.NewInMemoryAuditStore())
	tenantBReport, err := reports.Generate(domain.ReportKindPosture, tenantB, admin, at.Add(120*time.Second))
	if err != nil {
		t.Fatalf("Generate(tenant-b): %v", err)
	}

	if tenantBReport.EventCount != 1 {
		t.Fatalf("tenantBReport.eventCount = %d, want 1", tenantBReport.EventCount)
	}
	if !strings.Contains(tenantBReport.Content, "disposition.PREVENTED=0") {
		t.Fatalf("tenantBReport.content missing disposition.PREVENTED=0:\n%s", tenantBReport.Content)
	}
	if !strings.Contains(tenantBReport.Content, "disposition.UNRESOLVED=1") {
		t.Fatalf("tenantBReport.content missing disposition.UNRESOLVED=1:\n%s", tenantBReport.Content)
	}
}
