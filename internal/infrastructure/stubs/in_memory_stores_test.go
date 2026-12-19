package stubs

import (
	"reflect"
	"testing"

	"aegis-core/internal/domain"
)

func TestInMemoryPolicyStoreSaveValidatesKeysAndPreservesInsertionOrder(t *testing.T) {
	store := NewInMemoryPolicyStore()

	if _, err := store.Save(domain.Policy{PolicyID: "p", Version: "1", TenantID: " "}); !domain.IsValidationError(err) {
		t.Fatalf("Save(blank tenant) error = %v, want ValidationError", err)
	}
	if _, err := store.Save(domain.Policy{PolicyID: " ", Version: "1", TenantID: "t"}); !domain.IsValidationError(err) {
		t.Fatalf("Save(blank policyId) error = %v, want ValidationError", err)
	}
	if _, err := store.Save(domain.Policy{PolicyID: "p", Version: "", TenantID: "t"}); !domain.IsValidationError(err) {
		t.Fatalf("Save(blank version) error = %v, want ValidationError", err)
	}

	v1 := domain.Policy{PolicyID: "policy-1", Version: "1", TenantID: "tenant-a", State: domain.PolicyStateDraft}
	v2 := domain.Policy{PolicyID: "policy-1", Version: "2", TenantID: "tenant-a", State: domain.PolicyStateApproved}
	otherTenant := domain.Policy{PolicyID: "policy-1", Version: "1", TenantID: "tenant-b", State: domain.PolicyStateDraft}
	for _, record := range []domain.Policy{v1, v2, otherTenant} {
		if _, err := store.Save(record); err != nil {
			t.Fatalf("Save(%+v) error: %v", record, err)
		}
	}

	versions, err := store.ListVersions("tenant-a", "policy-1")
	if err != nil {
		t.Fatalf("ListVersions error: %v", err)
	}
	if !reflect.DeepEqual(versions, []domain.Policy{v1, v2}) {
		t.Fatalf("ListVersions = %+v, want [v1 v2]", versions)
	}
	blank, err := store.ListVersions("  ", "policy-1")
	if err != nil || len(blank) != 0 {
		t.Fatalf("ListVersions(blank) = (%+v, %v), want empty", blank, err)
	}
	if _, found, err := store.Find(" ", "policy-1", "1"); err != nil || found {
		t.Fatalf("Find(blank) = (found %v, %v), want not found", found, err)
	}

	updatedV1 := v1.WithState(domain.PolicyStateDeployed)
	if _, err := store.Save(updatedV1); err != nil {
		t.Fatalf("Save(updatedV1) error: %v", err)
	}
	versions, err = store.ListVersions("tenant-a", "policy-1")
	if err != nil {
		t.Fatalf("ListVersions error: %v", err)
	}
	if len(versions) != 2 || versions[0].State != domain.PolicyStateDeployed {
		t.Fatalf("versions after in-place upsert = %+v, want deployed first", versions)
	}
	deployed, found, err := store.FindDeployedByTenant("tenant-a")
	if err != nil || !found || deployed.State != domain.PolicyStateDeployed {
		t.Fatalf("FindDeployedByTenant(tenant-a) = (%+v, %v, %v), want deployed", deployed, found, err)
	}
	if _, found, err := store.FindDeployedByTenant(" "); err != nil || found {
		t.Fatalf("FindDeployedByTenant(blank) = (found %v, %v), want not found", found, err)
	}

	if err := store.SaveRollbackTargetID("policy-1"); err != nil {
		t.Fatalf("SaveRollbackTargetID error: %v", err)
	}
	target, err := store.FindRollbackTargetID()
	if err != nil || target != "policy-1" {
		t.Fatalf("FindRollbackTargetID = (%q, %v), want policy-1", target, err)
	}
	if err := store.SaveRollbackTargetID(" "); err != nil {
		t.Fatalf("SaveRollbackTargetID(blank) error: %v", err)
	}
	target, err = store.FindRollbackTargetID()
	if err != nil || target != "" {
		t.Fatalf("FindRollbackTargetID after blank = (%q, %v), want empty", target, err)
	}
}

func TestInMemoryIncidentStoreDefensivelyCopiesSlicesAndFiltersByTenant(t *testing.T) {
	store := NewInMemoryIncidentStore()
	if _, err := store.Save(domain.IncidentRecord{IncidentID: " "}); !domain.IsValidationError(err) {
		t.Fatalf("Save(blank incidentId) error = %v, want ValidationError", err)
	}

	first := domain.IncidentRecord{
		IncidentID:          "inc-1",
		TenantID:            "tenant-a",
		ConstituentEventIDs: []string{"evt-1"},
		Reasons:             []string{"R1"},
	}
	if _, err := store.Save(first); err != nil {
		t.Fatalf("Save(first) error: %v", err)
	}
	first.ConstituentEventIDs[0] = "mutated"
	first.Reasons[0] = "mutated"
	stored, found, err := store.FindByIncidentID("inc-1")
	if err != nil || !found {
		t.Fatalf("FindByIncidentID = (found %v, %v), want found", found, err)
	}
	if stored.ConstituentEventIDs[0] != "evt-1" || stored.Reasons[0] != "R1" {
		t.Fatalf("stored slices mutated through caller: %+v", stored)
	}
	stored.ConstituentEventIDs[0] = "mutated-again"
	again, _, _ := store.FindByIncidentID("inc-1")
	if again.ConstituentEventIDs[0] != "evt-1" {
		t.Fatalf("stored slices mutated through Find result: %+v", again)
	}

	second := domain.IncidentRecord{IncidentID: "inc-2", TenantID: "tenant-b"}
	if _, err := store.Save(second); err != nil {
		t.Fatalf("Save(second) error: %v", err)
	}
	tenantA, err := store.FindByTenant("tenant-a")
	if err != nil {
		t.Fatalf("FindByTenant error: %v", err)
	}
	if len(tenantA) != 1 || tenantA[0].IncidentID != "inc-1" {
		t.Fatalf("FindByTenant(tenant-a) = %+v, want [inc-1]", tenantA)
	}
	blank, err := store.FindByTenant(" ")
	if err != nil || len(blank) != 0 {
		t.Fatalf("FindByTenant(blank) = (%+v, %v), want empty", blank, err)
	}
	count, err := store.CountAll()
	if err != nil || count != 2 {
		t.Fatalf("CountAll = (%d, %v), want 2", count, err)
	}
}

func TestInMemoryEnrolmentTenantAndScanStores(t *testing.T) {
	enrolment := NewInMemoryEnrolmentStore()
	if _, err := enrolment.Save(domain.EnrolmentRecord{EndpointID: " "}); !domain.IsValidationError(err) {
		t.Fatalf("enrolment Save(blank) error = %v, want ValidationError", err)
	}
	for _, record := range []domain.EnrolmentRecord{
		{EndpointID: "ep-1", TenantID: "tenant-a", State: domain.EnrolmentStateDiscovered},
		{EndpointID: "ep-2", TenantID: "tenant-b", State: domain.EnrolmentStateDiscovered},
	} {
		if _, err := enrolment.Save(record); err != nil {
			t.Fatalf("enrolment Save(%+v) error: %v", record, err)
		}
	}
	if got, err := enrolment.FindByTenant("tenant-a"); err != nil || len(got) != 1 || got[0].EndpointID != "ep-1" {
		t.Fatalf("enrolment FindByTenant(tenant-a) = (%+v, %v), want [ep-1]", got, err)
	}
	if got, err := enrolment.FindAll(); err != nil || len(got) != 2 {
		t.Fatalf("enrolment FindAll = (%+v, %v), want 2 records", got, err)
	}
	if _, found, err := enrolment.FindByEndpointID(" "); err != nil || found {
		t.Fatalf("enrolment FindByEndpointID(blank) = (found %v, %v), want not found", found, err)
	}

	tenants := NewInMemoryTenantStore()
	tenantA := domain.TenantRecord{TenantID: "tenant-a", State: domain.TenantStateActive}
	tenantB := domain.TenantRecord{TenantID: "tenant-b", State: domain.TenantStateSuspended}
	if _, err := tenants.SaveTenant(tenantA); err != nil {
		t.Fatalf("SaveTenant error: %v", err)
	}
	if _, err := tenants.SaveTenant(tenantB); err != nil {
		t.Fatalf("SaveTenant error: %v", err)
	}
	allTenants, err := tenants.FindAllTenants()
	if err != nil {
		t.Fatalf("FindAllTenants error: %v", err)
	}
	if !reflect.DeepEqual(allTenants, []domain.TenantRecord{tenantA, tenantB}) {
		t.Fatalf("FindAllTenants = %+v, want [tenantA tenantB]", allTenants)
	}
	bound := domain.ApplianceBinding{TenantID: "tenant-a", ApplianceID: "ap-1", CredentialRef: "vault/ap-1"}
	if _, err := tenants.SaveBinding(bound); err != nil {
		t.Fatalf("SaveBinding error: %v", err)
	}
	if got, found, err := tenants.FindBindingByApplianceID("ap-1"); err != nil || !found || !reflect.DeepEqual(got, bound) {
		t.Fatalf("FindBindingByApplianceID = (%+v, %v, %v), want bound", got, found, err)
	}
	removed, found, err := tenants.DeleteBinding("ap-1")
	if err != nil || !found || !reflect.DeepEqual(removed, bound) {
		t.Fatalf("DeleteBinding = (%+v, %v, %v), want bound", removed, found, err)
	}
	if _, found, err := tenants.DeleteBinding("ap-1"); err != nil || found {
		t.Fatalf("second DeleteBinding = (found %v, %v), want not found", found, err)
	}

	scan := NewInMemoryScanJobStore()
	if _, err := scan.Save(domain.ScanJob{JobID: " "}); !domain.IsValidationError(err) {
		t.Fatalf("scan Save(blank) error = %v, want ValidationError", err)
	}
	job1 := domain.ScanJob{JobID: "scan-1", TenantID: "tenant-a", IdempotencyKey: "key-1"}
	job2 := domain.ScanJob{JobID: "scan-2", TenantID: "tenant-b", IdempotencyKey: "key-2"}
	for _, job := range []domain.ScanJob{job1, job2} {
		if _, err := scan.Save(job); err != nil {
			t.Fatalf("scan Save(%+v) error: %v", job, err)
		}
	}
	if got, found, err := scan.FindByIdempotencyKey("key-1"); err != nil || !found || got.JobID != "scan-1" {
		t.Fatalf("FindByIdempotencyKey(key-1) = (%+v, %v, %v), want scan-1", got, found, err)
	}
	if _, found, err := scan.FindByIdempotencyKey(" "); err != nil || found {
		t.Fatalf("FindByIdempotencyKey(blank) = (found %v, %v), want not found", found, err)
	}
	if got, err := scan.FindByTenant("tenant-b"); err != nil || len(got) != 1 || got[0].JobID != "scan-2" {
		t.Fatalf("scan FindByTenant(tenant-b) = (%+v, %v), want [scan-2]", got, err)
	}
	if count, err := scan.CountAll(); err != nil || count != 2 {
		t.Fatalf("scan CountAll = (%d, %v), want 2", count, err)
	}
}

func TestInMemorySessionAndAuditStores(t *testing.T) {
	sessions := NewInMemorySessionStore()
	record := domain.SessionRecord{SessionID: "digest-1", TenantID: "tenant-a", SubjectRef: "analyst"}
	if _, err := sessions.Save(record); err != nil {
		t.Fatalf("session Save error: %v", err)
	}
	if got, found, err := sessions.FindBySessionID("digest-1"); err != nil || !found || !reflect.DeepEqual(got, record) {
		t.Fatalf("FindBySessionID = (%+v, %v, %v), want record", got, found, err)
	}
	if _, found, err := sessions.FindBySessionID(" "); err != nil || found {
		t.Fatalf("FindBySessionID(blank) = (found %v, %v), want not found", found, err)
	}
	removed, found, err := sessions.DeleteBySessionID("digest-1")
	if err != nil || !found || !reflect.DeepEqual(removed, record) {
		t.Fatalf("DeleteBySessionID = (%+v, %v, %v), want record", removed, found, err)
	}
	if _, found, err := sessions.FindBySessionID("digest-1"); err != nil || found {
		t.Fatalf("FindBySessionID after delete = (found %v, %v), want not found", found, err)
	}

	audit := NewInMemoryAuditStore()
	if count, err := audit.Count(); err != nil || count != 0 {
		t.Fatalf("audit Count = (%d, %v), want 0", count, err)
	}
	first := domain.AuditRecord{Actor: "admin", Action: "A", TargetID: "t1"}
	second := domain.AuditRecord{Actor: "admin", Action: "B", TargetID: "t2"}
	if err := audit.Append(first); err != nil {
		t.Fatalf("Append(first) error: %v", err)
	}
	if err := audit.Append(second); err != nil {
		t.Fatalf("Append(second) error: %v", err)
	}
	all, err := audit.FindAll()
	if err != nil {
		t.Fatalf("FindAll error: %v", err)
	}
	if !reflect.DeepEqual(all, []domain.AuditRecord{first, second}) {
		t.Fatalf("FindAll = %+v, want [first second]", all)
	}
	all[0].Action = "MUTATED"
	again, err := audit.FindAll()
	if err != nil {
		t.Fatalf("FindAll error: %v", err)
	}
	if again[0].Action != "A" {
		t.Fatalf("stored audit mutated through FindAll result: %+v", again)
	}
	if count, err := audit.Count(); err != nil || count != 2 {
		t.Fatalf("audit Count = (%d, %v), want 2", count, err)
	}
}
