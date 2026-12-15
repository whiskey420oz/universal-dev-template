package com.freshstartaegis.core;

import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.NormalizedEvent;
import java.time.Instant;

/**
 * Test factory for {@link NormalizedEvent} covering all record components, so individual tests only
 * set the fields relevant to the rule under test. Unset correlation hints default to null and
 * therefore never merge by accident. {@code tenantId} defaults to {@code "tenant-a"} (ADR-0009
 * reservation) so factory events are scoped and can merge; use {@link Builder#tenantId(String)} /
 * {@link Builder#withTenant(String)} to scope an event to another (or no) tenant.
 */
final class NormalizedEventFactory {

  private NormalizedEventFactory() {}

  static Builder builder(String eventId) {
    return new Builder(eventId);
  }

  static final class Builder {

    private final String eventId;
    private String sourceType = "suricata";
    private String sensorId = "sensor-1";
    private String vendorEventId;
    private Disposition disposition = Disposition.DETECTED;
    private Instant observed = Instant.EPOCH;
    private String flowId;
    private String assetRef;
    private String srcIp;
    private String dstIp;
    private Integer srcPort;
    private Integer dstPort;
    private String protocol;
    private String indicatorRef;
    private String tenantId = "tenant-a";

    private Builder(String eventId) {
      this.eventId = eventId;
      this.vendorEventId = eventId == null ? null : "vendor-" + eventId;
    }

    Builder sourceType(String sourceType) {
      this.sourceType = sourceType;
      return this;
    }

    Builder sensorId(String sensorId) {
      this.sensorId = sensorId;
      return this;
    }

    Builder vendorEventId(String vendorEventId) {
      this.vendorEventId = vendorEventId;
      return this;
    }

    Builder disposition(Disposition disposition) {
      this.disposition = disposition;
      return this;
    }

    Builder observed(Instant observed) {
      this.observed = observed;
      return this;
    }

    Builder flowId(String flowId) {
      this.flowId = flowId;
      return this;
    }

    Builder assetRef(String assetRef) {
      this.assetRef = assetRef;
      return this;
    }

    Builder tuple(String srcIp, String dstIp, Integer srcPort, Integer dstPort, String protocol) {
      this.srcIp = srcIp;
      this.dstIp = dstIp;
      this.srcPort = srcPort;
      this.dstPort = dstPort;
      this.protocol = protocol;
      return this;
    }

    Builder srcIp(String srcIp) {
      this.srcIp = srcIp;
      return this;
    }

    Builder dstIp(String dstIp) {
      this.dstIp = dstIp;
      return this;
    }

    Builder srcPort(Integer srcPort) {
      this.srcPort = srcPort;
      return this;
    }

    Builder dstPort(Integer dstPort) {
      this.dstPort = dstPort;
      return this;
    }

    Builder protocol(String protocol) {
      this.protocol = protocol;
      return this;
    }

    Builder indicatorRef(String indicatorRef) {
      this.indicatorRef = indicatorRef;
      return this;
    }

    Builder tenantId(String tenantId) {
      this.tenantId = tenantId;
      return this;
    }

    /** Alias for {@link #tenantId(String)}. */
    Builder withTenant(String tenantId) {
      return tenantId(tenantId);
    }

    NormalizedEvent build() {
      return new NormalizedEvent(
          "0.1",
          sourceType,
          sensorId,
          vendorEventId,
          disposition,
          eventId,
          observed,
          observed,
          flowId,
          assetRef,
          null,
          null,
          null,
          srcIp,
          dstIp,
          srcPort,
          dstPort,
          protocol,
          indicatorRef,
          tenantId);
    }
  }
}
