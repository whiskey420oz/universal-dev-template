package com.freshstartaegis.core.domain;

import java.time.Instant;

/**
 * One server-side session record (RL05 section 7, ST-2).
 *
 * <p>Immutable. {@code sessionId} is a server-generated token value supplied by {@code
 * SessionService}'s token supplier — never a client-supplied value, so no caller can fixate a
 * session id (fixation-safe surface). It is an opaque token, never a secret credential stored here
 * beyond its role as the session key; no other secret material belongs in this record (S1). {@code
 * subjectRef} is an opaque operator/machine identity name, never a secret value. The expiry instant
 * itself is invalid: a session is valid only while {@code now} is strictly before {@code
 * expiresAt}.
 *
 * <p>Revocation is made by copying via {@link #withRevoked()}; the lifecycle rules themselves live
 * in {@code SessionService}.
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
