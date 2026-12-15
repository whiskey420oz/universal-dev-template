package com.freshstartaegis.core;

import com.freshstartaegis.core.application.CorrelationService;
import com.freshstartaegis.core.domain.CorrelationGroup;
import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.NormalizedEvent;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

class CorrelationTest {

  private final CorrelationService service = new CorrelationService();

  @Test
  void sameFlowIdFormsOneGroupOfTwo() {
    NormalizedEvent first = event("vendor-1", "core-1", "flow-1");
    NormalizedEvent second = event("vendor-2", "core-2", "flow-1");

    List<CorrelationGroup> groups = service.correlate(List.of(first, second));

    Assertions.assertEquals(1, groups.size());
    Assertions.assertEquals("flow-1", groups.get(0).key());
    Assertions.assertEquals(List.of(first, second), groups.get(0).events());
  }

  @Test
  void distinctFlowIdsNeverMerge() {
    NormalizedEvent first = event("vendor-1", "core-1", "flow-1");
    NormalizedEvent second = event("vendor-2", "core-2", "flow-2");

    List<CorrelationGroup> groups = service.correlate(List.of(first, second));

    Assertions.assertEquals(2, groups.size());
    Assertions.assertEquals("flow-1", groups.get(0).key());
    Assertions.assertEquals("flow-2", groups.get(1).key());
    Assertions.assertEquals(List.of(first), groups.get(0).events());
    Assertions.assertEquals(List.of(second), groups.get(1).events());
  }

  @Test
  void nullFlowIdsFormSingletonsKeyedByEventId() {
    NormalizedEvent first = event("vendor-1", "core-1", null);
    NormalizedEvent second = event("vendor-2", "core-2", null);

    List<CorrelationGroup> groups = service.correlate(List.of(first, second));

    Assertions.assertEquals(2, groups.size());
    Assertions.assertEquals("core-1", groups.get(0).key());
    Assertions.assertEquals(List.of(first), groups.get(0).events());
    Assertions.assertEquals("core-2", groups.get(1).key());
    Assertions.assertEquals(List.of(second), groups.get(1).events());
  }

  @Test
  void blankFlowIdFormsSingleton() {
    NormalizedEvent only = event("vendor-1", "core-1", "  ");

    List<CorrelationGroup> groups = service.correlate(List.of(only));

    Assertions.assertEquals(1, groups.size());
    Assertions.assertEquals("core-1", groups.get(0).key());
    Assertions.assertEquals(List.of(only), groups.get(0).events());
  }

  @Test
  void groupOrderFollowsFirstAppearance() {
    NormalizedEvent flowFirst = event("vendor-1", "core-1", "flow-1");
    NormalizedEvent singleton = event("vendor-2", "core-2", null);
    NormalizedEvent flowSecond = event("vendor-3", "core-3", "flow-1");
    NormalizedEvent otherFlow = event("vendor-4", "core-4", "flow-2");

    List<CorrelationGroup> groups =
        service.correlate(List.of(flowFirst, singleton, flowSecond, otherFlow));

    Assertions.assertEquals(3, groups.size());
    Assertions.assertEquals("flow-1", groups.get(0).key());
    Assertions.assertEquals(List.of(flowFirst, flowSecond), groups.get(0).events());
    Assertions.assertEquals("core-2", groups.get(1).key());
    Assertions.assertEquals("flow-2", groups.get(2).key());
  }

  @Test
  void emptyListYieldsEmptyResult() {
    Assertions.assertTrue(service.correlate(List.of()).isEmpty());
  }

  private static NormalizedEvent event(String vendorEventId, String eventId, String flowId) {
    return new NormalizedEvent(
        "0.1",
        "suricata",
        "sensor-1",
        vendorEventId,
        Disposition.DETECTED,
        eventId,
        Instant.EPOCH,
        Instant.EPOCH,
        flowId,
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
