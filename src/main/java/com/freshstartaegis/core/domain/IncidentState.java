package com.freshstartaegis.core.domain;

/**
 * Lifecycle state of an incident record (RL08 section 3 incident workflow).
 *
 * <p>Path enforced by {@code IncidentService}: {@code CANDIDATE -> TRIAGED -> CONFIRMED |
 * DISMISSED_FALSE_POSITIVE | UNRESOLVED}, {@code CONFIRMED|UNRESOLVED -> UNDER_INVESTIGATION ->
 * CONTAINMENT_PROPOSED -> APPROVED -> RESPONSE_EXECUTED -> VERIFYING -> RESOLVED -> CLOSED}.
 */
public enum IncidentState {
  CANDIDATE,
  TRIAGED,
  CONFIRMED,
  DISMISSED_FALSE_POSITIVE,
  UNRESOLVED,
  UNDER_INVESTIGATION,
  CONTAINMENT_PROPOSED,
  APPROVED,
  RESPONSE_EXECUTED,
  VERIFYING,
  RESOLVED,
  CLOSED
}
