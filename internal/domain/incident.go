package domain

import "time"

// IncidentState is the lifecycle state of an incident record (RL08 section 3).
// The zero value represents a null/absent state.
type IncidentState string

const (
	IncidentStateCandidate              IncidentState = "CANDIDATE"
	IncidentStateTriaged                IncidentState = "TRIAGED"
	IncidentStateConfirmed              IncidentState = "CONFIRMED"
	IncidentStateDismissedFalsePositive IncidentState = "DISMISSED_FALSE_POSITIVE"
	IncidentStateUnresolved             IncidentState = "UNRESOLVED"
	IncidentStateUnderInvestigation     IncidentState = "UNDER_INVESTIGATION"
	IncidentStateContainmentProposed    IncidentState = "CONTAINMENT_PROPOSED"
	IncidentStateApproved               IncidentState = "APPROVED"
	IncidentStateResponseExecuted       IncidentState = "RESPONSE_EXECUTED"
	IncidentStateVerifying              IncidentState = "VERIFYING"
	IncidentStateResolved               IncidentState = "RESOLVED"
	IncidentStateClosed                 IncidentState = "CLOSED"
)

// IncidentRecord is one incident record created from a promoted correlation
// group (RL08 section 3).
//
// ConstituentEventIDs and Reasons are defensively copied (a nil slice becomes
// an empty non-nil slice, mirroring List.copyOf). Assignee is empty until an
// investigation starts. CreatedAt and UpdatedAt are supplied by the caller.
type IncidentRecord struct {
	IncidentID          string
	TenantID            string
	GroupKey            string
	ConstituentEventIDs []string
	Reasons             []string
	State               IncidentState
	Assignee            string
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func copyStrings(values []string) []string {
	copied := make([]string, len(values))
	copy(copied, values)
	return copied
}

// NewIncidentRecord builds a record with defensive copies of the slice
// fields; nil slices become empty non-nil slices.
func NewIncidentRecord(
	incidentID, tenantID, groupKey string,
	constituentEventIDs, reasons []string,
	state IncidentState,
	assignee string,
	createdAt, updatedAt time.Time,
) IncidentRecord {
	return IncidentRecord{
		IncidentID:          incidentID,
		TenantID:            tenantID,
		GroupKey:            groupKey,
		ConstituentEventIDs: copyStrings(constituentEventIDs),
		Reasons:             copyStrings(reasons),
		State:               state,
		Assignee:            assignee,
		CreatedAt:           createdAt,
		UpdatedAt:           updatedAt,
	}
}

// Clone returns a copy with defensively copied slice fields.
func (r IncidentRecord) Clone() IncidentRecord {
	r.ConstituentEventIDs = copyStrings(r.ConstituentEventIDs)
	r.Reasons = copyStrings(r.Reasons)
	return r
}

// WithState returns a copy of this record with the given state and
// updated-at instant.
func (r IncidentRecord) WithState(newState IncidentState, newUpdatedAt time.Time) IncidentRecord {
	updated := r.Clone()
	updated.State = newState
	updated.UpdatedAt = newUpdatedAt
	return updated
}

// WithStateAndAssignee returns a copy of this record with the given state,
// assignee and updated-at instant.
func (r IncidentRecord) WithStateAndAssignee(
	newState IncidentState, newUpdatedAt time.Time, newAssignee string,
) IncidentRecord {
	updated := r.Clone()
	updated.State = newState
	updated.UpdatedAt = newUpdatedAt
	updated.Assignee = newAssignee
	return updated
}

// WithAssignee returns a copy of this record with the given assignee.
func (r IncidentRecord) WithAssignee(newAssignee string) IncidentRecord {
	updated := r.Clone()
	updated.Assignee = newAssignee
	return updated
}

// IncidentStore is the incident record store port behind IncidentService.
//
// Records are keyed globally by incident id regardless of tenant, in
// insertion order. Save replaces an existing record in place without changing
// its position. Blank ids/tenants match nothing (fail-closed). The service
// seeds its "inc-<n>" sequence from CountAll so ids stay unique across a
// restart over a durable store.
type IncidentStore interface {
	// FindByIncidentID returns the record stored under incidentID.
	FindByIncidentID(incidentID string) (IncidentRecord, bool, error)

	// Save inserts record under its incident id, or replaces the record
	// already stored under that id in place, and returns it.
	Save(record IncidentRecord) (IncidentRecord, error)

	// FindByTenant returns all records belonging to tenantID in insertion
	// order, as a defensive copy; blank tenant matches nothing.
	FindByTenant(tenantID string) ([]IncidentRecord, error)

	// CountAll returns the total number of stored records across all tenants.
	CountAll() (int, error)
}
