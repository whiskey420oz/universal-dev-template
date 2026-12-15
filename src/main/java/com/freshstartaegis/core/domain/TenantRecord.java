package com.freshstartaegis.core.domain;

import java.time.Instant;

/**
 * One tenant record (managed SOC / RL08 section 2).
 *
 * <p>Immutable. {@code createdAt} and {@code updatedAt} are supplied by the caller, never read from
 * a clock here.
 *
 * <p>Lifecycle transitions are made by copying via {@link #withState(TenantState, Instant)}; the
 * lifecycle rules themselves live in {@code TenantService}.
 */
public record TenantRecord(
    String tenantId, String displayName, TenantState state, Instant createdAt, Instant updatedAt) {

  /** Returns a copy of this record with the given state and updated-at instant. */
  public TenantRecord withState(TenantState newState, Instant newUpdatedAt) {
    return new TenantRecord(tenantId, displayName, newState, createdAt, newUpdatedAt);
  }
}
