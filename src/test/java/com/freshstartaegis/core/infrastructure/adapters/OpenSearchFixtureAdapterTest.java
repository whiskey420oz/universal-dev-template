package com.freshstartaegis.core.infrastructure.adapters;

import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.QuarantineException;
import com.freshstartaegis.core.infrastructure.adapters.http.HttpTransport;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

// SYNTHETIC fixture, shape TBD-verify RL06
class OpenSearchFixtureAdapterTest {

  private static final String TWO_HITS =
      "{\"hits\":{\"hits\":["
          + "{\"_source\":{\"schemaVersion\":\"0.1\",\"sourceType\":\"suricata\","
          + "\"sensorId\":\"suricata\",\"vendorEventId\":\"987654321\","
          + "\"disposition\":\"PREVENTED\",\"eventId\":\"evt-1\","
          + "\"eventTimeObserved\":\"2026-12-15T00:00:00Z\","
          + "\"eventTimeIngested\":\"2026-12-15T00:00:00Z\",\"flowId\":\"flow-1\","
          + "\"assetRef\":\"host-a\",\"ruleId\":\"2021001\",\"ruleVersion\":\"2\","
          + "\"vendorSeverityRaw\":\"1\",\"srcIp\":\"192.0.2.10\",\"dstIp\":\"198.51.113.20\","
          + "\"srcPort\":12345,\"dstPort\":443,\"protocol\":\"tcp\"}},"
          + "{\"_source\":{\"schemaVersion\":\"0.1\",\"sourceType\":\"suricata\","
          + "\"sensorId\":\"suricata\",\"vendorEventId\":\"987654322\","
          + "\"disposition\":\"DETECTED\",\"eventId\":\"evt-2\","
          + "\"eventTimeObserved\":\"2026-12-15T00:01:00Z\","
          + "\"eventTimeIngested\":\"2026-12-15T00:01:00Z\",\"flowId\":\"flow-1\","
          + "\"ruleId\":\"2021002\",\"severityRaw\":\"2\"}}"
          + "]}}";

  @Test
  void indexPutsNonNullFieldsAndReturnsResponseVerbatim() {
    FakeTransport transport = new FakeTransport("{}");
    OpenSearchFixtureAdapter adapter = new OpenSearchFixtureAdapter(transport);

    String response = adapter.indexEvent(event());

    Assertions.assertEquals("{}", response);
    Assertions.assertEquals("PUT", transport.method);
    Assertions.assertEquals("/_doc/evt-1", transport.uri);
    Assertions.assertTrue(transport.body.contains("\"eventId\":\"evt-1\""), transport.body);
    Assertions.assertTrue(transport.body.contains("\"disposition\":\"PREVENTED\""), transport.body);
    Assertions.assertTrue(transport.body.contains("\"flowId\":\"flow-1\""), transport.body);
    Assertions.assertFalse(transport.body.contains("assetRef"), transport.body);
    Assertions.assertFalse(transport.body.contains("indicatorRef"), transport.body);
  }

  @Test
  void searchPostsTermQueryAndParsesHitsPreservingDispositionAndFlowId() {
    FakeTransport transport = new FakeTransport(TWO_HITS);
    OpenSearchFixtureAdapter adapter = new OpenSearchFixtureAdapter(transport);

    List<NormalizedEvent> events = adapter.searchByFlowId("flow-1");

    Assertions.assertEquals("POST", transport.method);
    Assertions.assertEquals("/_search", transport.uri);
    Assertions.assertTrue(transport.body.contains("\"flowId\":\"flow-1\""), transport.body);
    Assertions.assertEquals(2, events.size());

    NormalizedEvent first = events.get(0);
    Assertions.assertEquals("evt-1", first.eventId());
    Assertions.assertEquals(Disposition.PREVENTED, first.disposition());
    Assertions.assertEquals("flow-1", first.flowId());
    Assertions.assertEquals("host-a", first.assetRef());
    Assertions.assertEquals("2021001", first.ruleId());
    Assertions.assertEquals("1", first.vendorSeverityRaw());
    Assertions.assertEquals(Instant.parse("2026-12-15T00:00:00Z"), first.eventTimeObserved());
    Assertions.assertEquals("192.0.2.10", first.srcIp());
    Assertions.assertEquals(443, first.dstPort());

    NormalizedEvent second = events.get(1);
    Assertions.assertEquals("evt-2", second.eventId());
    Assertions.assertEquals(Disposition.DETECTED, second.disposition());
    Assertions.assertEquals("flow-1", second.flowId());
    Assertions.assertEquals("2", second.vendorSeverityRaw()); // severityRaw fallback name
    Assertions.assertNull(second.srcIp());
    Assertions.assertNull(second.dstPort());
  }

  @Test
  void malformedSearchResponseIsQuarantined() {
    FakeTransport transport = new FakeTransport("{not json");
    OpenSearchFixtureAdapter adapter = new OpenSearchFixtureAdapter(transport);

    Assertions.assertThrows(QuarantineException.class, () -> adapter.searchByFlowId("flow-1"));
  }

  private static NormalizedEvent event() {
    Instant observed = Instant.parse("2026-12-15T00:00:00Z");
    return new NormalizedEvent(
        "0.1",
        "suricata",
        "suricata",
        "987654321",
        Disposition.PREVENTED,
        "evt-1",
        observed,
        observed,
        "flow-1",
        null,
        "2021001",
        "2",
        "1",
        "192.0.2.10",
        "198.51.113.20",
        12345,
        443,
        "tcp",
        null,
        "tenant-a");
  }

  private static final class FakeTransport implements HttpTransport {

    private final String response;
    private String method;
    private String uri;
    private String body;

    private FakeTransport(String response) {
      this.response = response;
    }

    @Override
    public String send(String method, String uri, String body) {
      this.method = method;
      this.uri = uri;
      this.body = body;
      return response;
    }
  }
}
