package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.Policy;
import com.freshstartaegis.core.domain.PolicyState;
import java.time.Instant;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;

/**
 * In-memory policy lifecycle (RL04 section 4; RL05 section 1 exceptions).
 *
 * <p>Path: {@code DRAFT -> IN_REVIEW -> APPROVED -> DEPLOYED}, with {@code REJECTED} reachable from
 * review and {@code SUPERSEDED} for a deployed policy displaced by a newer deploy. There is no
 * feed-to-verdict direct path: an indicator-derived policy still passes review, approval and
 * deployment here. Exception approval (the Security Administrator / SOC Lead authority in RL05)
 * additionally requires a recorded justification and a future expiration; both are checked here and
 * the justification is preserved in the audit trail. Every successful transition is audited with
 * the caller-supplied actor and instant; no transition reads a clock.
 *
 * <p>Only one policy is deployed at a time. Deploying a new policy supersedes the currently
 * deployed one and remembers it as the single rollback target; rollback swaps the displaced policy
 * back into that slot. Unknown policy ids raise {@link IllegalArgumentException}; transitions from
 * the wrong state raise {@link IllegalStateException}.
 */
public final class PolicyLifecycleService {

  private final Map<String, Policy> policies = new LinkedHashMap<>();
  private final List<AuditRecord> auditRecords = new ArrayList<>();
  private String previousDeployedId;

  public Policy propose(Policy policy, String actor, Instant at) {
    if (policy == null) {
      throw new IllegalArgumentException("policy must not be null");
    }
    requireNonBlank(policy.policyId(), "policyId");
    requireNonBlank(policy.version(), "version");
    requireNonBlank(policy.action(), "action");
    if (policy.state() != PolicyState.DRAFT) {
      throw new IllegalStateException("policy must be DRAFT to propose: " + policy.policyId());
    }
    if (policies.containsKey(policy.policyId())) {
      throw new IllegalArgumentException("duplicate policyId: " + policy.policyId());
    }
    policies.put(policy.policyId(), policy);
    addAudit(actor, "PROPOSE", policy.policyId(), at, null);
    return policy;
  }

  public Policy review(String policyId, String actor, Instant at) {
    return transition(
        policyId, PolicyState.DRAFT, PolicyState.IN_REVIEW, actor, at, "REVIEW", null);
  }

  public Policy approve(String policyId, String actor, Instant at) {
    return transition(
        policyId, PolicyState.IN_REVIEW, PolicyState.APPROVED, actor, at, "APPROVE", null);
  }

  public Policy approveException(
      String policyId, String actor, String justification, Instant expiresAt, Instant at) {
    Policy current = requirePolicy(policyId);
    if (current.state() != PolicyState.IN_REVIEW) {
      throw new IllegalStateException(
          "policy must be IN_REVIEW to approve with exception: " + policyId);
    }
    if (justification == null
        || justification.isBlank()
        || expiresAt == null
        || at == null
        || !expiresAt.isAfter(at)) {
      throw new IllegalArgumentException(
          "exception approval requires a justification and an expiration after the approval time");
    }
    Policy updated = current.withState(PolicyState.APPROVED);
    policies.put(policyId, updated);
    addAudit(actor, "APPROVE_EXCEPTION", policyId, at, justification);
    return updated;
  }

  public Policy deploy(String policyId, String actor, Instant at) {
    Policy current = requirePolicy(policyId);
    if (current.state() != PolicyState.APPROVED) {
      throw new IllegalStateException("policy must be APPROVED to deploy: " + policyId);
    }
    Optional<Policy> deployed = deployedPolicy();
    previousDeployedId = deployed.map(Policy::policyId).orElse(null);
    if (deployed.isPresent()) {
      policies.put(deployed.get().policyId(), deployed.get().withState(PolicyState.SUPERSEDED));
    }
    Policy updated = current.withState(PolicyState.DEPLOYED);
    policies.put(policyId, updated);
    addAudit(actor, "DEPLOY", policyId, at, null);
    return updated;
  }

  public Policy rollback(String actor, Instant at) {
    if (previousDeployedId == null) {
      throw new IllegalStateException("no previous deployed policy to roll back to");
    }
    Policy previous = policies.get(previousDeployedId);
    if (previous == null) {
      throw new IllegalStateException("previous deployed policy not found: " + previousDeployedId);
    }
    Optional<Policy> deployed = deployedPolicy();
    if (deployed.isPresent() && deployed.get().policyId().equals(previousDeployedId)) {
      throw new IllegalStateException(
          "previous deployed policy is already deployed: " + previousDeployedId);
    }
    String displacedId = deployed.map(Policy::policyId).orElse(null);
    if (deployed.isPresent()) {
      policies.put(displacedId, deployed.get().withState(PolicyState.SUPERSEDED));
    }
    Policy restored = previous.withState(PolicyState.DEPLOYED);
    policies.put(previousDeployedId, restored);
    previousDeployedId = displacedId;
    addAudit(actor, "ROLLBACK", restored.policyId(), at, null);
    return restored;
  }

  public Policy reject(String policyId, String actor, Instant at) {
    return transition(
        policyId, PolicyState.IN_REVIEW, PolicyState.REJECTED, actor, at, "REJECT", null);
  }

  public Policy getPolicy(String policyId) {
    return requirePolicy(policyId);
  }

  public Optional<Policy> deployedPolicy() {
    for (Policy policy : policies.values()) {
      if (policy.state() == PolicyState.DEPLOYED) {
        return Optional.of(policy);
      }
    }
    return Optional.empty();
  }

  public List<AuditRecord> auditTrail() {
    return List.copyOf(auditRecords);
  }

  private Policy transition(
      String policyId,
      PolicyState expected,
      PolicyState next,
      String actor,
      Instant at,
      String action,
      String detail) {
    Policy current = requirePolicy(policyId);
    if (current.state() != expected) {
      throw new IllegalStateException(
          "policy must be " + expected + " for " + action + ": " + policyId);
    }
    Policy updated = current.withState(next);
    policies.put(policyId, updated);
    addAudit(actor, action, policyId, at, detail);
    return updated;
  }

  private Policy requirePolicy(String policyId) {
    Policy policy = policies.get(policyId);
    if (policy == null) {
      throw new IllegalArgumentException("unknown policyId: " + policyId);
    }
    return policy;
  }

  private void addAudit(String actor, String action, String targetId, Instant at, String detail) {
    auditRecords.add(new AuditRecord(actor, action, targetId, at, detail));
  }

  private static void requireNonBlank(String value, String fieldName) {
    if (value == null || value.isBlank()) {
      throw new IllegalArgumentException(fieldName + " must not be null or blank");
    }
  }
}
