package com.freshstartaegis.core;

import com.freshstartaegis.core.application.IncidentService;
import com.freshstartaegis.core.application.PromotionService;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.CorrelationGroup;
import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.IdentityPort;
import com.freshstartaegis.core.domain.IncidentRecord;
import com.freshstartaegis.core.domain.IncidentState;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.PromotionResult;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryAuditStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryIncidentStore;
import com.freshstartaegis.core.infrastructure.stubs.StubIdentityPort;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

/**
 * Incident lifecycle stub semantics (RL08 section 3): candidate creation from promotion, the gated
 * CONFIRMED happy path, branch states, and cross-tenant / denied-actor fail-closed paths.
 */
class IncidentServiceTest {

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");

  /** Selective fake: authorizes triage only, so {@code incident.confirm} is denied. */
  private static final class TriageOnlyIdentityPort implements IdentityPort {

    @Override
    public boolean authenticate(String subjectRef) {
      return true;
    }

    @Override
    public boolean authorize(String subjectRef, String action) {
      return "incident.triage".equals(action);
    }
  }

  @Test
  void happyChainCandidateToClosedIsAuditedInOrder() {
    IncidentService service =
        new IncidentService(
            new AllowAllIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore());
    IncidentRecord candidate = createCandidate(service, "tenant-a", "flow-1");

    Assertions.assertEquals("inc-1", candidate.incidentId());
    Assertions.assertEquals("tenant-a", candidate.tenantId());
    Assertions.assertEquals("flow-1", candidate.groupKey());
    Assertions.assertEquals(List.of("evt-1", "evt-2"), candidate.constituentEventIds());
    Assertions.assertEquals(List.of("CORROBORATED_PREVENTED"), candidate.reasons());
    Assertions.assertEquals(IncidentState.CANDIDATE, candidate.state());
    Assertions.assertNull(candidate.assignee());
    Assertions.assertEquals(AT, candidate.createdAt());
    Assertions.assertEquals(AT, candidate.updatedAt());

    service.triage("inc-1", "analyst", AT.plusSeconds(1));
    service.confirm("inc-1", "analyst", AT.plusSeconds(2));
    IncidentRecord investigating =
        service.startInvestigation("inc-1", "analyst", AT.plusSeconds(3));
    Assertions.assertEquals(IncidentState.UNDER_INVESTIGATION, investigating.state());
    Assertions.assertEquals("analyst", investigating.assignee());
    service.proposeContainment("inc-1", "analyst", "isolate host", AT.plusSeconds(4));
    service.approveContainment("inc-1", "analyst", AT.plusSeconds(5));
    service.executeResponse("inc-1", "analyst", AT.plusSeconds(6));
    service.verify("inc-1", "analyst", AT.plusSeconds(7));
    service.resolve("inc-1", "analyst", AT.plusSeconds(8));
    IncidentRecord closed = service.close("inc-1", "analyst", AT.plusSeconds(9));

    Assertions.assertEquals(IncidentState.CLOSED, closed.state());
    Assertions.assertEquals("analyst", closed.assignee());
    Assertions.assertEquals(AT, closed.createdAt());
    Assertions.assertEquals(AT.plusSeconds(9), closed.updatedAt());
    Assertions.assertEquals(IncidentState.CLOSED, service.get("inc-1", "tenant-a").state());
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
        service.auditTrail().stream().map(AuditRecord::action).toList());
    Assertions.assertEquals("INCIDENT", service.auditTrail().get(0).detail());
    Assertions.assertEquals("isolate host", service.auditTrail().get(4).detail());
    Assertions.assertTrue(
        service.auditTrail().stream().allMatch(audit -> "tenant-a".equals(audit.tenantId())));
  }

  @Test
  void dismissAndUnresolvedBranches() {
    IncidentService service =
        new IncidentService(
            new AllowAllIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore());
    IncidentRecord dismissed = createCandidate(service, "tenant-a", "flow-dismiss");
    IncidentRecord unresolved = createCandidate(service, "tenant-a", "flow-unresolved");

    service.triage(dismissed.incidentId(), "analyst", AT.plusSeconds(1));
    IncidentRecord dismissedRecord =
        service.dismiss(dismissed.incidentId(), "analyst", AT.plusSeconds(2));
    Assertions.assertEquals(IncidentState.DISMISSED_FALSE_POSITIVE, dismissedRecord.state());

    service.triage(unresolved.incidentId(), "analyst", AT.plusSeconds(3));
    IncidentRecord unresolvedRecord =
        service.markUnresolved(unresolved.incidentId(), "analyst", AT.plusSeconds(4));
    Assertions.assertEquals(IncidentState.UNRESOLVED, unresolvedRecord.state());
    IncidentRecord investigating =
        service.startInvestigation(unresolved.incidentId(), "analyst", AT.plusSeconds(5));
    Assertions.assertEquals(IncidentState.UNDER_INVESTIGATION, investigating.state());
    Assertions.assertEquals("analyst", investigating.assignee());
  }

  @Test
  void crossTenantConstituentRejectedAtCreateAndNothingStored() {
    IncidentService service =
        new IncidentService(
            new AllowAllIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore());
    CorrelationGroup group =
        new CorrelationGroup(
            "flow-1", List.of(event("evt-1", "tenant-a"), event("evt-2", "tenant-b")));
    PromotionResult promo = new PromotionService().promote(group);

    IllegalArgumentException thrown =
        Assertions.assertThrows(
            IllegalArgumentException.class,
            () -> service.createCandidate(promo, group, "tenant-a", "analyst", AT));

    Assertions.assertEquals("cross-tenant constituent", thrown.getMessage());
    Assertions.assertTrue(service.incidents("tenant-a").isEmpty());
    Assertions.assertTrue(service.auditTrail().isEmpty());
  }

  @Test
  void deniedActorCreateIsRejectedAuditedAndStoresNothing() {
    IncidentService service =
        new IncidentService(
            new StubIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore());
    CorrelationGroup group = new CorrelationGroup("flow-1", List.of(event("evt-1", "tenant-a")));
    PromotionResult promo = new PromotionService().promote(group);

    IllegalStateException thrown =
        Assertions.assertThrows(
            IllegalStateException.class,
            () -> service.createCandidate(promo, group, "tenant-a", "intruder", AT));

    Assertions.assertEquals("unauthorized", thrown.getMessage());
    Assertions.assertTrue(service.incidents("tenant-a").isEmpty());
    List<AuditRecord> trail = service.auditTrail();
    Assertions.assertEquals(1, trail.size());
    Assertions.assertEquals("AUTH_DENIED", trail.get(0).action());
    Assertions.assertEquals("incident.triage", trail.get(0).detail());
    Assertions.assertEquals("tenant-a", trail.get(0).tenantId());
    Assertions.assertEquals("intruder", trail.get(0).actor());
  }

  @Test
  void deniedConfirmLeavesStateTriagedAndAuditsAuthDenied() {
    IncidentService service =
        new IncidentService(
            new TriageOnlyIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore());
    IncidentRecord candidate = createCandidate(service, "tenant-a", "flow-1");
    service.triage(candidate.incidentId(), "analyst", AT.plusSeconds(1));

    IllegalStateException thrown =
        Assertions.assertThrows(
            IllegalStateException.class,
            () -> service.confirm(candidate.incidentId(), "analyst", AT.plusSeconds(2)));

    Assertions.assertEquals("unauthorized", thrown.getMessage());
    Assertions.assertEquals(
        IncidentState.TRIAGED, service.get(candidate.incidentId(), "tenant-a").state());
    AuditRecord last = service.auditTrail().get(service.auditTrail().size() - 1);
    Assertions.assertEquals("AUTH_DENIED", last.action());
    Assertions.assertEquals("incident.confirm", last.detail());
    Assertions.assertEquals("tenant-a", last.tenantId());
    Assertions.assertEquals(candidate.incidentId(), last.targetId());
  }

  @Test
  void illegalSkipCandidateToConfirmIsRejectedAndStateUnchanged() {
    IncidentService service =
        new IncidentService(
            new AllowAllIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore());
    IncidentRecord candidate = createCandidate(service, "tenant-a", "flow-1");

    Assertions.assertThrows(
        IllegalStateException.class,
        () -> service.confirm(candidate.incidentId(), "analyst", AT.plusSeconds(1)));
    Assertions.assertEquals(
        IncidentState.CANDIDATE, service.get(candidate.incidentId(), "tenant-a").state());
    Assertions.assertEquals(1, service.auditTrail().size());
  }

  @Test
  void scopedGetAndIncidentsFilterByTenant() {
    IncidentService service =
        new IncidentService(
            new AllowAllIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore());
    IncidentRecord tenantA = createCandidate(service, "tenant-a", "flow-a");
    IncidentRecord tenantB = createCandidate(service, "tenant-b", "flow-b");

    Assertions.assertEquals(tenantA, service.get(tenantA.incidentId(), "tenant-a"));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.get(tenantA.incidentId(), "tenant-b"));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.get(tenantA.incidentId(), " "));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.get("inc-999", "tenant-a"));
    Assertions.assertEquals(List.of(tenantA), service.incidents("tenant-a"));
    Assertions.assertEquals(List.of(tenantB), service.incidents("tenant-b"));
    Assertions.assertTrue(service.incidents(" ").isEmpty());
    Assertions.assertTrue(service.incidents(null).isEmpty());
  }

  @Test
  void emptyGroupCreateIsIllegalArgument() {
    IncidentService service =
        new IncidentService(
            new AllowAllIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore());
    CorrelationGroup group = new CorrelationGroup("flow-empty", List.of());
    PromotionResult promo =
        new PromotionResult("flow-empty", Disposition.UNRESOLVED, List.of("EMPTY_GROUP"));

    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.createCandidate(promo, group, "tenant-a", "analyst", AT));
    Assertions.assertTrue(service.incidents("tenant-a").isEmpty());
  }

  @Test
  void blankTenantCreateIsIllegalArgument() {
    IncidentService service =
        new IncidentService(
            new AllowAllIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore());
    CorrelationGroup group = new CorrelationGroup("flow-1", List.of(event("evt-1", "tenant-a")));
    PromotionResult promo = new PromotionService().promote(group);

    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.createCandidate(promo, group, "  ", "analyst", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.createCandidate(promo, group, null, "analyst", AT));
    Assertions.assertTrue(service.incidents("tenant-a").isEmpty());
  }

  @Test
  void blankActorCreateIsIllegalArgumentBeforeAuthorization() {
    IncidentService service =
        new IncidentService(
            new StubIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore());
    CorrelationGroup group = new CorrelationGroup("flow-1", List.of(event("evt-1", "tenant-a")));
    PromotionResult promo = new PromotionService().promote(group);

    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.createCandidate(promo, group, "tenant-a", "  ", AT));
    Assertions.assertTrue(service.incidents("tenant-a").isEmpty());
    Assertions.assertTrue(service.auditTrail().isEmpty());
  }

  private static IncidentRecord createCandidate(
      IncidentService service, String tenantId, String groupKey) {
    CorrelationGroup group =
        new CorrelationGroup(
            groupKey,
            List.of(
                NormalizedEventFactory.builder("evt-1")
                    .tenantId(tenantId)
                    .sourceType("suricata")
                    .disposition(Disposition.PREVENTED)
                    .build(),
                NormalizedEventFactory.builder("evt-2")
                    .tenantId(tenantId)
                    .sourceType("zeek")
                    .sensorId("sensor-2")
                    .disposition(Disposition.DETECTED)
                    .build()));
    PromotionResult promo = new PromotionService().promote(group);
    return service.createCandidate(promo, group, tenantId, "analyst", AT);
  }

  private static NormalizedEvent event(String eventId, String tenantId) {
    return NormalizedEventFactory.builder(eventId).tenantId(tenantId).build();
  }
}
