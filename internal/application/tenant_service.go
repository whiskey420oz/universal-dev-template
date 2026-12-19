package application

import (
	"time"

	"aegis-core/internal/domain"
)

const tenantManageAction = "tenant.manage"

// TenantService is the tenant lifecycle use case (managed SOC / RL08 section
// 2): tenant records and appliance bindings live behind the injected
// TenantStore, and the audit trail lives in the injected AuditStore.
//
// Path enforced here: ACTIVE -> SUSPENDED -> OFFBOARDING -> EXPORTED ->
// DELETED, with OFFBOARDING also reachable directly from ACTIVE. Illegal
// transitions return a StateError and leave the record unchanged; unknown
// tenant ids return a ValidationError. Appliance bindings are keyed by
// appliance id (an appliance is bound to at most one tenant at a time) and may
// be created only for an ACTIVE tenant. Every successful transition sets
// updatedAt to the caller-supplied instant and is audited with the
// caller-supplied actor; no transition reads a clock.
//
// Authorization gate (S5, deny-by-default): every mutating method first
// requires a non-blank actor (ValidationError, no audit record) and
// identityPort.Authorize(actor, "tenant.manage"). The gate runs before
// unknown-id, field and state checks. A denied actor is audited as AUTH_DENIED
// (target is the attempted tenant id, or "tenant" when that id is blank; for
// revokeApplianceBinding the target is the appliance id and the audited tenant
// is the bound tenant when known; detail is the attempted action such as
// CREATE_TENANT; tenant is the attempted tenant id, empty when blank) and then
// rejected with StateError("unauthorized"); nothing is mutated.
//
// SUSPENDED is SOC-side only (ADR-0009): SOC access is paused while the
// tenant's appliance keeps protecting locally; disabling protection is a
// separate high-impact exception, never a tenant-status side effect.
type TenantService struct {
	identityPort domain.IdentityPort
	tenantStore  domain.TenantStore
	auditStore   domain.AuditStore
}

// NewTenantService validates dependencies and builds the tenant service.
func NewTenantService(
	identityPort domain.IdentityPort,
	tenantStore domain.TenantStore,
	auditStore domain.AuditStore,
) (*TenantService, error) {
	if identityPort == nil {
		return nil, domain.NewValidationError("identityPort must not be null")
	}
	if tenantStore == nil {
		return nil, domain.NewValidationError("tenantStore must not be null")
	}
	if auditStore == nil {
		return nil, domain.NewValidationError("auditStore must not be null")
	}
	return &TenantService{
		identityPort: identityPort,
		tenantStore:  tenantStore,
		auditStore:   auditStore,
	}, nil
}

// CreateTenant creates an ACTIVE tenant record.
func (s *TenantService) CreateTenant(tenantID, displayName, actor string, at time.Time) (domain.TenantRecord, error) {
	if err := s.requireAuthorized(actor, "CREATE_TENANT", tenantID, at, blankToNull(tenantID)); err != nil {
		return domain.TenantRecord{}, err
	}
	if err := requireNonBlank(tenantID, "tenantId"); err != nil {
		return domain.TenantRecord{}, err
	}
	if err := requireNonBlank(displayName, "displayName"); err != nil {
		return domain.TenantRecord{}, err
	}
	if _, found, err := s.tenantStore.FindTenant(tenantID); err != nil {
		return domain.TenantRecord{}, err
	} else if found {
		return domain.TenantRecord{}, domain.NewValidationError("duplicate tenantId")
	}
	created := domain.TenantRecord{
		TenantID:    tenantID,
		DisplayName: displayName,
		State:       domain.TenantStateActive,
		CreatedAt:   at,
		UpdatedAt:   at,
	}
	stored, err := s.tenantStore.SaveTenant(created)
	if err != nil {
		return domain.TenantRecord{}, err
	}
	if err := s.addAudit(actor, "TENANT_CREATED", tenantID, at, "", tenantID); err != nil {
		return domain.TenantRecord{}, err
	}
	return stored, nil
}

// Suspend suspends a tenant (SOC-side only; appliance local protection
// continues, ADR-0009).
func (s *TenantService) Suspend(tenantID, actor string, at time.Time) (domain.TenantRecord, error) {
	return s.transition(
		tenantID,
		[]string{"ACTIVE"},
		domain.TenantStateSuspended,
		"SUSPEND_TENANT",
		"TENANT_SUSPENDED",
		actor,
		at,
	)
}

// BeginOffboarding transitions ACTIVE|SUSPENDED -> OFFBOARDING.
func (s *TenantService) BeginOffboarding(tenantID, actor string, at time.Time) (domain.TenantRecord, error) {
	return s.transition(
		tenantID,
		[]string{"ACTIVE", "SUSPENDED"},
		domain.TenantStateOffboarding,
		"BEGIN_OFFBOARDING",
		"OFFBOARDING_STARTED",
		actor,
		at,
	)
}

// MarkExported transitions OFFBOARDING -> EXPORTED, recording the manifest
// SHA-256 as the audit detail.
func (s *TenantService) MarkExported(
	tenantID, manifestSHA256, actor string,
	at time.Time,
) (domain.TenantRecord, error) {
	if err := s.requireAuthorized(actor, "MARK_EXPORTED", tenantID, at, blankToNull(tenantID)); err != nil {
		return domain.TenantRecord{}, err
	}
	if err := requireNonBlank(manifestSHA256, "manifestSha256"); err != nil {
		return domain.TenantRecord{}, err
	}
	current, err := s.requireTenant(tenantID)
	if err != nil {
		return domain.TenantRecord{}, err
	}
	if current.State != domain.TenantStateOffboarding {
		return domain.TenantRecord{}, domain.NewStateError(
			"tenant must be OFFBOARDING for TENANT_EXPORTED: %s", tenantID)
	}
	updated := current.WithState(domain.TenantStateExported, at)
	if _, err := s.tenantStore.SaveTenant(updated); err != nil {
		return domain.TenantRecord{}, err
	}
	if err := s.addAudit(actor, "TENANT_EXPORTED", tenantID, at, manifestSHA256, tenantID); err != nil {
		return domain.TenantRecord{}, err
	}
	return updated, nil
}

// DeleteTenant transitions EXPORTED -> DELETED.
func (s *TenantService) DeleteTenant(tenantID, actor string, at time.Time) (domain.TenantRecord, error) {
	return s.transition(
		tenantID,
		[]string{"EXPORTED"},
		domain.TenantStateDeleted,
		"DELETE_TENANT",
		"TENANT_DELETED",
		actor,
		at,
	)
}

// BindAppliance binds applianceID to tenantID. Only an ACTIVE tenant may hold
// a binding, and an appliance can be bound to at most one tenant at a time.
func (s *TenantService) BindAppliance(
	tenantID, applianceID, credentialRef, actor string,
	at time.Time,
) (domain.ApplianceBinding, error) {
	if err := s.requireAuthorized(actor, "BIND_APPLIANCE", tenantID, at, blankToNull(tenantID)); err != nil {
		return domain.ApplianceBinding{}, err
	}
	if err := requireNonBlank(applianceID, "applianceId"); err != nil {
		return domain.ApplianceBinding{}, err
	}
	if err := requireNonBlank(credentialRef, "credentialRef"); err != nil {
		return domain.ApplianceBinding{}, err
	}
	tenant, err := s.requireTenant(tenantID)
	if err != nil {
		return domain.ApplianceBinding{}, err
	}
	if tenant.State != domain.TenantStateActive {
		return domain.ApplianceBinding{}, domain.NewStateError(
			"tenant must be ACTIVE to bind appliance: %s", tenantID)
	}
	if _, found, err := s.tenantStore.FindBindingByApplianceID(applianceID); err != nil {
		return domain.ApplianceBinding{}, err
	} else if found {
		return domain.ApplianceBinding{}, domain.NewStateError("appliance already bound: %s", applianceID)
	}
	binding := domain.ApplianceBinding{
		TenantID:      tenantID,
		ApplianceID:   applianceID,
		CredentialRef: credentialRef,
		BoundAt:       at,
	}
	stored, err := s.tenantStore.SaveBinding(binding)
	if err != nil {
		return domain.ApplianceBinding{}, err
	}
	if err := s.addAudit(actor, "APPLIANCE_BOUND", applianceID, at, "", tenantID); err != nil {
		return domain.ApplianceBinding{}, err
	}
	return stored, nil
}

// RevokeApplianceBinding removes the binding for applianceID.
func (s *TenantService) RevokeApplianceBinding(applianceID, actor string, at time.Time) (domain.ApplianceBinding, error) {
	if err := s.requireAuthorized(
		actor, "REVOKE_APPLIANCE_BINDING", applianceID, at, s.tenantOfBinding(applianceID)); err != nil {
		return domain.ApplianceBinding{}, err
	}
	if err := requireNonBlank(applianceID, "applianceId"); err != nil {
		return domain.ApplianceBinding{}, err
	}
	removed, found, err := s.tenantStore.DeleteBinding(applianceID)
	if err != nil {
		return domain.ApplianceBinding{}, err
	}
	if !found {
		return domain.ApplianceBinding{}, domain.NewValidationError("unknown applianceId: %s", applianceID)
	}
	if err := s.addAudit(actor, "APPLIANCE_UNBOUND", applianceID, at, "", removed.TenantID); err != nil {
		return domain.ApplianceBinding{}, err
	}
	return removed, nil
}

// GetTenant returns the tenant for tenantID; unknown ids return a
// ValidationError.
func (s *TenantService) GetTenant(tenantID string) (domain.TenantRecord, error) {
	return s.requireTenant(tenantID)
}

// Tenants returns a copy of all tenant records, in creation order.
func (s *TenantService) Tenants() ([]domain.TenantRecord, error) {
	return s.tenantStore.FindAllTenants()
}

// Bindings returns a copy of all appliance bindings, in binding order.
func (s *TenantService) Bindings() ([]domain.ApplianceBinding, error) {
	return s.tenantStore.FindAllBindings()
}

// AuditTrail returns the audit store's records in append order.
func (s *TenantService) AuditTrail() ([]domain.AuditRecord, error) {
	return s.auditStore.FindAll()
}

func (s *TenantService) transition(
	tenantID string,
	allowedFrom []string,
	next domain.TenantState,
	attemptedAction, auditAction, actor string,
	at time.Time,
) (domain.TenantRecord, error) {
	if err := s.requireAuthorized(actor, attemptedAction, tenantID, at, blankToNull(tenantID)); err != nil {
		return domain.TenantRecord{}, err
	}
	current, err := s.requireTenant(tenantID)
	if err != nil {
		return domain.TenantRecord{}, err
	}
	allowed := false
	for _, candidate := range allowedFrom {
		if string(current.State) == candidate {
			allowed = true
			break
		}
	}
	if !allowed {
		return domain.TenantRecord{}, domain.NewStateError(
			"tenant must be %s for %s: %s", formatStateSet(allowedFrom), auditAction, tenantID)
	}
	updated := current.WithState(next, at)
	if _, err := s.tenantStore.SaveTenant(updated); err != nil {
		return domain.TenantRecord{}, err
	}
	if err := s.addAudit(actor, auditAction, tenantID, at, "", updated.TenantID); err != nil {
		return domain.TenantRecord{}, err
	}
	return updated, nil
}

func (s *TenantService) requireAuthorized(
	actor, action, targetIDForAudit string,
	at time.Time,
	tenantIDForAudit string,
) error {
	if err := requireNonBlank(actor, "actor"); err != nil {
		return err
	}
	if !s.identityPort.Authorize(actor, tenantManageAction) {
		target := targetIDForAudit
		if isBlank(target) {
			target = "tenant"
		}
		if err := s.addAudit(actor, "AUTH_DENIED", target, at, action, blankToNull(tenantIDForAudit)); err != nil {
			return err
		}
		return domain.NewStateError("unauthorized")
	}
	return nil
}

func (s *TenantService) requireTenant(tenantID string) (domain.TenantRecord, error) {
	if err := requireNonBlank(tenantID, "tenantId"); err != nil {
		return domain.TenantRecord{}, err
	}
	tenant, found, err := s.tenantStore.FindTenant(tenantID)
	if err != nil {
		return domain.TenantRecord{}, err
	}
	if !found {
		return domain.TenantRecord{}, domain.NewValidationError("unknown tenantId: %s", tenantID)
	}
	return tenant, nil
}

// tenantOfBinding returns the tenant of the binding for applianceID, or ""
// when unknown (for denied audits).
func (s *TenantService) tenantOfBinding(applianceID string) string {
	if applianceID == "" {
		return ""
	}
	binding, found, err := s.tenantStore.FindBindingByApplianceID(applianceID)
	if err != nil || !found {
		return ""
	}
	return blankToNull(binding.TenantID)
}

func (s *TenantService) addAudit(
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
