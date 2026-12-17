package com.freshstartaegis.core;

import com.freshstartaegis.core.application.EnrolmentService;
import com.freshstartaegis.core.application.PolicyLifecycleService;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.EnrolmentState;
import com.freshstartaegis.core.domain.IdentityPort;
import com.freshstartaegis.core.domain.Policy;
import com.freshstartaegis.core.domain.PolicyState;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryAuditStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryEnrolmentStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryPolicyStore;
import com.freshstartaegis.core.infrastructure.stubs.StubIdentityPort;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

/**
 * ST-3 audit completeness (RL05 section 7; D3): every successful mutation on the enrolment and
 * policy happy chains produces exactly one audit record, in transition order, and a denied
 * enrolment attempt produces an {@code AUTH_DENIED} record with no state change.
 *
 * <p>Both happy chains run behind the shared {@link AllowAllIdentityPort} fake.
 */
class AuditCompletenessTest {

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");

  /**
   * Selective fake for the denied-transition scenario only: allows {@code admin}, denies everyone
   * else. {@link AllowAllIdentityPort} cannot express "denied on the same service that previously
   * succeeded", which that scenario needs.
   */
  private static final class AdminOnlyIdentityPort implements IdentityPort {

    @Override
    public boolean authenticate(String subjectRef) {
      return "admin".equals(subjectRef);
    }

    @Override
    public boolean authorize(String subjectRef, String action) {
      return "admin".equals(subjectRef);
    }
  }

  @Test
  void enrolmentHappyChainProducesExactlyOneAuditRecordPerTransition() {
    EnrolmentService service =
        new EnrolmentService(
            new AllowAllIdentityPort(), new InMemoryEnrolmentStore(), new InMemoryAuditStore());

    service.discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", AT);
    assertLastAudit(service.auditTrail(), "DISCOVER", 1);
    service.beginEnrolment("ep-1", "admin", AT.plusSeconds(1));
    assertLastAudit(service.auditTrail(), "BEGIN_ENROLMENT", 2);
    service.startEnrolment("ep-1", "admin", AT.plusSeconds(2));
    assertLastAudit(service.auditTrail(), "START_ENROLMENT", 3);
    service.markAuthenticated("ep-1", "admin", AT.plusSeconds(3));
    assertLastAudit(service.auditTrail(), "AUTHENTICATED", 4);
    service.markConfigured("ep-1", "admin", AT.plusSeconds(4));
    assertLastAudit(service.auditTrail(), "CONFIGURED", 5);
    service.markActive("ep-1", "admin", AT.plusSeconds(5));
    assertLastAudit(service.auditTrail(), "ACTIVE", 6);

    Assertions.assertEquals(EnrolmentState.ACTIVE, service.get("ep-1").state());
    Assertions.assertEquals(
        List.of(
            "DISCOVER",
            "BEGIN_ENROLMENT",
            "START_ENROLMENT",
            "AUTHENTICATED",
            "CONFIGURED",
            "ACTIVE"),
        actions(service.auditTrail()));
  }

  @Test
  void policyChainViaApproveExceptionProducesExactlyOneAuditRecordPerTransition() {
    PolicyLifecycleService service =
        new PolicyLifecycleService(
            new AllowAllIdentityPort(), new InMemoryPolicyStore(), new InMemoryAuditStore());
    Policy draft = new Policy("policy-1", "1.0", "BLOCK", null, PolicyState.DRAFT, "tenant-a");

    service.propose(draft, "analyst", AT);
    assertLastAudit(service.auditTrail(), "PROPOSE", 1);
    service.review("policy-1", "analyst", AT.plusSeconds(1));
    assertLastAudit(service.auditTrail(), "REVIEW", 2);
    service.approveException(
        "policy-1", "soc-lead", "high-risk allow", AT.plusSeconds(3600), AT.plusSeconds(2));
    assertLastAudit(service.auditTrail(), "APPROVE_EXCEPTION", 3);
    service.deploy("policy-1", "soc-lead", AT.plusSeconds(3));
    assertLastAudit(service.auditTrail(), "DEPLOY", 4);

    Assertions.assertEquals(PolicyState.DEPLOYED, service.getPolicy("policy-1").state());
    Assertions.assertEquals("policy-1", service.deployedPolicy().orElseThrow().policyId());
    Assertions.assertEquals(
        List.of("PROPOSE", "REVIEW", "APPROVE_EXCEPTION", "DEPLOY"), actions(service.auditTrail()));
    Assertions.assertEquals("high-risk allow", service.auditTrail().get(2).detail());
  }

  @Test
  void deniedEnrolmentDiscoverAddsAuthDeniedAndStoresNothing() {
    EnrolmentService service =
        new EnrolmentService(
            new StubIdentityPort(), new InMemoryEnrolmentStore(), new InMemoryAuditStore());

    IllegalStateException thrown =
        Assertions.assertThrows(
            IllegalStateException.class,
            () -> service.discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "intruder", AT));

    Assertions.assertEquals("unauthorized", thrown.getMessage());
    Assertions.assertTrue(service.endpoints().isEmpty());
    Assertions.assertThrows(IllegalArgumentException.class, () -> service.get("ep-1"));
    Assertions.assertEquals(List.of("AUTH_DENIED"), actions(service.auditTrail()));
    Assertions.assertEquals("intruder", service.auditTrail().get(0).actor());
    Assertions.assertEquals("ep-1", service.auditTrail().get(0).targetId());
  }

  @Test
  void deniedEnrolmentTransitionAddsAuthDeniedAndLeavesStateUnchanged() {
    EnrolmentService service =
        new EnrolmentService(
            new AdminOnlyIdentityPort(), new InMemoryEnrolmentStore(), new InMemoryAuditStore());
    service.discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", AT);

    Assertions.assertThrows(
        IllegalStateException.class,
        () -> service.beginEnrolment("ep-1", "intruder", AT.plusSeconds(1)));

    Assertions.assertEquals(EnrolmentState.DISCOVERED, service.get("ep-1").state());
    Assertions.assertEquals(List.of("DISCOVER", "AUTH_DENIED"), actions(service.auditTrail()));
  }

  private static List<String> actions(List<AuditRecord> trail) {
    return trail.stream().map(AuditRecord::action).toList();
  }

  private static void assertLastAudit(
      List<AuditRecord> trail, String expectedAction, int expectedSize) {
    Assertions.assertEquals(expectedSize, trail.size(), expectedAction);
    Assertions.assertEquals(expectedAction, trail.get(trail.size() - 1).action());
  }
}
