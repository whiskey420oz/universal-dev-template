package com.freshstartaegis.core.domain;

/**
 * Lifecycle state of an endpoint enrolment (RL04 section 5).
 *
 * <p>Happy path: {@code DISCOVERED -> ENROLMENT_PENDING -> ENROLLING -> AUTHENTICATED -> CONFIGURED
 * -> ACTIVE}. An active endpoint may degrade and recover via heartbeat, or go stale. {@code
 * REVOKED}, {@code DECOMMISSIONED} and {@code REJECTED} are terminal outcomes of the paths enforced
 * by {@code EnrolmentService}.
 */
public enum EnrolmentState {
  DISCOVERED,
  ENROLMENT_PENDING,
  ENROLLING,
  AUTHENTICATED,
  CONFIGURED,
  ACTIVE,
  DEGRADED,
  STALE,
  REVOKED,
  DECOMMISSIONED,
  REJECTED
}
