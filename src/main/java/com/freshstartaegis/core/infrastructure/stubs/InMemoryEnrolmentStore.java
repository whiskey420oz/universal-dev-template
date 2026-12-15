package com.freshstartaegis.core.infrastructure.stubs;

import com.freshstartaegis.core.domain.EnrolmentRecord;
import com.freshstartaegis.core.domain.EnrolmentStore;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;

/**
 * In-memory enrolment stub: records are keyed by endpoint id alone (globally, regardless of tenant)
 * in insertion order and are lost on restart (a durable implementation such as {@code
 * SqliteEnrolmentStore} preserves them).
 *
 * <p>Every method is {@code synchronized} because the {@link LinkedHashMap} it holds is not safe
 * for concurrent use.
 */
public final class InMemoryEnrolmentStore implements EnrolmentStore {

  private final Map<String, EnrolmentRecord> enrolmentsByEndpointId = new LinkedHashMap<>();

  /** Returns the record stored under {@code endpointId}, if one is stored. */
  @Override
  public synchronized Optional<EnrolmentRecord> findByEndpointId(String endpointId) {
    if (isBlank(endpointId)) {
      return Optional.empty();
    }
    return Optional.ofNullable(enrolmentsByEndpointId.get(endpointId));
  }

  /**
   * Stores {@code record} under its endpoint id, replacing any record already stored under that
   * endpoint id in place, and returns it.
   *
   * @throws IllegalArgumentException if {@code record} is null or its {@code endpointId} is null or
   *     blank
   */
  @Override
  public synchronized EnrolmentRecord save(EnrolmentRecord record) {
    requireSaveable(record);
    // LinkedHashMap.put on an existing key replaces the value but keeps the original position.
    enrolmentsByEndpointId.put(record.endpointId(), record);
    return record;
  }

  /** Returns all records belonging to {@code tenantId} in insertion order, as a defensive copy. */
  @Override
  public synchronized List<EnrolmentRecord> findByTenant(String tenantId) {
    List<EnrolmentRecord> matches = new ArrayList<>();
    if (isBlank(tenantId)) {
      return matches;
    }
    for (EnrolmentRecord record : enrolmentsByEndpointId.values()) {
      if (tenantId.equals(record.tenantId())) {
        matches.add(record);
      }
    }
    return matches;
  }

  /** Returns a copy of all stored records in insertion order. */
  @Override
  public synchronized List<EnrolmentRecord> findAll() {
    return new ArrayList<>(enrolmentsByEndpointId.values());
  }

  private static void requireSaveable(EnrolmentRecord record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    requireNonBlank(record.endpointId(), "endpointId");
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
