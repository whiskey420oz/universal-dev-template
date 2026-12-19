package persistence

import (
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"aegis-core/internal/domain"
)

func sqliteStrPtr(value string) *string { return &value }

func sqliteIntPtr(value int) *int { return &value }

func openTestSQLiteEventRepository(t *testing.T, dbFile string) *SQLiteEventRepository {
	t.Helper()
	repository, err := NewSQLiteEventRepository(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteEventRepository(%q): %v", dbFile, err)
	}
	t.Cleanup(func() {
		if err := repository.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return repository
}

func maximalSQLiteEvent() domain.NormalizedEvent {
	return domain.NormalizedEvent{
		SchemaVersion:     "0.1",
		SourceType:        sqliteStrPtr("suricata"),
		SensorID:          sqliteStrPtr("sensor-max"),
		VendorEventID:     "vendor-max-1",
		Disposition:       domain.DispositionPrevented,
		EventID:           "core-max-1",
		EventTimeObserved: time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC),
		EventTimeIngested: time.Date(2026, 12, 15, 0, 0, 1, 987654321, time.UTC),
		FlowID:            "flow-1",
		AssetRef:          "007",
		RuleID:            "rule-42",
		RuleVersion:       "2.3.4",
		VendorSeverityRaw: "critical-raw",
		SrcIP:             "192.0.2.10",
		DstIP:             "198.51.100.20",
		SrcPort:           sqliteIntPtr(0),
		DstPort:           nil,
		Protocol:          "tcp",
		IndicatorRef:      "indicator-1",
		TenantID:          "tenant-a",
	}
}

func sqliteTestEvent(tenantID, vendorEventID, eventID, assetRef string) domain.NormalizedEvent {
	return domain.NormalizedEvent{
		SchemaVersion:     "0.1",
		SourceType:        sqliteStrPtr("suricata"),
		SensorID:          sqliteStrPtr("sensor-1"),
		VendorEventID:     vendorEventID,
		Disposition:       domain.DispositionDetected,
		EventID:           eventID,
		EventTimeObserved: time.Unix(0, 0).UTC(),
		EventTimeIngested: time.Unix(0, 0).UTC(),
		FlowID:            "",
		AssetRef:          assetRef,
		TenantID:          tenantID,
	}
}

// Ported from Java SqliteEventRepositoryTest.

func TestRoundTripMaximalEventPreservesAllFields(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "nested", "events.db")
	original := maximalSQLiteEvent()
	repository := openTestSQLiteEventRepository(t, dbFile)

	outcome, err := repository.Save(&original)
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if !outcome.Stored || !reflect.DeepEqual(outcome.Event, original) {
		t.Fatalf("outcome = %+v, want stored original", outcome)
	}
	found, err := repository.FindByTenant("tenant-a")
	if err != nil {
		t.Fatalf("FindByTenant: %v", err)
	}
	if len(found) != 1 {
		t.Fatalf("found %d events, want 1", len(found))
	}
	if !reflect.DeepEqual(found[0], original) {
		t.Errorf("round-tripped event = %+v, want %+v", found[0], original)
	}
	if found[0].AssetRef != "007" {
		t.Errorf("assetRef = %q, want 007", found[0].AssetRef)
	}
	if found[0].SrcPort == nil || *found[0].SrcPort != 0 {
		t.Errorf("srcPort = %v, want pointer to 0", found[0].SrcPort)
	}
	if found[0].DstPort != nil {
		t.Errorf("dstPort = %v, want nil", *found[0].DstPort)
	}
	wantObserved := time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC)
	if !found[0].EventTimeObserved.Equal(wantObserved) {
		t.Errorf("observed = %v, want %v", found[0].EventTimeObserved, wantObserved)
	}
	wantIngested := time.Date(2026, 12, 15, 0, 0, 1, 987654321, time.UTC)
	if !found[0].EventTimeIngested.Equal(wantIngested) {
		t.Errorf("ingested = %v, want %v", found[0].EventTimeIngested, wantIngested)
	}
	if found[0].Protocol != "tcp" {
		t.Errorf("protocol = %q, want tcp", found[0].Protocol)
	}
	countByTenant, err := repository.CountByTenant("tenant-a")
	if err != nil {
		t.Fatalf("CountByTenant: %v", err)
	}
	if countByTenant != 1 {
		t.Errorf("countByTenant = %d, want 1", countByTenant)
	}
	count, err := repository.Count()
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	if count != 1 {
		t.Errorf("count = %d, want 1", count)
	}
}

func TestDuplicateSaveReturnsExistingAndCountsOnce(t *testing.T) {
	first := sqliteTestEvent("tenant-a", "vendor-1", "core-1", "")
	duplicate := sqliteTestEvent("tenant-a", "vendor-1", "core-2", "asset-other")
	repository := openTestSQLiteEventRepository(t, filepath.Join(t.TempDir(), "events.db"))

	firstOutcome, err := repository.Save(&first)
	if err != nil {
		t.Fatalf("Save(first): %v", err)
	}
	if !firstOutcome.Stored || !reflect.DeepEqual(firstOutcome.Event, first) {
		t.Fatalf("first outcome = %+v, want stored first", firstOutcome)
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
	found, err := repository.FindByTenant("tenant-a")
	if err != nil {
		t.Fatalf("FindByTenant: %v", err)
	}
	if !reflect.DeepEqual(found, []domain.NormalizedEvent{first}) {
		t.Errorf("findByTenant = %+v, want [first]", found)
	}
	if count, _ := repository.CountByTenant("tenant-a"); count != 1 {
		t.Errorf("countByTenant = %d, want 1", count)
	}
	if count, _ := repository.Count(); count != 1 {
		t.Errorf("count = %d, want 1", count)
	}
}

func TestTenantIsolationSameVendorIDStoredPerTenantAndBlankTenantFailClosed(t *testing.T) {
	tenantA := sqliteTestEvent("tenant-a", "vendor-1", "core-a", "")
	tenantB := sqliteTestEvent("tenant-b", "vendor-1", "core-b", "")
	repository := openTestSQLiteEventRepository(t, filepath.Join(t.TempDir(), "events.db"))

	outcomeA, err := repository.Save(&tenantA)
	if err != nil || !outcomeA.Stored {
		t.Fatalf("Save(tenantA) = %+v, %v; want stored", outcomeA, err)
	}
	outcomeB, err := repository.Save(&tenantB)
	if err != nil || !outcomeB.Stored {
		t.Fatalf("Save(tenantB) = %+v, %v; want stored", outcomeB, err)
	}
	foundA, err := repository.FindByTenant("tenant-a")
	if err != nil {
		t.Fatalf("FindByTenant(tenant-a): %v", err)
	}
	if !reflect.DeepEqual(foundA, []domain.NormalizedEvent{tenantA}) {
		t.Errorf("tenant-a events = %+v", foundA)
	}
	foundB, err := repository.FindByTenant("tenant-b")
	if err != nil {
		t.Fatalf("FindByTenant(tenant-b): %v", err)
	}
	if !reflect.DeepEqual(foundB, []domain.NormalizedEvent{tenantB}) {
		t.Errorf("tenant-b events = %+v", foundB)
	}
	if count, _ := repository.CountByTenant("tenant-a"); count != 1 {
		t.Errorf("countByTenant(tenant-a) = %d, want 1", count)
	}
	if count, _ := repository.CountByTenant("tenant-b"); count != 1 {
		t.Errorf("countByTenant(tenant-b) = %d, want 1", count)
	}
	if count, _ := repository.Count(); count != 2 {
		t.Errorf("count = %d, want 2", count)
	}

	for _, tenantID := range []string{"", " "} {
		found, err := repository.FindByTenant(tenantID)
		if err != nil {
			t.Fatalf("FindByTenant(%q): %v", tenantID, err)
		}
		if len(found) != 0 {
			t.Errorf("FindByTenant(%q) = %+v, want empty", tenantID, found)
		}
		count, err := repository.CountByTenant(tenantID)
		if err != nil {
			t.Fatalf("CountByTenant(%q): %v", tenantID, err)
		}
		if count != 0 {
			t.Errorf("CountByTenant(%q) = %d, want 0", tenantID, count)
		}
	}

	const tenantMessage = "tenantId is required for tenant-scoped storage; unscoped events belong in quarantine"
	for _, tenantID := range []string{" ", ""} {
		event := sqliteTestEvent(tenantID, "vendor-9", "core-9", "")
		_, err := repository.Save(&event)
		if err == nil || err.Error() != tenantMessage {
			t.Errorf("Save(tenantId=%q) error = %v, want %q", tenantID, err, tenantMessage)
		}
	}
	if count, _ := repository.Count(); count != 2 {
		t.Errorf("count after rejected saves = %d, want 2", count)
	}
}

func TestRestartPersistenceReturnsStoredEventAndStillDedupes(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "events.db")
	original := sqliteTestEvent("tenant-a", "vendor-1", "core-1", "")

	firstRepository, err := NewSQLiteEventRepository(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteEventRepository: %v", err)
	}
	outcome, err := firstRepository.Save(&original)
	if err != nil || !outcome.Stored {
		t.Fatalf("Save(original) = %+v, %v; want stored", outcome, err)
	}
	if err := firstRepository.Close(); err != nil {
		t.Fatalf("Close(first): %v", err)
	}
	if err := firstRepository.Close(); err != nil {
		t.Fatalf("Close(first) second call: %v", err)
	}

	reopened := openTestSQLiteEventRepository(t, dbFile)
	found, err := reopened.FindByTenant("tenant-a")
	if err != nil {
		t.Fatalf("FindByTenant(reopened): %v", err)
	}
	if !reflect.DeepEqual(found, []domain.NormalizedEvent{original}) {
		t.Errorf("reopened events = %+v, want [original]", found)
	}
	if count, _ := reopened.Count(); count != 1 {
		t.Errorf("reopened count = %d, want 1", count)
	}
	duplicate := sqliteTestEvent("tenant-a", "vendor-1", "core-2", "")
	duplicateOutcome, err := reopened.Save(&duplicate)
	if err != nil {
		t.Fatalf("Save(duplicate): %v", err)
	}
	if duplicateOutcome.Stored {
		t.Error("duplicate after restart stored = true, want false")
	}
	if !reflect.DeepEqual(duplicateOutcome.Event, original) {
		t.Errorf("duplicate after restart event = %+v, want original", duplicateOutcome.Event)
	}
	if count, _ := reopened.Count(); count != 1 {
		t.Errorf("count after duplicate = %d, want 1", count)
	}
}

func TestValidationMirrorsInMemoryMessages(t *testing.T) {
	repository := openTestSQLiteEventRepository(t, filepath.Join(t.TempDir(), "events.db"))

	if _, err := repository.Save(nil); err == nil || err.Error() != "event must not be null" {
		t.Errorf("Save(nil) error = %v, want event must not be null", err)
	}
	const vendorIDMessage = "vendorEventId is required for dedupe; malformed events belong in quarantine"
	for _, vendorEventID := range []string{" ", ""} {
		event := sqliteTestEvent("tenant-a", vendorEventID, "core-1", "")
		_, err := repository.Save(&event)
		if err == nil || err.Error() != vendorIDMessage {
			t.Errorf("Save(vendorEventId=%q) error = %v, want %q", vendorEventID, err, vendorIDMessage)
		}
	}
	if count, _ := repository.Count(); count != 0 {
		t.Errorf("count = %d, want 0", count)
	}
}

func TestNullSourceTypeAndSensorIDStillDedupeFirstWins(t *testing.T) {
	first := sqliteTestEvent("tenant-a", "vendor-null-1", "core-1", "")
	first.SourceType = nil
	first.SensorID = nil
	duplicate := sqliteTestEvent("tenant-a", "vendor-null-1", "core-2", "asset-other")
	duplicate.SourceType = nil
	duplicate.SensorID = nil
	repository := openTestSQLiteEventRepository(t, filepath.Join(t.TempDir(), "events.db"))

	firstOutcome, err := repository.Save(&first)
	if err != nil || !firstOutcome.Stored {
		t.Fatalf("Save(first) = %+v, %v; want stored", firstOutcome, err)
	}
	duplicateOutcome, err := repository.Save(&duplicate)
	if err != nil {
		t.Fatalf("Save(duplicate): %v", err)
	}
	if duplicateOutcome.Stored {
		t.Error("duplicate with nil sourceType/sensorId stored = true, want false")
	}
	if !reflect.DeepEqual(duplicateOutcome.Event, first) {
		t.Errorf("duplicate event = %+v, want first %+v", duplicateOutcome.Event, first)
	}
	found, err := repository.FindByTenant("tenant-a")
	if err != nil {
		t.Fatalf("FindByTenant: %v", err)
	}
	if len(found) != 1 {
		t.Fatalf("found %d events, want 1", len(found))
	}
	if found[0].SourceType != nil || found[0].SensorID != nil {
		t.Errorf("nil sourceType/sensorId did not round-trip: %+v", found[0])
	}
}

func TestConstructorRejectsEmptyDBFile(t *testing.T) {
	if _, err := NewSQLiteEventRepository(""); err == nil || err.Error() != "dbFile must not be null" {
		t.Fatalf("NewSQLiteEventRepository(\"\") error = %v, want dbFile must not be null", err)
	}
}

func TestClosedRepositoryReturnsErrors(t *testing.T) {
	repository, err := NewSQLiteEventRepository(filepath.Join(t.TempDir(), "events.db"))
	if err != nil {
		t.Fatalf("NewSQLiteEventRepository: %v", err)
	}
	if err := repository.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	event := sqliteTestEvent("tenant-a", "vendor-1", "core-1", "")
	if _, err := repository.Save(&event); err == nil {
		t.Error("Save after close succeeded, want error")
	}
	if _, err := repository.FindByTenant("tenant-a"); err == nil {
		t.Error("FindByTenant after close succeeded, want error")
	}
	if _, err := repository.CountByTenant("tenant-a"); err == nil {
		t.Error("CountByTenant after close succeeded, want error")
	}
	if _, err := repository.Count(); err == nil {
		t.Error("Count after close succeeded, want error")
	}
}

func TestConcurrentDuplicateSavesStoreExactlyOnce(t *testing.T) {
	repository := openTestSQLiteEventRepository(t, filepath.Join(t.TempDir(), "events.db"))
	const workers = 8
	event := sqliteTestEvent("tenant-a", "vendor-concurrent", "core-1", "")

	outcomes := make([]domain.SaveOutcome, workers)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(index int) {
			defer wg.Done()
			outcomes[index], errs[index] = repository.Save(&event)
		}(i)
	}
	wg.Wait()

	storedCount := 0
	for i := 0; i < workers; i++ {
		if errs[i] != nil {
			t.Errorf("worker %d Save error: %v", i, errs[i])
		}
		if outcomes[i].Stored {
			storedCount++
		}
	}
	if storedCount != 1 {
		t.Errorf("stored count = %d, want exactly 1", storedCount)
	}
	if count, err := repository.Count(); err != nil || count != 1 {
		t.Errorf("count = %d, %v; want 1, nil", count, err)
	}
}
