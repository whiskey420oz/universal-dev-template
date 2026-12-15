package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.SaveOutcome;
import java.nio.file.Path;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

class SqliteEventRepositoryTest {

  @TempDir Path dir;

  @Test
  void roundTripMaximalEventPreservesAllFields() {
    Path dbFile = dir.resolve("nested/events.db");
    NormalizedEvent original = maximalEvent();
    try (SqliteEventRepository repository = new SqliteEventRepository(dbFile)) {
      SaveOutcome outcome = repository.save(original);
      Assertions.assertTrue(outcome.stored());
      Assertions.assertEquals(original, outcome.event());
      List<NormalizedEvent> found = repository.findByTenant("tenant-a");
      Assertions.assertEquals(1, found.size());
      Assertions.assertEquals(original, found.get(0));
      Assertions.assertEquals("007", found.get(0).assetRef());
      Assertions.assertEquals(Integer.valueOf(0), found.get(0).srcPort());
      Assertions.assertNull(found.get(0).dstPort());
      Assertions.assertEquals(
          Instant.parse("2026-12-15T00:00:00.123456789Z"), found.get(0).eventTimeObserved());
      Assertions.assertEquals(
          Instant.parse("2026-12-15T00:00:01.987654321Z"), found.get(0).eventTimeIngested());
      Assertions.assertEquals("tcp", found.get(0).protocol());
      Assertions.assertEquals(1, repository.countByTenant("tenant-a"));
      Assertions.assertEquals(1, repository.count());
    }
  }

  @Test
  void duplicateSaveReturnsExistingAndCountsOnce() {
    NormalizedEvent first = event("tenant-a", "vendor-1", "core-1");
    NormalizedEvent duplicate = event("tenant-a", "vendor-1", "core-2", "asset-other");
    try (SqliteEventRepository repository = new SqliteEventRepository(dir.resolve("events.db"))) {
      SaveOutcome firstOutcome = repository.save(first);
      Assertions.assertTrue(firstOutcome.stored());
      Assertions.assertEquals(first, firstOutcome.event());
      SaveOutcome duplicateOutcome = repository.save(duplicate);
      Assertions.assertFalse(duplicateOutcome.stored());
      Assertions.assertEquals(first, duplicateOutcome.event());
      Assertions.assertEquals(List.of(first), repository.findByTenant("tenant-a"));
      Assertions.assertEquals(1, repository.countByTenant("tenant-a"));
      Assertions.assertEquals(1, repository.count());
    }
  }

  @Test
  void tenantIsolationSameVendorIdStoredPerTenantAndBlankTenantFailClosed() {
    NormalizedEvent tenantA = event("tenant-a", "vendor-1", "core-a");
    NormalizedEvent tenantB = event("tenant-b", "vendor-1", "core-b");
    try (SqliteEventRepository repository = new SqliteEventRepository(dir.resolve("events.db"))) {
      Assertions.assertTrue(repository.save(tenantA).stored());
      Assertions.assertTrue(repository.save(tenantB).stored());
      Assertions.assertEquals(List.of(tenantA), repository.findByTenant("tenant-a"));
      Assertions.assertEquals(List.of(tenantB), repository.findByTenant("tenant-b"));
      Assertions.assertEquals(1, repository.countByTenant("tenant-a"));
      Assertions.assertEquals(1, repository.countByTenant("tenant-b"));
      Assertions.assertEquals(2, repository.count());
      Assertions.assertEquals(List.of(), repository.findByTenant(""));
      Assertions.assertEquals(List.of(), repository.findByTenant(" "));
      Assertions.assertEquals(List.of(), repository.findByTenant(null));
      Assertions.assertEquals(0, repository.countByTenant(" "));
      Assertions.assertEquals(0, repository.countByTenant(null));
      IllegalArgumentException blankTenant =
          Assertions.assertThrows(
              IllegalArgumentException.class,
              () -> repository.save(event(" ", "vendor-9", "core-9")));
      Assertions.assertEquals(
          "tenantId is required for tenant-scoped storage; unscoped events belong in quarantine",
          blankTenant.getMessage());
      IllegalArgumentException nullTenant =
          Assertions.assertThrows(
              IllegalArgumentException.class,
              () -> repository.save(event(null, "vendor-9", "core-9")));
      Assertions.assertEquals(
          "tenantId is required for tenant-scoped storage; unscoped events belong in quarantine",
          nullTenant.getMessage());
      Assertions.assertEquals(2, repository.count());
    }
  }

  @Test
  void restartPersistenceReturnsStoredEventAndStillDedupes() {
    Path dbFile = dir.resolve("events.db");
    NormalizedEvent original = event("tenant-a", "vendor-1", "core-1");
    SqliteEventRepository firstRepository = new SqliteEventRepository(dbFile);
    Assertions.assertTrue(firstRepository.save(original).stored());
    firstRepository.close();
    firstRepository.close();
    try (SqliteEventRepository reopened = new SqliteEventRepository(dbFile)) {
      Assertions.assertEquals(List.of(original), reopened.findByTenant("tenant-a"));
      Assertions.assertEquals(1, reopened.count());
      NormalizedEvent duplicate = event("tenant-a", "vendor-1", "core-2");
      SaveOutcome duplicateOutcome = reopened.save(duplicate);
      Assertions.assertFalse(duplicateOutcome.stored());
      Assertions.assertEquals(original, duplicateOutcome.event());
      Assertions.assertEquals(1, reopened.count());
    }
  }

  @Test
  void validationMirrorsInMemoryMessages() {
    try (SqliteEventRepository repository = new SqliteEventRepository(dir.resolve("events.db"))) {
      IllegalArgumentException nullEvent =
          Assertions.assertThrows(IllegalArgumentException.class, () -> repository.save(null));
      Assertions.assertEquals("event must not be null", nullEvent.getMessage());
      IllegalArgumentException blankVendorEventId =
          Assertions.assertThrows(
              IllegalArgumentException.class,
              () -> repository.save(event("tenant-a", " ", "core-1")));
      Assertions.assertEquals(
          "vendorEventId is required for dedupe; malformed events belong in quarantine",
          blankVendorEventId.getMessage());
      Assertions.assertEquals(0, repository.count());
    }
  }

  private static NormalizedEvent maximalEvent() {
    return new NormalizedEvent(
        "0.1",
        "suricata",
        "sensor-max",
        "vendor-max-1",
        Disposition.PREVENTED,
        "core-max-1",
        Instant.parse("2026-12-15T00:00:00.123456789Z"),
        Instant.parse("2026-12-15T00:00:01.987654321Z"),
        "flow-1",
        "007",
        "rule-42",
        "2.3.4",
        "critical-raw",
        "192.0.2.10",
        "198.51.100.20",
        0,
        null,
        "tcp",
        "indicator-1",
        "tenant-a");
  }

  private static NormalizedEvent event(String tenantId, String vendorEventId, String eventId) {
    return event(tenantId, vendorEventId, eventId, null);
  }

  private static NormalizedEvent event(
      String tenantId, String vendorEventId, String eventId, String assetRef) {
    return new NormalizedEvent(
        "0.1",
        "suricata",
        "sensor-1",
        vendorEventId,
        Disposition.DETECTED,
        eventId,
        Instant.EPOCH,
        Instant.EPOCH,
        null,
        assetRef,
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        tenantId);
  }
}
