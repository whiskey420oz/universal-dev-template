package com.freshstartaegis.core.infrastructure.stubs;

import com.freshstartaegis.core.domain.SessionRecord;
import com.freshstartaegis.core.domain.SessionStore;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.Optional;

/**
 * In-memory session stub: records are keyed by token digest (the stored {@code sessionId}) in
 * insertion order and are lost on restart (a durable implementation such as {@code
 * SqliteSessionStore} preserves them).
 *
 * <p>Every method is {@code synchronized} because the {@link LinkedHashMap} it holds is not safe
 * for concurrent use.
 */
public final class InMemorySessionStore implements SessionStore {

  private final Map<String, SessionRecord> sessionsByDigest = new LinkedHashMap<>();

  /** Returns the record stored under the token digest {@code sessionIdDigest}, if one is stored. */
  @Override
  public synchronized Optional<SessionRecord> findBySessionId(String sessionIdDigest) {
    if (sessionIdDigest == null || sessionIdDigest.isBlank()) {
      return Optional.empty();
    }
    return Optional.ofNullable(sessionsByDigest.get(sessionIdDigest));
  }

  /**
   * Stores {@code record} under its {@code sessionId} digest, replacing any record already stored
   * under that digest in place, and returns it.
   *
   * @throws IllegalArgumentException if {@code record} is null
   */
  @Override
  public synchronized SessionRecord save(SessionRecord record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    // LinkedHashMap.put on an existing key replaces the value but keeps the original position.
    sessionsByDigest.put(record.sessionId(), record);
    return record;
  }

  /**
   * Removes and returns the record stored under the token digest {@code sessionIdDigest}, or {@link
   * Optional#empty()} when no such record exists (including a null/blank digest).
   */
  @Override
  public synchronized Optional<SessionRecord> deleteBySessionId(String sessionIdDigest) {
    if (sessionIdDigest == null || sessionIdDigest.isBlank()) {
      return Optional.empty();
    }
    return Optional.ofNullable(sessionsByDigest.remove(sessionIdDigest));
  }
}
