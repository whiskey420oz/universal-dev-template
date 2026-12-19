package stubs

import (
	"sync"

	"aegis-core/internal/domain"
)

// InMemorySessionStore is the in-memory session stub: records are keyed by
// token digest (the stored sessionId) in insertion order and are lost on
// restart.
//
// Every method is guarded by a mutex.
type InMemorySessionStore struct {
	mu             sync.Mutex
	sessionsByHash map[string]domain.SessionRecord
	order          []string
}

// NewInMemorySessionStore constructs an empty in-memory session store.
func NewInMemorySessionStore() *InMemorySessionStore {
	return &InMemorySessionStore{sessionsByHash: make(map[string]domain.SessionRecord)}
}

// FindBySessionID returns the record stored under the token digest
// sessionIDDigest, if one is stored.
func (s *InMemorySessionStore) FindBySessionID(sessionIDDigest string) (domain.SessionRecord, bool, error) {
	if stubIsBlank(sessionIDDigest) {
		return domain.SessionRecord{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	record, found := s.sessionsByHash[sessionIDDigest]
	return record, found, nil
}

// Save stores record under its sessionId digest, replacing any record already
// stored under that digest in place, and returns it.
func (s *InMemorySessionStore) Save(record domain.SessionRecord) (domain.SessionRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.sessionsByHash[record.SessionID]; !exists {
		s.order = append(s.order, record.SessionID)
	}
	s.sessionsByHash[record.SessionID] = record
	return record, nil
}

// DeleteBySessionID removes and returns the record stored under the token
// digest sessionIDDigest, or false when no such record exists (including a
// blank digest).
func (s *InMemorySessionStore) DeleteBySessionID(sessionIDDigest string) (domain.SessionRecord, bool, error) {
	if stubIsBlank(sessionIDDigest) {
		return domain.SessionRecord{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	record, found := s.sessionsByHash[sessionIDDigest]
	if !found {
		return domain.SessionRecord{}, false, nil
	}
	delete(s.sessionsByHash, sessionIDDigest)
	remaining := make([]string, 0, len(s.order))
	for _, digest := range s.order {
		if digest != sessionIDDigest {
			remaining = append(remaining, digest)
		}
	}
	s.order = remaining
	return record, true, nil
}
