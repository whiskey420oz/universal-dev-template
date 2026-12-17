package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.AllowAllIdentityPort;
import com.freshstartaegis.core.application.PolicyLifecycleService;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.Policy;
import com.freshstartaegis.core.domain.PolicyState;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryAuditStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryPolicyStore;
import java.nio.file.Path;
import java.time.Instant;
import java.util.List;
import java.util.Optional;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

/**
 * SQLite policy store: field round-trip keyed by {@code (tenantId, policyId, version)}, version
 * listing in insertion order across interleaved tenants/policies, upsert-in-place, fail-closed
 * null/blank lookups, deployed/rollback-target persistence, close/reopen persistence, and the
 * deployed policy plus rollback target and the audit trail surviving a {@code
 * PolicyLifecycleService} restart.
 */
class SqlitePolicyStoreTest {

  @TempDir Path dir;

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");

  @Test
  void saveAndFindRoundTripAllFields() {
    Policy maximal =
        new Policy("policy-1", "1.0", "BLOCK", "indicator-1", PolicyState.SUPERSEDED, "tenant-a");
    Policy minimal = new Policy("policy-2", "0.1", null, null, null, "tenant-b");
    try (SqlitePolicyStore store = new SqlitePolicyStore(dir.resolve("policies.db"))) {
      Assertions.assertEquals(maximal, store.save(maximal));
      Assertions.assertEquals(minimal, store.save(minimal));

      Policy found = store.find("tenant-a", "policy-1", "1.0").orElseThrow();
      Assertions.assertEquals(maximal, found);
      Assertions.assertEquals("policy-1", found.policyId());
      Assertions.assertEquals("1.0", found.version());
      Assertions.assertEquals("BLOCK", found.action());
      Assertions.assertEquals("indicator-1", found.indicatorRef());
      Assertions.assertEquals(PolicyState.SUPERSEDED, found.state());
      Assertions.assertEquals("tenant-a", found.tenantId());

      // Null action/indicatorRef/state round-trip as nulls.
      Assertions.assertEquals(minimal, store.find("tenant-b", "policy-2", "0.1").orElseThrow());
      Assertions.assertTrue(store.find("tenant-a", "policy-1", "9.9").isEmpty());
      Assertions.assertTrue(store.find("tenant-b", "policy-1", "1.0").isEmpty());
      Assertions.assertThrows(IllegalArgumentException.class, () -> store.save(null));
    }
  }

  @Test
  void listVersionsKeepsInsertionOrderAcrossInterleavedTenantsAndPolicies() {
    Policy tenantAV1 = policy("tenant-a", "policy-1", "1.0", PolicyState.DRAFT);
    Policy tenantBV1 = policy("tenant-b", "policy-1", "1.0", PolicyState.DRAFT);
    Policy tenantAV2 = policy("tenant-a", "policy-1", "2.0", PolicyState.DRAFT);
    Policy tenantAOther = policy("tenant-a", "policy-2", "1.0", PolicyState.DRAFT);
    Policy tenantBV2 = policy("tenant-b", "policy-1", "2.0", PolicyState.DRAFT);
    try (SqlitePolicyStore store = new SqlitePolicyStore(dir.resolve("policies.db"))) {
      store.save(tenantAV1);
      store.save(tenantBV1);
      store.save(tenantAV2);
      store.save(tenantAOther);
      store.save(tenantBV2);

      Assertions.assertEquals(
          List.of(tenantAV1, tenantAV2), store.listVersions("tenant-a", "policy-1"));
      Assertions.assertEquals(
          List.of(tenantBV1, tenantBV2), store.listVersions("tenant-b", "policy-1"));
      Assertions.assertEquals(List.of(tenantAOther), store.listVersions("tenant-a", "policy-2"));
      Assertions.assertTrue(store.listVersions("tenant-b", "policy-2").isEmpty());

      // The id-only lookup resolves to the first inserted record with that policyId.
      Assertions.assertEquals(tenantAV1, store.findByPolicyId("policy-1").orElseThrow());
      Assertions.assertEquals(tenantAOther, store.findByPolicyId("policy-2").orElseThrow());
    }
  }

  @Test
  void saveReplacesExistingRecordInPlace() {
    Policy version1 = policy("tenant-a", "policy-1", "1.0", PolicyState.DRAFT);
    Policy version2 = policy("tenant-a", "policy-1", "2.0", PolicyState.DRAFT);
    try (SqlitePolicyStore store = new SqlitePolicyStore(dir.resolve("policies.db"))) {
      store.save(version1);
      store.save(version2);

      // The lifecycle transition the service relies on: saving under an existing composite key
      // replaces the record (new state/action) but keeps its insertion-order position.
      Policy version1InReview = version1.withState(PolicyState.IN_REVIEW);
      Assertions.assertEquals(version1InReview, store.save(version1InReview));
      Assertions.assertEquals(
          version1InReview, store.find("tenant-a", "policy-1", "1.0").orElseThrow());
      Assertions.assertEquals(
          List.of(version1InReview, version2), store.listVersions("tenant-a", "policy-1"));
    }
  }

  @Test
  void nullAndBlankComponentsFailClosed() {
    Policy stored = policy("tenant-a", "policy-1", "1.0", PolicyState.DRAFT);
    try (SqlitePolicyStore store = new SqlitePolicyStore(dir.resolve("policies.db"))) {
      store.save(stored);

      Assertions.assertTrue(store.find(null, "policy-1", "1.0").isEmpty());
      Assertions.assertTrue(store.find("", "policy-1", "1.0").isEmpty());
      Assertions.assertTrue(store.find(" ", "policy-1", "1.0").isEmpty());
      Assertions.assertTrue(store.find("tenant-a", null, "1.0").isEmpty());
      Assertions.assertTrue(store.find("tenant-a", " ", "1.0").isEmpty());
      Assertions.assertTrue(store.find("tenant-a", "policy-1", null).isEmpty());
      Assertions.assertTrue(store.find("tenant-a", "policy-1", " ").isEmpty());

      Assertions.assertTrue(store.listVersions(null, "policy-1").isEmpty());
      Assertions.assertTrue(store.listVersions(" ", "policy-1").isEmpty());
      Assertions.assertTrue(store.listVersions("tenant-a", null).isEmpty());
      Assertions.assertTrue(store.listVersions("tenant-a", " ").isEmpty());

      Assertions.assertTrue(store.findByPolicyId(null).isEmpty());
      Assertions.assertTrue(store.findByPolicyId("").isEmpty());
      Assertions.assertTrue(store.findByPolicyId(" ").isEmpty());
      Assertions.assertTrue(store.findByPolicyId("missing").isEmpty());

      Assertions.assertTrue(store.findDeployed(null).isEmpty());
      Assertions.assertTrue(store.findDeployed("").isEmpty());
      Assertions.assertTrue(store.findDeployed(" ").isEmpty());

      // The stored record is untouched, and a record without a full key cannot be saved.
      Assertions.assertEquals(stored, store.find("tenant-a", "policy-1", "1.0").orElseThrow());
      Assertions.assertThrows(
          IllegalArgumentException.class,
          () -> store.save(policy(" ", "policy-2", "1.0", PolicyState.DRAFT)));
      Assertions.assertThrows(
          IllegalArgumentException.class,
          () -> store.save(policy("tenant-a", null, "1.0", PolicyState.DRAFT)));
      Assertions.assertThrows(
          IllegalArgumentException.class,
          () ->
              store.save(
                  new Policy("policy-2", null, "BLOCK", null, PolicyState.DRAFT, "tenant-a")));
    }
  }

  @Test
  void deployedRecordAndRollbackTargetSaveAndFind() {
    Policy superseded = policy("tenant-a", "policy-1", "1.0", PolicyState.SUPERSEDED);
    Policy deployed = policy("tenant-a", "policy-2", "2.0", PolicyState.DEPLOYED);
    try (SqlitePolicyStore store = new SqlitePolicyStore(dir.resolve("policies.db"))) {
      Assertions.assertTrue(store.findDeployed().isEmpty());
      Assertions.assertTrue(store.findDeployed("tenant-a").isEmpty());
      Assertions.assertTrue(store.findRollbackTargetId().isEmpty());

      store.save(superseded);
      store.save(deployed);
      store.saveRollbackTargetId("policy-1");

      // Deployment is the DEPLOYED state on the record; the rollback pointer is separate.
      Assertions.assertEquals(deployed, store.findDeployed().orElseThrow());
      Assertions.assertEquals(deployed, store.findDeployed("tenant-a").orElseThrow());
      Assertions.assertTrue(store.findDeployed("tenant-b").isEmpty());
      Assertions.assertEquals(Optional.of("policy-1"), store.findRollbackTargetId());

      store.saveRollbackTargetId("policy-2");
      Assertions.assertEquals(Optional.of("policy-2"), store.findRollbackTargetId());
      store.saveRollbackTargetId(null);
      Assertions.assertTrue(store.findRollbackTargetId().isEmpty());
      store.saveRollbackTargetId(" ");
      Assertions.assertTrue(store.findRollbackTargetId().isEmpty());
    }
  }

  @Test
  void closeAndReopenPreservesPoliciesDeployedAndRollbackTarget() {
    Path dbFile = dir.resolve("policies.db");
    Policy draft = policy("tenant-a", "policy-1", "1.0", PolicyState.DRAFT);
    Policy deployed = policy("tenant-a", "policy-2", "2.0", PolicyState.DEPLOYED);
    SqlitePolicyStore firstStore = new SqlitePolicyStore(dbFile);
    firstStore.save(draft);
    firstStore.save(deployed);
    firstStore.saveRollbackTargetId("policy-1");
    firstStore.close();
    firstStore.close();
    try (SqlitePolicyStore reopened = new SqlitePolicyStore(dbFile)) {
      Assertions.assertEquals(List.of(draft), reopened.listVersions("tenant-a", "policy-1"));
      Assertions.assertEquals(deployed, reopened.findDeployed().orElseThrow());
      Assertions.assertEquals(Optional.of("policy-1"), reopened.findRollbackTargetId());
    }
  }

  @Test
  void deployedAndRollbackTargetSurviveServiceRestart() {
    Path dbFile = dir.resolve("nested/policies.db");
    Path auditDbFile = dir.resolve("nested/policy-audit.db");
    SqlitePolicyStore firstStore = new SqlitePolicyStore(dbFile);
    SqliteAuditStore firstAuditStore = new SqliteAuditStore(auditDbFile, "policy");
    List<AuditRecord> trailBeforeRestart;
    try {
      PolicyLifecycleService firstService =
          new PolicyLifecycleService(new AllowAllIdentityPort(), firstStore, firstAuditStore);
      approve(firstService, "policy-1", "1.0", 0);
      firstService.deploy("policy-1", "security-admin", AT.plusSeconds(3));
      // Second deploy: policy-1 is superseded and becomes the rollback target.
      approve(firstService, "policy-2", "2.0", 10);
      firstService.deploy("policy-2", "security-admin", AT.plusSeconds(13));
      trailBeforeRestart = firstService.auditTrail();
    } finally {
      firstStore.close();
      firstAuditStore.close();
    }

    try (SqlitePolicyStore reopened = new SqlitePolicyStore(dbFile);
        SqliteAuditStore reopenedAuditStore = new SqliteAuditStore(auditDbFile, "policy")) {
      PolicyLifecycleService secondService =
          new PolicyLifecycleService(new AllowAllIdentityPort(), reopened, reopenedAuditStore);

      // The audit trail survived the restart intact, alongside the deployed policy and the
      // rollback target from the durable policy store.
      Assertions.assertEquals(trailBeforeRestart, secondService.auditTrail());
      Policy stillDeployed = secondService.deployedPolicy().orElseThrow();
      Assertions.assertEquals("policy-2", stillDeployed.policyId());
      Assertions.assertEquals("2.0", stillDeployed.version());
      Assertions.assertEquals(PolicyState.DEPLOYED, stillDeployed.state());
      Assertions.assertEquals("tenant-a", stillDeployed.tenantId());
      Assertions.assertEquals(
          "policy-2", secondService.deployedPolicy("tenant-a").orElseThrow().policyId());
      Assertions.assertTrue(secondService.deployedPolicy("tenant-b").isEmpty());
      Assertions.assertEquals(
          PolicyState.SUPERSEDED, secondService.getPolicy("policy-1", "tenant-a").state());

      // Rollback after the restart still returns to policy-1, and swaps the target back.
      Policy restored = secondService.rollback("security-admin", AT.plusSeconds(20));
      Assertions.assertEquals("policy-1", restored.policyId());
      Assertions.assertEquals(PolicyState.DEPLOYED, secondService.getPolicy("policy-1").state());
      Assertions.assertEquals(PolicyState.SUPERSEDED, secondService.getPolicy("policy-2").state());
      Assertions.assertEquals("policy-1", secondService.deployedPolicy().orElseThrow().policyId());

      Policy again = secondService.rollback("security-admin", AT.plusSeconds(21));
      Assertions.assertEquals("policy-2", again.policyId());
      Assertions.assertEquals(PolicyState.DEPLOYED, secondService.getPolicy("policy-2").state());
    }
  }

  @Test
  void constructorRejectsNullDbFileAndNullServiceDependencies() {
    Assertions.assertThrows(IllegalArgumentException.class, () -> new SqlitePolicyStore(null));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new PolicyLifecycleService(null, new InMemoryPolicyStore(), new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new PolicyLifecycleService(new AllowAllIdentityPort(), null, new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new PolicyLifecycleService(
                new AllowAllIdentityPort(), new InMemoryPolicyStore(), null));
  }

  private static void approve(
      PolicyLifecycleService service, String policyId, String version, long offsetSeconds) {
    service.propose(draft(policyId, version), "analyst", AT.plusSeconds(offsetSeconds));
    service.review(policyId, "analyst", AT.plusSeconds(offsetSeconds + 1));
    service.approve(policyId, "security-admin", AT.plusSeconds(offsetSeconds + 2));
  }

  private static Policy draft(String policyId, String version) {
    return new Policy(policyId, version, "BLOCK", null, PolicyState.DRAFT, "tenant-a");
  }

  private static Policy policy(
      String tenantId, String policyId, String version, PolicyState state) {
    return new Policy(policyId, version, "BLOCK", null, state, tenantId);
  }
}
