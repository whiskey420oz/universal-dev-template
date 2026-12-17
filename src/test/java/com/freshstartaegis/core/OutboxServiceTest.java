package com.freshstartaegis.core;

import com.freshstartaegis.core.application.OutboxService;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.FlushStats;
import com.freshstartaegis.core.domain.IdentityPort;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.OutboxRecord;
import com.freshstartaegis.core.domain.OutboxState;
import com.freshstartaegis.core.infrastructure.adapters.http.HttpTransport;
import com.freshstartaegis.core.infrastructure.adapters.http.JdkHttpTransport;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryAuditStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryOutboxStore;
import com.freshstartaegis.core.infrastructure.stubs.StubIdentityPort;
import com.sun.net.httpserver.HttpServer;
import java.io.IOException;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.time.Instant;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.atomic.AtomicReference;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

/**
 * Stub outbox semantics (RL08 section 2 store-and-forward with ack-before-discard; RL04 section 6
 * counted outcomes): enqueue/flush happy path, (tenantId, eventId) dedupe, retry then send with
 * attempts counting failures only, dead-lettering after {@code MAX_ATTEMPTS} failures, tenant
 * isolation, authorization gate, and one real loopback flush over {@link JdkHttpTransport}.
 */
class OutboxServiceTest {

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");

  /** Records every call, fails the first {@code failuresBeforeSuccess} calls with http 500. */
  private static final class FakeTransport implements HttpTransport {

    private final int failuresBeforeSuccess;
    private final List<String> methods = new ArrayList<>();
    private final List<String> uris = new ArrayList<>();
    private final List<String> bodies = new ArrayList<>();

    private FakeTransport(int failuresBeforeSuccess) {
      this.failuresBeforeSuccess = failuresBeforeSuccess;
    }

    @Override
    public String send(String method, String uri, String body) {
      methods.add(method);
      uris.add(uri);
      bodies.add(body);
      if (methods.size() <= failuresBeforeSuccess) {
        throw new IllegalStateException("http 500");
      }
      return "{}";
    }

    private int calls() {
      return methods.size();
    }
  }

  /** Allows {@code outbox.enqueue} only, so a queued record can exist while flush is denied. */
  private static final class EnqueueOnlyIdentityPort implements IdentityPort {

    @Override
    public boolean authenticate(String subjectRef) {
      return "admin".equals(subjectRef);
    }

    @Override
    public boolean authorize(String subjectRef, String action) {
      return "admin".equals(subjectRef) && "outbox.enqueue".equals(action);
    }
  }

  private static NormalizedEvent event(String eventId, String tenantId) {
    return NormalizedEventFactory.builder(eventId)
        .disposition(Disposition.PREVENTED)
        .tenantId(tenantId)
        .build();
  }

  @Test
  void enqueueAndFlushSuccessSendsPayloadAndMarksSent() {
    FakeTransport transport = new FakeTransport(0);
    OutboxService service =
        new OutboxService(
            new AllowAllIdentityPort(),
            transport,
            new InMemoryOutboxStore(),
            new InMemoryAuditStore());

    OutboxRecord queued = service.enqueue(event("evt-1", "tenant-a"), "admin", AT);
    Assertions.assertEquals("outbox-1", queued.messageId());
    Assertions.assertEquals(OutboxState.QUEUED, queued.state());
    Assertions.assertEquals(0, queued.attempts());
    Assertions.assertNull(queued.lastError());
    Assertions.assertEquals(AT, queued.enqueuedAt());
    Assertions.assertEquals(AT, queued.updatedAt());

    FlushStats stats = service.flushTenant("tenant-a", "admin", AT.plusSeconds(1));

    Assertions.assertEquals(new FlushStats(1, 1, 0, 0), stats);
    Assertions.assertEquals(1, transport.calls());
    Assertions.assertEquals("PUT", transport.methods.get(0));
    Assertions.assertEquals("/tenants/tenant-a/events/evt-1", transport.uris.get(0));
    String body = transport.bodies.get(0);
    Assertions.assertTrue(body.contains("\"eventId\":\"evt-1\""), body);
    Assertions.assertTrue(body.contains("\"tenantId\":\"tenant-a\""), body);
    Assertions.assertTrue(body.contains("\"disposition\":\"PREVENTED\""), body);

    OutboxRecord sent = service.get(queued.messageId());
    Assertions.assertEquals(OutboxState.SENT, sent.state());
    Assertions.assertEquals(0, sent.attempts());
    Assertions.assertEquals(AT.plusSeconds(1), sent.updatedAt());
    Assertions.assertTrue(service.pending("tenant-a").isEmpty());
    Assertions.assertTrue(service.deadLetters().isEmpty());
    Assertions.assertEquals(
        List.of("ENQUEUED", "SENT"),
        service.auditTrail().stream().map(AuditRecord::action).toList());
    Assertions.assertEquals("sent", service.auditTrail().get(1).detail());
  }

  @Test
  void dedupeReturnsExistingRecordAndFlushSendsOnce() {
    FakeTransport transport = new FakeTransport(0);
    OutboxService service =
        new OutboxService(
            new AllowAllIdentityPort(),
            transport,
            new InMemoryOutboxStore(),
            new InMemoryAuditStore());

    OutboxRecord first = service.enqueue(event("evt-1", "tenant-a"), "admin", AT);
    OutboxRecord again = service.enqueue(event("evt-1", "tenant-a"), "admin", AT.plusSeconds(1));

    Assertions.assertEquals(first.messageId(), again.messageId());
    Assertions.assertSame(first, again);
    Assertions.assertEquals(1, service.pending("tenant-a").size());
    Assertions.assertTrue(
        service.auditTrail().stream().anyMatch(a -> "ENQUEUE_DEDUPED".equals(a.action())));

    Assertions.assertEquals(
        new FlushStats(1, 1, 0, 0), service.flushTenant("tenant-a", "admin", AT.plusSeconds(2)));
    Assertions.assertEquals(1, transport.calls());

    // Dedupe applies in any state: re-enqueueing after SENT still returns the same record.
    OutboxRecord afterSent =
        service.enqueue(event("evt-1", "tenant-a"), "admin", AT.plusSeconds(3));
    Assertions.assertEquals(first.messageId(), afterSent.messageId());
    Assertions.assertEquals(
        new FlushStats(0, 0, 0, 0), service.flushTenant("tenant-a", "admin", AT.plusSeconds(4)));
    Assertions.assertEquals(1, transport.calls());
  }

  @Test
  void flakyTransportRetriesTwiceThenSendsWithAttemptsCountingFailuresOnly() {
    FakeTransport transport = new FakeTransport(2);
    OutboxService service =
        new OutboxService(
            new AllowAllIdentityPort(),
            transport,
            new InMemoryOutboxStore(),
            new InMemoryAuditStore());
    OutboxRecord queued = service.enqueue(event("evt-1", "tenant-a"), "admin", AT);

    FlushStats first = service.flushTenant("tenant-a", "admin", AT.plusSeconds(1));
    Assertions.assertEquals(new FlushStats(1, 0, 1, 0), first);
    OutboxRecord afterFirst = service.get(queued.messageId());
    Assertions.assertEquals(OutboxState.QUEUED, afterFirst.state());
    Assertions.assertEquals(1, afterFirst.attempts());
    Assertions.assertEquals("http 500", afterFirst.lastError());

    FlushStats second = service.flushTenant("tenant-a", "admin", AT.plusSeconds(2));
    Assertions.assertEquals(new FlushStats(1, 0, 1, 0), second);
    OutboxRecord afterSecond = service.get(queued.messageId());
    Assertions.assertEquals(OutboxState.QUEUED, afterSecond.state());
    Assertions.assertEquals(2, afterSecond.attempts());
    Assertions.assertEquals("http 500", afterSecond.lastError());

    FlushStats third = service.flushTenant("tenant-a", "admin", AT.plusSeconds(3));
    Assertions.assertEquals(new FlushStats(1, 1, 0, 0), third);
    OutboxRecord sent = service.get(queued.messageId());
    Assertions.assertEquals(OutboxState.SENT, sent.state());
    // Attempts counts failures only, so the successful third attempt leaves it at 2.
    Assertions.assertEquals(2, sent.attempts());
    Assertions.assertEquals(AT.plusSeconds(3), sent.updatedAt());
    Assertions.assertEquals(3, transport.calls());
  }

  @Test
  void alwaysFailingTransportDeadLettersAfterThreeAttemptsAndIsNotRetried() {
    FakeTransport transport = new FakeTransport(Integer.MAX_VALUE);
    OutboxService service =
        new OutboxService(
            new AllowAllIdentityPort(),
            transport,
            new InMemoryOutboxStore(),
            new InMemoryAuditStore());
    OutboxRecord queued = service.enqueue(event("evt-1", "tenant-a"), "admin", AT);

    Assertions.assertEquals(
        new FlushStats(1, 0, 1, 0), service.flushTenant("tenant-a", "admin", AT.plusSeconds(1)));
    Assertions.assertEquals(
        new FlushStats(1, 0, 1, 0), service.flushTenant("tenant-a", "admin", AT.plusSeconds(2)));
    Assertions.assertEquals(
        new FlushStats(1, 0, 0, 1), service.flushTenant("tenant-a", "admin", AT.plusSeconds(3)));

    OutboxRecord dead = service.get(queued.messageId());
    Assertions.assertEquals(OutboxState.DEAD, dead.state());
    Assertions.assertEquals(OutboxService.MAX_ATTEMPTS, dead.attempts());
    Assertions.assertEquals("http 500", dead.lastError());
    Assertions.assertEquals(1, service.deadLetters().size());
    Assertions.assertEquals(queued.messageId(), service.deadLetters().get(0).messageId());
    Assertions.assertTrue(service.pending("tenant-a").isEmpty());
    Assertions.assertTrue(
        service.auditTrail().stream().anyMatch(a -> "DEAD_LETTER".equals(a.action())));

    Assertions.assertEquals(
        new FlushStats(0, 0, 0, 0), service.flushTenant("tenant-a", "admin", AT.plusSeconds(4)));
    Assertions.assertEquals(3, transport.calls());
  }

  @Test
  void flushOnlySendsFlushedTenantRecords() {
    FakeTransport transport = new FakeTransport(0);
    OutboxService service =
        new OutboxService(
            new AllowAllIdentityPort(),
            transport,
            new InMemoryOutboxStore(),
            new InMemoryAuditStore());
    // Same eventId under both tenants: dedupe is (tenantId, eventId), so both are queued.
    OutboxRecord tenantA = service.enqueue(event("evt-1", "tenant-a"), "admin", AT);
    OutboxRecord tenantB = service.enqueue(event("evt-1", "tenant-b"), "admin", AT);
    Assertions.assertNotEquals(tenantA.messageId(), tenantB.messageId());

    Assertions.assertEquals(
        new FlushStats(1, 1, 0, 0), service.flushTenant("tenant-a", "admin", AT.plusSeconds(1)));

    Assertions.assertEquals(1, transport.calls());
    Assertions.assertEquals("/tenants/tenant-a/events/evt-1", transport.uris.get(0));
    Assertions.assertEquals(OutboxState.SENT, service.get(tenantA.messageId()).state());
    Assertions.assertEquals(OutboxState.QUEUED, service.get(tenantB.messageId()).state());
    Assertions.assertTrue(service.pending("tenant-a").isEmpty());
    Assertions.assertEquals(1, service.pending("tenant-b").size());
  }

  @Test
  void deniedEnqueueIsRejectedAuditedAndNeverCallsTransport() {
    FakeTransport transport = new FakeTransport(0);
    OutboxService service =
        new OutboxService(
            new StubIdentityPort(), transport, new InMemoryOutboxStore(), new InMemoryAuditStore());

    IllegalStateException thrown =
        Assertions.assertThrows(
            IllegalStateException.class,
            () -> service.enqueue(event("evt-1", "tenant-a"), "intruder", AT));

    Assertions.assertEquals("unauthorized", thrown.getMessage());
    Assertions.assertEquals(0, transport.calls());
    Assertions.assertTrue(service.pending("tenant-a").isEmpty());
    Assertions.assertEquals(1, service.auditTrail().size());
    AuditRecord denied = service.auditTrail().get(0);
    Assertions.assertEquals("AUTH_DENIED", denied.action());
    Assertions.assertEquals("intruder", denied.actor());
    Assertions.assertEquals("tenant-a", denied.targetId());
    Assertions.assertEquals("outbox.enqueue", denied.detail());
    Assertions.assertEquals("tenant-a", denied.tenantId());
    Assertions.assertEquals(AT, denied.at());

    // The same deny-all port also denies flush before any transport call.
    Assertions.assertThrows(
        IllegalStateException.class, () -> service.flushTenant("tenant-a", "intruder", AT));
    Assertions.assertEquals(0, transport.calls());
    Assertions.assertEquals("outbox.flush", service.auditTrail().get(1).detail());
  }

  @Test
  void deniedFlushIsRejectedAuditedAndNeverCallsTransport() {
    FakeTransport transport = new FakeTransport(0);
    OutboxService service =
        new OutboxService(
            new EnqueueOnlyIdentityPort(),
            transport,
            new InMemoryOutboxStore(),
            new InMemoryAuditStore());
    OutboxRecord queued = service.enqueue(event("evt-1", "tenant-a"), "admin", AT);

    IllegalStateException thrown =
        Assertions.assertThrows(
            IllegalStateException.class,
            () -> service.flushTenant("tenant-a", "admin", AT.plusSeconds(1)));

    Assertions.assertEquals("unauthorized", thrown.getMessage());
    Assertions.assertEquals(0, transport.calls());
    Assertions.assertEquals(OutboxState.QUEUED, service.get(queued.messageId()).state());
    Assertions.assertEquals(1, service.pending("tenant-a").size());
    AuditRecord denied = service.auditTrail().get(service.auditTrail().size() - 1);
    Assertions.assertEquals("AUTH_DENIED", denied.action());
    Assertions.assertEquals("tenant-a", denied.targetId());
    Assertions.assertEquals("outbox.flush", denied.detail());
    Assertions.assertEquals("tenant-a", denied.tenantId());
  }

  @Test
  void blankActorIsIllegalArgumentBeforeAuthorizationAndWritesNoAudit() {
    FakeTransport transport = new FakeTransport(0);
    OutboxService service =
        new OutboxService(
            new StubIdentityPort(), transport, new InMemoryOutboxStore(), new InMemoryAuditStore());

    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.enqueue(event("evt-1", "tenant-a"), "  ", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.flushTenant("tenant-a", null, AT));

    Assertions.assertTrue(service.auditTrail().isEmpty());
    Assertions.assertEquals(0, transport.calls());
  }

  @Test
  void blankTenantAndEventIdsAreIllegalArgumentAfterGate() {
    FakeTransport transport = new FakeTransport(0);
    OutboxService service =
        new OutboxService(
            new AllowAllIdentityPort(),
            transport,
            new InMemoryOutboxStore(),
            new InMemoryAuditStore());

    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.enqueue(event("evt-1", null), "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.enqueue(event("evt-1", " "), "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.enqueue(event(null, "tenant-a"), "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.enqueue(event(" ", "tenant-a"), "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.enqueue(null, "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.flushTenant(" ", "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.flushTenant(null, "admin", AT));

    Assertions.assertTrue(service.pending("tenant-a").isEmpty());
    Assertions.assertTrue(service.deadLetters().isEmpty());
    Assertions.assertTrue(service.auditTrail().isEmpty());
    Assertions.assertEquals(0, transport.calls());

    // No failed attempt consumed a sequence number.
    OutboxRecord created = service.enqueue(event("evt-1", "tenant-a"), "admin", AT);
    Assertions.assertEquals("outbox-1", created.messageId());
  }

  @Test
  void constructorRejectsNullsUnknownMessageIdIsIllegalArgumentAndCopiesAreUnmodifiable() {
    FakeTransport transport = new FakeTransport(0);
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new OutboxService(
                null, transport, new InMemoryOutboxStore(), new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new OutboxService(
                new AllowAllIdentityPort(),
                null,
                new InMemoryOutboxStore(),
                new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new OutboxService(
                new AllowAllIdentityPort(), transport, null, new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new OutboxService(
                new AllowAllIdentityPort(), transport, new InMemoryOutboxStore(), null));

    OutboxService service =
        new OutboxService(
            new AllowAllIdentityPort(),
            transport,
            new InMemoryOutboxStore(),
            new InMemoryAuditStore());
    Assertions.assertThrows(IllegalArgumentException.class, () -> service.get("missing"));
    Assertions.assertThrows(IllegalArgumentException.class, () -> service.get(null));
    Assertions.assertThrows(IllegalArgumentException.class, () -> service.get(" "));

    OutboxRecord queued = service.enqueue(event("evt-1", "tenant-a"), "admin", AT);
    Assertions.assertThrows(
        UnsupportedOperationException.class, () -> service.pending("tenant-a").add(queued));
    Assertions.assertThrows(
        UnsupportedOperationException.class, () -> service.deadLetters().add(queued));
    Assertions.assertThrows(
        UnsupportedOperationException.class,
        () ->
            service
                .auditTrail()
                .add(new AuditRecord("admin", "X", queued.messageId(), AT, null, "tenant-a")));
    Assertions.assertEquals(1, service.pending("tenant-a").size());
  }

  @Test
  void loopbackFlushViaJdkHttpTransportSendsPutAndMarksSent() throws IOException {
    AtomicReference<String> capturedMethod = new AtomicReference<>();
    AtomicReference<String> capturedPath = new AtomicReference<>();
    AtomicReference<String> capturedBody = new AtomicReference<>();
    HttpServer server = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
    ExecutorService executor = Executors.newSingleThreadExecutor();
    server.setExecutor(executor);
    server.createContext(
        "/tenants",
        exchange -> {
          capturedMethod.set(exchange.getRequestMethod());
          capturedPath.set(exchange.getRequestURI().getPath());
          capturedBody.set(
              new String(exchange.getRequestBody().readAllBytes(), StandardCharsets.UTF_8));
          byte[] response = "{}".getBytes(StandardCharsets.UTF_8);
          exchange.getResponseHeaders().set("Content-Type", "application/json");
          exchange.sendResponseHeaders(200, response.length);
          try (OutputStream out = exchange.getResponseBody()) {
            out.write(response);
          }
        });
    server.start();
    try {
      String baseUri = "http://127.0.0.1:" + server.getAddress().getPort();
      OutboxService service =
          new OutboxService(
              new AllowAllIdentityPort(),
              new JdkHttpTransport(baseUri),
              new InMemoryOutboxStore(),
              new InMemoryAuditStore());
      OutboxRecord queued = service.enqueue(event("evt-loopback", "tenant-a"), "admin", AT);

      FlushStats stats = service.flushTenant("tenant-a", "admin", AT.plusSeconds(1));

      Assertions.assertEquals(new FlushStats(1, 1, 0, 0), stats);
      Assertions.assertEquals(OutboxState.SENT, service.get(queued.messageId()).state());
      Assertions.assertEquals("PUT", capturedMethod.get());
      Assertions.assertEquals("/tenants/tenant-a/events/evt-loopback", capturedPath.get());
      Assertions.assertTrue(
          capturedBody.get().contains("\"tenantId\":\"tenant-a\""), capturedBody.get());
    } finally {
      server.stop(0);
      executor.shutdownNow();
    }
  }
}
