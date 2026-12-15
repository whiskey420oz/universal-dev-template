package com.freshstartaegis.core;

import com.freshstartaegis.core.application.PromotionService;
import com.freshstartaegis.core.domain.CorrelationGroup;
import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.PromotionResult;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

class PromotionTest {

  private final PromotionService service = new PromotionService();

  @Test
  void corroboratedPreventedPromotesToIncident() {
    NormalizedEvent prevented =
        event("core-1").sourceType("suricata").disposition(Disposition.PREVENTED).build();
    NormalizedEvent detected =
        event("core-2")
            .sourceType("zeek")
            .sensorId("sensor-2")
            .disposition(Disposition.DETECTED)
            .build();

    PromotionResult result =
        service.promote(new CorrelationGroup("flow-1", List.of(prevented, detected)));

    Assertions.assertEquals("flow-1", result.groupKey());
    Assertions.assertEquals(Disposition.INCIDENT, result.disposition());
    Assertions.assertEquals(List.of("CORROBORATED_PREVENTED"), result.reasons());
  }

  @Test
  void corroboratedIndicatorDetectionPromotesToIncident() {
    NormalizedEvent detectedWithIndicator =
        event("core-1")
            .sourceType("suricata")
            .disposition(Disposition.DETECTED)
            .indicatorRef("indicator-1")
            .build();
    NormalizedEvent allowed =
        event("core-2")
            .sourceType("zeek")
            .sensorId("sensor-2")
            .disposition(Disposition.ALLOWED)
            .build();

    PromotionResult result =
        service.promote(new CorrelationGroup("flow-1", List.of(detectedWithIndicator, allowed)));

    Assertions.assertEquals(Disposition.INCIDENT, result.disposition());
    Assertions.assertEquals(List.of("CORROBORATED_INDICATOR_DETECTION"), result.reasons());
  }

  @Test
  void corroboratedPreventedTakesPrecedenceOverIndicatorDetection() {
    NormalizedEvent prevented =
        event("core-1").sourceType("suricata").disposition(Disposition.PREVENTED).build();
    NormalizedEvent detectedWithIndicator =
        event("core-2")
            .sourceType("zeek")
            .sensorId("sensor-2")
            .disposition(Disposition.DETECTED)
            .indicatorRef("indicator-1")
            .build();

    PromotionResult result =
        service.promote(new CorrelationGroup("flow-1", List.of(prevented, detectedWithIndicator)));

    Assertions.assertEquals(Disposition.INCIDENT, result.disposition());
    Assertions.assertEquals(List.of("CORROBORATED_PREVENTED"), result.reasons());
  }

  @Test
  void singleSourcePreventedStaysPreventedWithoutPromotionReason() {
    NormalizedEvent prevented =
        event("core-1").sourceType("suricata").disposition(Disposition.PREVENTED).build();
    NormalizedEvent detected =
        event("core-2")
            .sourceType("suricata")
            .sensorId("sensor-2")
            .disposition(Disposition.DETECTED)
            .build();

    PromotionResult result =
        service.promote(new CorrelationGroup("flow-1", List.of(prevented, detected)));

    Assertions.assertEquals(Disposition.PREVENTED, result.disposition());
    Assertions.assertEquals(List.of("HIGHEST_SOURCE_DISPOSITION"), result.reasons());
  }

  @Test
  void allowedOnlyStaysAllowed() {
    NormalizedEvent first =
        event("core-1").sourceType("suricata").disposition(Disposition.ALLOWED).build();
    NormalizedEvent second =
        event("core-2")
            .sourceType("zeek")
            .sensorId("sensor-2")
            .disposition(Disposition.ALLOWED)
            .build();

    PromotionResult result =
        service.promote(new CorrelationGroup("flow-1", List.of(first, second)));

    Assertions.assertEquals(Disposition.ALLOWED, result.disposition());
    Assertions.assertEquals(List.of("HIGHEST_SOURCE_DISPOSITION"), result.reasons());
  }

  @Test
  void detectedWithIndicatorFromSingleSourceStaysDetected() {
    NormalizedEvent first =
        event("core-1")
            .sourceType("suricata")
            .disposition(Disposition.DETECTED)
            .indicatorRef("indicator-1")
            .build();
    NormalizedEvent second =
        event("core-2")
            .sourceType("suricata")
            .sensorId("sensor-2")
            .disposition(Disposition.DETECTED)
            .indicatorRef("indicator-1")
            .build();

    PromotionResult result =
        service.promote(new CorrelationGroup("flow-1", List.of(first, second)));

    Assertions.assertEquals(Disposition.DETECTED, result.disposition());
    Assertions.assertEquals(List.of("HIGHEST_SOURCE_DISPOSITION"), result.reasons());
  }

  @Test
  void highestPrecedenceWinsWithoutCorroboration() {
    NormalizedEvent incident =
        event("core-1").sourceType("suricata").disposition(Disposition.INCIDENT).build();
    NormalizedEvent detected =
        event("core-2").sourceType("suricata").disposition(Disposition.DETECTED).build();

    PromotionResult result =
        service.promote(new CorrelationGroup("flow-1", List.of(detected, incident)));

    Assertions.assertEquals(Disposition.INCIDENT, result.disposition());
    Assertions.assertEquals(List.of("HIGHEST_SOURCE_DISPOSITION"), result.reasons());
  }

  @Test
  void unresolvedOutranksAllowed() {
    NormalizedEvent allowed =
        event("core-1").sourceType("suricata").disposition(Disposition.ALLOWED).build();
    NormalizedEvent unresolved =
        event("core-2").sourceType("suricata").disposition(Disposition.UNRESOLVED).build();

    PromotionResult result =
        service.promote(new CorrelationGroup("flow-1", List.of(allowed, unresolved)));

    Assertions.assertEquals(Disposition.UNRESOLVED, result.disposition());
    Assertions.assertEquals(List.of("HIGHEST_SOURCE_DISPOSITION"), result.reasons());
  }

  @Test
  void nullSourceTypeDoesNotCountTowardsCorroboration() {
    NormalizedEvent prevented =
        event("core-1").sourceType(null).disposition(Disposition.PREVENTED).build();
    NormalizedEvent detected =
        event("core-2").sourceType("suricata").disposition(Disposition.DETECTED).build();

    PromotionResult result =
        service.promote(new CorrelationGroup("flow-1", List.of(prevented, detected)));

    Assertions.assertEquals(Disposition.PREVENTED, result.disposition());
    Assertions.assertEquals(List.of("HIGHEST_SOURCE_DISPOSITION"), result.reasons());
  }

  @Test
  void emptyGroupIsUnresolved() {
    PromotionResult result = service.promote(new CorrelationGroup("empty", List.of()));

    Assertions.assertEquals("empty", result.groupKey());
    Assertions.assertEquals(Disposition.UNRESOLVED, result.disposition());
    Assertions.assertEquals(List.of("EMPTY_GROUP"), result.reasons());
  }

  @Test
  void nullGroupThrows() {
    IllegalArgumentException exception =
        Assertions.assertThrows(IllegalArgumentException.class, () -> service.promote(null));

    Assertions.assertEquals("group must not be null", exception.getMessage());
  }

  private static NormalizedEventFactory.Builder event(String eventId) {
    return NormalizedEventFactory.builder(eventId);
  }
}
