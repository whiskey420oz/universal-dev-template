package application

import (
	"strings"
	"testing"

	"aegis-core/internal/domain"
)

// allowAllIdentityPort is the shared test fake identity port that
// authenticates and authorizes every subject (port of Java
// AllowAllIdentityPort). Production stubs remain deny-by-default (S2/S5).
type allowAllIdentityPort struct{}

func (allowAllIdentityPort) Authenticate(string) bool      { return true }
func (allowAllIdentityPort) Authorize(string, string) bool { return true }

func requireValidationError(t *testing.T, err error, fragment string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected ValidationError containing %q, got nil", fragment)
	}
	if !domain.IsValidationError(err) {
		t.Fatalf("expected ValidationError, got %T: %v", err, err)
	}
	if fragment != "" && !strings.Contains(err.Error(), fragment) {
		t.Fatalf("error = %q, want substring %q", err.Error(), fragment)
	}
}

func requireStateError(t *testing.T, err error, fragment string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected StateError containing %q, got nil", fragment)
	}
	if !domain.IsStateError(err) {
		t.Fatalf("expected StateError, got %T: %v", err, err)
	}
	if fragment != "" && !strings.Contains(err.Error(), fragment) {
		t.Fatalf("error = %q, want substring %q", err.Error(), fragment)
	}
}
