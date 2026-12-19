package application

import (
	"time"

	"aegis-core/internal/domain"
)

// SessionService is the server-side session lifecycle (RL05 section 1 session
// properties; RL05 section 7, ST-2 session/token shapes: fixation, expiry,
// revocation).
//
// Fixation-safe surface: no method accepts a client-supplied token to create a
// session. A raw token always comes from the constructor-supplied supplier at
// creation/rotation time. Validation is server-side on every call (RULES S5):
// a session is valid only when it exists, is not revoked, now is strictly
// before its expiry instant (the expiry instant itself is invalid), and the
// identity port still authenticates its subject.
//
// Tokens at rest: the store is keyed by the lowercase SHA-256 hex digest of
// the raw token, and every stored SessionRecord carries that digest in
// SessionID, never the raw token. CreateSession and Rotate return a transient
// copy whose SessionID is the raw token so the caller receives the usable
// credential exactly once; Get and Logout return the stored record (digest).
// Every lookup method accepts the raw token, hashes it, and looks up the
// digest. Rotation preserves the absolute lifetime (expiresAt unchanged,
// createdAt moves to the rotation instant) and revokes the old record. Logout
// is idempotent for an already-revoked session. Unknown tokens raise a
// ValidationError from Get/Logout; Validate never throws and returns false for
// an unknown/blank token or zero now. No method reads a clock.
type SessionService struct {
	identityPort  domain.IdentityPort
	tokenSupplier func() string
	sessionStore  domain.SessionStore
}

// NewSessionService validates dependencies and builds the session service.
func NewSessionService(
	identityPort domain.IdentityPort,
	tokenSupplier func() string,
	sessionStore domain.SessionStore,
) (*SessionService, error) {
	if identityPort == nil {
		return nil, domain.NewValidationError("identityPort must not be null")
	}
	if tokenSupplier == nil {
		return nil, domain.NewValidationError("tokenSupplier must not be null")
	}
	if sessionStore == nil {
		return nil, domain.NewValidationError("sessionStore must not be null")
	}
	return &SessionService{
		identityPort:  identityPort,
		tokenSupplier: tokenSupplier,
		sessionStore:  sessionStore,
	}, nil
}

// CreateSession creates a session for subjectRef under tenantID expiring at
// now+ttl. The stored record carries the token digest; the returned copy
// carries the raw supplier token in SessionID exactly once.
func (s *SessionService) CreateSession(
	subjectRef, tenantID string,
	now time.Time,
	ttl time.Duration,
) (domain.SessionRecord, error) {
	if err := requireNonBlank(subjectRef, "subjectRef"); err != nil {
		return domain.SessionRecord{}, err
	}
	if err := requireNonBlank(tenantID, "tenantId"); err != nil {
		return domain.SessionRecord{}, err
	}
	if now.IsZero() {
		return domain.SessionRecord{}, domain.NewValidationError("now must not be null")
	}
	if ttl <= 0 {
		return domain.SessionRecord{}, domain.NewValidationError("ttl must not be null or non-positive")
	}
	if !s.identityPort.Authenticate(subjectRef) {
		return domain.SessionRecord{}, domain.NewStateError("authentication denied")
	}
	token, err := s.requireToken()
	if err != nil {
		return domain.SessionRecord{}, err
	}
	hashedToken := sha256HexText(token)
	if _, found, err := s.sessionStore.FindBySessionID(hashedToken); err != nil {
		return domain.SessionRecord{}, err
	} else if found {
		return domain.SessionRecord{}, domain.NewStateError("duplicate session token: %s", hashedToken)
	}
	created := domain.SessionRecord{
		SessionID:  hashedToken,
		SubjectRef: subjectRef,
		CreatedAt:  now,
		ExpiresAt:  now.Add(ttl),
		Revoked:    false,
		TenantID:   tenantID,
	}
	if _, err := s.sessionStore.Save(created); err != nil {
		return domain.SessionRecord{}, err
	}
	return withSessionID(created, token), nil
}

// Validate reports whether rawToken identifies a currently valid session at
// now. It never returns an error; a store failure fails closed as false.
func (s *SessionService) Validate(rawToken string, now time.Time) bool {
	if isBlank(rawToken) || now.IsZero() {
		return false
	}
	record, found, err := s.sessionStore.FindBySessionID(sha256HexText(rawToken))
	if err != nil || !found || record.Revoked || !now.Before(record.ExpiresAt) {
		return false
	}
	return s.identityPort.Authenticate(record.SubjectRef)
}

// Rotate rotates a valid session onto a fresh supplier token, preserving its
// absolute expiry. The returned copy carries the raw new token exactly once.
func (s *SessionService) Rotate(rawToken string, now time.Time) (domain.SessionRecord, error) {
	if !s.Validate(rawToken, now) {
		return domain.SessionRecord{}, domain.NewStateError("session is not valid for rotation: %s", rawToken)
	}
	hashedCurrentToken := sha256HexText(rawToken)
	current, found, err := s.sessionStore.FindBySessionID(hashedCurrentToken)
	if err != nil {
		return domain.SessionRecord{}, err
	}
	if !found {
		return domain.SessionRecord{}, domain.NewStateError("session is not valid for rotation: %s", rawToken)
	}
	newToken, err := s.requireToken()
	if err != nil {
		return domain.SessionRecord{}, err
	}
	hashedNewToken := sha256HexText(newToken)
	if _, exists, err := s.sessionStore.FindBySessionID(hashedNewToken); err != nil {
		return domain.SessionRecord{}, err
	} else if exists {
		return domain.SessionRecord{}, domain.NewStateError("duplicate session token: %s", hashedNewToken)
	}
	if _, err := s.sessionStore.Save(current.WithRevoked()); err != nil {
		return domain.SessionRecord{}, err
	}
	rotated := domain.SessionRecord{
		SessionID:  hashedNewToken,
		SubjectRef: current.SubjectRef,
		CreatedAt:  now,
		ExpiresAt:  current.ExpiresAt,
		Revoked:    false,
		TenantID:   current.TenantID,
	}
	if _, err := s.sessionStore.Save(rotated); err != nil {
		return domain.SessionRecord{}, err
	}
	return withSessionID(rotated, newToken), nil
}

// Logout revokes the session identified by rawToken. Logging out an
// already-revoked session returns its record unchanged (idempotent).
func (s *SessionService) Logout(rawToken string) (domain.SessionRecord, error) {
	current, err := s.requireRecord(rawToken)
	if err != nil {
		return domain.SessionRecord{}, err
	}
	if current.Revoked {
		return current, nil
	}
	revoked := current.WithRevoked()
	if _, err := s.sessionStore.Save(revoked); err != nil {
		return domain.SessionRecord{}, err
	}
	return revoked, nil
}

// Get returns the stored record for rawToken (looked up by its digest). The
// returned record's SessionID is the token digest, not the raw token.
func (s *SessionService) Get(rawToken string) (domain.SessionRecord, error) {
	return s.requireRecord(rawToken)
}

func (s *SessionService) requireRecord(rawToken string) (domain.SessionRecord, error) {
	if err := requireNonBlank(rawToken, "sessionId"); err != nil {
		return domain.SessionRecord{}, err
	}
	record, found, err := s.sessionStore.FindBySessionID(sha256HexText(rawToken))
	if err != nil {
		return domain.SessionRecord{}, err
	}
	if !found {
		return domain.SessionRecord{}, domain.NewValidationError("unknown sessionId: %s", rawToken)
	}
	return record, nil
}

func (s *SessionService) requireToken() (string, error) {
	token := s.tokenSupplier()
	if isBlank(token) {
		return "", domain.NewStateError("token supplier produced no token")
	}
	return token, nil
}

func withSessionID(record domain.SessionRecord, sessionID string) domain.SessionRecord {
	record.SessionID = sessionID
	return record
}
