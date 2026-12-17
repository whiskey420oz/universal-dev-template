package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.AllowAllIdentityPort;
import com.freshstartaegis.core.application.OutboxService;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.FlushStats;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.OutboxRecord;
import com.freshstartaegis.core.domain.OutboxState;
import com.freshstartaegis.core.infrastructure.adapters.http.HttpTransport;
import java.nio.file.Path;
import java.sql.SQLException;
import java.time.Instant;
import java.util.ArrayList;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

/**
 * SQLite outbox store: field round-trip, update-in-place, tenant/state filtering in insertion
 * order, the {@code UNIQUE(tenant_id, event_id)} constraint surfacing as {@link
 * IllegalStateException}, close/reopen persistence, and queue survival across a service restart.
 */
class SqliteOutboxStoreTest {

  @TempDir Path dir;

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");

  /** Records every call and always acknowledges with {@code {}}. */
  private static final class SuccessTransport implements HttpTransport {

    private final List<String> methods = new ArrayList<>();
    private final List<String> uris = new ArrayList<>();
    private final List<String> bodies = new ArrayList<>();

    @Override
    public String send(String method, String uri, String body) {
      methods.add(method);
      uris.add(uri);
      bodies.add(body);
      return "{}";
    }

    private int calls() {
      return methods.size();
    }
  }

  @Test
  void insertFindByTenantAndEventAndFindByMessageIdRoundTripAllFields() {
    OutboxRecord maximal = maximalRecord();
    OutboxRecord minimal =
        new OutboxRecord(
            "outbox-8", "tenant-b", "evt-min", null, OutboxState.QUEUED, 0, null, null, null);
    try (SqliteOutboxStore store = new SqliteOutboxStore(dir.resolve("outbox.db"))) {
      Assertions.assertEquals(maximal, store.insert(maximal));
      Assertions.assertEquals(minimal, store.insert(minimal));

      OutboxRecord byTenantAndEvent =
          store.findByTenantAndEvent("tenant-a", "evt-max").orElseThrow();
      Assertions.assertEquals(maximal, byTenantAndEvent);
      Assertions.assertEquals("outbox-7", byTenantAndEvent.messageId());
      Assertions.assertEquals("tenant-a", byTenantAndEvent.tenantId());
      Assertions.assertEquals("evt-max", byTenantAndEvent.eventId());
      Assertions.assertEquals("{\"eventId\":\"evt-max\"}", byTenantAndEvent.payloadJson());
      Assertions.assertEquals(OutboxState.DEAD, byTenantAndEvent.state());
      Assertions.assertEquals(3, byTenantAndEvent.attempts());
      Assertions.assertEquals("http 500", byTenantAndEvent.lastError());
      Assertions.assertEquals(
          Instant.parse("2026-12-15T00:00:00.123456789Z"), byTenantAndEvent.enqueuedAt());
      Assertions.assertEquals(
          Instant.parse("2026-12-15T00:00:01.987654321Z"), byTenantAndEvent.updatedAt());

      Assertions.assertEquals(maximal, store.findByMessageId("outbox-7").orElseThrow());
      Assertions.assertEquals(minimal, store.findByMessageId("outbox-8").orElseThrow());
      Assertions.assertEquals(
          minimal, store.findByTenantAndEvent("tenant-b", "evt-min").orElseThrow());

      // Exact lookup: same event id under another tenant, unknown ids and nulls miss.
      Assertions.assertTrue(store.findByTenantAndEvent("tenant-b", "evt-max").isEmpty());
      Assertions.assertTrue(store.findByTenantAndEvent("tenant-a", "evt-missing").isEmpty());
      Assertions.assertTrue(store.findByTenantAndEvent(null, "evt-max").isEmpty());
      Assertions.assertTrue(store.findByTenantAndEvent("tenant-a", null).isEmpty());
      Assertions.assertTrue(store.findByMessageId("missing").isEmpty());
      Assertions.assertTrue(store.findByMessageId(null).isEmpty());
      Assertions.assertEquals(2, store.countAll());
    }
  }

  @Test
  void updatePersistsStateAttemptsAndLastError() {
    OutboxRecord queued = record("outbox-1", "tenant-a", "evt-1", OutboxState.QUEUED, 0, null);
    try (SqliteOutboxStore store = new SqliteOutboxStore(dir.resolve("outbox.db"))) {
      store.insert(queued);
      OutboxRecord updated = queued.withState(OutboxState.DEAD, 3, "http 500", AT.plusSeconds(30));
      store.update(updated);

      OutboxRecord found = store.findByMessageId("outbox-1").orElseThrow();
      Assertions.assertEquals(updated, found);
      Assertions.assertEquals(OutboxState.DEAD, found.state());
      Assertions.assertEquals(3, found.attempts());
      Assertions.assertEquals("http 500", found.lastError());
      Assertions.assertEquals(AT.plusSeconds(30), found.updatedAt());
      // Identity, payload and enqueue instant are preserved by withState.
      Assertions.assertEquals(queued.payloadJson(), found.payloadJson());
      Assertions.assertEquals(queued.enqueuedAt(), found.enqueuedAt());
      Assertions.assertEquals(1, store.countAll());

      IllegalArgumentException unknown =
          Assertions.assertThrows(
              IllegalArgumentException.class,
              () ->
                  store.update(record("missing", "tenant-a", "evt-2", OutboxState.SENT, 0, null)));
      Assertions.assertEquals("unknown messageId: missing", unknown.getMessage());
      Assertions.assertEquals(1, store.countAll());
    }
  }

  @Test
  void findByTenantAndStateAndFindByStateFilterInInsertionOrder() {
    OutboxRecord a1 = record("outbox-1", "tenant-a", "evt-1", OutboxState.QUEUED, 0, null);
    OutboxRecord b1 = record("outbox-2", "tenant-b", "evt-1", OutboxState.QUEUED, 0, null);
    OutboxRecord a2 = record("outbox-3", "tenant-a", "evt-2", OutboxState.DEAD, 3, "http 500");
    OutboxRecord a3 = record("outbox-4", "tenant-a", "evt-3", OutboxState.QUEUED, 1, "http 500");
    OutboxRecord b2 = record("outbox-5", "tenant-b", "evt-2", OutboxState.DEAD, 3, "http 500");
    try (SqliteOutboxStore store = new SqliteOutboxStore(dir.resolve("outbox.db"))) {
      store.insert(a1);
      store.insert(b1);
      store.insert(a2);
      store.insert(a3);
      store.insert(b2);

      Assertions.assertEquals(
          List.of(a1, a3), store.findByTenantAndState("tenant-a", OutboxState.QUEUED));
      Assertions.assertEquals(
          List.of(a2), store.findByTenantAndState("tenant-a", OutboxState.DEAD));
      Assertions.assertEquals(
          List.of(b1), store.findByTenantAndState("tenant-b", OutboxState.QUEUED));
      Assertions.assertEquals(List.of(a1, b1, a3), store.findByState(OutboxState.QUEUED));
      Assertions.assertEquals(List.of(a2, b2), store.findByState(OutboxState.DEAD));
      Assertions.assertEquals(List.of(), store.findByState(OutboxState.SENT));
      Assertions.assertEquals(List.of(), store.findByTenantAndState("tenant-a", OutboxState.SENT));
      Assertions.assertEquals(5, store.countAll());

      // Fail-closed: a null/blank tenant (or a null state) matches nothing.
      Assertions.assertEquals(List.of(), store.findByTenantAndState(null, OutboxState.QUEUED));
      Assertions.assertEquals(List.of(), store.findByTenantAndState(" ", OutboxState.QUEUED));
      Assertions.assertEquals(List.of(), store.findByTenantAndState("tenant-a", null));
      Assertions.assertEquals(List.of(), store.findByState(null));

      // Update replaces in place: a1 becoming SENT keeps its insertion-order position.
      OutboxRecord a1Sent = a1.withState(OutboxState.SENT, 0, null, AT.plusSeconds(60));
      store.update(a1Sent);
      Assertions.assertEquals(List.of(a1Sent), store.findByState(OutboxState.SENT));
      Assertions.assertEquals(List.of(b1, a3), store.findByState(OutboxState.QUEUED));
      Assertions.assertEquals(
          List.of(a3), store.findByTenantAndState("tenant-a", OutboxState.QUEUED));
      Assertions.assertEquals(5, store.countAll());
    }
  }

  @Test
  void duplicateTenantAndEventInsertViolatesUniqueConstraint() {
    try (SqliteOutboxStore store = new SqliteOutboxStore(dir.resolve("outbox.db"))) {
      store.insert(record("outbox-1", "tenant-a", "evt-1", OutboxState.QUEUED, 0, null));

      // Direct duplicate insert (a different message id, same tenant/event): the SQLite
      // UNIQUE(tenant_id, event_id) violation surfaces as IllegalStateException wrapping the
      // SQLException, exactly as SqliteOutboxStore documents.
      IllegalStateException thrown =
          Assertions.assertThrows(
              IllegalStateException.class,
              () ->
                  store.insert(
                      record("outbox-2", "tenant-a", "evt-1", OutboxState.QUEUED, 0, null)));
      Assertions.assertTrue(
          thrown.getCause() instanceof SQLException, String.valueOf(thrown.getCause()));
      Assertions.assertEquals(1, store.countAll());

      // A duplicate message id under a different event id violates UNIQUE(message_id) likewise.
      Assertions.assertThrows(
          IllegalStateException.class,
          () -> store.insert(record("outbox-1", "tenant-a", "evt-2", OutboxState.QUEUED, 0, null)));
      Assertions.assertEquals(1, store.countAll());

      // The same event id under a different tenant is a different record: allowed.
      store.insert(record("outbox-3", "tenant-b", "evt-1", OutboxState.QUEUED, 0, null));
      Assertions.assertEquals(2, store.countAll());
    }
  }

  @Test
  void closeAndReopenPreservesStoredRecords() {
    Path dbFile = dir.resolve("outbox.db");
    OutboxRecord original =
        record("outbox-1", "tenant-a", "evt-1", OutboxState.QUEUED, 1, "http 500");
    SqliteOutboxStore firstStore = new SqliteOutboxStore(dbFile);
    firstStore.insert(original);
    firstStore.close();
    firstStore.close();
    try (SqliteOutboxStore reopened = new SqliteOutboxStore(dbFile)) {
      Assertions.assertEquals(original, reopened.findByMessageId("outbox-1").orElseThrow());
      Assertions.assertEquals(
          original, reopened.findByTenantAndEvent("tenant-a", "evt-1").orElseThrow());
      Assertions.assertEquals(1, reopened.countAll());
    }
  }

  @Test
  void queuedRecordSurvivesServiceRestartAndFlushesSent() {
    Path dbFile = dir.resolve("nested/outbox.db");
    Path auditDbFile = dir.resolve("nested/outbox-audit.db");
    SuccessTransport firstTransport = new SuccessTransport();
    OutboxRecord queued;
    List<AuditRecord> trailBeforeRestart;
    SqliteOutboxStore firstStore = new SqliteOutboxStore(dbFile);
    SqliteAuditStore firstAuditStore = new SqliteAuditStore(auditDbFile, "outbox");
    try {
      OutboxService firstService =
          new OutboxService(
              new AllowAllIdentityPort(), firstTransport, firstStore, firstAuditStore);
      queued = firstService.enqueue(event("evt-restart", "tenant-a"), "admin", AT);
      Assertions.assertEquals("outbox-1", queued.messageId());
      Assertions.assertEquals(OutboxState.QUEUED, queued.state());
      Assertions.assertEquals(0, firstTransport.calls());
      trailBeforeRestart = firstService.auditTrail();
    } finally {
      firstStore.close();
      firstAuditStore.close();
    }

    SuccessTransport secondTransport = new SuccessTransport();
    try (SqliteOutboxStore reopened = new SqliteOutboxStore(dbFile);
        SqliteAuditStore reopenedAuditStore = new SqliteAuditStore(auditDbFile, "outbox")) {
      OutboxService secondService =
          new OutboxService(
              new AllowAllIdentityPort(), secondTransport, reopened, reopenedAuditStore);
      // The audit trail survived the restart intact, alongside the queued record.
      Assertions.assertEquals(trailBeforeRestart, secondService.auditTrail());
      Assertions.assertEquals(queued, secondService.get("outbox-1"));
      Assertions.assertEquals(List.of(queued), secondService.pending("tenant-a"));

      FlushStats stats = secondService.flushTenant("tenant-a", "admin", AT.plusSeconds(1));

      Assertions.assertEquals(new FlushStats(1, 1, 0, 0), stats);
      Assertions.assertEquals(1, secondTransport.calls());
      Assertions.assertEquals("PUT", secondTransport.methods.get(0));
      Assertions.assertEquals("/tenants/tenant-a/events/evt-restart", secondTransport.uris.get(0));
      Assertions.assertTrue(
          secondTransport.bodies.get(0).contains("\"eventId\":\"evt-restart\""),
          secondTransport.bodies.get(0));
      OutboxRecord sent = secondService.get("outbox-1");
      Assertions.assertEquals(OutboxState.SENT, sent.state());
      Assertions.assertEquals(AT.plusSeconds(1), sent.updatedAt());
      Assertions.assertTrue(secondService.pending("tenant-a").isEmpty());

      // The sequence counter was seeded from the stored count, so the next id stays unique.
      OutboxRecord next =
          secondService.enqueue(event("evt-next", "tenant-a"), "admin", AT.plusSeconds(2));
      Assertions.assertEquals("outbox-2", next.messageId());
    }
  }

  @Test
  void constructorRejectsNullDbFile() {
    Assertions.assertThrows(IllegalArgumentException.class, () -> new SqliteOutboxStore(null));
  }

  private static OutboxRecord maximalRecord() {
    return new OutboxRecord(
        "outbox-7",
        "tenant-a",
        "evt-max",
        "{\"eventId\":\"evt-max\"}",
        OutboxState.DEAD,
        3,
        "http 500",
        Instant.parse("2026-12-15T00:00:00.123456789Z"),
        Instant.parse("2026-12-15T00:00:01.987654321Z"));
  }

  private static OutboxRecord record(
      String messageId,
      String tenantId,
      String eventId,
      OutboxState state,
      int attempts,
      String lastError) {
    return new OutboxRecord(
        messageId,
        tenantId,
        eventId,
        "{\"eventId\":\"" + eventId + "\"}",
        state,
        attempts,
        lastError,
        AT,
        AT);
  }

  private static NormalizedEvent event(String eventId, String tenantId) {
    return new NormalizedEvent(
        "0.1",
        "suricata",
        "sensor-1",
        "vendor-" + eventId,
        Disposition.PREVENTED,
        eventId,
        Instant.EPOCH,
        Instant.EPOCH,
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        tenantId);
  }
}
