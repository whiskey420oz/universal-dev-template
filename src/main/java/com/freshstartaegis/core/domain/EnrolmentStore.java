package com.freshstartaegis.core.domain;

import java.util.List;
import java.util.Optional;

/**
 * Enrolment record store port: persistence behind {@code EnrolmentService}, so enrolment records
 * survive a restart when a durable implementation is wired.
 *
 * <p>Derivation from the service's previous in-memory map: the map was keyed by {@code endpointId}
 * alone. A lookup by endpoint id (the discovery existence check, the scoped and unscoped lookups,
 * and the tenant lookup behind denied-transition audits) maps to {@link #findByEndpointId(String)};
 * every insert or replacement (first discovery, each lifecycle transition, and each heartbeat,
 * which saves the record copy with its updated {@code lastSeenAt}) maps to {@link
 * #save(EnrolmentRecord)} as an upsert; listing every value maps to {@link #findAll()}, and listing
 * the values belonging to one tenant maps to {@link #findByTenant(String)}. The service never
 * removed a record, so this port has no delete operation.
 *
 * <p>Keying gap (ADR-0010 analysis, deliberately preserved as-is): endpoint ids are globally keyed,
 * regardless of tenant. {@code tenantId} is stored on the record and used by {@link
 * #findByTenant(String)} and by the service's tenant-scoped lookups, but it is not part of the key:
 * duplicate discovery is idempotent by endpoint id alone, even under a different tenant, and a save
 * replaces the single record stored under that endpoint id. Per-tenant keying of discovery is
 * deferred; implementations must not introduce it here.
 *
 * <p>Implementations must preserve insertion order: the list queries return records in the order
 * they were first inserted, and {@link #save(EnrolmentRecord)} replaces an existing record in place
 * (keyed by {@code endpointId}) without changing its position. Lookups are exact: ids are matched
 * as-is, with no trimming or normalization, and a null/blank endpoint id or tenant matches nothing
 * (fail-closed). The audit trail is not part of this port: it remains in memory in {@code
 * EnrolmentService} (audit persistence is a later ADR-0011 step).
 *
 * <p>Callers depend only on this interface, never on a concrete implementation.
 */
public interface EnrolmentStore {

  /**
   * Returns the record stored under {@code endpointId}, or {@link Optional#empty()} when no such
   * record exists (including a null/blank endpoint id).
   */
  Optional<EnrolmentRecord> findByEndpointId(String endpointId);

  /**
   * Inserts {@code record} under its {@code endpointId}, or replaces the record already stored
   * under that endpoint id in place, and returns {@code record} as stored.
   *
   * @throws IllegalArgumentException if {@code record} is null or its {@code endpointId} is null or
   *     blank (the endpoint id forms the key)
   */
  EnrolmentRecord save(EnrolmentRecord record);

  /**
   * Returns all records belonging to {@code tenantId} in insertion order, as a defensive copy;
   * empty when none exist (including a null/blank tenant id).
   */
  List<EnrolmentRecord> findByTenant(String tenantId);

  /** Returns all stored records in insertion order, as a defensive copy. */
  List<EnrolmentRecord> findAll();
}
