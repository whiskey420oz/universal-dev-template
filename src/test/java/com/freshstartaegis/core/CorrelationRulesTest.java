package com.freshstartaegis.core;

import com.freshstartaegis.core.application.CorrelationService;
import com.freshstartaegis.core.domain.CorrelationGroup;
import com.freshstartaegis.core.domain.NormalizedEvent;
import java.time.Duration;
import java.time.Instant;
import java.util.Arrays;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

class CorrelationRulesTest {

  private static final Instant T0 = Instant.parse("2026-12-15T10:00:00Z");
  private static final Duration WINDOW = Duration.ofMinutes(5);

  private final CorrelationService service = new CorrelationService();

  @Test
  void cor2SameTupleDifferentSourcesWithinWindowGroups() {
    NormalizedEvent first =
        event("core-1")
            .sourceType("suricata")
            .sensorId("sensor-1")
            .observed(T0)
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent second =
        event("core-2")
            .sourceType("zeek")
            .sensorId("sensor-2")
            .observed(T0.plus(Duration.ofMinutes(2)))
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();

    List<CorrelationGroup> groups = service.correlate(List.of(first, second), WINDOW);

    Assertions.assertEquals(1, groups.size());
    Assertions.assertEquals("core-1", groups.get(0).key());
    Assertions.assertEquals(List.of(first, second), groups.get(0).events());
  }

  @Test
  void cor2SameTupleSameSourceTypeDifferentSensorWithinWindowGroups() {
    NormalizedEvent first =
        event("core-1")
            .sourceType("suricata")
            .sensorId("sensor-1")
            .observed(T0)
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent second =
        event("core-2")
            .sourceType("suricata")
            .sensorId("sensor-2")
            .observed(T0.plus(Duration.ofMinutes(1)))
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();

    List<CorrelationGroup> groups = service.correlate(List.of(first, second), WINDOW);

    Assertions.assertEquals(1, groups.size());
    Assertions.assertEquals(List.of(first, second), groups.get(0).events());
  }

  @Test
  void cor2SameTupleDifferentSourceTypeSameSensorWithinWindowGroups() {
    NormalizedEvent first =
        event("core-1")
            .sourceType("suricata")
            .sensorId("sensor-1")
            .observed(T0)
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent second =
        event("core-2")
            .sourceType("zeek")
            .sensorId("sensor-1")
            .observed(T0.plus(Duration.ofMinutes(1)))
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();

    List<CorrelationGroup> groups = service.correlate(List.of(first, second), WINDOW);

    Assertions.assertEquals(1, groups.size());
    Assertions.assertEquals(List.of(first, second), groups.get(0).events());
  }

  @Test
  void cor2SameTupleDifferentSourcesOutsideWindowStaySeparate() {
    NormalizedEvent first =
        event("core-1")
            .sourceType("suricata")
            .observed(T0)
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent second =
        event("core-2")
            .sourceType("zeek")
            .sensorId("sensor-2")
            .observed(T0.plus(Duration.ofMinutes(6)))
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();

    List<CorrelationGroup> groups = service.correlate(List.of(first, second), WINDOW);

    Assertions.assertEquals(2, groups.size());
    Assertions.assertEquals(List.of(first), groups.get(0).events());
    Assertions.assertEquals(List.of(second), groups.get(1).events());
  }

  @Test
  void cor2SameSourceSameTupleWithinWindowDoesNotMerge() {
    NormalizedEvent first =
        event("core-1")
            .sourceType("suricata")
            .sensorId("sensor-1")
            .observed(T0)
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent second =
        event("core-2")
            .sourceType("suricata")
            .sensorId("sensor-1")
            .observed(T0.plus(Duration.ofMinutes(1)))
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();

    List<CorrelationGroup> groups = service.correlate(List.of(first, second), WINDOW);

    Assertions.assertEquals(2, groups.size());
    Assertions.assertEquals("core-1", groups.get(0).key());
    Assertions.assertEquals("core-2", groups.get(1).key());
  }

  @Test
  void cor2IncompleteTupleDoesNotMerge() {
    NormalizedEvent first =
        event("core-1")
            .sourceType("suricata")
            .observed(T0)
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent second =
        event("core-2")
            .sourceType("zeek")
            .sensorId("sensor-2")
            .observed(T0)
            .tuple("192.0.2.1", "198.51.100.10", 12345, null, "tcp")
            .build();

    List<CorrelationGroup> groups = service.correlate(List.of(first, second), WINDOW);

    Assertions.assertEquals(2, groups.size());
  }

  @Test
  void cor2DistinctTupleDoesNotMerge() {
    NormalizedEvent first =
        event("core-1")
            .sourceType("suricata")
            .observed(T0)
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent second =
        event("core-2")
            .sourceType("zeek")
            .sensorId("sensor-2")
            .observed(T0)
            .tuple("192.0.2.1", "198.51.100.10", 12345, 8443, "tcp")
            .build();

    List<CorrelationGroup> groups = service.correlate(List.of(first, second), WINDOW);

    Assertions.assertEquals(2, groups.size());
  }

  @Test
  void cor3SameAssetDifferentTuplesWithinWindowGroups() {
    NormalizedEvent first =
        event("core-1")
            .observed(T0)
            .assetRef("asset-1")
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent second =
        event("core-2")
            .observed(T0.plus(Duration.ofMinutes(3)))
            .assetRef("asset-1")
            .tuple("192.0.2.2", "198.51.100.20", 54321, 80, "udp")
            .build();

    List<CorrelationGroup> groups = service.correlate(List.of(first, second), WINDOW);

    Assertions.assertEquals(1, groups.size());
    Assertions.assertEquals(List.of(first, second), groups.get(0).events());
  }

  @Test
  void cor3SameAssetOutsideWindowStaysSeparate() {
    NormalizedEvent first = event("core-1").observed(T0).assetRef("asset-1").build();
    NormalizedEvent second =
        event("core-2").observed(T0.plus(Duration.ofMinutes(6))).assetRef("asset-1").build();

    List<CorrelationGroup> groups = service.correlate(List.of(first, second), WINDOW);

    Assertions.assertEquals(2, groups.size());
  }

  @Test
  void cor4SameIndicatorWithinWindowGroups() {
    NormalizedEvent first =
        event("core-1")
            .observed(T0)
            .indicatorRef("indicator-1")
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent second =
        event("core-2")
            .observed(T0.plus(Duration.ofMinutes(4)))
            .indicatorRef("indicator-1")
            .tuple("192.0.2.2", "198.51.100.20", 54321, 80, "udp")
            .build();

    List<CorrelationGroup> groups = service.correlate(List.of(first, second), WINDOW);

    Assertions.assertEquals(1, groups.size());
    Assertions.assertEquals(List.of(first, second), groups.get(0).events());
  }

  @Test
  void cor4SameIndicatorOutsideWindowStaysSeparate() {
    NormalizedEvent first = event("core-1").observed(T0).indicatorRef("indicator-1").build();
    NormalizedEvent second =
        event("core-2")
            .observed(T0.plus(Duration.ofMinutes(6)))
            .indicatorRef("indicator-1")
            .build();

    List<CorrelationGroup> groups = service.correlate(List.of(first, second), WINDOW);

    Assertions.assertEquals(2, groups.size());
  }

  @Test
  void distinctTuplesAssetsAndIndicatorsStaySeparate() {
    NormalizedEvent first =
        event("core-1")
            .sourceType("suricata")
            .observed(T0)
            .assetRef("asset-1")
            .indicatorRef("indicator-1")
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent second =
        event("core-2")
            .sourceType("zeek")
            .sensorId("sensor-2")
            .observed(T0.plus(Duration.ofMinutes(1)))
            .assetRef("asset-2")
            .indicatorRef("indicator-2")
            .tuple("192.0.2.2", "198.51.100.20", 54321, 80, "udp")
            .build();
    NormalizedEvent third =
        event("core-3")
            .sourceType("wazuh")
            .sensorId("sensor-3")
            .observed(T0.plus(Duration.ofMinutes(2)))
            .assetRef("asset-3")
            .indicatorRef("indicator-3")
            .tuple("203.0.113.5", "203.0.113.9", 1111, 22, "tcp")
            .build();

    List<CorrelationGroup> groups = service.correlate(List.of(first, second, third), WINDOW);

    Assertions.assertEquals(3, groups.size());
    Assertions.assertEquals(List.of(first), groups.get(0).events());
    Assertions.assertEquals(List.of(second), groups.get(1).events());
    Assertions.assertEquals(List.of(third), groups.get(2).events());
  }

  @Test
  void nullHintsNeverMergeEvenWithinWindow() {
    NormalizedEvent first = event("core-1").sourceType("suricata").observed(T0).build();
    NormalizedEvent second =
        event("core-2").sourceType("zeek").sensorId("sensor-2").observed(T0).build();

    List<CorrelationGroup> groups = service.correlate(List.of(first, second), WINDOW);

    Assertions.assertEquals(2, groups.size());
  }

  @Test
  void cor1MergesRegardlessOfWindow() {
    NormalizedEvent first =
        event("core-1")
            .observed(T0)
            .flowId("flow-1")
            .assetRef("asset-1")
            .indicatorRef("indicator-1")
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent second =
        event("core-2")
            .sourceType("zeek")
            .sensorId("sensor-2")
            .observed(T0.plus(Duration.ofDays(1)))
            .flowId("flow-1")
            .assetRef("asset-2")
            .indicatorRef("indicator-2")
            .tuple("192.0.2.2", "198.51.100.20", 54321, 80, "udp")
            .build();

    List<CorrelationGroup> groups = service.correlate(List.of(first, second), WINDOW);

    Assertions.assertEquals(1, groups.size());
    Assertions.assertEquals("flow-1", groups.get(0).key());
    Assertions.assertEquals(List.of(first, second), groups.get(0).events());
  }

  @Test
  void transitiveMergesViaDifferentRulesFormOneGroup() {
    NormalizedEvent first =
        event("core-1")
            .sourceType("suricata")
            .sensorId("sensor-1")
            .observed(T0)
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent second =
        event("core-2")
            .sourceType("zeek")
            .sensorId("sensor-2")
            .observed(T0.plus(Duration.ofMinutes(2)))
            .assetRef("asset-1")
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent third =
        event("core-3")
            .sourceType("suricata")
            .sensorId("sensor-1")
            .observed(T0.plus(Duration.ofMinutes(4)))
            .assetRef("asset-1")
            .tuple("192.0.2.2", "198.51.100.20", 54321, 80, "udp")
            .build();

    List<CorrelationGroup> groups = service.correlate(List.of(first, second, third), WINDOW);

    Assertions.assertEquals(1, groups.size());
    Assertions.assertEquals(List.of(first, second, third), groups.get(0).events());
  }

  @Test
  void groupOrderFollowsFirstAppearanceForCor2Group() {
    NormalizedEvent unrelated = event("core-0").observed(T0).build();
    NormalizedEvent first =
        event("core-1")
            .sourceType("suricata")
            .observed(T0)
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent second =
        event("core-2")
            .sourceType("zeek")
            .sensorId("sensor-2")
            .observed(T0.plus(Duration.ofMinutes(1)))
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();

    List<CorrelationGroup> groups = service.correlate(List.of(unrelated, first, second), WINDOW);

    Assertions.assertEquals(2, groups.size());
    Assertions.assertEquals("core-0", groups.get(0).key());
    Assertions.assertEquals(List.of(unrelated), groups.get(0).events());
    Assertions.assertEquals("core-1", groups.get(1).key());
    Assertions.assertEquals(List.of(first, second), groups.get(1).events());
  }

  @Test
  void nullWindowIsTreatedAsZero() {
    NormalizedEvent first =
        event("core-1")
            .sourceType("suricata")
            .observed(T0)
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent sameInstant =
        event("core-2")
            .sourceType("zeek")
            .sensorId("sensor-2")
            .observed(T0)
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent oneMinuteLater =
        event("core-3")
            .sourceType("zeek")
            .sensorId("sensor-2")
            .observed(T0.plus(Duration.ofMinutes(1)))
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();

    Assertions.assertEquals(1, service.correlate(List.of(first, sameInstant), null).size());
    Assertions.assertEquals(2, service.correlate(List.of(first, oneMinuteLater), null).size());
  }

  @Test
  void nullAndEmptyInputWithWindowYieldEmptyAndNullEventsAreSkipped() {
    NormalizedEvent first =
        event("core-1")
            .sourceType("suricata")
            .observed(T0)
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();
    NormalizedEvent second =
        event("core-2")
            .sourceType("zeek")
            .sensorId("sensor-2")
            .observed(T0.plus(Duration.ofMinutes(1)))
            .tuple("192.0.2.1", "198.51.100.10", 12345, 443, "tcp")
            .build();

    Assertions.assertTrue(service.correlate(null, WINDOW).isEmpty());
    Assertions.assertTrue(service.correlate(List.of(), WINDOW).isEmpty());
    List<CorrelationGroup> groups = service.correlate(Arrays.asList(first, null, second), WINDOW);
    Assertions.assertEquals(1, groups.size());
    Assertions.assertEquals(List.of(first, second), groups.get(0).events());
  }

  private static NormalizedEventFactory.Builder event(String eventId) {
    return NormalizedEventFactory.builder(eventId);
  }
}
