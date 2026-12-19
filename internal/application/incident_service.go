package application

import (
	"fmt"
	"time"

	"aegis-core/internal/domain"
)

const (
	incidentActionTriage  = "incident.triage"
	incidentActionConfirm = "incident.confirm"
	incidentActionPropose = "incident.propose"
	incidentActionApprove = "incident.approve"
	incidentActionExecute = "incident.execute"
)

var (
	allowedCandidate           = []string{"CANDIDATE"}
	allowedTriaged             = []string{"TRIAGED"}
	allowedConfirmedOrUnres    = []string{"CONFIRMED", "UNRESOLVED"}
	allowedUnderInvestigation  = []string{"UNDER_INVESTIGATION"}
	allowedContainmentProposed = []string{"CONTAINMENT_PROPOSED"}
	allowedApproved            = []string{"APPROVED"}
	allowedResponseExecuted    = []string{"RESPONSE_EXECUTED"}
	allowedVerifying           = []string{"VERIFYING"}
	allowedResolved            = []string{"RESOLVED"}
)

// IncidentService is the incident lifecycle use case (RL08 section 3 incident
// workflow + authorization matrix; RULES S5, C8, C10).
//
// System promotion creates a CANDIDATE; the workflow is CANDIDATE -> TRIAGED ->
// CONFIRMED | DISMISSED_FALSE_POSITIVE | UNRESOLVED, CONFIRMED|UNRESOLVED ->
// UNDER_INVESTIGATION -> CONTAINMENT_PROPOSED -> APPROVED -> RESPONSE_EXECUTED
// -> VERIFYING -> RESOLVED -> CLOSED. Illegal transitions raise a StateError
// and leave the record unchanged; unknown incident ids raise a
// ValidationError. Every successful transition is audited with the
// caller-supplied actor and instant; no transition reads a clock.
//
// Authorization gate: every mutating method requires a non-blank actor
// (ValidationError, no audit) and identityPort.Authorize(actor, action) for the
// per-action gate. A denied actor is audited as AUTH_DENIED with the attempted
// action as detail and rejected with a StateError("unauthorized"); nothing is
// mutated. The gate runs before unknown-id, state, and field checks. For
// createCandidate the denied-audit target is the literal "incident" and no
// sequence number is consumed by a denied or invalid creation.
//
// Tenant (ADR-0009 section 4; RL08 section 3): createCandidate validates that
// every constituent event belongs to tenantID and that a non-empty
// promo.GroupKey matches group.Key. Every audit record carries the record's
// tenant; an AUTH_DENIED audit carries the attempted tenant for createCandidate
// and the existing record's tenant for transitions when known. The scoped Get
// and Incidents fail closed. The "inc-<n>" sequence is seeded from
// incidentStore.CountAll so ids stay unique across a restart.
type IncidentService struct {
	identityPort  domain.IdentityPort
	incidentStore domain.IncidentStore
	auditStore    domain.AuditStore
	nextSequence  int
}

// NewIncidentService validates dependencies, seeds the id sequence from the
// store, and builds the service.
func NewIncidentService(
	identityPort domain.IdentityPort,
	incidentStore domain.IncidentStore,
	auditStore domain.AuditStore,
) (*IncidentService, error) {
	if identityPort == nil {
		return nil, domain.NewValidationError("identityPort must not be null")
	}
	if incidentStore == nil {
		return nil, domain.NewValidationError("incidentStore must not be null")
	}
	if auditStore == nil {
		return nil, domain.NewValidationError("auditStore must not be null")
	}
	count, err := incidentStore.CountAll()
	if err != nil {
		return nil, fmt.Errorf("seed incident sequence: %w", err)
	}
	return &IncidentService{
		identityPort:  identityPort,
		incidentStore: incidentStore,
		auditStore:    auditStore,
		nextSequence:  count,
	}, nil
}

// CreateCandidate creates a CANDIDATE incident from a promotion result and its
// correlation group. Incident ids are deterministic: inc-1, inc-2, ... in
// creation order.
func (s *IncidentService) CreateCandidate(
	promo *domain.PromotionResult,
	group *domain.CorrelationGroup,
	tenantID, actor string,
	at time.Time,
) (domain.IncidentRecord, error) {
	if err := s.requireAuthorized(actor, incidentActionTriage, "incident", at, blankToNull(tenantID)); err != nil {
		return domain.IncidentRecord{}, err
	}
	if promo == nil {
		return domain.IncidentRecord{}, domain.NewValidationError("promo must not be null")
	}
	if group == nil {
		return domain.IncidentRecord{}, domain.NewValidationError("group must not be null")
	}
	if err := requireNonBlank(tenantID, "tenantId"); err != nil {
		return domain.IncidentRecord{}, err
	}
	if len(group.Events) == 0 {
		return domain.IncidentRecord{}, domain.NewValidationError("group events must not be empty")
	}
	for i := range group.Events {
		if group.Events[i].TenantID != tenantID {
			return domain.IncidentRecord{}, domain.NewValidationError("cross-tenant constituent")
		}
	}
	if promo.GroupKey != "" && promo.GroupKey != group.Key {
		return domain.IncidentRecord{}, domain.NewValidationError("promo groupKey mismatch with group key")
	}
	constituentEventIDs := make([]string, 0, len(group.Events))
	for i := range group.Events {
		constituentEventIDs = append(constituentEventIDs, group.Events[i].EventID)
	}
	s.nextSequence++
	incidentID := fmt.Sprintf("inc-%d", s.nextSequence)
	created := domain.NewIncidentRecord(
		incidentID,
		tenantID,
		group.Key,
		constituentEventIDs,
		promo.Reasons,
		domain.IncidentStateCandidate,
		"",
		at,
		at,
	)
	if _, err := s.incidentStore.Save(created); err != nil {
		return domain.IncidentRecord{}, err
	}
	detail := ""
	if promo.Disposition != "" {
		detail = string(promo.Disposition)
	}
	if err := s.addAudit(actor, "INCIDENT_CANDIDATE_CREATED", incidentID, at, detail, tenantID); err != nil {
		return domain.IncidentRecord{}, err
	}
	return created, nil
}

// Triage transitions CANDIDATE -> TRIAGED under incident.triage.
func (s *IncidentService) Triage(incidentID, actor string, at time.Time) (domain.IncidentRecord, error) {
	return s.transition(incidentID, allowedCandidate, domain.IncidentStateTriaged,
		incidentActionTriage, "TRIAGE", actor, at, "", false)
}

// Confirm transitions TRIAGED -> CONFIRMED under incident.confirm.
func (s *IncidentService) Confirm(incidentID, actor string, at time.Time) (domain.IncidentRecord, error) {
	return s.transition(incidentID, allowedTriaged, domain.IncidentStateConfirmed,
		incidentActionConfirm, "CONFIRM", actor, at, "", false)
}

// Dismiss transitions TRIAGED -> DISMISSED_FALSE_POSITIVE under incident.confirm.
func (s *IncidentService) Dismiss(incidentID, actor string, at time.Time) (domain.IncidentRecord, error) {
	return s.transition(incidentID, allowedTriaged, domain.IncidentStateDismissedFalsePositive,
		incidentActionConfirm, "DISMISS", actor, at, "", false)
}

// MarkUnresolved transitions TRIAGED -> UNRESOLVED under incident.triage.
func (s *IncidentService) MarkUnresolved(incidentID, actor string, at time.Time) (domain.IncidentRecord, error) {
	return s.transition(incidentID, allowedTriaged, domain.IncidentStateUnresolved,
		incidentActionTriage, "UNRESOLVED", actor, at, "", false)
}

// StartInvestigation transitions CONFIRMED|UNRESOLVED -> UNDER_INVESTIGATION
// under incident.triage; the acting analyst becomes the assignee.
func (s *IncidentService) StartInvestigation(incidentID, actor string, at time.Time) (domain.IncidentRecord, error) {
	return s.transition(incidentID, allowedConfirmedOrUnres, domain.IncidentStateUnderInvestigation,
		incidentActionTriage, "INVESTIGATION_STARTED", actor, at, "", true)
}

// ProposeContainment transitions UNDER_INVESTIGATION -> CONTAINMENT_PROPOSED
// under incident.propose; detail is stored as the audit detail.
func (s *IncidentService) ProposeContainment(
	incidentID, actor, detail string,
	at time.Time,
) (domain.IncidentRecord, error) {
	return s.transition(incidentID, allowedUnderInvestigation, domain.IncidentStateContainmentProposed,
		incidentActionPropose, "CONTAINMENT_PROPOSED", actor, at, detail, false)
}

// ApproveContainment transitions CONTAINMENT_PROPOSED -> APPROVED under
// incident.approve.
func (s *IncidentService) ApproveContainment(incidentID, actor string, at time.Time) (domain.IncidentRecord, error) {
	return s.transition(incidentID, allowedContainmentProposed, domain.IncidentStateApproved,
		incidentActionApprove, "CONTAINMENT_APPROVED", actor, at, "", false)
}

// ExecuteResponse transitions APPROVED -> RESPONSE_EXECUTED under
// incident.execute.
func (s *IncidentService) ExecuteResponse(incidentID, actor string, at time.Time) (domain.IncidentRecord, error) {
	return s.transition(incidentID, allowedApproved, domain.IncidentStateResponseExecuted,
		incidentActionExecute, "RESPONSE_EXECUTED", actor, at, "", false)
}

// Verify transitions RESPONSE_EXECUTED -> VERIFYING under incident.triage.
func (s *IncidentService) Verify(incidentID, actor string, at time.Time) (domain.IncidentRecord, error) {
	return s.transition(incidentID, allowedResponseExecuted, domain.IncidentStateVerifying,
		incidentActionTriage, "VERIFYING", actor, at, "", false)
}

// Resolve transitions VERIFYING -> RESOLVED under incident.triage.
func (s *IncidentService) Resolve(incidentID, actor string, at time.Time) (domain.IncidentRecord, error) {
	return s.transition(incidentID, allowedVerifying, domain.IncidentStateResolved,
		incidentActionTriage, "RESOLVED", actor, at, "", false)
}

// Close transitions RESOLVED -> CLOSED under incident.triage.
func (s *IncidentService) Close(incidentID, actor string, at time.Time) (domain.IncidentRecord, error) {
	return s.transition(incidentID, allowedResolved, domain.IncidentStateClosed,
		incidentActionTriage, "CLOSED", actor, at, "", false)
}

// Get returns the incident only when it exists and belongs to tenantID. An
// unknown id and a tenant mismatch (including a blank tenant) raise the same
// indistinguishable ValidationError.
func (s *IncidentService) Get(incidentID, tenantID string) (domain.IncidentRecord, error) {
	record, found, err := s.incidentStore.FindByIncidentID(incidentID)
	if err != nil {
		return domain.IncidentRecord{}, err
	}
	if !found || record.TenantID != tenantID {
		return domain.IncidentRecord{}, domain.NewValidationError("unknown incidentId: %s", incidentID)
	}
	return record, nil
}

// Incidents returns the tenant's records in creation order; a blank tenant
// matches nothing (fail-closed).
func (s *IncidentService) Incidents(tenantID string) ([]domain.IncidentRecord, error) {
	if isBlank(tenantID) {
		return []domain.IncidentRecord{}, nil
	}
	return s.incidentStore.FindByTenant(tenantID)
}

// AuditTrail returns the audit store's records in append order.
func (s *IncidentService) AuditTrail() ([]domain.AuditRecord, error) {
	return s.auditStore.FindAll()
}

func (s *IncidentService) transition(
	incidentID string,
	allowedFrom []string,
	next domain.IncidentState,
	authAction, auditAction, actor string,
	at time.Time,
	auditDetail string,
	assignToActor bool,
) (domain.IncidentRecord, error) {
	tenantForAudit, err := s.tenantOfRecord(incidentID)
	if err != nil {
		return domain.IncidentRecord{}, err
	}
	if err := s.requireAuthorized(actor, authAction, incidentID, at, tenantForAudit); err != nil {
		return domain.IncidentRecord{}, err
	}
	current, err := s.requireRecord(incidentID)
	if err != nil {
		return domain.IncidentRecord{}, err
	}
	if !stateAllowed(current.State, allowedFrom) {
		return domain.IncidentRecord{}, domain.NewStateError(
			"incident must be %s for %s: %s", formatStateSet(allowedFrom), auditAction, incidentID)
	}
	updated := current.WithState(next, at)
	if assignToActor {
		updated = updated.WithAssignee(actor)
	}
	if _, err := s.incidentStore.Save(updated); err != nil {
		return domain.IncidentRecord{}, err
	}
	if err := s.addAudit(actor, auditAction, incidentID, at, auditDetail, updated.TenantID); err != nil {
		return domain.IncidentRecord{}, err
	}
	return updated, nil
}

func (s *IncidentService) requireAuthorized(
	actor, action, targetIDForAudit string,
	at time.Time,
	tenantIDForAudit string,
) error {
	if err := requireNonBlank(actor, "actor"); err != nil {
		return err
	}
	if !s.identityPort.Authorize(actor, action) {
		if err := s.addAudit(actor, "AUTH_DENIED", targetIDForAudit, at, action, tenantIDForAudit); err != nil {
			return err
		}
		return domain.NewStateError("unauthorized")
	}
	return nil
}

func (s *IncidentService) requireRecord(incidentID string) (domain.IncidentRecord, error) {
	if err := requireNonBlank(incidentID, "incidentId"); err != nil {
		return domain.IncidentRecord{}, err
	}
	record, found, err := s.incidentStore.FindByIncidentID(incidentID)
	if err != nil {
		return domain.IncidentRecord{}, err
	}
	if !found {
		return domain.IncidentRecord{}, domain.NewValidationError("unknown incidentId: %s", incidentID)
	}
	return record, nil
}

func (s *IncidentService) addAudit(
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

// tenantOfRecord returns the stored record's tenant, or "" when unknown.
func (s *IncidentService) tenantOfRecord(incidentID string) (string, error) {
	record, found, err := s.incidentStore.FindByIncidentID(incidentID)
	if err != nil {
		return "", err
	}
	if !found {
		return "", nil
	}
	return blankToNull(record.TenantID), nil
}

func stateAllowed(state domain.IncidentState, allowed []string) bool {
	for _, candidate := range allowed {
		if string(state) == candidate {
			return true
		}
	}
	return false
}
