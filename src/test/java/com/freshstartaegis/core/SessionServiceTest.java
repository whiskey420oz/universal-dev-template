package com.freshstartaegis.core;

import com.freshstartaegis.core.application.SessionService;
import com.freshstartaegis.core.domain.IdentityPort;
import com.freshstartaegis.core.domain.SessionRecord;
import com.freshstartaegis.core.infrastructure.stubs.InMemorySessionStore;
import com.freshstartaegis.core.infrastructure.stubs.StubIdentityPort;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.time.Duration;
import java.time.Instant;
import java.util.HexFormat;
import java.util.Iterator;
import java.util.List;
import java.util.function.Supplier;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

/**
 * ST-2 session/token shapes (RL05 section 7): server-generated ids only (fixation), expiry
 * boundary, revocation/logout, rotation, and authentication denial. Synthetic tokens only.
 *
 * <p>Token-at-rest semantics: {@code createSession}/{@code rotate} return the raw supplier token
 * exactly once in {@code sessionId}; the stored record (returned by {@code get}/{@code logout})
 * carries only its lowercase SHA-256 hex digest in {@code sessionId}.
 */
class SessionServiceTest {

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");
  private static final Duration TTL = Duration.ofMinutes(30);

  /** Mutable fake used to prove {@code validate} re-authenticates on every call (S5). */
  private static final class MutableIdentityPort implements IdentityPort {

    private boolean allowed = true;

    @Override
    public boolean authenticate(String subjectRef) {
      return allowed;
    }

    @Override
    public boolean authorize(String subjectRef, String action) {
      return allowed;
    }
  }

  @Test
  void createAndValidateHappyPathUsesSupplierToken() {
    SessionService service =
        new SessionService(
            new AllowAllIdentityPort(),
            tokenSequence("tok-1", "tok-2"),
            new InMemorySessionStore());

    SessionRecord created = service.createSession("admin", "tenant-a", AT, TTL);

    // createSession returns the raw supplier token exactly once.
    Assertions.assertEquals("tok-1", created.sessionId());
    Assertions.assertEquals("admin", created.subjectRef());
    Assertions.assertEquals(AT, created.createdAt());
    Assertions.assertEquals(AT.plus(TTL), created.expiresAt());
    Assertions.assertFalse(created.revoked());
    // get returns the stored record, whose sessionId is the SHA-256 digest, not the raw token.
    SessionRecord stored = service.get("tok-1");
    Assertions.assertEquals(sha256Hex("tok-1"), stored.sessionId());
    Assertions.assertNotEquals("tok-1", stored.sessionId());
    Assertions.assertNotEquals(created, stored);
    Assertions.assertEquals(created.subjectRef(), stored.subjectRef());
    Assertions.assertEquals(created.createdAt(), stored.createdAt());
    Assertions.assertEquals(created.expiresAt(), stored.expiresAt());
    Assertions.assertEquals(created.revoked(), stored.revoked());
    Assertions.assertEquals(created.tenantId(), stored.tenantId());
    Assertions.assertTrue(service.validate("tok-1", AT));
    Assertions.assertTrue(service.validate("tok-1", AT.plus(TTL).minusSeconds(1)));
  }

  @Test
  void storedRecordHoldsSha256HashNotRawToken() {
    SessionService service =
        new SessionService(
            new AllowAllIdentityPort(), tokenSequence("tok-1"), new InMemorySessionStore());

    SessionRecord created = service.createSession("admin", "tenant-a", AT, TTL);

    // The returned copy carries the raw token; the stored record never does.
    Assertions.assertEquals("tok-1", created.sessionId());
    SessionRecord stored = service.get("tok-1");
    String expectedHash = sha256Hex("tok-1");
    Assertions.assertEquals(expectedHash, stored.sessionId());
    Assertions.assertNotEquals("tok-1", stored.sessionId());
    Assertions.assertFalse(stored.toString().contains("tok-1"));
    // The digest itself is not a usable credential (it would be hashed again and miss).
    Assertions.assertFalse(service.validate(expectedHash, AT));
    Assertions.assertThrows(IllegalArgumentException.class, () -> service.get(expectedHash));
  }

  @Test
  void fixationAttackerFixedIdIsInvalidAndCreatedIdComesFromSupplier() {
    SessionService service =
        new SessionService(
            new AllowAllIdentityPort(),
            tokenSequence("tok-1", "tok-2"),
            new InMemorySessionStore());

    // There is no create/validate surface accepting a client-supplied token: an
    // attacker-chosen id simply does not exist.
    Assertions.assertFalse(service.validate("attacker-fixed", AT));

    SessionRecord created = service.createSession("admin", "tenant-a", AT, TTL);

    Assertions.assertEquals("tok-1", created.sessionId());
    Assertions.assertFalse(service.validate("attacker-fixed", AT));
    Assertions.assertTrue(service.validate(created.sessionId(), AT));
  }

  @Test
  void expiryInstantItselfIsInvalid() {
    SessionService service =
        new SessionService(
            new AllowAllIdentityPort(), tokenSequence("tok-1"), new InMemorySessionStore());
    SessionRecord created = service.createSession("admin", "tenant-a", AT, TTL);

    Assertions.assertTrue(service.validate("tok-1", created.expiresAt().minusSeconds(1)));
    Assertions.assertFalse(service.validate("tok-1", created.expiresAt()));
    Assertions.assertFalse(service.validate("tok-1", created.expiresAt().plusSeconds(1)));
  }

  @Test
  void validateNeverThrowsForBlankUnknownOrNullNow() {
    SessionService service =
        new SessionService(
            new AllowAllIdentityPort(), tokenSequence("tok-1"), new InMemorySessionStore());
    service.createSession("admin", "tenant-a", AT, TTL);

    Assertions.assertFalse(service.validate(null, AT));
    Assertions.assertFalse(service.validate("  ", AT));
    Assertions.assertFalse(service.validate("missing", AT));
    Assertions.assertFalse(service.validate("tok-1", null));
  }

  @Test
  void validateRechecksAuthenticationOnEveryCall() {
    MutableIdentityPort identity = new MutableIdentityPort();
    SessionService service =
        new SessionService(identity, tokenSequence("tok-1"), new InMemorySessionStore());
    service.createSession("admin", "tenant-a", AT, TTL);
    Assertions.assertTrue(service.validate("tok-1", AT.plusSeconds(1)));

    identity.allowed = false;
    Assertions.assertFalse(service.validate("tok-1", AT.plusSeconds(2)));

    identity.allowed = true;
    Assertions.assertTrue(service.validate("tok-1", AT.plusSeconds(3)));
  }

  @Test
  void logoutRevokesAndIsIdempotent() {
    SessionService service =
        new SessionService(
            new AllowAllIdentityPort(), tokenSequence("tok-1"), new InMemorySessionStore());
    service.createSession("admin", "tenant-a", AT, TTL);

    SessionRecord loggedOut = service.logout("tok-1");

    // logout returns the stored record: hashed sessionId, never the raw token.
    Assertions.assertEquals(sha256Hex("tok-1"), loggedOut.sessionId());
    Assertions.assertNotEquals("tok-1", loggedOut.sessionId());
    Assertions.assertTrue(loggedOut.revoked());
    Assertions.assertFalse(service.validate("tok-1", AT.plusSeconds(1)));
    Assertions.assertEquals(loggedOut, service.get("tok-1"));

    SessionRecord again = service.logout("tok-1");

    Assertions.assertEquals(loggedOut, again);
    Assertions.assertTrue(again.revoked());
    Assertions.assertFalse(service.validate("tok-1", AT.plusSeconds(2)));
  }

  @Test
  void rotateRevokesOldPreservesSubjectAndAbsoluteExpiry() {
    SessionService service =
        new SessionService(
            new AllowAllIdentityPort(),
            tokenSequence("tok-1", "tok-2"),
            new InMemorySessionStore());
    SessionRecord old = service.createSession("admin", "tenant-a", AT, TTL);
    Instant rotateAt = AT.plus(Duration.ofMinutes(10));

    SessionRecord rotated = service.rotate("tok-1", rotateAt);

    Assertions.assertEquals("tok-2", rotated.sessionId());
    Assertions.assertEquals("admin", rotated.subjectRef());
    Assertions.assertEquals(rotateAt, rotated.createdAt());
    Assertions.assertEquals(old.expiresAt(), rotated.expiresAt());
    Assertions.assertFalse(rotated.revoked());
    Assertions.assertTrue(service.get("tok-1").revoked());
    Assertions.assertFalse(service.validate("tok-1", rotateAt));
    Assertions.assertTrue(service.validate("tok-2", rotateAt));
    // Stored records hold digests only; rotate returns the raw new token exactly once.
    Assertions.assertEquals(sha256Hex("tok-1"), service.get("tok-1").sessionId());
    Assertions.assertEquals(sha256Hex("tok-2"), service.get("tok-2").sessionId());
    Assertions.assertNotEquals("tok-2", service.get("tok-2").sessionId());
    Assertions.assertFalse(service.get("tok-2").toString().contains("tok-2"));
    Assertions.assertFalse(service.validate(service.get("tok-2").sessionId(), rotateAt));
  }

  @Test
  void rotateExpiredSessionIsRejectedAndLeavesRecordUnchanged() {
    SessionService service =
        new SessionService(
            new AllowAllIdentityPort(),
            tokenSequence("tok-1", "tok-2"),
            new InMemorySessionStore());
    SessionRecord created = service.createSession("admin", "tenant-a", AT, TTL);

    Assertions.assertThrows(
        IllegalStateException.class, () -> service.rotate("tok-1", created.expiresAt()));
    Assertions.assertThrows(
        IllegalStateException.class,
        () -> service.rotate("tok-1", created.expiresAt().plusSeconds(1)));
    Assertions.assertFalse(service.get("tok-1").revoked());
    Assertions.assertFalse(service.validate("tok-1", created.expiresAt().plusSeconds(1)));
  }

  @Test
  void rotateUnknownOrRevokedSessionIsRejected() {
    SessionService service =
        new SessionService(
            new AllowAllIdentityPort(),
            tokenSequence("tok-1", "tok-2"),
            new InMemorySessionStore());

    Assertions.assertThrows(IllegalStateException.class, () -> service.rotate("missing", AT));
    Assertions.assertThrows(IllegalStateException.class, () -> service.rotate(null, AT));

    service.createSession("admin", "tenant-a", AT, TTL);
    service.logout("tok-1");
    Assertions.assertThrows(
        IllegalStateException.class, () -> service.rotate("tok-1", AT.plusSeconds(1)));
  }

  @Test
  void rotateDuplicateTokenLeavesOldSessionUnchanged() {
    SessionService service =
        new SessionService(
            new AllowAllIdentityPort(),
            tokenSequence("tok-1", "tok-1"),
            new InMemorySessionStore());
    service.createSession("admin", "tenant-a", AT, TTL);

    Assertions.assertThrows(
        IllegalStateException.class, () -> service.rotate("tok-1", AT.plusSeconds(1)));

    Assertions.assertFalse(service.get("tok-1").revoked());
    Assertions.assertTrue(service.validate("tok-1", AT.plusSeconds(1)));
  }

  @Test
  void deniedAuthenticationCreateThrowsAndStoresNothing() {
    SessionService service =
        new SessionService(
            new StubIdentityPort(), tokenSequence("tok-1", "tok-2"), new InMemorySessionStore());

    IllegalStateException thrown =
        Assertions.assertThrows(
            IllegalStateException.class, () -> service.createSession("admin", "tenant-a", AT, TTL));

    Assertions.assertEquals("authentication denied", thrown.getMessage());
    Assertions.assertFalse(service.validate("tok-1", AT));
    Assertions.assertThrows(IllegalArgumentException.class, () -> service.get("tok-1"));
  }

  @Test
  void blankSubjectNullNowAndNonPositiveTtlAreIllegalArgument() {
    SessionService service =
        new SessionService(
            new AllowAllIdentityPort(), tokenSequence("tok-1"), new InMemorySessionStore());

    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.createSession(null, "tenant-a", AT, TTL));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.createSession("  ", "tenant-a", AT, TTL));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.createSession("admin", "tenant-a", null, TTL));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.createSession("admin", null, AT, TTL));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.createSession("admin", "  ", AT, TTL));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.createSession("admin", "tenant-a", AT, null));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.createSession("admin", "tenant-a", AT, Duration.ZERO));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.createSession("admin", "tenant-a", AT, Duration.ofSeconds(-1)));
    Assertions.assertFalse(service.validate("tok-1", AT));
  }

  @Test
  void duplicateTokenFromSupplierIsIllegalState() {
    SessionService service =
        new SessionService(
            new AllowAllIdentityPort(),
            tokenSequence("tok-1", "tok-1"),
            new InMemorySessionStore());
    service.createSession("admin", "tenant-a", AT, TTL);

    Assertions.assertThrows(
        IllegalStateException.class, () -> service.createSession("admin", "tenant-a", AT, TTL));
    Assertions.assertTrue(service.validate("tok-1", AT));
  }

  @Test
  void blankOrNullTokenFromSupplierIsIllegalState() {
    SessionService blankService =
        new SessionService(new AllowAllIdentityPort(), () -> "  ", new InMemorySessionStore());
    IllegalStateException blankThrown =
        Assertions.assertThrows(
            IllegalStateException.class,
            () -> blankService.createSession("admin", "tenant-a", AT, TTL));
    Assertions.assertEquals("token supplier produced no token", blankThrown.getMessage());

    SessionService nullService =
        new SessionService(new AllowAllIdentityPort(), () -> null, new InMemorySessionStore());
    Assertions.assertThrows(
        IllegalStateException.class, () -> nullService.createSession("admin", "tenant-a", AT, TTL));
  }

  @Test
  void unknownGetAndLogoutAreIllegalArgument() {
    SessionService service =
        new SessionService(
            new AllowAllIdentityPort(), tokenSequence("tok-1"), new InMemorySessionStore());

    Assertions.assertThrows(IllegalArgumentException.class, () -> service.get("missing"));
    Assertions.assertThrows(IllegalArgumentException.class, () -> service.get(null));
    Assertions.assertThrows(IllegalArgumentException.class, () -> service.get("  "));
    Assertions.assertThrows(IllegalArgumentException.class, () -> service.logout("missing"));
    Assertions.assertThrows(IllegalArgumentException.class, () -> service.logout(null));
  }

  @Test
  void nullConstructorArgumentsAreIllegalArgument() {
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new SessionService(null, tokenSequence("tok-1"), new InMemorySessionStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new SessionService(new AllowAllIdentityPort(), null, new InMemorySessionStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new SessionService(new AllowAllIdentityPort(), tokenSequence("tok-1"), null));
  }

  private static Supplier<String> tokenSequence(String... tokens) {
    Iterator<String> iterator = List.of(tokens).iterator();
    return () -> iterator.hasNext() ? iterator.next() : null;
  }

  /** Independently computes the lowercase SHA-256 hex digest (not via {@code SessionService}). */
  private static String sha256Hex(String raw) {
    try {
      MessageDigest digest = MessageDigest.getInstance("SHA-256");
      return HexFormat.of().formatHex(digest.digest(raw.getBytes(StandardCharsets.UTF_8)));
    } catch (NoSuchAlgorithmException e) {
      throw new AssertionError(e);
    }
  }
}
