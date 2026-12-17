package com.freshstartaegis.core.domain;

import java.util.List;
import java.util.Optional;

/**
 * Scan job store port: persistence behind {@code ExposureScanService}, so scan jobs survive a
 * restart when a durable implementation is wired.
 *
 * <p>Derivation from the service's previous in-memory map: the map was keyed by {@code jobId}
 * alone. A lookup by job id (the unscoped {@code get}, every {@code poll}/{@code cancel} job
 * lookup, and the tenant lookup behind denied{@code poll}/{@code cancel} audits) maps to {@link
 * #findByJobId(String)}; every insert or replacement (submission and each lifecycle transition,
 * including the synchronous {@code RUNNING} save inside {@code poll}) maps to {@link
 * #save(ScanJob)} as an upsert; the scan of every stored job for a matching idempotency key at
 * submission time maps to {@link #findByIdempotencyKey(String)}; listing every value ({@code
 * jobs()}) maps to {@link #findAll()}, and listing the values belonging to one tenant maps to
 * {@link #findByTenant(String)}. The service never removed a job, so this port has no delete
 * operation. {@link #countAll()} mirrors the service's sequence counter: job ids are deterministic
 * {@code "scan-1"}, {@code "scan-2"}, ... in submission order and jobs are never deleted, so the
 * stored count equals the last issued sequence number and the service seeds its counter from it on
 * construction (as {@code IncidentService} does), keeping the generated ids unique across a restart
 * over a durable store.
 *
 * <p>Keying gap (deliberately preserved as-is): job ids are globally keyed, regardless of tenant,
 * and the idempotency lookup is global too. {@code tenantId} is stored on the record and used by
 * {@link #findByTenant(String)}, but it is not part of either key: a {@link #save} replaces the
 * single record stored under that job id, whatever tenant the replacement carries, and {@link
 * #findByIdempotencyKey(String)} returns the first-inserted job carrying that key whatever its
 * tenant (so the service can still reject a cross-tenant resubmission as an idempotency-key
 * conflict rather than returning another tenant's job). The store itself does not enforce
 * idempotency-key uniqueness; that check stays in the service, as before. Per-tenant keying must
 * not be introduced here.
 *
 * <p>Implementations must preserve insertion order: the list queries return records in the order
 * they were first inserted, and {@link #save(ScanJob)} replaces an existing record in place (keyed
 * by {@code jobId}) without changing its position. Lookups are exact: ids and keys are matched
 * as-is, with no trimming or normalization, and a null/blank job id, idempotency key or tenant
 * matches nothing (fail-closed). {@code ExposureScanService.jobs()} is unscoped and reads through
 * {@link #findAll()}; {@link #findByTenant(String)} is the tenant-isolated listing at this port.
 * The audit trail is not part of this port: it remains in memory in {@code ExposureScanService}
 * (audit persistence is a later ADR-0011 step).
 *
 * <p>Callers depend only on this interface, never on a concrete implementation.
 */
public interface ScanJobStore {

  /**
   * Returns the record stored under {@code jobId}, or {@link Optional#empty()} when no such record
   * exists (including a null/blank job id).
   */
  Optional<ScanJob> findByJobId(String jobId);

  /**
   * Returns the first-inserted record carrying {@code idempotencyKey} (across all tenants), or
   * {@link Optional#empty()} when no such record exists (including a null/blank idempotency key).
   * This is the global lookup behind the submission-time idempotency check.
   */
  Optional<ScanJob> findByIdempotencyKey(String idempotencyKey);

  /**
   * Inserts {@code record} under its {@code jobId}, or replaces the record already stored under
   * that job id in place, and returns {@code record} as stored.
   *
   * @throws IllegalArgumentException if {@code record} is null or its {@code jobId} is null or
   *     blank (the job id forms the key)
   */
  ScanJob save(ScanJob record);

  /**
   * Returns all records belonging to {@code tenantId} in insertion order, as a defensive copy;
   * empty when none exist (including a null/blank tenant id).
   */
  List<ScanJob> findByTenant(String tenantId);

  /** Returns all stored records in insertion order, as a defensive copy. */
  List<ScanJob> findAll();

  /** Returns the total number of stored records across all tenants. */
  int countAll();
}
