package application

import (
	"strings"
	"testing"

	"aegis-core/internal/domain"
)

func placementConfigForTest(mtuB int, managementInterface, failModeIntent, plaintextSecret string) *domain.PlacementConfig {
	return &domain.PlacementConfig{
		SchemaVersion:       "1.0",
		PeerInterfaceA:      "eth1",
		PeerInterfaceB:      "eth2",
		MTUA:                1500,
		MTUB:                mtuB,
		ManagementInterface: managementInterface,
		FailModeIntent:      failModeIntent,
		PlaintextSecret:     plaintextSecret,
	}
}

func containsError(errors []string, fragment string) bool {
	for _, err := range errors {
		if strings.Contains(err, fragment) {
			return true
		}
	}
	return false
}

func TestConfigValidatorValidConfigPasses(t *testing.T) {
	validator := NewConfigValidator()
	errors := validator.Validate(placementConfigForTest(1500, "eth0", "fail-closed", ""))
	if len(errors) != 0 {
		t.Fatalf("expected no errors but got: %v", errors)
	}
}

func TestConfigValidatorMTUMismatchIsRejected(t *testing.T) {
	validator := NewConfigValidator()
	errors := validator.Validate(placementConfigForTest(9000, "eth0", "fail-closed", ""))
	if !containsError(errors, "MTU") {
		t.Fatalf("expected MTU error but got: %v", errors)
	}
}

func TestConfigValidatorBlankFailModeIsRejected(t *testing.T) {
	validator := NewConfigValidator()
	errors := validator.Validate(placementConfigForTest(1500, "eth0", "", ""))
	if !containsError(errors, "fail-mode") {
		t.Fatalf("expected fail-mode error but got: %v", errors)
	}
}

func TestConfigValidatorMgmtCollisionWithPeerIsRejected(t *testing.T) {
	validator := NewConfigValidator()
	errors := validator.Validate(placementConfigForTest(1500, "eth1", "fail-closed", ""))
	if !containsError(errors, "management") {
		t.Fatalf("expected management collision error but got: %v", errors)
	}
}

func TestConfigValidatorPlaintextSecretPresentIsRejected(t *testing.T) {
	validator := NewConfigValidator()
	errors := validator.Validate(placementConfigForTest(1500, "eth0", "fail-closed", "inline-plaintext-test-value"))
	if !containsError(errors, "plaintext secret") {
		t.Fatalf("expected plaintext secret error but got: %v", errors)
	}
}
