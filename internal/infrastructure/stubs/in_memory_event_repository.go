package stubs

import (
	"errors"
	"strings"
	"sync"

	"aegis-core/internal/domain"
)

type dedupeKey struct {
	tenantID      string
	sourceType    string
	sourceTypeNil bool
	sensorID      string
	sensorIDNil   bool
	vendorEventID string
}

func keyFor(event *domain.NormalizedEvent) dedupeKey {
	key := dedupeKey{tenantID: event.TenantID, vendorEventID: event.VendorEventID}
	if event.SourceType == nil {
		key.sourceTypeNil = true
	} else {
		key.sourceType = *event.SourceType
	}
	if event.SensorID == nil {
		key.sensorIDNil = true
	} else {
		key.sensorID = *event.SensorID
	}
	return key
}

// InMemoryEventRepository is the in-memory event stub with dedupe by
// (tenantId, sourceType, sensorId, vendorEventId). The same vendor event id
// under different tenants is stored separately per tenant, so tenants never
// dedupe against (or leak through) each other.
type InMemoryEventRepository struct {
	mu    sync.Mutex
	byKey map[dedupeKey]domain.NormalizedEvent
	order []dedupeKey
}

// NewInMemoryEventRepository constructs an empty in-memory repository.
func NewInMemoryEventRepository() *InMemoryEventRepository {
	return &InMemoryEventRepository{byKey: make(map[dedupeKey]domain.NormalizedEvent)}
}

// Save stores event, or reports the previously stored event for the same
// dedupe key (first-wins).
func (r *InMemoryEventRepository) Save(event *domain.NormalizedEvent) (domain.SaveOutcome, error) {
	if event == nil {
		return domain.SaveOutcome{}, errors.New("event must not be null")
	}
	if strings.TrimSpace(event.TenantID) == "" {
		return domain.SaveOutcome{}, errors.New("tenantId is required for tenant-scoped storage; unscoped events belong in quarantine")
	}
	if strings.TrimSpace(event.VendorEventID) == "" {
		return domain.SaveOutcome{}, errors.New("vendorEventId is required for dedupe; malformed events belong in quarantine")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.byKey == nil {
		r.byKey = make(map[dedupeKey]domain.NormalizedEvent)
	}
	key := keyFor(event)
	if existing, ok := r.byKey[key]; ok {
		return domain.SaveOutcome{Event: cloneEvent(existing), Stored: false}, nil
	}
	stored := cloneEvent(*event)
	r.byKey[key] = stored
	r.order = append(r.order, key)
	return domain.SaveOutcome{Event: cloneEvent(stored), Stored: true}, nil
}

// FindByTenant returns a copy of the events stored for tenantID, in insertion
// order. A null/blank tenant matches nothing (fail-closed).
func (r *InMemoryEventRepository) FindByTenant(tenantID string) ([]domain.NormalizedEvent, error) {
	matches := make([]domain.NormalizedEvent, 0)
	if strings.TrimSpace(tenantID) == "" {
		return matches, nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, key := range r.order {
		event := r.byKey[key]
		if event.TenantID == tenantID {
			matches = append(matches, cloneEvent(event))
		}
	}
	return matches, nil
}

// cloneEvent copies the pointer-backed fields so stored events cannot be
// mutated through a caller's pointers (Java strings/Integers are immutable).
func cloneEvent(event domain.NormalizedEvent) domain.NormalizedEvent {
	cloned := event
	if event.SourceType != nil {
		value := *event.SourceType
		cloned.SourceType = &value
	}
	if event.SensorID != nil {
		value := *event.SensorID
		cloned.SensorID = &value
	}
	if event.SrcPort != nil {
		value := *event.SrcPort
		cloned.SrcPort = &value
	}
	if event.DstPort != nil {
		value := *event.DstPort
		cloned.DstPort = &value
	}
	return cloned
}

// CountByTenant returns how many events are stored for tenantID (0 for a
// null/blank tenant).
func (r *InMemoryEventRepository) CountByTenant(tenantID string) (int, error) {
	events, err := r.FindByTenant(tenantID)
	if err != nil {
		return 0, err
	}
	return len(events), nil
}

// Count returns the total number of stored events across all tenants.
func (r *InMemoryEventRepository) Count() (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.order), nil
}
