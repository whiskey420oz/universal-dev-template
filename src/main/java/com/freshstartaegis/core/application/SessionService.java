package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.IdentityPort;
import com.freshstartaegis.core.domain.SessionRecord;
import com.freshstartaegis.core.domain.SessionStore;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.time.Duration;
import java.time.Instant;
import java.util.HexFormat;
import java.util.function.Supplier;

/**
 * Server-side session lifecycle (RL05 section 1 session properties; RL05 section 7, ST-2
 * session/token shapes: fixation, expiry, revocation), persisted behind {@link SessionStore} so
 * sessions survive a restart when a durable implementation is wired.
 *
 * <p>Fixation-safe surface: no method accepts a client-supplied token to <em>create</em> a session.
 * A raw token is always obtained from the constructor-supplied token supplier at creation/rotation
 * time, so a caller cannot fixate another session onto a chosen id — such an id simply does not
 * exist here until the supplier happens to produce it. Validation is server-side on every call
 * (S5): a session is valid only when it exists, is not revoked, {@code now} is strictly before its
 * expiry instant (the expiry instant itself is invalid), and {@code
 * identityPort.authenticate(subjectRef)} still succeeds.
 *
 * <p>Tokens at rest: the {@link SessionStore} is keyed by the lowercase SHA-256 hex digest of the
 * raw token, and every stored {@link SessionRecord} likewise carries that digest in its {@code
 * sessionId} component — never the raw token. At-rest records (including their {@code toString()}
 * in logs) therefore contain no usable credential. This creates a deliberate asymmetry in what
 * callers see: {@link #createSession} and {@link #rotate} return a transient copy whose {@code
 * sessionId} is the <em>raw</em> token, so the caller receives the usable credential exactly once
 * and must retain it; that returned copy is not the stored record. By contrast {@link #get} and
 * {@link #logout} return the stored record, whose {@code sessionId} is the digest and cannot be
 * presented back as a credential (it would be hashed again and miss). Every lookup method ({@link
 * #get}, {@link #validate}, {@link #rotate}, {@link #logout}) therefore accepts the raw token,
 * hashes it, and looks up the digest. The raw token cannot be recovered from a stored record.
 *
 * <p>Rotation preserves the absolute lifetime: the new record keeps the old record's {@code
 * expiresAt} (only {@code createdAt} moves to the rotation instant) and the old record is marked
 * revoked. Logout is idempotent for an already-revoked session. Unknown tokens raise {@link
 * IllegalArgumentException} from {@link #get(String)} and {@link #logout(String)} (consistent with
 * {@code EnrolmentService}/{@code PolicyLifecycleService}), while {@link #validate(String,
 * Instant)} never throws for an unknown/blank token or a null {@code now} — it simply returns
 * {@code false}. No method reads a clock; every instant is caller-supplied.
 */
public final class SessionService {

  private final IdentityPort identityPort;
  private final Supplier<String> tokenSupplier;
  private final SessionStore sessionStore;

  public SessionService(
      IdentityPort identityPort, Supplier<String> tokenSupplier, SessionStore sessionStore) {
    if (identityPort == null) {
      throw new IllegalArgumentException("identityPort must not be null");
    }
    if (tokenSupplier == null) {
      throw new IllegalArgumentException("tokenSupplier must not be null");
    }
    if (sessionStore == null) {
      throw new IllegalArgumentException("sessionStore must not be null");
    }
    this.identityPort = identityPort;
    this.tokenSupplier = tokenSupplier;
    this.sessionStore = sessionStore;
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
   * is stored; the already-used check compares SHA-256 digests of the tokens.
   *
   * <p>The stored record carries the token's SHA-256 hex digest in {@code sessionId}; the returned
   * record is a copy carrying the raw supplier token in {@code sessionId} so the caller receives
   * the usable credential exactly once. The raw token cannot be recovered afterwards from the
   * stored record (see {@link #get(String)}).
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
    String hashedToken = hashToken(token);
    if (sessionStore.findBySessionId(hashedToken).isPresent()) {
      throw new IllegalStateException("duplicate session token: " + hashedToken);
    }
    SessionRecord created =
        new SessionRecord(hashedToken, subjectRef, now, now.plus(ttl), false, tenantId);
    sessionStore.save(created);
    return withSessionId(created, token);
  }

  /**
   * Returns whether {@code rawToken} identifies a currently valid session at {@code now}.
   *
   * <p>{@code rawToken} is the raw credential as returned (once) by {@link #createSession} or
   * {@link #rotate}; it is hashed and looked up by digest, so the {@code sessionId} of a stored
   * record from {@link #get(String)} is not accepted here. Returns {@code false} — never throws —
   * when {@code rawToken} is null/blank or unknown, the session is revoked, {@code now} is null,
   * {@code now} is not strictly before the expiry instant, or the identity port no longer
   * authenticates the session's subject.
   */
  public boolean validate(String rawToken, Instant now) {
    if (rawToken == null || rawToken.isBlank() || now == null) {
      return false;
    }
    SessionRecord record = sessionStore.findBySessionId(hashToken(rawToken)).orElse(null);
    if (record == null || record.revoked() || !now.isBefore(record.expiresAt())) {
      return false;
    }
    return identityPort.authenticate(record.subjectRef());
  }

  /**
   * Rotates a valid session (identified by its raw token) onto a fresh supplier token, preserving
   * its absolute expiry.
   *
   * <p>An invalid session (see {@link #validate(String, Instant)}) is rejected with {@link
   * IllegalStateException} and nothing changes. A null/blank or colliding supplier token is
   * likewise rejected with {@link IllegalStateException} and the old session is left unchanged; a
   * collision means the new token's SHA-256 digest is already present (which includes the current
   * token's own digest). On success the old stored record is marked revoked and the new record is
   * stored — under the new token's digest, with the same subject and tenant, {@code createdAt} set
   * to {@code now}, and the old record's {@code expiresAt}. The returned record is a copy carrying
   * the raw new token in {@code sessionId}, so the caller receives the new usable credential
   * exactly once.
   */
  public SessionRecord rotate(String rawToken, Instant now) {
    if (!validate(rawToken, now)) {
      throw new IllegalStateException("session is not valid for rotation: " + rawToken);
    }
    String hashedCurrentToken = hashToken(rawToken);
    SessionRecord current =
        sessionStore
            .findBySessionId(hashedCurrentToken)
            .orElseThrow(
                () -> new IllegalStateException("session is not valid for rotation: " + rawToken));
    String newToken = requireToken();
    String hashedNewToken = hashToken(newToken);
    if (sessionStore.findBySessionId(hashedNewToken).isPresent()) {
      throw new IllegalStateException("duplicate session token: " + hashedNewToken);
    }
    sessionStore.save(current.withRevoked());
    SessionRecord rotated =
        new SessionRecord(
            hashedNewToken,
            current.subjectRef(),
            now,
            current.expiresAt(),
            false,
            current.tenantId());
    sessionStore.save(rotated);
    return withSessionId(rotated, newToken);
  }

  /**
   * Revokes the session identified by {@code rawToken} (looked up by its SHA-256 digest). Unknown
   * tokens raise {@link IllegalArgumentException}; logging out an already-revoked session returns
   * its record unchanged (idempotent). The returned record is the stored record, so its {@code
   * sessionId} is the token digest, not the raw token.
   */
  public SessionRecord logout(String rawToken) {
    SessionRecord current = requireRecord(rawToken);
    if (current.revoked()) {
      return current;
    }
    SessionRecord revoked = current.withRevoked();
    sessionStore.save(revoked);
    return revoked;
  }

  /**
   * Returns the stored record for {@code rawToken} (looked up by its SHA-256 digest); unknown
   * tokens raise {@link IllegalArgumentException}. The returned record's {@code sessionId} is the
   * token's digest, not the raw token — the raw token is available only from the return value of
   * {@link #createSession} / {@link #rotate} and cannot be recovered here.
   */
  public SessionRecord get(String rawToken) {
    return requireRecord(rawToken);
  }

  private SessionRecord requireRecord(String rawToken) {
    requireNonBlank(rawToken, "sessionId");
    return sessionStore
        .findBySessionId(hashToken(rawToken))
        .orElseThrow(() -> new IllegalArgumentException("unknown sessionId: " + rawToken));
  }

  private String requireToken() {
    String token = tokenSupplier.get();
    if (token == null || token.isBlank()) {
      throw new IllegalStateException("token supplier produced no token");
    }
    return token;
  }

  /** Returns the lowercase SHA-256 hex digest of {@code raw}; the only form ever stored. */
  private static String hashToken(String raw) {
    try {
      MessageDigest digest = MessageDigest.getInstance("SHA-256");
      return HexFormat.of().formatHex(digest.digest(raw.getBytes(StandardCharsets.UTF_8)));
    } catch (NoSuchAlgorithmException e) {
      throw new IllegalStateException("SHA-256 unavailable", e);
    }
  }

  /** Returns a copy of {@code record} with {@code sessionId} replaced (raw-token return copies). */
  private static SessionRecord withSessionId(SessionRecord record, String sessionId) {
    return new SessionRecord(
        sessionId,
        record.subjectRef(),
        record.createdAt(),
        record.expiresAt(),
        record.revoked(),
        record.tenantId());
  }

  private static void requireNonBlank(String value, String fieldName) {
    if (value == null || value.isBlank()) {
      throw new IllegalArgumentException(fieldName + " must not be null or blank");
    }
  }
}
