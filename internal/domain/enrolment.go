package domain

import "time"

// EnrolmentState is the lifecycle state of an endpoint enrolment (RL04
// section 5).
//
// Happy path: DISCOVERED -> ENROLMENT_PENDING -> ENROLLING -> AUTHENTICATED ->
// CONFIGURED -> ACTIVE. An active endpoint may degrade and recover via
// heartbeat, or go stale. REVOKED, DECOMMISSIONED and REJECTED are terminal
// outcomes of the paths enforced by EnrolmentService.
type EnrolmentState string

const (
	EnrolmentStateDiscovered       EnrolmentState = "DISCOVERED"
	EnrolmentStateEnrolmentPending EnrolmentState = "ENROLMENT_PENDING"
	EnrolmentStateEnrolling        EnrolmentState = "ENROLLING"
	EnrolmentStateAuthenticated    EnrolmentState = "AUTHENTICATED"
	EnrolmentStateConfigured       EnrolmentState = "CONFIGURED"
	EnrolmentStateActive           EnrolmentState = "ACTIVE"
	EnrolmentStateDegraded         EnrolmentState = "DEGRADED"
	EnrolmentStateStale            EnrolmentState = "STALE"
	EnrolmentStateRevoked          EnrolmentState = "REVOKED"
	EnrolmentStateDecommissioned   EnrolmentState = "DECOMMISSIONED"
	EnrolmentStateRejected         EnrolmentState = "REJECTED"
)

// EnrolmentRecord is one endpoint enrolment record (RL04 section 5).
//
// AgentName and CredentialRef are empty when absent; LastSeenAt is zero when
// absent. CredentialRef is a vault reference name, never a secret value
// (RULES S1).
type EnrolmentRecord struct {
	EndpointID    string
	AgentName     string
	State         EnrolmentState
	LastSeenAt    time.Time
	CredentialRef string
	TenantID      string
}

// WithState returns a copy of this record with the given lifecycle state.
func (r EnrolmentRecord) WithState(newState EnrolmentState) EnrolmentRecord {
	r.State = newState
	return r
}

// WithLastSeen returns a copy of this record with the given last-seen instant.
func (r EnrolmentRecord) WithLastSeen(newLastSeenAt time.Time) EnrolmentRecord {
	r.LastSeenAt = newLastSeenAt
	return r
}

// EnrolmentStore is the enrolment record store port behind EnrolmentService.
//
// Records are keyed globally by endpoint id regardless of tenant, in
// insertion order. Save replaces an existing record in place without changing
// its position. Blank ids/tenants match nothing (fail-closed).
type EnrolmentStore interface {
	// FindByEndpointID returns the record stored under endpointID.
	FindByEndpointID(endpointID string) (EnrolmentRecord, bool, error)

	// Save inserts record under its endpoint id, or replaces the record
	// already stored under that id in place, and returns it.
	Save(record EnrolmentRecord) (EnrolmentRecord, error)

	// FindByTenant returns all records belonging to tenantID in insertion
	// order, as a defensive copy; blank tenant matches nothing.
	FindByTenant(tenantID string) ([]EnrolmentRecord, error)

	// FindAll returns all stored records in insertion order, as a defensive
	// copy.
	FindAll() ([]EnrolmentRecord, error)
}
