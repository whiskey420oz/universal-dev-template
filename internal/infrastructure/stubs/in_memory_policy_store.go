package stubs

import (
	"sync"

	"aegis-core/internal/domain"
)

type policyStoreKey struct {
	tenantID string
	policyID string
	version  string
}

// InMemoryPolicyStore is the in-memory policy stub: records are keyed by
// (tenantId, policyId, version) in insertion order and are lost on restart,
// together with the single global rollback target.
//
// Every method is guarded by a mutex.
type InMemoryPolicyStore struct {
	mu               sync.Mutex
	policiesByKey    map[policyStoreKey]domain.Policy
	order            []policyStoreKey
	rollbackTargetID string
}

// NewInMemoryPolicyStore constructs an empty in-memory policy store.
func NewInMemoryPolicyStore() *InMemoryPolicyStore {
	return &InMemoryPolicyStore{policiesByKey: make(map[policyStoreKey]domain.Policy)}
}

// Find returns the record stored under (tenantID, policyID, version), if one is
// stored.
func (s *InMemoryPolicyStore) Find(tenantID, policyID, version string) (domain.Policy, bool, error) {
	if stubIsBlank(tenantID) || stubIsBlank(policyID) || stubIsBlank(version) {
		return domain.Policy{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	policy, found := s.policiesByKey[policyStoreKey{tenantID: tenantID, policyID: policyID, version: version}]
	return policy, found, nil
}

// FindByPolicyID returns the first-inserted record stored under policyID, if one
// is stored.
func (s *InMemoryPolicyStore) FindByPolicyID(policyID string) (domain.Policy, bool, error) {
	if stubIsBlank(policyID) {
		return domain.Policy{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, key := range s.order {
		policy := s.policiesByKey[key]
		if policy.PolicyID == policyID {
			return policy, true, nil
		}
	}
	return domain.Policy{}, false, nil
}

// Save stores record under its (tenantId, policyId, version) key, replacing any
// record already stored under that key in place, and returns it.
func (s *InMemoryPolicyStore) Save(record domain.Policy) (domain.Policy, error) {
	if err := requireNonBlankStub(record.TenantID, "tenantId"); err != nil {
		return domain.Policy{}, err
	}
	if err := requireNonBlankStub(record.PolicyID, "policyId"); err != nil {
		return domain.Policy{}, err
	}
	if err := requireNonBlankStub(record.Version, "version"); err != nil {
		return domain.Policy{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := policyStoreKey{tenantID: record.TenantID, policyID: record.PolicyID, version: record.Version}
	if _, exists := s.policiesByKey[key]; !exists {
		s.order = append(s.order, key)
	}
	s.policiesByKey[key] = record
	return record, nil
}

// ListVersions returns all versions of policyID stored under tenantID in
// insertion order, as a defensive copy.
func (s *InMemoryPolicyStore) ListVersions(tenantID, policyID string) ([]domain.Policy, error) {
	versions := make([]domain.Policy, 0)
	if stubIsBlank(tenantID) || stubIsBlank(policyID) {
		return versions, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, key := range s.order {
		policy := s.policiesByKey[key]
		if policy.TenantID == tenantID && policy.PolicyID == policyID {
			versions = append(versions, policy)
		}
	}
	return versions, nil
}

// FindDeployed returns the first deployed record in insertion order, if one is
// stored.
func (s *InMemoryPolicyStore) FindDeployed() (domain.Policy, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, key := range s.order {
		policy := s.policiesByKey[key]
		if policy.State == domain.PolicyStateDeployed {
			return policy, true, nil
		}
	}
	return domain.Policy{}, false, nil
}

// FindDeployedByTenant returns the first deployed record belonging to tenantID,
// if one is stored.
func (s *InMemoryPolicyStore) FindDeployedByTenant(tenantID string) (domain.Policy, bool, error) {
	if stubIsBlank(tenantID) {
		return domain.Policy{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, key := range s.order {
		policy := s.policiesByKey[key]
		if policy.State == domain.PolicyStateDeployed && policy.TenantID == tenantID {
			return policy, true, nil
		}
	}
	return domain.Policy{}, false, nil
}

// FindRollbackTargetID returns the single global rollback target policy id, or
// "" when none is stored.
func (s *InMemoryPolicyStore) FindRollbackTargetID() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rollbackTargetID, nil
}

// SaveRollbackTargetID stores policyID as the single global rollback target,
// replacing any previously stored one; a blank policyID clears the target.
func (s *InMemoryPolicyStore) SaveRollbackTargetID(policyID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if stubIsBlank(policyID) {
		s.rollbackTargetID = ""
	} else {
		s.rollbackTargetID = policyID
	}
	return nil
}

func requireNonBlankStub(value, fieldName string) error {
	if stubIsBlank(value) {
		return domain.NewValidationError("%s must not be null or blank", fieldName)
	}
	return nil
}
