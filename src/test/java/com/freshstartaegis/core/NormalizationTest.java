package com.freshstartaegis.core;

import com.freshstartaegis.core.application.NormalizationService;
import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.QuarantineException;
import com.freshstartaegis.core.domain.SaveOutcome;
import com.freshstartaegis.core.domain.VendorEvent;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryEventRepository;
import java.time.Instant;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

class NormalizationTest {

  private static final Instant OBSERVED = Instant.parse("2026-12-15T00:00:00Z");

  private final NormalizationService service = new NormalizationService();

  @Test
  void allowedVerdictsMapToAllowed() {
    for (String verdict : new String[] {"allow", "allowed", "pass"}) {
      Assertions.assertEquals(
          Disposition.ALLOWED,
          service.normalize(vendorEvent(verdict)).disposition(),
          "verdict=" + verdict);
    }
  }

  @Test
  void detectedVerdictsMapToDetected() {
    for (String verdict : new String[] {"alert", "detected", "detect"}) {
      Assertions.assertEquals(
          Disposition.DETECTED,
          service.normalize(vendorEvent(verdict)).disposition(),
          "verdict=" + verdict);
    }
  }

  @Test
  void preventedVerdictsMapToPrevented() {
    for (String verdict : new String[] {"drop", "prevented", "silent-drop", "block"}) {
      Assertions.assertEquals(
          Disposition.PREVENTED,
          service.normalize(vendorEvent(verdict)).disposition(),
          "verdict=" + verdict);
    }
  }

  @Test
  void incidentVerdictMapsToIncident() {
    Assertions.assertEquals(
        Disposition.INCIDENT, service.normalize(vendorEvent("incident")).disposition());
  }

  @Test
  void unknownAndNullVerdictsMapToUnresolvedNeverAllowed() {
    Assertions.assertEquals(
        Disposition.UNRESOLVED, service.normalize(vendorEvent("something-unknown")).disposition());
    Assertions.assertEquals(
        Disposition.UNRESOLVED, service.normalize(vendorEvent(null)).disposition());
    Assertions.assertEquals(
        Disposition.UNRESOLVED, service.normalize(vendorEvent("")).disposition());
  }

  @Test
  void verdictMatchingTrimsAndIgnoresCase() {
    Assertions.assertEquals(
        Disposition.DETECTED, service.normalize(vendorEvent("  Alert ")).disposition());
    Assertions.assertEquals(
        Disposition.PREVENTED, service.normalize(vendorEvent("DROP")).disposition());
  }

  @Test
  void blankVendorEventIdIsQuarantined() {
    Assertions.assertThrows(
        QuarantineException.class, () -> service.normalize(vendorEventWithVendorId("  ")));
    Assertions.assertThrows(
        QuarantineException.class, () -> service.normalize(vendorEventWithVendorId(null)));
  }

  @Test
  void blankSourceOrSensorAndMissingObservedAtAreQuarantined() {
    Assertions.assertThrows(
        QuarantineException.class,
        () -> service.normalize(vendor("", "sensor-1", "vendor-1", OBSERVED)));
    Assertions.assertThrows(
        QuarantineException.class,
        () -> service.normalize(vendor("suricata", null, "vendor-1", OBSERVED)));
    Assertions.assertThrows(
        QuarantineException.class,
        () -> service.normalize(vendor("suricata", "sensor-1", "vendor-1", null)));
  }

  @Test
  void eventIdIsDeterministicForSameInput() {
    NormalizedEvent first = service.normalize(vendorEvent("drop"));
    NormalizedEvent second = service.normalize(vendorEvent("drop"));
    Assertions.assertNotNull(first.eventId());
    Assertions.assertEquals(first.eventId(), second.eventId());
    Assertions.assertEquals(first, second);
  }

  @Test
  void fieldsArePreservedAndSchemaAndTimesAreSet() {
    NormalizedEvent normalized = service.normalize(vendorEvent("drop"));
    Assertions.assertEquals("0.1", normalized.schemaVersion());
    Assertions.assertEquals("suricata", normalized.sourceType());
    Assertions.assertEquals("sensor-1", normalized.sensorId());
    Assertions.assertEquals("vendor-1", normalized.vendorEventId());
    Assertions.assertEquals(OBSERVED, normalized.eventTimeObserved());
    Assertions.assertEquals(OBSERVED, normalized.eventTimeIngested());
    Assertions.assertEquals("flow-1", normalized.flowId());
    Assertions.assertEquals("asset-1", normalized.assetRef());
    Assertions.assertEquals("rule-1", normalized.ruleId());
    Assertions.assertEquals("1.0", normalized.ruleVersion());
    Assertions.assertEquals("high", normalized.vendorSeverityRaw());
    Assertions.assertEquals("tenant-a", normalized.tenantId());
  }

  @Test
  void redeliveryIsDedupedByRepository() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    NormalizedEvent first = service.normalize(vendorEvent("drop"));
    NormalizedEvent redelivered = service.normalize(vendorEvent("drop"));
    SaveOutcome firstOutcome = repository.save(first);
    Assertions.assertEquals(first, firstOutcome.event());
    Assertions.assertTrue(firstOutcome.stored());
    SaveOutcome redeliveredOutcome = repository.save(redelivered);
    Assertions.assertEquals(first, redeliveredOutcome.event());
    Assertions.assertFalse(redeliveredOutcome.stored());
    Assertions.assertEquals(1, repository.count());
  }

  private static VendorEvent vendorEvent(String verdictAction) {
    return new VendorEvent(
        "suricata",
        "sensor-1",
        "vendor-1",
        OBSERVED,
        verdictAction,
        "flow-1",
        "asset-1",
        "rule-1",
        "1.0",
        "high",
        null,
        null,
        null,
        null,
        null,
        null,
        "tenant-a");
  }

  private static VendorEvent vendorEventWithVendorId(String vendorEventId) {
    return vendor("suricata", "sensor-1", vendorEventId, OBSERVED);
  }

  private static VendorEvent vendor(
      String sourceType, String sensorId, String vendorEventId, Instant observedAt) {
    return new VendorEvent(
        sourceType,
        sensorId,
        vendorEventId,
        observedAt,
        "drop",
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
