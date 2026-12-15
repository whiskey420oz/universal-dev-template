package com.freshstartaegis.core.infrastructure.stubs;

import com.freshstartaegis.core.domain.OutboxRecord;
import com.freshstartaegis.core.domain.OutboxState;
import com.freshstartaegis.core.domain.OutboxStore;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Objects;
import java.util.Optional;

/**
 * In-memory outbox stub: records are keyed by message id in insertion order and are lost on restart
 * (a durable implementation such as {@code SqliteOutboxStore} preserves them).
 *
 * <p>Every method is {@code synchronized} because the {@link LinkedHashMap} it holds is not safe
 * for concurrent use.
 */
public final class InMemoryOutboxStore implements OutboxStore {

  private final Map<String, OutboxRecord> recordsByMessageId = new LinkedHashMap<>();

  /** Returns the record for the exact {@code (tenantId, eventId)} pair, if one is stored. */
  @Override
  public synchronized Optional<OutboxRecord> findByTenantAndEvent(String tenantId, String eventId) {
    if (tenantId == null || eventId == null) {
      return Optional.empty();
    }
    for (OutboxRecord record : recordsByMessageId.values()) {
      if (tenantId.equals(record.tenantId()) && eventId.equals(record.eventId())) {
        return Optional.of(record);
      }
    }
    return Optional.empty();
  }

  /** Returns the record stored under {@code messageId}, if one is stored. */
  @Override
  public synchronized Optional<OutboxRecord> findByMessageId(String messageId) {
    if (messageId == null) {
      return Optional.empty();
    }
    return Optional.ofNullable(recordsByMessageId.get(messageId));
  }

  /**
   * Stores {@code record} as-is at the next insertion-order position and returns it.
   *
   * @throws IllegalArgumentException if {@code record} is null
   * @throws IllegalStateException if the message id, or the {@code (tenantId, eventId)} pair under
   *     a different message id, is already stored (mirrors the SQLite store's UNIQUE constraints)
   */
  @Override
  public synchronized OutboxRecord insert(OutboxRecord record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    if (recordsByMessageId.containsKey(record.messageId())) {
      throw new IllegalStateException("duplicate messageId: " + record.messageId());
    }
    for (OutboxRecord existing : recordsByMessageId.values()) {
      if (Objects.equals(existing.tenantId(), record.tenantId())
          && Objects.equals(existing.eventId(), record.eventId())) {
        throw new IllegalStateException(
            "duplicate (tenantId, eventId): " + record.tenantId() + ", " + record.eventId());
      }
    }
    recordsByMessageId.put(record.messageId(), record);
    return record;
  }

  /**
   * Replaces the record stored under {@code record.messageId()}, keeping its insertion-order
   * position.
   *
   * @throws IllegalArgumentException if {@code record} is null or its message id is unknown
   * @throws IllegalStateException if the replacement would duplicate another record's {@code
   *     (tenantId, eventId)} pair
   */
  @Override
  public synchronized void update(OutboxRecord record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    if (!recordsByMessageId.containsKey(record.messageId())) {
      throw new IllegalArgumentException("unknown messageId: " + record.messageId());
    }
    for (OutboxRecord existing : recordsByMessageId.values()) {
      if (!Objects.equals(existing.messageId(), record.messageId())
          && Objects.equals(existing.tenantId(), record.tenantId())
          && Objects.equals(existing.eventId(), record.eventId())) {
        throw new IllegalStateException(
            "duplicate (tenantId, eventId): " + record.tenantId() + ", " + record.eventId());
      }
    }
    // LinkedHashMap.put on an existing key replaces the value but keeps the original position.
    recordsByMessageId.put(record.messageId(), record);
  }

  /**
   * Returns a copy of the {@code tenantId} records in {@code state}, in insertion order. A
   * null/blank tenant or a null state matches nothing (fail-closed).
   */
  @Override
  public synchronized List<OutboxRecord> findByTenantAndState(String tenantId, OutboxState state) {
    List<OutboxRecord> matches = new ArrayList<>();
    if (tenantId == null || tenantId.isBlank() || state == null) {
      return matches;
    }
    for (OutboxRecord record : recordsByMessageId.values()) {
      if (record.state() == state && tenantId.equals(record.tenantId())) {
        matches.add(record);
      }
    }
    return matches;
  }

  /**
   * Returns a copy of all records in {@code state}, in insertion order. A null state matches
   * nothing.
   */
  @Override
  public synchronized List<OutboxRecord> findByState(OutboxState state) {
    List<OutboxRecord> matches = new ArrayList<>();
    if (state == null) {
      return matches;
    }
    for (OutboxRecord record : recordsByMessageId.values()) {
      if (record.state() == state) {
        matches.add(record);
      }
    }
    return matches;
  }

  /** Returns the total number of stored records. */
  @Override
  public synchronized int countAll() {
    return recordsByMessageId.size();
  }
}
