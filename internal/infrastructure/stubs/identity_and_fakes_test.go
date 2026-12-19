package stubs

import (
	"reflect"
	"testing"

	"aegis-core/internal/domain"
)

func TestStubIdentityAlwaysDenies(t *testing.T) {
	identityPort := NewStubIdentityPort()
	if identityPort.Authenticate("operator") {
		t.Fatal("Authenticate = true, want false")
	}
	if identityPort.AuthenticateWithCredential("operator", "credential-ref") {
		t.Fatal("AuthenticateWithCredential = true, want false")
	}
	if identityPort.Authorize("operator", "policy:deploy") {
		t.Fatal("Authorize = true, want false")
	}
}

func TestFakeThreatIntelReturnsScriptedIndicatorsAndStalenessFlag(t *testing.T) {
	port, err := NewFakeThreatIntelPort([]string{"indicator-1", "indicator-2"}, "stale")
	if err != nil {
		t.Fatalf("NewFakeThreatIntelPort returned error: %v", err)
	}
	if got := port.FetchIndicatorIDs(); !reflect.DeepEqual(got, []string{"indicator-1", "indicator-2"}) {
		t.Fatalf("FetchIndicatorIDs = %v, want [indicator-1 indicator-2]", got)
	}
	if got := port.StalenessFlag(); got != "stale" {
		t.Fatalf("StalenessFlag = %q, want stale", got)
	}
}

func TestFakeThreatIntelRejectsNilIndicatorIDs(t *testing.T) {
	if _, err := NewFakeThreatIntelPort(nil, "stale"); err == nil {
		t.Fatal("expected nil indicatorIds to be rejected")
	} else if !domain.IsValidationError(err) {
		t.Fatalf("expected ValidationError, got %T: %v", err, err)
	}
}
