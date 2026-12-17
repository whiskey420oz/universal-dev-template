package com.freshstartaegis.core.infrastructure.stubs;

import com.freshstartaegis.core.domain.ScanJob;
import com.freshstartaegis.core.domain.ScanJobStore;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;

/**
 * In-memory scan job stub: records are keyed by job id alone (globally, regardless of tenant) in
 * insertion order and are lost on restart (a durable implementation such as {@code
 * SqliteScanJobStore} preserves them).
 *
 * <p>Every method is {@code synchronized} because the {@link LinkedHashMap} it holds is not safe
 * for concurrent use.
 */
public final class InMemoryScanJobStore implements ScanJobStore {

  private final Map<String, ScanJob> jobsById = new LinkedHashMap<>();

  /** Returns the record stored under {@code jobId}, if one is stored. */
  @Override
  public synchronized Optional<ScanJob> findByJobId(String jobId) {
    if (isBlank(jobId)) {
      return Optional.empty();
    }
    return Optional.ofNullable(jobsById.get(jobId));
  }

  /**
   * Returns the first-inserted record carrying {@code idempotencyKey} across all tenants, if one is
   * stored.
   */
  @Override
  public synchronized Optional<ScanJob> findByIdempotencyKey(String idempotencyKey) {
    if (isBlank(idempotencyKey)) {
      return Optional.empty();
    }
    for (ScanJob record : jobsById.values()) {
      if (idempotencyKey.equals(record.idempotencyKey())) {
        return Optional.of(record);
      }
    }
    return Optional.empty();
  }

  /**
   * Stores {@code record} under its job id, replacing any record already stored under that job id
   * in place, and returns it.
   *
   * @throws IllegalArgumentException if {@code record} is null or its {@code jobId} is null or
   *     blank
   */
  @Override
  public synchronized ScanJob save(ScanJob record) {
    requireSaveable(record);
    // LinkedHashMap.put on an existing key replaces the value but keeps the original position.
    jobsById.put(record.jobId(), record);
    return record;
  }

  /** Returns all records belonging to {@code tenantId} in insertion order, as a defensive copy. */
  @Override
  public synchronized List<ScanJob> findByTenant(String tenantId) {
    List<ScanJob> matches = new ArrayList<>();
    if (isBlank(tenantId)) {
      return matches;
    }
    for (ScanJob record : jobsById.values()) {
      if (tenantId.equals(record.tenantId())) {
        matches.add(record);
      }
    }
    return matches;
  }

  /** Returns a copy of all stored records in insertion order. */
  @Override
  public synchronized List<ScanJob> findAll() {
    return new ArrayList<>(jobsById.values());
  }

  /** Returns the total number of stored records. */
  @Override
  public synchronized int countAll() {
    return jobsById.size();
  }

  private static void requireSaveable(ScanJob record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    requireNonBlank(record.jobId(), "jobId");
  }

  private static void requireNonBlank(String value, String fieldName) {
    if (isBlank(value)) {
      throw new IllegalArgumentException(fieldName + " must not be null or blank");
    }
  }

  private static boolean isBlank(String value) {
    return value == null || value.isBlank();
  }
}
