package com.freshstartaegis.core.infrastructure.stubs;

import com.freshstartaegis.core.domain.EventRepository;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.SaveOutcome;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * In-memory event stub with dedupe by (tenantId, sourceType, sensorId, vendorEventId) (ADR-0009
 * section 4): the same vendor event id under different tenants is stored separately per tenant, so
 * tenants never dedupe against (or leak through) each other.
 */
public final class InMemoryEventRepository implements EventRepository {

  private final Map<DedupeKey, NormalizedEvent> eventsByKey = new LinkedHashMap<>();

  /**
   * Saves event, or reports the previously stored event for the same dedupe key.
   *
   * <p>Events without a vendorEventId cannot be deduped safely, so they are rejected here; upstream
   * they belong in quarantine, never silently coalesced (RL04 section 2). Events with a null/blank
   * {@code tenantId} are likewise rejected: an unscoped event must never be stored (it would break
   * per-tenant isolation); upstream it belongs in quarantine via {@code NormalizationService}. See
   * {@link EventRepository#save} for the full contract.
   */
  @Override
  public SaveOutcome save(NormalizedEvent event) {
    if (event == null) {
      throw new IllegalArgumentException("event must not be null");
    }
    if (event.tenantId() == null || event.tenantId().isBlank()) {
      throw new IllegalArgumentException(
          "tenantId is required for tenant-scoped storage; unscoped events belong in quarantine");
    }
    if (event.vendorEventId() == null || event.vendorEventId().isBlank()) {
      throw new IllegalArgumentException(
          "vendorEventId is required for dedupe; malformed events belong in quarantine");
    }
    DedupeKey key =
        new DedupeKey(
            event.tenantId(), event.sourceType(), event.sensorId(), event.vendorEventId());
    NormalizedEvent existing = eventsByKey.putIfAbsent(key, event);
    if (existing == null) {
      return new SaveOutcome(event, true);
    }
    return new SaveOutcome(existing, false);
  }

  /**
   * Returns a copy of the events stored for {@code tenantId}, in insertion order.
   *
   * <p>A null/blank tenant matches nothing (fail-closed: {@link #save} stores no unscoped event),
   * so this returns an empty list rather than leaking another tenant's events.
   */
  @Override
  public List<NormalizedEvent> findByTenant(String tenantId) {
    List<NormalizedEvent> matches = new ArrayList<>();
    if (tenantId == null || tenantId.isBlank()) {
      return matches;
    }
    for (NormalizedEvent event : eventsByKey.values()) {
      if (tenantId.equals(event.tenantId())) {
        matches.add(event);
      }
    }
    return matches;
  }

  /** Returns how many events are stored for {@code tenantId} (0 for a null/blank tenant). */
  @Override
  public int countByTenant(String tenantId) {
    return findByTenant(tenantId).size();
  }

  /** Returns the total number of stored events across all tenants (compat). */
  @Override
  public int count() {
    return eventsByKey.size();
  }

  private record DedupeKey(
      String tenantId, String sourceType, String sensorId, String vendorEventId) {}
}
