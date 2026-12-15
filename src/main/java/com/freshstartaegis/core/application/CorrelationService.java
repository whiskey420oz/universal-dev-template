package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.CorrelationGroup;
import com.freshstartaegis.core.domain.NormalizedEvent;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Deterministic, replayable correlation over normalized events (RL04 section 3).
 *
 * <p>Rule C1 (same flow): events sharing a non-blank {@code flowId} form one group keyed by that
 * flowId, constituents retained in input order. Events without a usable flowId each form a
 * singleton group keyed by their {@code eventId}. Distinct flowIds never merge, and group order
 * follows first appearance in the input. A null or empty input yields an empty result.
 */
public final class CorrelationService {

  public List<CorrelationGroup> correlate(List<NormalizedEvent> events) {
    if (events == null || events.isEmpty()) {
      return List.of();
    }
    List<String> keys = new ArrayList<>();
    List<List<NormalizedEvent>> groupedEvents = new ArrayList<>();
    Map<String, List<NormalizedEvent>> eventsByFlowId = new LinkedHashMap<>();
    for (NormalizedEvent event : events) {
      if (event == null) {
        continue;
      }
      String flowId = event.flowId();
      if (flowId != null && !flowId.isBlank()) {
        List<NormalizedEvent> flowEvents = eventsByFlowId.get(flowId);
        if (flowEvents == null) {
          flowEvents = new ArrayList<>();
          eventsByFlowId.put(flowId, flowEvents);
          keys.add(flowId);
          groupedEvents.add(flowEvents);
        }
        flowEvents.add(event);
      } else {
        List<NormalizedEvent> singleton = new ArrayList<>();
        singleton.add(event);
        keys.add(event.eventId());
        groupedEvents.add(singleton);
      }
    }
    List<CorrelationGroup> groups = new ArrayList<>(keys.size());
    for (int i = 0; i < keys.size(); i++) {
      groups.add(new CorrelationGroup(keys.get(i), groupedEvents.get(i)));
    }
    return List.copyOf(groups);
  }
}
