package com.freshstartaegis.core.domain;

/**
 * Versioned policy (RL04 section 4).
 *
 * <p>Immutable. {@code indicatorRef} is nullable when the policy is not derived from a threat
 * indicator. Lifecycle transitions are made by copying via {@link #withState(PolicyState)}; the
 * lifecycle rules themselves live in {@code PolicyLifecycleService}.
 *
 * <p>{@code tenantId} (ADR-0009 section 4 reservation) is the last component, nullable in this
 * record itself; {@code PolicyLifecycleService.propose} rejects a blank tenant and audit records
 * carry the policy's tenant.
 */
public record Policy(
    String policyId,
    String version,
    String action,
    String indicatorRef,
    PolicyState state,
    String tenantId) {

  /** Returns a copy of this policy with the given lifecycle state. */
  public Policy withState(PolicyState newState) {
    return new Policy(policyId, version, action, indicatorRef, newState, tenantId);
  }
}
