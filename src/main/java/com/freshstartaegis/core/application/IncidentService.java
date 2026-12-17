package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.AuditStore;
import com.freshstartaegis.core.domain.CorrelationGroup;
import com.freshstartaegis.core.domain.IdentityPort;
import com.freshstartaegis.core.domain.IncidentRecord;
import com.freshstartaegis.core.domain.IncidentState;
import com.freshstartaegis.core.domain.IncidentStore;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.PromotionResult;
import java.time.Instant;
import java.util.ArrayList;
import java.util.EnumSet;
import java.util.List;
import java.util.Objects;
import java.util.Set;

/**
 * Incident lifecycle (RL08 section 3 incident workflow + authorization matrix).
 *
 * <p>System promotion creates a {@code CANDIDATE}; the workflow is {@code CANDIDATE -> TRIAGED ->
 * CONFIRMED | DISMISSED_FALSE_POSITIVE | UNRESOLVED}, {@code CONFIRMED|UNRESOLVED ->
 * UNDER_INVESTIGATION -> CONTAINMENT_PROPOSED -> APPROVED -> RESPONSE_EXECUTED -> VERIFYING ->
 * RESOLVED -> CLOSED}. Illegal transitions raise {@link IllegalStateException} and leave the record
 * unchanged; unknown incident ids raise {@link IllegalArgumentException}. Every successful
 * transition is audited with the caller-supplied actor and instant; no transition reads a clock,
 * and there is no auto-response from correlation alone.
 *
 * <p>Authorization gate (S5, deny-by-default, RL08 section 3 matrix): every mutating method first
 * requires a non-blank actor (blank actor raises {@link IllegalArgumentException} before any
 * authorization check and writes no audit record) and {@code identityPort.authorize(actor, action)}
 * for the per-action gate assigned to that method ({@code incident.triage}, {@code
 * incident.confirm}, {@code incident.propose}, {@code incident.approve} or {@code
 * incident.execute}). A denied actor is audited as {@code AUTH_DENIED} (with the attempted action
 * as the audit detail) and then rejected with {@code IllegalStateException("unauthorized")};
 * nothing is mutated. The gate runs before unknown-id, state and field checks. For {@link
 * #createCandidate} there is no incident id before creation, so the {@code AUTH_DENIED} target is
 * the literal {@code "incident"} (by analogy with {@code PolicyLifecycleService.propose} and {@code
 * ExposureScanService.submit}); no sequence number is consumed by a denied or invalid creation.
 *
 * <p>Tenant (ADR-0009 section 4; RL08 section 3): {@link #createCandidate} takes the server-derived
 * {@code tenantId}; every constituent event must belong to that tenant (a null event tenant counts
 * as a mismatch) or creation is rejected with {@code IllegalArgumentException("cross-tenant
 * constituent")} and nothing is stored. If {@code promo.groupKey()} is non-null it must equal
 * {@code group.key()} or creation is rejected with {@link IllegalArgumentException} (a promotion
 * result for a different group must never create an incident over this group's constituents). Every
 * audit record carries the record's tenant; an {@code AUTH_DENIED} audit carries the attempted
 * tenant for {@code createCandidate} and the existing record's tenant for transitions when known,
 * else {@code null}. The scoped {@link #get(String, String)} / {@link #incidents(String)} fail
 * closed (unknown id and tenant mismatch indistinguishable; a blank tenant matches nothing).
 * Incident records are backed by an {@link IncidentStore}; the audit trail lives in the injected
 * {@link AuditStore} (this service's own disjoint instance), so it likewise survives a restart when
 * a durable audit store is wired.
 */
public final class IncidentService {

  private static final String ACTION_TRIAGE = "incident.triage";
  private static final String ACTION_CONFIRM = "incident.confirm";
  private static final String ACTION_PROPOSE = "incident.propose";
  private static final String ACTION_APPROVE = "incident.approve";
  private static final String ACTION_EXECUTE = "incident.execute";

  private final IdentityPort identityPort;
  private final IncidentStore incidentStore;
  private final AuditStore auditStore;
  private int nextSequence;

  public IncidentService(
      IdentityPort identityPort, IncidentStore incidentStore, AuditStore auditStore) {
    if (identityPort == null) {
      throw new IllegalArgumentException("identityPort must not be null");
    }
    if (incidentStore == null) {
      throw new IllegalArgumentException("incidentStore must not be null");
    }
    if (auditStore == null) {
      throw new IllegalArgumentException("auditStore must not be null");
    }
    this.identityPort = identityPort;
    this.incidentStore = incidentStore;
    this.auditStore = auditStore;
    // Records are never deleted from the store, so seeding from the stored count keeps the
    // generated "inc-<n>" ids unique across a restart over a durable store.
    this.nextSequence = incidentStore.countAll();
  }

  /**
   * Creates a {@code CANDIDATE} incident from a promotion result and its correlation group.
   * Incident ids are deterministic: {@code "inc-1"}, {@code "inc-2"}, ... in creation order. The
   * creation audit ({@code INCIDENT_CANDIDATE_CREATED}) carries the promoted disposition name as
   * its detail.
   */
  public IncidentRecord createCandidate(
      PromotionResult promo, CorrelationGroup group, String tenantId, String actor, Instant at) {
    requireAuthorized(actor, ACTION_TRIAGE, "incident", at, blankToNull(tenantId));
    if (promo == null) {
      throw new IllegalArgumentException("promo must not be null");
    }
    if (group == null) {
      throw new IllegalArgumentException("group must not be null");
    }
    requireNonBlank(tenantId, "tenantId");
    List<NormalizedEvent> events = group.events();
    if (events == null || events.isEmpty()) {
      throw new IllegalArgumentException("group events must not be empty");
    }
    for (NormalizedEvent event : events) {
      if (event == null || !tenantId.equals(event.tenantId())) {
        throw new IllegalArgumentException("cross-tenant constituent");
      }
    }
    if (promo.groupKey() != null && !promo.groupKey().equals(group.key())) {
      throw new IllegalArgumentException("promo groupKey mismatch with group key");
    }
    List<String> constituentEventIds = new ArrayList<>();
    for (NormalizedEvent event : events) {
      constituentEventIds.add(event.eventId());
    }
    String incidentId = "inc-" + (++nextSequence);
    IncidentRecord created =
        new IncidentRecord(
            incidentId,
            tenantId,
            group.key(),
            constituentEventIds,
            promo.reasons(),
            IncidentState.CANDIDATE,
            null,
            at,
            at);
    incidentStore.save(created);
    addAudit(
        actor,
        "INCIDENT_CANDIDATE_CREATED",
        incidentId,
        at,
        promo.disposition() == null ? null : promo.disposition().name(),
        tenantId);
    return created;
  }

  /** {@code CANDIDATE -> TRIAGED} under {@code incident.triage}. */
  public IncidentRecord triage(String incidentId, String actor, Instant at) {
    return transition(
        incidentId,
        EnumSet.of(IncidentState.CANDIDATE),
        IncidentState.TRIAGED,
        ACTION_TRIAGE,
        "TRIAGE",
        actor,
        at,
        null,
        false);
  }

  /** {@code TRIAGED -> CONFIRMED} under {@code incident.confirm}. */
  public IncidentRecord confirm(String incidentId, String actor, Instant at) {
    return transition(
        incidentId,
        EnumSet.of(IncidentState.TRIAGED),
        IncidentState.CONFIRMED,
        ACTION_CONFIRM,
        "CONFIRM",
        actor,
        at,
        null,
        false);
  }

  /** {@code TRIAGED -> DISMISSED_FALSE_POSITIVE} under {@code incident.confirm}. */
  public IncidentRecord dismiss(String incidentId, String actor, Instant at) {
    return transition(
        incidentId,
        EnumSet.of(IncidentState.TRIAGED),
        IncidentState.DISMISSED_FALSE_POSITIVE,
        ACTION_CONFIRM,
        "DISMISS",
        actor,
        at,
        null,
        false);
  }

  /** {@code TRIAGED -> UNRESOLVED} under {@code incident.triage}. */
  public IncidentRecord markUnresolved(String incidentId, String actor, Instant at) {
    return transition(
        incidentId,
        EnumSet.of(IncidentState.TRIAGED),
        IncidentState.UNRESOLVED,
        ACTION_TRIAGE,
        "UNRESOLVED",
        actor,
        at,
        null,
        false);
  }

  /**
   * {@code CONFIRMED|UNRESOLVED -> UNDER_INVESTIGATION} under {@code incident.triage}; the acting
   * analyst becomes the assignee.
   */
  public IncidentRecord startInvestigation(String incidentId, String actor, Instant at) {
    return transition(
        incidentId,
        EnumSet.of(IncidentState.CONFIRMED, IncidentState.UNRESOLVED),
        IncidentState.UNDER_INVESTIGATION,
        ACTION_TRIAGE,
        "INVESTIGATION_STARTED",
        actor,
        at,
        null,
        true);
  }

  /**
   * {@code UNDER_INVESTIGATION -> CONTAINMENT_PROPOSED} under {@code incident.propose} (analyst
   * proposes containment; RL08 section 3). {@code detail} is nullable and is stored as the audit
   * detail.
   */
  public IncidentRecord proposeContainment(
      String incidentId, String actor, String detail, Instant at) {
    return transition(
        incidentId,
        EnumSet.of(IncidentState.UNDER_INVESTIGATION),
        IncidentState.CONTAINMENT_PROPOSED,
        ACTION_PROPOSE,
        "CONTAINMENT_PROPOSED",
        actor,
        at,
        detail,
        false);
  }

  /** {@code CONTAINMENT_PROPOSED -> APPROVED} under {@code incident.approve}. */
  public IncidentRecord approveContainment(String incidentId, String actor, Instant at) {
    return transition(
        incidentId,
        EnumSet.of(IncidentState.CONTAINMENT_PROPOSED),
        IncidentState.APPROVED,
        ACTION_APPROVE,
        "CONTAINMENT_APPROVED",
        actor,
        at,
        null,
        false);
  }

  /** {@code APPROVED -> RESPONSE_EXECUTED} under {@code incident.execute}. */
  public IncidentRecord executeResponse(String incidentId, String actor, Instant at) {
    return transition(
        incidentId,
        EnumSet.of(IncidentState.APPROVED),
        IncidentState.RESPONSE_EXECUTED,
        ACTION_EXECUTE,
        "RESPONSE_EXECUTED",
        actor,
        at,
        null,
        false);
  }

  /** {@code RESPONSE_EXECUTED -> VERIFYING} under {@code incident.triage}. */
  public IncidentRecord verify(String incidentId, String actor, Instant at) {
    return transition(
        incidentId,
        EnumSet.of(IncidentState.RESPONSE_EXECUTED),
        IncidentState.VERIFYING,
        ACTION_TRIAGE,
        "VERIFYING",
        actor,
        at,
        null,
        false);
  }

  /** {@code VERIFYING -> RESOLVED} under {@code incident.triage}. */
  public IncidentRecord resolve(String incidentId, String actor, Instant at) {
    return transition(
        incidentId,
        EnumSet.of(IncidentState.VERIFYING),
        IncidentState.RESOLVED,
        ACTION_TRIAGE,
        "RESOLVED",
        actor,
        at,
        null,
        false);
  }

  /** {@code RESOLVED -> CLOSED} under {@code incident.triage}. */
  public IncidentRecord close(String incidentId, String actor, Instant at) {
    return transition(
        incidentId,
        EnumSet.of(IncidentState.RESOLVED),
        IncidentState.CLOSED,
        ACTION_TRIAGE,
        "CLOSED",
        actor,
        at,
        null,
        false);
  }

  /**
   * Tenant-scoped lookup (ADR-0009 section 4): returns the record only when it exists and belongs
   * to {@code tenantId}. An unknown id and a tenant mismatch (including a blank tenant) raise the
   * same indistinguishable {@link IllegalArgumentException}.
   */
  public IncidentRecord get(String incidentId, String tenantId) {
    IncidentRecord record = incidentStore.findByIncidentId(incidentId).orElse(null);
    if (record == null || !Objects.equals(record.tenantId(), tenantId)) {
      throw new IllegalArgumentException("unknown incidentId: " + incidentId);
    }
    return record;
  }

  /**
   * Tenant-scoped listing (ADR-0009 section 4): unmodifiable copy of the records belonging to
   * {@code tenantId}, in creation order; a null/blank tenant matches nothing (fail-closed).
   */
  public List<IncidentRecord> incidents(String tenantId) {
    if (tenantId == null || tenantId.isBlank()) {
      return List.of();
    }
    return List.copyOf(incidentStore.findByTenant(tenantId));
  }

  public List<AuditRecord> auditTrail() {
    return List.copyOf(auditStore.findAll());
  }

  private IncidentRecord transition(
      String incidentId,
      Set<IncidentState> allowedFrom,
      IncidentState next,
      String authAction,
      String auditAction,
      String actor,
      Instant at,
      String auditDetail,
      boolean assignToActor) {
    requireAuthorized(actor, authAction, incidentId, at, tenantOfRecord(incidentId));
    IncidentRecord current = requireRecord(incidentId);
    if (!allowedFrom.contains(current.state())) {
      throw new IllegalStateException(
          "incident must be " + allowedFrom + " for " + auditAction + ": " + incidentId);
    }
    IncidentRecord updated = current.withState(next, at);
    if (assignToActor) {
      updated = updated.withAssignee(actor);
    }
    incidentStore.save(updated);
    addAudit(actor, auditAction, incidentId, at, auditDetail, updated.tenantId());
    return updated;
  }

  private void requireAuthorized(
      String actor, String action, String targetIdForAudit, Instant at, String tenantIdForAudit) {
    requireNonBlank(actor, "actor");
    if (!identityPort.authorize(actor, action)) {
      addAudit(actor, "AUTH_DENIED", targetIdForAudit, at, action, tenantIdForAudit);
      throw new IllegalStateException("unauthorized");
    }
  }

  private IncidentRecord requireRecord(String incidentId) {
    requireNonBlank(incidentId, "incidentId");
    return incidentStore
        .findByIncidentId(incidentId)
        .orElseThrow(() -> new IllegalArgumentException("unknown incidentId: " + incidentId));
  }

  private void addAudit(
      String actor, String action, String targetId, Instant at, String detail, String tenantId) {
    auditStore.append(new AuditRecord(actor, action, targetId, at, detail, tenantId));
  }

  /** Tenant of the stored record, or {@code null} when unknown (for denied audits). */
  private String tenantOfRecord(String incidentId) {
    IncidentRecord record = incidentStore.findByIncidentId(incidentId).orElse(null);
    return record == null ? null : blankToNull(record.tenantId());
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
