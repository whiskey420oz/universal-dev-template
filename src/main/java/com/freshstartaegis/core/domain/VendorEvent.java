package com.freshstartaegis.core.domain;

import java.time.Instant;

/**
 * Vendor-native-ish input event, before normalization (RL04 section 2).
 *
 * <p>Every component is nullable at this boundary; {@code NormalizationService} is the validator
 * and quarantines malformed input instead of producing a partial {@link NormalizedEvent}. In
 * practice {@code sourceType}, {@code sensorId}, {@code vendorEventId} and {@code observedAt} are
 * required by the normalizer, {@code verdictAction} is mapped to a {@link Disposition} (unknown or
 * null becomes {@code UNRESOLVED}, never {@code ALLOWED}), and the remaining fields are preserved
 * verbatim when present.
 *
 * <p>{@code tenantId} (ADR-0009 section 4 reservation) is the last component and is nullable at
 * this boundary; {@code NormalizationService} requires it non-blank (server-derived at ingestion,
 * never taken from the vendor payload) and quarantines the event otherwise.
 */
public record VendorEvent(
    String sourceType,
    String sensorId,
    String vendorEventId,
    Instant observedAt,
    String verdictAction,
    String flowId,
    String assetRef,
    String ruleId,
    String ruleVersion,
    String severityRaw,
    String srcIp,
    String dstIp,
    Integer srcPort,
    Integer dstPort,
    String protocol,
    String indicatorRef,
    String tenantId) {}
