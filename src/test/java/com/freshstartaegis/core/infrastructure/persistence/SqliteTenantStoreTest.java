package com.freshstartaegis.core.infrastructure.persistence;

import com.freshstartaegis.core.AllowAllIdentityPort;
import com.freshstartaegis.core.application.TenantService;
import com.freshstartaegis.core.domain.ApplianceBinding;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.TenantRecord;
import com.freshstartaegis.core.domain.TenantState;
import java.nio.file.Path;
import java.time.Instant;
import java.util.List;
import java.util.Optional;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

/**
 * SQLite tenant store: field round-trip for tenants and bindings, insert-or-replace (upsert)
 * semantics in place, fail-closed null/blank lookups and binding deletion, close/reopen
 * persistence, and appliance-binding enforcement across a {@code TenantService} restart.
 */
class SqliteTenantStoreTest {

  @TempDir Path dir;

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");

  @Test
  void saveTenantAndFindTenantRoundTripAllFields() {
    TenantRecord maximal = maximalTenant();
    TenantRecord minimal = new TenantRecord("tenant-b", null, null, null, null);
    try (SqliteTenantStore store = new SqliteTenantStore(dir.resolve("tenants.db"))) {
      Assertions.assertEquals(maximal, store.saveTenant(maximal));
      Assertions.assertEquals(minimal, store.saveTenant(minimal));

      TenantRecord found = store.findTenant("tenant-a").orElseThrow();
      Assertions.assertEquals(maximal, found);
      Assertions.assertEquals("tenant-a", found.tenantId());
      Assertions.assertEquals("Tenant A", found.displayName());
      Assertions.assertEquals(TenantState.SUSPENDED, found.state());
      Assertions.assertEquals(Instant.parse("2026-12-15T00:00:00.123456789Z"), found.createdAt());
      Assertions.assertEquals(Instant.parse("2026-12-15T00:00:01.987654321Z"), found.updatedAt());

      // Null displayName/state/instants round-trip as nulls.
      Assertions.assertEquals(minimal, store.findTenant("tenant-b").orElseThrow());
      Assertions.assertEquals(List.of(maximal, minimal), store.findAllTenants());
      Assertions.assertTrue(store.findTenant("missing").isEmpty());
    }
  }

  @Test
  void saveBindingAndFindBindingByApplianceIdRoundTripAllFields() {
    ApplianceBinding maximal = maximalBinding();
    ApplianceBinding minimal = new ApplianceBinding("tenant-b", "ap-2", null, null);
    try (SqliteTenantStore store = new SqliteTenantStore(dir.resolve("tenants.db"))) {
      Assertions.assertEquals(maximal, store.saveBinding(maximal));
      Assertions.assertEquals(minimal, store.saveBinding(minimal));

      ApplianceBinding found = store.findBindingByApplianceId("ap-1").orElseThrow();
      Assertions.assertEquals(maximal, found);
      Assertions.assertEquals("tenant-a", found.tenantId());
      Assertions.assertEquals("ap-1", found.applianceId());
      Assertions.assertEquals("vault/ap-1", found.credentialRef());
      Assertions.assertEquals(Instant.parse("2026-12-15T00:00:00.123456789Z"), found.boundAt());

      // Null credentialRef/boundAt round-trip as nulls.
      Assertions.assertEquals(minimal, store.findBindingByApplianceId("ap-2").orElseThrow());
      Assertions.assertEquals(List.of(maximal, minimal), store.findAllBindings());
      Assertions.assertTrue(store.findBindingByApplianceId("missing").isEmpty());
    }
  }

  @Test
  void saveTenantAndSaveBindingReplaceInPlace() {
    TenantRecord tenantA = new TenantRecord("tenant-a", "Tenant A", TenantState.ACTIVE, AT, AT);
    TenantRecord tenantB = new TenantRecord("tenant-b", "Tenant B", TenantState.ACTIVE, AT, AT);
    ApplianceBinding binding1 = new ApplianceBinding("tenant-a", "ap-1", "vault/ap-1", AT);
    ApplianceBinding binding2 = new ApplianceBinding("tenant-a", "ap-2", "vault/ap-2", AT);
    try (SqliteTenantStore store = new SqliteTenantStore(dir.resolve("tenants.db"))) {
      store.saveTenant(tenantA);
      store.saveTenant(tenantB);
      store.saveBinding(binding1);
      store.saveBinding(binding2);

      // The lifecycle transitions TenantService relies on: saving under an existing key replaces
      // the record (new state/updatedAt) but keeps its insertion-order position.
      TenantRecord tenantASuspended = tenantA.withState(TenantState.SUSPENDED, AT.plusSeconds(10));
      Assertions.assertEquals(tenantASuspended, store.saveTenant(tenantASuspended));
      Assertions.assertEquals(tenantASuspended, store.findTenant("tenant-a").orElseThrow());
      Assertions.assertEquals(List.of(tenantASuspended, tenantB), store.findAllTenants());

      ApplianceBinding binding1Replaced =
          new ApplianceBinding("tenant-b", "ap-1", "vault/ap-1-new", AT.plusSeconds(11));
      Assertions.assertEquals(binding1Replaced, store.saveBinding(binding1Replaced));
      Assertions.assertEquals(
          binding1Replaced, store.findBindingByApplianceId("ap-1").orElseThrow());
      Assertions.assertEquals(List.of(binding1Replaced, binding2), store.findAllBindings());

      Assertions.assertThrows(IllegalArgumentException.class, () -> store.saveTenant(null));
      Assertions.assertThrows(IllegalArgumentException.class, () -> store.saveBinding(null));
    }
  }

  @Test
  void nullAndBlankLookupsFailClosedAndDeleteBindingRemoves() {
    TenantRecord tenant = new TenantRecord("tenant-a", "Tenant A", TenantState.ACTIVE, AT, AT);
    ApplianceBinding binding = new ApplianceBinding("tenant-a", "ap-1", "vault/ap-1", AT);
    try (SqliteTenantStore store = new SqliteTenantStore(dir.resolve("tenants.db"))) {
      store.saveTenant(tenant);
      store.saveBinding(binding);

      Assertions.assertTrue(store.findTenant(null).isEmpty());
      Assertions.assertTrue(store.findTenant("").isEmpty());
      Assertions.assertTrue(store.findTenant(" ").isEmpty());
      Assertions.assertTrue(store.findBindingByApplianceId(null).isEmpty());
      Assertions.assertTrue(store.findBindingByApplianceId("").isEmpty());
      Assertions.assertTrue(store.findBindingByApplianceId(" ").isEmpty());

      // Blank/null deletes remove nothing; the stored binding is untouched.
      Assertions.assertTrue(store.deleteBinding(null).isEmpty());
      Assertions.assertTrue(store.deleteBinding("").isEmpty());
      Assertions.assertTrue(store.deleteBinding(" ").isEmpty());
      Assertions.assertTrue(store.deleteBinding("missing").isEmpty());
      Assertions.assertEquals(binding, store.findBindingByApplianceId("ap-1").orElseThrow());

      Assertions.assertEquals(Optional.of(binding), store.deleteBinding("ap-1"));
      Assertions.assertTrue(store.findBindingByApplianceId("ap-1").isEmpty());
      Assertions.assertTrue(store.deleteBinding("ap-1").isEmpty());
      Assertions.assertEquals(List.of(), store.findAllBindings());

      // Re-saving a deleted appliance id takes the next insertion-order position.
      ApplianceBinding other = new ApplianceBinding("tenant-a", "ap-2", "vault/ap-2", AT);
      ApplianceBinding rebound = new ApplianceBinding("tenant-a", "ap-1", "vault/ap-1", AT);
      store.saveBinding(other);
      store.saveBinding(rebound);
      Assertions.assertEquals(List.of(other, rebound), store.findAllBindings());
    }
  }

  @Test
  void closeAndReopenPreservesTenantsAndBindings() {
    Path dbFile = dir.resolve("tenants.db");
    TenantRecord tenant = maximalTenant();
    ApplianceBinding binding = maximalBinding();
    SqliteTenantStore firstStore = new SqliteTenantStore(dbFile);
    firstStore.saveTenant(tenant);
    firstStore.saveBinding(binding);
    firstStore.close();
    firstStore.close();
    try (SqliteTenantStore reopened = new SqliteTenantStore(dbFile)) {
      Assertions.assertEquals(tenant, reopened.findTenant("tenant-a").orElseThrow());
      Assertions.assertEquals(binding, reopened.findBindingByApplianceId("ap-1").orElseThrow());
      Assertions.assertEquals(List.of(tenant), reopened.findAllTenants());
      Assertions.assertEquals(List.of(binding), reopened.findAllBindings());
    }
  }

  @Test
  void bindingSurvivesServiceRestartAndStaysEnforced() {
    Path dbFile = dir.resolve("nested/tenants.db");
    Path auditDbFile = dir.resolve("nested/tenant-audit.db");
    TenantRecord createdA;
    TenantRecord createdB;
    ApplianceBinding binding;
    List<AuditRecord> trailBeforeRestart;
    SqliteTenantStore firstStore = new SqliteTenantStore(dbFile);
    SqliteAuditStore firstAuditStore = new SqliteAuditStore(auditDbFile, "tenant");
    try {
      TenantService firstService =
          new TenantService(new AllowAllIdentityPort(), firstStore, firstAuditStore);
      createdA = firstService.createTenant("tenant-a", "Tenant A", "admin", AT);
      createdB = firstService.createTenant("tenant-b", "Tenant B", "admin", AT.plusSeconds(1));
      binding =
          firstService.bindAppliance("tenant-a", "ap-1", "vault/ap-1", "admin", AT.plusSeconds(2));
      trailBeforeRestart = firstService.auditTrail();
    } finally {
      firstStore.close();
      firstAuditStore.close();
    }

    try (SqliteTenantStore reopened = new SqliteTenantStore(dbFile);
        SqliteAuditStore reopenedAuditStore = new SqliteAuditStore(auditDbFile, "tenant")) {
      TenantService secondService =
          new TenantService(new AllowAllIdentityPort(), reopened, reopenedAuditStore);

      // The audit trail survived the restart intact, alongside the tenants and the binding from
      // the durable store.
      Assertions.assertEquals(trailBeforeRestart, secondService.auditTrail());
      Assertions.assertEquals(createdA, secondService.getTenant("tenant-a"));
      Assertions.assertEquals(List.of(createdA, createdB), secondService.tenants());
      Assertions.assertEquals(List.of(binding), secondService.bindings());
      Assertions.assertEquals("tenant-a", secondService.bindings().get(0).tenantId());

      // Rebinding the same appliance (to another tenant) is still rejected after the restart.
      IllegalStateException thrown =
          Assertions.assertThrows(
              IllegalStateException.class,
              () ->
                  secondService.bindAppliance(
                      "tenant-b", "ap-1", "vault/ap-1", "admin", AT.plusSeconds(3)));
      Assertions.assertEquals("appliance already bound: ap-1", thrown.getMessage());
      Assertions.assertEquals(List.of(binding), secondService.bindings());

      // Revoke still works over the reopened store, and the appliance can then be rebound.
      Assertions.assertEquals(
          binding, secondService.revokeApplianceBinding("ap-1", "admin", AT.plusSeconds(4)));
      ApplianceBinding rebound =
          secondService.bindAppliance("tenant-b", "ap-1", "vault/ap-1", "admin", AT.plusSeconds(5));
      Assertions.assertEquals("tenant-b", rebound.tenantId());
      Assertions.assertEquals(List.of(rebound), secondService.bindings());
    }
  }

  @Test
  void constructorRejectsNullDbFile() {
    Assertions.assertThrows(IllegalArgumentException.class, () -> new SqliteTenantStore(null));
  }

  private static TenantRecord maximalTenant() {
    return new TenantRecord(
        "tenant-a",
        "Tenant A",
        TenantState.SUSPENDED,
        Instant.parse("2026-12-15T00:00:00.123456789Z"),
        Instant.parse("2026-12-15T00:00:01.987654321Z"));
  }

  private static ApplianceBinding maximalBinding() {
    return new ApplianceBinding(
        "tenant-a", "ap-1", "vault/ap-1", Instant.parse("2026-12-15T00:00:00.123456789Z"));
  }
}
