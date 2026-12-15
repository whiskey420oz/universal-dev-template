package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.IngestionStats;
import com.freshstartaegis.core.infrastructure.adapters.SuricataEveParser;
import com.freshstartaegis.core.infrastructure.adapters.WazuhAlertParser;
import com.freshstartaegis.core.infrastructure.adapters.ZeekLogParser;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryEventRepository;
import java.io.BufferedReader;
import java.io.StringReader;
import java.util.Arrays;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

// SYNTHETIC fixtures, shapes copied from the parser tests (TBD-verify RL06)
class IngestionPipelineTest {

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

  private static final String ZEEK_CONN =
      "{\"ts\":1765785600.25,\"uid\":\"C12345AbCdef\",\"conn_state\":\"SF\","
          + "\"id\":{\"orig_h\":\"192.0.2.10\",\"resp_h\":\"198.51.113.20\",\"orig_p\":12345,"
          + "\"resp_p\":443,\"proto\":\"tcp\"},\"service\":\"ssl\"}";

  private static final String WAZUH_ALERT =
      "{\"timestamp\":\"2026-12-15T00:00:00Z\",\"agent\":{\"id\":\"007\",\"name\":\"host-a\"},"
          + "\"rule\":{\"id\":\"1001\",\"level\":7,\"description\":\"synthetic description\"},"
          + "\"data\":{\"srcip\":\"192.0.2.10\"}}";

  private static IngestionPipelineService newPipeline(InMemoryEventRepository repository) {
    return new IngestionPipelineService(
        new SuricataEveParser("tenant-a"),
        new ZeekLogParser("tenant-a"),
        new WazuhAlertParser("tenant-a"),
        new NormalizationService(),
        repository);
  }

  private static void assertInvariant(IngestionStats stats) {
    Assertions.assertEquals(
        stats.totalLines(), stats.stored() + stats.duplicates() + stats.quarantined());
  }

  @Test
  void suricataMixedLinesAreStoredDuplicatedAndQuarantined() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    IngestionPipelineService pipeline = newPipeline(repository);

    IngestionStats stats =
        pipeline.ingestSuricata(List.of(BLOCKED_ALERT, "{not json", BLOCKED_ALERT, ALLOWED_ALERT));

    Assertions.assertEquals("suricata", stats.sourceType());
    Assertions.assertEquals(4, stats.totalLines());
    Assertions.assertEquals(2, stats.stored());
    Assertions.assertEquals(1, stats.duplicates());
    Assertions.assertEquals(1, stats.quarantined());
    Assertions.assertEquals(List.of(1), stats.quarantinedLineIndexes());
    assertInvariant(stats);
    Assertions.assertEquals(2, repository.countByTenant("tenant-a"));
    Assertions.assertTrue(
        repository.findByTenant("tenant-a").stream()
            .anyMatch(event -> event.disposition() == Disposition.PREVENTED));
    Assertions.assertTrue(
        repository.findByTenant("tenant-a").stream()
            .anyMatch(event -> event.disposition() == Disposition.ALLOWED));
  }

  @Test
  void zeekValidLineIsStoredUnresolvedAndMalformedLineIsQuarantined() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    IngestionPipelineService pipeline = newPipeline(repository);

    IngestionStats stats = pipeline.ingestZeek(List.of(ZEEK_CONN, "{bad json"));

    Assertions.assertEquals("zeek", stats.sourceType());
    Assertions.assertEquals(2, stats.totalLines());
    Assertions.assertEquals(1, stats.stored());
    Assertions.assertEquals(0, stats.duplicates());
    Assertions.assertEquals(1, stats.quarantined());
    Assertions.assertEquals(List.of(1), stats.quarantinedLineIndexes());
    assertInvariant(stats);
    Assertions.assertEquals(
        Disposition.UNRESOLVED, repository.findByTenant("tenant-a").get(0).disposition());
  }

  @Test
  void wazuhValidLineIsStoredWithAssetRefPreserved() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    IngestionPipelineService pipeline = newPipeline(repository);

    IngestionStats stats = pipeline.ingestWazuh(List.of(WAZUH_ALERT));

    Assertions.assertEquals("wazuh", stats.sourceType());
    Assertions.assertEquals(1, stats.totalLines());
    Assertions.assertEquals(1, stats.stored());
    Assertions.assertEquals(0, stats.duplicates());
    Assertions.assertEquals(0, stats.quarantined());
    assertInvariant(stats);
    Assertions.assertEquals("007", repository.findByTenant("tenant-a").get(0).assetRef());
  }

  @Test
  void blankAndNullLinesAreQuarantinedWithoutThrowing() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    IngestionPipelineService pipeline = newPipeline(repository);

    IngestionStats stats =
        pipeline.ingestSuricata(Arrays.asList(BLOCKED_ALERT, "", null, ALLOWED_ALERT));

    Assertions.assertEquals("suricata", stats.sourceType());
    Assertions.assertEquals(4, stats.totalLines());
    Assertions.assertEquals(2, stats.stored());
    Assertions.assertEquals(0, stats.duplicates());
    Assertions.assertEquals(2, stats.quarantined());
    Assertions.assertEquals(List.of(1, 2), stats.quarantinedLineIndexes());
    assertInvariant(stats);
    Assertions.assertEquals(2, repository.countByTenant("tenant-a"));
  }

  @Test
  void readerOverloadIngestsLinesFromReader() {
    InMemoryEventRepository repository = new InMemoryEventRepository();
    IngestionPipelineService pipeline = newPipeline(repository);

    IngestionStats stats =
        pipeline.ingestSuricata(new BufferedReader(new StringReader(BLOCKED_ALERT)));

    Assertions.assertEquals("suricata", stats.sourceType());
    Assertions.assertEquals(1, stats.totalLines());
    Assertions.assertEquals(1, stats.stored());
    Assertions.assertEquals(0, stats.duplicates());
    Assertions.assertEquals(0, stats.quarantined());
    assertInvariant(stats);
    Assertions.assertEquals(1, repository.countByTenant("tenant-a"));
  }

  @Test
  void nullLineListIsRejected() {
    IngestionPipelineService pipeline = newPipeline(new InMemoryEventRepository());

    Assertions.assertThrows(
        IllegalArgumentException.class, () -> pipeline.ingestSuricata((List<String>) null));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> pipeline.ingestZeek((List<String>) null));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> pipeline.ingestWazuh((List<String>) null));
  }
}
