package com.freshstartaegis.core.domain;

import java.util.List;
import java.util.Optional;

/**
 * Incident record store port: persistence behind {@code IncidentService}, so incident records
 * survive a restart when a durable implementation is wired.
 *
 * <p>Derivation from the service's previous in-memory map: the map was keyed by {@code incidentId}
 * alone. A lookup by incident id (the tenant-scoped {@code get}, every transition's record lookup,
 * and the tenant lookup behind denied-transition audits) maps to {@link #findByIncidentId(String)};
 * every insert or replacement (candidate creation and each lifecycle transition) maps to {@link
 * #save(IncidentRecord)} as an upsert; listing the values belonging to one tenant maps to {@link
 * #findByTenant(String)}. The service never removed a record, so this port has no delete operation.
 * {@link #countAll()} mirrors the service's sequence counter: incident ids are deterministic {@code
 * "inc-1"}, {@code "inc-2"}, ... in creation order and records are never deleted, so the stored
 * count equals the last issued sequence number and the service seeds its counter from it on
 * construction (as {@code OutboxService} does), keeping the generated ids unique across a restart
 * over a durable store.
 *
 * <p>Keying gap (deliberately preserved as-is): incident ids are globally keyed, regardless of
 * tenant. {@code tenantId} is stored on the record and used by {@link #findByTenant(String)} and by
 * the service's tenant-scoped lookups, but it is not part of the key: a {@link #save} replaces the
 * single record stored under that incident id, whatever tenant the replacement carries, and
 * per-tenant keying must not be introduced here.
 *
 * <p>Implementations must preserve insertion order: the tenant listing returns records in the order
 * they were first inserted, and {@link #save(IncidentRecord)} replaces an existing record in place
 * (keyed by {@code incidentId}) without changing its position. {@code constituentEventIds} and
 * {@code reasons} are preserved losslessly, in their original order (including when empty). Lookups
 * are exact: ids are matched as-is, with no trimming or normalization, and a null/blank incident id
 * or tenant matches nothing (fail-closed). The audit trail is not part of this port: it remains in
 * memory in {@code IncidentService} (audit persistence is a later ADR-0011 step).
 *
 * <p>Callers depend only on this interface, never on a concrete implementation.
 */
public interface IncidentStore {

  /**
   * Returns the record stored under {@code incidentId}, or {@link Optional#empty()} when no such
   * record exists (including a null/blank incident id).
   */
  Optional<IncidentRecord> findByIncidentId(String incidentId);

  /**
   * Inserts {@code record} under its {@code incidentId}, or replaces the record already stored
   * under that incident id in place, and returns {@code record} as stored.
   *
   * @throws IllegalArgumentException if {@code record} is null or its {@code incidentId} is null or
   *     blank (the incident id forms the key)
   */
  IncidentRecord save(IncidentRecord record);

  /**
   * Returns all records belonging to {@code tenantId} in insertion order, as a defensive copy;
   * empty when none exist (including a null/blank tenant id).
   */
  List<IncidentRecord> findByTenant(String tenantId);

  /** Returns the total number of stored records across all tenants. */
  int countAll();
}
