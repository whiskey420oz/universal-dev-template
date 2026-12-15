package com.freshstartaegis.core.domain;

import java.util.List;
import java.util.Optional;

/**
 * Policy record store port: persistence behind {@code PolicyLifecycleService}, so policy records,
 * the currently deployed policy, and the single rollback target survive a restart when a durable
 * implementation is wired.
 *
 * <p>Derivation from the service's previous in-memory structures: records were kept in a map keyed
 * by {@code policyId} alone (so the id-only service operations -- review, approve, deploy, reject,
 * {@code getPolicy(policyId)} -- need {@link #findByPolicyId(String)}), a transition replaced the
 * record under that id in place, the deployed policy was the first record found by scanning for
 * {@code state == DEPLOYED}, and a single global {@code previousDeployedId} field held the one
 * rollback target. This port preserves those semantics over records keyed by the composite {@code
 * (tenantId, policyId, version)}: {@link #find}, {@link #save} and {@link #listVersions} address a
 * record (or all versions of one policy under one tenant) by that composite key, while {@link
 * #findByPolicyId} keeps the service's id-only addressing. Through the service a {@code policyId}
 * is still unique (propose rejects a duplicate), so the id-only lookup normally resolves to the one
 * stored record; if records were saved directly into the store under several tenants/versions for
 * one {@code policyId}, {@link #findByPolicyId} returns the first inserted of them, mirroring the
 * old map.
 *
 * <p>There is no separate deployed pointer: deployment is the {@code DEPLOYED} state on the record
 * itself (deploying supersedes the previously deployed record by saving it with {@code SUPERSEDED}
 * state), so {@link #findDeployed()} / {@link #findDeployed(String)} return the first {@code
 * DEPLOYED} record in insertion order. The rollback pointer, by contrast, is a separate single
 * global value -- the {@code previousDeployedId} the service remembered across a deploy, swapped on
 * rollback -- because {@code rollback} carries no tenant or policy selector. It is exposed by
 * {@link #findRollbackTargetId()} / {@link #saveRollbackTargetId(String)} and is not per tenant or
 * per policy.
 *
 * <p>Implementations must preserve insertion order: {@link #listVersions} returns records in the
 * order they were first inserted, and {@link #save} replaces an existing record in place (keyed by
 * its composite key) without changing its position. Lookups are exact: components are matched
 * as-is, with no trimming or normalization, and a null/blank component matches nothing
 * (fail-closed; in particular a null/blank tenant id yields empty results). The audit trail is not
 * part of this port: it remains in memory in {@code PolicyLifecycleService} (audit persistence is a
 * later ADR-0011 step).
 *
 * <p>Callers depend only on this interface, never on a concrete implementation.
 */
public interface PolicyStore {

  /**
   * Returns the record stored under {@code (tenantId, policyId, version)}, or {@link
   * Optional#empty()} when no such record exists (including any null/blank component).
   */
  Optional<Policy> find(String tenantId, String policyId, String version);

  /**
   * Returns the first-inserted record stored under {@code policyId} (across tenants and versions),
   * or {@link Optional#empty()} when no such record exists (including a null/blank policy id). This
   * is the lookup behind the service's id-only operations.
   */
  Optional<Policy> findByPolicyId(String policyId);

  /**
   * Inserts {@code record} under its {@code (tenantId, policyId, version)} key, or replaces the
   * record already stored under that key in place, and returns {@code record} as stored.
   *
   * @throws IllegalArgumentException if {@code record} is null or its {@code tenantId}, {@code
   *     policyId} or {@code version} component is null or blank (the components form the key)
   */
  Policy save(Policy record);

  /**
   * Returns all versions of {@code policyId} stored under {@code tenantId}, in insertion order, as
   * a defensive copy; empty when none exist (including a null/blank component).
   */
  List<Policy> listVersions(String tenantId, String policyId);

  /**
   * Returns the first {@code DEPLOYED} record in insertion order, or {@link Optional#empty()} when
   * no record is deployed. Deployment is derived from the record's state, not a pointer.
   */
  Optional<Policy> findDeployed();

  /**
   * Returns the first {@code DEPLOYED} record belonging to {@code tenantId} in insertion order, or
   * {@link Optional#empty()} when none exists (including a null/blank tenant id).
   */
  Optional<Policy> findDeployed(String tenantId);

  /**
   * Returns the single global rollback target: the {@code policyId} remembered when the currently
   * deployed policy was deployed (the previous deployed policy), or {@link Optional#empty()} when
   * no rollback target is known.
   */
  Optional<String> findRollbackTargetId();

  /**
   * Stores {@code policyId} as the single global rollback target, replacing any previously stored
   * one; a null or blank {@code policyId} clears the target (no rollback target is known).
   */
  void saveRollbackTargetId(String policyId);
}
