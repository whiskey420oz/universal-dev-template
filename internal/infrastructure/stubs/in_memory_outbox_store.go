package stubs

import (
	"sync"

	"aegis-core/internal/domain"
)

// InMemoryOutboxStore is the in-memory outbox stub: records are keyed by
// message id in insertion order and are lost on restart (a durable
// implementation such as persistence.SQLiteOutboxStore preserves them).
//
// Every method is guarded by a mutex.
type InMemoryOutboxStore struct {
	mu               sync.Mutex
	recordsByMessage map[string]domain.OutboxRecord
	messageIDOrder   []string
}

// NewInMemoryOutboxStore constructs an empty in-memory outbox store.
func NewInMemoryOutboxStore() *InMemoryOutboxStore {
	return &InMemoryOutboxStore{recordsByMessage: make(map[string]domain.OutboxRecord)}
}

// FindByTenantAndEvent returns the record for the exact (tenantID, eventID)
// pair, if one is stored. A blank tenant or event id matches nothing.
func (s *InMemoryOutboxStore) FindByTenantAndEvent(tenantID, eventID string) (domain.OutboxRecord, bool, error) {
	if tenantID == "" || eventID == "" {
		return domain.OutboxRecord{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, messageID := range s.messageIDOrder {
		record := s.recordsByMessage[messageID]
		if record.TenantID == tenantID && record.EventID == eventID {
			return record, true, nil
		}
	}
	return domain.OutboxRecord{}, false, nil
}

// FindByMessageID returns the record stored under messageID, if one is stored.
func (s *InMemoryOutboxStore) FindByMessageID(messageID string) (domain.OutboxRecord, bool, error) {
	if messageID == "" {
		return domain.OutboxRecord{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	record, found := s.recordsByMessage[messageID]
	return record, found, nil
}

// Insert stores record as-is at the next insertion-order position and returns
// it. A duplicate message id or (tenantId, eventId) pair is rejected with a
// StateError, mirroring the SQLite store's UNIQUE constraints.
func (s *InMemoryOutboxStore) Insert(record domain.OutboxRecord) (domain.OutboxRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.recordsByMessage[record.MessageID]; exists {
		return domain.OutboxRecord{}, domain.NewStateError("duplicate messageId: %s", record.MessageID)
	}
	for _, messageID := range s.messageIDOrder {
		existing := s.recordsByMessage[messageID]
		if existing.TenantID == record.TenantID && existing.EventID == record.EventID {
			return domain.OutboxRecord{}, domain.NewStateError(
				"duplicate (tenantId, eventId): %s, %s", record.TenantID, record.EventID)
		}
	}
	s.recordsByMessage[record.MessageID] = record
	s.messageIDOrder = append(s.messageIDOrder, record.MessageID)
	return record, nil
}

// Update replaces the record stored under record.MessageID, keeping its
// insertion-order position.
func (s *InMemoryOutboxStore) Update(record domain.OutboxRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.recordsByMessage[record.MessageID]; !exists {
		return domain.NewValidationError("unknown messageId: %s", record.MessageID)
	}
	for _, messageID := range s.messageIDOrder {
		existing := s.recordsByMessage[messageID]
		if existing.MessageID != record.MessageID &&
			existing.TenantID == record.TenantID &&
			existing.EventID == record.EventID {
			return domain.NewStateError(
				"duplicate (tenantId, eventId): %s, %s", record.TenantID, record.EventID)
		}
	}
	// Replacing an existing map entry keeps the original order entry.
	s.recordsByMessage[record.MessageID] = record
	return nil
}

// FindByTenantAndState returns a copy of the tenantID records in state, in
// insertion order. A blank tenant or blank state matches nothing (fail-closed).
func (s *InMemoryOutboxStore) FindByTenantAndState(tenantID string, state domain.OutboxState) ([]domain.OutboxRecord, error) {
	matches := make([]domain.OutboxRecord, 0)
	if stubIsBlank(tenantID) || state == "" {
		return matches, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, messageID := range s.messageIDOrder {
		record := s.recordsByMessage[messageID]
		if record.State == state && record.TenantID == tenantID {
			matches = append(matches, record)
		}
	}
	return matches, nil
}

// FindByState returns a copy of all records in state, in insertion order. A
// blank state matches nothing.
func (s *InMemoryOutboxStore) FindByState(state domain.OutboxState) ([]domain.OutboxRecord, error) {
	matches := make([]domain.OutboxRecord, 0)
	if state == "" {
		return matches, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, messageID := range s.messageIDOrder {
		record := s.recordsByMessage[messageID]
		if record.State == state {
			matches = append(matches, record)
		}
	}
	return matches, nil
}

// CountAll returns the total number of stored records.
func (s *InMemoryOutboxStore) CountAll() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.recordsByMessage), nil
}
