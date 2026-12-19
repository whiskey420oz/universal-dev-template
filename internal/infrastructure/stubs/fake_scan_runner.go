package stubs

import (
	"errors"
	"strings"

	"aegis-core/internal/domain"
)

// FakeScanRunner is the scripted fake scan runner stub (RL04 section 1 async
// exposure-scan job port).
//
// A target containing "fail" returns an error with message "simulated scan
// failure"; any other target succeeds, returning "<kind>:ok:<target>" with the
// kind name lowercased.
type FakeScanRunner struct{}

// NewFakeScanRunner builds the scripted scan runner.
func NewFakeScanRunner() *FakeScanRunner {
	return &FakeScanRunner{}
}

// Run executes a simulated scan.
func (f *FakeScanRunner) Run(kind domain.ScanKind, target string) (string, error) {
	if strings.Contains(target, "fail") {
		return "", errors.New("simulated scan failure")
	}
	return strings.ToLower(string(kind)) + ":ok:" + target, nil
}
