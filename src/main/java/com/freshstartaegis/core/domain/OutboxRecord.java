package com.freshstartaegis.core.domain;

import java.time.Instant;

/**
 * One outbound SOC outbox record (RL08 section 2: bounded store-and-forward egress with
 * ack-before-discard).
 *
 * <p>Immutable. {@code payloadJson} is the serialized {@code NormalizedEvent} document captured at
 * enqueue time (never re-serialized on retry, so a retry sends exactly what was queued). {@code
 * attempts} counts failed flush attempts only: a successful attempt does not increment it, so a
 * record sent after two failures stays at {@code attempts == 2} with {@code state == SENT} (see
 * {@code OutboxService}). {@code lastError} is nullable — {@code null} until the first failure —
 * and retains the most recent failure message for diagnostics. {@code enqueuedAt} and {@code
 * updatedAt} are caller-supplied instants (the service never reads a clock); {@code updatedAt}
 * moves on enqueue and on every flush outcome. A record reaching {@code DEAD} is retained as a dead
 * letter, never silently discarded.
 *
 * @param messageId outbox-assigned id ({@code "outbox-<n>"}), unique within the service
 * @param tenantId server-derived tenant partition key (ADR-0009 section 4)
 * @param eventId id of the normalized event this record carries
 * @param payloadJson serialized event document sent on each flush attempt
 * @param state current {@link OutboxState}
 * @param attempts number of failed flush attempts so far
 * @param lastError message of the most recent failed attempt, or {@code null} if none has failed
 * @param enqueuedAt caller-supplied instant at which the record was enqueued
 * @param updatedAt caller-supplied instant of the last state/attempt change
 */
public record OutboxRecord(
    String messageId,
    String tenantId,
    String eventId,
    String payloadJson,
    OutboxState state,
    int attempts,
    String lastError,
    Instant enqueuedAt,
    Instant updatedAt) {

  /**
   * Returns a copy of this record with the given state, attempt count, most recent error and update
   * instant; identity, payload and {@code enqueuedAt} are preserved.
   */
  public OutboxRecord withState(
      OutboxState newState, int newAttempts, String newLastError, Instant newUpdatedAt) {
    return new OutboxRecord(
        messageId,
        tenantId,
        eventId,
        payloadJson,
        newState,
        newAttempts,
        newLastError,
        enqueuedAt,
        newUpdatedAt);
  }
}
