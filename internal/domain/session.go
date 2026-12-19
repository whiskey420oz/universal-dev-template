package domain

import "time"

// SessionRecord is one server-side session record (RL05 section 7, ST-2).
//
// For a record at rest, SessionID holds the lowercase SHA-256 hex digest of
// the issued raw token, never the raw token itself. The sole exception is the
// transient copy returned exactly once by SessionService.CreateSession and
// SessionService.Rotate: that copy is not the stored record and its SessionID
// carries the raw token so the caller receives the usable credential. The
// expiry instant itself is invalid: a session is valid only while now is
// strictly before ExpiresAt.
type SessionRecord struct {
	SessionID  string
	SubjectRef string
	CreatedAt  time.Time
	ExpiresAt  time.Time
	Revoked    bool
	TenantID   string
}

// WithRevoked returns a copy of this record marked revoked.
func (r SessionRecord) WithRevoked() SessionRecord {
	r.Revoked = true
	return r
}

// SessionStore is the session record store port behind SessionService.
//
// Keys are SHA-256 hex digests, never raw tokens. Lookups are exact (no
// hashing, trimming or normalization) and a blank digest matches nothing
// (fail-closed). Save inserts or replaces in place. SessionService revokes by
// saving a revoked copy; DeleteBySessionID exists for the store contract.
type SessionStore interface {
	// FindBySessionID returns the record stored under the token digest
	// sessionIDDigest.
	FindBySessionID(sessionIDDigest string) (SessionRecord, bool, error)

	// Save inserts record under its sessionId digest, or replaces the record
	// already stored under that digest, and returns it.
	Save(record SessionRecord) (SessionRecord, error)

	// DeleteBySessionID removes and returns the record stored under the token
	// digest sessionIDDigest.
	DeleteBySessionID(sessionIDDigest string) (SessionRecord, bool, error)
}
