package com.freshstartaegis.core;

import com.freshstartaegis.core.application.TenantService;
import com.freshstartaegis.core.domain.ApplianceBinding;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.TenantRecord;
import com.freshstartaegis.core.domain.TenantState;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryAuditStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryTenantStore;
import com.freshstartaegis.core.infrastructure.stubs.StubIdentityPort;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

/**
 * Tenant lifecycle semantics (RL08 section 2): happy path create/bind/suspend/offboard/export/
 * delete audited in order, appliance binding uniqueness, and denied/illegal transitions rejected.
 */
class TenantLifecycleTest {

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");
  private static final String MANIFEST_SHA256 =
      "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef";

  @Test
  void happyPathCreateBindSuspendOffboardExportDeleteIsAuditedInOrder() {
    TenantService service =
        new TenantService(
            new AllowAllIdentityPort(), new InMemoryTenantStore(), new InMemoryAuditStore());

    TenantRecord created = service.createTenant("tenant-a", "Tenant A", "admin", AT);
    Assertions.assertEquals(TenantState.ACTIVE, created.state());
    Assertions.assertEquals(AT, created.createdAt());
    Assertions.assertEquals(AT, created.updatedAt());

    ApplianceBinding binding =
        service.bindAppliance("tenant-a", "ap-1", "vault/ap-1", "admin", AT.plusSeconds(1));
    Assertions.assertEquals("tenant-a", binding.tenantId());
    Assertions.assertEquals("ap-1", binding.applianceId());
    Assertions.assertEquals("vault/ap-1", binding.credentialRef());
    Assertions.assertEquals(AT.plusSeconds(1), binding.boundAt());
    Assertions.assertEquals(List.of(binding), service.bindings());

    TenantRecord suspended = service.suspend("tenant-a", "admin", AT.plusSeconds(2));
    Assertions.assertEquals(TenantState.SUSPENDED, suspended.state());
    Assertions.assertEquals(AT, suspended.createdAt());
    Assertions.assertEquals(AT.plusSeconds(2), suspended.updatedAt());

    TenantRecord offboarding = service.beginOffboarding("tenant-a", "admin", AT.plusSeconds(3));
    Assertions.assertEquals(TenantState.OFFBOARDING, offboarding.state());
    Assertions.assertEquals(AT.plusSeconds(3), offboarding.updatedAt());

    TenantRecord exported =
        service.markExported("tenant-a", MANIFEST_SHA256, "admin", AT.plusSeconds(4));
    Assertions.assertEquals(TenantState.EXPORTED, exported.state());
    Assertions.assertEquals(AT.plusSeconds(4), exported.updatedAt());

    TenantRecord deleted = service.deleteTenant("tenant-a", "admin", AT.plusSeconds(5));
    Assertions.assertEquals(TenantState.DELETED, deleted.state());
    Assertions.assertEquals(TenantState.DELETED, service.getTenant("tenant-a").state());
    Assertions.assertEquals(AT.plusSeconds(5), deleted.updatedAt());

    Assertions.assertEquals(
        List.of(
            "TENANT_CREATED",
            "APPLIANCE_BOUND",
            "TENANT_SUSPENDED",
            "OFFBOARDING_STARTED",
            "TENANT_EXPORTED",
            "TENANT_DELETED"),
        service.auditTrail().stream().map(AuditRecord::action).toList());
    AuditRecord bound = service.auditTrail().get(1);
    Assertions.assertEquals("ap-1", bound.targetId());
    Assertions.assertEquals("tenant-a", bound.tenantId());
    AuditRecord exportedAudit = service.auditTrail().get(4);
    Assertions.assertEquals("tenant-a", exportedAudit.targetId());
    Assertions.assertEquals(MANIFEST_SHA256, exportedAudit.detail());
    Assertions.assertEquals("tenant-a", exportedAudit.tenantId());
  }

  @Test
  void duplicateTenantIdIsIllegalArgument() {
    TenantService service =
        new TenantService(
            new AllowAllIdentityPort(), new InMemoryTenantStore(), new InMemoryAuditStore());
    service.createTenant("tenant-a", "Tenant A", "admin", AT);

    IllegalArgumentException thrown =
        Assertions.assertThrows(
            IllegalArgumentException.class,
            () -> service.createTenant("tenant-a", "Other", "admin", AT.plusSeconds(1)));

    Assertions.assertEquals("duplicate tenantId", thrown.getMessage());
    Assertions.assertEquals(1, service.tenants().size());
    Assertions.assertEquals("Tenant A", service.getTenant("tenant-a").displayName());
    Assertions.assertEquals(1, service.auditTrail().size());
  }

  @Test
  void bindingSameApplianceToSecondTenantIsIllegalState() {
    TenantService service =
        new TenantService(
            new AllowAllIdentityPort(), new InMemoryTenantStore(), new InMemoryAuditStore());
    service.createTenant("tenant-a", "Tenant A", "admin", AT);
    service.createTenant("tenant-b", "Tenant B", "admin", AT.plusSeconds(1));
    service.bindAppliance("tenant-a", "ap-1", "vault/ap-1", "admin", AT.plusSeconds(2));

    Assertions.assertThrows(
        IllegalStateException.class,
        () -> service.bindAppliance("tenant-b", "ap-1", "vault/ap-1", "admin", AT.plusSeconds(3)));

    Assertions.assertEquals(1, service.bindings().size());
    Assertions.assertEquals("tenant-a", service.bindings().get(0).tenantId());
  }

  @Test
  void bindingToSuspendedTenantIsIllegalState() {
    TenantService service =
        new TenantService(
            new AllowAllIdentityPort(), new InMemoryTenantStore(), new InMemoryAuditStore());
    service.createTenant("tenant-a", "Tenant A", "admin", AT);
    service.suspend("tenant-a", "admin", AT.plusSeconds(1));

    Assertions.assertThrows(
        IllegalStateException.class,
        () -> service.bindAppliance("tenant-a", "ap-1", "vault/ap-1", "admin", AT.plusSeconds(2)));

    Assertions.assertTrue(service.bindings().isEmpty());
  }

  @Test
  void revokeBindingThenRebindOtherTenantWorks() {
    TenantService service =
        new TenantService(
            new AllowAllIdentityPort(), new InMemoryTenantStore(), new InMemoryAuditStore());
    service.createTenant("tenant-a", "Tenant A", "admin", AT);
    service.createTenant("tenant-b", "Tenant B", "admin", AT.plusSeconds(1));
    ApplianceBinding bound =
        service.bindAppliance("tenant-a", "ap-1", "vault/ap-1", "admin", AT.plusSeconds(2));

    ApplianceBinding removed = service.revokeApplianceBinding("ap-1", "admin", AT.plusSeconds(3));

    Assertions.assertEquals(bound, removed);
    Assertions.assertTrue(service.bindings().isEmpty());
    AuditRecord unbound = service.auditTrail().get(service.auditTrail().size() - 1);
    Assertions.assertEquals("APPLIANCE_UNBOUND", unbound.action());
    Assertions.assertEquals("ap-1", unbound.targetId());
    Assertions.assertEquals("tenant-a", unbound.tenantId());

    ApplianceBinding rebound =
        service.bindAppliance("tenant-b", "ap-1", "vault/ap-1", "admin", AT.plusSeconds(4));
    Assertions.assertEquals("tenant-b", rebound.tenantId());
    Assertions.assertEquals(List.of(rebound), service.bindings());
  }

  @Test
  void deniedCreateIsRejectedAndAuditedWithAttemptedTenant() {
    TenantService service =
        new TenantService(
            new StubIdentityPort(), new InMemoryTenantStore(), new InMemoryAuditStore());

    IllegalStateException thrown =
        Assertions.assertThrows(
            IllegalStateException.class,
            () -> service.createTenant("tenant-x", "Tenant X", "intruder", AT));

    Assertions.assertEquals("unauthorized", thrown.getMessage());
    Assertions.assertTrue(service.tenants().isEmpty());
    List<AuditRecord> trail = service.auditTrail();
    Assertions.assertEquals(1, trail.size());
    Assertions.assertEquals("AUTH_DENIED", trail.get(0).action());
    Assertions.assertEquals("intruder", trail.get(0).actor());
    Assertions.assertEquals("tenant-x", trail.get(0).targetId());
    Assertions.assertEquals("CREATE_TENANT", trail.get(0).detail());
    Assertions.assertEquals(AT, trail.get(0).at());
    Assertions.assertEquals("tenant-x", trail.get(0).tenantId());
  }

  @Test
  void blankActorIsIllegalArgumentBeforeAuthorizationAndWritesNoAudit() {
    TenantService service =
        new TenantService(
            new StubIdentityPort(), new InMemoryTenantStore(), new InMemoryAuditStore());

    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.createTenant("tenant-a", "Tenant A", "  ", AT));

    Assertions.assertTrue(service.tenants().isEmpty());
    Assertions.assertTrue(service.auditTrail().isEmpty());
  }

  @Test
  void deleteActiveDirectlyAndExportWithoutOffboardingAreIllegalState() {
    TenantService service =
        new TenantService(
            new AllowAllIdentityPort(), new InMemoryTenantStore(), new InMemoryAuditStore());
    service.createTenant("tenant-a", "Tenant A", "admin", AT);

    Assertions.assertThrows(
        IllegalStateException.class,
        () -> service.deleteTenant("tenant-a", "admin", AT.plusSeconds(1)));
    Assertions.assertThrows(
        IllegalStateException.class,
        () -> service.markExported("tenant-a", MANIFEST_SHA256, "admin", AT.plusSeconds(2)));

    Assertions.assertEquals(TenantState.ACTIVE, service.getTenant("tenant-a").state());
    Assertions.assertEquals(1, service.auditTrail().size());
  }

  @Test
  void blankFieldsAreIllegalArgument() {
    TenantService service =
        new TenantService(
            new AllowAllIdentityPort(), new InMemoryTenantStore(), new InMemoryAuditStore());

    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.createTenant(" ", "Tenant A", "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.createTenant(null, "Tenant A", "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.createTenant("tenant-a", " ", "admin", AT));

    service.createTenant("tenant-a", "Tenant A", "admin", AT);
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.bindAppliance("tenant-a", " ", "vault/ap-1", "admin", AT.plusSeconds(1)));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.bindAppliance("tenant-a", "ap-1", null, "admin", AT.plusSeconds(1)));

    service.beginOffboarding("tenant-a", "admin", AT.plusSeconds(2));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.markExported("tenant-a", " ", "admin", AT.plusSeconds(3)));
    Assertions.assertEquals(TenantState.OFFBOARDING, service.getTenant("tenant-a").state());
    Assertions.assertTrue(service.bindings().isEmpty());
  }

  @Test
  void unknownTenantAndApplianceIdsAreIllegalArgument() {
    TenantService service =
        new TenantService(
            new AllowAllIdentityPort(), new InMemoryTenantStore(), new InMemoryAuditStore());
    service.createTenant("tenant-a", "Tenant A", "admin", AT);

    Assertions.assertThrows(IllegalArgumentException.class, () -> service.getTenant("missing"));
    Assertions.assertThrows(IllegalArgumentException.class, () -> service.getTenant(null));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.suspend("missing", "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.bindAppliance("missing", "ap-1", "vault/ap-1", "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.revokeApplianceBinding("missing", "admin", AT));
  }

  @Test
  void tenantsBindingsAndAuditTrailAreUnmodifiableCopies() {
    TenantService service =
        new TenantService(
            new AllowAllIdentityPort(), new InMemoryTenantStore(), new InMemoryAuditStore());
    service.createTenant("tenant-a", "Tenant A", "admin", AT);
    service.bindAppliance("tenant-a", "ap-1", "vault/ap-1", "admin", AT.plusSeconds(1));

    Assertions.assertThrows(
        UnsupportedOperationException.class,
        () ->
            service
                .tenants()
                .add(new TenantRecord("tenant-b", "Tenant B", TenantState.ACTIVE, AT, AT)));
    Assertions.assertThrows(
        UnsupportedOperationException.class,
        () -> service.bindings().add(new ApplianceBinding("tenant-a", "ap-2", "vault/ap-2", AT)));
    Assertions.assertThrows(
        UnsupportedOperationException.class,
        () ->
            service
                .auditTrail()
                .add(new AuditRecord("admin", "X", "tenant-a", AT, null, "tenant-a")));
    Assertions.assertEquals(1, service.tenants().size());
    Assertions.assertEquals(1, service.bindings().size());
  }

  @Test
  void constructorRejectsNullIdentityPortAndNullTenantStore() {
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new TenantService(null, new InMemoryTenantStore(), new InMemoryAuditStore()));
    IllegalArgumentException thrown =
        Assertions.assertThrows(
            IllegalArgumentException.class,
            () -> new TenantService(new AllowAllIdentityPort(), null, new InMemoryAuditStore()));
    Assertions.assertEquals("tenantStore must not be null", thrown.getMessage());
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new TenantService(new AllowAllIdentityPort(), new InMemoryTenantStore(), null));
  }
}
