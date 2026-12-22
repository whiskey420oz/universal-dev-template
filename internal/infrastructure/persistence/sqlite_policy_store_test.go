package persistence

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"aegis-core/internal/application"
	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/stubs"
)

// SQLite policy store: field round-trip keyed by (tenantId, policyId,
// version), version listing in insertion order across interleaved
// tenants/policies, upsert-in-place, fail-closed blank lookups,
// deployed/rollback-target persistence, close/reopen persistence, and the
// deployed policy plus rollback target and the audit trail surviving a
// PolicyLifecycleService restart.

func testPolicy(tenantID, policyID, version string, state domain.PolicyState) domain.Policy {
	return domain.Policy{
		PolicyID: policyID,
		Version:  version,
		Action:   "BLOCK",
		State:    state,
		TenantID: tenantID,
	}
}

func approveTestPolicy(t *testing.T, service *application.PolicyLifecycleService, policyID, version string, offset time.Duration) {
	t.Helper()
	draft := testPolicy("tenant-a", policyID, version, domain.PolicyStateDraft)
	if _, err := service.Propose(&draft, "analyst", testAT.Add(offset)); err != nil {
		t.Fatalf("Propose(%s): %v", policyID, err)
	}
	if _, err := service.Review(policyID, "analyst", testAT.Add(offset+time.Second)); err != nil {
		t.Fatalf("Review(%s): %v", policyID, err)
	}
	if _, err := service.Approve(policyID, "security-admin", testAT.Add(offset+2*time.Second)); err != nil {
		t.Fatalf("Approve(%s): %v", policyID, err)
	}
}

func TestSQLitePolicyStoreSaveAndFindRoundTripAllFields(t *testing.T) {
	maximal := domain.Policy{
		PolicyID:     "policy-1",
		Version:      "1.0",
		Action:       "BLOCK",
		IndicatorRef: "indicator-1",
		State:        domain.PolicyStateSuperseded,
		TenantID:     "tenant-a",
	}
	minimal := domain.Policy{PolicyID: "policy-2", Version: "0.1", TenantID: "tenant-b"}
	store, err := NewSQLitePolicyStore(filepath.Join(t.TempDir(), "policies.db"))
	if err != nil {
		t.Fatalf("NewSQLitePolicyStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if stored, err := store.Save(maximal); err != nil || !reflect.DeepEqual(stored, maximal) {
		t.Fatalf("Save(maximal) = %+v, %v", stored, err)
	}
	if stored, err := store.Save(minimal); err != nil || !reflect.DeepEqual(stored, minimal) {
		t.Fatalf("Save(minimal) = %+v, %v", stored, err)
	}
	found, ok, err := store.Find("tenant-a", "policy-1", "1.0")
	if err != nil || !ok || !reflect.DeepEqual(found, maximal) {
		t.Fatalf("Find = %+v, %v, %v; want %+v", found, ok, err, maximal)
	}
	if found.PolicyID != "policy-1" || found.Version != "1.0" || found.Action != "BLOCK" ||
		found.IndicatorRef != "indicator-1" || found.State != domain.PolicyStateSuperseded ||
		found.TenantID != "tenant-a" {
		t.Errorf("policy fields = %+v", found)
	}
	if foundMinimal, ok, err := store.Find("tenant-b", "policy-2", "0.1"); err != nil || !ok || !reflect.DeepEqual(foundMinimal, minimal) {
		t.Errorf("Find(minimal) = %+v, %v, %v", foundMinimal, ok, err)
	}
	if _, ok, err := store.Find("tenant-a", "policy-1", "9.9"); err != nil || ok {
		t.Errorf("Find(unknown version) = ok %v, %v", ok, err)
	}
	if _, ok, err := store.Find("tenant-b", "policy-1", "1.0"); err != nil || ok {
		t.Errorf("Find(cross tenant) = ok %v, %v", ok, err)
	}
}

func TestSQLitePolicyStoreListVersionsKeepsInsertionOrder(t *testing.T) {
	tenantAV1 := testPolicy("tenant-a", "policy-1", "1.0", domain.PolicyStateDraft)
	tenantBV1 := testPolicy("tenant-b", "policy-1", "1.0", domain.PolicyStateDraft)
	tenantAV2 := testPolicy("tenant-a", "policy-1", "2.0", domain.PolicyStateDraft)
	tenantAOther := testPolicy("tenant-a", "policy-2", "1.0", domain.PolicyStateDraft)
	tenantBV2 := testPolicy("tenant-b", "policy-1", "2.0", domain.PolicyStateDraft)
	store, err := NewSQLitePolicyStore(filepath.Join(t.TempDir(), "policies.db"))
	if err != nil {
		t.Fatalf("NewSQLitePolicyStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	for _, policy := range []domain.Policy{tenantAV1, tenantBV1, tenantAV2, tenantAOther, tenantBV2} {
		if _, err := store.Save(policy); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}
	if got, err := store.ListVersions("tenant-a", "policy-1"); err != nil || !reflect.DeepEqual(got, []domain.Policy{tenantAV1, tenantAV2}) {
		t.Errorf("ListVersions(tenant-a, policy-1) = %+v, %v", got, err)
	}
	if got, err := store.ListVersions("tenant-b", "policy-1"); err != nil || !reflect.DeepEqual(got, []domain.Policy{tenantBV1, tenantBV2}) {
		t.Errorf("ListVersions(tenant-b, policy-1) = %+v, %v", got, err)
	}
	if got, err := store.ListVersions("tenant-a", "policy-2"); err != nil || !reflect.DeepEqual(got, []domain.Policy{tenantAOther}) {
		t.Errorf("ListVersions(tenant-a, policy-2) = %+v, %v", got, err)
	}
	if got, err := store.ListVersions("tenant-b", "policy-2"); err != nil || len(got) != 0 {
		t.Errorf("ListVersions(tenant-b, policy-2) = %+v, %v", got, err)
	}
	if got, ok, err := store.FindByPolicyID("policy-1"); err != nil || !ok || !reflect.DeepEqual(got, tenantAV1) {
		t.Errorf("FindByPolicyID(policy-1) = %+v, %v, %v", got, ok, err)
	}
	if got, ok, err := store.FindByPolicyID("policy-2"); err != nil || !ok || !reflect.DeepEqual(got, tenantAOther) {
		t.Errorf("FindByPolicyID(policy-2) = %+v, %v, %v", got, ok, err)
	}
}

func TestSQLitePolicyStoreSaveReplacesExistingRecordInPlace(t *testing.T) {
	version1 := testPolicy("tenant-a", "policy-1", "1.0", domain.PolicyStateDraft)
	version2 := testPolicy("tenant-a", "policy-1", "2.0", domain.PolicyStateDraft)
	store, err := NewSQLitePolicyStore(filepath.Join(t.TempDir(), "policies.db"))
	if err != nil {
		t.Fatalf("NewSQLitePolicyStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	for _, policy := range []domain.Policy{version1, version2} {
		if _, err := store.Save(policy); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}
	version1InReview := version1.WithState(domain.PolicyStateInReview)
	if stored, err := store.Save(version1InReview); err != nil || !reflect.DeepEqual(stored, version1InReview) {
		t.Fatalf("Save(in review) = %+v, %v", stored, err)
	}
	if found, _, _ := store.Find("tenant-a", "policy-1", "1.0"); !reflect.DeepEqual(found, version1InReview) {
		t.Errorf("Find = %+v, want %+v", found, version1InReview)
	}
	if got, _ := store.ListVersions("tenant-a", "policy-1"); !reflect.DeepEqual(got, []domain.Policy{version1InReview, version2}) {
		t.Errorf("ListVersions = %+v", got)
	}
}

func TestSQLitePolicyStoreBlankComponentsFailClosed(t *testing.T) {
	stored := testPolicy("tenant-a", "policy-1", "1.0", domain.PolicyStateDraft)
	store, err := NewSQLitePolicyStore(filepath.Join(t.TempDir(), "policies.db"))
	if err != nil {
		t.Fatalf("NewSQLitePolicyStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if _, err := store.Save(stored); err != nil {
		t.Fatalf("Save: %v", err)
	}
	for _, tc := range []struct{ tenant, policy, version string }{
		{"", "policy-1", "1.0"},
		{" ", "policy-1", "1.0"},
		{"tenant-a", "", "1.0"},
		{"tenant-a", " ", "1.0"},
		{"tenant-a", "policy-1", ""},
		{"tenant-a", "policy-1", " "},
	} {
		if _, ok, err := store.Find(tc.tenant, tc.policy, tc.version); err != nil || ok {
			t.Errorf("Find(%q,%q,%q) = ok %v, %v", tc.tenant, tc.policy, tc.version, ok, err)
		}
	}
	for _, tc := range []struct{ tenant, policy string }{{"", "policy-1"}, {" ", "policy-1"}, {"tenant-a", ""}, {"tenant-a", " "}} {
		if got, err := store.ListVersions(tc.tenant, tc.policy); err != nil || len(got) != 0 {
			t.Errorf("ListVersions(%q,%q) = %+v, %v", tc.tenant, tc.policy, got, err)
		}
	}
	for _, policyID := range []string{"", " ", "missing"} {
		if _, ok, err := store.FindByPolicyID(policyID); err != nil || ok {
			t.Errorf("FindByPolicyID(%q) = ok %v, %v", policyID, ok, err)
		}
	}
	for _, tenantID := range []string{"", " "} {
		if _, ok, err := store.FindDeployedByTenant(tenantID); err != nil || ok {
			t.Errorf("FindDeployedByTenant(%q) = ok %v, %v", tenantID, ok, err)
		}
	}
	if found, _, _ := store.Find("tenant-a", "policy-1", "1.0"); !reflect.DeepEqual(found, stored) {
		t.Errorf("stored record changed: %+v", found)
	}
	for _, record := range []domain.Policy{
		testPolicy(" ", "policy-2", "1.0", domain.PolicyStateDraft),
		testPolicy("tenant-a", "", "1.0", domain.PolicyStateDraft),
		testPolicy("tenant-a", "policy-2", "", domain.PolicyStateDraft),
	} {
		_, err := store.Save(record)
		requireValidationError(t, err, "Save(blank key)")
	}
}

func TestSQLitePolicyStoreDeployedRecordAndRollbackTarget(t *testing.T) {
	superseded := testPolicy("tenant-a", "policy-1", "1.0", domain.PolicyStateSuperseded)
	deployed := testPolicy("tenant-a", "policy-2", "2.0", domain.PolicyStateDeployed)
	store, err := NewSQLitePolicyStore(filepath.Join(t.TempDir(), "policies.db"))
	if err != nil {
		t.Fatalf("NewSQLitePolicyStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	if _, ok, err := store.FindDeployed(); err != nil || ok {
		t.Errorf("initial FindDeployed = ok %v, %v", ok, err)
	}
	if _, ok, err := store.FindDeployedByTenant("tenant-a"); err != nil || ok {
		t.Errorf("initial FindDeployedByTenant = ok %v, %v", ok, err)
	}
	if target, err := store.FindRollbackTargetID(); err != nil || target != "" {
		t.Errorf("initial FindRollbackTargetID = %q, %v", target, err)
	}
	for _, policy := range []domain.Policy{superseded, deployed} {
		if _, err := store.Save(policy); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}
	if err := store.SaveRollbackTargetID("policy-1"); err != nil {
		t.Fatalf("SaveRollbackTargetID: %v", err)
	}
	if got, ok, err := store.FindDeployed(); err != nil || !ok || !reflect.DeepEqual(got, deployed) {
		t.Errorf("FindDeployed = %+v, %v, %v", got, ok, err)
	}
	if got, ok, err := store.FindDeployedByTenant("tenant-a"); err != nil || !ok || !reflect.DeepEqual(got, deployed) {
		t.Errorf("FindDeployedByTenant = %+v, %v, %v", got, ok, err)
	}
	if _, ok, err := store.FindDeployedByTenant("tenant-b"); err != nil || ok {
		t.Errorf("FindDeployedByTenant(tenant-b) = ok %v, %v", ok, err)
	}
	if target, err := store.FindRollbackTargetID(); err != nil || target != "policy-1" {
		t.Errorf("FindRollbackTargetID = %q, %v", target, err)
	}
	if err := store.SaveRollbackTargetID("policy-2"); err != nil {
		t.Fatalf("SaveRollbackTargetID: %v", err)
	}
	if target, _ := store.FindRollbackTargetID(); target != "policy-2" {
		t.Errorf("FindRollbackTargetID = %q, want policy-2", target)
	}
	if err := store.SaveRollbackTargetID(""); err != nil {
		t.Fatalf("SaveRollbackTargetID(clear): %v", err)
	}
	if target, _ := store.FindRollbackTargetID(); target != "" {
		t.Errorf("FindRollbackTargetID after clear = %q, want empty", target)
	}
	if err := store.SaveRollbackTargetID(" "); err != nil {
		t.Fatalf("SaveRollbackTargetID(space): %v", err)
	}
	if target, _ := store.FindRollbackTargetID(); target != "" {
		t.Errorf("FindRollbackTargetID after space = %q, want empty", target)
	}
}

func TestSQLitePolicyStoreSingleDeployedInvariant(t *testing.T) {
	store, err := NewSQLitePolicyStore(filepath.Join(t.TempDir(), "policies.db"))
	if err != nil {
		t.Fatalf("NewSQLitePolicyStore: %v", err)
	}
	defer func() { _ = store.Close() }()
	first := testPolicy("tenant-a", "policy-1", "1.0", domain.PolicyStateDeployed)
	if _, err := store.Save(first); err != nil {
		t.Fatalf("Save(first deployed): %v", err)
	}
	second := testPolicy("tenant-a", "policy-2", "2.0", domain.PolicyStateDeployed)
	_, err = store.Save(second)
	requireStateError(t, err, "second DEPLOYED policy")
	if got, ok, _ := store.FindDeployed(); !ok || got.PolicyID != "policy-1" {
		t.Errorf("FindDeployed = %+v, %v", got, ok)
	}
	if got, ok, _ := store.Find("tenant-a", "policy-2", "2.0"); ok {
		t.Errorf("rejected second DEPLOYED was stored: %+v", got)
	}
}

func TestSQLitePolicyStoreCloseAndReopenPreservesState(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "policies.db")
	draft := testPolicy("tenant-a", "policy-1", "1.0", domain.PolicyStateDraft)
	deployed := testPolicy("tenant-a", "policy-2", "2.0", domain.PolicyStateDeployed)
	first, err := NewSQLitePolicyStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLitePolicyStore: %v", err)
	}
	for _, policy := range []domain.Policy{draft, deployed} {
		if _, err := first.Save(policy); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}
	if err := first.SaveRollbackTargetID("policy-1"); err != nil {
		t.Fatalf("SaveRollbackTargetID: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	reopened, err := NewSQLitePolicyStore(dbFile)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	if got, err := reopened.ListVersions("tenant-a", "policy-1"); err != nil || !reflect.DeepEqual(got, []domain.Policy{draft}) {
		t.Errorf("ListVersions after reopen = %+v, %v", got, err)
	}
	if got, ok, err := reopened.FindDeployed(); err != nil || !ok || !reflect.DeepEqual(got, deployed) {
		t.Errorf("FindDeployed after reopen = %+v, %v, %v", got, ok, err)
	}
	if target, err := reopened.FindRollbackTargetID(); err != nil || target != "policy-1" {
		t.Errorf("FindRollbackTargetID after reopen = %q, %v", target, err)
	}
}

func TestSQLitePolicyDeployedAndRollbackSurviveServiceRestart(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "nested", "policies.db")
	auditDbFile := filepath.Join(dir, "nested", "policy-audit.db")
	firstStore, err := NewSQLitePolicyStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLitePolicyStore: %v", err)
	}
	firstAuditStore, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "policy")
	if err != nil {
		t.Fatalf("NewSQLiteAuditStoreWithNamespace: %v", err)
	}
	firstService, err := application.NewPolicyLifecycleService(allowAllIdentityPort{}, firstStore, firstAuditStore)
	if err != nil {
		t.Fatalf("NewPolicyLifecycleService: %v", err)
	}
	approveTestPolicy(t, firstService, "policy-1", "1.0", 0)
	if _, err := firstService.Deploy("policy-1", "security-admin", testAT.Add(3*time.Second)); err != nil {
		t.Fatalf("Deploy(policy-1): %v", err)
	}
	approveTestPolicy(t, firstService, "policy-2", "2.0", 10*time.Second)
	if _, err := firstService.Deploy("policy-2", "security-admin", testAT.Add(13*time.Second)); err != nil {
		t.Fatalf("Deploy(policy-2): %v", err)
	}
	trailBeforeRestart, err := firstService.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail: %v", err)
	}
	_ = firstStore.Close()
	_ = firstAuditStore.Close()

	reopened, err := NewSQLitePolicyStore(dbFile)
	if err != nil {
		t.Fatalf("reopen policy store: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	reopenedAudit, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "policy")
	if err != nil {
		t.Fatalf("reopen audit store: %v", err)
	}
	defer func() { _ = reopenedAudit.Close() }()
	secondService, err := application.NewPolicyLifecycleService(allowAllIdentityPort{}, reopened, reopenedAudit)
	if err != nil {
		t.Fatalf("NewPolicyLifecycleService after restart: %v", err)
	}
	if trail, err := secondService.AuditTrail(); err != nil || !reflect.DeepEqual(trail, trailBeforeRestart) {
		t.Errorf("AuditTrail after restart = %+v, %v", trail, err)
	}
	deployed, ok, err := secondService.DeployedPolicy()
	if err != nil || !ok || deployed.PolicyID != "policy-2" || deployed.Version != "2.0" ||
		deployed.State != domain.PolicyStateDeployed || deployed.TenantID != "tenant-a" {
		t.Errorf("DeployedPolicy after restart = %+v, %v, %v", deployed, ok, err)
	}
	if got, ok, err := secondService.DeployedPolicyForTenant("tenant-a"); err != nil || !ok || got.PolicyID != "policy-2" {
		t.Errorf("DeployedPolicyForTenant(tenant-a) = %+v, %v, %v", got, ok, err)
	}
	if _, ok, err := secondService.DeployedPolicyForTenant("tenant-b"); err != nil || ok {
		t.Errorf("DeployedPolicyForTenant(tenant-b) = ok %v, %v", ok, err)
	}
	if superseded, err := secondService.GetPolicyForTenant("policy-1", "tenant-a"); err != nil || superseded.State != domain.PolicyStateSuperseded {
		t.Errorf("GetPolicyForTenant(policy-1) = %+v, %v", superseded, err)
	}
	restored, err := secondService.Rollback("security-admin", testAT.Add(20*time.Second))
	if err != nil || restored.PolicyID != "policy-1" {
		t.Fatalf("Rollback = %+v, %v", restored, err)
	}
	if policy1, err := secondService.GetPolicy("policy-1"); err != nil || policy1.State != domain.PolicyStateDeployed {
		t.Errorf("policy-1 after rollback = %+v, %v", policy1, err)
	}
	if policy2, err := secondService.GetPolicy("policy-2"); err != nil || policy2.State != domain.PolicyStateSuperseded {
		t.Errorf("policy-2 after rollback = %+v, %v", policy2, err)
	}
	if got, _, _ := secondService.DeployedPolicy(); got.PolicyID != "policy-1" {
		t.Errorf("DeployedPolicy after rollback = %+v", got)
	}
	again, err := secondService.Rollback("security-admin", testAT.Add(21*time.Second))
	if err != nil || again.PolicyID != "policy-2" {
		t.Fatalf("second Rollback = %+v, %v", again, err)
	}
	if policy2, err := secondService.GetPolicy("policy-2"); err != nil || policy2.State != domain.PolicyStateDeployed {
		t.Errorf("policy-2 after second rollback = %+v, %v", policy2, err)
	}
}

func TestSQLitePolicyStoreRejectsBlankDBFileAndNilServiceDependencies(t *testing.T) {
	if _, err := NewSQLitePolicyStore(""); err == nil || err.Error() != "dbFile must not be null" {
		t.Errorf("NewSQLitePolicyStore(\"\") error = %v, want dbFile must not be null", err)
	}
	if _, err := application.NewPolicyLifecycleService(nil, stubs.NewInMemoryPolicyStore(), stubs.NewInMemoryAuditStore()); err == nil {
		t.Error("NewPolicyLifecycleService(nil identity) succeeded")
	}
	if _, err := application.NewPolicyLifecycleService(allowAllIdentityPort{}, nil, stubs.NewInMemoryAuditStore()); err == nil {
		t.Error("NewPolicyLifecycleService(nil policy store) succeeded")
	}
	if _, err := application.NewPolicyLifecycleService(allowAllIdentityPort{}, stubs.NewInMemoryPolicyStore(), nil); err == nil {
		t.Error("NewPolicyLifecycleService(nil audit store) succeeded")
	}
}
