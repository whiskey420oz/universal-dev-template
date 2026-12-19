package stubs

import (
	"sync"

	"aegis-core/internal/domain"
)

// InMemoryTenantStore is the in-memory tenant stub: tenants are keyed by tenant
// id and appliance bindings by appliance id, both in insertion order, and are
// lost on restart.
//
// Every method is guarded by a mutex.
type InMemoryTenantStore struct {
	mu           sync.Mutex
	tenantsBy    map[string]domain.TenantRecord
	tenantOrder  []string
	bindingsBy   map[string]domain.ApplianceBinding
	bindingOrder []string
}

// NewInMemoryTenantStore constructs an empty in-memory tenant store.
func NewInMemoryTenantStore() *InMemoryTenantStore {
	return &InMemoryTenantStore{
		tenantsBy:  make(map[string]domain.TenantRecord),
		bindingsBy: make(map[string]domain.ApplianceBinding),
	}
}

// FindTenant returns the tenant stored under tenantID, if one is stored.
func (s *InMemoryTenantStore) FindTenant(tenantID string) (domain.TenantRecord, bool, error) {
	if stubIsBlank(tenantID) {
		return domain.TenantRecord{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	record, found := s.tenantsBy[tenantID]
	return record, found, nil
}

// SaveTenant stores record under its tenant id, replacing any tenant already
// stored under that id in place, and returns it.
func (s *InMemoryTenantStore) SaveTenant(record domain.TenantRecord) (domain.TenantRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.tenantsBy[record.TenantID]; !exists {
		s.tenantOrder = append(s.tenantOrder, record.TenantID)
	}
	s.tenantsBy[record.TenantID] = record
	return record, nil
}

// FindBindingByApplianceID returns the binding stored under applianceID, if one
// is stored.
func (s *InMemoryTenantStore) FindBindingByApplianceID(applianceID string) (domain.ApplianceBinding, bool, error) {
	if stubIsBlank(applianceID) {
		return domain.ApplianceBinding{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	binding, found := s.bindingsBy[applianceID]
	return binding, found, nil
}

// SaveBinding stores binding under its appliance id, replacing any binding
// already stored under that appliance id in place, and returns it.
func (s *InMemoryTenantStore) SaveBinding(binding domain.ApplianceBinding) (domain.ApplianceBinding, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.bindingsBy[binding.ApplianceID]; !exists {
		s.bindingOrder = append(s.bindingOrder, binding.ApplianceID)
	}
	s.bindingsBy[binding.ApplianceID] = binding
	return binding, nil
}

// DeleteBinding removes and returns the binding stored under applianceID, or
// false when no such binding exists (including a blank appliance id).
func (s *InMemoryTenantStore) DeleteBinding(applianceID string) (domain.ApplianceBinding, bool, error) {
	if stubIsBlank(applianceID) {
		return domain.ApplianceBinding{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	binding, found := s.bindingsBy[applianceID]
	if !found {
		return domain.ApplianceBinding{}, false, nil
	}
	delete(s.bindingsBy, applianceID)
	remaining := make([]string, 0, len(s.bindingOrder))
	for _, id := range s.bindingOrder {
		if id != applianceID {
			remaining = append(remaining, id)
		}
	}
	s.bindingOrder = remaining
	return binding, true, nil
}

// FindAllTenants returns a copy of all stored tenants in insertion order.
func (s *InMemoryTenantStore) FindAllTenants() ([]domain.TenantRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := make([]domain.TenantRecord, 0, len(s.tenantOrder))
	for _, tenantID := range s.tenantOrder {
		all = append(all, s.tenantsBy[tenantID])
	}
	return all, nil
}

// FindAllBindings returns a copy of all stored appliance bindings in insertion
// order.
func (s *InMemoryTenantStore) FindAllBindings() ([]domain.ApplianceBinding, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := make([]domain.ApplianceBinding, 0, len(s.bindingOrder))
	for _, applianceID := range s.bindingOrder {
		all = append(all, s.bindingsBy[applianceID])
	}
	return all, nil
}
