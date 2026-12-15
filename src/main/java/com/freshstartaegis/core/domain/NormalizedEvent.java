package com.freshstartaegis.core.domain;

import java.time.Instant;

/**
 * Normalized event (RL04 schema v0.1 essentials).
 *
 * <p>Immutable and framework-free. The trailing fields are nullable when a source does not supply
 * them: {@code flowId} and {@code assetRef} are correlation hints, {@code ruleId}/{@code
 * ruleVersion} identify the detection rule, and {@code vendorSeverityRaw} preserves the vendor's
 * severity verbatim. The appended 5-tuple fields ({@code srcIp}, {@code dstIp}, {@code srcPort},
 * {@code dstPort}, {@code protocol}) and {@code indicatorRef} are likewise nullable when a source
 * does not supply them; they are correlation hints (rules COR-2 and COR-4). {@code
 * eventTimeObserved} is the sensor-claimed time and {@code eventTimeIngested} the Core receipt time
 * (the stub normalizer sets both to the observed time for replay determinism; see {@code
 * NormalizationService}).
 *
 * <p>{@code tenantId} (ADR-0009 section 4 reservation) is the last component and is nullable in
 * this record itself; enforcement lives at the ingestion/repository boundaries ({@code
 * NormalizationService} quarantines a blank tenant, {@code InMemoryEventRepository} rejects it),
 * and correlation never merges events across tenants (or with a null/blank tenant).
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
    String vendorSeverityRaw,
    String srcIp,
    String dstIp,
    Integer srcPort,
    Integer dstPort,
    String protocol,
    String indicatorRef,
    String tenantId) {}
