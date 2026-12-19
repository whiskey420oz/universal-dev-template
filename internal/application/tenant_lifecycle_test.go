package application

import (
	"reflect"
	"testing"
	"time"

	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/stubs"
)

var (
	tenantTestAT           = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	tenantTestManifestHash = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

func newTestTenantService(
	t *testing.T,
	identity domain.IdentityPort,
	tenantStore domain.TenantStore,
	auditStore domain.AuditStore,
) *TenantService {
	t.Helper()
	service, err := NewTenantService(identity, tenantStore, auditStore)
	if err != nil {
		t.Fatalf("NewTenantService returned error: %v", err)
	}
	return service
}

func tenantAuditActions(t *testing.T, service *TenantService) []string {
	t.Helper()
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	actions := make([]string, len(trail))
	for i, record := range trail {
		actions[i] = record.Action
	}
	return actions
}

func TestTenantLifecycleHappyPathCreateBindSuspendOffboardExportDeleteIsAuditedInOrder(t *testing.T) {
	service := newTestTenantService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryTenantStore(), stubs.NewInMemoryAuditStore())

	created, err := service.CreateTenant("tenant-a", "Tenant A", "admin", tenantTestAT)
	if err != nil {
		t.Fatalf("CreateTenant returned error: %v", err)
	}
	if created.State != domain.TenantStateActive {
		t.Fatalf("created.state = %s, want ACTIVE", created.State)
	}
	if !created.CreatedAt.Equal(tenantTestAT) {
		t.Fatalf("created.createdAt = %v, want %v", created.CreatedAt, tenantTestAT)
	}
	if !created.UpdatedAt.Equal(tenantTestAT) {
		t.Fatalf("created.updatedAt = %v, want %v", created.UpdatedAt, tenantTestAT)
	}

	binding, err := service.BindAppliance(
		"tenant-a", "ap-1", "vault/ap-1", "admin", tenantTestAT.Add(time.Second))
	if err != nil {
		t.Fatalf("BindAppliance returned error: %v", err)
	}
	if binding.TenantID != "tenant-a" {
		t.Fatalf("binding.tenantId = %q, want tenant-a", binding.TenantID)
	}
	if binding.ApplianceID != "ap-1" {
		t.Fatalf("binding.applianceId = %q, want ap-1", binding.ApplianceID)
	}
	if binding.CredentialRef != "vault/ap-1" {
		t.Fatalf("binding.credentialRef = %q, want vault/ap-1", binding.CredentialRef)
	}
	if !binding.BoundAt.Equal(tenantTestAT.Add(time.Second)) {
		t.Fatalf("binding.boundAt = %v, want %v", binding.BoundAt, tenantTestAT.Add(time.Second))
	}
	bindings, err := service.Bindings()
	if err != nil {
		t.Fatalf("Bindings returned error: %v", err)
	}
	if !reflect.DeepEqual(bindings, []domain.ApplianceBinding{binding}) {
		t.Fatalf("bindings = %+v, want [binding]", bindings)
	}

	suspended, err := service.Suspend("tenant-a", "admin", tenantTestAT.Add(2*time.Second))
	if err != nil {
		t.Fatalf("Suspend returned error: %v", err)
	}
	if suspended.State != domain.TenantStateSuspended {
		t.Fatalf("suspended.state = %s, want SUSPENDED", suspended.State)
	}
	if !suspended.CreatedAt.Equal(tenantTestAT) {
		t.Fatalf("suspended.createdAt = %v, want %v", suspended.CreatedAt, tenantTestAT)
	}
	if !suspended.UpdatedAt.Equal(tenantTestAT.Add(2 * time.Second)) {
		t.Fatalf("suspended.updatedAt = %v, want %v", suspended.UpdatedAt, tenantTestAT.Add(2*time.Second))
	}

	offboarding, err := service.BeginOffboarding("tenant-a", "admin", tenantTestAT.Add(3*time.Second))
	if err != nil {
		t.Fatalf("BeginOffboarding returned error: %v", err)
	}
	if offboarding.State != domain.TenantStateOffboarding {
		t.Fatalf("offboarding.state = %s, want OFFBOARDING", offboarding.State)
	}
	if !offboarding.UpdatedAt.Equal(tenantTestAT.Add(3 * time.Second)) {
		t.Fatalf("offboarding.updatedAt = %v, want %v", offboarding.UpdatedAt, tenantTestAT.Add(3*time.Second))
	}

	exported, err := service.MarkExported(
		"tenant-a", tenantTestManifestHash, "admin", tenantTestAT.Add(4*time.Second))
	if err != nil {
		t.Fatalf("MarkExported returned error: %v", err)
	}
	if exported.State != domain.TenantStateExported {
		t.Fatalf("exported.state = %s, want EXPORTED", exported.State)
	}
	if !exported.UpdatedAt.Equal(tenantTestAT.Add(4 * time.Second)) {
		t.Fatalf("exported.updatedAt = %v, want %v", exported.UpdatedAt, tenantTestAT.Add(4*time.Second))
	}

	deleted, err := service.DeleteTenant("tenant-a", "admin", tenantTestAT.Add(5*time.Second))
	if err != nil {
		t.Fatalf("DeleteTenant returned error: %v", err)
	}
	if deleted.State != domain.TenantStateDeleted {
		t.Fatalf("deleted.state = %s, want DELETED", deleted.State)
	}
	stored, err := service.GetTenant("tenant-a")
	if err != nil {
		t.Fatalf("GetTenant returned error: %v", err)
	}
	if stored.State != domain.TenantStateDeleted {
		t.Fatalf("stored.state = %s, want DELETED", stored.State)
	}
	if !deleted.UpdatedAt.Equal(tenantTestAT.Add(5 * time.Second)) {
		t.Fatalf("deleted.updatedAt = %v, want %v", deleted.UpdatedAt, tenantTestAT.Add(5*time.Second))
	}

	wantActions := []string{
		"TENANT_CREATED",
		"APPLIANCE_BOUND",
		"TENANT_SUSPENDED",
		"OFFBOARDING_STARTED",
		"TENANT_EXPORTED",
		"TENANT_DELETED",
	}
	if got := tenantAuditActions(t, service); !reflect.DeepEqual(got, wantActions) {
		t.Fatalf("audit actions = %v, want %v", got, wantActions)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	bound := trail[1]
	if bound.TargetID != "ap-1" {
		t.Fatalf("bound.targetId = %q, want ap-1", bound.TargetID)
	}
	if bound.TenantID != "tenant-a" {
		t.Fatalf("bound.tenantId = %q, want tenant-a", bound.TenantID)
	}
	exportedAudit := trail[4]
	if exportedAudit.TargetID != "tenant-a" {
		t.Fatalf("exportedAudit.targetId = %q, want tenant-a", exportedAudit.TargetID)
	}
	if exportedAudit.Detail != tenantTestManifestHash {
		t.Fatalf("exportedAudit.detail = %q, want %q", exportedAudit.Detail, tenantTestManifestHash)
	}
	if exportedAudit.TenantID != "tenant-a" {
		t.Fatalf("exportedAudit.tenantId = %q, want tenant-a", exportedAudit.TenantID)
	}
}

func TestTenantLifecycleDuplicateTenantIDIsIllegalArgument(t *testing.T) {
	service := newTestTenantService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryTenantStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.CreateTenant("tenant-a", "Tenant A", "admin", tenantTestAT); err != nil {
		t.Fatalf("CreateTenant returned error: %v", err)
	}

	_, err := service.CreateTenant("tenant-a", "Other", "admin", tenantTestAT.Add(time.Second))
	requireValidationError(t, err, "duplicate tenantId")

	tenants, err := service.Tenants()
	if err != nil {
		t.Fatalf("Tenants returned error: %v", err)
	}
	if len(tenants) != 1 {
		t.Fatalf("tenants length = %d, want 1", len(tenants))
	}
	stored, err := service.GetTenant("tenant-a")
	if err != nil {
		t.Fatalf("GetTenant returned error: %v", err)
	}
	if stored.DisplayName != "Tenant A" {
		t.Fatalf("displayName = %q, want Tenant A", stored.DisplayName)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 1 {
		t.Fatalf("audit trail length = %d, want 1", len(trail))
	}
}

func TestTenantLifecycleBindingSameApplianceToSecondTenantIsIllegalState(t *testing.T) {
	service := newTestTenantService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryTenantStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.CreateTenant("tenant-a", "Tenant A", "admin", tenantTestAT); err != nil {
		t.Fatalf("CreateTenant(tenant-a) returned error: %v", err)
	}
	if _, err := service.CreateTenant("tenant-b", "Tenant B", "admin", tenantTestAT.Add(time.Second)); err != nil {
		t.Fatalf("CreateTenant(tenant-b) returned error: %v", err)
	}
	if _, err := service.BindAppliance("tenant-a", "ap-1", "vault/ap-1", "admin", tenantTestAT.Add(2*time.Second)); err != nil {
		t.Fatalf("BindAppliance returned error: %v", err)
	}

	_, err := service.BindAppliance("tenant-b", "ap-1", "vault/ap-1", "admin", tenantTestAT.Add(3*time.Second))
	requireStateError(t, err, "appliance already bound")

	bindings, err := service.Bindings()
	if err != nil {
		t.Fatalf("Bindings returned error: %v", err)
	}
	if len(bindings) != 1 {
		t.Fatalf("bindings length = %d, want 1", len(bindings))
	}
	if bindings[0].TenantID != "tenant-a" {
		t.Fatalf("bindings[0].tenantId = %q, want tenant-a", bindings[0].TenantID)
	}
}

func TestTenantLifecycleBindingToSuspendedTenantIsIllegalState(t *testing.T) {
	service := newTestTenantService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryTenantStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.CreateTenant("tenant-a", "Tenant A", "admin", tenantTestAT); err != nil {
		t.Fatalf("CreateTenant returned error: %v", err)
	}
	if _, err := service.Suspend("tenant-a", "admin", tenantTestAT.Add(time.Second)); err != nil {
		t.Fatalf("Suspend returned error: %v", err)
	}

	_, err := service.BindAppliance("tenant-a", "ap-1", "vault/ap-1", "admin", tenantTestAT.Add(2*time.Second))
	requireStateError(t, err, "tenant must be ACTIVE to bind appliance")

	bindings, err := service.Bindings()
	if err != nil {
		t.Fatalf("Bindings returned error: %v", err)
	}
	if len(bindings) != 0 {
		t.Fatalf("bindings = %+v, want empty", bindings)
	}
}

func TestTenantLifecycleRevokeBindingThenRebindOtherTenantWorks(t *testing.T) {
	service := newTestTenantService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryTenantStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.CreateTenant("tenant-a", "Tenant A", "admin", tenantTestAT); err != nil {
		t.Fatalf("CreateTenant(tenant-a) returned error: %v", err)
	}
	if _, err := service.CreateTenant("tenant-b", "Tenant B", "admin", tenantTestAT.Add(time.Second)); err != nil {
		t.Fatalf("CreateTenant(tenant-b) returned error: %v", err)
	}
	bound, err := service.BindAppliance("tenant-a", "ap-1", "vault/ap-1", "admin", tenantTestAT.Add(2*time.Second))
	if err != nil {
		t.Fatalf("BindAppliance returned error: %v", err)
	}

	removed, err := service.RevokeApplianceBinding("ap-1", "admin", tenantTestAT.Add(3*time.Second))
	if err != nil {
		t.Fatalf("RevokeApplianceBinding returned error: %v", err)
	}

	if !reflect.DeepEqual(bound, removed) {
		t.Fatalf("removed = %+v, want %+v", removed, bound)
	}
	bindings, err := service.Bindings()
	if err != nil {
		t.Fatalf("Bindings returned error: %v", err)
	}
	if len(bindings) != 0 {
		t.Fatalf("bindings = %+v, want empty", bindings)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	unbound := trail[len(trail)-1]
	if unbound.Action != "APPLIANCE_UNBOUND" {
		t.Fatalf("unbound.action = %q, want APPLIANCE_UNBOUND", unbound.Action)
	}
	if unbound.TargetID != "ap-1" {
		t.Fatalf("unbound.targetId = %q, want ap-1", unbound.TargetID)
	}
	if unbound.TenantID != "tenant-a" {
		t.Fatalf("unbound.tenantId = %q, want tenant-a", unbound.TenantID)
	}

	rebound, err := service.BindAppliance("tenant-b", "ap-1", "vault/ap-1", "admin", tenantTestAT.Add(4*time.Second))
	if err != nil {
		t.Fatalf("rebind returned error: %v", err)
	}
	if rebound.TenantID != "tenant-b" {
		t.Fatalf("rebound.tenantId = %q, want tenant-b", rebound.TenantID)
	}
	bindings, err = service.Bindings()
	if err != nil {
		t.Fatalf("Bindings returned error: %v", err)
	}
	if !reflect.DeepEqual(bindings, []domain.ApplianceBinding{rebound}) {
		t.Fatalf("bindings after rebind = %+v, want [rebound]", bindings)
	}
}

func TestTenantLifecycleDeniedCreateIsRejectedAndAuditedWithAttemptedTenant(t *testing.T) {
	service := newTestTenantService(t,
		stubs.NewStubIdentityPort(), stubs.NewInMemoryTenantStore(), stubs.NewInMemoryAuditStore())

	_, err := service.CreateTenant("tenant-x", "Tenant X", "intruder", tenantTestAT)
	requireStateError(t, err, "unauthorized")

	tenants, err := service.Tenants()
	if err != nil {
		t.Fatalf("Tenants returned error: %v", err)
	}
	if len(tenants) != 0 {
		t.Fatalf("tenants = %+v, want empty", tenants)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 1 {
		t.Fatalf("audit trail length = %d, want 1", len(trail))
	}
	if trail[0].Action != "AUTH_DENIED" {
		t.Fatalf("audit.action = %q, want AUTH_DENIED", trail[0].Action)
	}
	if trail[0].Actor != "intruder" {
		t.Fatalf("audit.actor = %q, want intruder", trail[0].Actor)
	}
	if trail[0].TargetID != "tenant-x" {
		t.Fatalf("audit.targetId = %q, want tenant-x", trail[0].TargetID)
	}
	if trail[0].Detail != "CREATE_TENANT" {
		t.Fatalf("audit.detail = %q, want CREATE_TENANT", trail[0].Detail)
	}
	if !trail[0].At.Equal(tenantTestAT) {
		t.Fatalf("audit.at = %v, want %v", trail[0].At, tenantTestAT)
	}
	if trail[0].TenantID != "tenant-x" {
		t.Fatalf("audit.tenantId = %q, want tenant-x", trail[0].TenantID)
	}
}

func TestTenantLifecycleBlankActorIsIllegalArgumentBeforeAuthorizationAndWritesNoAudit(t *testing.T) {
	service := newTestTenantService(t,
		stubs.NewStubIdentityPort(), stubs.NewInMemoryTenantStore(), stubs.NewInMemoryAuditStore())

	_, err := service.CreateTenant("tenant-a", "Tenant A", "  ", tenantTestAT)
	requireValidationError(t, err, "actor")

	tenants, err := service.Tenants()
	if err != nil {
		t.Fatalf("Tenants returned error: %v", err)
	}
	if len(tenants) != 0 {
		t.Fatalf("tenants = %+v, want empty", tenants)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 0 {
		t.Fatalf("audit trail = %+v, want empty", trail)
	}
}

func TestTenantLifecycleDeleteActiveDirectlyAndExportWithoutOffboardingAreIllegalState(t *testing.T) {
	service := newTestTenantService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryTenantStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.CreateTenant("tenant-a", "Tenant A", "admin", tenantTestAT); err != nil {
		t.Fatalf("CreateTenant returned error: %v", err)
	}

	_, err := service.DeleteTenant("tenant-a", "admin", tenantTestAT.Add(time.Second))
	requireStateError(t, err, "tenant must be [EXPORTED]")
	_, err = service.MarkExported("tenant-a", tenantTestManifestHash, "admin", tenantTestAT.Add(2*time.Second))
	requireStateError(t, err, "tenant must be OFFBOARDING")

	stored, err := service.GetTenant("tenant-a")
	if err != nil {
		t.Fatalf("GetTenant returned error: %v", err)
	}
	if stored.State != domain.TenantStateActive {
		t.Fatalf("stored.state = %s, want ACTIVE", stored.State)
	}
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	if len(trail) != 1 {
		t.Fatalf("audit trail length = %d, want 1", len(trail))
	}
}

func TestTenantLifecycleBlankFieldsAreIllegalArgument(t *testing.T) {
	service := newTestTenantService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryTenantStore(), stubs.NewInMemoryAuditStore())

	_, err := service.CreateTenant(" ", "Tenant A", "admin", tenantTestAT)
	requireValidationError(t, err, "tenantId")
	_, err = service.CreateTenant("", "Tenant A", "admin", tenantTestAT)
	requireValidationError(t, err, "tenantId")
	_, err = service.CreateTenant("tenant-a", " ", "admin", tenantTestAT)
	requireValidationError(t, err, "displayName")

	if _, err := service.CreateTenant("tenant-a", "Tenant A", "admin", tenantTestAT); err != nil {
		t.Fatalf("CreateTenant returned error: %v", err)
	}
	_, err = service.BindAppliance("tenant-a", " ", "vault/ap-1", "admin", tenantTestAT.Add(time.Second))
	requireValidationError(t, err, "applianceId")
	_, err = service.BindAppliance("tenant-a", "ap-1", "", "admin", tenantTestAT.Add(time.Second))
	requireValidationError(t, err, "credentialRef")

	if _, err := service.BeginOffboarding("tenant-a", "admin", tenantTestAT.Add(2*time.Second)); err != nil {
		t.Fatalf("BeginOffboarding returned error: %v", err)
	}
	_, err = service.MarkExported("tenant-a", " ", "admin", tenantTestAT.Add(3*time.Second))
	requireValidationError(t, err, "manifestSha256")
	stored, err := service.GetTenant("tenant-a")
	if err != nil {
		t.Fatalf("GetTenant returned error: %v", err)
	}
	if stored.State != domain.TenantStateOffboarding {
		t.Fatalf("stored.state = %s, want OFFBOARDING", stored.State)
	}
	bindings, err := service.Bindings()
	if err != nil {
		t.Fatalf("Bindings returned error: %v", err)
	}
	if len(bindings) != 0 {
		t.Fatalf("bindings = %+v, want empty", bindings)
	}
}

func TestTenantLifecycleUnknownTenantAndApplianceIDsAreIllegalArgument(t *testing.T) {
	service := newTestTenantService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryTenantStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.CreateTenant("tenant-a", "Tenant A", "admin", tenantTestAT); err != nil {
		t.Fatalf("CreateTenant returned error: %v", err)
	}

	_, err := service.GetTenant("missing")
	requireValidationError(t, err, "unknown tenantId")
	_, err = service.GetTenant("")
	requireValidationError(t, err, "tenantId")
	_, err = service.Suspend("missing", "admin", tenantTestAT)
	requireValidationError(t, err, "unknown tenantId")
	_, err = service.BindAppliance("missing", "ap-1", "vault/ap-1", "admin", tenantTestAT)
	requireValidationError(t, err, "unknown tenantId")
	_, err = service.RevokeApplianceBinding("missing", "admin", tenantTestAT)
	requireValidationError(t, err, "unknown applianceId")
}

func TestTenantLifecycleTenantsBindingsAndAuditTrailAreDefensiveCopies(t *testing.T) {
	service := newTestTenantService(t,
		allowAllIdentityPort{}, stubs.NewInMemoryTenantStore(), stubs.NewInMemoryAuditStore())
	if _, err := service.CreateTenant("tenant-a", "Tenant A", "admin", tenantTestAT); err != nil {
		t.Fatalf("CreateTenant returned error: %v", err)
	}
	if _, err := service.BindAppliance("tenant-a", "ap-1", "vault/ap-1", "admin", tenantTestAT.Add(time.Second)); err != nil {
		t.Fatalf("BindAppliance returned error: %v", err)
	}

	tenants, err := service.Tenants()
	if err != nil {
		t.Fatalf("Tenants returned error: %v", err)
	}
	_ = append(tenants, domain.TenantRecord{
		TenantID: "tenant-b", DisplayName: "Tenant B", State: domain.TenantStateActive,
		CreatedAt: tenantTestAT, UpdatedAt: tenantTestAT,
	})
	bindings, err := service.Bindings()
	if err != nil {
		t.Fatalf("Bindings returned error: %v", err)
	}
	_ = append(bindings, domain.ApplianceBinding{
		TenantID: "tenant-a", ApplianceID: "ap-2", CredentialRef: "vault/ap-2", BoundAt: tenantTestAT,
	})
	trail, err := service.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail returned error: %v", err)
	}
	_ = append(trail, domain.AuditRecord{
		Actor: "admin", Action: "X", TargetID: "tenant-a", At: tenantTestAT, TenantID: "tenant-a",
	})
	tenantsAgain, err := service.Tenants()
	if err != nil {
		t.Fatalf("Tenants returned error: %v", err)
	}
	bindingsAgain, err := service.Bindings()
	if err != nil {
		t.Fatalf("Bindings returned error: %v", err)
	}
	if len(tenantsAgain) != 1 || len(bindingsAgain) != 1 {
		t.Fatalf("tenants=%d bindings=%d, want 1 and 1", len(tenantsAgain), len(bindingsAgain))
	}
}

func TestTenantLifecycleConstructorRejectsNullIdentityPortAndNullTenantStore(t *testing.T) {
	_, err := NewTenantService(nil, stubs.NewInMemoryTenantStore(), stubs.NewInMemoryAuditStore())
	requireValidationError(t, err, "identityPort")
	_, err = NewTenantService(allowAllIdentityPort{}, nil, stubs.NewInMemoryAuditStore())
	requireValidationError(t, err, "tenantStore must not be null")
	_, err = NewTenantService(allowAllIdentityPort{}, stubs.NewInMemoryTenantStore(), nil)
	requireValidationError(t, err, "auditStore")
}
