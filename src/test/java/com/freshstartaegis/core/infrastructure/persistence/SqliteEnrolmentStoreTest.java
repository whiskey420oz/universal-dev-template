package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.AllowAllIdentityPort;
import com.freshstartaegis.core.application.EnrolmentService;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.EnrolmentRecord;
import com.freshstartaegis.core.domain.EnrolmentState;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryAuditStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryEnrolmentStore;
import java.nio.file.Path;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

/**
 * SQLite enrolment store: field round-trip keyed by endpoint id alone, upsert-in-place (the
 * heartbeat save), insertion-ordered tenant/all listings, fail-closed null/blank lookups,
 * close/reopen persistence, idempotent discovery across a service restart, and lifecycle plus
 * heartbeat state and the audit trail surviving a service restart.
 */
class SqliteEnrolmentStoreTest {

  @TempDir Path dir;

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");

  @Test
  void saveAndFindByEndpointIdRoundTripAllFields() {
    EnrolmentRecord maximal = maximalRecord();
    EnrolmentRecord minimal = new EnrolmentRecord("ep-2", null, null, null, null, null);
    try (SqliteEnrolmentStore store = new SqliteEnrolmentStore(dir.resolve("enrolments.db"))) {
      Assertions.assertEquals(maximal, store.save(maximal));
      Assertions.assertEquals(minimal, store.save(minimal));

      EnrolmentRecord found = store.findByEndpointId("ep-1").orElseThrow();
      Assertions.assertEquals(maximal, found);
      Assertions.assertEquals("ep-1", found.endpointId());
      Assertions.assertEquals("agent-1", found.agentName());
      Assertions.assertEquals(EnrolmentState.ACTIVE, found.state());
      Assertions.assertEquals(Instant.parse("2026-12-15T00:00:00.123456789Z"), found.lastSeenAt());
      Assertions.assertEquals("vault/agent-1", found.credentialRef());
      Assertions.assertEquals("tenant-a", found.tenantId());

      // Null agent/state/instant/credential/tenant round-trip as nulls.
      Assertions.assertEquals(minimal, store.findByEndpointId("ep-2").orElseThrow());
      Assertions.assertTrue(store.findByEndpointId("missing").isEmpty());
      Assertions.assertThrows(IllegalArgumentException.class, () -> store.save(null));
    }
  }

  @Test
  void saveReplacesExistingRecordInPlace() {
    EnrolmentRecord degraded =
        new EnrolmentRecord(
            "ep-1", "agent-1", EnrolmentState.DEGRADED, AT, "vault/agent-1", "tenant-a");
    EnrolmentRecord otherTenant =
        new EnrolmentRecord(
            "ep-2", "agent-2", EnrolmentState.DISCOVERED, null, "vault/agent-2", "tenant-b");
    try (SqliteEnrolmentStore store = new SqliteEnrolmentStore(dir.resolve("enrolments.db"))) {
      store.save(degraded);
      store.save(otherTenant);

      // The heartbeat the service relies on: saving the updated copy under the same endpoint id
      // replaces the record in place, keeping its insertion-order position.
      EnrolmentRecord recovered =
          degraded.withState(EnrolmentState.ACTIVE).withLastSeen(AT.plusSeconds(20));
      Assertions.assertEquals(recovered, store.save(recovered));
      Assertions.assertEquals(recovered, store.findByEndpointId("ep-1").orElseThrow());
      Assertions.assertEquals(List.of(recovered, otherTenant), store.findAll());
      Assertions.assertEquals(List.of(recovered), store.findByTenant("tenant-a"));
    }
  }

  @Test
  void findByTenantAndFindAllKeepInsertionOrderAcrossTenants() {
    EnrolmentRecord tenantAFirst = enrolment("ep-1", "tenant-a");
    EnrolmentRecord tenantBOnly = enrolment("ep-2", "tenant-b");
    EnrolmentRecord tenantASecond = enrolment("ep-3", "tenant-a");
    try (SqliteEnrolmentStore store = new SqliteEnrolmentStore(dir.resolve("enrolments.db"))) {
      store.save(tenantAFirst);
      store.save(tenantBOnly);
      store.save(tenantASecond);

      Assertions.assertEquals(List.of(tenantAFirst, tenantBOnly, tenantASecond), store.findAll());
      Assertions.assertEquals(List.of(tenantAFirst, tenantASecond), store.findByTenant("tenant-a"));
      Assertions.assertEquals(List.of(tenantBOnly), store.findByTenant("tenant-b"));
      Assertions.assertTrue(store.findByTenant("tenant-c").isEmpty());

      // List results are defensive copies.
      List<EnrolmentRecord> copy = store.findByTenant("tenant-a");
      copy.clear();
      Assertions.assertEquals(2, store.findByTenant("tenant-a").size());
    }
  }

  @Test
  void nullAndBlankLookupsFailClosedAndSaveRejectsBlankEndpointId() {
    EnrolmentRecord stored = enrolment("ep-1", "tenant-a");
    try (SqliteEnrolmentStore store = new SqliteEnrolmentStore(dir.resolve("enrolments.db"))) {
      store.save(stored);

      Assertions.assertTrue(store.findByEndpointId(null).isEmpty());
      Assertions.assertTrue(store.findByEndpointId("").isEmpty());
      Assertions.assertTrue(store.findByEndpointId(" ").isEmpty());

      Assertions.assertTrue(store.findByTenant(null).isEmpty());
      Assertions.assertTrue(store.findByTenant("").isEmpty());
      Assertions.assertTrue(store.findByTenant(" ").isEmpty());
      Assertions.assertTrue(store.findByTenant("tenant-b").isEmpty());

      // The stored record is untouched, and a record without an endpoint id cannot be saved.
      Assertions.assertEquals(stored, store.findByEndpointId("ep-1").orElseThrow());
      Assertions.assertThrows(
          IllegalArgumentException.class,
          () ->
              store.save(
                  new EnrolmentRecord(
                      null, "agent-1", EnrolmentState.DISCOVERED, null, null, "tenant-a")));
      Assertions.assertThrows(
          IllegalArgumentException.class,
          () ->
              store.save(
                  new EnrolmentRecord(
                      " ", "agent-1", EnrolmentState.DISCOVERED, null, null, "tenant-a")));
    }
  }

  @Test
  void closeAndReopenPreservesEnrolments() {
    Path dbFile = dir.resolve("enrolments.db");
    EnrolmentRecord stored = maximalRecord();
    SqliteEnrolmentStore firstStore = new SqliteEnrolmentStore(dbFile);
    firstStore.save(stored);
    firstStore.close();
    firstStore.close();
    try (SqliteEnrolmentStore reopened = new SqliteEnrolmentStore(dbFile)) {
      Assertions.assertEquals(stored, reopened.findByEndpointId("ep-1").orElseThrow());
      Assertions.assertEquals(List.of(stored), reopened.findAll());
    }
  }

  @Test
  void idempotentDiscoverySurvivesServiceRestart() {
    Path dbFile = dir.resolve("nested/enrolments.db");
    Path auditDbFile = dir.resolve("nested/enrolment-audit.db");
    SqliteEnrolmentStore firstStore = new SqliteEnrolmentStore(dbFile);
    SqliteAuditStore firstAuditStore = new SqliteAuditStore(auditDbFile, "enrolment");
    EnrolmentRecord discovered;
    List<AuditRecord> trailBeforeRestart;
    try {
      EnrolmentService firstService =
          new EnrolmentService(new AllowAllIdentityPort(), firstStore, firstAuditStore);
      discovered =
          firstService.discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", AT);
      trailBeforeRestart = firstService.auditTrail();
    } finally {
      firstStore.close();
      firstAuditStore.close();
    }

    try (SqliteEnrolmentStore reopened = new SqliteEnrolmentStore(dbFile);
        SqliteAuditStore reopenedAuditStore = new SqliteAuditStore(auditDbFile, "enrolment")) {
      EnrolmentService secondService =
          new EnrolmentService(new AllowAllIdentityPort(), reopened, reopenedAuditStore);

      // The record and the audit trail both come back from the durable stores.
      Assertions.assertEquals(discovered, secondService.get("ep-1", "tenant-a"));
      Assertions.assertEquals(trailBeforeRestart, secondService.auditTrail());

      // Re-discovery is idempotent across the restart: the stored record is returned unchanged
      // (no overwrite, no second DISCOVER audit), even with different agent/credential details.
      EnrolmentRecord again =
          secondService.discover(
              "ep-1", "agent-other", "vault/other", "tenant-a", "admin", AT.plusSeconds(1));
      Assertions.assertEquals(discovered, again);
      Assertions.assertEquals("agent-1", again.agentName());
      Assertions.assertEquals("vault/agent-1", again.credentialRef());
      Assertions.assertEquals(1, secondService.endpoints().size());
      // Still exactly the original DISCOVER record: re-discovery wrote no second audit.
      Assertions.assertEquals(trailBeforeRestart, secondService.auditTrail());

      // Endpoint ids are globally keyed as-is: re-discovery under another tenant still returns
      // the tenant-a record unchanged, and tenant-scoped lookups fail closed for tenant-b.
      EnrolmentRecord crossTenant =
          secondService.discover(
              "ep-1", "agent-other", "vault/other", "tenant-b", "admin", AT.plusSeconds(2));
      Assertions.assertEquals(discovered, crossTenant);
      Assertions.assertEquals("tenant-a", crossTenant.tenantId());
      Assertions.assertEquals(1, secondService.endpoints("tenant-a").size());
      Assertions.assertTrue(secondService.endpoints("tenant-b").isEmpty());
      Assertions.assertTrue(secondService.endpoints(null).isEmpty());
      Assertions.assertTrue(secondService.endpoints(" ").isEmpty());
      IllegalArgumentException mismatch =
          Assertions.assertThrows(
              IllegalArgumentException.class, () -> secondService.get("ep-1", "tenant-b"));
      IllegalArgumentException unknown =
          Assertions.assertThrows(
              IllegalArgumentException.class, () -> secondService.get("missing", "tenant-a"));
      Assertions.assertEquals(
          unknown.getMessage().replace("missing", "ep-1"), mismatch.getMessage());
    }
  }

  @Test
  void lifecycleTransitionAndHeartbeatSurviveServiceRestart() {
    Path dbFile = dir.resolve("enrolments.db");
    Path auditDbFile = dir.resolve("enrolment-audit.db");
    SqliteEnrolmentStore firstStore = new SqliteEnrolmentStore(dbFile);
    SqliteAuditStore firstAuditStore = new SqliteAuditStore(auditDbFile, "enrolment");
    List<AuditRecord> trailBeforeRestart;
    try {
      EnrolmentService firstService =
          new EnrolmentService(new AllowAllIdentityPort(), firstStore, firstAuditStore);
      activeEndpoint(firstService, "ep-1", AT);
      firstService.degrade("ep-1", "admin", AT.plusSeconds(10));
      trailBeforeRestart = firstService.auditTrail();
    } finally {
      firstStore.close();
      firstAuditStore.close();
    }

    SqliteEnrolmentStore secondStore = new SqliteEnrolmentStore(dbFile);
    SqliteAuditStore secondAuditStore = new SqliteAuditStore(auditDbFile, "enrolment");
    List<AuditRecord> trailAfterHeartbeat;
    try {
      EnrolmentService secondService =
          new EnrolmentService(new AllowAllIdentityPort(), secondStore, secondAuditStore);

      // The DEGRADED transition persisted (with the lastSeenAt markActive recorded), and so did
      // the audit trail.
      EnrolmentRecord degraded = secondService.get("ep-1", "tenant-a");
      Assertions.assertEquals(EnrolmentState.DEGRADED, degraded.state());
      Assertions.assertEquals(AT.plusSeconds(5), degraded.lastSeenAt());
      Assertions.assertEquals(trailBeforeRestart, secondService.auditTrail());

      // The lifecycle continues after the restart: heartbeat recovers DEGRADED to ACTIVE.
      EnrolmentRecord recovered = secondService.heartbeat("ep-1", "admin", AT.plusSeconds(20));
      Assertions.assertEquals(EnrolmentState.ACTIVE, recovered.state());
      Assertions.assertEquals(AT.plusSeconds(20), recovered.lastSeenAt());
      trailAfterHeartbeat = secondService.auditTrail();
    } finally {
      secondStore.close();
      secondAuditStore.close();
    }

    try (SqliteEnrolmentStore reopened = new SqliteEnrolmentStore(dbFile);
        SqliteAuditStore reopenedAuditStore = new SqliteAuditStore(auditDbFile, "enrolment")) {
      EnrolmentService thirdService =
          new EnrolmentService(new AllowAllIdentityPort(), reopened, reopenedAuditStore);

      // The heartbeat also persisted, with its HEARTBEAT audit appended to the same trail.
      Assertions.assertEquals(trailAfterHeartbeat, thirdService.auditTrail());
      EnrolmentRecord persisted = thirdService.get("ep-1");
      Assertions.assertEquals(EnrolmentState.ACTIVE, persisted.state());
      Assertions.assertEquals(AT.plusSeconds(20), persisted.lastSeenAt());
      Assertions.assertEquals("agent-1", persisted.agentName());
      Assertions.assertEquals("vault/agent-1", persisted.credentialRef());
      Assertions.assertEquals("tenant-a", persisted.tenantId());
    }
  }

  @Test
  void constructorRejectsNullDbFileAndNullServiceDependencies() {
    Assertions.assertThrows(IllegalArgumentException.class, () -> new SqliteEnrolmentStore(null));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new EnrolmentService(null, new InMemoryEnrolmentStore(), new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new EnrolmentService(new AllowAllIdentityPort(), null, new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new EnrolmentService(new AllowAllIdentityPort(), new InMemoryEnrolmentStore(), null));
  }

  private static EnrolmentRecord maximalRecord() {
    return new EnrolmentRecord(
        "ep-1",
        "agent-1",
        EnrolmentState.ACTIVE,
        Instant.parse("2026-12-15T00:00:00.123456789Z"),
        "vault/agent-1",
        "tenant-a");
  }

  private static EnrolmentRecord enrolment(String endpointId, String tenantId) {
    return new EnrolmentRecord(
        endpointId, "agent-1", EnrolmentState.DISCOVERED, null, "vault/agent-1", tenantId);
  }

  private static EnrolmentRecord activeEndpoint(
      EnrolmentService service, String endpointId, Instant at) {
    service.discover(endpointId, "agent-1", "vault/agent-1", "tenant-a", "admin", at);
    service.beginEnrolment(endpointId, "admin", at.plusSeconds(1));
    service.startEnrolment(endpointId, "admin", at.plusSeconds(2));
    service.markAuthenticated(endpointId, "admin", at.plusSeconds(3));
    service.markConfigured(endpointId, "admin", at.plusSeconds(4));
    return service.markActive(endpointId, "admin", at.plusSeconds(5));
  }
}
