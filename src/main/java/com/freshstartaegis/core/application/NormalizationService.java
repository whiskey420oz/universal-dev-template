package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.QuarantineException;
import com.freshstartaegis.core.domain.VendorEvent;
import java.nio.charset.StandardCharsets;
import java.util.Locale;
import java.util.UUID;

/**
 * Converts a {@link VendorEvent} into a {@link NormalizedEvent} (schema v0.1, RL04 section 2).
 *
 * <p>Malformed input (blank/null {@code sourceType}, {@code sensorId}, {@code vendorEventId} or
 * {@code tenantId}, or a null {@code observedAt}) is quarantined via {@link QuarantineException};
 * no partial event is ever produced.
 *
 * <p>Tenant (ADR-0009 section 4): {@code tenantId} is server-derived at ingestion (bound to the
 * authenticated sensor/tenant context by the ingestion adapter), never taken from the
 * client/vendor-supplied payload, so a blank tenant quarantines rather than producing an unscoped
 * event that could merge or be stored across tenants. The tenant is passed through verbatim to the
 * {@link NormalizedEvent}.
 *
 * <p>Determinism: {@code eventId} is a name-based UUID over {@code
 * tenantId|sourceType|sensorId|vendorEventId}, so redelivery of the same vendor event yields the
 * same id and is deduped by the repository (idempotent, replayable); the same vendor id under a
 * different tenant is a different event. For the same reason {@code eventTimeIngested} is set to
 * {@code observedAt} rather than the wall clock: a stub normalizer that stamped {@code
 * Instant.now()} would make replay and tests non-deterministic. A production adapter would stamp
 * the real receipt time at its ingestion boundary.
 */
public final class NormalizationService {

  private static final String SCHEMA_VERSION = "0.1";

  public NormalizedEvent normalize(VendorEvent vendorEvent) {
    if (vendorEvent == null) {
      throw new QuarantineException("vendor event must not be null");
    }
    requireNonBlank(vendorEvent.sourceType(), "sourceType");
    requireNonBlank(vendorEvent.sensorId(), "sensorId");
    requireNonBlank(vendorEvent.vendorEventId(), "vendorEventId");
    requireNonBlank(vendorEvent.tenantId(), "tenantId");
    if (vendorEvent.observedAt() == null) {
      throw new QuarantineException("observedAt must not be null: event time is required");
    }
    String dedupeBasis =
        vendorEvent.tenantId()
            + "|"
            + vendorEvent.sourceType()
            + "|"
            + vendorEvent.sensorId()
            + "|"
            + vendorEvent.vendorEventId();
    String eventId =
        UUID.nameUUIDFromBytes(dedupeBasis.getBytes(StandardCharsets.UTF_8)).toString();
    return new NormalizedEvent(
        SCHEMA_VERSION,
        vendorEvent.sourceType(),
        vendorEvent.sensorId(),
        vendorEvent.vendorEventId(),
        mapDisposition(vendorEvent.verdictAction()),
        eventId,
        vendorEvent.observedAt(),
        vendorEvent.observedAt(),
        vendorEvent.flowId(),
        vendorEvent.assetRef(),
        vendorEvent.ruleId(),
        vendorEvent.ruleVersion(),
        vendorEvent.severityRaw(),
        vendorEvent.srcIp(),
        vendorEvent.dstIp(),
        vendorEvent.srcPort(),
        vendorEvent.dstPort(),
        // Protocol case is normalized here (Suricata "TCP" vs Zeek "tcp") so COR-2
        // 5-tuple equality can match cross-sensor; see RL04 §3.
        vendorEvent.protocol() == null
            ? null
            : vendorEvent.protocol().trim().toLowerCase(Locale.ROOT),
        vendorEvent.indicatorRef(),
        vendorEvent.tenantId());
  }

  /**
   * Maps a vendor verdict to a disposition. Matching trims and lowercases first; null or anything
   * unrecognized is {@code UNRESOLVED} — never {@code ALLOWED} (RL04 section 2).
   */
  private static Disposition mapDisposition(String verdictAction) {
    if (verdictAction == null) {
      return Disposition.UNRESOLVED;
    }
    return switch (verdictAction.trim().toLowerCase(Locale.ROOT)) {
      case "allow", "allowed", "pass" -> Disposition.ALLOWED;
      case "alert", "detected", "detect" -> Disposition.DETECTED;
      case "drop", "prevented", "silent-drop", "block" -> Disposition.PREVENTED;
      case "incident" -> Disposition.INCIDENT;
      default -> Disposition.UNRESOLVED;
    };
  }

  private static void requireNonBlank(String value, String fieldName) {
    if (value == null || value.isBlank()) {
      throw new QuarantineException(fieldName + " must not be null or blank");
    }
  }
}
