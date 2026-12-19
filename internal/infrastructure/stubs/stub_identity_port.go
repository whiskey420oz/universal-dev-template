package stubs

// StubIdentityPort is the deny-by-default stub identity port until RL05 decides
// the live mechanism. Client-supplied role flags are never trusted here.
type StubIdentityPort struct{}

// NewStubIdentityPort builds the deny-by-default identity stub.
func NewStubIdentityPort() *StubIdentityPort {
	return &StubIdentityPort{}
}

// Authenticate always denies.
func (s *StubIdentityPort) Authenticate(string) bool {
	return false
}

// AuthenticateWithCredential always denies. Retained for compatibility with
// existing callers: credentialRef is an opaque reference name, never a secret.
func (s *StubIdentityPort) AuthenticateWithCredential(principal, credentialRef string) bool {
	return false
}

// Authorize always denies.
func (s *StubIdentityPort) Authorize(subjectRef, action string) bool {
	return false
}
