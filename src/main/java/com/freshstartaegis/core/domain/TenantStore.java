package com.freshstartaegis.core.domain;

import java.util.List;
import java.util.Optional;

/**
 * Tenant and appliance-binding record store port (managed SOC / RL08 section 2): persistence behind
 * {@code TenantService}, so tenants and their appliance bindings survive a restart when a durable
 * implementation is wired.
 *
 * <p>Implementations must preserve insertion order: the list queries return records in the order
 * they were first inserted, and {@link #saveTenant} / {@link #saveBinding} replace an existing
 * record in place (keyed by {@code tenantId} / {@code applianceId} respectively) without changing
 * its position — the {@code Map.put} semantics {@code TenantService} relies on for lifecycle
 * transitions. Deleting a binding and saving it again places it at the end. Lookups are exact: ids
 * are matched as-is, with no trimming or normalization, and a null/blank id matches nothing
 * (fail-closed).
 *
 * <p>Callers depend only on this interface, never on a concrete implementation.
 */
public interface TenantStore {

  /**
   * Returns the tenant stored under {@code tenantId}, or {@link Optional#empty()} when no such
   * tenant exists (including a null/blank tenant id).
   */
  Optional<TenantRecord> findTenant(String tenantId);

  /**
   * Inserts {@code record} under its {@code tenantId}, or replaces the tenant already stored under
   * that id in place, and returns {@code record} as stored.
   *
   * @throws IllegalArgumentException if {@code record} is null
   */
  TenantRecord saveTenant(TenantRecord record);

  /**
   * Returns the binding stored under {@code applianceId}, or {@link Optional#empty()} when no such
   * binding exists (including a null/blank appliance id).
   */
  Optional<ApplianceBinding> findBindingByApplianceId(String applianceId);

  /**
   * Inserts {@code binding} under its {@code applianceId}, or replaces the binding already stored
   * under that appliance id in place, and returns {@code binding} as stored.
   *
   * @throws IllegalArgumentException if {@code binding} is null
   */
  ApplianceBinding saveBinding(ApplianceBinding binding);

  /**
   * Removes the binding stored under {@code applianceId} and returns it, or {@link
   * Optional#empty()} when no such binding exists (including a null/blank appliance id).
   */
  Optional<ApplianceBinding> deleteBinding(String applianceId);

  /** Returns all stored tenants in insertion order, as a defensive copy. */
  List<TenantRecord> findAllTenants();

  /** Returns all stored appliance bindings in insertion order, as a defensive copy. */
  List<ApplianceBinding> findAllBindings();
}
