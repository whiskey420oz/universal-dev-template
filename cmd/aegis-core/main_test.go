package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunScaffoldExitsZeroAndPrints(t *testing.T) {
	var stdout bytes.Buffer
	if code := run(&stdout); code != 0 {
		t.Fatalf("run() exit code = %d, want 0", code)
	}
	if !strings.Contains(stdout.String(), "aegis-core") {
		t.Fatalf("run() output = %q, want it to mention aegis-core", stdout.String())
	}
}
