package com.freshstartaegis.core.domain;

import java.time.Instant;

/**
 * One server-side session record (RL05 section 7, ST-2).
 *
 * <p>Immutable. The component name {@code sessionId} is retained for compatibility, but what it
 * holds depends on the record's provenance. For a record <em>at rest</em> — the form {@code
 * SessionService} stores internally and returns from {@code get}/{@code logout} — {@code sessionId}
 * holds the lowercase SHA-256 hex digest of the issued raw token, never the raw token itself.
 * At-rest records therefore never contain a usable credential: their {@code toString()} (for
 * example in logs) exposes only the digest, which cannot be presented to {@code SessionService} to
 * authenticate (presenting it would be hashed again and miss). The sole exception is the transient
 * copy returned exactly once by {@code SessionService.createSession} and {@code
 * SessionService.rotate}: that copy is not the stored record, and its {@code sessionId} carries the
 * raw token so the caller receives the usable credential. Such a returned copy must be handled as a
 * secret and not persisted or logged as a record.
 *
 * <p>The raw token is a server-generated value supplied by {@code SessionService}'s token supplier
 * — never a client-supplied value, so no caller can fixate a session id (fixation-safe surface). No
 * secret material other than that transient raw-token copy belongs in this record (S1). {@code
 * subjectRef} is an opaque operator/machine identity name, never a secret value. The expiry instant
 * itself is invalid: a session is valid only while {@code now} is strictly before {@code
 * expiresAt}.
 *
 * <p>Revocation is made by copying via {@link #withRevoked()}, which preserves {@code sessionId}
 * (so a stored record stays in hashed form); the lifecycle rules themselves live in {@code
 * SessionService}.
 *
 * <p>{@code tenantId} (ADR-0009 section 4 reservation) is the last component, nullable in this
 * record itself; {@code SessionService.createSession} rejects a blank tenant and rotation preserves
 * the original session's tenant.
 */
public record SessionRecord(
    String sessionId,
    String subjectRef,
    Instant createdAt,
    Instant expiresAt,
    boolean revoked,
    String tenantId) {

  /** Returns a copy of this record marked revoked. */
  public SessionRecord withRevoked() {
    return new SessionRecord(sessionId, subjectRef, createdAt, expiresAt, true, tenantId);
  }
}
