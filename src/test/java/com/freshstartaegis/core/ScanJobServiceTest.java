package com.freshstartaegis.core;

import com.freshstartaegis.core.application.ExposureScanService;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.ScanJob;
import com.freshstartaegis.core.domain.ScanJobState;
import com.freshstartaegis.core.domain.ScanKind;
import com.freshstartaegis.core.infrastructure.stubs.FakeScanRunner;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryAuditStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryScanJobStore;
import com.freshstartaegis.core.infrastructure.stubs.StubIdentityPort;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

/**
 * Stub exposure-scan job semantics (RL04 section 1 async job port): submit/poll/cancel lifecycle,
 * idempotent submission, runner failure, and the {@code scan.manage} authorization gate.
 */
class ScanJobServiceTest {

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");

  private static ExposureScanService newService() {
    return new ExposureScanService(
        new AllowAllIdentityPort(),
        new FakeScanRunner(),
        new InMemoryScanJobStore(),
        new InMemoryAuditStore());
  }

  @Test
  void submitThenPollCompletesWithResultSummary() {
    ExposureScanService service = newService();

    ScanJob submitted =
        service.submit(ScanKind.AMASS, "example.com", "tenant-a", "key-1", "admin", AT);
    Assertions.assertEquals("scan-1", submitted.jobId());
    Assertions.assertEquals(ScanKind.AMASS, submitted.kind());
    Assertions.assertEquals("example.com", submitted.target());
    Assertions.assertEquals(ScanJobState.QUEUED, submitted.state());
    Assertions.assertEquals(AT, submitted.submittedAt());
    Assertions.assertEquals("admin", submitted.submittedBy());
    Assertions.assertEquals("key-1", submitted.idempotencyKey());
    Assertions.assertEquals("tenant-a", submitted.tenantId());
    Assertions.assertNull(submitted.resultSummary());

    ScanJob polled = service.poll("scan-1", "admin", AT.plusSeconds(1));
    Assertions.assertEquals(ScanJobState.COMPLETED, polled.state());
    Assertions.assertEquals("amass:ok:example.com", polled.resultSummary());
    Assertions.assertEquals(ScanJobState.COMPLETED, service.get("scan-1").state());
    Assertions.assertEquals(
        List.of("SUBMIT", "RUNNING", "COMPLETED"),
        service.auditTrail().stream().map(AuditRecord::action).toList());
    Assertions.assertEquals("amass:ok:example.com", service.auditTrail().get(2).detail());
  }

  @Test
  void idempotentResubmitReturnsSameJobWithoutNewJob() {
    ExposureScanService service = newService();
    ScanJob first =
        service.submit(ScanKind.NUCLEI, "example.com", "tenant-a", "key-1", "admin", AT);

    ScanJob again =
        service.submit(
            ScanKind.NUCLEI, "example.com", "tenant-a", "key-1", "admin", AT.plusSeconds(1));

    Assertions.assertSame(first, again);
    Assertions.assertEquals("scan-1", again.jobId());
    Assertions.assertEquals(1, service.jobs().size());
    Assertions.assertEquals(
        List.of("SUBMIT", "SUBMIT_DEDUPED"),
        service.auditTrail().stream().map(AuditRecord::action).toList());
  }

  @Test
  void sameKeyWithDifferentTargetOrKindIsConflictAndStoresNothingNew() {
    ExposureScanService service = newService();
    service.submit(ScanKind.AMASS, "example.com", "tenant-a", "key-1", "admin", AT);

    IllegalArgumentException thrown =
        Assertions.assertThrows(
            IllegalArgumentException.class,
            () ->
                service.submit(ScanKind.AMASS, "other.example", "tenant-a", "key-1", "admin", AT));
    Assertions.assertEquals("idempotency key conflict", thrown.getMessage());
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.submit(ScanKind.NAABU, "example.com", "tenant-a", "key-1", "admin", AT));

    Assertions.assertEquals(1, service.jobs().size());
    Assertions.assertEquals(ScanJobState.QUEUED, service.get("scan-1").state());
    Assertions.assertEquals("example.com", service.get("scan-1").target());
    Assertions.assertEquals(1, service.auditTrail().size());
  }

  @Test
  void runnerFailureTargetEndsFailedAfterPollWithNullResult() {
    ExposureScanService service = newService();
    service.submit(ScanKind.NAABU, "fail.example", "tenant-a", "key-1", "admin", AT);

    ScanJob polled = service.poll("scan-1", "admin", AT.plusSeconds(1));

    Assertions.assertEquals(ScanJobState.FAILED, polled.state());
    Assertions.assertNull(polled.resultSummary());
    Assertions.assertEquals(ScanJobState.FAILED, service.get("scan-1").state());
    Assertions.assertEquals(
        List.of("SUBMIT", "RUNNING", "FAILED"),
        service.auditTrail().stream().map(AuditRecord::action).toList());
    Assertions.assertEquals("simulated scan failure", service.auditTrail().get(2).detail());

    int auditSize = service.auditTrail().size();
    ScanJob again = service.poll("scan-1", "admin", AT.plusSeconds(2));
    Assertions.assertEquals(ScanJobState.FAILED, again.state());
    Assertions.assertEquals(auditSize, service.auditTrail().size());
  }

  @Test
  void cancelQueuedWorksAndPollAfterwardsIsUnchanged() {
    ExposureScanService service = newService();
    service.submit(ScanKind.NUCLEI, "example.com", "tenant-a", "key-1", "admin", AT);

    ScanJob cancelled = service.cancel("scan-1", "admin", AT.plusSeconds(1));
    Assertions.assertEquals(ScanJobState.CANCELLED, cancelled.state());
    Assertions.assertNull(cancelled.resultSummary());
    Assertions.assertEquals(
        List.of("SUBMIT", "CANCEL"),
        service.auditTrail().stream().map(AuditRecord::action).toList());

    int auditSize = service.auditTrail().size();
    ScanJob polled = service.poll("scan-1", "admin", AT.plusSeconds(2));
    Assertions.assertEquals(ScanJobState.CANCELLED, polled.state());
    Assertions.assertEquals(auditSize, service.auditTrail().size());

    Assertions.assertThrows(
        IllegalStateException.class, () -> service.cancel("scan-1", "admin", AT.plusSeconds(3)));
  }

  @Test
  void cancelCompletedIsRejected() {
    ExposureScanService service = newService();
    service.submit(ScanKind.AMASS, "example.com", "tenant-a", "key-1", "admin", AT);
    service.poll("scan-1", "admin", AT.plusSeconds(1));

    Assertions.assertThrows(
        IllegalStateException.class, () -> service.cancel("scan-1", "admin", AT.plusSeconds(2)));

    Assertions.assertEquals(ScanJobState.COMPLETED, service.get("scan-1").state());
    Assertions.assertEquals("amass:ok:example.com", service.get("scan-1").resultSummary());
  }

  @Test
  void pollCompletedAgainReturnsUnchangedWithoutAudit() {
    ExposureScanService service = newService();
    service.submit(ScanKind.AMASS, "example.com", "tenant-a", "key-1", "admin", AT);
    service.poll("scan-1", "admin", AT.plusSeconds(1));
    int auditSize = service.auditTrail().size();

    ScanJob again = service.poll("scan-1", "admin", AT.plusSeconds(2));

    Assertions.assertEquals(ScanJobState.COMPLETED, again.state());
    Assertions.assertEquals(auditSize, service.auditTrail().size());
  }

  @Test
  void unknownJobIdIsIllegalArgumentForPollCancelAndGet() {
    ExposureScanService service = newService();

    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.poll("missing", "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.cancel("missing", "admin", AT));
    Assertions.assertThrows(IllegalArgumentException.class, () -> service.get("missing"));
    Assertions.assertThrows(IllegalArgumentException.class, () -> service.get(null));
  }

  @Test
  void deniedActorSubmitIsRejectedAuditedAndStoresNothing() {
    ExposureScanService service =
        new ExposureScanService(
            new StubIdentityPort(),
            new FakeScanRunner(),
            new InMemoryScanJobStore(),
            new InMemoryAuditStore());

    IllegalStateException thrown =
        Assertions.assertThrows(
            IllegalStateException.class,
            () ->
                service.submit(ScanKind.AMASS, "example.com", "tenant-a", "key-1", "intruder", AT));

    Assertions.assertEquals("unauthorized", thrown.getMessage());
    Assertions.assertTrue(service.jobs().isEmpty());
    List<AuditRecord> trail = service.auditTrail();
    Assertions.assertEquals(1, trail.size());
    Assertions.assertEquals("AUTH_DENIED", trail.get(0).action());
    Assertions.assertEquals("intruder", trail.get(0).actor());
    Assertions.assertEquals("SUBMIT", trail.get(0).detail());
    Assertions.assertEquals("key-1", trail.get(0).targetId());
    Assertions.assertEquals(AT, trail.get(0).at());
  }

  @Test
  void deniedActorPollAndCancelAreAlsoGated() {
    // A denied poll/cancel must audit AUTH_DENIED before any unknown-id check.
    ExposureScanService denied =
        new ExposureScanService(
            new StubIdentityPort(),
            new FakeScanRunner(),
            new InMemoryScanJobStore(),
            new InMemoryAuditStore());
    Assertions.assertThrows(
        IllegalStateException.class, () -> denied.poll("scan-1", "intruder", AT));
    Assertions.assertThrows(
        IllegalStateException.class, () -> denied.cancel("scan-1", "intruder", AT));
    Assertions.assertEquals(
        List.of("POLL", "CANCEL"), denied.auditTrail().stream().map(AuditRecord::detail).toList());
    Assertions.assertTrue(denied.jobs().isEmpty());
  }

  @Test
  void blankActorIsIllegalArgumentBeforeAuthorizationAndWritesNoAudit() {
    ExposureScanService service =
        new ExposureScanService(
            new StubIdentityPort(),
            new FakeScanRunner(),
            new InMemoryScanJobStore(),
            new InMemoryAuditStore());

    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.submit(ScanKind.AMASS, "example.com", "tenant-a", "key-1", "  ", AT));

    Assertions.assertTrue(service.jobs().isEmpty());
    Assertions.assertTrue(service.auditTrail().isEmpty());
  }

  @Test
  void blankFieldsAndNullKindAreIllegalArgumentAfterGate() {
    ExposureScanService service = newService();

    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.submit(ScanKind.AMASS, " ", "tenant-a", "key-1", "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.submit(ScanKind.AMASS, null, "tenant-a", "key-1", "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.submit(ScanKind.AMASS, "example.com", "tenant-a", " ", "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.submit(ScanKind.AMASS, "example.com", "tenant-a", null, "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.submit(null, "example.com", "tenant-a", "key-1", "admin", AT));

    Assertions.assertTrue(service.jobs().isEmpty());
    Assertions.assertTrue(service.auditTrail().isEmpty());
  }

  @Test
  void jobIdsAreDeterministicAndOnlyNewJobsConsumeSequence() {
    ExposureScanService service = newService();
    service.submit(ScanKind.AMASS, "a.example", "tenant-a", "key-1", "admin", AT);
    service.submit(ScanKind.AMASS, "a.example", "tenant-a", "key-1", "admin", AT);
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.submit(ScanKind.AMASS, "b.example", "tenant-a", "key-1", "admin", AT));

    ScanJob second = service.submit(ScanKind.NAABU, "b.example", "tenant-a", "key-2", "admin", AT);

    Assertions.assertEquals("scan-2", second.jobId());
    Assertions.assertEquals(
        List.of("scan-1", "scan-2"), service.jobs().stream().map(ScanJob::jobId).toList());
  }

  @Test
  void nullConstructorArgumentsAreIllegalArgument() {
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new ExposureScanService(
                null, new FakeScanRunner(), new InMemoryScanJobStore(), new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new ExposureScanService(
                new AllowAllIdentityPort(),
                null,
                new InMemoryScanJobStore(),
                new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new ExposureScanService(
                new AllowAllIdentityPort(), new FakeScanRunner(), null, new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new ExposureScanService(
                new AllowAllIdentityPort(),
                new FakeScanRunner(),
                new InMemoryScanJobStore(),
                null));
  }

  @Test
  void jobsAndAuditTrailAreUnmodifiableCopies() {
    ExposureScanService service = newService();
    service.submit(ScanKind.AMASS, "example.com", "tenant-a", "key-1", "admin", AT);

    Assertions.assertThrows(
        UnsupportedOperationException.class,
        () ->
            service
                .jobs()
                .add(
                    new ScanJob(
                        "scan-9",
                        ScanKind.NAABU,
                        "x.example",
                        ScanJobState.QUEUED,
                        AT,
                        "admin",
                        "key-9",
                        null,
                        "tenant-a")));
    Assertions.assertThrows(
        UnsupportedOperationException.class,
        () ->
            service
                .auditTrail()
                .add(new AuditRecord("admin", "X", "scan-1", AT, null, "tenant-a")));
    Assertions.assertEquals(1, service.jobs().size());
  }
}
