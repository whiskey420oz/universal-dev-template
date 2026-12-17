package com.freshstartaegis.core.infrastructure.stubs;

import com.freshstartaegis.core.domain.IncidentRecord;
import com.freshstartaegis.core.domain.IncidentStore;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;

/**
 * In-memory incident stub: records are keyed by incident id alone (globally, regardless of tenant)
 * in insertion order and are lost on restart (a durable implementation such as {@code
 * SqliteIncidentStore} preserves them).
 *
 * <p>Every method is {@code synchronized} because the {@link LinkedHashMap} it holds is not safe
 * for concurrent use.
 */
public final class InMemoryIncidentStore implements IncidentStore {

  private final Map<String, IncidentRecord> incidentsById = new LinkedHashMap<>();

  /** Returns the record stored under {@code incidentId}, if one is stored. */
  @Override
  public synchronized Optional<IncidentRecord> findByIncidentId(String incidentId) {
    if (isBlank(incidentId)) {
      return Optional.empty();
    }
    return Optional.ofNullable(incidentsById.get(incidentId));
  }

  /**
   * Stores {@code record} under its incident id, replacing any record already stored under that
   * incident id in place, and returns it.
   *
   * @throws IllegalArgumentException if {@code record} is null or its {@code incidentId} is null or
   *     blank
   */
  @Override
  public synchronized IncidentRecord save(IncidentRecord record) {
    requireSaveable(record);
    // LinkedHashMap.put on an existing key replaces the value but keeps the original position.
    incidentsById.put(record.incidentId(), record);
    return record;
  }

  /** Returns all records belonging to {@code tenantId} in insertion order, as a defensive copy. */
  @Override
  public synchronized List<IncidentRecord> findByTenant(String tenantId) {
    List<IncidentRecord> matches = new ArrayList<>();
    if (isBlank(tenantId)) {
      return matches;
    }
    for (IncidentRecord record : incidentsById.values()) {
      if (tenantId.equals(record.tenantId())) {
        matches.add(record);
      }
    }
    return matches;
  }

  /** Returns the total number of stored records. */
  @Override
  public synchronized int countAll() {
    return incidentsById.size();
  }

  private static void requireSaveable(IncidentRecord record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    requireNonBlank(record.incidentId(), "incidentId");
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
