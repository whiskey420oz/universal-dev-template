package com.freshstartaegis.core;

import com.freshstartaegis.core.application.IncidentService;
import com.freshstartaegis.core.application.PromotionService;
import com.freshstartaegis.core.application.ReportService;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.CorrelationGroup;
import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.IdentityPort;
import com.freshstartaegis.core.domain.IncidentRecord;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.PromotionResult;
import com.freshstartaegis.core.domain.ReportKind;
import com.freshstartaegis.core.domain.TenantReport;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryAuditStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryEventRepository;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryIncidentStore;
import com.freshstartaegis.core.infrastructure.stubs.StubIdentityPort;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.time.Instant;
import java.util.HexFormat;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

/**
 * Tenant report stub semantics (RL08 section 4): posture and incident-summary content derived only
 * from the tenant's collected events and incidents, tenant isolation, audited export, denied-actor
 * fail-closed behaviour, and hash stability over unchanged data.
 */
class ReportServiceTest {

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");

  /** Starts as the deny-by-default {@link StubIdentityPort}; flipped to allow-all by the test. */
  private static final class StubThenAllowIdentityPort implements IdentityPort {

    private IdentityPort delegate = new StubIdentityPort();

    void allowAll() {
      delegate = new AllowAllIdentityPort();
    }

    @Override
    public boolean authenticate(String subjectRef) {
      return delegate.authenticate(subjectRef);
    }

    @Override
    public boolean authorize(String subjectRef, String action) {
      return delegate.authorize(subjectRef, action);
    }
  }

  @Test
  void postureReportCountsDispositionsExactly() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    seedTenantAPostureEvents(repository);
    repository.save(event("b1", "tenant-b", Disposition.PREVENTED));
    repository.save(event("b2", "tenant-b", Disposition.DETECTED));
    ReportService service =
        new ReportService(
            new AllowAllIdentityPort(),
            repository,
            new IncidentService(
                new AllowAllIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore()),
            new InMemoryAuditStore());

    TenantReport report = service.generate(ReportKind.POSTURE, "tenant-a", "analyst", AT);

    Assertions.assertEquals("report-1", report.reportId());
    Assertions.assertEquals("tenant-a", report.tenantId());
    Assertions.assertEquals(ReportKind.POSTURE, report.kind());
    Assertions.assertEquals(AT, report.generatedAt());
    Assertions.assertEquals("analyst", report.generatedBy());
    Assertions.assertEquals(3, report.eventCount());
    Assertions.assertEquals(0, report.incidentCount());
    Assertions.assertEquals(
        String.join(
            "\n",
            "kind=POSTURE",
            "tenant=tenant-a",
            "events=3",
            "disposition.ALLOWED=1",
            "disposition.DETECTED=0",
            "disposition.INCIDENT=0",
            "disposition.PREVENTED=2",
            "disposition.UNRESOLVED=0",
            "incidents=0",
            "incidentState.APPROVED=0",
            "incidentState.CANDIDATE=0",
            "incidentState.CLOSED=0",
            "incidentState.CONFIRMED=0",
            "incidentState.CONTAINMENT_PROPOSED=0",
            "incidentState.DISMISSED_FALSE_POSITIVE=0",
            "incidentState.RESOLVED=0",
            "incidentState.RESPONSE_EXECUTED=0",
            "incidentState.TRIAGED=0",
            "incidentState.UNDER_INVESTIGATION=0",
            "incidentState.UNRESOLVED=0",
            "incidentState.VERIFYING=0"),
        report.content());
    Assertions.assertEquals(sha256Hex(report.content()), report.sha256Hex());
    Assertions.assertEquals(1, service.auditTrail().size());
    AuditRecord audit = service.auditTrail().get(0);
    Assertions.assertEquals("EXPORTED", audit.action());
    Assertions.assertEquals("report-1", audit.targetId());
    Assertions.assertEquals("POSTURE", audit.detail());
    Assertions.assertEquals("tenant-a", audit.tenantId());
    Assertions.assertEquals("analyst", audit.actor());
    Assertions.assertEquals(AT, audit.at());
  }

  @Test
  void incidentSummaryListsSeededIncident() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    IncidentService incidents =
        new IncidentService(
            new AllowAllIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore());
    createIncident(incidents, repository, "tenant-a", "flow-a", "a");
    ReportService service =
        new ReportService(
            new AllowAllIdentityPort(), repository, incidents, new InMemoryAuditStore());

    TenantReport report = service.generate(ReportKind.INCIDENT_SUMMARY, "tenant-a", "analyst", AT);

    Assertions.assertEquals("report-1", report.reportId());
    Assertions.assertEquals(2, report.eventCount());
    Assertions.assertEquals(1, report.incidentCount());
    Assertions.assertEquals(
        String.join(
            "\n",
            "kind=INCIDENT_SUMMARY",
            "tenant=tenant-a",
            "incidents=1",
            "incident.inc-1=CANDIDATE"),
        report.content());
    Assertions.assertEquals(sha256Hex(report.content()), report.sha256Hex());
    Assertions.assertEquals("INCIDENT_SUMMARY", service.auditTrail().get(0).detail());
    Assertions.assertEquals("tenant-a", service.auditTrail().get(0).tenantId());
  }

  @Test
  void crossTenantReportsOnlyCountOwnEventsAndIncidents() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    seedTenantAPostureEvents(repository);
    repository.save(event("b1", "tenant-b", Disposition.DETECTED));
    repository.save(event("b2", "tenant-b", Disposition.ALLOWED));
    IncidentService incidents =
        new IncidentService(
            new AllowAllIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore());
    createIncident(incidents, null, "tenant-a", "flow-a", "a");
    IncidentRecord tenantBIncident = createIncident(incidents, null, "tenant-b", "flow-b", "b");
    incidents.triage(tenantBIncident.incidentId(), "analyst", AT.plusSeconds(1));
    ReportService service =
        new ReportService(
            new AllowAllIdentityPort(), repository, incidents, new InMemoryAuditStore());

    TenantReport posture = service.generate(ReportKind.POSTURE, "tenant-b", "analyst", AT);

    Assertions.assertEquals(2, posture.eventCount());
    Assertions.assertEquals(1, posture.incidentCount());
    Assertions.assertEquals(
        String.join(
            "\n",
            "kind=POSTURE",
            "tenant=tenant-b",
            "events=2",
            "disposition.ALLOWED=1",
            "disposition.DETECTED=1",
            "disposition.INCIDENT=0",
            "disposition.PREVENTED=0",
            "disposition.UNRESOLVED=0",
            "incidents=1",
            "incidentState.APPROVED=0",
            "incidentState.CANDIDATE=0",
            "incidentState.CLOSED=0",
            "incidentState.CONFIRMED=0",
            "incidentState.CONTAINMENT_PROPOSED=0",
            "incidentState.DISMISSED_FALSE_POSITIVE=0",
            "incidentState.RESOLVED=0",
            "incidentState.RESPONSE_EXECUTED=0",
            "incidentState.TRIAGED=1",
            "incidentState.UNDER_INVESTIGATION=0",
            "incidentState.UNRESOLVED=0",
            "incidentState.VERIFYING=0"),
        posture.content());

    TenantReport summary = service.generate(ReportKind.INCIDENT_SUMMARY, "tenant-b", "analyst", AT);

    Assertions.assertEquals(
        String.join(
            "\n",
            "kind=INCIDENT_SUMMARY",
            "tenant=tenant-b",
            "incidents=1",
            "incident.inc-2=TRIAGED"),
        summary.content());
  }

  @Test
  void deniedActorIsAuditedAndConsumesNoReportId() {
    StubThenAllowIdentityPort identityPort = new StubThenAllowIdentityPort();
    ReportService service =
        new ReportService(
            identityPort,
            new InMemoryEventRepository(),
            new IncidentService(
                new AllowAllIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore()),
            new InMemoryAuditStore());

    IllegalStateException thrown =
        Assertions.assertThrows(
            IllegalStateException.class,
            () -> service.generate(ReportKind.POSTURE, "tenant-a", "intruder", AT));

    Assertions.assertEquals("unauthorized", thrown.getMessage());
    Assertions.assertEquals(1, service.auditTrail().size());
    AuditRecord denied = service.auditTrail().get(0);
    Assertions.assertEquals("AUTH_DENIED", denied.action());
    Assertions.assertEquals("report", denied.targetId());
    Assertions.assertEquals("report.export", denied.detail());
    Assertions.assertEquals("tenant-a", denied.tenantId());
    Assertions.assertEquals("intruder", denied.actor());
    Assertions.assertEquals(AT, denied.at());

    identityPort.allowAll();
    TenantReport report = service.generate(ReportKind.POSTURE, "tenant-a", "analyst", AT);

    Assertions.assertEquals("report-1", report.reportId());
    Assertions.assertEquals(2, service.auditTrail().size());
    Assertions.assertEquals("EXPORTED", service.auditTrail().get(1).action());
  }

  @Test
  void hashAndContentAreStableAcrossGenerationsOverUnchangedData() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    seedTenantAPostureEvents(repository);
    ReportService service =
        new ReportService(
            new AllowAllIdentityPort(),
            repository,
            new IncidentService(
                new AllowAllIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore()),
            new InMemoryAuditStore());

    TenantReport first = service.generate(ReportKind.POSTURE, "tenant-a", "analyst", AT);
    TenantReport second =
        service.generate(ReportKind.POSTURE, "tenant-a", "analyst", AT.plusSeconds(3600));

    Assertions.assertEquals("report-1", first.reportId());
    Assertions.assertEquals("report-2", second.reportId());
    Assertions.assertNotEquals(first.generatedAt(), second.generatedAt());
    Assertions.assertEquals(first.content(), second.content());
    Assertions.assertEquals(first.sha256Hex(), second.sha256Hex());
    Assertions.assertEquals(sha256Hex(first.content()), first.sha256Hex());
    Assertions.assertEquals(64, first.sha256Hex().length());
  }

  @Test
  void blankTenantNullKindNullInstantAndBlankActorAreRejected() {
    ReportService service =
        new ReportService(
            new AllowAllIdentityPort(),
            new InMemoryEventRepository(),
            new IncidentService(
                new AllowAllIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore()),
            new InMemoryAuditStore());

    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.generate(ReportKind.POSTURE, "  ", "analyst", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.generate(ReportKind.POSTURE, null, "analyst", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.generate(null, "tenant-a", "analyst", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.generate(ReportKind.POSTURE, "tenant-a", "analyst", null));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.generate(ReportKind.POSTURE, "tenant-a", "  ", AT));
    Assertions.assertTrue(service.auditTrail().isEmpty());

    // A blank actor is rejected before authorization: even a deny-all port writes no audit.
    ReportService deniedService =
        new ReportService(
            new StubIdentityPort(),
            new InMemoryEventRepository(),
            new IncidentService(
                new AllowAllIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore()),
            new InMemoryAuditStore());
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> deniedService.generate(ReportKind.POSTURE, "tenant-a", " ", AT));
    Assertions.assertTrue(deniedService.auditTrail().isEmpty());
  }

  @Test
  void nullConstructorArgumentsAreRejected() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    IncidentService incidents =
        new IncidentService(
            new AllowAllIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore());

    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new ReportService(null, repository, incidents, new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new ReportService(
                new AllowAllIdentityPort(), null, incidents, new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new ReportService(
                new AllowAllIdentityPort(), repository, null, new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new ReportService(new AllowAllIdentityPort(), repository, incidents, null));
  }

  private static void seedTenantAPostureEvents(InMemoryEventRepository repository) {
    repository.save(event("a1", "tenant-a", Disposition.PREVENTED));
    repository.save(event("a2", "tenant-a", Disposition.PREVENTED));
    repository.save(event("a3", "tenant-a", Disposition.ALLOWED));
  }

  private static IncidentRecord createIncident(
      IncidentService service,
      InMemoryEventRepository repository,
      String tenantId,
      String groupKey,
      String eventPrefix) {
    NormalizedEvent first =
        NormalizedEventFactory.builder(eventPrefix + "-1")
            .tenantId(tenantId)
            .sourceType("suricata")
            .disposition(Disposition.PREVENTED)
            .build();
    NormalizedEvent second =
        NormalizedEventFactory.builder(eventPrefix + "-2")
            .tenantId(tenantId)
            .sourceType("zeek")
            .sensorId("sensor-2")
            .disposition(Disposition.DETECTED)
            .build();
    if (repository != null) {
      repository.save(first);
      repository.save(second);
    }
    CorrelationGroup group = new CorrelationGroup(groupKey, List.of(first, second));
    PromotionResult promo = new PromotionService().promote(group);
    return service.createCandidate(promo, group, tenantId, "analyst", AT);
  }

  private static NormalizedEvent event(String eventId, String tenantId, Disposition disposition) {
    return NormalizedEventFactory.builder(eventId)
        .tenantId(tenantId)
        .disposition(disposition)
        .build();
  }

  private static String sha256Hex(String content) {
    try {
      MessageDigest digest = MessageDigest.getInstance("SHA-256");
      return HexFormat.of().formatHex(digest.digest(content.getBytes(StandardCharsets.UTF_8)));
    } catch (NoSuchAlgorithmException e) {
      throw new AssertionError(e);
    }
  }
}
