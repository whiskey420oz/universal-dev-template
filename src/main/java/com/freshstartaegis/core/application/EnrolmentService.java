package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.EnrolmentRecord;
import com.freshstartaegis.core.domain.EnrolmentState;
import com.freshstartaegis.core.domain.IdentityPort;
import java.time.Instant;
import java.util.ArrayList;
import java.util.EnumSet;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;

/**
 * In-memory endpoint enrolment lifecycle (RL04 section 5; stub semantics for C7/ST-6/P3-SM-05).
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
 */
public final class EnrolmentService {

  private static final String MANAGE_ACTION = "enrolment.manage";

  private final IdentityPort identityPort;
  private final Map<String, EnrolmentRecord> endpoints = new LinkedHashMap<>();
  private final List<AuditRecord> auditRecords = new ArrayList<>();

  public EnrolmentService(IdentityPort identityPort) {
    if (identityPort == null) {
      throw new IllegalArgumentException("identityPort must not be null");
    }
    this.identityPort = identityPort;
  }

  public EnrolmentRecord discover(
      String endpointId, String agentName, String credentialRef, String actor, Instant at) {
    requireAuthorized(actor, endpointId, at);
    requireNonBlank(endpointId, "endpointId");
    EnrolmentRecord existing = endpoints.get(endpointId);
    if (existing != null) {
      return existing;
    }
    EnrolmentRecord created =
        new EnrolmentRecord(endpointId, agentName, EnrolmentState.DISCOVERED, null, credentialRef);
    endpoints.put(endpointId, created);
    addAudit(actor, "DISCOVER", endpointId, at, null);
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
    requireAuthorized(actor, endpointId, at);
    return doHeartbeat(endpointId, actor, at);
  }

  /**
   * Returns the record for {@code endpointId}; unknown ids raise {@link IllegalArgumentException}.
   */
  public EnrolmentRecord get(String endpointId) {
    return requireRecord(endpointId);
  }

  /** Returns an unmodifiable copy of all enrolment records, in discovery order. */
  public List<EnrolmentRecord> endpoints() {
    return List.copyOf(endpoints.values());
  }

  public List<AuditRecord> auditTrail() {
    return List.copyOf(auditRecords);
  }

  private EnrolmentRecord doHeartbeat(String endpointId, String auditActor, Instant at) {
    EnrolmentRecord current = requireRecord(endpointId);
    if (current.state() != EnrolmentState.ACTIVE && current.state() != EnrolmentState.DEGRADED) {
      throw new IllegalStateException(
          "endpoint must be ACTIVE or DEGRADED for HEARTBEAT: " + endpointId);
    }
    boolean recovered = current.state() == EnrolmentState.DEGRADED;
    EnrolmentRecord updated = current.withState(EnrolmentState.ACTIVE).withLastSeen(at);
    endpoints.put(endpointId, updated);
    if (recovered) {
      addAudit(auditActor, "HEARTBEAT", endpointId, at, null);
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
    requireAuthorized(actor, endpointId, at);
    EnrolmentRecord current = requireRecord(endpointId);
    if (!allowedFrom.contains(current.state())) {
      throw new IllegalStateException(
          "endpoint must be " + allowedFrom + " for " + action + ": " + endpointId);
    }
    EnrolmentRecord updated = current.withState(next);
    if (setLastSeenAt) {
      updated = updated.withLastSeen(at);
    }
    endpoints.put(endpointId, updated);
    addAudit(actor, action, endpointId, at, null);
    return updated;
  }

  private void requireAuthorized(String actor, String endpointId, Instant at) {
    requireNonBlank(actor, "actor");
    if (!identityPort.authorize(actor, MANAGE_ACTION)) {
      addAudit(actor, "AUTH_DENIED", endpointId, at, null);
      throw new IllegalStateException("unauthorized");
    }
  }

  private EnrolmentRecord requireRecord(String endpointId) {
    requireNonBlank(endpointId, "endpointId");
    EnrolmentRecord record = endpoints.get(endpointId);
    if (record == null) {
      throw new IllegalArgumentException("unknown endpointId: " + endpointId);
    }
    return record;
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
