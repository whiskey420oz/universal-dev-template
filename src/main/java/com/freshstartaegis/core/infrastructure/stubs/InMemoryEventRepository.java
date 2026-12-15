package com.freshstartaegis.core.infrastructure.stubs;

import com.freshstartaegis.core.domain.NormalizedEvent;
import java.util.LinkedHashMap;
import java.util.Map;

/** In-memory event stub with dedupe by (sourceType, sensorId, vendorEventId). */
public final class InMemoryEventRepository {

  private final Map<DedupeKey, NormalizedEvent> eventsByKey = new LinkedHashMap<>();

  /**
   * Saves event, or returns the previously stored event for the same dedupe key.
   *
   * <p>Events without a vendorEventId cannot be deduped safely, so they are rejected here; upstream
   * they belong in quarantine, never silently coalesced (RL04 section 2).
   */
  public NormalizedEvent save(NormalizedEvent event) {
    if (event == null) {
      throw new IllegalArgumentException("event must not be null");
    }
    if (event.vendorEventId() == null || event.vendorEventId().isBlank()) {
      throw new IllegalArgumentException(
          "vendorEventId is required for dedupe; malformed events belong in quarantine");
    }
    DedupeKey key = new DedupeKey(event.sourceType(), event.sensorId(), event.vendorEventId());
    return eventsByKey.computeIfAbsent(key, ignored -> event);
  }

  public int count() {
    return eventsByKey.size();
  }

  private record DedupeKey(String sourceType, String sensorId, String vendorEventId) {}
}
