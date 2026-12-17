package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.AllowAllIdentityPort;
import com.freshstartaegis.core.application.IncidentService;
import com.freshstartaegis.core.application.ReportService;
import com.freshstartaegis.core.application.TenantService;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.AuditStore;
import com.freshstartaegis.core.domain.ReportKind;
import com.freshstartaegis.core.domain.TenantReport;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryAuditStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryEventRepository;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryIncidentStore;
import java.lang.reflect.Method;
import java.nio.file.Path;
import java.time.Instant;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

/**
 * SQLite audit store: lossless round-trip of every {@link AuditRecord} component (including a null
 * tenant id, kept distinct from a blank one), insertion order, the append-only contract (no mutator
 * methods on the port), close/reopen persistence, namespace isolation of two trails sharing one
 * database file, a {@link TenantService} restart keeping its trail intact, and {@link
 * ReportService} report ids continuing (not restarting at {@code report-1}) across a restart seeded
 * from the audit count.
 */
class SqliteAuditStoreTest {

  @TempDir Path dir;

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");

  @Test
  void appendAndFindAllRoundTripAllFieldsIncludingNullTenantId() {
    AuditRecord maximal =
        new AuditRecord(
            "admin",
            "TENANT_CREATED",
            "tenant-a",
            Instant.parse("2026-12-15T00:00:00.123456789Z"),
            "detail,with,commas",
            "tenant-a");
    AuditRecord nullTenant =
        new AuditRecord(
            "intruder", "AUTH_DENIED", "tenant-x", AT.plusSeconds(1), "CREATE_TENANT", null);
    AuditRecord blankTenant =
        new AuditRecord("intruder", "AUTH_DENIED", "tenant", AT.plusSeconds(2), null, "");
    AuditRecord nulls = new AuditRecord(null, null, null, null, null, null);
    try (SqliteAuditStore store = new SqliteAuditStore(dir.resolve("audit.db"), "tenant")) {
      Assertions.assertTrue(store.findAll().isEmpty());
      Assertions.assertEquals(0, store.count());
      store.append(maximal);
      store.append(nullTenant);
      store.append(blankTenant);
      store.append(nulls);

      List<AuditRecord> found = store.findAll();
      Assertions.assertEquals(List.of(maximal, nullTenant, blankTenant, nulls), found);
      Assertions.assertEquals(4, store.count());

      AuditRecord foundMaximal = found.get(0);
      Assertions.assertEquals("admin", foundMaximal.actor());
      Assertions.assertEquals("TENANT_CREATED", foundMaximal.action());
      Assertions.assertEquals("tenant-a", foundMaximal.targetId());
      Assertions.assertEquals(Instant.parse("2026-12-15T00:00:00.123456789Z"), foundMaximal.at());
      Assertions.assertEquals("detail,with,commas", foundMaximal.detail());
      Assertions.assertEquals("tenant-a", foundMaximal.tenantId());
      // Null tenant round-trips as null and stays distinct from a blank tenant.
      Assertions.assertNull(found.get(1).tenantId());
      Assertions.assertEquals("", found.get(2).tenantId());
      Assertions.assertNull(found.get(2).detail());
      Assertions.assertNull(found.get(3).at());

      // List results are defensive copies.
      List<AuditRecord> copy = store.findAll();
      copy.clear();
      Assertions.assertEquals(4, store.findAll().size());

      Assertions.assertThrows(IllegalArgumentException.class, () -> store.append(null));
      Assertions.assertEquals(4, store.count());
    }
  }

  @Test
  void findAllPreservesAppendOrder() {
    try (SqliteAuditStore store = new SqliteAuditStore(dir.resolve("audit.db"), "incident")) {
      List<AuditRecord> appended = new ArrayList<>();
      for (int i = 1; i <= 5; i++) {
        AuditRecord record =
            new AuditRecord(
                "analyst", "ACTION_" + i, "inc-" + i, AT.plusSeconds(i), null, "tenant-a");
        appended.add(record);
        store.append(record);
      }
      Assertions.assertEquals(appended, store.findAll());
    }
  }

  @Test
  void auditPortIsAppendOnlyWithNoMutatorMethods() {
    Set<String> methodNames = new HashSet<>();
    for (Method method : AuditStore.class.getDeclaredMethods()) {
      methodNames.add(method.getName());
      Assertions.assertFalse(
          Set.of("save", "update", "delete", "remove", "clear", "set", "put", "insert")
              .contains(method.getName()),
          method.getName());
    }
    Assertions.assertEquals(Set.of("append", "findAll", "count"), methodNames);
  }

  @Test
  void closeAndReopenPreservesAuditTrail() {
    Path dbFile = dir.resolve("nested/audit.db");
    AuditRecord first =
        new AuditRecord("admin", "TENANT_CREATED", "tenant-a", AT, null, "tenant-a");
    AuditRecord second =
        new AuditRecord(
            "admin", "TENANT_SUSPENDED", "tenant-a", AT.plusSeconds(1), null, "tenant-a");
    SqliteAuditStore firstStore = new SqliteAuditStore(dbFile, "tenant");
    firstStore.append(first);
    firstStore.append(second);
    firstStore.close();
    firstStore.close();
    try (SqliteAuditStore reopened = new SqliteAuditStore(dbFile, "tenant")) {
      Assertions.assertEquals(List.of(first, second), reopened.findAll());
      Assertions.assertEquals(2, reopened.count());
    }
  }

  @Test
  void singleArgumentConstructorUsesDedicatedDefaultNamespace() {
    Path dbFile = dir.resolve("audit.db");
    AuditRecord record =
        new AuditRecord("admin", "TENANT_CREATED", "tenant-a", AT, null, "tenant-a");
    SqliteAuditStore firstStore = new SqliteAuditStore(dbFile);
    firstStore.append(record);
    firstStore.close();
    try (SqliteAuditStore reopened = new SqliteAuditStore(dbFile)) {
      Assertions.assertEquals(List.of(record), reopened.findAll());
    }
  }

  @Test
  void namespacesInOneFileKeepTrailsDisjoint() {
    Path dbFile = dir.resolve("shared-audit.db");
    AuditRecord tenantRecord =
        new AuditRecord("admin", "TENANT_CREATED", "tenant-a", AT, null, "tenant-a");
    AuditRecord policyRecord =
        new AuditRecord("analyst", "PROPOSE", "policy-1", AT, null, "tenant-a");
    AuditRecord pullRecord =
        new AuditRecord("admin", "POLICY_PULLED", "policy-1", AT, "policy-1", "tenant-a");
    try (SqliteAuditStore tenantStore = new SqliteAuditStore(dbFile, "tenant");
        SqliteAuditStore policyStore = new SqliteAuditStore(dbFile, "policy");
        SqliteAuditStore pullStore = new SqliteAuditStore(dbFile, "policy-pull")) {
      tenantStore.append(tenantRecord);
      policyStore.append(policyRecord);
      pullStore.append(pullRecord);
      tenantStore.append(
          new AuditRecord(
              "admin", "TENANT_SUSPENDED", "tenant-a", AT.plusSeconds(1), null, "tenant-a"));

      Assertions.assertEquals(2, tenantStore.count());
      Assertions.assertEquals(List.of(policyRecord), policyStore.findAll());
      // The hyphenated namespace sanitizes deterministically (audit_policy_pull) and reopens.
      Assertions.assertEquals(List.of(pullRecord), pullStore.findAll());
      Assertions.assertFalse(tenantStore.findAll().contains(policyRecord));
    }
    try (SqliteAuditStore reopenedTenant = new SqliteAuditStore(dbFile, "tenant");
        SqliteAuditStore reopenedPolicy = new SqliteAuditStore(dbFile, "policy")) {
      Assertions.assertEquals(2, reopenedTenant.count());
      Assertions.assertEquals(List.of(policyRecord), reopenedPolicy.findAll());
    }
  }

  @Test
  void tenantServiceAuditTrailSurvivesRestart() {
    Path tenantDbFile = dir.resolve("nested/tenants.db");
    Path auditDbFile = dir.resolve("nested/tenant-audit.db");
    SqliteTenantStore firstStore = new SqliteTenantStore(tenantDbFile);
    SqliteAuditStore firstAuditStore = new SqliteAuditStore(auditDbFile, "tenant");
    List<AuditRecord> trailBeforeRestart;
    try {
      TenantService firstService =
          new TenantService(new AllowAllIdentityPort(), firstStore, firstAuditStore);
      firstService.createTenant("tenant-a", "Tenant A", "admin", AT);
      firstService.bindAppliance("tenant-a", "ap-1", "vault/ap-1", "admin", AT.plusSeconds(1));
      trailBeforeRestart = firstService.auditTrail();
    } finally {
      firstStore.close();
      firstAuditStore.close();
    }

    try (SqliteTenantStore reopened = new SqliteTenantStore(tenantDbFile);
        SqliteAuditStore reopenedAuditStore = new SqliteAuditStore(auditDbFile, "tenant")) {
      TenantService secondService =
          new TenantService(new AllowAllIdentityPort(), reopened, reopenedAuditStore);
      Assertions.assertEquals(trailBeforeRestart, secondService.auditTrail());
      Assertions.assertEquals(
          List.of("TENANT_CREATED", "APPLIANCE_BOUND"),
          secondService.auditTrail().stream().map(AuditRecord::action).toList());
    }
  }

  @Test
  void reportIdsDoNotRestartAtReportOneAfterRestart() {
    Path auditDbFile = dir.resolve("nested/report-audit.db");
    InMemoryEventRepository repository = new InMemoryEventRepository();
    IncidentService incidents =
        new IncidentService(
            new AllowAllIdentityPort(), new InMemoryIncidentStore(), new InMemoryAuditStore());
    TenantReport firstReport;
    SqliteAuditStore firstAuditStore = new SqliteAuditStore(auditDbFile, "report");
    try {
      ReportService firstReports =
          new ReportService(new AllowAllIdentityPort(), repository, incidents, firstAuditStore);
      firstReport = firstReports.generate(ReportKind.POSTURE, "tenant-a", "analyst", AT);
      Assertions.assertEquals("report-1", firstReport.reportId());
    } finally {
      firstAuditStore.close();
    }

    try (SqliteAuditStore reopenedAuditStore = new SqliteAuditStore(auditDbFile, "report")) {
      ReportService secondReports =
          new ReportService(new AllowAllIdentityPort(), repository, incidents, reopenedAuditStore);
      // The trail itself survived, and the id sequence was seeded from its count.
      Assertions.assertEquals(1, secondReports.auditTrail().size());
      TenantReport secondReport =
          secondReports.generate(ReportKind.POSTURE, "tenant-a", "analyst", AT.plusSeconds(1));
      Assertions.assertEquals("report-2", secondReport.reportId());
      Assertions.assertNotEquals(firstReport.reportId(), secondReport.reportId());
      Assertions.assertEquals(
          List.of("report-1", "report-2"),
          secondReports.auditTrail().stream().map(AuditRecord::targetId).toList());
    }
  }

  @Test
  void constructorRejectsNullDbFileAndInvalidNamespaces() {
    Assertions.assertThrows(IllegalArgumentException.class, () -> new SqliteAuditStore(null));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> new SqliteAuditStore(null, "tenant"));
    Path dbFile = dir.resolve("audit.db");
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> new SqliteAuditStore(dbFile, null));
    Assertions.assertThrows(IllegalArgumentException.class, () -> new SqliteAuditStore(dbFile, ""));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> new SqliteAuditStore(dbFile, " "));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> new SqliteAuditStore(dbFile, "1tenant"));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> new SqliteAuditStore(dbFile, "ten ant"));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> new SqliteAuditStore(dbFile, "tenant.db"));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new SqliteAuditStore(dbFile, "tenant\"; DROP TABLE audit_tenant; --"));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> new SqliteAuditStore(dbFile, "a".repeat(65)));
  }
}
