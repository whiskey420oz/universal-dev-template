package com.freshstartaegis.core;

import com.freshstartaegis.core.application.CorrelationService;
import com.freshstartaegis.core.application.IncidentService;
import com.freshstartaegis.core.application.IngestionPipelineService;
import com.freshstartaegis.core.application.NormalizationService;
import com.freshstartaegis.core.application.PromotionService;
import com.freshstartaegis.core.application.ReportService;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.CorrelationGroup;
import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.IncidentRecord;
import com.freshstartaegis.core.domain.IncidentState;
import com.freshstartaegis.core.domain.IngestionStats;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.PromotionResult;
import com.freshstartaegis.core.domain.ReportKind;
import com.freshstartaegis.core.domain.TenantReport;
import com.freshstartaegis.core.infrastructure.adapters.SuricataEveParser;
import com.freshstartaegis.core.infrastructure.adapters.WazuhAlertParser;
import com.freshstartaegis.core.infrastructure.adapters.ZeekLogParser;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryAuditStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryEventRepository;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryIncidentStore;
import java.time.Duration;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

/**
 * End-to-end golden path over synthetic fixtures (shapes TBD-verify RL06, copied from the parser
 * tests): a Suricata blocked alert and a Zeek conn for the same 5-tuple correlate cross-sensor
 * (COR-2), promote as corroborated-prevented, run the incident lifecycle to CLOSED, and appear in
 * the tenant posture report.
 *
 * <p>The Zeek {@code ts} is the one deliberate fixture change: the parser fixture's {@code
 * 1765785600.25} is 2025-12-15T08:00:00.25Z, a year away from the EVE timestamp, so it is rebased
 * to {@code 1797292830.0} (T+30s) to fall inside the 5-minute correlation window. Every other field
 * keeps the parser-fixture shape and values, with the Zeek uid set to {@code zeek-uid-1}.
 */
class GoldenPathIntegrationTest {

  private static final Instant T = Instant.parse("2026-12-15T00:00:00Z");
  private static final String TENANT_A = "tenant-a";
  private static final String TENANT_B = "tenant-b";
  private static final String ADMIN = "admin";

  // SuricataEveParserTest BLOCKED_ALERT fixture, verbatim: blocked, 192.0.2.10:12345 ->
  // 198.51.113.20:443 TCP at T.
  private static final String EVE_BLOCKED_ALERT =
      "{\"timestamp\":\"2026-12-15T00:00:00+00:00\",\"event_type\":\"alert\","
          + "\"src_ip\":\"192.0.2.10\",\"dest_ip\":\"198.51.113.20\",\"src_port\":12345,"
          + "\"dest_port\":443,\"protocol\":\"TCP\",\"flow_id\":987654321,"
          + "\"community_id\":\"1:abc123communityid\","
          + "\"alert\":{\"action\":\"blocked\",\"signature_id\":2021001,\"rev\":2,\"severity\":1}}";

  // ZeekLogParserTest conn fixture shape, with ts rebased to T+30s and uid "zeek-uid-1": orig is
  // the EVE src and resp is the EVE dst, so both normalize to the same 5-tuple (protocol "tcp").
  private static final String ZEEK_CONN =
      "{\"ts\":1797292830.0,\"uid\":\"zeek-uid-1\",\"conn_state\":\"SF\","
          + "\"id\":{\"orig_h\":\"192.0.2.10\",\"resp_h\":\"198.51.113.20\",\"orig_p\":12345,"
          + "\"resp_p\":443,\"proto\":\"tcp\"},\"service\":\"ssl\"}";

  @Test
  void blockedSuricataAndZeekConnSameTupleCloseAsIncidentInPostureReport() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    IngestionPipelineService pipeline = newPipelineForTenant(TENANT_A, repository);

    IngestionStats suricataStats = pipeline.ingestSuricata(List.of(EVE_BLOCKED_ALERT));
    IngestionStats zeekStats = pipeline.ingestZeek(List.of(ZEEK_CONN));

    Assertions.assertEquals("suricata", suricataStats.sourceType());
    Assertions.assertEquals(1, suricataStats.totalLines());
    Assertions.assertEquals(1, suricataStats.stored());
    Assertions.assertEquals(0, suricataStats.duplicates());
    Assertions.assertEquals(0, suricataStats.quarantined());
    Assertions.assertEquals("zeek", zeekStats.sourceType());
    Assertions.assertEquals(1, zeekStats.totalLines());
    Assertions.assertEquals(1, zeekStats.stored());
    Assertions.assertEquals(0, zeekStats.duplicates());
    Assertions.assertEquals(0, zeekStats.quarantined());

    List<NormalizedEvent> events = repository.findByTenant(TENANT_A);
    Assertions.assertEquals(2, events.size());
    // COR-1 cannot be the merge reason: the flowIds differ by design (EVE community_id vs Zeek
    // uid).
    Assertions.assertNotEquals(events.get(0).flowId(), events.get(1).flowId());

    List<CorrelationGroup> groups =
        new CorrelationService().correlate(events, Duration.ofMinutes(5));
    Assertions.assertEquals(1, groups.size());
    CorrelationGroup group = groups.get(0);
    Assertions.assertEquals(2, group.events().size());
    Assertions.assertEquals(events, group.events());
    Assertions.assertEquals("1:abc123communityid", group.key());

    PromotionResult promotion = new PromotionService().promote(group);
    Assertions.assertEquals(group.key(), promotion.groupKey());
    Assertions.assertEquals(Disposition.INCIDENT, promotion.disposition());
    Assertions.assertEquals(List.of("CORROBORATED_PREVENTED"), promotion.reasons());

    AllowAllIdentityPort identityPort = new AllowAllIdentityPort();
    IncidentService incidents =
        new IncidentService(identityPort, new InMemoryIncidentStore(), new InMemoryAuditStore());
    IncidentRecord candidate =
        incidents.createCandidate(promotion, group, TENANT_A, ADMIN, T.plusSeconds(60));
    Assertions.assertEquals(IncidentState.CANDIDATE, candidate.state());
    Assertions.assertEquals(TENANT_A, candidate.tenantId());
    Assertions.assertEquals(group.key(), candidate.groupKey());
    Assertions.assertEquals(
        events.stream().map(NormalizedEvent::eventId).toList(), candidate.constituentEventIds());
    String incidentId = candidate.incidentId();

    incidents.triage(incidentId, ADMIN, T.plusSeconds(61));
    incidents.confirm(incidentId, ADMIN, T.plusSeconds(62));
    incidents.startInvestigation(incidentId, ADMIN, T.plusSeconds(63));
    incidents.proposeContainment(incidentId, ADMIN, "block source", T.plusSeconds(64));
    incidents.approveContainment(incidentId, ADMIN, T.plusSeconds(65));
    incidents.executeResponse(incidentId, ADMIN, T.plusSeconds(66));
    incidents.verify(incidentId, ADMIN, T.plusSeconds(67));
    incidents.resolve(incidentId, ADMIN, T.plusSeconds(68));
    IncidentRecord closed = incidents.close(incidentId, ADMIN, T.plusSeconds(69));

    Assertions.assertEquals(IncidentState.CLOSED, closed.state());
    Assertions.assertEquals(IncidentState.CLOSED, incidents.get(incidentId, TENANT_A).state());
    Assertions.assertEquals(
        List.of(
            "INCIDENT_CANDIDATE_CREATED",
            "TRIAGE",
            "CONFIRM",
            "INVESTIGATION_STARTED",
            "CONTAINMENT_PROPOSED",
            "CONTAINMENT_APPROVED",
            "RESPONSE_EXECUTED",
            "VERIFYING",
            "RESOLVED",
            "CLOSED"),
        incidents.auditTrail().stream().map(AuditRecord::action).toList());
    Assertions.assertEquals("block source", incidents.auditTrail().get(4).detail());

    ReportService reports =
        new ReportService(identityPort, repository, incidents, new InMemoryAuditStore());
    TenantReport report = reports.generate(ReportKind.POSTURE, TENANT_A, ADMIN, T.plusSeconds(120));

    Assertions.assertEquals(TENANT_A, report.tenantId());
    Assertions.assertEquals(ReportKind.POSTURE, report.kind());
    Assertions.assertEquals(2, report.eventCount());
    Assertions.assertEquals(1, report.incidentCount());
    Assertions.assertTrue(report.content().contains("events=2"), report.content());
    Assertions.assertTrue(report.content().contains("disposition.PREVENTED=1"), report.content());
    Assertions.assertTrue(report.content().contains("disposition.UNRESOLVED=1"), report.content());
    Assertions.assertTrue(report.content().contains("incidentState.CLOSED=1"), report.content());
  }

  @Test
  void tenantBZeekSameTupleStaysOutOfTenantACorrelationAndPosture() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    IngestionPipelineService pipelineA = newPipelineForTenant(TENANT_A, repository);
    pipelineA.ingestSuricata(List.of(EVE_BLOCKED_ALERT));
    pipelineA.ingestZeek(List.of(ZEEK_CONN));

    // Same Zeek line (same uid and tuple) ingested under tenant-b into the same repository: the
    // tenant is part of the dedupe key, so this is stored separately, not a duplicate.
    IngestionPipelineService pipelineB = newPipelineForTenant(TENANT_B, repository);
    IngestionStats zeekTenantBStats = pipelineB.ingestZeek(List.of(ZEEK_CONN));
    Assertions.assertEquals(1, zeekTenantBStats.stored());
    Assertions.assertEquals(0, zeekTenantBStats.duplicates());
    Assertions.assertEquals(3, repository.count());
    Assertions.assertEquals(2, repository.countByTenant(TENANT_A));
    Assertions.assertEquals(1, repository.countByTenant(TENANT_B));

    List<NormalizedEvent> tenantAEvents = repository.findByTenant(TENANT_A);
    List<CorrelationGroup> groups =
        new CorrelationService().correlate(tenantAEvents, Duration.ofMinutes(5));
    Assertions.assertEquals(1, groups.size());
    Assertions.assertEquals(2, groups.get(0).events().size());
    Assertions.assertEquals(tenantAEvents, groups.get(0).events());

    AllowAllIdentityPort identityPort = new AllowAllIdentityPort();
    ReportService reports =
        new ReportService(
            identityPort,
            repository,
            new IncidentService(
                identityPort, new InMemoryIncidentStore(), new InMemoryAuditStore()),
            new InMemoryAuditStore());
    TenantReport tenantBReport =
        reports.generate(ReportKind.POSTURE, TENANT_B, ADMIN, T.plusSeconds(120));

    Assertions.assertEquals(1, tenantBReport.eventCount());
    Assertions.assertTrue(
        tenantBReport.content().contains("disposition.PREVENTED=0"), tenantBReport.content());
    Assertions.assertTrue(
        tenantBReport.content().contains("disposition.UNRESOLVED=1"), tenantBReport.content());
  }

  private static IngestionPipelineService newPipelineForTenant(
      String tenantId, InMemoryEventRepository repository) {
    return new IngestionPipelineService(
        new SuricataEveParser(tenantId),
        new ZeekLogParser(tenantId),
        new WazuhAlertParser(tenantId),
        new NormalizationService(),
        repository);
  }
}
