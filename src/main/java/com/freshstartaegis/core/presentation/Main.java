package com.freshstartaegis.core.presentation;

import com.freshstartaegis.core.application.CorrelationService;
import com.freshstartaegis.core.application.IncidentService;
import com.freshstartaegis.core.application.IngestionPipelineService;
import com.freshstartaegis.core.application.LogRedactionService;
import com.freshstartaegis.core.application.NormalizationService;
import com.freshstartaegis.core.application.PromotionService;
import com.freshstartaegis.core.application.ReportService;
import com.freshstartaegis.core.domain.CorrelationGroup;
import com.freshstartaegis.core.domain.IdentityPort;
import com.freshstartaegis.core.domain.IncidentRecord;
import com.freshstartaegis.core.domain.IngestionStats;
import com.freshstartaegis.core.domain.LogLevel;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.PromotionResult;
import com.freshstartaegis.core.domain.ReportKind;
import com.freshstartaegis.core.domain.TenantReport;
import com.freshstartaegis.core.infrastructure.adapters.SuricataEveParser;
import com.freshstartaegis.core.infrastructure.adapters.WazuhAlertParser;
import com.freshstartaegis.core.infrastructure.adapters.ZeekLogParser;
import com.freshstartaegis.core.infrastructure.persistence.SqliteEventRepository;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryAuditStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryIncidentStore;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.time.Duration;
import java.time.Instant;
import java.util.List;

/** Composition-root demo over a temporary-file SQLite repository; synthetic fixtures only. */
public final class Main {
  // GoldenPathIntegrationTest EVE_BLOCKED_ALERT / ZEEK_CONN fixtures, verbatim (Zeek ts at T+30s).
  private static final String EVE_BLOCKED_ALERT =
      "{\"timestamp\":\"2026-12-15T00:00:00+00:00\",\"event_type\":\"alert\","
          + "\"src_ip\":\"192.0.2.10\",\"dest_ip\":\"198.51.113.20\",\"src_port\":12345,"
          + "\"dest_port\":443,\"protocol\":\"TCP\",\"flow_id\":987654321,"
          + "\"community_id\":\"1:abc123communityid\","
          + "\"alert\":{\"action\":\"blocked\",\"signature_id\":2021001,\"rev\":2,\"severity\":1}}";
  private static final String ZEEK_CONN =
      "{\"ts\":1797292830.0,\"uid\":\"zeek-uid-1\",\"conn_state\":\"SF\","
          + "\"id\":{\"orig_h\":\"192.0.2.10\",\"resp_h\":\"198.51.113.20\",\"orig_p\":12345,"
          + "\"resp_p\":443,\"proto\":\"tcp\"},\"service\":\"ssl\"}";

  private Main() {}

  public static void main(String[] args) {
    Path dbFile;
    try {
      dbFile = Files.createTempFile("aegis-stub-", ".db");
    } catch (IOException e) {
      // The demo signature declares no checked exceptions: failing to allocate its temp
      // SQLite file is fatal, so surface it as an IllegalStateException with the cause.
      throw new IllegalStateException("Failed to create temporary SQLite database file", e);
    }
    try (SqliteEventRepository repository = new SqliteEventRepository(dbFile)) {
      Instant t = Instant.parse("2026-12-15T00:00:00Z");
      String tenant = "tenant-a";
      String actor = "demo-admin";
      IdentityPort identityPort = new DemoIdentityPort();
      IngestionPipelineService pipeline =
          new IngestionPipelineService(
              new SuricataEveParser(tenant),
              new ZeekLogParser(tenant),
              new WazuhAlertParser(tenant),
              new NormalizationService(),
              repository);
      IngestionStats suricataStats = pipeline.ingestSuricata(List.of(EVE_BLOCKED_ALERT));
      IngestionStats zeekStats = pipeline.ingestZeek(List.of(ZEEK_CONN));
      List<NormalizedEvent> events = repository.findByTenant(tenant);
      List<CorrelationGroup> groups =
          new CorrelationService().correlate(events, Duration.ofMinutes(5));
      CorrelationGroup group = groups.get(0);
      PromotionResult promotion = new PromotionService().promote(group);
      IncidentService incidents =
          new IncidentService(identityPort, new InMemoryIncidentStore(), new InMemoryAuditStore());
      IncidentRecord candidate =
          incidents.createCandidate(promotion, group, tenant, actor, t.plusSeconds(60));
      String incidentId = candidate.incidentId();
      incidents.triage(incidentId, actor, t.plusSeconds(61));
      incidents.confirm(incidentId, actor, t.plusSeconds(62));
      incidents.startInvestigation(incidentId, actor, t.plusSeconds(63));
      incidents.proposeContainment(incidentId, actor, "block source", t.plusSeconds(64));
      incidents.approveContainment(incidentId, actor, t.plusSeconds(65));
      incidents.executeResponse(incidentId, actor, t.plusSeconds(66));
      incidents.verify(incidentId, actor, t.plusSeconds(67));
      incidents.resolve(incidentId, actor, t.plusSeconds(68));
      IncidentRecord closed = incidents.close(incidentId, actor, t.plusSeconds(69));
      TenantReport report =
          new ReportService(identityPort, repository, incidents, new InMemoryAuditStore())
              .generate(ReportKind.POSTURE, tenant, actor, t.plusSeconds(120));
      LogRedactionService logger = new LogRedactionService();
      logInfo(
          logger,
          "ingestion.suricata stored="
              + suricataStats.stored()
              + " quarantined="
              + suricataStats.quarantined());
      logInfo(
          logger,
          "ingestion.zeek stored="
              + zeekStats.stored()
              + " quarantined="
              + zeekStats.quarantined());
      logInfo(logger, "promotion disposition=" + promotion.disposition());
      logInfo(logger, "incident state=" + closed.state() + " id=" + closed.incidentId());
      logInfo(
          logger,
          "report events="
              + report.eventCount()
              + " sha256="
              + report.sha256Hex().substring(0, 12));
    } finally {
      // Demo temp cleanup only (the production DB path comes from config later, ADR-0010):
      // best-effort, so a leftover temp/WAL/SHM file never masks the demo outcome above.
      try {
        Files.deleteIfExists(dbFile);
        Files.deleteIfExists(dbFile.resolveSibling(dbFile.getFileName() + "-wal"));
        Files.deleteIfExists(dbFile.resolveSibling(dbFile.getFileName() + "-shm"));
      } catch (IOException ignored) {
        // Best-effort demo temp cleanup; the OS temp directory is reclaimed eventually.
      }
    }
  }

  private static void logInfo(LogRedactionService logger, String message) {
    System.out.println(logger.log(LogLevel.INFO, message));
  }

  /**
   * DEMO/LOCAL STUB ONLY: never production auth; real wiring via ADR-0005 hybrid identity at RL06.
   */
  private static final class DemoIdentityPort implements IdentityPort {
    @Override
    public boolean authenticate(String subjectRef) {
      return true;
    }

    @Override
    public boolean authorize(String subjectRef, String action) {
      return true;
    }
  }
}
