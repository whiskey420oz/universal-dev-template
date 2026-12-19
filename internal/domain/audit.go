package domain

import "time"

// AuditRecord is one audited lifecycle action (RL04 section 4, RL05 section 1).
//
// Detail is the audit detail (empty represents null; exception approvals carry
// the recorded justification there). At is supplied by the caller, never read
// from a clock here. TenantID is copied from the audited object's tenant where
// known (empty represents null when the target tenant is unknown, e.g. an
// AUTH_DENIED attempt against an unknown id).
type AuditRecord struct {
	Actor    string
	Action   string
	TargetID string
	At       time.Time
	Detail   string
	TenantID string
}

// AuditStore is the append-only audit trail port behind each lifecycle
// service's AuditTrail, so audit records survive a restart when a durable
// implementation is wired.
//
// Append-only contract: records are only ever appended, never updated or
// deleted; implementations return defensive copies from FindAll so a caller
// cannot mutate the stored trail through a returned list. Implementations
// must preserve insertion order. Each service owns its own AuditStore
// instance, so two services never intermix their trails.
type AuditStore interface {
	// Append appends record to the end of the trail.
	Append(record AuditRecord) error

	// FindAll returns all records in insertion (append) order, as a defensive
	// copy.
	FindAll() ([]AuditRecord, error)

	// Count returns the total number of records in the store.
	Count() (int, error)
}

// IdentityPort is the identity port (RL04 section 5; RL05 section 1).
//
// SubjectRef is an opaque operator or machine identity name, never a secret
// value. Server-side authorization is checked on every operation; stub
// implementations deny by default (RULES S2, S5).
type IdentityPort interface {
	// Authenticate reports whether subjectRef is authenticated.
	Authenticate(subjectRef string) bool

	// Authorize reports whether subjectRef may perform action.
	Authorize(subjectRef, action string) bool
}
