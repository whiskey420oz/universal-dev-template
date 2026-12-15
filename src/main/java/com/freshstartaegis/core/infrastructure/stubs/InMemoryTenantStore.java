package com.freshstartaegis.core.infrastructure.stubs;

import com.freshstartaegis.core.domain.ApplianceBinding;
import com.freshstartaegis.core.domain.TenantRecord;
import com.freshstartaegis.core.domain.TenantStore;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Optional;

/**
 * In-memory tenant stub: tenants are keyed by tenant id and appliance bindings by appliance id,
 * both in insertion order, and are lost on restart (a durable implementation such as {@code
 * SqliteTenantStore} preserves them).
 *
 * <p>Every method is {@code synchronized} because the {@link LinkedHashMap}s it holds are not safe
 * for concurrent use.
 */
public final class InMemoryTenantStore implements TenantStore {

  private final Map<String, TenantRecord> tenantsById = new LinkedHashMap<>();
  private final Map<String, ApplianceBinding> bindingsByApplianceId = new LinkedHashMap<>();

  /** Returns the tenant stored under {@code tenantId}, if one is stored. */
  @Override
  public synchronized Optional<TenantRecord> findTenant(String tenantId) {
    if (tenantId == null || tenantId.isBlank()) {
      return Optional.empty();
    }
    return Optional.ofNullable(tenantsById.get(tenantId));
  }

  /**
   * Stores {@code record} under its tenant id, replacing any tenant already stored under that id in
   * place, and returns it.
   *
   * @throws IllegalArgumentException if {@code record} is null
   */
  @Override
  public synchronized TenantRecord saveTenant(TenantRecord record) {
    if (record == null) {
      throw new IllegalArgumentException("record must not be null");
    }
    // LinkedHashMap.put on an existing key replaces the value but keeps the original position.
    tenantsById.put(record.tenantId(), record);
    return record;
  }

  /** Returns the binding stored under {@code applianceId}, if one is stored. */
  @Override
  public synchronized Optional<ApplianceBinding> findBindingByApplianceId(String applianceId) {
    if (applianceId == null || applianceId.isBlank()) {
      return Optional.empty();
    }
    return Optional.ofNullable(bindingsByApplianceId.get(applianceId));
  }

  /**
   * Stores {@code binding} under its appliance id, replacing any binding already stored under that
   * appliance id in place, and returns it.
   *
   * @throws IllegalArgumentException if {@code binding} is null
   */
  @Override
  public synchronized ApplianceBinding saveBinding(ApplianceBinding binding) {
    if (binding == null) {
      throw new IllegalArgumentException("binding must not be null");
    }
    bindingsByApplianceId.put(binding.applianceId(), binding);
    return binding;
  }

  /**
   * Removes and returns the binding stored under {@code applianceId}, or {@link Optional#empty()}
   * when no such binding exists (including a null/blank appliance id).
   */
  @Override
  public synchronized Optional<ApplianceBinding> deleteBinding(String applianceId) {
    if (applianceId == null || applianceId.isBlank()) {
      return Optional.empty();
    }
    return Optional.ofNullable(bindingsByApplianceId.remove(applianceId));
  }

  /** Returns a copy of all stored tenants in insertion order. */
  @Override
  public synchronized List<TenantRecord> findAllTenants() {
    return new ArrayList<>(tenantsById.values());
  }

  /** Returns a copy of all stored appliance bindings in insertion order. */
  @Override
  public synchronized List<ApplianceBinding> findAllBindings() {
    return new ArrayList<>(bindingsByApplianceId.values());
  }
}
