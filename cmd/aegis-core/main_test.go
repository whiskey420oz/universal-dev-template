package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunStubDemoWithoutThrowing(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(&stdout, &stderr); code != 0 {
		t.Fatalf("run() exit code = %d, want 0; stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}
	output := stdout.String()
	for _, want := range []string{
		"INFO ingestion.suricata stored=1 quarantined=0",
		"INFO ingestion.zeek stored=1 quarantined=0",
		"INFO promotion disposition=INCIDENT",
		"INFO incident state=CLOSED id=inc-1",
		"INFO report events=2 sha256=72d81724dd0e",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("output missing %q:\n%s", want, output)
		}
	}
	if lines := strings.Split(strings.TrimSpace(output), "\n"); len(lines) != 5 {
		t.Errorf("output has %d lines, want 5:\n%s", len(lines), output)
	}
}

func TestRunDemoFailureReturnsErrorWithoutOutput(t *testing.T) {
	var stdout bytes.Buffer
	// A dbFile whose parent path is a regular file cannot be created, forcing
	// the first store constructor to fail.
	blocker := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	err := runDemo(filepath.Join(blocker, "aegis.db"), &stdout)
	if err == nil {
		t.Fatal("runDemo over an uncreatable path returned nil error")
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want empty on failure", stdout.String())
	}
}
