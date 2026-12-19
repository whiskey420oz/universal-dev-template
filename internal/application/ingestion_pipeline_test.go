package application

import (
	"reflect"
	"strings"
	"testing"

	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/adapters"
	"aegis-core/internal/infrastructure/stubs"
)

// SYNTHETIC fixtures, shapes copied from the parser tests (TBD-verify RL06)

const (
	pipelineBlockedAlert = `{"timestamp":"2026-12-15T00:00:00+00:00","event_type":"alert",` +
		`"src_ip":"192.0.2.10","dest_ip":"198.51.113.20","src_port":12345,` +
		`"dest_port":443,"protocol":"TCP","flow_id":987654321,` +
		`"community_id":"1:abc123communityid",` +
		`"alert":{"action":"blocked","signature_id":2021001,"rev":2,"severity":1}}`

	pipelineAllowedAlert = `{"timestamp":"2026-12-15T00:01:00+00:00","event_type":"alert",` +
		`"src_ip":"192.0.2.10","dest_ip":"198.51.113.20","src_port":12346,` +
		`"dest_port":80,"protocol":"TCP","flow_id":987654322,` +
		`"community_id":"1:def456communityid",` +
		`"alert":{"action":"allowed","signature_id":2021002,"rev":3,"severity":2}}`

	pipelineZeekConn = `{"ts":1765785600.25,"uid":"C12345AbCdef","conn_state":"SF",` +
		`"id":{"orig_h":"192.0.2.10","resp_h":"198.51.113.20","orig_p":12345,` +
		`"resp_p":443,"proto":"tcp"},"service":"ssl"}`

	pipelineWazuhAlert = `{"timestamp":"2026-12-15T00:00:00Z","agent":{"id":"007","name":"host-a"},` +
		`"rule":{"id":"1001","level":7,"description":"synthetic description"},` +
		`"data":{"srcip":"192.0.2.10"}}`
)

func newTestPipeline(t *testing.T, repository domain.EventRepository) *IngestionPipelineService {
	t.Helper()
	suricata, err := adapters.NewSuricataEveParser("tenant-a")
	if err != nil {
		t.Fatalf("NewSuricataEveParser: %v", err)
	}
	zeek, err := adapters.NewZeekLogParser("tenant-a")
	if err != nil {
		t.Fatalf("NewZeekLogParser: %v", err)
	}
	wazuh, err := adapters.NewWazuhAlertParser("tenant-a")
	if err != nil {
		t.Fatalf("NewWazuhAlertParser: %v", err)
	}
	pipeline, err := NewIngestionPipelineService(
		suricata, zeek, wazuh, NewNormalizationService(), repository)
	if err != nil {
		t.Fatalf("NewIngestionPipelineService: %v", err)
	}
	return pipeline
}

func assertIngestionInvariant(t *testing.T, stats domain.IngestionStats) {
	t.Helper()
	if stats.TotalLines != stats.Stored+stats.Duplicates+stats.Quarantined {
		t.Errorf("invariant broken: total=%d stored=%d duplicates=%d quarantined=%d",
			stats.TotalLines, stats.Stored, stats.Duplicates, stats.Quarantined)
	}
	if stats.Quarantined != len(stats.QuarantinedLineIndexes) {
		t.Errorf("quarantined=%d but indexes=%v", stats.Quarantined, stats.QuarantinedLineIndexes)
	}
}

func TestSuricataMixedLinesAreStoredDuplicatedAndQuarantined(t *testing.T) {
	repository := stubs.NewInMemoryEventRepository()
	pipeline := newTestPipeline(t, repository)

	stats, err := pipeline.IngestSuricata([]string{
		pipelineBlockedAlert, "{not json", pipelineBlockedAlert, pipelineAllowedAlert,
	})
	if err != nil {
		t.Fatalf("IngestSuricata: %v", err)
	}

	if stats.SourceType != "suricata" {
		t.Errorf("sourceType = %q, want suricata", stats.SourceType)
	}
	if stats.TotalLines != 4 || stats.Stored != 2 || stats.Duplicates != 1 || stats.Quarantined != 1 {
		t.Errorf("stats = %+v, want total 4 stored 2 duplicates 1 quarantined 1", stats)
	}
	if !reflect.DeepEqual(stats.QuarantinedLineIndexes, []int{1}) {
		t.Errorf("quarantinedLineIndexes = %v, want [1]", stats.QuarantinedLineIndexes)
	}
	assertIngestionInvariant(t, stats)

	count, err := repository.CountByTenant("tenant-a")
	if err != nil {
		t.Fatalf("CountByTenant: %v", err)
	}
	if count != 2 {
		t.Errorf("countByTenant = %d, want 2", count)
	}
	events, err := repository.FindByTenant("tenant-a")
	if err != nil {
		t.Fatalf("FindByTenant: %v", err)
	}
	hasPrevented, hasAllowed := false, false
	for i := range events {
		switch events[i].Disposition {
		case domain.DispositionPrevented:
			hasPrevented = true
		case domain.DispositionAllowed:
			hasAllowed = true
		}
	}
	if !hasPrevented || !hasAllowed {
		t.Errorf("stored dispositions prevented=%v allowed=%v, want both true", hasPrevented, hasAllowed)
	}
}

func TestZeekValidLineIsStoredUnresolvedAndMalformedLineIsQuarantined(t *testing.T) {
	repository := stubs.NewInMemoryEventRepository()
	pipeline := newTestPipeline(t, repository)

	stats, err := pipeline.IngestZeek([]string{pipelineZeekConn, "{bad json"})
	if err != nil {
		t.Fatalf("IngestZeek: %v", err)
	}

	if stats.SourceType != "zeek" || stats.TotalLines != 2 || stats.Stored != 1 ||
		stats.Duplicates != 0 || stats.Quarantined != 1 {
		t.Errorf("stats = %+v, want sourceType zeek total 2 stored 1 duplicates 0 quarantined 1", stats)
	}
	if !reflect.DeepEqual(stats.QuarantinedLineIndexes, []int{1}) {
		t.Errorf("quarantinedLineIndexes = %v, want [1]", stats.QuarantinedLineIndexes)
	}
	assertIngestionInvariant(t, stats)
	events, err := repository.FindByTenant("tenant-a")
	if err != nil {
		t.Fatalf("FindByTenant: %v", err)
	}
	if len(events) == 0 || events[0].Disposition != domain.DispositionUnresolved {
		t.Errorf("first stored event = %+v, want UNRESOLVED", events)
	}
}

func TestWazuhValidLineIsStoredWithAssetRefPreserved(t *testing.T) {
	repository := stubs.NewInMemoryEventRepository()
	pipeline := newTestPipeline(t, repository)

	stats, err := pipeline.IngestWazuh([]string{pipelineWazuhAlert})
	if err != nil {
		t.Fatalf("IngestWazuh: %v", err)
	}

	if stats.SourceType != "wazuh" || stats.TotalLines != 1 || stats.Stored != 1 ||
		stats.Duplicates != 0 || stats.Quarantined != 0 {
		t.Errorf("stats = %+v, want sourceType wazuh total 1 stored 1 duplicates 0 quarantined 0", stats)
	}
	assertIngestionInvariant(t, stats)
	events, err := repository.FindByTenant("tenant-a")
	if err != nil {
		t.Fatalf("FindByTenant: %v", err)
	}
	if len(events) == 0 || events[0].AssetRef != "007" {
		t.Errorf("stored events = %+v, want assetRef 007", events)
	}
}

func TestBlankAndWhitespaceLinesAreQuarantinedWithoutThrowing(t *testing.T) {
	repository := stubs.NewInMemoryEventRepository()
	pipeline := newTestPipeline(t, repository)

	stats, err := pipeline.IngestSuricata([]string{
		pipelineBlockedAlert, "", "   ", pipelineAllowedAlert,
	})
	if err != nil {
		t.Fatalf("IngestSuricata: %v", err)
	}

	if stats.SourceType != "suricata" || stats.TotalLines != 4 || stats.Stored != 2 ||
		stats.Duplicates != 0 || stats.Quarantined != 2 {
		t.Errorf("stats = %+v, want sourceType suricata total 4 stored 2 duplicates 0 quarantined 2", stats)
	}
	if !reflect.DeepEqual(stats.QuarantinedLineIndexes, []int{1, 2}) {
		t.Errorf("quarantinedLineIndexes = %v, want [1 2]", stats.QuarantinedLineIndexes)
	}
	assertIngestionInvariant(t, stats)
	count, err := repository.CountByTenant("tenant-a")
	if err != nil {
		t.Fatalf("CountByTenant: %v", err)
	}
	if count != 2 {
		t.Errorf("countByTenant = %d, want 2", count)
	}
}

func TestReaderOverloadIngestsLinesFromReader(t *testing.T) {
	repository := stubs.NewInMemoryEventRepository()
	pipeline := newTestPipeline(t, repository)

	stats, err := pipeline.IngestSuricataReader(strings.NewReader(pipelineBlockedAlert))
	if err != nil {
		t.Fatalf("IngestSuricataReader: %v", err)
	}

	if stats.SourceType != "suricata" || stats.TotalLines != 1 || stats.Stored != 1 ||
		stats.Duplicates != 0 || stats.Quarantined != 0 {
		t.Errorf("stats = %+v, want sourceType suricata total 1 stored 1 duplicates 0 quarantined 0", stats)
	}
	assertIngestionInvariant(t, stats)
	count, err := repository.CountByTenant("tenant-a")
	if err != nil {
		t.Fatalf("CountByTenant: %v", err)
	}
	if count != 1 {
		t.Errorf("countByTenant = %d, want 1", count)
	}
}

func TestAllReaderOverloadsIngestTheirSources(t *testing.T) {
	repository := stubs.NewInMemoryEventRepository()
	pipeline := newTestPipeline(t, repository)

	zeekStats, err := pipeline.IngestZeekReader(strings.NewReader(pipelineZeekConn + "\n"))
	if err != nil {
		t.Fatalf("IngestZeekReader: %v", err)
	}
	if zeekStats.SourceType != "zeek" || zeekStats.Stored != 1 {
		t.Errorf("zeek reader stats = %+v, want stored 1", zeekStats)
	}
	wazuhStats, err := pipeline.IngestWazuhReader(strings.NewReader(pipelineWazuhAlert + "\r\n"))
	if err != nil {
		t.Fatalf("IngestWazuhReader: %v", err)
	}
	if wazuhStats.SourceType != "wazuh" || wazuhStats.Stored != 1 {
		t.Errorf("wazuh reader stats = %+v, want stored 1", wazuhStats)
	}
	if _, err := pipeline.IngestSuricataReader(nil); err == nil {
		t.Error("IngestSuricataReader(nil) succeeded, want error")
	}
}

func TestNilLineListIsRejected(t *testing.T) {
	pipeline := newTestPipeline(t, stubs.NewInMemoryEventRepository())
	if _, err := pipeline.IngestSuricata(nil); err == nil {
		t.Error("IngestSuricata(nil) succeeded, want error")
	}
	if _, err := pipeline.IngestZeek(nil); err == nil {
		t.Error("IngestZeek(nil) succeeded, want error")
	}
	if _, err := pipeline.IngestWazuh(nil); err == nil {
		t.Error("IngestWazuh(nil) succeeded, want error")
	}
}

func TestEmptyLineSliceYieldsZeroStats(t *testing.T) {
	pipeline := newTestPipeline(t, stubs.NewInMemoryEventRepository())
	stats, err := pipeline.IngestSuricata([]string{})
	if err != nil {
		t.Fatalf("IngestSuricata(empty): %v", err)
	}
	if stats.TotalLines != 0 || stats.Stored != 0 || stats.Duplicates != 0 || stats.Quarantined != 0 {
		t.Errorf("stats = %+v, want all zero", stats)
	}
	if stats.QuarantinedLineIndexes == nil {
		t.Error("quarantinedLineIndexes = nil, want non-nil empty slice")
	}
}

func TestPipelineConstructorRejectsNilDependencies(t *testing.T) {
	suricata, _ := adapters.NewSuricataEveParser("tenant-a")
	zeek, _ := adapters.NewZeekLogParser("tenant-a")
	wazuh, _ := adapters.NewWazuhAlertParser("tenant-a")
	normalization := NewNormalizationService()
	repository := stubs.NewInMemoryEventRepository()

	cases := []struct {
		name                  string
		suricata, zeek, wazuh LineParser
		normalization         *NormalizationService
		repository            domain.EventRepository
		wantMessage           string
	}{
		{
			name:          "nil suricata parser",
			zeek:          zeek,
			wazuh:         wazuh,
			normalization: normalization,
			repository:    repository,
			wantMessage:   "suricataParser must not be null",
		},
		{
			name:          "nil zeek parser",
			suricata:      suricata,
			wazuh:         wazuh,
			normalization: normalization,
			repository:    repository,
			wantMessage:   "zeekParser must not be null",
		},
		{
			name:          "nil wazuh parser",
			suricata:      suricata,
			zeek:          zeek,
			normalization: normalization,
			repository:    repository,
			wantMessage:   "wazuhParser must not be null",
		},
		{
			name:        "nil normalization",
			suricata:    suricata,
			zeek:        zeek,
			wazuh:       wazuh,
			repository:  repository,
			wantMessage: "normalization must not be null",
		},
		{
			name:          "nil repository",
			suricata:      suricata,
			zeek:          zeek,
			wazuh:         wazuh,
			normalization: normalization,
			wantMessage:   "repository must not be null",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewIngestionPipelineService(
				tc.suricata, tc.zeek, tc.wazuh, tc.normalization, tc.repository)
			if err == nil {
				t.Fatalf("NewIngestionPipelineService succeeded, want error %q", tc.wantMessage)
			}
			if err.Error() != tc.wantMessage {
				t.Errorf("error = %q, want %q", err.Error(), tc.wantMessage)
			}
		})
	}
}
