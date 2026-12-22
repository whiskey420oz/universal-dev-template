package persistence

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"aegis-core/internal/domain"
)

var testAT = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

// allowAllIdentityPort is the persistence-test port equivalent of the Java
// AllowAllIdentityPort: it authenticates and authorizes every subject.
type allowAllIdentityPort struct{}

func (allowAllIdentityPort) Authenticate(string) bool      { return true }
func (allowAllIdentityPort) Authorize(string, string) bool { return true }

// successTransport records every call and always acknowledges with "{}".
type successTransport struct {
	methods []string
	uris    []string
	bodies  []string
}

func (t *successTransport) Send(method, uri string, body *string) (string, error) {
	t.methods = append(t.methods, method)
	t.uris = append(t.uris, uri)
	if body == nil {
		t.bodies = append(t.bodies, "")
	} else {
		t.bodies = append(t.bodies, *body)
	}
	return "{}", nil
}

func (t *successTransport) calls() int { return len(t.methods) }

func sha256Hex(raw string) string {
	digest := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(digest[:])
}

// readDatabaseText reads the database file plus its WAL sidecar when present.
func readDatabaseText(t *testing.T, dbFile string) string {
	t.Helper()
	data, err := os.ReadFile(dbFile)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", dbFile, err)
	}
	text := string(data)
	walFile := dbFile + "-wal"
	if walData, err := os.ReadFile(walFile); err == nil {
		text += string(walData)
	} else if !os.IsNotExist(err) {
		t.Fatalf("ReadFile(%s): %v", walFile, err)
	}
	return text
}

func strPtr(value string) *string { return &value }

func persistenceEvent(eventID, sourceType, tenantID string, disposition domain.Disposition) domain.NormalizedEvent {
	epoch := time.Unix(0, 0).UTC()
	return domain.NormalizedEvent{
		SchemaVersion:     "0.1",
		SourceType:        strPtr(sourceType),
		SensorID:          strPtr("sensor-1"),
		VendorEventID:     "vendor-" + eventID,
		Disposition:       disposition,
		EventID:           eventID,
		EventTimeObserved: epoch,
		EventTimeIngested: epoch,
		TenantID:          tenantID,
	}
}

func requireValidationError(t *testing.T, err error, label string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected validation error, got nil", label)
	}
	if !domain.IsValidationError(err) {
		t.Fatalf("%s: expected validation error, got %T: %v", label, err, err)
	}
}

func requireStateError(t *testing.T, err error, label string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected state error, got nil", label)
	}
	if !domain.IsStateError(err) {
		t.Fatalf("%s: expected state error, got %T: %v", label, err, err)
	}
}

func mustAbs(t *testing.T, path string) string {
	t.Helper()
	absolute, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("filepath.Abs(%s): %v", path, err)
	}
	return absolute
}
