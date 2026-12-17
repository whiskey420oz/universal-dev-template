package com.freshstartaegis.core;

import com.freshstartaegis.core.application.CorrelationService;
import com.freshstartaegis.core.application.EnrolmentService;
import com.freshstartaegis.core.application.NormalizationService;
import com.freshstartaegis.core.application.PolicyLifecycleService;
import com.freshstartaegis.core.application.ThreatIntelService;
import com.freshstartaegis.core.domain.CorrelationGroup;
import com.freshstartaegis.core.domain.Indicator;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.Policy;
import com.freshstartaegis.core.domain.PolicyState;
import com.freshstartaegis.core.domain.QuarantineException;
import com.freshstartaegis.core.domain.SaveOutcome;
import com.freshstartaegis.core.domain.VendorEvent;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryAuditStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryEnrolmentStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryEventRepository;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryPolicyStore;
import java.time.Duration;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

/**
 * ADR-0009 section 4 tenant reservation: per-tenant repository dedupe/isolation, correlation
 * partitioning, normalization quarantine on a missing tenant, scoped policy/enrolment lookups, and
 * private-vs-global threat-intel visibility.
 */
class TenantScopingTest {

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");
  private static final Instant FETCHED = Instant.parse("2026-12-15T00:00:00Z");

  // --- Repository (InMemoryEventRepository) ---

  @Test
  void sameVendorEventUnderDifferentTenantsIsStoredPerTenant() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    NormalizedEvent tenantA = event("core-a", "tenant-a");
    NormalizedEvent tenantB = event("core-b", "tenant-b");

    SaveOutcome outcomeA = repository.save(tenantA);
    Assertions.assertEquals(tenantA, outcomeA.event());
    Assertions.assertTrue(outcomeA.stored());
    SaveOutcome outcomeB = repository.save(tenantB);
    Assertions.assertEquals(tenantB, outcomeB.event());
    Assertions.assertTrue(outcomeB.stored());

    Assertions.assertEquals(2, repository.count());
    Assertions.assertEquals(1, repository.countByTenant("tenant-a"));
    Assertions.assertEquals(1, repository.countByTenant("tenant-b"));
    Assertions.assertEquals(0, repository.countByTenant("tenant-c"));
  }

  @Test
  void findByTenantIsIsolatedAndReturnsACopy() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    NormalizedEvent tenantA = event("core-a", "tenant-a");
    NormalizedEvent tenantB = event("core-b", "tenant-b");
    repository.save(tenantA);
    repository.save(tenantB);

    Assertions.assertEquals(List.of(tenantA), repository.findByTenant("tenant-a"));
    Assertions.assertEquals(List.of(tenantB), repository.findByTenant("tenant-b"));
    Assertions.assertTrue(repository.findByTenant("tenant-c").isEmpty());

    List<NormalizedEvent> copy = repository.findByTenant("tenant-a");
    copy.clear();
    Assertions.assertEquals(1, repository.countByTenant("tenant-a"));
  }

  @Test
  void blankOrNullTenantSaveIsRejected() {
    InMemoryEventRepository repository = new InMemoryEventRepository();

    Assertions.assertThrows(
        IllegalArgumentException.class, () -> repository.save(eventWithTenant("core-x", "  ")));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> repository.save(eventWithTenant("core-y", null)));
    Assertions.assertEquals(0, repository.count());
  }

  // --- Correlation partitioning ---

  @Test
  void identicalFlowAndTupleAcrossTenantsIsNotMergedButSameTenantIsMerged() {
    CorrelationService service = new CorrelationService();
    NormalizedEvent tenantAFirst = correlatedEvent("core-a1", "tenant-a");
    NormalizedEvent tenantB = correlatedEvent("core-b", "tenant-b");
    NormalizedEvent tenantASecond = correlatedEvent("core-a2", "tenant-a");

    List<CorrelationGroup> crossTenant = service.correlate(List.of(tenantAFirst, tenantB));
    Assertions.assertEquals(2, crossTenant.size());
    Assertions.assertEquals(List.of(tenantAFirst), crossTenant.get(0).events());
    Assertions.assertEquals(List.of(tenantB), crossTenant.get(1).events());

    // Positive control: the same hints within one tenant merge into one group.
    List<CorrelationGroup> sameTenant = service.correlate(List.of(tenantAFirst, tenantASecond));
    Assertions.assertEquals(1, sameTenant.size());
    Assertions.assertEquals(List.of(tenantAFirst, tenantASecond), sameTenant.get(0).events());
  }

  @Test
  void nullTenantEventNeverMerges() {
    CorrelationService service = new CorrelationService();
    NormalizedEvent tenantA = correlatedEvent("core-a", "tenant-a");
    NormalizedEvent unscoped = correlatedEvent("core-u", null);

    List<CorrelationGroup> groups = service.correlate(List.of(tenantA, unscoped));

    Assertions.assertEquals(2, groups.size());
    Assertions.assertEquals(List.of(tenantA), groups.get(0).events());
    Assertions.assertEquals(List.of(unscoped), groups.get(1).events());
  }

  // --- Normalization quarantine ---

  @Test
  void vendorEventWithNullOrBlankTenantIsQuarantined() {
    NormalizationService service = new NormalizationService();

    Assertions.assertThrows(QuarantineException.class, () -> service.normalize(vendor(null)));
    Assertions.assertThrows(QuarantineException.class, () -> service.normalize(vendor("  ")));
    Assertions.assertEquals("tenant-a", service.normalize(vendor("tenant-a")).tenantId());
  }

  // --- Scoped policy lookup ---

  @Test
  void scopedPolicyGetRejectsTenantMismatchIndistinguishablyFromUnknownId() {
    PolicyLifecycleService service =
        new PolicyLifecycleService(
            new AllowAllIdentityPort(), new InMemoryPolicyStore(), new InMemoryAuditStore());
    service.propose(draft("policy-1", "tenant-a"), "analyst", AT);

    Assertions.assertEquals(PolicyState.DRAFT, service.getPolicy("policy-1", "tenant-a").state());

    IllegalArgumentException mismatch =
        Assertions.assertThrows(
            IllegalArgumentException.class, () -> service.getPolicy("policy-1", "tenant-b"));
    IllegalArgumentException unknown =
        Assertions.assertThrows(
            IllegalArgumentException.class, () -> service.getPolicy("missing", "tenant-a"));
    Assertions.assertEquals("unknown policyId: missing", unknown.getMessage());
    Assertions.assertEquals("unknown policyId: policy-1", mismatch.getMessage());
    Assertions.assertEquals(
        unknown.getMessage().replace("missing", "policy-1"), mismatch.getMessage());
  }

  @Test
  void scopedDeployedPolicyIsOnlyVisibleToItsTenant() {
    PolicyLifecycleService service =
        new PolicyLifecycleService(
            new AllowAllIdentityPort(), new InMemoryPolicyStore(), new InMemoryAuditStore());
    service.propose(draft("policy-1", "tenant-a"), "analyst", AT);
    service.review("policy-1", "analyst", AT.plusSeconds(1));
    service.approve("policy-1", "security-admin", AT.plusSeconds(2));
    service.deploy("policy-1", "security-admin", AT.plusSeconds(3));

    Assertions.assertEquals(
        "policy-1", service.deployedPolicy("tenant-a").orElseThrow().policyId());
    Assertions.assertTrue(service.deployedPolicy("tenant-b").isEmpty());
  }

  // --- Scoped enrolment lookup ---

  @Test
  void scopedEnrolmentGetRejectsTenantMismatchAndEndpointsFilterByTenant() {
    EnrolmentService service =
        new EnrolmentService(
            new AllowAllIdentityPort(), new InMemoryEnrolmentStore(), new InMemoryAuditStore());
    service.discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", AT);

    Assertions.assertEquals("tenant-a", service.get("ep-1", "tenant-a").tenantId());
    IllegalArgumentException mismatch =
        Assertions.assertThrows(
            IllegalArgumentException.class, () -> service.get("ep-1", "tenant-b"));
    IllegalArgumentException unknown =
        Assertions.assertThrows(
            IllegalArgumentException.class, () -> service.get("missing", "tenant-a"));
    Assertions.assertEquals("unknown endpointId: missing", unknown.getMessage());
    Assertions.assertEquals(unknown.getMessage().replace("missing", "ep-1"), mismatch.getMessage());

    Assertions.assertEquals(1, service.endpoints("tenant-a").size());
    Assertions.assertTrue(service.endpoints("tenant-b").isEmpty());
  }

  // --- Threat intel tenant visibility ---

  @Test
  void privateIndicatorIsInvisibleToOtherTenantAndGlobalIsVisibleToBoth() {
    ThreatIntelService service = new ThreatIntelService(Duration.ofHours(24));
    service.refresh(
        List.of(
            indicator("ind-private-a", "203.0.113.10", "record-private", "tenant-a", FETCHED),
            indicator("ind-global", "203.0.113.11", "record-global", "global", FETCHED)));
    Instant now = FETCHED.plus(Duration.ofHours(1));

    Assertions.assertTrue(service.lookup("ip", "203.0.113.10", "tenant-b", now).isEmpty());
    Assertions.assertEquals(
        "ind-private-a",
        service
            .lookup("ip", "203.0.113.10", "tenant-a", now)
            .orElseThrow()
            .indicator()
            .indicatorId());
    Assertions.assertEquals(
        "ind-global",
        service
            .lookup("ip", "203.0.113.11", "tenant-a", now)
            .orElseThrow()
            .indicator()
            .indicatorId());
    Assertions.assertEquals(
        "ind-global",
        service
            .lookup("ip", "203.0.113.11", "tenant-b", now)
            .orElseThrow()
            .indicator()
            .indicatorId());
  }

  @Test
  void exactTenantIndicatorWinsOverGlobal() {
    ThreatIntelService service = new ThreatIntelService(Duration.ofHours(24));
    // Same (sourceFeed, sourceRecordId) under both tenants: stored as two cache entries.
    Assertions.assertEquals(
        2,
        service.refresh(
            List.of(
                indicator("ind-exact-a", "203.0.113.12", "record-shared", "tenant-a", FETCHED),
                indicator(
                    "ind-global-newer",
                    "203.0.113.12",
                    "record-shared",
                    "global",
                    FETCHED.plus(Duration.ofHours(2))))));
    Instant now = FETCHED.plus(Duration.ofHours(3));

    Assertions.assertEquals(
        "ind-exact-a",
        service
            .lookup("ip", "203.0.113.12", "tenant-a", now)
            .orElseThrow()
            .indicator()
            .indicatorId());
    Assertions.assertEquals(
        "ind-global-newer",
        service
            .lookup("ip", "203.0.113.12", "tenant-b", now)
            .orElseThrow()
            .indicator()
            .indicatorId());
  }

  @Test
  void refreshRejectsBlankTenantAndLookupRejectsBlankTenantParam() {
    ThreatIntelService service = new ThreatIntelService(Duration.ofHours(24));

    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            service.refresh(
                List.of(indicator("ind-blank", "203.0.113.13", "record-blank", "  ", FETCHED))));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.lookup("ip", "203.0.113.13", "  ", FETCHED));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.lookup("ip", "203.0.113.13", null, FETCHED));
  }

  private static NormalizedEvent event(String eventId, String tenantId) {
    return eventWithTenant(eventId, tenantId);
  }

  private static NormalizedEvent eventWithTenant(String eventId, String tenantId) {
    return NormalizedEventFactory.builder(eventId)
        .vendorEventId("vendor-1")
        .tenantId(tenantId)
        .build();
  }

  private static NormalizedEvent correlatedEvent(String eventId, String tenantId) {
    return NormalizedEventFactory.builder(eventId)
        .tenantId(tenantId)
        .flowId("flow-1")
        .observed(AT)
        .tuple("192.0.2.10", "198.51.113.20", 12345, 443, "tcp")
        .build();
  }

  private static VendorEvent vendor(String tenantId) {
    return new VendorEvent(
        "suricata",
        "sensor-1",
        "vendor-1",
        AT,
        "drop",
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

  private static Policy draft(String policyId, String tenantId) {
    return new Policy(policyId, "1.0", "BLOCK", null, PolicyState.DRAFT, tenantId);
  }

  private static Indicator indicator(
      String indicatorId, String value, String sourceRecordId, String tenantId, Instant fetchedAt) {
    return new Indicator(
        indicatorId, "ip", value, "feed-a", sourceRecordId, fetchedAt, null, false, tenantId);
  }
}
