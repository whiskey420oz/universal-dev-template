package stubs

import (
	"sync"

	"aegis-core/internal/domain"
)

// InMemoryEnrolmentStore is the in-memory enrolment stub: records are keyed by
// endpoint id alone (globally, regardless of tenant) in insertion order and are
// lost on restart.
//
// Every method is guarded by a mutex.
type InMemoryEnrolmentStore struct {
	mu           sync.Mutex
	enrolmentsBy map[string]domain.EnrolmentRecord
	order        []string
}

// NewInMemoryEnrolmentStore constructs an empty in-memory enrolment store.
func NewInMemoryEnrolmentStore() *InMemoryEnrolmentStore {
	return &InMemoryEnrolmentStore{enrolmentsBy: make(map[string]domain.EnrolmentRecord)}
}

// FindByEndpointID returns the record stored under endpointID, if one is
// stored.
func (s *InMemoryEnrolmentStore) FindByEndpointID(endpointID string) (domain.EnrolmentRecord, bool, error) {
	if stubIsBlank(endpointID) {
		return domain.EnrolmentRecord{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	record, found := s.enrolmentsBy[endpointID]
	return record, found, nil
}

// Save stores record under its endpoint id, replacing any record already stored
// under that endpoint id in place, and returns it.
func (s *InMemoryEnrolmentStore) Save(record domain.EnrolmentRecord) (domain.EnrolmentRecord, error) {
	if err := requireNonBlankStub(record.EndpointID, "endpointId"); err != nil {
		return domain.EnrolmentRecord{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.enrolmentsBy[record.EndpointID]; !exists {
		s.order = append(s.order, record.EndpointID)
	}
	s.enrolmentsBy[record.EndpointID] = record
	return record, nil
}

// FindByTenant returns all records belonging to tenantID in insertion order, as
// a defensive copy.
func (s *InMemoryEnrolmentStore) FindByTenant(tenantID string) ([]domain.EnrolmentRecord, error) {
	matches := make([]domain.EnrolmentRecord, 0)
	if stubIsBlank(tenantID) {
		return matches, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, endpointID := range s.order {
		record := s.enrolmentsBy[endpointID]
		if record.TenantID == tenantID {
			matches = append(matches, record)
		}
	}
	return matches, nil
}

// FindAll returns a copy of all stored records in insertion order.
func (s *InMemoryEnrolmentStore) FindAll() ([]domain.EnrolmentRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := make([]domain.EnrolmentRecord, 0, len(s.order))
	for _, endpointID := range s.order {
		all = append(all, s.enrolmentsBy[endpointID])
	}
	return all, nil
}
