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
class SuricataEveParserTest {

  private static final String BLOCKED_ALERT =
      "{\"timestamp\":\"2026-12-15T00:00:00+00:00\",\"event_type\":\"alert\","
          + "\"src_ip\":\"192.0.2.10\",\"dest_ip\":\"198.51.113.20\",\"src_port\":12345,"
          + "\"dest_port\":443,\"protocol\":\"TCP\",\"flow_id\":987654321,"
          + "\"community_id\":\"1:abc123communityid\","
          + "\"alert\":{\"action\":\"blocked\",\"signature_id\":2021001,\"rev\":2,\"severity\":1}}";

  private static final String ALLOWED_ALERT =
      "{\"timestamp\":\"2026-12-15T00:01:00+00:00\",\"event_type\":\"alert\","
          + "\"src_ip\":\"192.0.2.10\",\"dest_ip\":\"198.51.113.20\",\"src_port\":12346,"
          + "\"dest_port\":80,\"protocol\":\"TCP\",\"flow_id\":987654322,"
          + "\"community_id\":\"1:def456communityid\","
          + "\"alert\":{\"action\":\"allowed\",\"signature_id\":2021002,\"rev\":3,\"severity\":2}}";

  private static final String FLOW_EVENT =
      "{\"timestamp\":\"2026-12-15T00:02:00+00:00\",\"event_type\":\"flow\","
          + "\"src_ip\":\"192.0.2.10\",\"dest_ip\":\"198.51.113.20\",\"src_port\":12347,"
          + "\"dest_port\":53,\"protocol\":\"UDP\",\"flow_id\":111222333,"
          + "\"community_id\":\"1:flowcommunityid\",\"flow\":{\"pkts_toserver\":1}}";

  private static final String NESTED_ALERT_TUPLE =
      "{\"timestamp\":\"2026-12-15T00:03:00+00:00\",\"event_type\":\"alert\","
          + "\"flow_id\":\"flow-text-1\",\"community_id\":\"1:nestedcommunityid\","
          + "\"alert\":{\"action\":\"dropped\",\"signature_id\":\"sig-9\",\"rev\":\"7\","
          + "\"severity\":\"high\",\"src_ip\":\"203.0.113.5\",\"dest_ip\":\"198.51.113.99\","
          + "\"src_port\":5555,\"dest_port\":22,\"protocol\":\"TCP\"}}";

  private final SuricataEveParser parser = new SuricataEveParser("tenant-a");
  private final NormalizationService normalization = new NormalizationService();

  @Test
  void blockedAlertMapsToDropWithTupleRuleAndFlowIds() {
    VendorEvent event = parser.parse(BLOCKED_ALERT);
    Assertions.assertEquals("tenant-a", event.tenantId());
    Assertions.assertEquals("suricata", event.sourceType());
    Assertions.assertEquals("suricata", event.sensorId());
    Assertions.assertEquals("987654321", event.vendorEventId());
    Assertions.assertEquals(Instant.parse("2026-12-15T00:00:00Z"), event.observedAt());
    Assertions.assertEquals("drop", event.verdictAction());
    Assertions.assertEquals("1:abc123communityid", event.flowId());
    Assertions.assertEquals("2021001", event.ruleId());
    Assertions.assertEquals("2", event.ruleVersion());
    Assertions.assertEquals("1", event.severityRaw());
    Assertions.assertNull(event.assetRef());
    Assertions.assertNull(event.indicatorRef());
    Assertions.assertEquals("192.0.2.10", event.srcIp());
    Assertions.assertEquals("198.51.113.20", event.dstIp());
    Assertions.assertEquals(12345, event.srcPort());
    Assertions.assertEquals(443, event.dstPort());
    Assertions.assertEquals("TCP", event.protocol());
  }

  @Test
  void blockedAlertPipelineNormalizesToPreventedWithTuplePreserved() {
    NormalizedEvent normalized = normalization.normalize(parser.parse(BLOCKED_ALERT));
    Assertions.assertEquals(Disposition.PREVENTED, normalized.disposition());
    Assertions.assertEquals("987654321", normalized.vendorEventId());
    Assertions.assertEquals("1:abc123communityid", normalized.flowId());
    Assertions.assertEquals("2021001", normalized.ruleId());
    Assertions.assertEquals("192.0.2.10", normalized.srcIp());
    Assertions.assertEquals("198.51.113.20", normalized.dstIp());
    Assertions.assertEquals(12345, normalized.srcPort());
    Assertions.assertEquals(443, normalized.dstPort());
    Assertions.assertEquals(
        "tcp", normalized.protocol()); // lower-cased by NormalizationService (COR-2)
  }

  @Test
  void allowedAlertMapsToAllowAndNormalizesToAllowed() {
    VendorEvent event = parser.parse(ALLOWED_ALERT);
    Assertions.assertEquals("allow", event.verdictAction());
    NormalizedEvent normalized = normalization.normalize(event);
    Assertions.assertEquals(Disposition.ALLOWED, normalized.disposition());
    Assertions.assertEquals("987654322", normalized.vendorEventId());
    Assertions.assertEquals("1:def456communityid", normalized.flowId());
  }

  @Test
  void droppedAndRejectActionsAlsoMapToDrop() {
    for (String action : new String[] {"dropped", "reject"}) {
      String line = BLOCKED_ALERT.replace("\"blocked\"", "\"" + action + "\"");
      Assertions.assertEquals("drop", parser.parse(line).verdictAction(), "action=" + action);
    }
  }

  @Test
  void flowEventWithoutAlertIsObservationalNullVerdictAndUnresolved() {
    VendorEvent event = parser.parse(FLOW_EVENT);
    Assertions.assertNull(event.verdictAction());
    Assertions.assertNull(event.ruleId());
    Assertions.assertNull(event.ruleVersion());
    Assertions.assertNull(event.severityRaw());
    Assertions.assertEquals("111222333", event.vendorEventId());
    Assertions.assertEquals("1:flowcommunityid", event.flowId());

    NormalizedEvent normalized = normalization.normalize(event);
    Assertions.assertEquals(Disposition.UNRESOLVED, normalized.disposition());
    Assertions.assertEquals("192.0.2.10", normalized.srcIp());
    Assertions.assertEquals("198.51.113.20", normalized.dstIp());
    Assertions.assertEquals(12347, normalized.srcPort());
    Assertions.assertEquals(53, normalized.dstPort());
    Assertions.assertEquals(
        "udp", normalized.protocol()); // lower-cased by NormalizationService (COR-2)
  }

  @Test
  void nestedAlertTupleIsUsedWhenTopLevelTupleAbsent() {
    VendorEvent event = parser.parse(NESTED_ALERT_TUPLE);
    Assertions.assertEquals("drop", event.verdictAction());
    Assertions.assertEquals("flow-text-1", event.vendorEventId());
    Assertions.assertEquals("sig-9", event.ruleId());
    Assertions.assertEquals("7", event.ruleVersion());
    Assertions.assertEquals("high", event.severityRaw());
    Assertions.assertEquals("203.0.113.5", event.srcIp());
    Assertions.assertEquals("198.51.113.99", event.dstIp());
    Assertions.assertEquals(5555, event.srcPort());
    Assertions.assertEquals(22, event.dstPort());
    Assertions.assertEquals("TCP", event.protocol());
  }

  @Test
  void malformedJsonAndMissingTimestampAreQuarantined() {
    Assertions.assertThrows(QuarantineException.class, () -> parser.parse("{not json"));
    Assertions.assertThrows(QuarantineException.class, () -> parser.parse("[1,2,3]"));
    Assertions.assertThrows(
        QuarantineException.class, () -> parser.parse("{\"event_type\":\"alert\",\"flow_id\":1}"));
  }
}
