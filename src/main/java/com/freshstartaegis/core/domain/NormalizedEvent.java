package com.freshstartaegis.core.domain;

import java.time.Instant;

/**
 * Normalized event (RL04 schema v0.1 essentials).
 *
 * <p>Immutable and framework-free. The trailing fields are nullable when a source does not supply
 * them: {@code flowId} and {@code assetRef} are correlation hints, {@code ruleId}/{@code
 * ruleVersion} identify the detection rule, and {@code vendorSeverityRaw} preserves the vendor's
 * severity verbatim. {@code eventTimeObserved} is the sensor-claimed time and {@code
 * eventTimeIngested} the Core receipt time (the stub normalizer sets both to the observed time for
 * replay determinism; see {@code NormalizationService}).
 */
public record NormalizedEvent(
    String schemaVersion,
    String sourceType,
    String sensorId,
    String vendorEventId,
    Disposition disposition,
    String eventId,
    Instant eventTimeObserved,
    Instant eventTimeIngested,
    String flowId,
    String assetRef,
    String ruleId,
    String ruleVersion,
    String vendorSeverityRaw) {}
