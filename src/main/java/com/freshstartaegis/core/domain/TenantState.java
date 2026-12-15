package com.freshstartaegis.core.domain;

/**
 * Lifecycle state of a tenant (managed SOC / RL08 section 2).
 *
 * <p>Happy path: {@code ACTIVE -> SUSPENDED -> OFFBOARDING -> EXPORTED -> DELETED}, with {@code
 * OFFBOARDING} also reachable directly from {@code ACTIVE}. {@code SUSPENDED} is SOC-side only: SOC
 * access is paused while the tenant's appliance keeps protecting locally (ADR-0009). The
 * transitions enforced between these states live in {@code TenantService}.
 */
public enum TenantState {
  ACTIVE,
  SUSPENDED,
  OFFBOARDING,
  EXPORTED,
  DELETED
}
