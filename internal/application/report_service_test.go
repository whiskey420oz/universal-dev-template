package application

import (
	"strings"
	"testing"
	"time"

	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/stubs"
)

var reportTestAT = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

// stubThenAllowIdentityPort starts as StubIdentityPort (deny-by-default) and
// can be flipped to allow-all by the test.
type stubThenAllowIdentityPort struct {
	allowed bool
}

func (p *stubThenAllowIdentityPort) Authenticate(subjectRef string) bool {
	if p.allowed {
		return true
	}
	return stubs.NewStubIdentityPort().Authenticate(subjectRef)
}

func (p *stubThenAllowIdentityPort) Authorize(subjectRef, action string) bool {
	if p.allowed {
		return true
	}
	return stubs.NewStubIdentityPort().Authorize(subjectRef, action)
}

func reportTestEvent(eventID, tenantID string, disposition domain.Disposition) domain.NormalizedEvent {
	return testEvent(eventID).tenantID(tenantID).disposition(disposition).build()
}

func saveReportEvent(t *testing.T, repository domain.EventRepository, event domain.NormalizedEvent) {
	t.Helper()
	if _, err := repository.Save(&event); err != nil {
		t.Fatalf("Save(%s) returned error: %v", event.EventID, err)
	}
}

func seedTenantAPostureEvents(t *testing.T, repository domain.EventRepository) {
	t.Helper()
	saveReportEvent(t, repository, reportTestEvent("a1", "tenant-a", domain.DispositionPrevented))
	saveReportEvent(t, repository, reportTestEvent("a2", "tenant-a", domain.DispositionPrevented))
	saveReportEvent(t, repository, reportTestEvent("a3", "tenant-a", domain.DispositionAllowed))
}

func newTestIncidentServiceForReport(t *testing.T, identity domain.IdentityPort) *IncidentService {
	t.Helper()
	service, err := NewIncidentService(
		identity, stubs.NewInMemoryIncidentStore(), stubs.NewInMemoryAuditStore())
	if err != nil {
		t.Fatalf("NewIncidentService returned error: %v", err)
	}
	return service
}

func newTestReportService(
	t *testing.T,
	identity domain.IdentityPort,
	events domain.EventRepository,
	incidents *IncidentService,
	auditStore domain.AuditStore,
) *ReportService {
	t.Helper()
	service, err := NewReportService(identity, events, incidents, auditStore)
	if err != nil {
		t.Fatalf("NewReportService returned error: %v", err)
	}
	return service
}

func createReportIncident(
	t *testing.T,
	service *IncidentService,
	repository domain.EventRepository,
	tenantID, groupKey, eventPrefix string,
) domain.IncidentRecord {
	t.Helper()
	first := testEvent(eventPrefix + "-1").tenantID(tenantID).sourceType("suricata").
		disposition(domain.DispositionPrevented).build()
	second := testEvent(eventPrefix + "-2").tenantID(tenantID).sourceType("zeek").
		sensorID("sensor-2").disposition(domain.DispositionDetected).build()
	if repository != nil {
		saveReportEvent(t, repository, first)
		saveReportEvent(t, repository, second)
	}
	group := domain.NewCorrelationGroup(groupKey, []domain.NormalizedEvent{first, second})
	promo, err := NewPromotionService().Promote(&group)
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	record, err := service.CreateCandidate(&promo, &group, tenantID, "analyst", reportTestAT)
	if err != nil {
		t.Fatalf("CreateCandidate returned error: %v", err)
	}
	return record
}

func TestReportServicePostureReportCountsDispositionsExactly(t *testing.T) {
	repository := stubs.NewInMemoryEventRepository()
	seedTenantAPostureEvents(t, repository)
	saveReportEvent(t, repository, reportTestEvent("b1", "tenant-b", domain.DispositionPrevented))
	saveReportEvent(t, repository, reportTestEvent("b2", "tenant-b", domain.DispositionDetected))
	service := newTestReportService(t,
		allowAllIdentityPort{},
		repository,
		newTestIncidentServiceForReport(t, allowAllIdentityPort{}),
		stubs.NewInMemoryAuditStore())

	report, err := service.Generate(domain.ReportKindPosture, "tenant-a", "analyst", reportTestAT)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if report.ReportID != "report-1" {
		t.Fatalf("reportId = %q, want report-1", report.ReportID)
	}
	if report.TenantID != "tenant-a" {
		t.Fatalf("tenantId = %q, want tenant-a", report.TenantID)
	}
	if report.Kind != domain.ReportKindPosture {
		t.Fatalf("kind = %s, want POSTURE", report.Kind)
	}
	if !report.GeneratedAt.Equal(reportTestAT) {
		t.Fatalf("generatedAt = %v, want %v", report.GeneratedAt, reportTestAT)
	}
	if report.GeneratedBy != "analyst" {
		t.Fatalf("generatedBy = %q, want analyst", report.GeneratedBy)
	}
	if report.EventCount != 3 {
		t.Fatalf("eventCount = %d, want 3", report.EventCount)
	}
	if report.IncidentCount != 0 {
		t.Fatalf("incidentCount = %d, want 0", report.IncidentCount)
	}
	wantContent := strings.Join([]string{
		"kind=POSTURE",
		"tenant=tenant-a",
		"events=3",
		"disposition.ALLOWED=1",
		"disposition.DETECTED=0",
		"disposition.INCIDENT=0",
		"disposition.PREVENTED=2",
		"disposition.UNRESOLVED=0",
		"incidents=0",
		"incidentState.APPROVED=0",
		"incidentState.CANDIDATE=0",
		"incidentState.CLOSED=0",
		"incidentState.CONFIRMED=0",
		"incidentState.CONTAINMENT_PROPOSED=0",
		"incidentState.DISMISSED_FALSE_POSITIVE=0",
		"incidentState.RESOLVED=0",
		"incidentState.RESPONSE_EXECUTED=0",
		"incidentState.TRIAGED=0",
		"incidentState.UNDER_INVESTIGATION=0",
		"incidentState.UNRESOLVED=0",
		"incidentState.VERIFYING=0",
	}, "\n")
	if report.Content != wantContent {
		t.Fatalf("content = %q, want %q", report.Content, wantContent)
	}
	if want := independentSHA256Hex([]byte(report.Content)); report.SHA256Hex != want {
		t.Fatalf("sha256Hex = %q, want %q", report.SHA256Hex, want)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 1 {
		t.Fatalf("audit trail length = %d, want 1", len(trail))
	}
	audit := trail[0]
	if audit.Action != "EXPORTED" {
		t.Fatalf("audit.action = %q, want EXPORTED", audit.Action)
	}
	if audit.TargetID != "report-1" {
		t.Fatalf("audit.targetId = %q, want report-1", audit.TargetID)
	}
	if audit.Detail != "POSTURE" {
		t.Fatalf("audit.detail = %q, want POSTURE", audit.Detail)
	}
	if audit.TenantID != "tenant-a" {
		t.Fatalf("audit.tenantId = %q, want tenant-a", audit.TenantID)
	}
	if audit.Actor != "analyst" {
		t.Fatalf("audit.actor = %q, want analyst", audit.Actor)
	}
	if !audit.At.Equal(reportTestAT) {
		t.Fatalf("audit.at = %v, want %v", audit.At, reportTestAT)
	}
}

func TestReportServiceIncidentSummaryListsSeededIncident(t *testing.T) {
	repository := stubs.NewInMemoryEventRepository()
	incidents := newTestIncidentServiceForReport(t, allowAllIdentityPort{})
	createReportIncident(t, incidents, repository, "tenant-a", "flow-a", "a")
	service := newTestReportService(t,
		allowAllIdentityPort{}, repository, incidents, stubs.NewInMemoryAuditStore())

	report, err := service.Generate(domain.ReportKindIncidentSummary, "tenant-a", "analyst", reportTestAT)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if report.ReportID != "report-1" {
		t.Fatalf("reportId = %q, want report-1", report.ReportID)
	}
	if report.EventCount != 2 {
		t.Fatalf("eventCount = %d, want 2", report.EventCount)
	}
	if report.IncidentCount != 1 {
		t.Fatalf("incidentCount = %d, want 1", report.IncidentCount)
	}
	wantContent := strings.Join([]string{
		"kind=INCIDENT_SUMMARY",
		"tenant=tenant-a",
		"incidents=1",
		"incident.inc-1=CANDIDATE",
	}, "\n")
	if report.Content != wantContent {
		t.Fatalf("content = %q, want %q", report.Content, wantContent)
	}
	if want := independentSHA256Hex([]byte(report.Content)); report.SHA256Hex != want {
		t.Fatalf("sha256Hex = %q, want %q", report.SHA256Hex, want)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if trail[0].Detail != "INCIDENT_SUMMARY" {
		t.Fatalf("audit.detail = %q, want INCIDENT_SUMMARY", trail[0].Detail)
	}
	if trail[0].TenantID != "tenant-a" {
		t.Fatalf("audit.tenantId = %q, want tenant-a", trail[0].TenantID)
	}
}

func TestReportServiceCrossTenantReportsOnlyCountOwnEventsAndIncidents(t *testing.T) {
	repository := stubs.NewInMemoryEventRepository()
	seedTenantAPostureEvents(t, repository)
	saveReportEvent(t, repository, reportTestEvent("b1", "tenant-b", domain.DispositionDetected))
	saveReportEvent(t, repository, reportTestEvent("b2", "tenant-b", domain.DispositionAllowed))
	incidents := newTestIncidentServiceForReport(t, allowAllIdentityPort{})
	createReportIncident(t, incidents, nil, "tenant-a", "flow-a", "a")
	tenantBIncident := createReportIncident(t, incidents, nil, "tenant-b", "flow-b", "b")
	if _, err := incidents.Triage(tenantBIncident.IncidentID, "analyst", reportTestAT.Add(time.Second)); err != nil {
		t.Fatalf("Triage returned error: %v", err)
	}
	service := newTestReportService(t,
		allowAllIdentityPort{}, repository, incidents, stubs.NewInMemoryAuditStore())

	posture, err := service.Generate(domain.ReportKindPosture, "tenant-b", "analyst", reportTestAT)
	if err != nil {
		t.Fatalf("Generate(POSTURE) returned error: %v", err)
	}

	if posture.EventCount != 2 {
		t.Fatalf("posture.eventCount = %d, want 2", posture.EventCount)
	}
	if posture.IncidentCount != 1 {
		t.Fatalf("posture.incidentCount = %d, want 1", posture.IncidentCount)
	}
	wantPosture := strings.Join([]string{
		"kind=POSTURE",
		"tenant=tenant-b",
		"events=2",
		"disposition.ALLOWED=1",
		"disposition.DETECTED=1",
		"disposition.INCIDENT=0",
		"disposition.PREVENTED=0",
		"disposition.UNRESOLVED=0",
		"incidents=1",
		"incidentState.APPROVED=0",
		"incidentState.CANDIDATE=0",
		"incidentState.CLOSED=0",
		"incidentState.CONFIRMED=0",
		"incidentState.CONTAINMENT_PROPOSED=0",
		"incidentState.DISMISSED_FALSE_POSITIVE=0",
		"incidentState.RESOLVED=0",
		"incidentState.RESPONSE_EXECUTED=0",
		"incidentState.TRIAGED=1",
		"incidentState.UNDER_INVESTIGATION=0",
		"incidentState.UNRESOLVED=0",
		"incidentState.VERIFYING=0",
	}, "\n")
	if posture.Content != wantPosture {
		t.Fatalf("posture.content = %q, want %q", posture.Content, wantPosture)
	}

	summary, err := service.Generate(domain.ReportKindIncidentSummary, "tenant-b", "analyst", reportTestAT)
	if err != nil {
		t.Fatalf("Generate(INCIDENT_SUMMARY) returned error: %v", err)
	}
	wantSummary := strings.Join([]string{
		"kind=INCIDENT_SUMMARY",
		"tenant=tenant-b",
		"incidents=1",
		"incident.inc-2=TRIAGED",
	}, "\n")
	if summary.Content != wantSummary {
		t.Fatalf("summary.content = %q, want %q", summary.Content, wantSummary)
	}
}

func TestReportServiceDeniedActorIsAuditedAndConsumesNoReportID(t *testing.T) {
	identityPort := &stubThenAllowIdentityPort{}
	service := newTestReportService(t,
		identityPort,
		stubs.NewInMemoryEventRepository(),
		newTestIncidentServiceForReport(t, allowAllIdentityPort{}),
		stubs.NewInMemoryAuditStore())

	_, err := service.Generate(domain.ReportKindPosture, "tenant-a", "intruder", reportTestAT)
	requireStateError(t, err, "unauthorized")

	trail, auditErr := service.AuditTrail()
	if auditErr != nil {
		t.Fatalf("AuditTrail returned error: %v", auditErr)
	}
	if len(trail) != 1 {
		t.Fatalf("audit trail length = %d, want 1", len(trail))
	}
	denied := trail[0]
	if denied.Action != "AUTH_DENIED" {
		t.Fatalf("denied.action = %q, want AUTH_DENIED", denied.Action)
	}
	if denied.TargetID != "report" {
		t.Fatalf("denied.targetId = %q, want report", denied.TargetID)
	}
	if denied.Detail != "report.export" {
		t.Fatalf("denied.detail = %q, want report.export", denied.Detail)
	}
	if denied.TenantID != "tenant-a" {
		t.Fatalf("denied.tenantId = %q, want tenant-a", denied.TenantID)
	}
	if denied.Actor != "intruder" {
		t.Fatalf("denied.actor = %q, want intruder", denied.Actor)
	}
	if !denied.At.Equal(reportTestAT) {
		t.Fatalf("denied.at = %v, want %v", denied.At, reportTestAT)
	}

	identityPort.allowed = true
	report, err := service.Generate(domain.ReportKindPosture, "tenant-a", "analyst", reportTestAT)
	if err != nil {
		t.Fatalf("Generate after allow returned error: %v", err)
	}
	if report.ReportID != "report-1" {
		t.Fatalf("reportId = %q, want report-1", report.ReportID)
	}
	trail, err = service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 2 {
		t.Fatalf("audit trail length = %d, want 2", len(trail))
	}
	if trail[1].Action != "EXPORTED" {
		t.Fatalf("trail[1].action = %q, want EXPORTED", trail[1].Action)
	}
}

func TestReportServiceHashAndContentAreStableAcrossGenerationsOverUnchangedData(t *testing.T) {
	repository := stubs.NewInMemoryEventRepository()
	seedTenantAPostureEvents(t, repository)
	service := newTestReportService(t,
		allowAllIdentityPort{},
		repository,
		newTestIncidentServiceForReport(t, allowAllIdentityPort{}),
		stubs.NewInMemoryAuditStore())

	first, err := service.Generate(domain.ReportKindPosture, "tenant-a", "analyst", reportTestAT)
	if err != nil {
		t.Fatalf("first Generate returned error: %v", err)
	}
	second, err := service.Generate(
		domain.ReportKindPosture, "tenant-a", "analyst", reportTestAT.Add(3600*time.Second))
	if err != nil {
		t.Fatalf("second Generate returned error: %v", err)
	}

	if first.ReportID != "report-1" {
		t.Fatalf("first.reportId = %q, want report-1", first.ReportID)
	}
	if second.ReportID != "report-2" {
		t.Fatalf("second.reportId = %q, want report-2", second.ReportID)
	}
	if first.GeneratedAt.Equal(second.GeneratedAt) {
		t.Fatal("generatedAt values must differ")
	}
	if first.Content != second.Content {
		t.Fatal("content must be identical across generations")
	}
	if first.SHA256Hex != second.SHA256Hex {
		t.Fatal("sha256Hex must be identical across generations")
	}
	if want := independentSHA256Hex([]byte(first.Content)); first.SHA256Hex != want {
		t.Fatalf("sha256Hex = %q, want %q", first.SHA256Hex, want)
	}
	if len(first.SHA256Hex) != 64 {
		t.Fatalf("sha256Hex length = %d, want 64", len(first.SHA256Hex))
	}
}

func TestReportServiceBlankTenantNullKindNullInstantAndBlankActorAreRejected(t *testing.T) {
	service := newTestReportService(t,
		allowAllIdentityPort{},
		stubs.NewInMemoryEventRepository(),
		newTestIncidentServiceForReport(t, allowAllIdentityPort{}),
		stubs.NewInMemoryAuditStore())

	_, err := service.Generate(domain.ReportKindPosture, "  ", "analyst", reportTestAT)
	requireValidationError(t, err, "tenantId")
	_, err = service.Generate(domain.ReportKindPosture, "", "analyst", reportTestAT)
	requireValidationError(t, err, "tenantId")
	_, err = service.Generate("", "tenant-a", "analyst", reportTestAT)
	requireValidationError(t, err, "kind")
	_, err = service.Generate(domain.ReportKindPosture, "tenant-a", "analyst", time.Time{})
	requireValidationError(t, err, "at")
	_, err = service.Generate(domain.ReportKindPosture, "tenant-a", "  ", reportTestAT)
	requireValidationError(t, err, "actor")
	trail, auditErr := service.AuditTrail()
	if auditErr != nil {
		t.Fatalf("AuditTrail returned error: %v", auditErr)
	}
	if len(trail) != 0 {
		t.Fatalf("audit trail = %+v, want empty", trail)
	}

	// A blank actor is rejected before authorization: even a deny-all port writes no audit.
	deniedService := newTestReportService(t,
		stubs.NewStubIdentityPort(),
		stubs.NewInMemoryEventRepository(),
		newTestIncidentServiceForReport(t, allowAllIdentityPort{}),
		stubs.NewInMemoryAuditStore())
	_, err = deniedService.Generate(domain.ReportKindPosture, "tenant-a", " ", reportTestAT)
	requireValidationError(t, err, "actor")
	deniedTrail, auditErr := deniedService.AuditTrail()
	if auditErr != nil {
		t.Fatalf("AuditTrail returned error: %v", auditErr)
	}
	if len(deniedTrail) != 0 {
		t.Fatalf("denied audit trail = %+v, want empty", deniedTrail)
	}
}

func TestReportServiceNullConstructorArgumentsAreRejected(t *testing.T) {
	repository := stubs.NewInMemoryEventRepository()
	incidents := newTestIncidentServiceForReport(t, allowAllIdentityPort{})

	_, err := NewReportService(nil, repository, incidents, stubs.NewInMemoryAuditStore())
	requireValidationError(t, err, "identityPort")
	_, err = NewReportService(allowAllIdentityPort{}, nil, incidents, stubs.NewInMemoryAuditStore())
	requireValidationError(t, err, "events")
	_, err = NewReportService(allowAllIdentityPort{}, repository, nil, stubs.NewInMemoryAuditStore())
	requireValidationError(t, err, "incidents")
	_, err = NewReportService(allowAllIdentityPort{}, repository, incidents, nil)
	requireValidationError(t, err, "auditStore")
}
