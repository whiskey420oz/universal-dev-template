package com.freshstartaegis.core.infrastructure.adapters;

import com.freshstartaegis.core.application.ThreatIntelService;
import com.freshstartaegis.core.domain.Indicator;
import com.freshstartaegis.core.domain.IntelState;
import com.freshstartaegis.core.domain.QuarantineException;
import com.freshstartaegis.core.infrastructure.adapters.http.HttpTransport;
import java.time.Duration;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

// SYNTHETIC fixture, shape TBD-verify RL06
class MispFixtureAdapterTest {

  private static final Instant NOW = Instant.parse("2026-12-15T00:00:00Z");

  private static final String TWO_ATTRIBUTES =
      "{\"Attribute\":["
          + "{\"uuid\":\"11111111-1111-1111-1111-111111111111\",\"type\":\"ip-dst\","
          + "\"value\":\"203.0.113.10\",\"timestamp\":\"1765785600\",\"to_ids\":true},"
          + "{\"uuid\":\"22222222-2222-2222-2222-222222222222\",\"type\":\"domain\","
          + "\"value\":\"example.test\",\"timestamp\":1765785600,\"to_ids\":false}"
          + "]}";

  @Test
  void fetchParsesAttributesWithFixtureProvenance() {
    FakeTransport transport = new FakeTransport(TWO_ATTRIBUTES);
    MispFixtureAdapter adapter = new MispFixtureAdapter(transport);

    List<Indicator> indicators = adapter.fetchIndicators(NOW);

    Assertions.assertEquals("GET", transport.method);
    Assertions.assertEquals("/attributes", transport.uri);
    Assertions.assertNull(transport.body);
    Assertions.assertEquals(2, indicators.size());

    Indicator first = indicators.get(0);
    Assertions.assertEquals("misp-11111111-1111-1111-1111-111111111111", first.indicatorId());
    Assertions.assertEquals("11111111-1111-1111-1111-111111111111", first.sourceRecordId());
    Assertions.assertEquals("ip-dst", first.type());
    Assertions.assertEquals("203.0.113.10", first.value());
    Assertions.assertEquals("misp-fixture", first.sourceFeed());
    Assertions.assertEquals(NOW, first.fetchedAt());
    Assertions.assertNull(first.validUntil());
    Assertions.assertFalse(first.revoked());
    Assertions.assertEquals("global", first.tenantId());

    Indicator second = indicators.get(1);
    Assertions.assertEquals("22222222-2222-2222-2222-222222222222", second.sourceRecordId());
    Assertions.assertEquals("domain", second.type());
    Assertions.assertEquals("example.test", second.value());
    Assertions.assertFalse(second.revoked()); // to_ids=false is not a revocation signal
  }

  @Test
  void fetchedIndicatorsAreFreshInThreatIntelServiceWithinTtl() {
    MispFixtureAdapter adapter = new MispFixtureAdapter(new FakeTransport(TWO_ATTRIBUTES));
    ThreatIntelService service = new ThreatIntelService(Duration.ofDays(1));

    Assertions.assertEquals(2, service.refresh(adapter.fetchIndicators(NOW)));

    Assertions.assertEquals(
        IntelState.FRESH,
        service.lookup("ip-dst", "203.0.113.10", "tenant-a", NOW).orElseThrow().state());
    Assertions.assertEquals(
        IntelState.FRESH,
        service
            .lookup("domain", "example.test", "tenant-a", NOW.plus(Duration.ofHours(1)))
            .orElseThrow()
            .state());
  }

  @Test
  void entriesMissingTypeOrValueAreSkipped() {
    String response =
        "{\"Attribute\":["
            + "{\"uuid\":\"33333333-3333-3333-3333-333333333333\",\"type\":\"ip-dst\"},"
            + "{\"uuid\":\"44444444-4444-4444-4444-444444444444\",\"value\":\"203.0.113.11\"}"
            + "]}";
    MispFixtureAdapter adapter = new MispFixtureAdapter(new FakeTransport(response));

    Assertions.assertTrue(adapter.fetchIndicators(NOW).isEmpty());
  }

  @Test
  void malformedResponseIsQuarantined() {
    MispFixtureAdapter adapter = new MispFixtureAdapter(new FakeTransport("{not json"));

    Assertions.assertThrows(QuarantineException.class, () -> adapter.fetchIndicators(NOW));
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
