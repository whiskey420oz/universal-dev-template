package domain

// EventRepository is the event repository port (ADR-0009 section 4):
// tenant-scoped storage of normalized events with first-wins dedupe.
//
// The dedupe key is (TenantID, SourceType, SensorID, VendorEventID): the same
// vendor event id under different tenants is stored separately per tenant.
// Dedupe is first-wins: a duplicate save stores nothing and returns a
// SaveOutcome wrapping the previously stored event with Stored == false.
//
// A nil source type or sensor id is part of the key as null, distinct from an
// empty/blank string (which is part of the key as-is). Events with a blank or
// nil TenantID or VendorEventID are rejected with an error and nothing is
// stored; upstream they belong in quarantine.
type EventRepository interface {
	// Save stores event, or reports the previously stored event for the same
	// dedupe key.
	Save(event *NormalizedEvent) (SaveOutcome, error)

	// FindByTenant returns the events stored for tenantID in insertion order.
	// A null/blank tenant matches nothing (fail-closed).
	FindByTenant(tenantID string) ([]NormalizedEvent, error)

	// CountByTenant returns how many events are stored for tenantID (0 for a
	// null/blank tenant).
	CountByTenant(tenantID string) (int, error)

	// Count returns the total number of stored events across all tenants.
	// Diagnostics only.
	Count() (int, error)
}
