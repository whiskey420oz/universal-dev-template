package stubs

import (
	"sync"

	"aegis-core/internal/domain"
)

// InMemoryScanJobStore is the in-memory scan job stub: records are keyed by job
// id alone (globally, regardless of tenant) in insertion order and are lost on
// restart.
//
// Every method is guarded by a mutex.
type InMemoryScanJobStore struct {
	mu     sync.Mutex
	jobsBy map[string]domain.ScanJob
	order  []string
}

// NewInMemoryScanJobStore constructs an empty in-memory scan job store.
func NewInMemoryScanJobStore() *InMemoryScanJobStore {
	return &InMemoryScanJobStore{jobsBy: make(map[string]domain.ScanJob)}
}

// FindByJobID returns the record stored under jobID, if one is stored.
func (s *InMemoryScanJobStore) FindByJobID(jobID string) (domain.ScanJob, bool, error) {
	if stubIsBlank(jobID) {
		return domain.ScanJob{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	job, found := s.jobsBy[jobID]
	return job, found, nil
}

// FindByIdempotencyKey returns the first-inserted record carrying
// idempotencyKey across all tenants, if one is stored.
func (s *InMemoryScanJobStore) FindByIdempotencyKey(idempotencyKey string) (domain.ScanJob, bool, error) {
	if stubIsBlank(idempotencyKey) {
		return domain.ScanJob{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, jobID := range s.order {
		job := s.jobsBy[jobID]
		if job.IdempotencyKey == idempotencyKey {
			return job, true, nil
		}
	}
	return domain.ScanJob{}, false, nil
}

// Save stores record under its job id, replacing any record already stored
// under that job id in place, and returns it.
func (s *InMemoryScanJobStore) Save(record domain.ScanJob) (domain.ScanJob, error) {
	if err := requireNonBlankStub(record.JobID, "jobId"); err != nil {
		return domain.ScanJob{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.jobsBy[record.JobID]; !exists {
		s.order = append(s.order, record.JobID)
	}
	s.jobsBy[record.JobID] = record
	return record, nil
}

// FindByTenant returns all records belonging to tenantID in insertion order, as
// a defensive copy.
func (s *InMemoryScanJobStore) FindByTenant(tenantID string) ([]domain.ScanJob, error) {
	matches := make([]domain.ScanJob, 0)
	if stubIsBlank(tenantID) {
		return matches, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, jobID := range s.order {
		job := s.jobsBy[jobID]
		if job.TenantID == tenantID {
			matches = append(matches, job)
		}
	}
	return matches, nil
}

// FindAll returns a copy of all stored records in insertion order.
func (s *InMemoryScanJobStore) FindAll() ([]domain.ScanJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := make([]domain.ScanJob, 0, len(s.order))
	for _, jobID := range s.order {
		all = append(all, s.jobsBy[jobID])
	}
	return all, nil
}

// CountAll returns the total number of stored records.
func (s *InMemoryScanJobStore) CountAll() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.order), nil
}
