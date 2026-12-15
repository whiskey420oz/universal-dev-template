package com.freshstartaegis.core;

import com.freshstartaegis.core.application.PolicyLifecycleService;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.Policy;
import com.freshstartaegis.core.domain.PolicyState;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

class PolicyLifecycleTest {

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");

  private final PolicyLifecycleService service = new PolicyLifecycleService();

  @Test
  void happyPathProposeReviewApproveDeployIsAudited() {
    service.propose(draft("policy-1"), "analyst", AT);
    service.review("policy-1", "analyst", AT.plusSeconds(1));
    service.approve("policy-1", "security-admin", AT.plusSeconds(2));
    Policy deployed = service.deploy("policy-1", "security-admin", AT.plusSeconds(3));

    Assertions.assertEquals(PolicyState.DEPLOYED, deployed.state());
    Assertions.assertEquals(PolicyState.DEPLOYED, service.getPolicy("policy-1").state());
    Assertions.assertEquals("policy-1", service.deployedPolicy().orElseThrow().policyId());
    List<AuditRecord> trail = service.auditTrail();
    Assertions.assertEquals(4, trail.size());
    Assertions.assertEquals(
        List.of("PROPOSE", "REVIEW", "APPROVE", "DEPLOY"),
        trail.stream().map(AuditRecord::action).toList());
  }

  @Test
  void deployFromDraftIsRejected() {
    service.propose(draft("policy-1"), "analyst", AT);

    Assertions.assertThrows(
        IllegalStateException.class, () -> service.deploy("policy-1", "security-admin", AT));
    Assertions.assertEquals(PolicyState.DRAFT, service.getPolicy("policy-1").state());
  }

  @Test
  void rollbackAfterSecondDeployRestoresFirst() {
    approve("policy-1");
    service.deploy("policy-1", "security-admin", AT.plusSeconds(10));
    approve("policy-2");
    service.deploy("policy-2", "security-admin", AT.plusSeconds(20));

    Assertions.assertEquals(PolicyState.SUPERSEDED, service.getPolicy("policy-1").state());
    Assertions.assertEquals("policy-2", service.deployedPolicy().orElseThrow().policyId());

    Policy restored = service.rollback("security-admin", AT.plusSeconds(30));

    Assertions.assertEquals("policy-1", restored.policyId());
    Assertions.assertEquals(PolicyState.DEPLOYED, service.getPolicy("policy-1").state());
    Assertions.assertEquals(PolicyState.SUPERSEDED, service.getPolicy("policy-2").state());
    Assertions.assertEquals("policy-1", service.deployedPolicy().orElseThrow().policyId());
    List<AuditRecord> trail = service.auditTrail();
    Assertions.assertEquals("ROLLBACK", trail.get(trail.size() - 1).action());
    Assertions.assertEquals("policy-1", trail.get(trail.size() - 1).targetId());
  }

  @Test
  void approveExceptionBlankJustificationIsRejected() {
    service.propose(draft("policy-1"), "analyst", AT);
    service.review("policy-1", "analyst", AT.plusSeconds(1));

    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            service.approveException(
                "policy-1", "soc-lead", "  ", AT.plusSeconds(3600), AT.plusSeconds(2)));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            service.approveException(
                "policy-1", "soc-lead", null, AT.plusSeconds(3600), AT.plusSeconds(2)));
    Assertions.assertEquals(PolicyState.IN_REVIEW, service.getPolicy("policy-1").state());
  }

  @Test
  void approveExceptionExpiredIsRejected() {
    service.propose(draft("policy-1"), "analyst", AT);
    service.review("policy-1", "analyst", AT.plusSeconds(1));

    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            service.approveException(
                "policy-1", "soc-lead", "risk accepted", AT.plusSeconds(2), AT.plusSeconds(2)));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            service.approveException(
                "policy-1", "soc-lead", "risk accepted", AT.plusSeconds(1), AT.plusSeconds(2)));
    Assertions.assertEquals(PolicyState.IN_REVIEW, service.getPolicy("policy-1").state());
  }

  @Test
  void approveExceptionWithJustificationAndFutureExpiryApprovesAndAuditsJustification() {
    service.propose(draft("policy-1"), "analyst", AT);
    service.review("policy-1", "analyst", AT.plusSeconds(1));

    Policy approved =
        service.approveException(
            "policy-1", "soc-lead", "high-risk allow", AT.plusSeconds(3600), AT.plusSeconds(2));

    Assertions.assertEquals(PolicyState.APPROVED, approved.state());
    List<AuditRecord> trail = service.auditTrail();
    AuditRecord last = trail.get(trail.size() - 1);
    Assertions.assertEquals("APPROVE_EXCEPTION", last.action());
    Assertions.assertEquals("high-risk allow", last.detail());
  }

  @Test
  void rejectFromReviewEndsInRejected() {
    service.propose(draft("policy-1"), "analyst", AT);
    service.review("policy-1", "analyst", AT.plusSeconds(1));

    Policy rejected = service.reject("policy-1", "security-admin", AT.plusSeconds(2));

    Assertions.assertEquals(PolicyState.REJECTED, rejected.state());
    Assertions.assertEquals(PolicyState.REJECTED, service.getPolicy("policy-1").state());
    Assertions.assertEquals(
        "REJECT", service.auditTrail().get(service.auditTrail().size() - 1).action());
  }

  @Test
  void unknownIdIsRejected() {
    Assertions.assertThrows(IllegalArgumentException.class, () -> service.getPolicy("missing"));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.review("missing", "analyst", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.deploy("missing", "security-admin", AT));
  }

  private void approve(String policyId) {
    service.propose(draft(policyId), "analyst", AT);
    service.review(policyId, "analyst", AT.plusSeconds(1));
    service.approve(policyId, "security-admin", AT.plusSeconds(2));
  }

  private static Policy draft(String policyId) {
    return new Policy(policyId, "1.0", "BLOCK", null, PolicyState.DRAFT);
  }
}
