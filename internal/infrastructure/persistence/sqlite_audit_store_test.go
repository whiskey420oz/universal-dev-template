package persistence

import (
	"database/sql"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"aegis-core/internal/application"
	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/stubs"
)

// SQLite audit store: lossless round-trip of every AuditRecord component
// (Go represents absent/null as the empty string), insertion order, the
// append-only contract (no mutator methods on the port, plus DB-level triggers
// rejecting UPDATE and DELETE), close/reopen persistence, namespace isolation
// of trails sharing one database file, a TenantService restart keeping its
// trail intact, and ReportService report ids continuing (not restarting at
// report-1) across a restart seeded from the audit count.

func TestSQLiteAuditStoreAppendAndFindAllRoundTripAllFields(t *testing.T) {
	maximal := domain.AuditRecord{
		Actor:    "admin",
		Action:   "TENANT_CREATED",
		TargetID: "tenant-a",
		At:       time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC),
		Detail:   "detail,with,commas",
		TenantID: "tenant-a",
	}
	noTenant := domain.AuditRecord{
		Actor: "intruder", Action: "AUTH_DENIED", TargetID: "tenant-x",
		At: testAT.Add(time.Second), Detail: "CREATE_TENANT", TenantID: "",
	}
	blankDetail := domain.AuditRecord{
		Actor: "intruder", Action: "AUTH_DENIED", TargetID: "tenant",
		At: testAT.Add(2 * time.Second), Detail: "", TenantID: "",
	}
	zeroInstant := domain.AuditRecord{}
	store, err := NewSQLiteAuditStoreWithNamespace(filepath.Join(t.TempDir(), "audit.db"), "tenant")
	if err != nil {
		t.Fatalf("NewSQLiteAuditStoreWithNamespace: %v", err)
	}
	defer func() {
		if err := store.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	}()
	if all, err := store.FindAll(); err != nil || len(all) != 0 {
		t.Errorf("initial FindAll = %+v, %v", all, err)
	}
	if count, err := store.Count(); err != nil || count != 0 {
		t.Errorf("initial Count = %d, %v", count, err)
	}
	for _, record := range []domain.AuditRecord{maximal, noTenant, blankDetail, zeroInstant} {
		if err := store.Append(record); err != nil {
			t.Fatalf("Append(%+v): %v", record, err)
		}
	}
	found, err := store.FindAll()
	if err != nil {
		t.Fatalf("FindAll: %v", err)
	}
	want := []domain.AuditRecord{maximal, noTenant, blankDetail, zeroInstant}
	if !reflect.DeepEqual(found, want) {
		t.Fatalf("FindAll = %+v, want %+v", found, want)
	}
	if count, err := store.Count(); err != nil || count != 4 {
		t.Errorf("Count = %d, %v; want 4", count, err)
	}
	got := found[0]
	if got.Actor != "admin" || got.Action != "TENANT_CREATED" || got.TargetID != "tenant-a" ||
		!got.At.Equal(time.Date(2026, 12, 15, 0, 0, 0, 123456789, time.UTC)) ||
		got.Detail != "detail,with,commas" || got.TenantID != "tenant-a" {
		t.Errorf("maximal fields = %+v", got)
	}
	if found[1].TenantID != "" {
		t.Errorf("tenant round-trip = %q, want empty", found[1].TenantID)
	}
	if found[2].Detail != "" || found[2].TenantID != "" {
		t.Errorf("blank detail/tenant = %+v", found[2])
	}
	if !found[3].At.IsZero() {
		t.Errorf("null instant round-trip = %v, want zero", found[3].At)
	}
	copyResult, _ := store.FindAll()
	copyResult[0] = domain.AuditRecord{Actor: "mutated"}
	if again, _ := store.FindAll(); again[0].Actor != "admin" {
		t.Errorf("FindAll result not defensive: %+v", again)
	}
}

func TestSQLiteAuditStoreFindAllPreservesAppendOrder(t *testing.T) {
	store, err := NewSQLiteAuditStoreWithNamespace(filepath.Join(t.TempDir(), "audit.db"), "incident")
	if err != nil {
		t.Fatalf("NewSQLiteAuditStoreWithNamespace: %v", err)
	}
	defer func() { _ = store.Close() }()
	appended := make([]domain.AuditRecord, 0, 5)
	for i := 1; i <= 5; i++ {
		record := domain.AuditRecord{
			Actor:    "analyst",
			Action:   "ACTION_" + string(rune('0'+i)),
			TargetID: "inc-" + string(rune('0'+i)),
			At:       testAT.Add(time.Duration(i) * time.Second),
			TenantID: "tenant-a",
		}
		appended = append(appended, record)
		if err := store.Append(record); err != nil {
			t.Fatalf("Append(%d): %v", i, err)
		}
	}
	if got, err := store.FindAll(); err != nil || !reflect.DeepEqual(got, appended) {
		t.Errorf("FindAll = %+v, %v, want %+v", got, err, appended)
	}
}

func TestSQLiteAuditPortIsAppendOnlyWithNoMutatorMethods(t *testing.T) {
	auditStoreType := reflect.TypeOf((*domain.AuditStore)(nil)).Elem()
	methods := make([]string, 0, auditStoreType.NumMethod())
	forbidden := map[string]bool{
		"save": true, "update": true, "delete": true, "remove": true,
		"clear": true, "set": true, "put": true, "insert": true,
	}
	for i := 0; i < auditStoreType.NumMethod(); i++ {
		name := auditStoreType.Method(i).Name
		if forbidden[strings.ToLower(name)] {
			t.Errorf("AuditStore declares mutator method %q", name)
		}
		methods = append(methods, name)
	}
	sort.Strings(methods)
	if want := []string{"Append", "Count", "FindAll"}; !reflect.DeepEqual(methods, want) {
		t.Errorf("AuditStore methods = %v, want %v", methods, want)
	}
}

func TestSQLiteAuditStoreRejectsUpdateAndDeleteAtDatabaseLevel(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "audit.db")
	store, err := NewSQLiteAuditStoreWithNamespace(dbFile, "tenant")
	if err != nil {
		t.Fatalf("NewSQLiteAuditStoreWithNamespace: %v", err)
	}
	record := domain.AuditRecord{Actor: "admin", Action: "TENANT_CREATED", TargetID: "tenant-a", At: testAT, TenantID: "tenant-a"}
	if err := store.Append(record); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	db, err := sql.Open("sqlite", mustAbs(t, dbFile))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.Exec("UPDATE audit_tenant SET actor = 'tampered'"); err == nil || !strings.Contains(err.Error(), "audit table is append-only") {
		t.Errorf("UPDATE error = %v, want audit table is append-only", err)
	}
	if _, err := db.Exec("DELETE FROM audit_tenant"); err == nil || !strings.Contains(err.Error(), "audit table is append-only") {
		t.Errorf("DELETE error = %v, want audit table is append-only", err)
	}
	reopened, err := NewSQLiteAuditStoreWithNamespace(dbFile, "tenant")
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	if got, err := reopened.FindAll(); err != nil || !reflect.DeepEqual(got, []domain.AuditRecord{record}) {
		t.Errorf("FindAll after rejected tampering = %+v, %v", got, err)
	}
}

func TestSQLiteAuditStoreCloseAndReopenPreservesAuditTrail(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "nested", "audit.db")
	first := domain.AuditRecord{Actor: "admin", Action: "TENANT_CREATED", TargetID: "tenant-a", At: testAT, TenantID: "tenant-a"}
	second := domain.AuditRecord{Actor: "admin", Action: "TENANT_SUSPENDED", TargetID: "tenant-a", At: testAT.Add(time.Second), TenantID: "tenant-a"}
	store, err := NewSQLiteAuditStoreWithNamespace(dbFile, "tenant")
	if err != nil {
		t.Fatalf("NewSQLiteAuditStoreWithNamespace: %v", err)
	}
	if err := store.Append(first); err != nil {
		t.Fatalf("Append(first): %v", err)
	}
	if err := store.Append(second); err != nil {
		t.Fatalf("Append(second): %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	reopened, err := NewSQLiteAuditStoreWithNamespace(dbFile, "tenant")
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	if got, err := reopened.FindAll(); err != nil || !reflect.DeepEqual(got, []domain.AuditRecord{first, second}) {
		t.Errorf("FindAll after reopen = %+v, %v", got, err)
	}
	if count, err := reopened.Count(); err != nil || count != 2 {
		t.Errorf("Count after reopen = %d, %v", count, err)
	}
}

func TestSQLiteAuditStoreSingleArgumentConstructorUsesDedicatedDefaultNamespace(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "audit.db")
	record := domain.AuditRecord{Actor: "admin", Action: "TENANT_CREATED", TargetID: "tenant-a", At: testAT, TenantID: "tenant-a"}
	first, err := NewSQLiteAuditStore(dbFile)
	if err != nil {
		t.Fatalf("NewSQLiteAuditStore: %v", err)
	}
	if err := first.Append(record); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	reopened, err := NewSQLiteAuditStore(dbFile)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	if got, err := reopened.FindAll(); err != nil || !reflect.DeepEqual(got, []domain.AuditRecord{record}) {
		t.Errorf("FindAll = %+v, %v", got, err)
	}
}

func TestSQLiteAuditStoreNamespacesInOneFileKeepTrailsDisjoint(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "shared-audit.db")
	tenantRecord := domain.AuditRecord{Actor: "admin", Action: "TENANT_CREATED", TargetID: "tenant-a", At: testAT, TenantID: "tenant-a"}
	policyRecord := domain.AuditRecord{Actor: "analyst", Action: "PROPOSE", TargetID: "policy-1", At: testAT, TenantID: "tenant-a"}
	pullRecord := domain.AuditRecord{Actor: "admin", Action: "POLICY_PULLED", TargetID: "policy-1", At: testAT, Detail: "policy-1", TenantID: "tenant-a"}
	tenantStore, err := NewSQLiteAuditStoreWithNamespace(dbFile, "tenant")
	if err != nil {
		t.Fatalf("tenant store: %v", err)
	}
	policyStore, err := NewSQLiteAuditStoreWithNamespace(dbFile, "policy")
	if err != nil {
		t.Fatalf("policy store: %v", err)
	}
	pullStore, err := NewSQLiteAuditStoreWithNamespace(dbFile, "policy-pull")
	if err != nil {
		t.Fatalf("policy-pull store: %v", err)
	}
	if err := tenantStore.Append(tenantRecord); err != nil {
		t.Fatalf("tenant append: %v", err)
	}
	if err := policyStore.Append(policyRecord); err != nil {
		t.Fatalf("policy append: %v", err)
	}
	if err := pullStore.Append(pullRecord); err != nil {
		t.Fatalf("pull append: %v", err)
	}
	suspended := domain.AuditRecord{Actor: "admin", Action: "TENANT_SUSPENDED", TargetID: "tenant-a", At: testAT.Add(time.Second), TenantID: "tenant-a"}
	if err := tenantStore.Append(suspended); err != nil {
		t.Fatalf("tenant append 2: %v", err)
	}
	if count, _ := tenantStore.Count(); count != 2 {
		t.Errorf("tenant count = %d, want 2", count)
	}
	if got, _ := policyStore.FindAll(); !reflect.DeepEqual(got, []domain.AuditRecord{policyRecord}) {
		t.Errorf("policy trail = %+v", got)
	}
	// The hyphenated namespace sanitizes deterministically (audit_policy_pull).
	if pullStore.tableName != "audit_policy_pull" {
		t.Errorf("policy-pull table = %q, want audit_policy_pull", pullStore.tableName)
	}
	if got, _ := pullStore.FindAll(); !reflect.DeepEqual(got, []domain.AuditRecord{pullRecord}) {
		t.Errorf("policy-pull trail = %+v", got)
	}
	if got, _ := tenantStore.FindAll(); !reflect.DeepEqual(got, []domain.AuditRecord{tenantRecord, suspended}) {
		t.Errorf("tenant trail = %+v", got)
	}
	_ = tenantStore.Close()
	_ = policyStore.Close()
	_ = pullStore.Close()

	reopenedTenant, err := NewSQLiteAuditStoreWithNamespace(dbFile, "tenant")
	if err != nil {
		t.Fatalf("reopen tenant: %v", err)
	}
	defer func() { _ = reopenedTenant.Close() }()
	reopenedPolicy, err := NewSQLiteAuditStoreWithNamespace(dbFile, "policy")
	if err != nil {
		t.Fatalf("reopen policy: %v", err)
	}
	defer func() { _ = reopenedPolicy.Close() }()
	reopenedPull, err := NewSQLiteAuditStoreWithNamespace(dbFile, "policy-pull")
	if err != nil {
		t.Fatalf("reopen policy-pull: %v", err)
	}
	defer func() { _ = reopenedPull.Close() }()
	if count, _ := reopenedTenant.Count(); count != 2 {
		t.Errorf("reopened tenant count = %d, want 2", count)
	}
	if got, _ := reopenedPolicy.FindAll(); !reflect.DeepEqual(got, []domain.AuditRecord{policyRecord}) {
		t.Errorf("reopened policy trail = %+v", got)
	}
	if got, _ := reopenedPull.FindAll(); !reflect.DeepEqual(got, []domain.AuditRecord{pullRecord}) {
		t.Errorf("reopened policy-pull trail = %+v", got)
	}
}

func TestSQLiteAuditStoreTenantServiceAuditTrailSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	tenantDbFile := filepath.Join(dir, "nested", "tenants.db")
	auditDbFile := filepath.Join(dir, "nested", "tenant-audit.db")
	firstStore, err := NewSQLiteTenantStore(tenantDbFile)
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
	if _, err := firstService.CreateTenant("tenant-a", "Tenant A", "admin", testAT); err != nil {
		t.Fatalf("CreateTenant: %v", err)
	}
	if _, err := firstService.BindAppliance("tenant-a", "ap-1", "vault/ap-1", "admin", testAT.Add(time.Second)); err != nil {
		t.Fatalf("BindAppliance: %v", err)
	}
	trailBeforeRestart, err := firstService.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail: %v", err)
	}
	_ = firstStore.Close()
	_ = firstAuditStore.Close()

	reopened, err := NewSQLiteTenantStore(tenantDbFile)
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
		t.Fatalf("NewTenantService second: %v", err)
	}
	trail, err := secondService.AuditTrail()
	if err != nil || !reflect.DeepEqual(trail, trailBeforeRestart) {
		t.Errorf("AuditTrail after restart = %+v, %v; want %+v", trail, err, trailBeforeRestart)
	}
	actions := make([]string, 0, len(trail))
	for _, record := range trail {
		actions = append(actions, record.Action)
	}
	if want := []string{"TENANT_CREATED", "APPLIANCE_BOUND"}; !reflect.DeepEqual(actions, want) {
		t.Errorf("actions = %v, want %v", actions, want)
	}
}

func TestSQLiteAuditStoreReportIDsDoNotRestartAtReportOneAfterRestart(t *testing.T) {
	auditDbFile := filepath.Join(t.TempDir(), "nested", "report-audit.db")
	repository := stubs.NewInMemoryEventRepository()
	incidents, err := application.NewIncidentService(allowAllIdentityPort{}, stubs.NewInMemoryIncidentStore(), stubs.NewInMemoryAuditStore())
	if err != nil {
		t.Fatalf("NewIncidentService: %v", err)
	}
	firstAuditStore, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "report")
	if err != nil {
		t.Fatalf("NewSQLiteAuditStoreWithNamespace: %v", err)
	}
	firstReports, err := application.NewReportService(allowAllIdentityPort{}, repository, incidents, firstAuditStore)
	if err != nil {
		t.Fatalf("NewReportService: %v", err)
	}
	firstReport, err := firstReports.Generate(domain.ReportKindPosture, "tenant-a", "analyst", testAT)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if firstReport.ReportID != "report-1" {
		t.Fatalf("first report id = %q, want report-1", firstReport.ReportID)
	}
	if err := firstAuditStore.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := NewSQLiteAuditStoreWithNamespace(auditDbFile, "report")
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()
	secondReports, err := application.NewReportService(allowAllIdentityPort{}, repository, incidents, reopened)
	if err != nil {
		t.Fatalf("NewReportService second: %v", err)
	}
	if trail, err := secondReports.AuditTrail(); err != nil || len(trail) != 1 {
		t.Errorf("AuditTrail after restart = %+v, %v; want size 1", trail, err)
	}
	secondReport, err := secondReports.Generate(domain.ReportKindPosture, "tenant-a", "analyst", testAT.Add(time.Second))
	if err != nil {
		t.Fatalf("Generate second: %v", err)
	}
	if secondReport.ReportID != "report-2" {
		t.Errorf("second report id = %q, want report-2", secondReport.ReportID)
	}
	trail, err := secondReports.AuditTrail()
	if err != nil {
		t.Fatalf("AuditTrail second: %v", err)
	}
	ids := make([]string, 0, len(trail))
	for _, record := range trail {
		ids = append(ids, record.TargetID)
	}
	if want := []string{"report-1", "report-2"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("report target ids = %v, want %v", ids, want)
	}
}

func TestSQLiteAuditStoreRejectsBlankDBFileAndInvalidNamespaces(t *testing.T) {
	if _, err := NewSQLiteAuditStore(""); err == nil || err.Error() != "dbFile must not be null" {
		t.Errorf("NewSQLiteAuditStore(\"\") error = %v, want dbFile must not be null", err)
	}
	if _, err := NewSQLiteAuditStoreWithNamespace("", "tenant"); err == nil || err.Error() != "dbFile must not be null" {
		t.Errorf("NewSQLiteAuditStoreWithNamespace(\"\", tenant) error = %v", err)
	}
	dbFile := filepath.Join(t.TempDir(), "audit.db")
	for _, namespace := range []string{
		"",
		" ",
		"1tenant",
		"ten ant",
		"tenant.db",
		"tenant\"; DROP TABLE audit_tenant; --",
		strings.Repeat("a", 65),
	} {
		_, err := NewSQLiteAuditStoreWithNamespace(dbFile, namespace)
		if err == nil {
			t.Errorf("namespace %q was accepted", namespace)
			continue
		}
		if !domain.IsValidationError(err) {
			t.Errorf("namespace %q error = %T %v, want ValidationError", namespace, err, err)
		}
		if !strings.Contains(err.Error(), "namespace must match [A-Za-z][A-Za-z0-9_-]{0,63}") {
			t.Errorf("namespace %q error = %q", namespace, err.Error())
		}
	}
	// A 64-character namespace is the longest accepted identifier.
	if store, err := NewSQLiteAuditStoreWithNamespace(dbFile, strings.Repeat("a", 64)); err != nil {
		t.Errorf("64-character namespace rejected: %v", err)
	} else {
		_ = store.Close()
	}
}
