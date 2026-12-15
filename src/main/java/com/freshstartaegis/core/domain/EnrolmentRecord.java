package com.freshstartaegis.core.domain;

import java.time.Instant;

/**
 * One endpoint enrolment record (RL04 section 5).
 *
 * <p>Immutable. {@code agentName}, {@code lastSeenAt} and {@code credentialRef} are nullable.
 * {@code credentialRef} is a vault <em>reference name</em> for the endpoint's unique credential,
 * never a secret value: no secret material is stored in this record, in source, or in VCS (S1).
 *
 * <p>Lifecycle transitions are made by copying via {@link #withState(EnrolmentState)} / {@link
 * #withLastSeen(Instant)}; the lifecycle rules themselves live in {@code EnrolmentService}.
 */
public record EnrolmentRecord(
    String endpointId,
    String agentName,
    EnrolmentState state,
    Instant lastSeenAt,
    String credentialRef) {

  /** Returns a copy of this record with the given lifecycle state. */
  public EnrolmentRecord withState(EnrolmentState newState) {
    return new EnrolmentRecord(endpointId, agentName, newState, lastSeenAt, credentialRef);
  }

  /** Returns a copy of this record with the given last-seen instant. */
  public EnrolmentRecord withLastSeen(Instant newLastSeenAt) {
    return new EnrolmentRecord(endpointId, agentName, state, newLastSeenAt, credentialRef);
  }
}
