package com.freshstartaegis.core.domain;

/**
 * Lifecycle state of one outbound SOC outbox record (RL08 section 2: outbound-only,
 * store-and-forward event egress).
 *
 * <p>{@code QUEUED} is awaiting a flush attempt (or a retry after a failed attempt), {@code SENT}
 * has been acknowledged by the downstream transport (a record is discarded / marked sent only after
 * that ack — ack-before-discard), and {@code DEAD} exhausted the maximum number of failed attempts
 * and is retained as a dead letter instead of being silently dropped.
 */
public enum OutboxState {
  QUEUED,
  SENT,
  DEAD
}
