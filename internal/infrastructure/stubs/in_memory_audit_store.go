package stubs

import (
	"sync"

	"aegis-core/internal/domain"
)

// InMemoryAuditStore is the in-memory audit stub: records are appended to a
// list in insertion order and are lost on restart (a durable implementation
// preserves them).
//
// Every method is guarded by a mutex; FindAll returns a defensive copy so
// callers cannot mutate the stored trail through the returned slice.
type InMemoryAuditStore struct {
	mu      sync.Mutex
	records []domain.AuditRecord
}

// NewInMemoryAuditStore constructs an empty in-memory audit store.
func NewInMemoryAuditStore() *InMemoryAuditStore {
	return &InMemoryAuditStore{records: make([]domain.AuditRecord, 0)}
}

// Append appends record to the end of the trail.
func (s *InMemoryAuditStore) Append(record domain.AuditRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = append(s.records, record)
	return nil
}

// FindAll returns all records in insertion order, as a defensive copy.
func (s *InMemoryAuditStore) FindAll() ([]domain.AuditRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	copied := make([]domain.AuditRecord, len(s.records))
	copy(copied, s.records)
	return copied, nil
}

// Count returns the total number of records in the store.
func (s *InMemoryAuditStore) Count() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.records), nil
}
