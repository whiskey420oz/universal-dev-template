package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.IdentityPort;
import com.freshstartaegis.core.domain.SessionRecord;
import java.time.Duration;
import java.time.Instant;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.function.Supplier;

/**
 * In-memory server-side session lifecycle (RL05 section 1 session properties; RL05 section 7, ST-2
 * session/token shapes: fixation, expiry, revocation).
 *
 * <p>Fixation-safe surface: no method accepts a client-supplied token. A session id is always
 * obtained from the constructor-supplied token supplier at creation/rotation time, so a caller
 * cannot fixate another session onto a chosen id — such an id simply does not exist here until the
 * supplier happens to produce it. Validation is server-side on every call (S5): a session is valid
 * only when it exists, is not revoked, {@code now} is strictly before its expiry instant (the
 * expiry instant itself is invalid), and {@code identityPort.authenticate(subjectRef)} still
 * succeeds.
 *
 * <p>Rotation preserves the absolute lifetime: the new record keeps the old record's {@code
 * expiresAt} (only {@code createdAt} moves to the rotation instant) and the old record is marked
 * revoked. Logout is idempotent for an already-revoked session. Unknown session ids raise {@link
 * IllegalArgumentException} from {@link #get(String)} and {@link #logout(String)} (consistent with
 * {@code EnrolmentService}/{@code PolicyLifecycleService}), while {@link #validate(String,
 * Instant)} never throws for an unknown/blank id or a null {@code now} — it simply returns {@code
 * false}. No method reads a clock; every instant is caller-supplied.
 */
public final class SessionService {

  private final IdentityPort identityPort;
  private final Supplier<String> tokenSupplier;
  private final Map<String, SessionRecord> sessions = new LinkedHashMap<>();

  public SessionService(IdentityPort identityPort, Supplier<String> tokenSupplier) {
    if (identityPort == null) {
      throw new IllegalArgumentException("identityPort must not be null");
    }
    if (tokenSupplier == null) {
      throw new IllegalArgumentException("tokenSupplier must not be null");
    }
    this.identityPort = identityPort;
    this.tokenSupplier = tokenSupplier;
  }

  /**
   * Creates a session for {@code subjectRef} under {@code tenantId} (ADR-0009 section 4; the
   * server-derived tenant scope, carried on the record and preserved by rotation), expiring at
   * {@code now.plus(ttl)}.
   *
   * <p>Blank {@code subjectRef}, a blank {@code tenantId}, a null {@code now}, or a
   * null/non-positive {@code ttl} raise {@link IllegalArgumentException} before any authentication
   * check. A subject the identity port does not authenticate is rejected with {@code
   * IllegalStateException("authentication denied")} and nothing is stored. A null/blank or
   * already-used token from the supplier is rejected with {@link IllegalStateException} and nothing
   * is stored.
   */
  public SessionRecord createSession(
      String subjectRef, String tenantId, Instant now, Duration ttl) {
    requireNonBlank(subjectRef, "subjectRef");
    requireNonBlank(tenantId, "tenantId");
    if (now == null) {
      throw new IllegalArgumentException("now must not be null");
    }
    if (ttl == null || ttl.isZero() || ttl.isNegative()) {
      throw new IllegalArgumentException("ttl must not be null or non-positive");
    }
    if (!identityPort.authenticate(subjectRef)) {
      throw new IllegalStateException("authentication denied");
    }
    String token = requireToken();
    if (sessions.containsKey(token)) {
      throw new IllegalStateException("duplicate session token: " + token);
    }
    SessionRecord created =
        new SessionRecord(token, subjectRef, now, now.plus(ttl), false, tenantId);
    sessions.put(token, created);
    return created;
  }

  /**
   * Returns whether {@code sessionId} identifies a currently valid session at {@code now}.
   *
   * <p>Returns {@code false} — never throws — when {@code sessionId} is null/blank or unknown, the
   * session is revoked, {@code now} is null, {@code now} is not strictly before the expiry instant,
   * or the identity port no longer authenticates the session's subject.
   */
  public boolean validate(String sessionId, Instant now) {
    if (sessionId == null || sessionId.isBlank() || now == null) {
      return false;
    }
    SessionRecord record = sessions.get(sessionId);
    if (record == null || record.revoked() || !now.isBefore(record.expiresAt())) {
      return false;
    }
    return identityPort.authenticate(record.subjectRef());
  }

  /**
   * Rotates a valid session onto a fresh supplier token, preserving its absolute expiry.
   *
   * <p>An invalid session (see {@link #validate(String, Instant)}) is rejected with {@link
   * IllegalStateException} and nothing changes. A null/blank or colliding supplier token is
   * likewise rejected with {@link IllegalStateException} and the old session is left unchanged. On
   * success the old record is marked revoked and the new record is stored with the same subject and
   * tenant, {@code createdAt} set to {@code now}, and the old record's {@code expiresAt}.
   */
  public SessionRecord rotate(String sessionId, Instant now) {
    if (!validate(sessionId, now)) {
      throw new IllegalStateException("session is not valid for rotation: " + sessionId);
    }
    SessionRecord current = sessions.get(sessionId);
    String newToken = requireToken();
    if (sessions.containsKey(newToken)) {
      throw new IllegalStateException("duplicate session token: " + newToken);
    }
    sessions.put(sessionId, current.withRevoked());
    SessionRecord rotated =
        new SessionRecord(
            newToken, current.subjectRef(), now, current.expiresAt(), false, current.tenantId());
    sessions.put(newToken, rotated);
    return rotated;
  }

  /**
   * Revokes {@code sessionId}. Unknown ids raise {@link IllegalArgumentException}; logging out an
   * already-revoked session returns its record unchanged (idempotent).
   */
  public SessionRecord logout(String sessionId) {
    SessionRecord current = requireRecord(sessionId);
    if (current.revoked()) {
      return current;
    }
    SessionRecord revoked = current.withRevoked();
    sessions.put(sessionId, revoked);
    return revoked;
  }

  /**
   * Returns the record for {@code sessionId}; unknown ids raise {@link IllegalArgumentException}.
   */
  public SessionRecord get(String sessionId) {
    return requireRecord(sessionId);
  }

  private SessionRecord requireRecord(String sessionId) {
    requireNonBlank(sessionId, "sessionId");
    SessionRecord record = sessions.get(sessionId);
    if (record == null) {
      throw new IllegalArgumentException("unknown sessionId: " + sessionId);
    }
    return record;
  }

  private String requireToken() {
    String token = tokenSupplier.get();
    if (token == null || token.isBlank()) {
      throw new IllegalStateException("token supplier produced no token");
    }
    return token;
  }

  private static void requireNonBlank(String value, String fieldName) {
    if (value == null || value.isBlank()) {
      throw new IllegalArgumentException(fieldName + " must not be null or blank");
    }
  }
}
