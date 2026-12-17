package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.AllowAllIdentityPort;
import com.freshstartaegis.core.application.ExposureScanService;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.ScanJob;
import com.freshstartaegis.core.domain.ScanJobState;
import com.freshstartaegis.core.domain.ScanKind;
import com.freshstartaegis.core.infrastructure.stubs.FakeScanRunner;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryAuditStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryScanJobStore;
import java.nio.file.Path;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

/**
 * SQLite scan job store: field round-trip keyed by job id alone (all scalar components, enums and
 * the nullable result summary included), upsert replacing a record exactly in place, tenant
 * isolation, the global first-inserted idempotency-key lookup, fail-closed null/blank lookups,
 * close/reopen persistence, and job state plus the generated-id sequence and the audit trail
 * surviving a service restart. {@code ScanJob} carries no collection, so no child-table behaviour
 * is exercised here.
 */
class SqliteScanJobStoreTest {

  @TempDir Path dir;

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");

  @Test
  void saveAndFindByJobIdRoundTripAllFields() {
    ScanJob maximal = maximalRecord();
    ScanJob minimal = new ScanJob("scan-2", null, null, null, null, null, null, null, null);
    try (SqliteScanJobStore store = new SqliteScanJobStore(dir.resolve("scan-jobs.db"))) {
      Assertions.assertEquals(maximal, store.save(maximal));
      Assertions.assertEquals(minimal, store.save(minimal));

      ScanJob found = store.findByJobId("scan-1").orElseThrow();
      Assertions.assertEquals(maximal, found);
      Assertions.assertEquals("scan-1", found.jobId());
      Assertions.assertEquals(ScanKind.AMASS, found.kind());
      Assertions.assertEquals("example.com", found.target());
      Assertions.assertEquals(ScanJobState.COMPLETED, found.state());
      Assertions.assertEquals(Instant.parse("2026-12-15T00:00:00.123456789Z"), found.submittedAt());
      Assertions.assertEquals("admin", found.submittedBy());
      Assertions.assertEquals("key-1", found.idempotencyKey());
      Assertions.assertEquals("amass:ok:example.com,with,commas", found.resultSummary());
      Assertions.assertEquals("tenant-a", found.tenantId());
      Assertions.assertEquals(maximal, store.findByIdempotencyKey("key-1").orElseThrow());

      // Null enum, instant and string components round-trip as null.
      Assertions.assertEquals(minimal, store.findByJobId("scan-2").orElseThrow());
      Assertions.assertTrue(store.findByJobId("missing").isEmpty());
      Assertions.assertThrows(IllegalArgumentException.class, () -> store.save(null));
      Assertions.assertEquals(2, store.countAll());
    }
  }

  @Test
  void saveReplacesExistingRecordExactlyInPlace() {
    Path dbFile = dir.resolve("scan-jobs.db");
    ScanJob original =
        new ScanJob(
            "scan-1",
            ScanKind.NUCLEI,
            "example.com",
            ScanJobState.QUEUED,
            AT,
            "admin",
            "key-1",
            null,
            "tenant-a");
    ScanJob tenantASecond = job("scan-2", "tenant-a", "key-2");
    ScanJob replacement =
        new ScanJob(
            "scan-1",
            ScanKind.NUCLEI,
            "example.com",
            ScanJobState.COMPLETED,
            AT.plusSeconds(5),
            "admin",
            "key-1",
            "nuclei:ok:example.com",
            "tenant-a");
    ScanJob replacementUnderTenantB =
        new ScanJob(
            "scan-1",
            ScanKind.NUCLEI,
            "example.com",
            ScanJobState.COMPLETED,
            AT.plusSeconds(5),
            "admin",
            "key-1",
            "nuclei:ok:example.com",
            "tenant-b");
    SqliteScanJobStore firstStore = new SqliteScanJobStore(dbFile);
    try {
      firstStore.save(original);
      firstStore.save(tenantASecond);

      // The transition save the service relies on: replacing under the same job id keeps the
      // record's insertion-order position.
      Assertions.assertEquals(replacement, firstStore.save(replacement));
      Assertions.assertEquals(replacement, firstStore.findByJobId("scan-1").orElseThrow());
      Assertions.assertEquals(
          List.of(replacement, tenantASecond), firstStore.findByTenant("tenant-a"));
      Assertions.assertEquals(List.of(replacement, tenantASecond), firstStore.findAll());
      Assertions.assertEquals(2, firstStore.countAll());

      // Job ids are globally keyed: a replacement carrying another tenant replaces the single
      // record under that job id and moves it out of the old tenant's listing.
      Assertions.assertEquals(replacementUnderTenantB, firstStore.save(replacementUnderTenantB));
      Assertions.assertEquals(List.of(tenantASecond), firstStore.findByTenant("tenant-a"));
      Assertions.assertEquals(
          List.of(replacementUnderTenantB), firstStore.findByTenant("tenant-b"));
      Assertions.assertEquals(2, firstStore.countAll());
    } finally {
      firstStore.close();
    }

    try (SqliteScanJobStore reopened = new SqliteScanJobStore(dbFile)) {
      Assertions.assertEquals(
          replacementUnderTenantB, reopened.findByJobId("scan-1").orElseThrow());
      Assertions.assertEquals(2, reopened.countAll());
    }
  }

  @Test
  void findByTenantKeepsInsertionOrderAndIsolatesTenants() {
    ScanJob tenantAFirst = job("scan-1", "tenant-a", "key-1");
    // Same idempotency key under another tenant, seeded directly into the store.
    ScanJob tenantBOnly = job("scan-2", "tenant-b", "key-1");
    ScanJob tenantASecond = job("scan-3", "tenant-a", "key-3");
    try (SqliteScanJobStore store = new SqliteScanJobStore(dir.resolve("scan-jobs.db"))) {
      store.save(tenantAFirst);
      store.save(tenantBOnly);
      store.save(tenantASecond);

      Assertions.assertEquals(List.of(tenantAFirst, tenantASecond), store.findByTenant("tenant-a"));
      Assertions.assertEquals(List.of(tenantBOnly), store.findByTenant("tenant-b"));
      Assertions.assertTrue(store.findByTenant("tenant-c").isEmpty());
      Assertions.assertEquals(List.of(tenantAFirst, tenantBOnly, tenantASecond), store.findAll());
      Assertions.assertEquals(3, store.countAll());

      // The idempotency lookup is global and returns the first-inserted match.
      Assertions.assertEquals(tenantAFirst, store.findByIdempotencyKey("key-1").orElseThrow());
      Assertions.assertEquals(tenantASecond, store.findByIdempotencyKey("key-3").orElseThrow());
      Assertions.assertTrue(store.findByIdempotencyKey("missing").isEmpty());

      // List results are defensive copies.
      List<ScanJob> copy = store.findByTenant("tenant-a");
      copy.clear();
      Assertions.assertEquals(2, store.findByTenant("tenant-a").size());
      List<ScanJob> allCopy = store.findAll();
      allCopy.clear();
      Assertions.assertEquals(3, store.countAll());
    }
  }

  @Test
  void nullAndBlankLookupsFailClosedAndSaveRejectsBlankJobId() {
    ScanJob stored = job("scan-1", "tenant-a", "key-1");
    try (SqliteScanJobStore store = new SqliteScanJobStore(dir.resolve("scan-jobs.db"))) {
      store.save(stored);

      Assertions.assertTrue(store.findByJobId(null).isEmpty());
      Assertions.assertTrue(store.findByJobId("").isEmpty());
      Assertions.assertTrue(store.findByJobId(" ").isEmpty());

      Assertions.assertTrue(store.findByIdempotencyKey(null).isEmpty());
      Assertions.assertTrue(store.findByIdempotencyKey("").isEmpty());
      Assertions.assertTrue(store.findByIdempotencyKey(" ").isEmpty());

      Assertions.assertTrue(store.findByTenant(null).isEmpty());
      Assertions.assertTrue(store.findByTenant("").isEmpty());
      Assertions.assertTrue(store.findByTenant(" ").isEmpty());
      Assertions.assertTrue(store.findByTenant("tenant-b").isEmpty());

      // The stored record is untouched, and a record without a job id cannot be saved.
      Assertions.assertEquals(stored, store.findByJobId("scan-1").orElseThrow());
      Assertions.assertThrows(
          IllegalArgumentException.class,
          () ->
              store.save(
                  new ScanJob(
                      null,
                      ScanKind.AMASS,
                      "example.com",
                      ScanJobState.QUEUED,
                      AT,
                      "admin",
                      "key-x",
                      null,
                      "tenant-a")));
      Assertions.assertThrows(
          IllegalArgumentException.class,
          () ->
              store.save(
                  new ScanJob(
                      " ",
                      ScanKind.AMASS,
                      "example.com",
                      ScanJobState.QUEUED,
                      AT,
                      "admin",
                      "key-x",
                      null,
                      "tenant-a")));
      Assertions.assertEquals(1, store.countAll());
    }
  }

  @Test
  void closeAndReopenPreservesScanJobs() {
    Path dbFile = dir.resolve("scan-jobs.db");
    ScanJob stored = maximalRecord();
    SqliteScanJobStore firstStore = new SqliteScanJobStore(dbFile);
    firstStore.save(stored);
    firstStore.close();
    firstStore.close();
    try (SqliteScanJobStore reopened = new SqliteScanJobStore(dbFile)) {
      Assertions.assertEquals(stored, reopened.findByJobId("scan-1").orElseThrow());
      Assertions.assertEquals(List.of(stored), reopened.findByTenant("tenant-a"));
      Assertions.assertEquals(1, reopened.countAll());
    }
  }

  @Test
  void scanJobsSurviveServiceRestartAndIdCounterContinues() {
    Path dbFile = dir.resolve("nested/scan-jobs.db");
    Path auditDbFile = dir.resolve("nested/scan-audit.db");
    SqliteScanJobStore firstStore = new SqliteScanJobStore(dbFile);
    SqliteAuditStore firstAuditStore = new SqliteAuditStore(auditDbFile, "scan");
    ScanJob polledFirst;
    ScanJob queuedSecond;
    List<AuditRecord> trailBeforeRestart;
    try {
      ExposureScanService firstService =
          new ExposureScanService(
              new AllowAllIdentityPort(), new FakeScanRunner(), firstStore, firstAuditStore);
      ScanJob first =
          firstService.submit(ScanKind.AMASS, "example.com", "tenant-a", "key-1", "admin", AT);
      Assertions.assertEquals("scan-1", first.jobId());
      queuedSecond =
          firstService.submit(ScanKind.NUCLEI, "other.example", "tenant-a", "key-2", "admin", AT);
      Assertions.assertEquals("scan-2", queuedSecond.jobId());
      polledFirst = firstService.poll("scan-1", "admin", AT.plusSeconds(1));
      Assertions.assertEquals(ScanJobState.COMPLETED, polledFirst.state());
      Assertions.assertEquals("amass:ok:example.com", polledFirst.resultSummary());
      trailBeforeRestart = firstService.auditTrail();
    } finally {
      firstStore.close();
      firstAuditStore.close();
    }

    SqliteScanJobStore secondStore = new SqliteScanJobStore(dbFile);
    SqliteAuditStore secondAuditStore = new SqliteAuditStore(auditDbFile, "scan");
    ScanJob polledSecond;
    ScanJob third;
    List<AuditRecord> trailAfterSecondPhase;
    try {
      ExposureScanService secondService =
          new ExposureScanService(
              new AllowAllIdentityPort(), new FakeScanRunner(), secondStore, secondAuditStore);

      // Both jobs come back from the durable store, state and result intact, and the audit trail
      // survived the restart intact.
      Assertions.assertEquals(polledFirst, secondService.get("scan-1"));
      Assertions.assertEquals(queuedSecond, secondService.get("scan-2"));
      Assertions.assertEquals(List.of(polledFirst, queuedSecond), secondService.jobs());
      Assertions.assertEquals(trailBeforeRestart, secondService.auditTrail());

      // Idempotent resubmission still dedupes against the persisted job...
      ScanJob deduped =
          secondService.submit(
              ScanKind.AMASS, "example.com", "tenant-a", "key-1", "admin", AT.plusSeconds(2));
      Assertions.assertEquals(polledFirst, deduped);
      Assertions.assertEquals(2, secondService.jobs().size());

      // ...and the same key under a different tenant is still a conflict, not its job returned.
      IllegalArgumentException conflict =
          Assertions.assertThrows(
              IllegalArgumentException.class,
              () ->
                  secondService.submit(
                      ScanKind.AMASS, "example.com", "tenant-b", "key-1", "admin", AT));
      Assertions.assertEquals("idempotency key conflict", conflict.getMessage());

      // The lifecycle continues after the restart.
      polledSecond = secondService.poll("scan-2", "admin", AT.plusSeconds(3));
      Assertions.assertEquals(ScanJobState.COMPLETED, polledSecond.state());
      Assertions.assertEquals("nuclei:ok:other.example", polledSecond.resultSummary());

      // The sequence counter was seeded from the stored count: the next generated id is unique.
      third =
          secondService.submit(
              ScanKind.NAABU, "third.example", "tenant-a", "key-3", "admin", AT.plusSeconds(4));
      Assertions.assertEquals("scan-3", third.jobId());
      Assertions.assertEquals(
          List.of("scan-1", "scan-2", "scan-3"),
          secondService.jobs().stream().map(ScanJob::jobId).toList());
      trailAfterSecondPhase = secondService.auditTrail();
    } finally {
      secondStore.close();
      secondAuditStore.close();
    }

    try (SqliteScanJobStore reopened = new SqliteScanJobStore(dbFile);
        SqliteAuditStore reopenedAuditStore = new SqliteAuditStore(auditDbFile, "scan")) {
      ExposureScanService thirdService =
          new ExposureScanService(
              new AllowAllIdentityPort(), new FakeScanRunner(), reopened, reopenedAuditStore);

      // The post-restart completion and creation both persisted, trail included.
      Assertions.assertEquals(trailAfterSecondPhase, thirdService.auditTrail());
      Assertions.assertEquals(polledSecond, thirdService.get("scan-2"));
      Assertions.assertEquals(third, thirdService.get("scan-3"));
      Assertions.assertEquals(ScanJobState.QUEUED, thirdService.get("scan-3").state());
      Assertions.assertNull(thirdService.get("scan-3").resultSummary());
    }
  }

  @Test
  void constructorRejectsNullDbFileAndNullServiceDependencies() {
    Assertions.assertThrows(IllegalArgumentException.class, () -> new SqliteScanJobStore(null));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new ExposureScanService(
                null, new FakeScanRunner(), new InMemoryScanJobStore(), new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new ExposureScanService(
                new AllowAllIdentityPort(),
                null,
                new InMemoryScanJobStore(),
                new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new ExposureScanService(
                new AllowAllIdentityPort(), new FakeScanRunner(), null, new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new ExposureScanService(
                new AllowAllIdentityPort(),
                new FakeScanRunner(),
                new InMemoryScanJobStore(),
                null));
  }

  private static ScanJob maximalRecord() {
    return new ScanJob(
        "scan-1",
        ScanKind.AMASS,
        "example.com",
        ScanJobState.COMPLETED,
        Instant.parse("2026-12-15T00:00:00.123456789Z"),
        "admin",
        "key-1",
        "amass:ok:example.com,with,commas",
        "tenant-a");
  }

  private static ScanJob job(String jobId, String tenantId, String idempotencyKey) {
    return new ScanJob(
        jobId,
        ScanKind.NUCLEI,
        "target-" + jobId,
        ScanJobState.QUEUED,
        AT,
        "admin",
        idempotencyKey,
        null,
        tenantId);
  }
}
