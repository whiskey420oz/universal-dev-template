package application

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
	"time"

	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/stubs"
)

var (
	sessionTestAT  = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	sessionTestTTL = 30 * time.Minute
)

// mutableIdentityPort proves Validate re-authenticates on every call (S5).
type mutableIdentityPort struct {
	allowed bool
}

func (m *mutableIdentityPort) Authenticate(string) bool      { return m.allowed }
func (m *mutableIdentityPort) Authorize(string, string) bool { return m.allowed }

func sessionTokenSequence(tokens ...string) func() string {
	index := 0
	return func() string {
		if index < len(tokens) {
			token := tokens[index]
			index++
			return token
		}
		return ""
	}
}

func independentSessionSHA256Hex(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func newTestSessionService(
	t *testing.T,
	identity domain.IdentityPort,
	supplier func() string,
	store domain.SessionStore,
) *SessionService {
	t.Helper()
	service, err := NewSessionService(identity, supplier, store)
	if err != nil {
		t.Fatalf("NewSessionService returned error: %v", err)
	}
	return service
}

func TestSessionServiceCreateAndValidateHappyPathUsesSupplierToken(t *testing.T) {
	service := newTestSessionService(t,
		allowAllIdentityPort{},
		sessionTokenSequence("tok-1", "tok-2"),
		stubs.NewInMemorySessionStore())

	created, err := service.CreateSession("admin", "tenant-a", sessionTestAT, sessionTestTTL)
	if err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}

	if created.SessionID != "tok-1" {
		t.Fatalf("created.sessionId = %q, want tok-1", created.SessionID)
	}
	if created.SubjectRef != "admin" {
		t.Fatalf("subjectRef = %q, want admin", created.SubjectRef)
	}
	if !created.CreatedAt.Equal(sessionTestAT) {
		t.Fatalf("createdAt = %v, want %v", created.CreatedAt, sessionTestAT)
	}
	if !created.ExpiresAt.Equal(sessionTestAT.Add(sessionTestTTL)) {
		t.Fatalf("expiresAt = %v, want %v", created.ExpiresAt, sessionTestAT.Add(sessionTestTTL))
	}
	if created.Revoked {
		t.Fatal("revoked = true, want false")
	}

	stored, err := service.Get("tok-1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if stored.SessionID != independentSessionSHA256Hex("tok-1") {
		t.Fatalf("stored.sessionId = %q, want %q", stored.SessionID, independentSessionSHA256Hex("tok-1"))
	}
	if stored.SessionID == "tok-1" {
		t.Fatal("stored.sessionId must not be raw token")
	}
	if reflect.DeepEqual(created, stored) {
		t.Fatal("returned transient copy must not equal stored record")
	}
	if stored.SubjectRef != created.SubjectRef {
		t.Fatalf("stored.subjectRef = %q, want %q", stored.SubjectRef, created.SubjectRef)
	}
	if !stored.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("stored.createdAt = %v, want %v", stored.CreatedAt, created.CreatedAt)
	}
	if !stored.ExpiresAt.Equal(created.ExpiresAt) {
		t.Fatalf("stored.expiresAt = %v, want %v", stored.ExpiresAt, created.ExpiresAt)
	}
	if stored.Revoked != created.Revoked {
		t.Fatalf("stored.revoked = %v, want %v", stored.Revoked, created.Revoked)
	}
	if stored.TenantID != created.TenantID {
		t.Fatalf("stored.tenantId = %q, want %q", stored.TenantID, created.TenantID)
	}
	if !service.Validate("tok-1", sessionTestAT) {
		t.Fatal("Validate at creation instant = false, want true")
	}
	if !service.Validate("tok-1", sessionTestAT.Add(sessionTestTTL-time.Second)) {
		t.Fatal("Validate one second before expiry = false, want true")
	}
}

func TestSessionServiceStoredRecordHoldsSHA256HashNotRawToken(t *testing.T) {
	service := newTestSessionService(t,
		allowAllIdentityPort{}, sessionTokenSequence("tok-1"), stubs.NewInMemorySessionStore())

	created, err := service.CreateSession("admin", "tenant-a", sessionTestAT, sessionTestTTL)
	if err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}

	if created.SessionID != "tok-1" {
		t.Fatalf("created.sessionId = %q, want tok-1", created.SessionID)
	}
	stored, err := service.Get("tok-1")
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	expectedHash := independentSessionSHA256Hex("tok-1")
	if stored.SessionID != expectedHash {
		t.Fatalf("stored.sessionId = %q, want %q", stored.SessionID, expectedHash)
	}
	if stored.SessionID == "tok-1" {
		t.Fatal("stored.sessionId must not be raw token")
	}
	if service.Validate(expectedHash, sessionTestAT) {
		t.Fatal("digest itself must not validate as a credential")
	}
	_, err = service.Get(expectedHash)
	requireValidationError(t, err, "unknown sessionId")
}

func TestSessionServiceFixationAttackerFixedIDIsInvalidAndCreatedIDComesFromSupplier(t *testing.T) {
	service := newTestSessionService(t,
		allowAllIdentityPort{},
		sessionTokenSequence("tok-1", "tok-2"),
		stubs.NewInMemorySessionStore())

	if service.Validate("attacker-fixed", sessionTestAT) {
		t.Fatal("Validate(attacker-fixed) = true, want false")
	}

	created, err := service.CreateSession("admin", "tenant-a", sessionTestAT, sessionTestTTL)
	if err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}

	if created.SessionID != "tok-1" {
		t.Fatalf("created.sessionId = %q, want tok-1", created.SessionID)
	}
	if service.Validate("attacker-fixed", sessionTestAT) {
		t.Fatal("Validate(attacker-fixed) after create = true, want false")
	}
	if !service.Validate(created.SessionID, sessionTestAT) {
		t.Fatal("Validate(created) = false, want true")
	}
}

func TestSessionServiceExpiryInstantItselfIsInvalid(t *testing.T) {
	service := newTestSessionService(t,
		allowAllIdentityPort{}, sessionTokenSequence("tok-1"), stubs.NewInMemorySessionStore())
	created, err := service.CreateSession("admin", "tenant-a", sessionTestAT, sessionTestTTL)
	if err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}

	if !service.Validate("tok-1", created.ExpiresAt.Add(-time.Second)) {
		t.Fatal("Validate one second before expiry = false, want true")
	}
	if service.Validate("tok-1", created.ExpiresAt) {
		t.Fatal("Validate at expiry instant = true, want false")
	}
	if service.Validate("tok-1", created.ExpiresAt.Add(time.Second)) {
		t.Fatal("Validate after expiry = true, want false")
	}
}

func TestSessionServiceValidateNeverThrowsForBlankUnknownOrNullNow(t *testing.T) {
	service := newTestSessionService(t,
		allowAllIdentityPort{}, sessionTokenSequence("tok-1"), stubs.NewInMemorySessionStore())
	if _, err := service.CreateSession("admin", "tenant-a", sessionTestAT, sessionTestTTL); err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}

	if service.Validate("", sessionTestAT) {
		t.Fatal("Validate(blank token) = true, want false")
	}
	if service.Validate("  ", sessionTestAT) {
		t.Fatal("Validate(whitespace token) = true, want false")
	}
	if service.Validate("missing", sessionTestAT) {
		t.Fatal("Validate(missing) = true, want false")
	}
	if service.Validate("tok-1", time.Time{}) {
		t.Fatal("Validate(zero now) = true, want false")
	}
}

func TestSessionServiceValidateRechecksAuthenticationOnEveryCall(t *testing.T) {
	identity := &mutableIdentityPort{allowed: true}
	service := newTestSessionService(t,
		identity, sessionTokenSequence("tok-1"), stubs.NewInMemorySessionStore())
	if _, err := service.CreateSession("admin", "tenant-a", sessionTestAT, sessionTestTTL); err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}
	if !service.Validate("tok-1", sessionTestAT.Add(time.Second)) {
		t.Fatal("first Validate = false, want true")
	}

	identity.allowed = false
	if service.Validate("tok-1", sessionTestAT.Add(2*time.Second)) {
		t.Fatal("Validate with denied identity = true, want false")
	}

	identity.allowed = true
	if !service.Validate("tok-1", sessionTestAT.Add(3*time.Second)) {
		t.Fatal("Validate after identity restored = false, want true")
	}
}

func TestSessionServiceLogoutRevokesAndIsIdempotent(t *testing.T) {
	service := newTestSessionService(t,
		allowAllIdentityPort{}, sessionTokenSequence("tok-1"), stubs.NewInMemorySessionStore())
	if _, err := service.CreateSession("admin", "tenant-a", sessionTestAT, sessionTestTTL); err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}

	loggedOut, err := service.Logout("tok-1")
	if err != nil {
		t.Fatalf("Logout returned error: %v", err)
	}

	if loggedOut.SessionID != independentSessionSHA256Hex("tok-1") {
		t.Fatalf("loggedOut.sessionId = %q, want digest", loggedOut.SessionID)
	}
	if loggedOut.SessionID == "tok-1" {
		t.Fatal("logout must not return raw token")
	}
	if !loggedOut.Revoked {
		t.Fatal("loggedOut.revoked = false, want true")
	}
	if service.Validate("tok-1", sessionTestAT.Add(time.Second)) {
		t.Fatal("Validate after logout = true, want false")
	}
	stored, err := service.Get("tok-1")
	if err != nil {
		t.Fatalf("Get after logout returned error: %v", err)
	}
	if !reflect.DeepEqual(loggedOut, stored) {
		t.Fatalf("get after logout = %+v, want %+v", stored, loggedOut)
	}

	again, err := service.Logout("tok-1")
	if err != nil {
		t.Fatalf("second Logout returned error: %v", err)
	}
	if !reflect.DeepEqual(loggedOut, again) {
		t.Fatalf("second logout = %+v, want %+v", again, loggedOut)
	}
	if !again.Revoked {
		t.Fatal("again.revoked = false, want true")
	}
	if service.Validate("tok-1", sessionTestAT.Add(2*time.Second)) {
		t.Fatal("Validate after second logout = true, want false")
	}
}

func TestSessionServiceRotateRevokesOldPreservesSubjectAndAbsoluteExpiry(t *testing.T) {
	service := newTestSessionService(t,
		allowAllIdentityPort{},
		sessionTokenSequence("tok-1", "tok-2"),
		stubs.NewInMemorySessionStore())
	old, err := service.CreateSession("admin", "tenant-a", sessionTestAT, sessionTestTTL)
	if err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}
	rotateAt := sessionTestAT.Add(10 * time.Minute)

	rotated, err := service.Rotate("tok-1", rotateAt)
	if err != nil {
		t.Fatalf("Rotate returned error: %v", err)
	}

	if rotated.SessionID != "tok-2" {
		t.Fatalf("rotated.sessionId = %q, want tok-2", rotated.SessionID)
	}
	if rotated.SubjectRef != "admin" {
		t.Fatalf("rotated.subjectRef = %q, want admin", rotated.SubjectRef)
	}
	if !rotated.CreatedAt.Equal(rotateAt) {
		t.Fatalf("rotated.createdAt = %v, want %v", rotated.CreatedAt, rotateAt)
	}
	if !rotated.ExpiresAt.Equal(old.ExpiresAt) {
		t.Fatalf("rotated.expiresAt = %v, want %v", rotated.ExpiresAt, old.ExpiresAt)
	}
	if rotated.Revoked {
		t.Fatal("rotated.revoked = true, want false")
	}
	oldStored, err := service.Get("tok-1")
	if err != nil {
		t.Fatalf("Get(tok-1) returned error: %v", err)
	}
	if !oldStored.Revoked {
		t.Fatal("old stored record revoked = false, want true")
	}
	if service.Validate("tok-1", rotateAt) {
		t.Fatal("Validate(tok-1) after rotate = true, want false")
	}
	if !service.Validate("tok-2", rotateAt) {
		t.Fatal("Validate(tok-2) after rotate = false, want true")
	}
	if oldStored.SessionID != independentSessionSHA256Hex("tok-1") {
		t.Fatalf("old stored sessionId = %q, want digest", oldStored.SessionID)
	}
	newStored, err := service.Get("tok-2")
	if err != nil {
		t.Fatalf("Get(tok-2) returned error: %v", err)
	}
	if newStored.SessionID != independentSessionSHA256Hex("tok-2") {
		t.Fatalf("new stored sessionId = %q, want digest", newStored.SessionID)
	}
	if newStored.SessionID == "tok-2" {
		t.Fatal("stored new session must not hold raw token")
	}
	if service.Validate(newStored.SessionID, rotateAt) {
		t.Fatal("digest of new session must not validate as credential")
	}
}

func TestSessionServiceRotateExpiredSessionIsRejectedAndLeavesRecordUnchanged(t *testing.T) {
	service := newTestSessionService(t,
		allowAllIdentityPort{},
		sessionTokenSequence("tok-1", "tok-2"),
		stubs.NewInMemorySessionStore())
	created, err := service.CreateSession("admin", "tenant-a", sessionTestAT, sessionTestTTL)
	if err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}

	_, err = service.Rotate("tok-1", created.ExpiresAt)
	requireStateError(t, err, "session is not valid for rotation")
	_, err = service.Rotate("tok-1", created.ExpiresAt.Add(time.Second))
	requireStateError(t, err, "session is not valid for rotation")
	stored, err := service.Get("tok-1")
	if err != nil {
		t.Fatalf("Get(tok-1) returned error: %v", err)
	}
	if stored.Revoked {
		t.Fatal("expired rotation revoked session, want unchanged")
	}
	if service.Validate("tok-1", created.ExpiresAt.Add(time.Second)) {
		t.Fatal("Validate after expiry = true, want false")
	}
}

func TestSessionServiceRotateUnknownOrRevokedSessionIsRejected(t *testing.T) {
	service := newTestSessionService(t,
		allowAllIdentityPort{},
		sessionTokenSequence("tok-1", "tok-2"),
		stubs.NewInMemorySessionStore())

	_, err := service.Rotate("missing", sessionTestAT)
	requireStateError(t, err, "session is not valid for rotation")
	_, err = service.Rotate("", sessionTestAT)
	requireStateError(t, err, "session is not valid for rotation")

	if _, err := service.CreateSession("admin", "tenant-a", sessionTestAT, sessionTestTTL); err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}
	if _, err := service.Logout("tok-1"); err != nil {
		t.Fatalf("Logout returned error: %v", err)
	}
	_, err = service.Rotate("tok-1", sessionTestAT.Add(time.Second))
	requireStateError(t, err, "session is not valid for rotation")
}

func TestSessionServiceRotateDuplicateTokenLeavesOldSessionUnchanged(t *testing.T) {
	service := newTestSessionService(t,
		allowAllIdentityPort{},
		sessionTokenSequence("tok-1", "tok-1"),
		stubs.NewInMemorySessionStore())
	if _, err := service.CreateSession("admin", "tenant-a", sessionTestAT, sessionTestTTL); err != nil {
		t.Fatalf("CreateSession returned error: %v", err)
	}

	_, err := service.Rotate("tok-1", sessionTestAT.Add(time.Second))
	requireStateError(t, err, "duplicate session token")

	stored, err := service.Get("tok-1")
	if err != nil {
		t.Fatalf("Get(tok-1) returned error: %v", err)
	}
	if stored.Revoked {
		t.Fatal("old session revoked after failed rotation, want unchanged")
	}
	if !service.Validate("tok-1", sessionTestAT.Add(time.Second)) {
		t.Fatal("Validate(tok-1) after failed rotation = false, want true")
	}
}

func TestSessionServiceDeniedAuthenticationCreateThrowsAndStoresNothing(t *testing.T) {
	service := newTestSessionService(t,
		stubs.NewStubIdentityPort(),
		sessionTokenSequence("tok-1", "tok-2"),
		stubs.NewInMemorySessionStore())

	_, err := service.CreateSession("admin", "tenant-a", sessionTestAT, sessionTestTTL)
	requireStateError(t, err, "authentication denied")

	if service.Validate("tok-1", sessionTestAT) {
		t.Fatal("Validate(tok-1) after denied creation = true, want false")
	}
	_, err = service.Get("tok-1")
	requireValidationError(t, err, "unknown sessionId")
}

func TestSessionServiceBlankSubjectNullNowAndNonPositiveTTLAreIllegalArgument(t *testing.T) {
	service := newTestSessionService(t,
		allowAllIdentityPort{}, sessionTokenSequence("tok-1"), stubs.NewInMemorySessionStore())

	_, err := service.CreateSession("", "tenant-a", sessionTestAT, sessionTestTTL)
	requireValidationError(t, err, "subjectRef")
	_, err = service.CreateSession("  ", "tenant-a", sessionTestAT, sessionTestTTL)
	requireValidationError(t, err, "subjectRef")
	_, err = service.CreateSession("admin", "tenant-a", time.Time{}, sessionTestTTL)
	requireValidationError(t, err, "now")
	_, err = service.CreateSession("admin", "", sessionTestAT, sessionTestTTL)
	requireValidationError(t, err, "tenantId")
	_, err = service.CreateSession("admin", "  ", sessionTestAT, sessionTestTTL)
	requireValidationError(t, err, "tenantId")
	_, err = service.CreateSession("admin", "tenant-a", sessionTestAT, 0)
	requireValidationError(t, err, "ttl")
	_, err = service.CreateSession("admin", "tenant-a", sessionTestAT, -time.Second)
	requireValidationError(t, err, "ttl")
	if service.Validate("tok-1", sessionTestAT) {
		t.Fatal("Validate(tok-1) after rejected creates = true, want false")
	}
}

func TestSessionServiceDuplicateTokenFromSupplierIsIllegalState(t *testing.T) {
	service := newTestSessionService(t,
		allowAllIdentityPort{},
		sessionTokenSequence("tok-1", "tok-1"),
		stubs.NewInMemorySessionStore())
	if _, err := service.CreateSession("admin", "tenant-a", sessionTestAT, sessionTestTTL); err != nil {
		t.Fatalf("first CreateSession returned error: %v", err)
	}

	_, err := service.CreateSession("admin", "tenant-a", sessionTestAT, sessionTestTTL)
	requireStateError(t, err, "duplicate session token")
	if !service.Validate("tok-1", sessionTestAT) {
		t.Fatal("Validate(tok-1) after duplicate token rejection = false, want true")
	}
}

func TestSessionServiceBlankOrNullTokenFromSupplierIsIllegalState(t *testing.T) {
	blankService := newTestSessionService(t,
		allowAllIdentityPort{}, sessionTokenSequence("  "), stubs.NewInMemorySessionStore())
	_, err := blankService.CreateSession("admin", "tenant-a", sessionTestAT, sessionTestTTL)
	requireStateError(t, err, "token supplier produced no token")

	nullService := newTestSessionService(t,
		allowAllIdentityPort{}, func() string { return "" }, stubs.NewInMemorySessionStore())
	_, err = nullService.CreateSession("admin", "tenant-a", sessionTestAT, sessionTestTTL)
	requireStateError(t, err, "token supplier produced no token")
}

func TestSessionServiceUnknownGetAndLogoutAreIllegalArgument(t *testing.T) {
	service := newTestSessionService(t,
		allowAllIdentityPort{}, sessionTokenSequence("tok-1"), stubs.NewInMemorySessionStore())

	_, err := service.Get("missing")
	requireValidationError(t, err, "unknown sessionId")
	_, err = service.Get("")
	requireValidationError(t, err, "sessionId")
	_, err = service.Get("  ")
	requireValidationError(t, err, "sessionId")
	_, err = service.Logout("missing")
	requireValidationError(t, err, "unknown sessionId")
	_, err = service.Logout("")
	requireValidationError(t, err, "sessionId")
}

func TestSessionServiceNullConstructorArgumentsAreIllegalArgument(t *testing.T) {
	_, err := NewSessionService(nil, sessionTokenSequence("tok-1"), stubs.NewInMemorySessionStore())
	requireValidationError(t, err, "identityPort")
	_, err = NewSessionService(allowAllIdentityPort{}, nil, stubs.NewInMemorySessionStore())
	requireValidationError(t, err, "tokenSupplier")
	_, err = NewSessionService(allowAllIdentityPort{}, sessionTokenSequence("tok-1"), nil)
	requireValidationError(t, err, "sessionStore")
}
