package com.freshstartaegis.core.domain;

import java.util.Optional;

/**
 * Session record store port: persistence behind {@code SessionService}, so sessions survive a
 * restart when a durable implementation is wired.
 *
 * <p>Keys are SHA-256 hex digests, never raw tokens: {@link #findBySessionId(String)} and {@link
 * #deleteBySessionId(String)} take the lowercase SHA-256 hex digest of the issued raw token (the
 * form {@code SessionService} stores in {@code SessionRecord.sessionId()}), and {@link #save} keys
 * a record by that same component. Raw tokens are never passed to or persisted by this port.
 * Lookups are exact: digests are matched as-is, with no hashing, trimming, or normalization, and a
 * null/blank digest matches nothing (fail-closed).
 *
 * <p>{@code SessionService} revokes a session by saving a revoked copy (see {@code
 * SessionRecord.withRevoked()}); it never deletes. {@link #deleteBySessionId(String)} is part of
 * the store contract for completeness (mirroring {@code TenantStore.deleteBinding}), not a
 * lifecycle operation the service performs.
 *
 * <p>Callers depend only on this interface, never on a concrete implementation.
 */
public interface SessionStore {

  /**
   * Returns the record stored under the token digest {@code sessionIdDigest}, or {@link
   * Optional#empty()} when no such record exists (including a null/blank digest). The digest itself
   * is not a credential: presenting it here after {@code SessionService} has hashed a raw token is
   * the intended lookup, but a stored record's {@code sessionId} cannot be presented back to {@code
   * SessionService} as a raw token.
   */
  Optional<SessionRecord> findBySessionId(String sessionIdDigest);

  /**
   * Inserts {@code record} under its {@code sessionId} (the token digest), or replaces the record
   * already stored under that digest, and returns {@code record} as stored.
   *
   * @throws IllegalArgumentException if {@code record} is null
   */
  SessionRecord save(SessionRecord record);

  /**
   * Removes the record stored under the token digest {@code sessionIdDigest} and returns it, or
   * {@link Optional#empty()} when no such record exists (including a null/blank digest).
   */
  Optional<SessionRecord> deleteBySessionId(String sessionIdDigest);
}
