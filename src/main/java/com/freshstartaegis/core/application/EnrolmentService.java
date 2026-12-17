package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.AuditStore;
import com.freshstartaegis.core.domain.EnrolmentRecord;
import com.freshstartaegis.core.domain.EnrolmentState;
import com.freshstartaegis.core.domain.EnrolmentStore;
import com.freshstartaegis.core.domain.IdentityPort;
import java.time.Instant;
import java.util.EnumSet;
import java.util.List;
import java.util.Objects;
import java.util.Optional;
import java.util.Set;

/**
 * Endpoint enrolment lifecycle (RL04 section 5; stub semantics for C7/ST-6/P3-SM-05).
 *
 * <p>Path: {@code DISCOVERED -> ENROLMENT_PENDING -> ENROLLING -> AUTHENTICATED -> CONFIGURED ->
 * ACTIVE}, with {@code DEGRADED}/{@code STALE} reachable from {@code ACTIVE}, {@code REJECTED} from
 * discovery/enrolment-pending, {@code REVOKED} from any non-terminal state, and {@code
 * DECOMMISSIONED} from {@code REVOKED} or {@code STALE}. Illegal transitions raise {@link
 * IllegalStateException} and leave the record unchanged; unknown endpoint ids raise {@link
 * IllegalArgumentException} (consistent with {@code PolicyLifecycleService}).
 *
 * <p>Authorization gate (S5, deny-by-default): every operator mutating method first requires a
 * non-blank actor (blank actor raises {@link IllegalArgumentException} before any authorization
 * check) and {@code identityPort.authorize(actor, "enrolment.manage")}. A denied actor is audited
 * as {@code AUTH_DENIED} and then rejected with {@code IllegalStateException("unauthorized")};
 * nothing is mutated. Every successful transition is audited with the caller-supplied actor and
 * instant; no transition reads a clock.
 *
 * <p>Discovery is idempotent: discovering an already-known endpoint returns the existing record
 * unchanged (never a silent overwrite; RL04 section 5) and audits {@code DISCOVER} only for the
 * first discovery. A heartbeat always updates {@code lastSeenAt}; it audits {@code HEARTBEAT} only
 * when it recovers a {@code DEGRADED} endpoint to {@code ACTIVE} — an already-{@code ACTIVE}
 * endpoint records no heartbeat audit entry. The {@link #get(String)} lookup returns the record or
 * raises {@link IllegalArgumentException} for an unknown endpoint id.
 *
 * <p>Tenant (ADR-0009 section 4): {@link #discover(String, String, String, String, String,
 * Instant)} takes the server-derived {@code tenantId} (before {@code actor}); validation order is
 * blank actor, authorization, then field checks, so a blank tenant raises {@link
 * IllegalArgumentException} only after the gate (an unauthorized actor still gets the {@code
 * AUTH_DENIED} rejection first). Every audit record carries the record's tenant; an {@code
 * AUTH_DENIED} audit carries the attempted tenant for {@code discover} (the tenant the caller tried
 * to enrol under) and the existing record's tenant for transitions when known, else {@code null}.
 * The scoped {@link #get(String, String)} / {@link #endpoints(String)} fail closed (unknown id and
 * tenant mismatch indistinguishable; a blank tenant matches nothing); the unscoped {@link
 * #get(String)} / {@link #endpoints()} remain only as legacy-stub compatibility (RL08 packet).
 * Endpoint ids stay globally keyed in this stub (duplicate discovery is idempotent by endpoint id
 * regardless of tenant); per-tenant keying of discovery is deferred. Enrolment records are backed
 * by an {@link EnrolmentStore}; the audit trail lives in the injected {@link AuditStore} (this
 * service's own disjoint instance), so it likewise survives a restart when a durable audit store is
 * wired.
 */
public final class EnrolmentService {

  private static final String MANAGE_ACTION = "enrolment.manage";

  private final IdentityPort identityPort;
  private final EnrolmentStore enrolmentStore;
  private final AuditStore auditStore;

  public EnrolmentService(
      IdentityPort identityPort, EnrolmentStore enrolmentStore, AuditStore auditStore) {
    if (identityPort == null) {
      throw new IllegalArgumentException("identityPort must not be null");
    }
    if (enrolmentStore == null) {
      throw new IllegalArgumentException("enrolmentStore must not be null");
    }
    if (auditStore == null) {
      throw new IllegalArgumentException("auditStore must not be null");
    }
    this.identityPort = identityPort;
    this.enrolmentStore = enrolmentStore;
    this.auditStore = auditStore;
  }

  public EnrolmentRecord discover(
      String endpointId,
      String agentName,
      String credentialRef,
      String tenantId,
      String actor,
      Instant at) {
    requireAuthorized(actor, endpointId, at, blankToNull(tenantId));
    requireNonBlank(endpointId, "endpointId");
    requireNonBlank(tenantId, "tenantId");
    Optional<EnrolmentRecord> existing = enrolmentStore.findByEndpointId(endpointId);
    if (existing.isPresent()) {
      return existing.get();
    }
    EnrolmentRecord created =
        new EnrolmentRecord(
            endpointId, agentName, EnrolmentState.DISCOVERED, null, credentialRef, tenantId);
    enrolmentStore.save(created);
    addAudit(actor, "DISCOVER", endpointId, at, null, tenantId);
    return created;
  }

  public EnrolmentRecord beginEnrolment(String endpointId, String actor, Instant at) {
    return transition(
        endpointId,
        EnumSet.of(EnrolmentState.DISCOVERED),
        EnrolmentState.ENROLMENT_PENDING,
        actor,
        at,
        "BEGIN_ENROLMENT",
        false);
  }

  public EnrolmentRecord startEnrolment(String endpointId, String actor, Instant at) {
    return transition(
        endpointId,
        EnumSet.of(EnrolmentState.ENROLMENT_PENDING),
        EnrolmentState.ENROLLING,
        actor,
        at,
        "START_ENROLMENT",
        false);
  }

  public EnrolmentRecord markAuthenticated(String endpointId, String actor, Instant at) {
    return transition(
        endpointId,
        EnumSet.of(EnrolmentState.ENROLLING),
        EnrolmentState.AUTHENTICATED,
        actor,
        at,
        "AUTHENTICATED",
        false);
  }

  public EnrolmentRecord markConfigured(String endpointId, String actor, Instant at) {
    return transition(
        endpointId,
        EnumSet.of(EnrolmentState.AUTHENTICATED),
        EnrolmentState.CONFIGURED,
        actor,
        at,
        "CONFIGURED",
        false);
  }

  public EnrolmentRecord markActive(String endpointId, String actor, Instant at) {
    return transition(
        endpointId,
        EnumSet.of(EnrolmentState.CONFIGURED),
        EnrolmentState.ACTIVE,
        actor,
        at,
        "ACTIVE",
        true);
  }

  public EnrolmentRecord degrade(String endpointId, String actor, Instant at) {
    return transition(
        endpointId,
        EnumSet.of(EnrolmentState.ACTIVE),
        EnrolmentState.DEGRADED,
        actor,
        at,
        "DEGRADED",
        false);
  }

  public EnrolmentRecord markStale(String endpointId, String actor, Instant at) {
    return transition(
        endpointId,
        EnumSet.of(EnrolmentState.ACTIVE, EnrolmentState.DEGRADED),
        EnrolmentState.STALE,
        actor,
        at,
        "STALE",
        false);
  }

  public EnrolmentRecord revoke(String endpointId, String actor, Instant at) {
    return transition(
        endpointId,
        EnumSet.of(
            EnrolmentState.DISCOVERED,
            EnrolmentState.ENROLMENT_PENDING,
            EnrolmentState.ENROLLING,
            EnrolmentState.AUTHENTICATED,
            EnrolmentState.CONFIGURED,
            EnrolmentState.ACTIVE,
            EnrolmentState.DEGRADED,
            EnrolmentState.STALE),
        EnrolmentState.REVOKED,
        actor,
        at,
        "REVOKE",
        false);
  }

  public EnrolmentRecord decommission(String endpointId, String actor, Instant at) {
    return transition(
        endpointId,
        EnumSet.of(EnrolmentState.REVOKED, EnrolmentState.STALE),
        EnrolmentState.DECOMMISSIONED,
        actor,
        at,
        "DECOMMISSION",
        false);
  }

  public EnrolmentRecord reject(String endpointId, String actor, Instant at) {
    return transition(
        endpointId,
        EnumSet.of(EnrolmentState.DISCOVERED, EnrolmentState.ENROLMENT_PENDING),
        EnrolmentState.REJECTED,
        actor,
        at,
        "REJECT",
        false);
  }

  /**
   * Records an agent heartbeat: {@code ACTIVE|DEGRADED -> ACTIVE} with {@code lastSeenAt} set to
   * {@code at}. Audits {@code HEARTBEAT} only on recovery from {@code DEGRADED}.
   */
  public EnrolmentRecord heartbeat(String endpointId, String actor, Instant at) {
    requireAuthorized(actor, endpointId, at, tenantOfRecord(endpointId));
    return doHeartbeat(endpointId, actor, at);
  }

  /**
   * Legacy unscoped lookup kept only for stub compatibility (RL08 packet): returns the record
   * regardless of tenant. New callers must use {@link #get(String, String)}. Unknown ids raise
   * {@link IllegalArgumentException}.
   */
  public EnrolmentRecord get(String endpointId) {
    return requireRecord(endpointId);
  }

  /**
   * Tenant-scoped lookup (ADR-0009 section 4): returns the record only when it exists and belongs
   * to {@code tenantId}. An unknown id and a tenant mismatch (including a blank tenant) raise the
   * same indistinguishable {@link IllegalArgumentException}.
   */
  public EnrolmentRecord get(String endpointId, String tenantId) {
    Optional<EnrolmentRecord> record = enrolmentStore.findByEndpointId(endpointId);
    if (record.isEmpty() || !Objects.equals(record.get().tenantId(), tenantId)) {
      throw new IllegalArgumentException("unknown endpointId: " + endpointId);
    }
    return record.get();
  }

  /**
   * Legacy unscoped listing kept only for stub compatibility (RL08 packet): returns an unmodifiable
   * copy of all enrolment records, in discovery order. New callers must use {@link
   * #endpoints(String)}.
   */
  public List<EnrolmentRecord> endpoints() {
    return List.copyOf(enrolmentStore.findAll());
  }

  /**
   * Tenant-scoped listing (ADR-0009 section 4): unmodifiable copy of the records belonging to
   * {@code tenantId}, in discovery order; a null/blank tenant matches nothing (fail-closed).
   */
  public List<EnrolmentRecord> endpoints(String tenantId) {
    if (tenantId == null || tenantId.isBlank()) {
      return List.of();
    }
    return List.copyOf(enrolmentStore.findByTenant(tenantId));
  }

  public List<AuditRecord> auditTrail() {
    return List.copyOf(auditStore.findAll());
  }

  private EnrolmentRecord doHeartbeat(String endpointId, String auditActor, Instant at) {
    EnrolmentRecord current = requireRecord(endpointId);
    if (current.state() != EnrolmentState.ACTIVE && current.state() != EnrolmentState.DEGRADED) {
      throw new IllegalStateException(
          "endpoint must be ACTIVE or DEGRADED for HEARTBEAT: " + endpointId);
    }
    boolean recovered = current.state() == EnrolmentState.DEGRADED;
    EnrolmentRecord updated = current.withState(EnrolmentState.ACTIVE).withLastSeen(at);
    enrolmentStore.save(updated);
    if (recovered) {
      addAudit(auditActor, "HEARTBEAT", endpointId, at, null, updated.tenantId());
    }
    return updated;
  }

  private EnrolmentRecord transition(
      String endpointId,
      Set<EnrolmentState> allowedFrom,
      EnrolmentState next,
      String actor,
      Instant at,
      String action,
      boolean setLastSeenAt) {
    requireAuthorized(actor, endpointId, at, tenantOfRecord(endpointId));
    EnrolmentRecord current = requireRecord(endpointId);
    if (!allowedFrom.contains(current.state())) {
      throw new IllegalStateException(
          "endpoint must be " + allowedFrom + " for " + action + ": " + endpointId);
    }
    EnrolmentRecord updated = current.withState(next);
    if (setLastSeenAt) {
      updated = updated.withLastSeen(at);
    }
    enrolmentStore.save(updated);
    addAudit(actor, action, endpointId, at, null, updated.tenantId());
    return updated;
  }

  private void requireAuthorized(String actor, String endpointId, Instant at, String tenantId) {
    requireNonBlank(actor, "actor");
    if (!identityPort.authorize(actor, MANAGE_ACTION)) {
      addAudit(actor, "AUTH_DENIED", endpointId, at, null, tenantId);
      throw new IllegalStateException("unauthorized");
    }
  }

  private EnrolmentRecord requireRecord(String endpointId) {
    requireNonBlank(endpointId, "endpointId");
    return enrolmentStore
        .findByEndpointId(endpointId)
        .orElseThrow(() -> new IllegalArgumentException("unknown endpointId: " + endpointId));
  }

  private void addAudit(
      String actor, String action, String targetId, Instant at, String detail, String tenantId) {
    auditStore.append(new AuditRecord(actor, action, targetId, at, detail, tenantId));
  }

  /** Tenant of the stored record, or {@code null} when unknown (for denied audits). */
  private String tenantOfRecord(String endpointId) {
    if (endpointId == null) {
      return null;
    }
    return enrolmentStore
        .findByEndpointId(endpointId)
        .map(record -> blankToNull(record.tenantId()))
        .orElse(null);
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
