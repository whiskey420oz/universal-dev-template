package com.freshstartaegis.core.domain;

import java.util.List;
import java.util.Optional;

/**
 * Outbox record store port (RL08 section 2: bounded store-and-forward egress with
 * ack-before-discard): persistence behind {@code OutboxService}, so queued records survive a
 * restart when a durable implementation is wired.
 *
 * <p>Implementations must preserve insertion order: the list queries return records in the order
 * they were first inserted, and {@link #update} replaces a record in place without changing its
 * position. Records are never deleted by this port, so insertion order is stable for the life of
 * the store. The {@code (tenantId, eventId)} lookup is exact: components are matched as-is, with no
 * trimming or normalization, and the same event id under different tenants is a different record.
 *
 * <p>Implementations are stubs behind this port until a live store is selected; callers depend only
 * on this interface, never on a concrete implementation.
 */
public interface OutboxStore {

  /**
   * Returns the record stored for the exact {@code (tenantId, eventId)} pair, or {@link
   * Optional#empty()} when no such record exists (including a null tenant or event id).
   */
  Optional<OutboxRecord> findByTenantAndEvent(String tenantId, String eventId);

  /**
   * Returns the record stored under {@code messageId}, or {@link Optional#empty()} when no such
   * record exists (including a null message id).
   */
  Optional<OutboxRecord> findByMessageId(String messageId);

  /**
   * Stores {@code record} as-is (the caller built the record, typically in state {@code QUEUED})
   * and returns it. The record takes the next insertion-order position.
   *
   * @throws IllegalArgumentException if {@code record} is null
   * @throws IllegalStateException if a record with the same {@code messageId}, or the same {@code
   *     (tenantId, eventId)} pair under a different message id, is already stored
   */
  OutboxRecord insert(OutboxRecord record);

  /**
   * Replaces the record stored under {@code record.messageId()} with {@code record}, keeping its
   * original insertion-order position.
   *
   * @throws IllegalArgumentException if {@code record} is null, or no record with its {@code
   *     messageId} is stored
   * @throws IllegalStateException if the replacement would give two records the same {@code
   *     (tenantId, eventId)} pair
   */
  void update(OutboxRecord record);

  /**
   * Returns the records stored for {@code tenantId} in the given {@code state}, in insertion order,
   * as a defensive copy.
   *
   * <p>A null/blank tenant matches nothing (fail-closed: the service stores no unscoped record), so
   * this returns an empty list rather than leaking another tenant's records; a null state likewise
   * matches nothing.
   */
  List<OutboxRecord> findByTenantAndState(String tenantId, OutboxState state);

  /**
   * Returns all records in the given {@code state} across tenants, in insertion order, as a
   * defensive copy. A null state matches nothing.
   */
  List<OutboxRecord> findByState(OutboxState state);

  /** Returns the total number of stored records across all tenants and states. */
  int countAll();
}
