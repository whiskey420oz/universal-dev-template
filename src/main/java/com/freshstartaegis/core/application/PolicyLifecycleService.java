package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.AuditStore;
import com.freshstartaegis.core.domain.IdentityPort;
import com.freshstartaegis.core.domain.Policy;
import com.freshstartaegis.core.domain.PolicyState;
import com.freshstartaegis.core.domain.PolicyStore;
import java.time.Instant;
import java.util.List;
import java.util.Objects;
import java.util.Optional;

/**
 * Policy lifecycle (RL04 section 4; RL05 section 1 exceptions). Policy records, the deployed record
 * and the single rollback target live in the injected {@link PolicyStore} (in-memory stub or
 * durable, e.g. SQLite), so they survive a restart when a durable store is wired. The audit trail
 * lives in the injected {@link AuditStore} (this service's own disjoint instance), so it likewise
 * survives a restart when a durable audit store is wired.
 *
 * <p>Path: {@code DRAFT -> IN_REVIEW -> APPROVED -> DEPLOYED}, with {@code REJECTED} reachable from
 * review and {@code SUPERSEDED} for a deployed policy displaced by a newer deploy. There is no
 * feed-to-verdict direct path: an indicator-derived policy still passes review, approval and
 * deployment here. Exception approval (the Security Administrator / SOC Lead authority in RL05)
 * additionally requires a recorded justification and a future expiration; both are checked here and
 * the justification is preserved in the audit trail. Every successful transition is audited with
 * the caller-supplied actor and instant; no transition reads a clock.
 *
 * <p>Authorization gate (S5, deny-by-default): every mutating method first requires a non-blank
 * actor (blank actor raises {@link IllegalArgumentException} before any authorization check and
 * writes no audit record) and {@code identityPort.authorize(actor, "policy.manage")}. A denied
 * actor is audited as {@code AUTH_DENIED} (with the attempted action as the audit detail) and then
 * rejected with {@code IllegalStateException("unauthorized")}; nothing is mutated. The gate runs
 * before unknown-id, state, and justification checks. Validation order for {@code propose} is: null
 * policy ({@link IllegalArgumentException}) -&gt; blank actor -&gt; authorization -&gt; field/state
 * checks; the null-policy check precedes the gate because there is no policy id to use as the
 * {@code AUTH_DENIED} target (a non-null policy contributes its id, or the literal {@code "policy"}
 * if that id is null). For {@code rollback}, the {@code AUTH_DENIED} target is the remembered
 * {@code previousDeployedId}, or the literal {@code "policy"} when no rollback target is known yet.
 *
 * <p>Only one policy is deployed at a time. Deploying a new policy supersedes the currently
 * deployed one and remembers it as the single rollback target; rollback swaps the displaced policy
 * back into that slot. Unknown policy ids raise {@link IllegalArgumentException}; transitions from
 * the wrong state raise {@link IllegalStateException}.
 *
 * <p>Tenant (ADR-0009 section 4): {@code propose} rejects a blank {@code tenantId} (after the
 * authorization gate, with the other field checks), every audit record carries the policy's tenant,
 * and {@code AUTH_DENIED} audits carry the target policy's tenant when the policy exists, else
 * {@code null} (for {@code propose}, the attempted policy's tenant). The scoped lookups {@link
 * #getPolicy(String, String)} and {@link #deployedPolicy(String)} fail closed: an unknown id and a
 * tenant mismatch raise the same indistinguishable {@link IllegalArgumentException}, and the scoped
 * deployed lookup is empty on a mismatch. The unscoped {@link #getPolicy(String)} / {@link
 * #deployedPolicy()} remain only as legacy-stub compatibility (flagged for the RL08 packet); new
 * callers must use the scoped forms.
 */
public final class PolicyLifecycleService {

  private static final String MANAGE_ACTION = "policy.manage";

  private final IdentityPort identityPort;
  private final PolicyStore policyStore;
  private final AuditStore auditStore;

  public PolicyLifecycleService(
      IdentityPort identityPort, PolicyStore policyStore, AuditStore auditStore) {
    if (identityPort == null) {
      throw new IllegalArgumentException("identityPort must not be null");
    }
    if (policyStore == null) {
      throw new IllegalArgumentException("policyStore must not be null");
    }
    if (auditStore == null) {
      throw new IllegalArgumentException("auditStore must not be null");
    }
    this.identityPort = identityPort;
    this.policyStore = policyStore;
    this.auditStore = auditStore;
  }

  public Policy propose(Policy policy, String actor, Instant at) {
    if (policy == null) {
      throw new IllegalArgumentException("policy must not be null");
    }
    requireAuthorized(
        actor,
        "PROPOSE",
        policy.policyId() != null ? policy.policyId() : "policy",
        at,
        blankToNull(policy.tenantId()));
    requireNonBlank(policy.policyId(), "policyId");
    requireNonBlank(policy.version(), "version");
    requireNonBlank(policy.action(), "action");
    requireNonBlank(policy.tenantId(), "tenantId");
    if (policy.state() != PolicyState.DRAFT) {
      throw new IllegalStateException("policy must be DRAFT to propose: " + policy.policyId());
    }
    if (policyStore.findByPolicyId(policy.policyId()).isPresent()) {
      throw new IllegalArgumentException("duplicate policyId: " + policy.policyId());
    }
    policyStore.save(policy);
    addAudit(actor, "PROPOSE", policy.policyId(), at, null, policy.tenantId());
    return policy;
  }

  public Policy review(String policyId, String actor, Instant at) {
    requireAuthorized(actor, "REVIEW", policyId, at, tenantOfPolicy(policyId));
    return transition(
        policyId, PolicyState.DRAFT, PolicyState.IN_REVIEW, actor, at, "REVIEW", null);
  }

  public Policy approve(String policyId, String actor, Instant at) {
    requireAuthorized(actor, "APPROVE", policyId, at, tenantOfPolicy(policyId));
    return transition(
        policyId, PolicyState.IN_REVIEW, PolicyState.APPROVED, actor, at, "APPROVE", null);
  }

  public Policy approveException(
      String policyId, String actor, String justification, Instant expiresAt, Instant at) {
    requireAuthorized(actor, "APPROVE_EXCEPTION", policyId, at, tenantOfPolicy(policyId));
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
    policyStore.save(updated);
    addAudit(actor, "APPROVE_EXCEPTION", policyId, at, justification, current.tenantId());
    return updated;
  }

  public Policy deploy(String policyId, String actor, Instant at) {
    requireAuthorized(actor, "DEPLOY", policyId, at, tenantOfPolicy(policyId));
    Policy current = requirePolicy(policyId);
    if (current.state() != PolicyState.APPROVED) {
      throw new IllegalStateException("policy must be APPROVED to deploy: " + policyId);
    }
    Optional<Policy> deployed = deployedPolicy();
    policyStore.saveRollbackTargetId(deployed.map(Policy::policyId).orElse(null));
    if (deployed.isPresent()) {
      policyStore.save(deployed.get().withState(PolicyState.SUPERSEDED));
    }
    Policy updated = current.withState(PolicyState.DEPLOYED);
    policyStore.save(updated);
    addAudit(actor, "DEPLOY", policyId, at, null, current.tenantId());
    return updated;
  }

  public Policy rollback(String actor, Instant at) {
    String previousDeployedId = policyStore.findRollbackTargetId().orElse(null);
    requireAuthorized(
        actor,
        "ROLLBACK",
        previousDeployedId != null ? previousDeployedId : "policy",
        at,
        tenantOfPolicy(previousDeployedId));
    if (previousDeployedId == null) {
      throw new IllegalStateException("no previous deployed policy to roll back to");
    }
    Policy previous = policyStore.findByPolicyId(previousDeployedId).orElse(null);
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
      policyStore.save(deployed.get().withState(PolicyState.SUPERSEDED));
    }
    Policy restored = previous.withState(PolicyState.DEPLOYED);
    policyStore.save(restored);
    policyStore.saveRollbackTargetId(displacedId);
    addAudit(actor, "ROLLBACK", restored.policyId(), at, null, restored.tenantId());
    return restored;
  }

  public Policy reject(String policyId, String actor, Instant at) {
    requireAuthorized(actor, "REJECT", policyId, at, tenantOfPolicy(policyId));
    return transition(
        policyId, PolicyState.IN_REVIEW, PolicyState.REJECTED, actor, at, "REJECT", null);
  }

  /**
   * Legacy unscoped lookup kept only for stub compatibility (RL08 packet): returns the policy
   * regardless of tenant. New callers must use {@link #getPolicy(String, String)}.
   */
  public Policy getPolicy(String policyId) {
    return requirePolicy(policyId);
  }

  /**
   * Tenant-scoped lookup (ADR-0009 section 4): returns the policy only when it exists and belongs
   * to {@code tenantId}. An unknown id and a tenant mismatch (including a blank tenant) raise the
   * same indistinguishable {@link IllegalArgumentException}, so a caller cannot probe for another
   * tenant's policy ids.
   */
  public Policy getPolicy(String policyId, String tenantId) {
    Policy policy = policyStore.findByPolicyId(policyId).orElse(null);
    if (policy == null || !Objects.equals(policy.tenantId(), tenantId)) {
      throw new IllegalArgumentException("unknown policyId: " + policyId);
    }
    return policy;
  }

  /**
   * Legacy unscoped deployed lookup kept only for stub compatibility (RL08 packet); internally the
   * single-deployed-slot deploy/rollback semantics still rely on it. New callers must use {@link
   * #deployedPolicy(String)}.
   */
  public Optional<Policy> deployedPolicy() {
    return policyStore.findDeployed();
  }

  /**
   * Tenant-scoped deployed lookup (ADR-0009 section 4): present only when the deployed policy
   * belongs to {@code tenantId}; a null/blank tenant or a tenant mismatch yields empty.
   */
  public Optional<Policy> deployedPolicy(String tenantId) {
    if (tenantId == null || tenantId.isBlank()) {
      return Optional.empty();
    }
    return policyStore.findDeployed(tenantId);
  }

  public List<AuditRecord> auditTrail() {
    return List.copyOf(auditStore.findAll());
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
    policyStore.save(updated);
    addAudit(actor, action, policyId, at, detail, current.tenantId());
    return updated;
  }

  private void requireAuthorized(
      String actor, String action, String targetIdForAudit, Instant at, String tenantIdForAudit) {
    requireNonBlank(actor, "actor");
    if (!identityPort.authorize(actor, MANAGE_ACTION)) {
      addAudit(actor, "AUTH_DENIED", targetIdForAudit, at, action, tenantIdForAudit);
      throw new IllegalStateException("unauthorized");
    }
  }

  private Policy requirePolicy(String policyId) {
    return policyStore
        .findByPolicyId(policyId)
        .orElseThrow(() -> new IllegalArgumentException("unknown policyId: " + policyId));
  }

  private void addAudit(
      String actor, String action, String targetId, Instant at, String detail, String tenantId) {
    auditStore.append(new AuditRecord(actor, action, targetId, at, detail, tenantId));
  }

  /**
   * Tenant of the stored policy, or {@code null} when no such policy exists (for denied audits).
   */
  private String tenantOfPolicy(String policyId) {
    if (policyId == null) {
      return null;
    }
    Policy policy = policyStore.findByPolicyId(policyId).orElse(null);
    return policy == null ? null : blankToNull(policy.tenantId());
  }

  private static String blankToNull(String value) {
    return value == null || value.isBlank() ? null : value;
  }

  private static void requireNonBlank(String value, String fieldName) {
    if (value == null || value.isBlank()) {
      throw new IllegalArgumentException(fieldName + " must not be null or blank");
    }
  }
}
