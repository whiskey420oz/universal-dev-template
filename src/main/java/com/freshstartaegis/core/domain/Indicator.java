package com.freshstartaegis.core.domain;

import java.time.Instant;

/**
 * A cached threat-intel indicator with provenance (RL04 section 4).
 *
 * <p>Immutable; the cached view is never treated as truth. {@code validUntil} is nullable when the
 * source feed supplies no expiry. {@code fetchedAt} is when Core fetched the record, not the
 * source's own timestamp.
 *
 * <p>{@code tenantId} (ADR-0009 section 4 reservation) is the last component. Indicators are
 * private to their tenant by default: {@code ThreatIntelService.refresh} rejects a null/blank
 * tenant. The sole shared classification is the literal {@link #GLOBAL_TENANT_ID} for explicitly
 * public feeds (e.g. the MISP fixture adapter); a global indicator is visible to every tenant as a
 * fallback only, never overriding an exact-tenant match.
 */
public record Indicator(
    String indicatorId,
    String type,
    String value,
    String sourceFeed,
    String sourceRecordId,
    Instant fetchedAt,
    Instant validUntil,
    boolean revoked,
    String tenantId) {

  /** Tenant classification for explicitly public-feed indicators, visible to all tenants. */
  public static final String GLOBAL_TENANT_ID = "global";
}
