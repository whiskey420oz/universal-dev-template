package domain

import "time"

// OutboxState is the lifecycle state of one outbound SOC outbox record
// (RL08 section 2: outbound-only, store-and-forward event egress).
//
// QUEUED is awaiting a flush attempt (or a retry after a failed attempt), SENT
// has been acknowledged by the downstream transport (a record is discarded /
// marked sent only after that ack: ack-before-discard), and DEAD exhausted the
// maximum number of failed attempts and is retained as a dead letter instead
// of being silently dropped.
type OutboxState string

const (
	OutboxStateQueued OutboxState = "QUEUED"
	OutboxStateSent   OutboxState = "SENT"
	OutboxStateDead   OutboxState = "DEAD"
)

// OutboxRecord is one outbound SOC outbox record (RL08 section 2: bounded
// store-and-forward egress with ack-before-discard).
//
// PayloadJSON is the serialized NormalizedEvent document captured at enqueue
// time (never re-serialized on retry, so a retry sends exactly what was
// queued). Attempts counts failed flush attempts only: a successful attempt
// does not increment it, so a record sent after two failures stays at
// attempts == 2 with state == SENT. LastError is empty (null) until the first
// failure and retains the most recent failure message for diagnostics.
// EnqueuedAt and UpdatedAt are caller-supplied instants (the service never
// reads a clock); UpdatedAt moves on enqueue and on every flush outcome. A
// record reaching DEAD is retained as a dead letter, never silently discarded.
type OutboxRecord struct {
	MessageID   string
	TenantID    string
	EventID     string
	PayloadJSON string
	State       OutboxState
	Attempts    int
	LastError   string
	EnqueuedAt  time.Time
	UpdatedAt   time.Time
}

// WithState returns a copy of this record with the given state, attempt count,
// most recent error and update instant; identity, payload and EnqueuedAt are
// preserved.
func (r OutboxRecord) WithState(newState OutboxState, newAttempts int, newLastError string, newUpdatedAt time.Time) OutboxRecord {
	r.State = newState
	r.Attempts = newAttempts
	r.LastError = newLastError
	r.UpdatedAt = newUpdatedAt
	return r
}

// FlushStats holds the counted outcomes of one OutboxService.FlushTenant call
// (RL04 section 6 overload semantics: every attempted event ends in exactly one
// counted outcome, never silently lost).
//
// Attempted is the number of QUEUED records of the flushed tenant that were
// tried in this call; each is counted exactly once as either Sent (transport
// acked, now SENT), Failed (transport failed, still QUEUED for retry) or
// DeadLettered (transport failed on the final allowed attempt, now DEAD).
// Hence Attempted == Sent + Failed + DeadLettered for every flush.
type FlushStats struct {
	Attempted    int
	Sent         int
	Failed       int
	DeadLettered int
}

// OutboxStore is the outbox record store port (RL08 section 2: bounded
// store-and-forward egress with ack-before-discard): persistence behind
// OutboxService, so queued records survive a restart when a durable
// implementation is wired.
//
// Implementations must preserve insertion order: the list queries return
// records in the order they were first inserted, and Update replaces a record
// in place without changing its position. Records are never deleted by this
// port, so insertion order is stable for the life of the store. The
// (tenantId, eventId) lookup is exact: components are matched as-is, with no
// trimming or normalization, and the same event id under different tenants is
// a different record.
type OutboxStore interface {
	// FindByTenantAndEvent returns the record stored for the exact
	// (tenantID, eventID) pair, if one is stored; blank components match
	// nothing.
	FindByTenantAndEvent(tenantID, eventID string) (OutboxRecord, bool, error)

	// FindByMessageID returns the record stored under messageID, if one is
	// stored; a blank message id matches nothing.
	FindByMessageID(messageID string) (OutboxRecord, bool, error)

	// Insert stores record as-is at the next insertion-order position and
	// returns it. A record with the same messageId, or the same
	// (tenantId, eventId) pair under a different message id, is rejected with
	// a StateError.
	Insert(record OutboxRecord) (OutboxRecord, error)

	// Update replaces the record stored under record.MessageID, keeping its
	// original insertion-order position. An unknown message id is rejected with
	// a ValidationError; a duplicate (tenantId, eventId) pair with a StateError.
	Update(record OutboxRecord) error

	// FindByTenantAndState returns the records stored for tenantID in state, in
	// insertion order, as a defensive copy. A blank tenant or blank state
	// matches nothing (fail-closed).
	FindByTenantAndState(tenantID string, state OutboxState) ([]OutboxRecord, error)

	// FindByState returns all records in state across tenants, in insertion
	// order, as a defensive copy. A blank state matches nothing.
	FindByState(state OutboxState) ([]OutboxRecord, error)

	// CountAll returns the total number of stored records across all tenants
	// and states.
	CountAll() (int, error)
}

// EventOutboxWriter is the unified event-and-outbox transaction port
// (ADR-0010 section 4, ADR-0011 section 7 remediation): it stores a
// NormalizedEvent with first-wins dedupe and ensures its QUEUED outbox record
// exists in one atomic database transaction, so a crash can never leave a
// stored event without its queue record (or a queue record pointing at an
// unstored event).
type EventOutboxWriter interface {
	// SaveEventAndOutbox stores event (or returns the previously stored event
	// for the same dedupe key) and inserts record unless a record for the same
	// (tenantId, eventId) pair already exists, in which case that existing
	// record is returned unchanged. Either both writes commit or neither does.
	SaveEventAndOutbox(event *NormalizedEvent, record OutboxRecord) (SaveOutcome, OutboxRecord, error)
}
