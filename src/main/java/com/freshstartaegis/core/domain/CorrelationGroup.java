package com.freshstartaegis.core.domain;

import java.util.List;

/**
 * A group of correlated normalized events (RL04 section 3).
 *
 * <p>{@code key} is the first non-blank {@code flowId} in the group, or the first event's {@code
 * eventId} when the group has no usable flowId (non-flow groups and singletons). {@code events} is
 * defensively copied and unmodifiable; constituent events are retained in input order.
 */
public record CorrelationGroup(String key, List<NormalizedEvent> events) {

  public CorrelationGroup {
    events = events == null ? List.of() : List.copyOf(events);
  }
}
