package persistence

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"aegis-core/internal/application"
	"aegis-core/internal/domain"
)

// SQLite tenant store: field round-trip for tenants and bindings,
// insert-or-replace (upsert) semantics in place, fail-closed blank lookups and
// binding deletion, close/reopen persistence, and appliance-binding
// enforcement across a TenantService restart.

func maximalTenant() domain.TenantRecord {
	return domain.TenantRecord{
		TenantID:    "tenant-a",
		DisplayName: "Tenant A",
		State:       domain.TenantStateSuspended,
		CreatedAt:   time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC),
		UpdatedAt:   time.Date(2026, 12, 15, 0, 0, 1, 987654321, time.UTC),
	}
}

func maximalBinding() domain.ApplianceBinding {
	return domain.ApplianceBinding{
		TenantID:      "tenant-a",
		ApplianceID:   "ap-1",
		CredentialRef: "vault/ap-1",
		BoundAt:       time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC),
	}
}

func TestSQLiteTenantStoreSaveTenantRoundTripAllFields(t *testing.T) {
	maximal := maximalTenant()
	minimal := domain.TenantRecord{TenantID: "tenant-b"}
	store, err := NewSQLiteTenantStore(filepath.Join(t.TempDir(), "tenants.db"))
	if err != nil {
		t.Fatalf("NewSQLiteTenantStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if stored, err := store.SaveTenant(maximal); err != nil || !reflect.DeepEqual(stored, maximal) {
		t.Fatalf("SaveTenant(maximal) = %+v, %v", stored, err)
	}
	if stored, err := store.SaveTenant(minimal); err != nil || !reflect.DeepEqual(stored, minimal) {
		t.Fatalf("SaveTenant(minimal) = %+v, %v", stored, err)
	}
	found, ok, err := store.FindTenant("tenant-a")
	if err != nil || !ok || !reflect.DeepEqual(found, maximal) {
		t.Fatalf("FindTenant = %+v, %v, %v; want %+v", found, ok, err, maximal)
	}
	if found.DisplayName != "Tenant A" || found.State != domain.TenantStateSuspended ||
		!found.CreatedAt.Equal(time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC)) ||
		!found.UpdatedAt.Equal(time.Date(2026, 12, 15, 0, 0, 1, 987654321, time.UTC)) {
		t.Errorf("tenant fields = %+v", found)
	}
	if foundMinimal, ok, err := store.FindTenant("tenant-b"); err != nil || !ok || !reflect.DeepEqual(foundMinimal, minimal) {
		t.Errorf("FindTenant(tenant-b) = %+v, %v, %v", foundMinimal, ok, err)
	}
	if all, err := store.FindAllTenants(); err != nil || !reflect.DeepEqual(all, []domain.TenantRecord{maximal, minimal}) {
		t.Errorf("FindAllTenants = %+v, %v", all, err)
	}
	if _, ok, err := store.FindTenant("missing"); err != nil || ok {
		t.Errorf("FindTenant(missing) = ok %v, %v", ok, err)
	}
}

func TestSQLiteTenantStoreSaveBindingRoundTripAllFields(t *testing.T) {
	maximal := maximalBinding()
	minimal := domain.ApplianceBinding{TenantID: "tenant-b", ApplianceID: "ap-2"}
	store, err := NewSQLiteTenantStore(filepath.Join(t.TempDir(), "tenants.db"))
	if err != nil {
		t.Fatalf("NewSQLiteTenantStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if stored, err := store.SaveBinding(maximal); err != nil || !reflect.DeepEqual(stored, maximal) {
		t.Fatalf("SaveBinding(maximal) = %+v, %v", stored, err)
	}
	if stored, err := store.SaveBinding(minimal); err != nil || !reflect.DeepEqual(stored, minimal) {
		t.Fatalf("SaveBinding(minimal) = %+v, %v", stored, err)
	}
	found, ok, err := store.FindBindingByApplianceID("ap-1")
	if err != nil || !ok || !reflect.DeepEqual(found, maximal) {
		t.Fatalf("FindBindingByApplianceID = %+v, %v, %v", found, ok, err)
	}
	if found.TenantID != "tenant-a" || found.CredentialRef != "vault/ap-1" ||
		!found.BoundAt.Equal(time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC)) {
		t.Errorf("binding fields = %+v", found)
	}
	if foundMinimal, ok, err := store.FindBindingByApplianceID("ap-2"); err != nil || !ok || !reflect.DeepEqual(foundMinimal, minimal) {
		t.Errorf("FindBindingByApplianceID(ap-2) = %+v, %v, %v", foundMinimal, ok, err)
	}
	if all, err := store.FindAllBindings(); err != nil || !reflect.DeepEqual(all, []domain.ApplianceBinding{maximal, minimal}) {
		t.Errorf("FindAllBindings = %+v, %v", all, err)
	}
	if _, ok, err := store.FindBindingByApplianceID("missing"); err != nil || ok {
		t.Errorf("FindBinding(missing) = ok %v, %v", ok, err)
	}
}

func TestSQLiteTenantStoreUpsertsInPlace(t *testing.T) {
	tenantA := domain.TenantRecord{TenantID: "tenant-a", DisplayName: "Tenant A", State: domain.TenantStateActive, CreatedAt: testAT, UpdatedAt: testAT}
	tenantB := domain.TenantRecord{TenantID: "tenant-b", DisplayName: "Tenant B", State: domain.TenantStateActive, CreatedAt: testAT, UpdatedAt: testAT}
	binding1 := domain.ApplianceBinding{TenantID: "tenant-a", ApplianceID: "ap-1", CredentialRef: "vault/ap-1", BoundAt: testAT}
	binding2 := domain.ApplianceBinding{TenantID: "tenant-a", ApplianceID: "ap-2", CredentialRef: "vault/ap-2", BoundAt: testAT}
	store, err := NewSQLiteTenantStore(filepath.Join(t.TempDir(), "tenants.db"))
	if err != nil {
		t.Fatalf("NewSQLiteTenantStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	for _, tenant := range []domain.TenantRecord{tenantA, tenantB} {
		if _, err := store.SaveTenant(tenant); err != nil {
			t.Fatalf("SaveTenant: %v", err)
		}
	}
	for _, binding := range []domain.ApplianceBinding{binding1, binding2} {
		if _, err := store.SaveBinding(binding); err != nil {
			t.Fatalf("SaveBinding: %v", err)
		}
	}
	tenantASuspended := tenantA.WithState(domain.TenantStateSuspended, testAT.Add(10*time.Second))
	if stored, err := store.SaveTenant(tenantASuspended); err != nil || !reflect.DeepEqual(stored, tenantASuspended) {
		t.Fatalf("SaveTenant(updated) = %+v, %v", stored, err)
	}
	if found, _, _ := store.FindTenant("tenant-a"); !reflect.DeepEqual(found, tenantASuspended) {
		t.Errorf("FindTenant = %+v, want %+v", found, tenantASuspended)
	}
	if all, _ := store.FindAllTenants(); !reflect.DeepEqual(all, []domain.TenantRecord{tenantASuspended, tenantB}) {
		t.Errorf("FindAllTenants = %+v", all)
	}
	binding1Replaced := domain.ApplianceBinding{TenantID: "tenant-b", ApplianceID: "ap-1", CredentialRef: "vault/ap-1-new", BoundAt: testAT.Add(11 * time.Second)}
	if stored, err := store.SaveBinding(binding1Replaced); err != nil || !reflect.DeepEqual(stored, binding1Replaced) {
		t.Fatalf("SaveBinding(updated) = %+v, %v", stored, err)
	}
	if found, _, _ := store.FindBindingByApplianceID("ap-1"); !reflect.DeepEqual(found, binding1Replaced) {
		t.Errorf("FindBindingByApplianceID = %+v, want %+v", found, binding1Replaced)
	}
	if all, _ := store.FindAllBindings(); !reflect.DeepEqual(all, []domain.ApplianceBinding{binding1Replaced, binding2}) {
		t.Errorf("FindAllBindings = %+v", all)
	}
}

func TestSQLiteTenantStoreBlankLookupsFailClosedAndDeleteRemoves(t *testing.T) {
	tenant := domain.TenantRecord{TenantID: "tenant-a", DisplayName: "Tenant A", State: domain.TenantStateActive, CreatedAt: testAT, UpdatedAt: testAT}
	binding := domain.ApplianceBinding{TenantID: "tenant-a", ApplianceID: "ap-1", CredentialRef: "vault/ap-1", BoundAt: testAT}
	store, err := NewSQLiteTenantStore(filepath.Join(t.TempDir(), "tenants.db"))
	if err != nil {
		t.Fatalf("NewSQLiteTenantStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if _, err := store.SaveTenant(tenant); err != nil {
		t.Fatalf("SaveTenant: %v", err)
	}
	if _, err := store.SaveBinding(binding); err != nil {
		t.Fatalf("SaveBinding: %v", err)
	}
	for _, id := range []string{"", " "} {
		if _, ok, err := store.FindTenant(id); err != nil || ok {
			t.Errorf("FindTenant(%q) = ok %v, %v", id, ok, err)
		}
		if _, ok, err := store.FindBindingByApplianceID(id); err != nil || ok {
			t.Errorf("FindBindingByApplianceID(%q) = ok %v, %v", id, ok, err)
		}
		if _, ok, err := store.DeleteBinding(id); err != nil || ok {
			t.Errorf("DeleteBinding(%q) = ok %v, %v", id, ok, err)
		}
	}
	if _, ok, err := store.DeleteBinding("missing"); err != nil || ok {
		t.Errorf("DeleteBinding(missing) = ok %v, %v", ok, err)
	}
	if found, ok, _ := store.FindBindingByApplianceID("ap-1"); !ok || !reflect.DeepEqual(found, binding) {
		t.Errorf("binding should be untouched: %+v, %v", found, ok)
	}
	deleted, ok, err := store.DeleteBinding("ap-1")
	if err != nil || !ok || !reflect.DeepEqual(deleted, binding) {
		t.Fatalf("DeleteBinding(ap-1) = %+v, %v, %v", deleted, ok, err)
	}
	if _, ok, _ := store.FindBindingByApplianceID("ap-1"); ok {
		t.Error("binding still found after delete")
	}
	if _, ok, _ := store.DeleteBinding("ap-1"); ok {
		t.Error("second delete reported a binding")
	}
	if all, _ := store.FindAllBindings(); len(all) != 0 {
		t.Errorf("FindAllBindings after delete = %+v", all)
	}
	other := domain.ApplianceBinding{TenantID: "tenant-a", ApplianceID: "ap-2", CredentialRef: "vault/ap-2", BoundAt: testAT}
	rebound := domain.ApplianceBinding{TenantID: "tenant-a", ApplianceID: "ap-1", CredentialRef: "vault/ap-1", BoundAt: testAT}
	if _, err := store.SaveBinding(other); err != nil {
		t.Fatalf("SaveBinding(other): %v", err)
	}
	if _, err := store.SaveBinding(rebound); err != nil {
		t.Fatalf("SaveBinding(rebound): %v", err)
	}
	if all, _ := store.FindAllBindings(); !reflect.DeepEqual(all, []domain.ApplianceBinding{other, rebound}) {
		t.Errorf("FindAllBindings after re-save = %+v", all)
	}
}

func TestSQLiteTenantStoreCloseAndReopenPreservesTenantsAndBindings(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "tenants.db")
	tenant := maximalTenant()
	binding := maximalBinding()
	first, err := NewSQLiteTenantStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteTenantStore: %v", err)
	}
	if _, err := first.SaveTenant(tenant); err != nil {
		t.Fatalf("SaveTenant: %v", err)
	}
	if _, err := first.SaveBinding(binding); err != nil {
		t.Fatalf("SaveBinding: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	reopened, err := NewSQLiteTenantStore(dbFile)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	if found, ok, err := reopened.FindTenant("tenant-a"); err != nil || !ok || !reflect.DeepEqual(found, tenant) {
		t.Errorf("FindTenant after reopen = %+v, %v, %v", found, ok, err)
	}
	if found, ok, err := reopened.FindBindingByApplianceID("ap-1"); err != nil || !ok || !reflect.DeepEqual(found, binding) {
		t.Errorf("FindBinding after reopen = %+v, %v, %v", found, ok, err)
	}
	if all, err := reopened.FindAllTenants(); err != nil || !reflect.DeepEqual(all, []domain.TenantRecord{tenant}) {
		t.Errorf("FindAllTenants after reopen = %+v, %v", all, err)
	}
	if all, err := reopened.FindAllBindings(); err != nil || !reflect.DeepEqual(all, []domain.ApplianceBinding{binding}) {
		t.Errorf("FindAllBindings after reopen = %+v, %v", all, err)
	}
}

func TestSQLiteTenantBindingSurvivesServiceRestartAndStaysEnforced(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "nested", "tenants.db")
	auditDbFile := filepath.Join(dir, "nested", "tenant-audit.db")
	firstStore, err := NewSQLiteTenantStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteTenantStore: %v", err)
	}
	firstAuditStore, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "tenant")
	if err != nil {
		t.Fatalf("NewSQLiteAuditStoreWithNamespace: %v", err)
	}
	firstService, err := application.NewTenantService(allowAllIdentityPort{}, firstStore, firstAuditStore)
	if err != nil {
		t.Fatalf("NewTenantService: %v", err)
	}
	createdA, err := firstService.CreateTenant("tenant-a", "Tenant A", "admin", testAT)
	if err != nil {
		t.Fatalf("CreateTenant(tenant-a): %v", err)
	}
	createdB, err := firstService.CreateTenant("tenant-b", "Tenant B", "admin", testAT.Add(time.Second))
	if err != nil {
		t.Fatalf("CreateTenant(tenant-b): %v", err)
	}
	binding, err := firstService.BindAppliance("tenant-a", "ap-1", "vault/ap-1", "admin", testAT.Add(2*time.Second))
	if err != nil {
		t.Fatalf("BindAppliance: %v", err)
	}
	trailBeforeRestart, err := firstService.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail: %v", err)
	}
	_ = firstStore.Close()
	_ = firstAuditStore.Close()

	reopened, err := NewSQLiteTenantStore(dbFile)
	if err != nil {
		t.Fatalf("reopen tenant store: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	reopenedAudit, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "tenant")
	if err != nil {
		t.Fatalf("reopen audit store: %v", err)
	}
	defer func() { _ = reopenedAudit.Close() }()
	secondService, err := application.NewTenantService(allowAllIdentityPort{}, reopened, reopenedAudit)
	if err != nil {
		t.Fatalf("NewTenantService after restart: %v", err)
	}
	if trail, err := secondService.AuditTrail(); err != nil || !reflect.DeepEqual(trail, trailBeforeRestart) {
		t.Errorf("AuditTrail after restart = %+v, %v", trail, err)
	}
	if got, err := secondService.GetTenant("tenant-a"); err != nil || !reflect.DeepEqual(got, createdA) {
		t.Errorf("GetTenant = %+v, %v; want %+v", got, err, createdA)
	}
	if all, err := secondService.Tenants(); err != nil || !reflect.DeepEqual(all, []domain.TenantRecord{createdA, createdB}) {
		t.Errorf("Tenants = %+v, %v", all, err)
	}
	if all, err := secondService.Bindings(); err != nil || !reflect.DeepEqual(all, []domain.ApplianceBinding{binding}) {
		t.Errorf("Bindings = %+v, %v", all, err)
	}
	_, err = secondService.BindAppliance("tenant-b", "ap-1", "vault/ap-1", "admin", testAT.Add(3*time.Second))
	requireStateError(t, err, "rebind across restart")
	if err.Error() != "appliance already bound: ap-1" {
		t.Errorf("error = %q, want appliance already bound: ap-1", err.Error())
	}
	if all, _ := secondService.Bindings(); !reflect.DeepEqual(all, []domain.ApplianceBinding{binding}) {
		t.Errorf("Bindings after rejected rebind = %+v", all)
	}
	revoked, err := secondService.RevokeApplianceBinding("ap-1", "admin", testAT.Add(4*time.Second))
	if err != nil || !reflect.DeepEqual(revoked, binding) {
		t.Errorf("RevokeApplianceBinding = %+v, %v; want %+v", revoked, err, binding)
	}
	rebound, err := secondService.BindAppliance("tenant-b", "ap-1", "vault/ap-1", "admin", testAT.Add(5*time.Second))
	if err != nil || rebound.TenantID != "tenant-b" {
		t.Errorf("BindAppliance after revoke = %+v, %v", rebound, err)
	}
	if all, _ := secondService.Bindings(); !reflect.DeepEqual(all, []domain.ApplianceBinding{rebound}) {
		t.Errorf("Bindings after rebound = %+v", all)
	}
}

func TestSQLiteTenantStoreRejectsBlankDBFile(t *testing.T) {
	_, err := NewSQLiteTenantStore("")
	if err == nil || err.Error() != "dbFile must not be null" {
		t.Fatalf("error = %v, want dbFile must not be null", err)
	}
}
