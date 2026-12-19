package application

import (
	"strconv"
	"strings"

	"aegis-core/internal/domain"
)

// ConfigValidator validates the typed placement config before orchestration
// (RL06 S4-S5 gate). Stub vocabulary only: fail-mode intent granularity and
// any default are decided at RL03/ADR, never here.
type ConfigValidator struct{}

// NewConfigValidator builds the placement config validator.
func NewConfigValidator() *ConfigValidator {
	return &ConfigValidator{}
}

var knownFailModes = map[string]struct{}{
	"fail-open":   {},
	"fail-closed": {},
}

// Validate returns the list of validation errors; an empty list means the
// config is valid.
func (v *ConfigValidator) Validate(config *domain.PlacementConfig) []string {
	errors := make([]string, 0)
	if config == nil {
		errors = append(errors, "placement config must not be null")
		return errors
	}
	errors = validateSchemaVersion(config.SchemaVersion, errors)
	if config.MTUA != config.MTUB {
		errors = append(errors,
			"peer MTU mismatch: mtuA="+strconv.Itoa(config.MTUA)+
				" mtuB="+strconv.Itoa(config.MTUB)+" must be equal")
	}
	errors = validateFailMode(config.FailModeIntent, errors)
	if isSameInterface(config.ManagementInterface, config.PeerInterfaceA) ||
		isSameInterface(config.ManagementInterface, config.PeerInterfaceB) {
		errors = append(errors,
			"management interface collides with a peer interface: mgmt must be a separate NIC")
	}
	if !isBlank(config.PlaintextSecret) {
		errors = append(errors,
			"plaintext secret field present: secrets must come from environment only")
	}
	return errors
}

func validateSchemaVersion(schemaVersion string, errors []string) []string {
	if isBlank(schemaVersion) {
		return append(errors, "unsupported schemaVersion: blank (expected major 1)")
	}
	trimmed := strings.TrimSpace(schemaVersion)
	majorPart := trimmed
	if dot := strings.Index(trimmed, "."); dot >= 0 {
		majorPart = trimmed[:dot]
	}
	majorPart = strings.TrimSpace(majorPart)
	major, err := strconv.Atoi(majorPart)
	if err != nil || major != 1 {
		return append(errors,
			"unsupported schemaVersion: '"+schemaVersion+"' (expected major 1)")
	}
	return errors
}

func validateFailMode(failModeIntent string, errors []string) []string {
	if isBlank(failModeIntent) {
		return append(errors,
			"fail-mode intent is blank: explicit intent required, no default allowed")
	}
	normalized := strings.ToLower(strings.TrimSpace(failModeIntent))
	if _, ok := knownFailModes[normalized]; !ok {
		return append(errors,
			"unknown fail-mode intent: '"+failModeIntent+"' (stub vocabulary: fail-open, fail-closed)")
	}
	return errors
}

func isSameInterface(a, b string) bool {
	if isBlank(a) || isBlank(b) {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
