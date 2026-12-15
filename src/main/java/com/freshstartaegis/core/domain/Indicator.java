package com.freshstartaegis.core.domain;

import java.time.Instant;

/**
 * A cached threat-intel indicator with provenance (RL04 section 4).
 *
 * <p>Immutable; the cached view is never treated as truth. {@code validUntil} is nullable when the
 * source feed supplies no expiry. {@code fetchedAt} is when Core fetched the record, not the
 * source's own timestamp.
 */
public record Indicator(
    String indicatorId,
    String type,
    String value,
    String sourceFeed,
    String sourceRecordId,
    Instant fetchedAt,
    Instant validUntil,
    boolean revoked) {}
