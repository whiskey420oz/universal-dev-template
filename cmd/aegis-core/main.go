// Command aegis-core is the FreshStart Aegis Core composition root.
//
// It runs the Phase-3 stub demo (parsers -> normalization -> SQLite event
// repository -> correlation -> promotion -> incident lifecycle -> report) over
// a temporary single-file SQLite database with namespaced append-only audit
// tables. Synthetic fixtures only; the DemoIdentityPort is a local stub and
// never production auth (ADR-0005/RL06). Behaviour lives behind internal/
// packages; this file stays a thin composition root (RULES A1-A3, ADR-0012).
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"aegis-core/internal/application"
	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/adapters"
	"aegis-core/internal/infrastructure/persistence"
)

// GoldenPathIntegrationTest EVE_BLOCKED_ALERT / ZEEK_CONN fixtures, verbatim
// (Zeek ts at T+30s).
const (
	eveBlockedAlert = `{"timestamp":"2026-12-15T00:00:00+00:00","event_type":"alert",` +
		`"src_ip":"192.0.2.10","dest_ip":"198.51.113.20","src_port":12345,` +
		`"dest_port":443,"protocol":"TCP","flow_id":987654321,` +
		`"community_id":"1:abc123communityid",` +
		`"alert":{"action":"blocked","signature_id":2021001,"rev":2,"severity":1}}`
	zeekConn = `{"ts":1797292830.0,"uid":"zeek-uid-1","conn_state":"SF",` +
		`"id":{"orig_h":"192.0.2.10","resp_h":"198.51.113.20","orig_p":12345,` +
		`"resp_p":443,"proto":"tcp"},"service":"ssl"}`
)

// demoIdentityPort is a DEMO/LOCAL STUB ONLY: never production auth; real
// wiring via ADR-0005 hybrid identity at RL06.
type demoIdentityPort struct{}

func (demoIdentityPort) Authenticate(string) bool      { return true }
func (demoIdentityPort) Authorize(string, string) bool { return true }

// runDemo composes the demo over dbFile and writes the log lines to stdout.
func runDemo(dbFile string, stdout io.Writer) error {
	repository, err := persistence.NewSQLiteEventRepository(dbFile)
	if err != nil {
		return err
	}
	defer func() { _ = repository.Close() }()
	incidentStore, err := persistence.NewSQLiteIncidentStore(dbFile)
	if err != nil {
		return err
	}
	defer func() { _ = incidentStore.Close() }()
	incidentAudit, err := persistence.NewSQLiteAuditStoreWithNamespace(dbFile, "incident")
	if err != nil {
		return err
	}
	defer func() { _ = incidentAudit.Close() }()
	reportAudit, err := persistence.NewSQLiteAuditStoreWithNamespace(dbFile, "report")
	if err != nil {
		return err
	}
	defer func() { _ = reportAudit.Close() }()

	const (
		tenant = "tenant-a"
		actor  = "demo-admin"
	)
	t := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	identityPort := demoIdentityPort{}
	suricataParser, err := adapters.NewSuricataEveParser(tenant)
	if err != nil {
		return err
	}
	zeekParser, err := adapters.NewZeekLogParser(tenant)
	if err != nil {
		return err
	}
	wazuhParser, err := adapters.NewWazuhAlertParser(tenant)
	if err != nil {
		return err
	}
	pipeline, err := application.NewIngestionPipelineService(
		suricataParser,
		zeekParser,
		wazuhParser,
		application.NewNormalizationService(),
		repository,
	)
	if err != nil {
		return err
	}
	suricataStats, err := pipeline.IngestSuricata([]string{eveBlockedAlert})
	if err != nil {
		return err
	}
	zeekStats, err := pipeline.IngestZeek([]string{zeekConn})
	if err != nil {
		return err
	}
	events, err := repository.FindByTenant(tenant)
	if err != nil {
		return err
	}
	groups := application.NewCorrelationService().CorrelateWithin(events, 5*time.Minute)
	if len(groups) == 0 {
		return fmt.Errorf("demo correlation produced no groups")
	}
	group := groups[0]
	promotion, err := application.NewPromotionService().Promote(&group)
	if err != nil {
		return err
	}
	incidents, err := application.NewIncidentService(identityPort, incidentStore, incidentAudit)
	if err != nil {
		return err
	}
	candidate, err := incidents.CreateCandidate(&promotion, &group, tenant, actor, t.Add(60*time.Second))
	if err != nil {
		return err
	}
	incidentID := candidate.IncidentID
	if _, err := incidents.Triage(incidentID, actor, t.Add(61*time.Second)); err != nil {
		return err
	}
	if _, err := incidents.Confirm(incidentID, actor, t.Add(62*time.Second)); err != nil {
		return err
	}
	if _, err := incidents.StartInvestigation(incidentID, actor, t.Add(63*time.Second)); err != nil {
		return err
	}
	if _, err := incidents.ProposeContainment(incidentID, actor, "block source", t.Add(64*time.Second)); err != nil {
		return err
	}
	if _, err := incidents.ApproveContainment(incidentID, actor, t.Add(65*time.Second)); err != nil {
		return err
	}
	if _, err := incidents.ExecuteResponse(incidentID, actor, t.Add(66*time.Second)); err != nil {
		return err
	}
	if _, err := incidents.Verify(incidentID, actor, t.Add(67*time.Second)); err != nil {
		return err
	}
	if _, err := incidents.Resolve(incidentID, actor, t.Add(68*time.Second)); err != nil {
		return err
	}
	closed, err := incidents.Close(incidentID, actor, t.Add(69*time.Second))
	if err != nil {
		return err
	}
	reports, err := application.NewReportService(identityPort, repository, incidents, reportAudit)
	if err != nil {
		return err
	}
	report, err := reports.Generate(domain.ReportKindPosture, tenant, actor, t.Add(120*time.Second))
	if err != nil {
		return err
	}
	logger := application.NewLogRedactionService()
	lines := []string{
		fmt.Sprintf("ingestion.suricata stored=%d quarantined=%d", suricataStats.Stored, suricataStats.Quarantined),
		fmt.Sprintf("ingestion.zeek stored=%d quarantined=%d", zeekStats.Stored, zeekStats.Quarantined),
		fmt.Sprintf("promotion disposition=%s", promotion.Disposition),
		fmt.Sprintf("incident state=%s id=%s", closed.State, closed.IncidentID),
		fmt.Sprintf("report events=%d sha256=%s", report.EventCount, report.SHA256Hex[:12]),
	}
	for _, message := range lines {
		line, err := logger.Log(domain.LogLevelInfo, message)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(stdout, line); err != nil {
			return err
		}
	}
	return nil
}

// run is the testable entrypoint; main wires it to stdout/stderr and exits.
func run(stdout, stderr io.Writer) int {
	dir, err := os.MkdirTemp("", "aegis-stub-")
	if err != nil {
		if _, writeErr := fmt.Fprintf(stderr, "failed to create temporary SQLite database directory: %v\n", err); writeErr != nil {
			return 1
		}
		return 1
	}
	// Demo temp cleanup only; the production DB path comes from config later
	// (ADR-0010). Best-effort so a leftover temp/WAL/SHM file never masks the
	// demo outcome above.
	defer func() { _ = os.RemoveAll(dir) }()
	if err := runDemo(filepath.Join(dir, "aegis.db"), stdout); err != nil {
		if _, writeErr := fmt.Fprintf(stderr, "aegis-core demo failed: %v\n", err); writeErr != nil {
			return 1
		}
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Stdout, os.Stderr))
}
