package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.AllowAllIdentityPort;
import com.freshstartaegis.core.application.IncidentService;
import com.freshstartaegis.core.application.PromotionService;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.CorrelationGroup;
import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.IncidentRecord;
import com.freshstartaegis.core.domain.IncidentState;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.PromotionResult;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryAuditStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryIncidentStore;
import java.nio.file.Path;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

/**
 * SQLite incident store: field round-trip keyed by incident id alone (constituent and reason lists
 * preserved losslessly, in order, including ids containing commas and empty lists), upsert
 * replacing constituents/reasons exactly with no stale rows, tenant isolation, fail-closed
 * null/blank lookups, close/reopen persistence, and incident state plus the generated-id sequence
 * and the audit trail surviving a service restart.
 */
class SqliteIncidentStoreTest {

  @TempDir Path dir;

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");

  @Test
  void saveAndFindByIncidentIdRoundTripAllFields() {
    IncidentRecord maximal = maximalRecord();
    IncidentRecord minimal =
        new IncidentRecord("inc-2", null, null, null, null, null, null, null, null);
    try (SqliteIncidentStore store = new SqliteIncidentStore(dir.resolve("incidents.db"))) {
      Assertions.assertEquals(maximal, store.save(maximal));
      Assertions.assertEquals(minimal, store.save(minimal));

      IncidentRecord found = store.findByIncidentId("inc-1").orElseThrow();
      Assertions.assertEquals(maximal, found);
      Assertions.assertEquals("inc-1", found.incidentId());
      Assertions.assertEquals("tenant-a", found.tenantId());
      Assertions.assertEquals("flow-1", found.groupKey());
      // Ordered, duplicated and comma-bearing constituent ids survive verbatim (child table).
      Assertions.assertEquals(
          List.of("evt,with,commas", "evt-2", "evt,with,commas"), found.constituentEventIds());
      Assertions.assertEquals(List.of("CORROBORATED_PREVENTED", "SECOND_REASON"), found.reasons());
      Assertions.assertEquals(IncidentState.UNDER_INVESTIGATION, found.state());
      Assertions.assertEquals("analyst", found.assignee());
      Assertions.assertEquals(Instant.parse("2026-12-15T00:00:00.123456789Z"), found.createdAt());
      Assertions.assertEquals(Instant.parse("2026-12-15T00:00:01.987654321Z"), found.updatedAt());

      // Null scalar fields and null lists round-trip (lists as empty).
      Assertions.assertEquals(minimal, store.findByIncidentId("inc-2").orElseThrow());
      IncidentRecord foundMinimal = store.findByIncidentId("inc-2").orElseThrow();
      Assertions.assertTrue(foundMinimal.constituentEventIds().isEmpty());
      Assertions.assertTrue(foundMinimal.reasons().isEmpty());
      Assertions.assertTrue(store.findByIncidentId("missing").isEmpty());
      Assertions.assertThrows(IllegalArgumentException.class, () -> store.save(null));
      Assertions.assertEquals(2, store.countAll());
    }
  }

  @Test
  void saveReplacesExistingRecordAndConstituentsExactly() {
    Path dbFile = dir.resolve("incidents.db");
    IncidentRecord original =
        new IncidentRecord(
            "inc-1",
            "tenant-a",
            "flow-1",
            List.of("evt-1", "evt-2", "evt-3"),
            List.of("R1", "R2"),
            IncidentState.CANDIDATE,
            null,
            AT,
            AT);
    IncidentRecord tenantASecond = incident("inc-3", "tenant-a", List.of("evt-a3"));
    IncidentRecord replacement =
        new IncidentRecord(
            "inc-1",
            "tenant-a",
            "flow-1",
            List.of("evt-9"),
            List.of("R9"),
            IncidentState.TRIAGED,
            null,
            AT,
            AT.plusSeconds(5));
    SqliteIncidentStore firstStore = new SqliteIncidentStore(dbFile);
    try {
      firstStore.save(original);
      firstStore.save(tenantASecond);

      // The transition save the service relies on: replacing under the same incident id keeps
      // the record's insertion-order position.
      Assertions.assertEquals(replacement, firstStore.save(replacement));
      Assertions.assertEquals(replacement, firstStore.findByIncidentId("inc-1").orElseThrow());
      Assertions.assertEquals(
          List.of(replacement, tenantASecond), firstStore.findByTenant("tenant-a"));
      Assertions.assertEquals(2, firstStore.countAll());
    } finally {
      firstStore.close();
    }

    try (SqliteIncidentStore reopened = new SqliteIncidentStore(dbFile)) {
      // No stale constituent or reason rows from the replaced record survive the reopen.
      IncidentRecord found = reopened.findByIncidentId("inc-1").orElseThrow();
      Assertions.assertEquals(replacement, found);
      Assertions.assertEquals(List.of("evt-9"), found.constituentEventIds());
      Assertions.assertEquals(List.of("R9"), found.reasons());
      Assertions.assertEquals(2, reopened.countAll());
    }
  }

  @Test
  void findByTenantKeepsInsertionOrderAndIsolatesTenants() {
    IncidentRecord tenantAFirst = incident("inc-1", "tenant-a", List.of("evt-1"));
    IncidentRecord tenantBOnly = incident("inc-2", "tenant-b", List.of("evt-2"));
    IncidentRecord tenantASecond = incident("inc-3", "tenant-a", List.of("evt-3"));
    try (SqliteIncidentStore store = new SqliteIncidentStore(dir.resolve("incidents.db"))) {
      store.save(tenantAFirst);
      store.save(tenantBOnly);
      store.save(tenantASecond);

      Assertions.assertEquals(List.of(tenantAFirst, tenantASecond), store.findByTenant("tenant-a"));
      Assertions.assertEquals(List.of(tenantBOnly), store.findByTenant("tenant-b"));
      Assertions.assertTrue(store.findByTenant("tenant-c").isEmpty());
      Assertions.assertEquals(3, store.countAll());

      // List results are defensive copies.
      List<IncidentRecord> copy = store.findByTenant("tenant-a");
      copy.clear();
      Assertions.assertEquals(2, store.findByTenant("tenant-a").size());
    }
  }

  @Test
  void nullAndBlankLookupsFailClosedAndSaveRejectsBlankIncidentId() {
    IncidentRecord stored = incident("inc-1", "tenant-a", List.of("evt-1"));
    try (SqliteIncidentStore store = new SqliteIncidentStore(dir.resolve("incidents.db"))) {
      store.save(stored);

      Assertions.assertTrue(store.findByIncidentId(null).isEmpty());
      Assertions.assertTrue(store.findByIncidentId("").isEmpty());
      Assertions.assertTrue(store.findByIncidentId(" ").isEmpty());

      Assertions.assertTrue(store.findByTenant(null).isEmpty());
      Assertions.assertTrue(store.findByTenant("").isEmpty());
      Assertions.assertTrue(store.findByTenant(" ").isEmpty());
      Assertions.assertTrue(store.findByTenant("tenant-b").isEmpty());

      // The stored record is untouched, and a record without an incident id cannot be saved.
      Assertions.assertEquals(stored, store.findByIncidentId("inc-1").orElseThrow());
      Assertions.assertThrows(
          IllegalArgumentException.class,
          () ->
              store.save(
                  new IncidentRecord(
                      null,
                      "tenant-a",
                      "flow-1",
                      List.of(),
                      List.of(),
                      IncidentState.CANDIDATE,
                      null,
                      AT,
                      AT)));
      Assertions.assertThrows(
          IllegalArgumentException.class,
          () ->
              store.save(
                  new IncidentRecord(
                      " ",
                      "tenant-a",
                      "flow-1",
                      List.of(),
                      List.of(),
                      IncidentState.CANDIDATE,
                      null,
                      AT,
                      AT)));
      Assertions.assertEquals(1, store.countAll());
    }
  }

  @Test
  void closeAndReopenPreservesIncidents() {
    Path dbFile = dir.resolve("incidents.db");
    IncidentRecord stored = maximalRecord();
    SqliteIncidentStore firstStore = new SqliteIncidentStore(dbFile);
    firstStore.save(stored);
    firstStore.close();
    firstStore.close();
    try (SqliteIncidentStore reopened = new SqliteIncidentStore(dbFile)) {
      Assertions.assertEquals(stored, reopened.findByIncidentId("inc-1").orElseThrow());
      Assertions.assertEquals(List.of(stored), reopened.findByTenant("tenant-a"));
      Assertions.assertEquals(1, reopened.countAll());
    }
  }

  @Test
  void incidentAndTransitionsSurviveServiceRestartAndIdCounterContinues() {
    Path dbFile = dir.resolve("nested/incidents.db");
    Path auditDbFile = dir.resolve("nested/incident-audit.db");
    SqliteIncidentStore firstStore = new SqliteIncidentStore(dbFile);
    SqliteAuditStore firstAuditStore = new SqliteAuditStore(auditDbFile, "incident");
    IncidentRecord candidate;
    IncidentRecord triaged;
    List<AuditRecord> trailBeforeRestart;
    try {
      IncidentService firstService =
          new IncidentService(new AllowAllIdentityPort(), firstStore, firstAuditStore);
      candidate = createCandidate(firstService, "flow-1", "evt-1", "evt-2");
      Assertions.assertEquals("inc-1", candidate.incidentId());
      Assertions.assertEquals(List.of("evt-1", "evt-2"), candidate.constituentEventIds());
      triaged = firstService.triage(candidate.incidentId(), "analyst", AT.plusSeconds(1));
      trailBeforeRestart = firstService.auditTrail();
    } finally {
      firstStore.close();
      firstAuditStore.close();
    }

    SqliteIncidentStore secondStore = new SqliteIncidentStore(dbFile);
    SqliteAuditStore secondAuditStore = new SqliteAuditStore(auditDbFile, "incident");
    IncidentRecord confirmed;
    IncidentRecord secondCandidate;
    List<AuditRecord> trailAfterSecondPhase;
    try {
      IncidentService secondService =
          new IncidentService(new AllowAllIdentityPort(), secondStore, secondAuditStore);

      // The transitioned record comes back from the durable store, constituents intact, and the
      // audit trail survived the restart intact.
      Assertions.assertEquals(triaged, secondService.get("inc-1", "tenant-a"));
      Assertions.assertEquals(
          List.of("evt-1", "evt-2"), secondService.get("inc-1", "tenant-a").constituentEventIds());
      Assertions.assertEquals(trailBeforeRestart, secondService.auditTrail());

      // Tenant-scoped lookup fails closed across the restart: a cross-tenant id and an unknown
      // id are indistinguishable.
      IllegalArgumentException mismatch =
          Assertions.assertThrows(
              IllegalArgumentException.class, () -> secondService.get("inc-1", "tenant-b"));
      IllegalArgumentException unknown =
          Assertions.assertThrows(
              IllegalArgumentException.class, () -> secondService.get("missing", "tenant-a"));
      Assertions.assertEquals(
          unknown.getMessage().replace("missing", "inc-1"), mismatch.getMessage());

      // The lifecycle continues after the restart.
      confirmed = secondService.confirm("inc-1", "analyst", AT.plusSeconds(2));
      Assertions.assertEquals(IncidentState.CONFIRMED, confirmed.state());

      // The sequence counter was seeded from the stored count: the next generated id is unique.
      secondCandidate = createCandidate(secondService, "flow-2", "evt-3", "evt-4");
      Assertions.assertEquals("inc-2", secondCandidate.incidentId());
      Assertions.assertNotEquals(candidate.incidentId(), secondCandidate.incidentId());
      Assertions.assertEquals(
          List.of(confirmed, secondCandidate), secondService.incidents("tenant-a"));
      trailAfterSecondPhase = secondService.auditTrail();
    } finally {
      secondStore.close();
      secondAuditStore.close();
    }

    try (SqliteIncidentStore reopened = new SqliteIncidentStore(dbFile);
        SqliteAuditStore reopenedAuditStore = new SqliteAuditStore(auditDbFile, "incident")) {
      IncidentService thirdService =
          new IncidentService(new AllowAllIdentityPort(), reopened, reopenedAuditStore);

      // The post-restart transition and creation both persisted, and the trail kept appending to
      // the same durable history across the second restart.
      Assertions.assertEquals(trailAfterSecondPhase, thirdService.auditTrail());
      Assertions.assertEquals(confirmed, thirdService.get("inc-1", "tenant-a"));
      Assertions.assertEquals(
          List.of("evt-1", "evt-2"), thirdService.get("inc-1", "tenant-a").constituentEventIds());
      Assertions.assertEquals(
          List.of("evt-3", "evt-4"), thirdService.get("inc-2", "tenant-a").constituentEventIds());
      Assertions.assertEquals(
          List.of("CORROBORATED_PREVENTED"), thirdService.get("inc-1", "tenant-a").reasons());

      // And the lifecycle still continues after the second restart.
      IncidentRecord investigating =
          thirdService.startInvestigation("inc-1", "analyst", AT.plusSeconds(3));
      Assertions.assertEquals(IncidentState.UNDER_INVESTIGATION, investigating.state());
      Assertions.assertEquals("analyst", investigating.assignee());
    }
  }

  @Test
  void constructorRejectsNullDbFileAndNullServiceDependencies() {
    Assertions.assertThrows(IllegalArgumentException.class, () -> new SqliteIncidentStore(null));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new IncidentService(null, new InMemoryIncidentStore(), new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new IncidentService(new AllowAllIdentityPort(), null, new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new IncidentService(new AllowAllIdentityPort(), new InMemoryIncidentStore(), null));
  }

  private static IncidentRecord maximalRecord() {
    return new IncidentRecord(
        "inc-1",
        "tenant-a",
        "flow-1",
        List.of("evt,with,commas", "evt-2", "evt,with,commas"),
        List.of("CORROBORATED_PREVENTED", "SECOND_REASON"),
        IncidentState.UNDER_INVESTIGATION,
        "analyst",
        Instant.parse("2026-12-15T00:00:00.123456789Z"),
        Instant.parse("2026-12-15T00:00:01.987654321Z"));
  }

  private static IncidentRecord incident(
      String incidentId, String tenantId, List<String> constituentEventIds) {
    return new IncidentRecord(
        incidentId,
        tenantId,
        "flow-" + incidentId,
        constituentEventIds,
        List.of("CORROBORATED_PREVENTED"),
        IncidentState.CANDIDATE,
        null,
        AT,
        AT);
  }

  private static IncidentRecord createCandidate(
      IncidentService service, String groupKey, String firstEventId, String secondEventId) {
    CorrelationGroup group =
        new CorrelationGroup(
            groupKey,
            List.of(
                event(firstEventId, "suricata", Disposition.PREVENTED, "tenant-a"),
                event(secondEventId, "zeek", Disposition.DETECTED, "tenant-a")));
    PromotionResult promo = new PromotionService().promote(group);
    return service.createCandidate(promo, group, "tenant-a", "analyst", AT);
  }

  private static NormalizedEvent event(
      String eventId, String sourceType, Disposition disposition, String tenantId) {
    return new NormalizedEvent(
        "0.1",
        sourceType,
        "sensor-1",
        "vendor-" + eventId,
        disposition,
        eventId,
        Instant.EPOCH,
        Instant.EPOCH,
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        null,
        tenantId);
  }
}
