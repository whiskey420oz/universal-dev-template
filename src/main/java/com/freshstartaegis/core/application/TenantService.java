package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.ApplianceBinding;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.AuditStore;
import com.freshstartaegis.core.domain.IdentityPort;
import com.freshstartaegis.core.domain.TenantRecord;
import com.freshstartaegis.core.domain.TenantState;
import com.freshstartaegis.core.domain.TenantStore;
import java.time.Instant;
import java.util.EnumSet;
import java.util.List;
import java.util.Set;

/**
 * Tenant lifecycle (managed SOC / RL08 section 2): tenant records and appliance bindings live in
 * the injected {@link TenantStore} (in-memory stub or durable, e.g. SQLite), so they survive a
 * restart when a durable store is wired. The audit trail lives in the injected {@link AuditStore}
 * (this service's own disjoint instance), so it likewise survives a restart when a durable audit
 * store is wired.
 *
 * <p>Path enforced here: {@code ACTIVE -> SUSPENDED -> OFFBOARDING -> EXPORTED -> DELETED}, with
 * {@code OFFBOARDING} also reachable directly from {@code ACTIVE}. Illegal transitions raise {@link
 * IllegalStateException} and leave the record unchanged; unknown tenant ids raise {@link
 * IllegalArgumentException}. Appliance bindings are keyed by {@code applianceId} (an appliance is
 * bound to at most one tenant at a time) and may be created only for an {@code ACTIVE} tenant.
 * Every successful transition sets {@code updatedAt} to the caller-supplied instant and is audited
 * with the caller-supplied actor; no transition reads a clock.
 *
 * <p>Authorization gate (S5, deny-by-default): every mutating method first requires a non-blank
 * actor (blank actor raises {@link IllegalArgumentException} before any authorization check and
 * writes no audit record) and {@code identityPort.authorize(actor, "tenant.manage")}. The gate runs
 * before unknown-id, field and state checks: a denied actor is audited as {@code AUTH_DENIED}
 * (target is the attempted tenant id, or the literal {@code "tenant"} when that id is null/blank —
 * for {@link #revokeApplianceBinding(String, String, Instant)} the target is the appliance id and
 * the audited tenant is the bound tenant when known; detail is the attempted action, e.g. {@code
 * CREATE_TENANT}; tenant is the attempted tenant id, or {@code null} when blank) and then rejected
 * with {@code IllegalStateException("unauthorized")}; nothing is mutated.
 *
 * <p>Tenant (ADR-0009): every audit record carries the audited tenant. {@code SUSPENDED} is
 * SOC-side only — SOC access is paused while the tenant's appliance keeps protecting locally;
 * disabling protection is a separate high-impact exception, never a tenant-status side effect.
 */
public final class TenantService {

  private static final String MANAGE_ACTION = "tenant.manage";

  private final IdentityPort identityPort;
  private final TenantStore tenantStore;
  private final AuditStore auditStore;

  public TenantService(IdentityPort identityPort, TenantStore tenantStore, AuditStore auditStore) {
    if (identityPort == null) {
      throw new IllegalArgumentException("identityPort must not be null");
    }
    if (tenantStore == null) {
      throw new IllegalArgumentException("tenantStore must not be null");
    }
    if (auditStore == null) {
      throw new IllegalArgumentException("auditStore must not be null");
    }
    this.identityPort = identityPort;
    this.tenantStore = tenantStore;
    this.auditStore = auditStore;
  }

  public TenantRecord createTenant(String tenantId, String displayName, String actor, Instant at) {
    requireAuthorized(actor, "CREATE_TENANT", tenantId, at, blankToNull(tenantId));
    requireNonBlank(tenantId, "tenantId");
    requireNonBlank(displayName, "displayName");
    if (tenantStore.findTenant(tenantId).isPresent()) {
      throw new IllegalArgumentException("duplicate tenantId");
    }
    TenantRecord created = new TenantRecord(tenantId, displayName, TenantState.ACTIVE, at, at);
    tenantStore.saveTenant(created);
    addAudit(actor, "TENANT_CREATED", tenantId, at, null, tenantId);
    return created;
  }

  /**
   * Suspends a tenant (SOC-side only; appliance local protection continues, ADR-0009): SOC access
   * is paused while the appliance keeps protecting locally. Disabling protection is a separate
   * high-impact exception, never a tenant-status side effect.
   */
  public TenantRecord suspend(String tenantId, String actor, Instant at) {
    return transition(
        tenantId,
        EnumSet.of(TenantState.ACTIVE),
        TenantState.SUSPENDED,
        "SUSPEND_TENANT",
        "TENANT_SUSPENDED",
        actor,
        at);
  }

  public TenantRecord beginOffboarding(String tenantId, String actor, Instant at) {
    return transition(
        tenantId,
        EnumSet.of(TenantState.ACTIVE, TenantState.SUSPENDED),
        TenantState.OFFBOARDING,
        "BEGIN_OFFBOARDING",
        "OFFBOARDING_STARTED",
        actor,
        at);
  }

  public TenantRecord markExported(
      String tenantId, String manifestSha256, String actor, Instant at) {
    requireAuthorized(actor, "MARK_EXPORTED", tenantId, at, blankToNull(tenantId));
    requireNonBlank(manifestSha256, "manifestSha256");
    TenantRecord current = requireTenant(tenantId);
    if (current.state() != TenantState.OFFBOARDING) {
      throw new IllegalStateException(
          "tenant must be OFFBOARDING for TENANT_EXPORTED: " + tenantId);
    }
    TenantRecord updated = current.withState(TenantState.EXPORTED, at);
    tenantStore.saveTenant(updated);
    addAudit(actor, "TENANT_EXPORTED", tenantId, at, manifestSha256, tenantId);
    return updated;
  }

  public TenantRecord deleteTenant(String tenantId, String actor, Instant at) {
    return transition(
        tenantId,
        EnumSet.of(TenantState.EXPORTED),
        TenantState.DELETED,
        "DELETE_TENANT",
        "TENANT_DELETED",
        actor,
        at);
  }

  public ApplianceBinding bindAppliance(
      String tenantId, String applianceId, String credentialRef, String actor, Instant at) {
    requireAuthorized(actor, "BIND_APPLIANCE", tenantId, at, blankToNull(tenantId));
    requireNonBlank(applianceId, "applianceId");
    requireNonBlank(credentialRef, "credentialRef");
    TenantRecord tenant = requireTenant(tenantId);
    if (tenant.state() != TenantState.ACTIVE) {
      throw new IllegalStateException("tenant must be ACTIVE to bind appliance: " + tenantId);
    }
    if (tenantStore.findBindingByApplianceId(applianceId).isPresent()) {
      throw new IllegalStateException("appliance already bound: " + applianceId);
    }
    ApplianceBinding binding = new ApplianceBinding(tenantId, applianceId, credentialRef, at);
    tenantStore.saveBinding(binding);
    addAudit(actor, "APPLIANCE_BOUND", applianceId, at, null, tenantId);
    return binding;
  }

  public ApplianceBinding revokeApplianceBinding(String applianceId, String actor, Instant at) {
    requireAuthorized(
        actor, "REVOKE_APPLIANCE_BINDING", applianceId, at, tenantOfBinding(applianceId));
    requireNonBlank(applianceId, "applianceId");
    ApplianceBinding removed =
        tenantStore
            .deleteBinding(applianceId)
            .orElseThrow(() -> new IllegalArgumentException("unknown applianceId: " + applianceId));
    addAudit(actor, "APPLIANCE_UNBOUND", applianceId, at, null, removed.tenantId());
    return removed;
  }

  /**
   * Returns the tenant for {@code tenantId}; unknown ids raise {@link IllegalArgumentException}.
   */
  public TenantRecord getTenant(String tenantId) {
    return requireTenant(tenantId);
  }

  /** Returns an unmodifiable copy of all tenant records, in creation order. */
  public List<TenantRecord> tenants() {
    return List.copyOf(tenantStore.findAllTenants());
  }

  /** Returns an unmodifiable copy of all appliance bindings, in binding order. */
  public List<ApplianceBinding> bindings() {
    return List.copyOf(tenantStore.findAllBindings());
  }

  public List<AuditRecord> auditTrail() {
    return List.copyOf(auditStore.findAll());
  }

  private TenantRecord transition(
      String tenantId,
      Set<TenantState> allowedFrom,
      TenantState next,
      String attemptedAction,
      String auditAction,
      String actor,
      Instant at) {
    requireAuthorized(actor, attemptedAction, tenantId, at, blankToNull(tenantId));
    TenantRecord current = requireTenant(tenantId);
    if (!allowedFrom.contains(current.state())) {
      throw new IllegalStateException(
          "tenant must be " + allowedFrom + " for " + auditAction + ": " + tenantId);
    }
    TenantRecord updated = current.withState(next, at);
    tenantStore.saveTenant(updated);
    addAudit(actor, auditAction, tenantId, at, null, updated.tenantId());
    return updated;
  }

  private void requireAuthorized(
      String actor, String action, String targetIdForAudit, Instant at, String tenantIdForAudit) {
    requireNonBlank(actor, "actor");
    if (!identityPort.authorize(actor, MANAGE_ACTION)) {
      String target = blankToNull(targetIdForAudit) == null ? "tenant" : targetIdForAudit;
      addAudit(actor, "AUTH_DENIED", target, at, action, blankToNull(tenantIdForAudit));
      throw new IllegalStateException("unauthorized");
    }
  }

  private TenantRecord requireTenant(String tenantId) {
    requireNonBlank(tenantId, "tenantId");
    return tenantStore
        .findTenant(tenantId)
        .orElseThrow(() -> new IllegalArgumentException("unknown tenantId: " + tenantId));
  }

  /**
   * Tenant of the binding for {@code applianceId}, or {@code null} when unknown (denied audits).
   */
  private String tenantOfBinding(String applianceId) {
    if (applianceId == null) {
      return null;
    }
    return tenantStore
        .findBindingByApplianceId(applianceId)
        .map(binding -> blankToNull(binding.tenantId()))
        .orElse(null);
  }

  private void addAudit(
      String actor, String action, String targetId, Instant at, String detail, String tenantId) {
    auditStore.append(new AuditRecord(actor, action, targetId, at, detail, tenantId));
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
