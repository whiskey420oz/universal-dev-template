package com.freshstartaegis.core.domain;

import java.util.List;

/**
 * A group of correlated normalized events (RL04 section 3, rule C1).
 *
 * <p>{@code key} is the shared {@code flowId} for flow-correlated groups, or the sole event's
 * {@code eventId} for singleton groups. {@code events} is defensively copied and unmodifiable;
 * constituent events are retained in input order.
 */
public record CorrelationGroup(String key, List<NormalizedEvent> events) {

  public CorrelationGroup {
    events = events == null ? List.of() : List.copyOf(events);
  }
}
