package application

import (
	"time"

	"aegis-core/internal/domain"
)

const (
	policyManageAction   = "policy.manage"
	policyTargetFallback = "policy"
)

// PolicyLifecycleService is the policy lifecycle use case (RL04 section 4;
// RL05 section 1 exceptions; RULES S5, C8, C10).
//
// Path: DRAFT -> IN_REVIEW -> APPROVED -> DEPLOYED, with REJECTED reachable
// from review and SUPERSEDED for a deployed policy displaced by a newer deploy.
// Only one policy is deployed at a time; deploying supersedes the current
// deployed policy and remembers it as the single global rollback target, and
// rollback swaps the displaced policy back into that slot. The record store and
// audit trail live behind injected ports so they survive a restart when durable
// implementations are wired. No transition reads a clock; every instant is
// caller-supplied.
//
// Authorization gate: every mutating method first requires a non-blank actor
// (ValidationError, no audit) and identityPort.Authorize(actor,
// "policy.manage"). A denied actor is audited as AUTH_DENIED with the attempted
// action as detail and then rejected with a StateError("unauthorized"); nothing
// is mutated.
//
// Tenant scoping (ADR-0009 section 4): propose rejects a blank tenantId after
// the authorization gate, audit records carry the policy's tenant, and the
// scoped lookups fail closed: an unknown id and a tenant mismatch raise the
// same ValidationError("unknown policyId: <id>"). The unscoped lookups remain
// for legacy-stub compatibility; new callers must use the scoped forms.
type PolicyLifecycleService struct {
	identityPort domain.IdentityPort
	policyStore  domain.PolicyStore
	auditStore   domain.AuditStore
}

// NewPolicyLifecycleService validates dependencies and builds the service.
func NewPolicyLifecycleService(
	identityPort domain.IdentityPort,
	policyStore domain.PolicyStore,
	auditStore domain.AuditStore,
) (*PolicyLifecycleService, error) {
	if identityPort == nil {
		return nil, domain.NewValidationError("identityPort must not be null")
	}
	if policyStore == nil {
		return nil, domain.NewValidationError("policyStore must not be null")
	}
	if auditStore == nil {
		return nil, domain.NewValidationError("auditStore must not be null")
	}
	return &PolicyLifecycleService{
		identityPort: identityPort,
		policyStore:  policyStore,
		auditStore:   auditStore,
	}, nil
}

// Propose saves a DRAFT policy as the first version under its policy id.
func (s *PolicyLifecycleService) Propose(policy *domain.Policy, actor string, at time.Time) (domain.Policy, error) {
	if policy == nil {
		return domain.Policy{}, domain.NewValidationError("policy must not be null")
	}
	target := policyTargetFallback
	if policy.PolicyID != "" {
		target = policy.PolicyID
	}
	if err := s.requireAuthorized(actor, "PROPOSE", target, at, blankToNull(policy.TenantID)); err != nil {
		return domain.Policy{}, err
	}
	if err := requireNonBlank(policy.PolicyID, "policyId"); err != nil {
		return domain.Policy{}, err
	}
	if err := requireNonBlank(policy.Version, "version"); err != nil {
		return domain.Policy{}, err
	}
	if err := requireNonBlank(policy.Action, "action"); err != nil {
		return domain.Policy{}, err
	}
	if err := requireNonBlank(policy.TenantID, "tenantId"); err != nil {
		return domain.Policy{}, err
	}
	if policy.State != domain.PolicyStateDraft {
		return domain.Policy{}, domain.NewStateError("policy must be DRAFT to propose: %s", policy.PolicyID)
	}
	if _, found, err := s.policyStore.FindByPolicyID(policy.PolicyID); err != nil {
		return domain.Policy{}, err
	} else if found {
		return domain.Policy{}, domain.NewValidationError("duplicate policyId: %s", policy.PolicyID)
	}
	stored, err := s.policyStore.Save(*policy)
	if err != nil {
		return domain.Policy{}, err
	}
	if err := s.addAudit(actor, "PROPOSE", policy.PolicyID, at, "", policy.TenantID); err != nil {
		return domain.Policy{}, err
	}
	return stored, nil
}

// Review transitions DRAFT -> IN_REVIEW.
func (s *PolicyLifecycleService) Review(policyID, actor string, at time.Time) (domain.Policy, error) {
	if err := s.requireAuthorizedForPolicy(actor, "REVIEW", policyID, at); err != nil {
		return domain.Policy{}, err
	}
	return s.transition(policyID, domain.PolicyStateDraft, domain.PolicyStateInReview, actor, at, "REVIEW", "")
}

// Approve transitions IN_REVIEW -> APPROVED.
func (s *PolicyLifecycleService) Approve(policyID, actor string, at time.Time) (domain.Policy, error) {
	if err := s.requireAuthorizedForPolicy(actor, "APPROVE", policyID, at); err != nil {
		return domain.Policy{}, err
	}
	return s.transition(policyID, domain.PolicyStateInReview, domain.PolicyStateApproved, actor, at, "APPROVE", "")
}

// ApproveException approves an IN_REVIEW policy with a recorded justification
// and a future expiration, audited as APPROVE_EXCEPTION with the justification
// as detail.
func (s *PolicyLifecycleService) ApproveException(
	policyID, actor, justification string,
	expiresAt, at time.Time,
) (domain.Policy, error) {
	if err := s.requireAuthorizedForPolicy(actor, "APPROVE_EXCEPTION", policyID, at); err != nil {
		return domain.Policy{}, err
	}
	current, err := s.requirePolicy(policyID)
	if err != nil {
		return domain.Policy{}, err
	}
	if current.State != domain.PolicyStateInReview {
		return domain.Policy{}, domain.NewStateError(
			"policy must be IN_REVIEW to approve with exception: %s", policyID)
	}
	if isBlank(justification) || expiresAt.IsZero() || at.IsZero() || !expiresAt.After(at) {
		return domain.Policy{}, domain.NewValidationError(
			"exception approval requires a justification and an expiration after the approval time")
	}
	updated := current.WithState(domain.PolicyStateApproved)
	if _, err := s.policyStore.Save(updated); err != nil {
		return domain.Policy{}, err
	}
	if err := s.addAudit(actor, "APPROVE_EXCEPTION", policyID, at, justification, current.TenantID); err != nil {
		return domain.Policy{}, err
	}
	return updated, nil
}

// Deploy transitions APPROVED -> DEPLOYED, superseding the currently deployed
// policy and remembering it as the rollback target.
func (s *PolicyLifecycleService) Deploy(policyID, actor string, at time.Time) (domain.Policy, error) {
	if err := s.requireAuthorizedForPolicy(actor, "DEPLOY", policyID, at); err != nil {
		return domain.Policy{}, err
	}
	current, err := s.requirePolicy(policyID)
	if err != nil {
		return domain.Policy{}, err
	}
	if current.State != domain.PolicyStateApproved {
		return domain.Policy{}, domain.NewStateError("policy must be APPROVED to deploy: %s", policyID)
	}
	deployed, hasDeployed, err := s.policyStore.FindDeployed()
	if err != nil {
		return domain.Policy{}, err
	}
	previousID := ""
	if hasDeployed {
		previousID = deployed.PolicyID
	}
	if err := s.policyStore.SaveRollbackTargetID(previousID); err != nil {
		return domain.Policy{}, err
	}
	if hasDeployed {
		if _, err := s.policyStore.Save(deployed.WithState(domain.PolicyStateSuperseded)); err != nil {
			return domain.Policy{}, err
		}
	}
	updated := current.WithState(domain.PolicyStateDeployed)
	if _, err := s.policyStore.Save(updated); err != nil {
		return domain.Policy{}, err
	}
	if err := s.addAudit(actor, "DEPLOY", policyID, at, "", current.TenantID); err != nil {
		return domain.Policy{}, err
	}
	return updated, nil
}

// Rollback restores the remembered rollback target to DEPLOYED and displaces
// the currently deployed policy to SUPERSEDED (becoming the new target).
func (s *PolicyLifecycleService) Rollback(actor string, at time.Time) (domain.Policy, error) {
	previousDeployedID, err := s.policyStore.FindRollbackTargetID()
	if err != nil {
		return domain.Policy{}, err
	}
	target := policyTargetFallback
	if previousDeployedID != "" {
		target = previousDeployedID
	}
	tenantForAudit, err := s.tenantOfPolicy(previousDeployedID)
	if err != nil {
		return domain.Policy{}, err
	}
	if err := s.requireAuthorized(actor, "ROLLBACK", target, at, tenantForAudit); err != nil {
		return domain.Policy{}, err
	}
	if previousDeployedID == "" {
		return domain.Policy{}, domain.NewStateError("no previous deployed policy to roll back to")
	}
	previous, found, err := s.policyStore.FindByPolicyID(previousDeployedID)
	if err != nil {
		return domain.Policy{}, err
	}
	if !found {
		return domain.Policy{}, domain.NewStateError(
			"previous deployed policy not found: %s", previousDeployedID)
	}
	deployed, hasDeployed, err := s.policyStore.FindDeployed()
	if err != nil {
		return domain.Policy{}, err
	}
	if hasDeployed && deployed.PolicyID == previousDeployedID {
		return domain.Policy{}, domain.NewStateError(
			"previous deployed policy is already deployed: %s", previousDeployedID)
	}
	displacedID := ""
	if hasDeployed {
		displacedID = deployed.PolicyID
		if _, err := s.policyStore.Save(deployed.WithState(domain.PolicyStateSuperseded)); err != nil {
			return domain.Policy{}, err
		}
	}
	restored := previous.WithState(domain.PolicyStateDeployed)
	if _, err := s.policyStore.Save(restored); err != nil {
		return domain.Policy{}, err
	}
	if err := s.policyStore.SaveRollbackTargetID(displacedID); err != nil {
		return domain.Policy{}, err
	}
	if err := s.addAudit(actor, "ROLLBACK", restored.PolicyID, at, "", restored.TenantID); err != nil {
		return domain.Policy{}, err
	}
	return restored, nil
}

// Reject transitions IN_REVIEW -> REJECTED.
func (s *PolicyLifecycleService) Reject(policyID, actor string, at time.Time) (domain.Policy, error) {
	if err := s.requireAuthorizedForPolicy(actor, "REJECT", policyID, at); err != nil {
		return domain.Policy{}, err
	}
	return s.transition(policyID, domain.PolicyStateInReview, domain.PolicyStateRejected, actor, at, "REJECT", "")
}

// GetPolicy returns the policy stored under policyID regardless of tenant
// (legacy unscoped lookup; new callers must use GetPolicyForTenant).
func (s *PolicyLifecycleService) GetPolicy(policyID string) (domain.Policy, error) {
	return s.requirePolicy(policyID)
}

// GetPolicyForTenant returns the policy only when it exists and belongs to
// tenantID. An unknown id and a tenant mismatch (including a blank tenant)
// raise the same indistinguishable ValidationError.
func (s *PolicyLifecycleService) GetPolicyForTenant(policyID, tenantID string) (domain.Policy, error) {
	policy, found, err := s.policyStore.FindByPolicyID(policyID)
	if err != nil {
		return domain.Policy{}, err
	}
	if !found || policy.TenantID != tenantID {
		return domain.Policy{}, domain.NewValidationError("unknown policyId: %s", policyID)
	}
	return policy, nil
}

// DeployedPolicy returns the currently deployed policy regardless of tenant
// (legacy unscoped lookup; new callers must use DeployedPolicyForTenant).
func (s *PolicyLifecycleService) DeployedPolicy() (domain.Policy, bool, error) {
	return s.policyStore.FindDeployed()
}

// DeployedPolicyForTenant returns the deployed policy only when it belongs to
// tenantID; a blank tenant or a tenant mismatch yields false.
func (s *PolicyLifecycleService) DeployedPolicyForTenant(tenantID string) (domain.Policy, bool, error) {
	if isBlank(tenantID) {
		return domain.Policy{}, false, nil
	}
	return s.policyStore.FindDeployedByTenant(tenantID)
}

// AuditTrail returns the audit store's records in append order.
func (s *PolicyLifecycleService) AuditTrail() ([]domain.AuditRecord, error) {
	return s.auditStore.FindAll()
}

func (s *PolicyLifecycleService) transition(
	policyID string,
	expected, next domain.PolicyState,
	actor string,
	at time.Time,
	action, detail string,
) (domain.Policy, error) {
	current, err := s.requirePolicy(policyID)
	if err != nil {
		return domain.Policy{}, err
	}
	if current.State != expected {
		return domain.Policy{}, domain.NewStateError(
			"policy must be %s for %s: %s", expected, action, policyID)
	}
	updated := current.WithState(next)
	if _, err := s.policyStore.Save(updated); err != nil {
		return domain.Policy{}, err
	}
	if err := s.addAudit(actor, action, policyID, at, detail, current.TenantID); err != nil {
		return domain.Policy{}, err
	}
	return updated, nil
}

func (s *PolicyLifecycleService) requireAuthorizedForPolicy(
	actor, action, policyID string,
	at time.Time,
) error {
	tenantID, err := s.tenantOfPolicy(policyID)
	if err != nil {
		return err
	}
	return s.requireAuthorized(actor, action, policyID, at, tenantID)
}

func (s *PolicyLifecycleService) requireAuthorized(
	actor, action, targetIDForAudit string,
	at time.Time,
	tenantIDForAudit string,
) error {
	if err := requireNonBlank(actor, "actor"); err != nil {
		return err
	}
	if !s.identityPort.Authorize(actor, policyManageAction) {
		if err := s.addAudit(actor, "AUTH_DENIED", targetIDForAudit, at, action, tenantIDForAudit); err != nil {
			return err
		}
		return domain.NewStateError("unauthorized")
	}
	return nil
}

func (s *PolicyLifecycleService) requirePolicy(policyID string) (domain.Policy, error) {
	policy, found, err := s.policyStore.FindByPolicyID(policyID)
	if err != nil {
		return domain.Policy{}, err
	}
	if !found {
		return domain.Policy{}, domain.NewValidationError("unknown policyId: %s", policyID)
	}
	return policy, nil
}

func (s *PolicyLifecycleService) addAudit(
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

// tenantOfPolicy returns the stored policy's tenant, or "" when no such policy
// exists (for denied audits).
func (s *PolicyLifecycleService) tenantOfPolicy(policyID string) (string, error) {
	if policyID == "" {
		return "", nil
	}
	policy, found, err := s.policyStore.FindByPolicyID(policyID)
	if err != nil {
		return "", err
	}
	if !found {
		return "", nil
	}
	return blankToNull(policy.TenantID), nil
}
