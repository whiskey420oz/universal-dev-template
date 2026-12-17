package com.freshstartaegis.core.infrastructure.stubs;

import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.AuditStore;
import java.util.ArrayList;
import java.util.List;

/**
 * In-memory audit stub: records are appended to a list in insertion order and are lost on restart
 * (a durable implementation such as {@code SqliteAuditStore} preserves them).
 *
 * <p>Every method is {@code synchronized} because the {@link ArrayList} it holds is not safe for
 * concurrent use. {@link #findAll()} returns a defensive copy, so callers cannot mutate the stored
 * trail through the returned list (the records themselves are immutable).
 */
public final class InMemoryAuditStore implements AuditStore {

  private final List<AuditRecord> records = new ArrayList<>();

  /**
   * Appends {@code record} to the end of the trail.
   *
   * @throws IllegalArgumentException if {@code record} is null
   */
  @Override
  public synchronized void append(AuditRecord record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    records.add(record);
  }

  /** Returns all records in insertion order, as a defensive copy. */
  @Override
  public synchronized List<AuditRecord> findAll() {
    return new ArrayList<>(records);
  }

  /** Returns the total number of records in the store. */
  @Override
  public synchronized int count() {
    return records.size();
  }
}
