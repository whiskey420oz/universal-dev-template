package com.freshstartaegis.core;

import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.SaveOutcome;
import com.freshstartaegis.core.infrastructure.stubs.FakeThreatIntelPort;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryEventRepository;
import com.freshstartaegis.core.infrastructure.stubs.StubIdentityPort;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

class StubAdaptersTest {

  @Test
  void duplicateSaveReturnsExistingAndCountsOnce() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    NormalizedEvent first = event("vendor-1", "core-1");
    NormalizedEvent duplicate = event("vendor-1", "core-2");
    SaveOutcome firstOutcome = repository.save(first);
    Assertions.assertEquals(first, firstOutcome.event());
    Assertions.assertTrue(firstOutcome.stored());
    SaveOutcome duplicateOutcome = repository.save(duplicate);
    Assertions.assertEquals(first, duplicateOutcome.event());
    Assertions.assertFalse(duplicateOutcome.stored());
    Assertions.assertEquals(1, repository.count());
  }

  @Test
  void saveOutcomeReportsFirstWinsForDuplicateKey() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    NormalizedEvent first = event("vendor-1", "core-1");
    NormalizedEvent duplicate = event("vendor-1", "core-2");
    Assertions.assertTrue(repository.save(first).stored());
    SaveOutcome duplicateOutcome = repository.save(duplicate);
    Assertions.assertFalse(duplicateOutcome.stored());
    Assertions.assertEquals(first, duplicateOutcome.event());
    Assertions.assertEquals(List.of(first), repository.findByTenant("tenant-a"));
    Assertions.assertEquals(1, repository.count());
  }

  @Test
  void nullVendorEventIdIsRejected() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> repository.save(event(null, "core-1")));
    Assertions.assertEquals(0, repository.count());
  }

  @Test
  void stubIdentityAlwaysDenies() {
    StubIdentityPort identityPort = new StubIdentityPort();
    Assertions.assertFalse(identityPort.authenticate("operator", "credential-ref"));
    Assertions.assertFalse(identityPort.authorize("operator", "policy:deploy"));
  }

  @Test
  void fakeThreatIntelReturnsScriptedIndicatorsAndStalenessFlag() {
    FakeThreatIntelPort port =
        new FakeThreatIntelPort(List.of("indicator-1", "indicator-2"), "stale");
    Assertions.assertEquals(List.of("indicator-1", "indicator-2"), port.fetchIndicatorIds());
    Assertions.assertEquals("stale", port.stalenessFlag());
  }

  private static NormalizedEvent event(String vendorEventId, String eventId) {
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
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        "tenant-a");
  }
}
