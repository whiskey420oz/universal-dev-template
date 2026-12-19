package stubs

import (
	"reflect"
	"testing"
	"time"

	"aegis-core/internal/domain"
)

func repositoryStrPtr(value string) *string { return &value }

func repositoryIntPtr(value int) *int { return &value }

func repositoryTestEvent(tenantID, vendorEventID, eventID string) domain.NormalizedEvent {
	return domain.NormalizedEvent{
		SchemaVersion:     "0.1",
		SourceType:        repositoryStrPtr("suricata"),
		SensorID:          repositoryStrPtr("sensor-1"),
		VendorEventID:     vendorEventID,
		Disposition:       domain.DispositionDetected,
		EventID:           eventID,
		EventTimeObserved: time.Unix(0, 0).UTC(),
		EventTimeIngested: time.Unix(0, 0).UTC(),
		TenantID:          tenantID,
	}
}

// Ported from Java StubAdaptersTest and TenantScopingTest repository section.

func TestDuplicateSaveReturnsExistingAndCountsOnce(t *testing.T) {
	repository := NewInMemoryEventRepository()
	first := repositoryTestEvent("tenant-a", "vendor-1", "core-1")
	duplicate := repositoryTestEvent("tenant-a", "vendor-1", "core-2")

	firstOutcome, err := repository.Save(&first)
	if err != nil {
		t.Fatalf("Save(first): %v", err)
	}
	if !firstOutcome.Stored || !reflect.DeepEqual(firstOutcome.Event, first) {
		t.Errorf("first outcome = %+v, want stored first event", firstOutcome)
	}
	duplicateOutcome, err := repository.Save(&duplicate)
	if err != nil {
		t.Fatalf("Save(duplicate): %v", err)
	}
	if duplicateOutcome.Stored {
		t.Error("duplicate outcome stored = true, want false")
	}
	if !reflect.DeepEqual(duplicateOutcome.Event, first) {
		t.Errorf("duplicate outcome event = %+v, want first %+v", duplicateOutcome.Event, first)
	}
	count, err := repository.Count()
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	if count != 1 {
		t.Errorf("count = %d, want 1", count)
	}
}

func TestSaveOutcomeReportsFirstWinsForDuplicateKey(t *testing.T) {
	repository := NewInMemoryEventRepository()
	first := repositoryTestEvent("tenant-a", "vendor-1", "core-1")
	duplicate := repositoryTestEvent("tenant-a", "vendor-1", "core-2")

	firstOutcome, err := repository.Save(&first)
	if err != nil || !firstOutcome.Stored {
		t.Fatalf("Save(first) = %+v, %v; want stored", firstOutcome, err)
	}
	duplicateOutcome, err := repository.Save(&duplicate)
	if err != nil {
		t.Fatalf("Save(duplicate): %v", err)
	}
	if duplicateOutcome.Stored {
		t.Error("duplicate outcome stored = true, want false")
	}
	if !reflect.DeepEqual(duplicateOutcome.Event, first) {
		t.Errorf("duplicate event = %+v, want first %+v", duplicateOutcome.Event, first)
	}
	events, err := repository.FindByTenant("tenant-a")
	if err != nil {
		t.Fatalf("FindByTenant: %v", err)
	}
	if !reflect.DeepEqual(events, []domain.NormalizedEvent{first}) {
		t.Errorf("findByTenant = %+v, want [first]", events)
	}
	if count, _ := repository.Count(); count != 1 {
		t.Errorf("count = %d, want 1", count)
	}
}

func TestNullVendorEventIDIsRejected(t *testing.T) {
	repository := NewInMemoryEventRepository()
	event := repositoryTestEvent("tenant-a", "", "core-1")
	if _, err := repository.Save(&event); err == nil {
		t.Fatal("Save(blank vendorEventId) succeeded, want error")
	}
	count, err := repository.Count()
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	if count != 0 {
		t.Errorf("count = %d, want 0", count)
	}
}

func TestNilEventIsRejected(t *testing.T) {
	repository := NewInMemoryEventRepository()
	_, err := repository.Save(nil)
	if err == nil || err.Error() != "event must not be null" {
		t.Fatalf("Save(nil) error = %v, want event must not be null", err)
	}
}

func TestSameVendorEventUnderDifferentTenantsIsStoredPerTenant(t *testing.T) {
	repository := NewInMemoryEventRepository()
	tenantA := repositoryTestEvent("tenant-a", "vendor-1", "core-a")
	tenantB := repositoryTestEvent("tenant-b", "vendor-1", "core-b")

	outcomeA, err := repository.Save(&tenantA)
	if err != nil {
		t.Fatalf("Save(tenant-a): %v", err)
	}
	if !outcomeA.Stored || !reflect.DeepEqual(outcomeA.Event, tenantA) {
		t.Errorf("tenant-a outcome = %+v, want stored tenantA", outcomeA)
	}
	outcomeB, err := repository.Save(&tenantB)
	if err != nil {
		t.Fatalf("Save(tenant-b): %v", err)
	}
	if !outcomeB.Stored || !reflect.DeepEqual(outcomeB.Event, tenantB) {
		t.Errorf("tenant-b outcome = %+v, want stored tenantB", outcomeB)
	}

	if count, _ := repository.Count(); count != 2 {
		t.Errorf("count = %d, want 2", count)
	}
	if count, _ := repository.CountByTenant("tenant-a"); count != 1 {
		t.Errorf("countByTenant(tenant-a) = %d, want 1", count)
	}
	if count, _ := repository.CountByTenant("tenant-b"); count != 1 {
		t.Errorf("countByTenant(tenant-b) = %d, want 1", count)
	}
	if count, _ := repository.CountByTenant("tenant-c"); count != 0 {
		t.Errorf("countByTenant(tenant-c) = %d, want 0", count)
	}
}

func TestFindByTenantIsIsolatedAndReturnsACopy(t *testing.T) {
	repository := NewInMemoryEventRepository()
	tenantA := repositoryTestEvent("tenant-a", "vendor-1", "core-a")
	tenantB := repositoryTestEvent("tenant-b", "vendor-1", "core-b")
	_, _ = repository.Save(&tenantA)
	_, _ = repository.Save(&tenantB)

	eventsA, err := repository.FindByTenant("tenant-a")
	if err != nil {
		t.Fatalf("FindByTenant(tenant-a): %v", err)
	}
	eventsB, err := repository.FindByTenant("tenant-b")
	if err != nil {
		t.Fatalf("FindByTenant(tenant-b): %v", err)
	}
	eventsC, err := repository.FindByTenant("tenant-c")
	if err != nil {
		t.Fatalf("FindByTenant(tenant-c): %v", err)
	}
	if !reflect.DeepEqual(eventsA, []domain.NormalizedEvent{tenantA}) {
		t.Errorf("tenant-a events = %+v", eventsA)
	}
	if !reflect.DeepEqual(eventsB, []domain.NormalizedEvent{tenantB}) {
		t.Errorf("tenant-b events = %+v", eventsB)
	}
	if len(eventsC) != 0 {
		t.Errorf("tenant-c events = %+v, want empty", eventsC)
	}

	eventsA[0].FlowID = "mutated"
	*eventsA[0].SourceType = "mutated"
	eventsA[0] = repositoryTestEvent("tenant-a", "vendor-1", "replaced")
	count, err := repository.CountByTenant("tenant-a")
	if err != nil {
		t.Fatalf("CountByTenant: %v", err)
	}
	if count != 1 {
		t.Errorf("countByTenant(tenant-a) = %d, want 1", count)
	}
	again, err := repository.FindByTenant("tenant-a")
	if err != nil {
		t.Fatalf("FindByTenant(tenant-a) again: %v", err)
	}
	if len(again) != 1 || again[0].EventID != "core-a" {
		t.Errorf("stored event mutated through returned copy: %+v", again)
	}
}

func TestBlankOrNullTenantSaveIsRejected(t *testing.T) {
	repository := NewInMemoryEventRepository()
	const wantMessage = "tenantId is required for tenant-scoped storage; unscoped events belong in quarantine"
	for _, tenantID := range []string{"  ", ""} {
		event := repositoryTestEvent(tenantID, "vendor-1", "core-x")
		_, err := repository.Save(&event)
		if err == nil || err.Error() != wantMessage {
			t.Errorf("tenantId=%q error = %v, want %q", tenantID, err, wantMessage)
		}
	}
	if count, _ := repository.Count(); count != 0 {
		t.Errorf("count = %d, want 0", count)
	}
}

func TestBlankVendorEventIDRejectedWithContractMessage(t *testing.T) {
	repository := NewInMemoryEventRepository()
	const wantMessage = "vendorEventId is required for dedupe; malformed events belong in quarantine"
	for _, vendorEventID := range []string{" ", ""} {
		event := repositoryTestEvent("tenant-a", vendorEventID, "core-1")
		_, err := repository.Save(&event)
		if err == nil || err.Error() != wantMessage {
			t.Errorf("vendorEventId=%q error = %v, want %q", vendorEventID, err, wantMessage)
		}
	}
}

func TestFindByTenantBlankReturnsEmpty(t *testing.T) {
	repository := NewInMemoryEventRepository()
	event := repositoryTestEvent("tenant-a", "vendor-1", "core-1")
	_, _ = repository.Save(&event)
	for _, tenantID := range []string{"", "   "} {
		events, err := repository.FindByTenant(tenantID)
		if err != nil {
			t.Fatalf("FindByTenant(%q): %v", tenantID, err)
		}
		if len(events) != 0 {
			t.Errorf("FindByTenant(%q) = %+v, want empty", tenantID, events)
		}
		count, err := repository.CountByTenant(tenantID)
		if err != nil {
			t.Fatalf("CountByTenant(%q): %v", tenantID, err)
		}
		if count != 0 {
			t.Errorf("CountByTenant(%q) = %d, want 0", tenantID, count)
		}
	}
}

func TestFindByTenantPreservesInsertionOrder(t *testing.T) {
	repository := NewInMemoryEventRepository()
	first := repositoryTestEvent("tenant-a", "vendor-1", "core-1")
	other := repositoryTestEvent("tenant-b", "vendor-1", "core-b")
	second := repositoryTestEvent("tenant-a", "vendor-2", "core-2")
	for _, event := range []*domain.NormalizedEvent{&first, &other, &second} {
		if _, err := repository.Save(event); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}
	events, err := repository.FindByTenant("tenant-a")
	if err != nil {
		t.Fatalf("FindByTenant: %v", err)
	}
	if !reflect.DeepEqual(events, []domain.NormalizedEvent{first, second}) {
		t.Errorf("tenant-a events = %+v, want [first second]", events)
	}
}

func TestNullAndBlankSourceComponentsAreDistinctKeyParts(t *testing.T) {
	repository := NewInMemoryEventRepository()
	base := repositoryTestEvent("tenant-a", "vendor-1", "core-1")
	withNilSource := base
	withNilSource.SourceType = nil
	withBlankSource := base
	withBlankSource.SourceType = repositoryStrPtr("")
	withSpaceSource := base
	withSpaceSource.SourceType = repositoryStrPtr(" ")

	for i, event := range []*domain.NormalizedEvent{&base, &withNilSource, &withBlankSource, &withSpaceSource} {
		outcome, err := repository.Save(event)
		if err != nil {
			t.Fatalf("Save(case %d): %v", i, err)
		}
		if !outcome.Stored {
			t.Errorf("Save(case %d) stored = false, want distinct key stored", i)
		}
	}
	duplicateNil := withNilSource
	duplicateNil.EventID = "core-2"
	outcome, err := repository.Save(&duplicateNil)
	if err != nil {
		t.Fatalf("Save(duplicate nil): %v", err)
	}
	if outcome.Stored {
		t.Error("second save with nil sourceType stored = true, want duplicate")
	}
	if !reflect.DeepEqual(outcome.Event, withNilSource) {
		t.Errorf("duplicate outcome event = %+v, want first nil-source event %+v", outcome.Event, withNilSource)
	}
	if count, _ := repository.Count(); count != 4 {
		t.Errorf("count = %d, want 4", count)
	}
}

func TestSaveDeepCopiesPointerFields(t *testing.T) {
	repository := NewInMemoryEventRepository()
	event := repositoryTestEvent("tenant-a", "vendor-1", "core-1")
	event.SrcPort = repositoryIntPtr(12345)
	_, err := repository.Save(&event)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	*event.SourceType = "mutated-after-save"
	*event.SrcPort = 9999
	events, err := repository.FindByTenant("tenant-a")
	if err != nil {
		t.Fatalf("FindByTenant: %v", err)
	}
	if len(events) != 1 || *events[0].SourceType != "suricata" || events[0].SrcPort == nil || *events[0].SrcPort != 12345 {
		t.Errorf("stored event changed through caller pointers: %+v", events)
	}
}
