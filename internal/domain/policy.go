package domain

// PolicyState is the lifecycle state of a versioned Policy (RL04 section 4).
// The zero value represents a null/absent state.
type PolicyState string

const (
	PolicyStateDraft      PolicyState = "DRAFT"
	PolicyStateInReview   PolicyState = "IN_REVIEW"
	PolicyStateApproved   PolicyState = "APPROVED"
	PolicyStateDeployed   PolicyState = "DEPLOYED"
	PolicyStateRejected   PolicyState = "REJECTED"
	PolicyStateSuperseded PolicyState = "SUPERSEDED"
)

// Policy is a versioned policy (RL04 section 4).
//
// IndicatorRef is empty when the policy is not derived from a threat
// indicator. Lifecycle transitions are made by copying via WithState.
// TenantID is blank in the record itself; PolicyLifecycleService.Propose
// rejects a blank tenant.
type Policy struct {
	PolicyID     string
	Version      string
	Action       string
	IndicatorRef string
	State        PolicyState
	TenantID     string
}

// WithState returns a copy of this policy with the given lifecycle state.
func (p Policy) WithState(newState PolicyState) Policy {
	p.State = newState
	return p
}

// PolicyStore is the policy record store port: records keyed by the composite
// (tenantID, policyID, version), the single global rollback target, and
// lookups behind PolicyLifecycleService.
//
// Implementations must preserve insertion order: ListVersions returns records
// in first-insertion order and Save replaces an existing record in place
// without changing its position. Lookups are exact (no trimming or
// normalization), and a blank component matches nothing (fail-closed).
type PolicyStore interface {
	// Find returns the record stored under (tenantID, policyID, version).
	// Blank components match nothing.
	Find(tenantID, policyID, version string) (Policy, bool, error)

	// FindByPolicyID returns the first-inserted record stored under policyID
	// across tenants and versions. A blank policy id matches nothing.
	FindByPolicyID(policyID string) (Policy, bool, error)

	// Save inserts record under its composite key, or replaces the record
	// already stored under that key in place, and returns record as stored.
	// A blank tenantID, policyID or version is rejected with a validation
	// error.
	Save(record Policy) (Policy, error)

	// ListVersions returns all versions of policyID stored under tenantID in
	// insertion order as a defensive copy; blank components match nothing.
	ListVersions(tenantID, policyID string) ([]Policy, error)

	// FindDeployed returns the first DEPLOYED record in insertion order.
	FindDeployed() (Policy, bool, error)

	// FindDeployedByTenant returns the first DEPLOYED record belonging to
	// tenantID in insertion order. A blank tenant id matches nothing.
	FindDeployedByTenant(tenantID string) (Policy, bool, error)

	// FindRollbackTargetID returns the single global rollback target policy
	// id, or "" when none is known.
	FindRollbackTargetID() (string, error)

	// SaveRollbackTargetID stores policyID as the single global rollback
	// target; a blank policyID clears the target.
	SaveRollbackTargetID(policyID string) error
}
