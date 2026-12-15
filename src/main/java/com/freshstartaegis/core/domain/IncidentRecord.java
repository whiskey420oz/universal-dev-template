package com.freshstartaegis.core.domain;

import java.time.Instant;
import java.util.List;

/**
 * One incident record created from a promoted correlation group (RL08 section 3).
 *
 * <p>Immutable. {@code constituentEventIds} and {@code reasons} are defensively copied and
 * unmodifiable; a null list is treated as empty. {@code assignee} is nullable until an
 * investigation starts. {@code createdAt} and {@code updatedAt} are supplied by the caller, never
 * read from a clock here.
 *
 * <p>Lifecycle transitions are made by copying via {@link #withState(IncidentState, Instant)} /
 * {@link #withAssignee(String)}; the lifecycle rules themselves live in {@code IncidentService}.
 */
public record IncidentRecord(
    String incidentId,
    String tenantId,
    String groupKey,
    List<String> constituentEventIds,
    List<String> reasons,
    IncidentState state,
    String assignee,
    Instant createdAt,
    Instant updatedAt) {

  public IncidentRecord {
    constituentEventIds =
        constituentEventIds == null ? List.of() : List.copyOf(constituentEventIds);
    reasons = reasons == null ? List.of() : List.copyOf(reasons);
  }

  /** Returns a copy of this record with the given state and updated-at instant. */
  public IncidentRecord withState(IncidentState newState, Instant newUpdatedAt) {
    return new IncidentRecord(
        incidentId,
        tenantId,
        groupKey,
        constituentEventIds,
        reasons,
        newState,
        assignee,
        createdAt,
        newUpdatedAt);
  }

  /** Returns a copy of this record with the given state, assignee and updated-at instant. */
  public IncidentRecord withState(
      IncidentState newState, Instant newUpdatedAt, String newAssignee) {
    return new IncidentRecord(
        incidentId,
        tenantId,
        groupKey,
        constituentEventIds,
        reasons,
        newState,
        newAssignee,
        createdAt,
        newUpdatedAt);
  }

  /** Returns a copy of this record with the given assignee. */
  public IncidentRecord withAssignee(String newAssignee) {
    return new IncidentRecord(
        incidentId,
        tenantId,
        groupKey,
        constituentEventIds,
        reasons,
        state,
        newAssignee,
        createdAt,
        updatedAt);
  }
}
