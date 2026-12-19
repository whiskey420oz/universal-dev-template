package application

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"aegis-core/internal/domain"
)

const reportExportAction = "report.export"

var allDispositionsSortedByName = []domain.Disposition{
	domain.DispositionAllowed,
	domain.DispositionDetected,
	domain.DispositionIncident,
	domain.DispositionPrevented,
	domain.DispositionUnresolved,
}

var allIncidentStatesSortedByName = func() []domain.IncidentState {
	states := []domain.IncidentState{
		domain.IncidentStateCandidate,
		domain.IncidentStateTriaged,
		domain.IncidentStateConfirmed,
		domain.IncidentStateDismissedFalsePositive,
		domain.IncidentStateUnresolved,
		domain.IncidentStateUnderInvestigation,
		domain.IncidentStateContainmentProposed,
		domain.IncidentStateApproved,
		domain.IncidentStateResponseExecuted,
		domain.IncidentStateVerifying,
		domain.IncidentStateResolved,
		domain.IncidentStateClosed,
	}
	sort.Slice(states, func(i, j int) bool { return states[i] < states[j] })
	return states
}()

// ReportService generates tenant-scoped reports (RL08 section 4: reporting
// derived only from collected normalized events and incident records,
// generated server-side tenant-scoped, export audited).
//
// Reports are POSTURE disposition/enforcement and incident-state counts, or an
// INCIDENT_SUMMARY listing incident ids and states (constituent references
// only, never event payloads). Content lines are joined by "\n" with no
// trailing newline and contain no report id or generation timestamp, so
// regenerating over unchanged data yields identical content and SHA-256 hex
// (UTF-8); report ids ("report-1", "report-2", ...) are consumed only by
// successful generations. Every successful generation is audited as EXPORTED
// with the kind name as detail; no method reads a clock. The audit trail lives
// in the injected AuditStore and the id sequence is seeded from its count on
// construction, so ids never restart at report-1 over a durable store (a
// denied attempt can leave a gap after restart, but ids remain unique and
// increasing).
//
// Authorization gate: Generate first requires a non-blank actor
// (ValidationError, no audit) and identityPort.Authorize(actor,
// "report.export"). A denied actor is audited as AUTH_DENIED (target "report",
// detail "report.export", tenant the attempted tenant or "" when blank) and
// rejected with StateError("unauthorized"); no report id is consumed. Data is
// read only through tenant-scoped lookups, so a report never counts another
// tenant's events or incidents.
type ReportService struct {
	identityPort domain.IdentityPort
	events       domain.EventRepository
	incidents    *IncidentService
	auditStore   domain.AuditStore
	nextSequence int
}

// NewReportService validates dependencies, seeds the id sequence from the audit
// count, and builds the report service.
func NewReportService(
	identityPort domain.IdentityPort,
	events domain.EventRepository,
	incidents *IncidentService,
	auditStore domain.AuditStore,
) (*ReportService, error) {
	if identityPort == nil {
		return nil, domain.NewValidationError("identityPort must not be null")
	}
	if events == nil {
		return nil, domain.NewValidationError("events must not be null")
	}
	if incidents == nil {
		return nil, domain.NewValidationError("incidents must not be null")
	}
	if auditStore == nil {
		return nil, domain.NewValidationError("auditStore must not be null")
	}
	count, err := auditStore.Count()
	if err != nil {
		return nil, fmt.Errorf("seed report sequence: %w", err)
	}
	return &ReportService{
		identityPort: identityPort,
		events:       events,
		incidents:    incidents,
		auditStore:   auditStore,
		nextSequence: count,
	}, nil
}

// Generate produces a tenant-scoped report of the given kind.
func (s *ReportService) Generate(
	kind domain.ReportKind,
	tenantID, actor string,
	at time.Time,
) (domain.TenantReport, error) {
	if err := requireNonBlank(actor, "actor"); err != nil {
		return domain.TenantReport{}, err
	}
	if !s.identityPort.Authorize(actor, reportExportAction) {
		if err := s.addAudit(actor, "AUTH_DENIED", "report", at, reportExportAction, blankToNull(tenantID)); err != nil {
			return domain.TenantReport{}, err
		}
		return domain.TenantReport{}, domain.NewStateError("unauthorized")
	}
	if kind != domain.ReportKindPosture && kind != domain.ReportKindIncidentSummary {
		return domain.TenantReport{}, domain.NewValidationError("kind must not be null")
	}
	if err := requireNonBlank(tenantID, "tenantId"); err != nil {
		return domain.TenantReport{}, err
	}
	if at.IsZero() {
		return domain.TenantReport{}, domain.NewValidationError("at must not be null")
	}
	tenantEvents, err := s.events.FindByTenant(tenantID)
	if err != nil {
		return domain.TenantReport{}, err
	}
	tenantIncidents, err := s.incidents.Incidents(tenantID)
	if err != nil {
		return domain.TenantReport{}, err
	}
	content := buildReportContent(kind, tenantID, tenantEvents, tenantIncidents)
	sha256Hex := sha256HexText(content)
	s.nextSequence++
	reportID := fmt.Sprintf("report-%d", s.nextSequence)
	report := domain.TenantReport{
		ReportID:      reportID,
		TenantID:      tenantID,
		Kind:          kind,
		GeneratedAt:   at,
		GeneratedBy:   actor,
		EventCount:    len(tenantEvents),
		IncidentCount: len(tenantIncidents),
		SHA256Hex:     sha256Hex,
		Content:       content,
	}
	if err := s.addAudit(actor, "EXPORTED", reportID, at, string(kind), tenantID); err != nil {
		return domain.TenantReport{}, err
	}
	return report, nil
}

// AuditTrail returns the audit store's records in append order.
func (s *ReportService) AuditTrail() ([]domain.AuditRecord, error) {
	return s.auditStore.FindAll()
}

func buildReportContent(
	kind domain.ReportKind,
	tenantID string,
	tenantEvents []domain.NormalizedEvent,
	tenantIncidents []domain.IncidentRecord,
) string {
	lines := []string{
		"kind=" + string(kind),
		"tenant=" + tenantID,
	}
	if kind == domain.ReportKindPosture {
		lines = append(lines, fmt.Sprintf("events=%d", len(tenantEvents)))
		dispositionCounts := make(map[domain.Disposition]int)
		for i := range tenantEvents {
			if tenantEvents[i].Disposition != "" {
				dispositionCounts[tenantEvents[i].Disposition]++
			}
		}
		for _, disposition := range allDispositionsSortedByName {
			lines = append(lines, fmt.Sprintf("disposition.%s=%d", disposition, dispositionCounts[disposition]))
		}
		lines = append(lines, fmt.Sprintf("incidents=%d", len(tenantIncidents)))
		incidentStateCounts := make(map[domain.IncidentState]int)
		for i := range tenantIncidents {
			if tenantIncidents[i].State != "" {
				incidentStateCounts[tenantIncidents[i].State]++
			}
		}
		for _, state := range allIncidentStatesSortedByName {
			lines = append(lines, fmt.Sprintf("incidentState.%s=%d", state, incidentStateCounts[state]))
		}
	} else {
		lines = append(lines, fmt.Sprintf("incidents=%d", len(tenantIncidents)))
		for i := range tenantIncidents {
			lines = append(lines, "incident."+tenantIncidents[i].IncidentID+"="+string(tenantIncidents[i].State))
		}
	}
	return strings.Join(lines, "\n")
}

func (s *ReportService) addAudit(
	actor, action, targetID string,
	at time.Time,
	detail, tenantID string,
) error {
	return s.auditStore.Append(domain.AuditRecord{
		Actor:    actor,
		Action:   action,
		TargetID: targetID,
		At:       at,
		Detail:   detail,
		TenantID: tenantID,
	})
}
