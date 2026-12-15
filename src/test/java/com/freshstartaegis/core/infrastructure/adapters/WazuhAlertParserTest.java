package com.freshstartaegis.core.infrastructure.adapters;

import com.freshstartaegis.core.application.NormalizationService;
import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.QuarantineException;
import com.freshstartaegis.core.domain.VendorEvent;
import java.time.Instant;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

// SYNTHETIC fixture, shape TBD-verify RL06
class WazuhAlertParserTest {

  private static final String ALERT =
      "{\"timestamp\":\"2026-12-15T00:00:00Z\",\"agent\":{\"id\":\"007\",\"name\":\"host-a\"},"
          + "\"rule\":{\"id\":\"1001\",\"level\":7,\"description\":\"synthetic description\"},"
          + "\"data\":{\"srcip\":\"192.0.2.10\"}}";

  private static final String ALERT_WITH_ID =
      "{\"id\":\"wazuh-alert-1\",\"timestamp\":\"2026-12-15T00:01:00+00:00\","
          + "\"agent\":{\"name\":\"host-b\"},\"rule\":{\"id\":1002,\"level\":\"high\"}}";

  private final WazuhAlertParser parser = new WazuhAlertParser("tenant-a");
  private final NormalizationService normalization = new NormalizationService();

  @Test
  void alertMapsAgentRuleAndSeverityWithNullVerdict() {
    VendorEvent event = parser.parse(ALERT);
    Assertions.assertEquals("tenant-a", event.tenantId());
    Assertions.assertEquals("wazuh", event.sourceType());
    Assertions.assertEquals("007", event.sensorId());
    Assertions.assertEquals("007-2026-12-15T00:00:00Z", event.vendorEventId());
    Assertions.assertEquals(Instant.parse("2026-12-15T00:00:00Z"), event.observedAt());
    Assertions.assertNull(event.verdictAction());
    Assertions.assertEquals("007", event.assetRef());
    Assertions.assertEquals("1001", event.ruleId());
    Assertions.assertNull(event.ruleVersion());
    Assertions.assertEquals("7", event.severityRaw());
    Assertions.assertNull(event.flowId());
    Assertions.assertNull(event.srcIp());
    Assertions.assertNull(event.dstIp());
    Assertions.assertNull(event.srcPort());
    Assertions.assertNull(event.dstPort());
    Assertions.assertNull(event.protocol());
    Assertions.assertNull(event.indicatorRef());
  }

  @Test
  void alertPipelineNormalizesToUnresolvedWithAssetRuleAndSeverity() {
    NormalizedEvent normalized = normalization.normalize(parser.parse(ALERT));
    Assertions.assertEquals(Disposition.UNRESOLVED, normalized.disposition());
    Assertions.assertEquals("wazuh", normalized.sourceType());
    Assertions.assertEquals("007", normalized.sensorId());
    Assertions.assertEquals("007", normalized.assetRef());
    Assertions.assertEquals("1001", normalized.ruleId());
    Assertions.assertEquals("7", normalized.vendorSeverityRaw());
  }

  @Test
  void topLevelIdWinsAndOffsetTimestampAndAgentNameFallbackApply() {
    VendorEvent event = parser.parse(ALERT_WITH_ID);
    Assertions.assertEquals("wazuh-alert-1", event.vendorEventId());
    Assertions.assertEquals("wazuh", event.sensorId());
    Assertions.assertEquals(Instant.parse("2026-12-15T00:01:00Z"), event.observedAt());
    Assertions.assertEquals("host-b", event.assetRef());
    Assertions.assertEquals("1002", event.ruleId());
    Assertions.assertEquals("high", event.severityRaw());
  }

  @Test
  void malformedJsonAndMissingTimestampAreQuarantined() {
    Assertions.assertThrows(QuarantineException.class, () -> parser.parse("{not json"));
    Assertions.assertThrows(QuarantineException.class, () -> parser.parse("[1,2,3]"));
    Assertions.assertThrows(
        QuarantineException.class,
        () -> parser.parse("{\"agent\":{\"id\":\"007\"},\"rule\":{\"id\":\"1001\"}}"));
  }
}
