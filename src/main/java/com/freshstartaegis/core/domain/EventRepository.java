package com.freshstartaegis.core.domain;

import java.util.List;

/**
 * Event repository port (ADR-0009 section 4): tenant-scoped storage of normalized events with
 * first-wins dedupe.
 *
 * <p>Implementations are stubs behind this port until a live store is selected; callers depend only
 * on this interface, never on a concrete implementation.
 */
public interface EventRepository {

  /**
   * Saves {@code event}, or reports the event previously stored for the same dedupe key.
   *
   * <p>The dedupe key is {@code (tenantId, sourceType, sensorId, vendorEventId)}: the same vendor
   * event id under different tenants is stored separately per tenant, so tenants never dedupe
   * against (or leak through) each other. Dedupe is first-wins: a duplicate save stores nothing and
   * returns a {@link SaveOutcome} wrapping the previously stored event (equal by value to the event
   * originally saved under that key; identity is not guaranteed) with {@code stored() == false}; a
   * new save returns a {@link SaveOutcome} wrapping {@code event} with {@code stored() == true}.
   * Blank or null {@code sourceType}/{@code sensorId} components are part of the key as-is: they
   * are neither rejected nor normalized, so events differing only in those components have distinct
   * keys, while two events with the same blank/null component share a key.
   *
   * @throws IllegalArgumentException if {@code event} is null, or its {@code tenantId} or {@code
   *     vendorEventId} is blank or null; nothing is stored in that case. Events without a vendor
   *     event id cannot be deduped safely and events without a tenant must never be stored
   *     unscoped; upstream they belong in quarantine, never silently coalesced or stored.
   */
  SaveOutcome save(NormalizedEvent event);

  /**
   * Returns the events stored for {@code tenantId}, in insertion order, as a defensive copy.
   *
   * <p>A null/blank tenant matches nothing (fail-closed: {@link #save} stores no unscoped event),
   * so this returns an empty list rather than leaking another tenant's events.
   */
  List<NormalizedEvent> findByTenant(String tenantId);

  /** Returns how many events are stored for {@code tenantId} (0 for a null/blank tenant). */
  int countByTenant(String tenantId);

  /** Returns the total number of stored events across all tenants. Diagnostics only. */
  int count();
}
