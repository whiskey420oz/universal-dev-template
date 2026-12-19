package stubs

import (
	"sync"

	"aegis-core/internal/domain"
)

// InMemoryIncidentStore is the in-memory incident stub: records are keyed by
// incident id alone (globally, regardless of tenant) in insertion order and are
// lost on restart. Save and retrieval defensively copy the slice fields.
//
// Every method is guarded by a mutex.
type InMemoryIncidentStore struct {
	mu            sync.Mutex
	incidentsByID map[string]domain.IncidentRecord
	order         []string
}

// NewInMemoryIncidentStore constructs an empty in-memory incident store.
func NewInMemoryIncidentStore() *InMemoryIncidentStore {
	return &InMemoryIncidentStore{incidentsByID: make(map[string]domain.IncidentRecord)}
}

// FindByIncidentID returns the record stored under incidentID, if one is
// stored.
func (s *InMemoryIncidentStore) FindByIncidentID(incidentID string) (domain.IncidentRecord, bool, error) {
	if stubIsBlank(incidentID) {
		return domain.IncidentRecord{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	record, found := s.incidentsByID[incidentID]
	if !found {
		return domain.IncidentRecord{}, false, nil
	}
	return record.Clone(), true, nil
}

// Save stores record under its incident id, replacing any record already
// stored under that incident id in place, and returns a defensive copy.
func (s *InMemoryIncidentStore) Save(record domain.IncidentRecord) (domain.IncidentRecord, error) {
	if err := requireNonBlankStub(record.IncidentID, "incidentId"); err != nil {
		return domain.IncidentRecord{}, err
	}
	stored := record.Clone()
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.incidentsByID[stored.IncidentID]; !exists {
		s.order = append(s.order, stored.IncidentID)
	}
	s.incidentsByID[stored.IncidentID] = stored
	return stored.Clone(), nil
}

// FindByTenant returns all records belonging to tenantID in insertion order, as
// a defensive copy.
func (s *InMemoryIncidentStore) FindByTenant(tenantID string) ([]domain.IncidentRecord, error) {
	matches := make([]domain.IncidentRecord, 0)
	if stubIsBlank(tenantID) {
		return matches, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, incidentID := range s.order {
		record := s.incidentsByID[incidentID]
		if record.TenantID == tenantID {
			matches = append(matches, record.Clone())
		}
	}
	return matches, nil
}

// CountAll returns the total number of stored records.
func (s *InMemoryIncidentStore) CountAll() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.order), nil
}
