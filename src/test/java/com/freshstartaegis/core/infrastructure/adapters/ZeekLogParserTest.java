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
class ZeekLogParserTest {

  private static final String CONN =
      "{\"ts\":1765785600.25,\"uid\":\"C12345AbCdef\",\"conn_state\":\"SF\","
          + "\"id\":{\"orig_h\":\"192.0.2.10\",\"resp_h\":\"198.51.113.20\",\"orig_p\":12345,"
          + "\"resp_p\":443,\"proto\":\"tcp\"},\"service\":\"ssl\"}";

  private final ZeekLogParser parser = new ZeekLogParser("tenant-a");
  private final NormalizationService normalization = new NormalizationService();

  @Test
  void connMapsTupleProtoAndUidWithNullVerdict() {
    VendorEvent event = parser.parse(CONN);
    Assertions.assertEquals("tenant-a", event.tenantId());
    Assertions.assertEquals("zeek", event.sourceType());
    Assertions.assertEquals("zeek", event.sensorId());
    Assertions.assertEquals("C12345AbCdef", event.vendorEventId());
    Assertions.assertEquals("C12345AbCdef", event.flowId());
    Assertions.assertEquals(Instant.ofEpochMilli(1765785600250L), event.observedAt());
    Assertions.assertNull(event.verdictAction());
    Assertions.assertNull(event.ruleId());
    Assertions.assertNull(event.ruleVersion());
    Assertions.assertNull(event.severityRaw());
    Assertions.assertNull(event.assetRef());
    Assertions.assertNull(event.indicatorRef());
    Assertions.assertEquals("192.0.2.10", event.srcIp());
    Assertions.assertEquals("198.51.113.20", event.dstIp());
    Assertions.assertEquals(12345, event.srcPort());
    Assertions.assertEquals(443, event.dstPort());
    Assertions.assertEquals("tcp", event.protocol());
  }

  @Test
  void connPipelineNormalizesToUnresolvedWithTuplePreserved() {
    NormalizedEvent normalized = normalization.normalize(parser.parse(CONN));
    Assertions.assertEquals(Disposition.UNRESOLVED, normalized.disposition());
    Assertions.assertEquals("zeek", normalized.sourceType());
    Assertions.assertEquals("C12345AbCdef", normalized.vendorEventId());
    Assertions.assertEquals("C12345AbCdef", normalized.flowId());
    Assertions.assertEquals(Instant.ofEpochMilli(1765785600250L), normalized.eventTimeObserved());
    Assertions.assertEquals("192.0.2.10", normalized.srcIp());
    Assertions.assertEquals("198.51.113.20", normalized.dstIp());
    Assertions.assertEquals(12345, normalized.srcPort());
    Assertions.assertEquals(443, normalized.dstPort());
    Assertions.assertEquals("tcp", normalized.protocol());
  }

  @Test
  void malformedJsonAndMissingTsAreQuarantined() {
    Assertions.assertThrows(QuarantineException.class, () -> parser.parse("{not json"));
    Assertions.assertThrows(QuarantineException.class, () -> parser.parse("[1,2,3]"));
    Assertions.assertThrows(
        QuarantineException.class, () -> parser.parse("{\"uid\":\"C12345AbCdef\"}"));
  }
}
