package application

import (
	"time"

	"aegis-core/internal/domain"
)

const enrolmentManageAction = "enrolment.manage"

// EnrolmentService is the endpoint enrolment lifecycle use case (RL04 section
// 5; stub semantics for C7/ST-6/P3-SM-05).
//
// Path: DISCOVERED -> ENROLMENT_PENDING -> ENROLLING -> AUTHENTICATED ->
// CONFIGURED -> ACTIVE, with DEGRADED/STALE reachable from ACTIVE, REJECTED
// from discovery/enrolment-pending, REVOKED from any non-terminal state, and
// DECOMMISSIONED from REVOKED or STALE. Illegal transitions return a
// StateError and leave the record unchanged; unknown endpoint ids return a
// ValidationError (consistent with PolicyLifecycleService).
//
// Authorization gate (S5, deny-by-default): every operator mutating method
// first requires a non-blank actor (ValidationError before any authorization
// check) and identityPort.Authorize(actor, "enrolment.manage"). A denied actor
// is audited as AUTH_DENIED and then rejected with StateError("unauthorized");
// nothing is mutated. Every successful transition is audited with the
// caller-supplied actor and instant; no transition reads a clock.
//
// Discovery is idempotent: discovering an already-known endpoint returns the
// existing record unchanged (never a silent overwrite; RL04 section 5) and
// audits DISCOVER only for the first discovery. A heartbeat always updates
// lastSeenAt; it audits HEARTBEAT only when it recovers a DEGRADED endpoint
// to ACTIVE.
//
// Tenant (ADR-0009 section 4): Discover takes the server-derived tenantID
// (before actor); validation order is blank actor, authorization, then field
// checks. Every audit record carries the record's tenant; an AUTH_DENIED
// audit carries the attempted tenant for Discover and the existing record's
// tenant for transitions when known. The scoped lookups fail closed (unknown
// id and tenant mismatch indistinguishable; a blank tenant matches nothing).
type EnrolmentService struct {
	identityPort   domain.IdentityPort
	enrolmentStore domain.EnrolmentStore
	auditStore     domain.AuditStore
}

// NewEnrolmentService validates dependencies and builds the enrolment service.
func NewEnrolmentService(
	identityPort domain.IdentityPort,
	enrolmentStore domain.EnrolmentStore,
	auditStore domain.AuditStore,
) (*EnrolmentService, error) {
	if identityPort == nil {
		return nil, domain.NewValidationError("identityPort must not be null")
	}
	if enrolmentStore == nil {
		return nil, domain.NewValidationError("enrolmentStore must not be null")
	}
	if auditStore == nil {
		return nil, domain.NewValidationError("auditStore must not be null")
	}
	return &EnrolmentService{
		identityPort:   identityPort,
		enrolmentStore: enrolmentStore,
		auditStore:     auditStore,
	}, nil
}

// Discover registers an endpoint in DISCOVERED state. Discovering an already
// known endpoint returns the existing record unchanged (idempotent by endpoint
// id) and writes no audit record.
func (s *EnrolmentService) Discover(
	endpointID, agentName, credentialRef, tenantID, actor string,
	at time.Time,
) (domain.EnrolmentRecord, error) {
	if err := s.requireAuthorized(actor, endpointID, at, blankToNull(tenantID)); err != nil {
		return domain.EnrolmentRecord{}, err
	}
	if err := requireNonBlank(endpointID, "endpointId"); err != nil {
		return domain.EnrolmentRecord{}, err
	}
	if err := requireNonBlank(tenantID, "tenantId"); err != nil {
		return domain.EnrolmentRecord{}, err
	}
	existing, found, err := s.enrolmentStore.FindByEndpointID(endpointID)
	if err != nil {
		return domain.EnrolmentRecord{}, err
	}
	if found {
		return existing, nil
	}
	created := domain.EnrolmentRecord{
		EndpointID:    endpointID,
		AgentName:     agentName,
		State:         domain.EnrolmentStateDiscovered,
		CredentialRef: credentialRef,
		TenantID:      tenantID,
	}
	stored, err := s.enrolmentStore.Save(created)
	if err != nil {
		return domain.EnrolmentRecord{}, err
	}
	if err := s.addAudit(actor, "DISCOVER", endpointID, at, "", tenantID); err != nil {
		return domain.EnrolmentRecord{}, err
	}
	return stored, nil
}

// BeginEnrolment transitions DISCOVERED -> ENROLMENT_PENDING.
func (s *EnrolmentService) BeginEnrolment(endpointID, actor string, at time.Time) (domain.EnrolmentRecord, error) {
	return s.transition(
		endpointID,
		[]string{"DISCOVERED"},
		domain.EnrolmentStateEnrolmentPending,
		actor,
		at,
		"BEGIN_ENROLMENT",
		false,
	)
}

// StartEnrolment transitions ENROLMENT_PENDING -> ENROLLING.
func (s *EnrolmentService) StartEnrolment(endpointID, actor string, at time.Time) (domain.EnrolmentRecord, error) {
	return s.transition(
		endpointID,
		[]string{"ENROLMENT_PENDING"},
		domain.EnrolmentStateEnrolling,
		actor,
		at,
		"START_ENROLMENT",
		false,
	)
}

// MarkAuthenticated transitions ENROLLING -> AUTHENTICATED.
func (s *EnrolmentService) MarkAuthenticated(endpointID, actor string, at time.Time) (domain.EnrolmentRecord, error) {
	return s.transition(
		endpointID,
		[]string{"ENROLLING"},
		domain.EnrolmentStateAuthenticated,
		actor,
		at,
		"AUTHENTICATED",
		false,
	)
}

// MarkConfigured transitions AUTHENTICATED -> CONFIGURED.
func (s *EnrolmentService) MarkConfigured(endpointID, actor string, at time.Time) (domain.EnrolmentRecord, error) {
	return s.transition(
		endpointID,
		[]string{"AUTHENTICATED"},
		domain.EnrolmentStateConfigured,
		actor,
		at,
		"CONFIGURED",
		false,
	)
}

// MarkActive transitions CONFIGURED -> ACTIVE and records lastSeenAt.
func (s *EnrolmentService) MarkActive(endpointID, actor string, at time.Time) (domain.EnrolmentRecord, error) {
	return s.transition(
		endpointID,
		[]string{"CONFIGURED"},
		domain.EnrolmentStateActive,
		actor,
		at,
		"ACTIVE",
		true,
	)
}

// Degrade transitions ACTIVE -> DEGRADED.
func (s *EnrolmentService) Degrade(endpointID, actor string, at time.Time) (domain.EnrolmentRecord, error) {
	return s.transition(
		endpointID,
		[]string{"ACTIVE"},
		domain.EnrolmentStateDegraded,
		actor,
		at,
		"DEGRADED",
		false,
	)
}

// MarkStale transitions ACTIVE|DEGRADED -> STALE.
func (s *EnrolmentService) MarkStale(endpointID, actor string, at time.Time) (domain.EnrolmentRecord, error) {
	return s.transition(
		endpointID,
		[]string{"ACTIVE", "DEGRADED"},
		domain.EnrolmentStateStale,
		actor,
		at,
		"STALE",
		false,
	)
}

// Revoke transitions any non-terminal state -> REVOKED.
func (s *EnrolmentService) Revoke(endpointID, actor string, at time.Time) (domain.EnrolmentRecord, error) {
	return s.transition(
		endpointID,
		[]string{
			"DISCOVERED",
			"ENROLMENT_PENDING",
			"ENROLLING",
			"AUTHENTICATED",
			"CONFIGURED",
			"ACTIVE",
			"DEGRADED",
			"STALE",
		},
		domain.EnrolmentStateRevoked,
		actor,
		at,
		"REVOKE",
		false,
	)
}

// Decommission transitions REVOKED|STALE -> DECOMMISSIONED.
func (s *EnrolmentService) Decommission(endpointID, actor string, at time.Time) (domain.EnrolmentRecord, error) {
	return s.transition(
		endpointID,
		[]string{"REVOKED", "STALE"},
		domain.EnrolmentStateDecommissioned,
		actor,
		at,
		"DECOMMISSION",
		false,
	)
}

// Reject transitions DISCOVERED|ENROLMENT_PENDING -> REJECTED.
func (s *EnrolmentService) Reject(endpointID, actor string, at time.Time) (domain.EnrolmentRecord, error) {
	return s.transition(
		endpointID,
		[]string{"DISCOVERED", "ENROLMENT_PENDING"},
		domain.EnrolmentStateRejected,
		actor,
		at,
		"REJECT",
		false,
	)
}

// Heartbeat records an agent heartbeat: ACTIVE|DEGRADED -> ACTIVE with
// lastSeenAt set to at. Audits HEARTBEAT only on recovery from DEGRADED.
func (s *EnrolmentService) Heartbeat(endpointID, actor string, at time.Time) (domain.EnrolmentRecord, error) {
	if err := s.requireAuthorized(actor, endpointID, at, s.tenantOfRecord(endpointID)); err != nil {
		return domain.EnrolmentRecord{}, err
	}
	return s.doHeartbeat(endpointID, actor, at)
}

// Get returns the record regardless of tenant (legacy unscoped lookup; new
// callers must use GetForTenant). Unknown ids return a ValidationError.
func (s *EnrolmentService) Get(endpointID string) (domain.EnrolmentRecord, error) {
	return s.requireRecord(endpointID)
}

// GetForTenant returns the record only when it exists and belongs to tenantID.
// An unknown id and a tenant mismatch (including a blank tenant) return the
// same indistinguishable ValidationError.
func (s *EnrolmentService) GetForTenant(endpointID, tenantID string) (domain.EnrolmentRecord, error) {
	record, found, err := s.enrolmentStore.FindByEndpointID(endpointID)
	if err != nil {
		return domain.EnrolmentRecord{}, err
	}
	if !found || record.TenantID != tenantID {
		return domain.EnrolmentRecord{}, domain.NewValidationError("unknown endpointId: %s", endpointID)
	}
	return record, nil
}

// Endpoints returns a copy of all enrolment records, in discovery order
// (legacy unscoped listing; new callers must use EndpointsForTenant).
func (s *EnrolmentService) Endpoints() ([]domain.EnrolmentRecord, error) {
	return s.enrolmentStore.FindAll()
}

// EndpointsForTenant returns a copy of the records belonging to tenantID, in
// discovery order; a blank tenant matches nothing (fail-closed).
func (s *EnrolmentService) EndpointsForTenant(tenantID string) ([]domain.EnrolmentRecord, error) {
	if isBlank(tenantID) {
		return []domain.EnrolmentRecord{}, nil
	}
	return s.enrolmentStore.FindByTenant(tenantID)
}

// AuditTrail returns the audit store's records in append order.
func (s *EnrolmentService) AuditTrail() ([]domain.AuditRecord, error) {
	return s.auditStore.FindAll()
}

func (s *EnrolmentService) doHeartbeat(endpointID, auditActor string, at time.Time) (domain.EnrolmentRecord, error) {
	current, err := s.requireRecord(endpointID)
	if err != nil {
		return domain.EnrolmentRecord{}, err
	}
	if current.State != domain.EnrolmentStateActive && current.State != domain.EnrolmentStateDegraded {
		return domain.EnrolmentRecord{}, domain.NewStateError(
			"endpoint must be ACTIVE or DEGRADED for HEARTBEAT: %s", endpointID)
	}
	recovered := current.State == domain.EnrolmentStateDegraded
	updated := current.WithState(domain.EnrolmentStateActive).WithLastSeen(at)
	if _, err := s.enrolmentStore.Save(updated); err != nil {
		return domain.EnrolmentRecord{}, err
	}
	if recovered {
		if err := s.addAudit(auditActor, "HEARTBEAT", endpointID, at, "", updated.TenantID); err != nil {
			return domain.EnrolmentRecord{}, err
		}
	}
	return updated, nil
}

func (s *EnrolmentService) transition(
	endpointID string,
	allowedFrom []string,
	next domain.EnrolmentState,
	actor string,
	at time.Time,
	action string,
	setLastSeenAt bool,
) (domain.EnrolmentRecord, error) {
	if err := s.requireAuthorized(actor, endpointID, at, s.tenantOfRecord(endpointID)); err != nil {
		return domain.EnrolmentRecord{}, err
	}
	current, err := s.requireRecord(endpointID)
	if err != nil {
		return domain.EnrolmentRecord{}, err
	}
	allowed := false
	for _, candidate := range allowedFrom {
		if string(current.State) == candidate {
			allowed = true
			break
		}
	}
	if !allowed {
		return domain.EnrolmentRecord{}, domain.NewStateError(
			"endpoint must be %s for %s: %s", formatStateSet(allowedFrom), action, endpointID)
	}
	updated := current.WithState(next)
	if setLastSeenAt {
		updated = updated.WithLastSeen(at)
	}
	if _, err := s.enrolmentStore.Save(updated); err != nil {
		return domain.EnrolmentRecord{}, err
	}
	if err := s.addAudit(actor, action, endpointID, at, "", updated.TenantID); err != nil {
		return domain.EnrolmentRecord{}, err
	}
	return updated, nil
}

func (s *EnrolmentService) requireAuthorized(actor, endpointID string, at time.Time, tenantID string) error {
	if err := requireNonBlank(actor, "actor"); err != nil {
		return err
	}
	if !s.identityPort.Authorize(actor, enrolmentManageAction) {
		if err := s.addAudit(actor, "AUTH_DENIED", endpointID, at, "", tenantID); err != nil {
			return err
		}
		return domain.NewStateError("unauthorized")
	}
	return nil
}

func (s *EnrolmentService) requireRecord(endpointID string) (domain.EnrolmentRecord, error) {
	if err := requireNonBlank(endpointID, "endpointId"); err != nil {
		return domain.EnrolmentRecord{}, err
	}
	record, found, err := s.enrolmentStore.FindByEndpointID(endpointID)
	if err != nil {
		return domain.EnrolmentRecord{}, err
	}
	if !found {
		return domain.EnrolmentRecord{}, domain.NewValidationError("unknown endpointId: %s", endpointID)
	}
	return record, nil
}

func (s *EnrolmentService) addAudit(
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

// tenantOfRecord returns the stored record's tenant, or "" when unknown (for
// denied audits).
func (s *EnrolmentService) tenantOfRecord(endpointID string) string {
	if endpointID == "" {
		return ""
	}
	record, found, err := s.enrolmentStore.FindByEndpointID(endpointID)
	if err != nil || !found {
		return ""
	}
	return blankToNull(record.TenantID)
}
