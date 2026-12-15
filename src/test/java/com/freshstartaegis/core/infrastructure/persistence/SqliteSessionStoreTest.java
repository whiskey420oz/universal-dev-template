package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.AllowAllIdentityPort;
import com.freshstartaegis.core.application.SessionService;
import com.freshstartaegis.core.domain.SessionRecord;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.time.Duration;
import java.time.Instant;
import java.util.HexFormat;
import java.util.Optional;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

/**
 * SQLite session store: field round-trip keyed by token digest, upsert-in-place, fail-closed
 * null/blank lookups and deletion, close/reopen persistence, session survival across a {@code
 * SessionService} restart (the stored {@code sessionId} is the SHA-256 digest, never the raw
 * token), and revocation persistence across a restart. Synthetic tokens only.
 */
class SqliteSessionStoreTest {

  @TempDir Path dir;

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");
  private static final Duration TTL = Duration.ofMinutes(30);

  @Test
  void saveAndFindBySessionIdRoundTripAllFields() {
    SessionRecord maximal = maximalRecord();
    SessionRecord minimal =
        new SessionRecord(sha256Hex("tok-minimal"), null, null, null, false, null);
    try (SqliteSessionStore store = new SqliteSessionStore(dir.resolve("sessions.db"))) {
      Assertions.assertEquals(maximal, store.save(maximal));
      Assertions.assertEquals(minimal, store.save(minimal));

      SessionRecord found = store.findBySessionId(maximal.sessionId()).orElseThrow();
      Assertions.assertEquals(maximal, found);
      // The digest id is preserved verbatim: the store keys and returns records by digest.
      Assertions.assertEquals(sha256Hex("tok-maximal"), found.sessionId());
      Assertions.assertEquals("admin", found.subjectRef());
      Assertions.assertEquals(Instant.parse("2026-12-15T00:00:00.123456789Z"), found.createdAt());
      Assertions.assertEquals(Instant.parse("2026-12-15T00:30:00.987654321Z"), found.expiresAt());
      Assertions.assertTrue(found.revoked());
      Assertions.assertEquals("tenant-a", found.tenantId());

      // Null subject/instants/tenant round-trip as nulls.
      Assertions.assertEquals(minimal, store.findBySessionId(minimal.sessionId()).orElseThrow());
      Assertions.assertTrue(store.findBySessionId(sha256Hex("missing")).isEmpty());
      Assertions.assertThrows(IllegalArgumentException.class, () -> store.save(null));
    }
  }

  @Test
  void saveReplacesExistingRecordUnderSameDigest() {
    SessionRecord original =
        new SessionRecord(sha256Hex("tok-1"), "admin", AT, AT.plus(TTL), false, "tenant-a");
    try (SqliteSessionStore store = new SqliteSessionStore(dir.resolve("sessions.db"))) {
      store.save(original);

      SessionRecord revoked = original.withRevoked();
      Assertions.assertEquals(revoked, store.save(revoked));
      Assertions.assertEquals(revoked, store.findBySessionId(original.sessionId()).orElseThrow());

      SessionRecord replaced =
          new SessionRecord(
              original.sessionId(), "operator", AT.plusSeconds(5), AT.plus(TTL), false, "tenant-b");
      Assertions.assertEquals(replaced, store.save(replaced));
      Assertions.assertEquals(replaced, store.findBySessionId(original.sessionId()).orElseThrow());
    }
  }

  @Test
  void nullAndBlankLookupsFailClosedAndDeleteRemoves() {
    SessionRecord stored =
        new SessionRecord(sha256Hex("tok-1"), "admin", AT, AT.plus(TTL), false, "tenant-a");
    try (SqliteSessionStore store = new SqliteSessionStore(dir.resolve("sessions.db"))) {
      store.save(stored);

      Assertions.assertTrue(store.findBySessionId(null).isEmpty());
      Assertions.assertTrue(store.findBySessionId("").isEmpty());
      Assertions.assertTrue(store.findBySessionId(" ").isEmpty());

      // Blank/null deletes remove nothing; the stored record is untouched.
      Assertions.assertTrue(store.deleteBySessionId(null).isEmpty());
      Assertions.assertTrue(store.deleteBySessionId("").isEmpty());
      Assertions.assertTrue(store.deleteBySessionId(" ").isEmpty());
      Assertions.assertTrue(store.deleteBySessionId(sha256Hex("missing")).isEmpty());
      Assertions.assertEquals(stored, store.findBySessionId(stored.sessionId()).orElseThrow());

      Assertions.assertEquals(Optional.of(stored), store.deleteBySessionId(stored.sessionId()));
      Assertions.assertTrue(store.findBySessionId(stored.sessionId()).isEmpty());
      Assertions.assertTrue(store.deleteBySessionId(stored.sessionId()).isEmpty());
    }
  }

  @Test
  void closeAndReopenPreservesStoredSessions() {
    Path dbFile = dir.resolve("sessions.db");
    SessionRecord stored = maximalRecord();
    SqliteSessionStore firstStore = new SqliteSessionStore(dbFile);
    firstStore.save(stored);
    firstStore.close();
    firstStore.close();
    try (SqliteSessionStore reopened = new SqliteSessionStore(dbFile)) {
      Assertions.assertEquals(stored, reopened.findBySessionId(stored.sessionId()).orElseThrow());
    }
  }

  @Test
  void sessionSurvivesServiceRestartStoredByDigestNotRawToken() throws IOException {
    Path dbFile = dir.resolve("nested/sessions.db");
    String rawToken = "raw-token-A1B2C3-never-stored-9f8e7d";
    String expectedDigest = sha256Hex(rawToken);
    SqliteSessionStore firstStore = new SqliteSessionStore(dbFile);
    SessionRecord created;
    try {
      SessionService firstService =
          new SessionService(new AllowAllIdentityPort(), () -> rawToken, firstStore);
      created = firstService.createSession("admin", "tenant-a", AT, TTL);
    } finally {
      firstStore.close();
    }
    // createSession returns the raw supplier token exactly once, in the returned copy only.
    Assertions.assertEquals(rawToken, created.sessionId());

    // The raw token's bytes appear nowhere in the database file (or its WAL sidecar, if the
    // clean close left one): the service only ever handed the store the digest record. The
    // digest's presence is asserted too, so the scan is proven to cover the stored content.
    String databaseText = readDatabaseText(dbFile);
    Assertions.assertFalse(databaseText.contains(rawToken));
    Assertions.assertTrue(databaseText.contains(expectedDigest), "digest missing from database");

    try (SqliteSessionStore reopened = new SqliteSessionStore(dbFile)) {
      SessionService secondService =
          new SessionService(new AllowAllIdentityPort(), () -> "tok-after-restart", reopened);

      Assertions.assertTrue(secondService.validate(rawToken, AT.plusSeconds(1)));
      SessionRecord stored = secondService.get(rawToken);
      Assertions.assertEquals(expectedDigest, stored.sessionId());
      Assertions.assertNotEquals(rawToken, stored.sessionId());
      Assertions.assertEquals("admin", stored.subjectRef());
      Assertions.assertEquals(AT, stored.createdAt());
      Assertions.assertEquals(AT.plus(TTL), stored.expiresAt());
      Assertions.assertFalse(stored.revoked());
      Assertions.assertEquals("tenant-a", stored.tenantId());
      // The stored digest is not itself a usable credential.
      Assertions.assertFalse(secondService.validate(expectedDigest, AT.plusSeconds(1)));
      Assertions.assertThrows(
          IllegalArgumentException.class, () -> secondService.get(expectedDigest));
    }
  }

  @Test
  void revokedSessionStaysRevokedAcrossServiceRestart() {
    Path dbFile = dir.resolve("sessions.db");
    String rawToken = "raw-token-revoked-B4C5D6";
    SqliteSessionStore firstStore = new SqliteSessionStore(dbFile);
    try {
      SessionService firstService =
          new SessionService(new AllowAllIdentityPort(), () -> rawToken, firstStore);
      firstService.createSession("admin", "tenant-a", AT, TTL);
      SessionRecord loggedOut = firstService.logout(rawToken);
      Assertions.assertTrue(loggedOut.revoked());
      Assertions.assertEquals(sha256Hex(rawToken), loggedOut.sessionId());
    } finally {
      firstStore.close();
    }

    try (SqliteSessionStore reopened = new SqliteSessionStore(dbFile)) {
      SessionService secondService =
          new SessionService(new AllowAllIdentityPort(), () -> "tok-after-restart", reopened);

      // The revocation persisted: the session does not validate after the restart, and the
      // stored record still shows the digest id with the revoked flag set.
      Assertions.assertFalse(secondService.validate(rawToken, AT.plusSeconds(1)));
      SessionRecord stored = secondService.get(rawToken);
      Assertions.assertTrue(stored.revoked());
      Assertions.assertEquals(sha256Hex(rawToken), stored.sessionId());
      Assertions.assertNotEquals(rawToken, stored.sessionId());
    }
  }

  @Test
  void constructorRejectsNullDbFile() {
    Assertions.assertThrows(IllegalArgumentException.class, () -> new SqliteSessionStore(null));
  }

  /**
   * Reads the database file plus its WAL sidecar when present (a clean close usually removes it).
   */
  private static String readDatabaseText(Path dbFile) throws IOException {
    StringBuilder text =
        new StringBuilder(new String(Files.readAllBytes(dbFile), StandardCharsets.UTF_8));
    Path walFile = dbFile.resolveSibling(dbFile.getFileName() + "-wal");
    if (Files.exists(walFile)) {
      text.append(new String(Files.readAllBytes(walFile), StandardCharsets.UTF_8));
    }
    return text.toString();
  }

  private static SessionRecord maximalRecord() {
    return new SessionRecord(
        sha256Hex("tok-maximal"),
        "admin",
        Instant.parse("2026-12-15T00:00:00.123456789Z"),
        Instant.parse("2026-12-15T00:30:00.987654321Z"),
        true,
        "tenant-a");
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
