package com.freshstartaegis.core.infrastructure.stubs;

import com.freshstartaegis.core.domain.Policy;
import com.freshstartaegis.core.domain.PolicyState;
import com.freshstartaegis.core.domain.PolicyStore;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;

/**
 * In-memory policy stub: records are keyed by {@code (tenantId, policyId, version)} in insertion
 * order and are lost on restart (a durable implementation such as {@code SqlitePolicyStore}
 * preserves them), together with the single global rollback target.
 *
 * <p>Every method is {@code synchronized} because the {@link LinkedHashMap} it holds is not safe
 * for concurrent use.
 */
public final class InMemoryPolicyStore implements PolicyStore {

  private record PolicyKey(String tenantId, String policyId, String version) {}

  private final Map<PolicyKey, Policy> policiesByKey = new LinkedHashMap<>();

  private String rollbackTargetId;

  /** Returns the record stored under {@code (tenantId, policyId, version)}, if one is stored. */
  @Override
  public synchronized Optional<Policy> find(String tenantId, String policyId, String version) {
    if (isBlank(tenantId) || isBlank(policyId) || isBlank(version)) {
      return Optional.empty();
    }
    return Optional.ofNullable(policiesByKey.get(new PolicyKey(tenantId, policyId, version)));
  }

  /** Returns the first-inserted record stored under {@code policyId}, if one is stored. */
  @Override
  public synchronized Optional<Policy> findByPolicyId(String policyId) {
    if (isBlank(policyId)) {
      return Optional.empty();
    }
    for (Policy policy : policiesByKey.values()) {
      if (policyId.equals(policy.policyId())) {
        return Optional.of(policy);
      }
    }
    return Optional.empty();
  }

  /**
   * Stores {@code record} under its {@code (tenantId, policyId, version)} key, replacing any record
   * already stored under that key in place, and returns it.
   *
   * @throws IllegalArgumentException if {@code record} is null or a key component is null or blank
   */
  @Override
  public synchronized Policy save(Policy record) {
    requireSaveable(record);
    // LinkedHashMap.put on an existing key replaces the value but keeps the original position.
    policiesByKey.put(
        new PolicyKey(record.tenantId(), record.policyId(), record.version()), record);
    return record;
  }

  /**
   * Returns all versions of {@code policyId} stored under {@code tenantId} in insertion order, as a
   * defensive copy.
   */
  @Override
  public synchronized List<Policy> listVersions(String tenantId, String policyId) {
    List<Policy> versions = new ArrayList<>();
    if (isBlank(tenantId) || isBlank(policyId)) {
      return versions;
    }
    for (Policy policy : policiesByKey.values()) {
      if (tenantId.equals(policy.tenantId()) && policyId.equals(policy.policyId())) {
        versions.add(policy);
      }
    }
    return versions;
  }

  /** Returns the first deployed record in insertion order, if one is stored. */
  @Override
  public synchronized Optional<Policy> findDeployed() {
    for (Policy policy : policiesByKey.values()) {
      if (policy.state() == PolicyState.DEPLOYED) {
        return Optional.of(policy);
      }
    }
    return Optional.empty();
  }

  /** Returns the first deployed record belonging to {@code tenantId}, if one is stored. */
  @Override
  public synchronized Optional<Policy> findDeployed(String tenantId) {
    if (isBlank(tenantId)) {
      return Optional.empty();
    }
    for (Policy policy : policiesByKey.values()) {
      if (policy.state() == PolicyState.DEPLOYED && tenantId.equals(policy.tenantId())) {
        return Optional.of(policy);
      }
    }
    return Optional.empty();
  }

  /** Returns the single global rollback target policy id, if one is stored. */
  @Override
  public synchronized Optional<String> findRollbackTargetId() {
    return Optional.ofNullable(rollbackTargetId);
  }

  /**
   * Stores {@code policyId} as the single global rollback target, replacing any previously stored
   * one; a null or blank {@code policyId} clears the target.
   */
  @Override
  public synchronized void saveRollbackTargetId(String policyId) {
    rollbackTargetId = isBlank(policyId) ? null : policyId;
  }

  private static void requireSaveable(Policy record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    requireNonBlank(record.tenantId(), "tenantId");
    requireNonBlank(record.policyId(), "policyId");
    requireNonBlank(record.version(), "version");
  }

  private static void requireNonBlank(String value, String fieldName) {
    if (isBlank(value)) {
      throw new IllegalArgumentException(fieldName + " must not be null or blank");
    }
  }

  private static boolean isBlank(String value) {
    return value == null || value.isBlank();
  }
}
