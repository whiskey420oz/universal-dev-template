package application

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"aegis-core/internal/domain"
)

// LineParser parses one vendor log line into a VendorEvent. Adapters implement
// this port; the application layer depends only on this interface (RULES A3,
// A5), not on concrete adapter packages.
type LineParser interface {
	Parse(line string) (domain.VendorEvent, error)
}

// IngestionPipelineService ingests vendor log lines end to end: parse,
// normalize, and store, counting the outcome of every line.
//
// For each line (iterated with its 0-based index) the pipeline parses it with
// the parser for the source, normalizes the result, and saves the normalized
// event. If SaveOutcome.Stored is false the line is counted as a duplicate;
// otherwise as stored.
//
// A quarantine error from parsing or normalization never crashes the pipeline:
// the line is counted as quarantined, its index is recorded, and ingestion
// continues. Empty and whitespace-only lines are quarantined without reaching
// a parser. Any other error (e.g. repository failure) is returned to the
// caller. The counts always satisfy stored + duplicates + quarantined ==
// totalLines.
//
// The tenant for every stored event is the server-derived tenant bound to the
// parser at construction; it never comes from the vendor payload.
type IngestionPipelineService struct {
	suricataParser LineParser
	zeekParser     LineParser
	wazuhParser    LineParser
	normalization  *NormalizationService
	repository     domain.EventRepository
}

// NewIngestionPipelineService validates dependencies and builds a pipeline.
func NewIngestionPipelineService(
	suricataParser LineParser,
	zeekParser LineParser,
	wazuhParser LineParser,
	normalization *NormalizationService,
	repository domain.EventRepository,
) (*IngestionPipelineService, error) {
	if suricataParser == nil {
		return nil, errors.New("suricataParser must not be null")
	}
	if zeekParser == nil {
		return nil, errors.New("zeekParser must not be null")
	}
	if wazuhParser == nil {
		return nil, errors.New("wazuhParser must not be null")
	}
	if normalization == nil {
		return nil, errors.New("normalization must not be null")
	}
	if repository == nil {
		return nil, errors.New("repository must not be null")
	}
	return &IngestionPipelineService{
		suricataParser: suricataParser,
		zeekParser:     zeekParser,
		wazuhParser:    wazuhParser,
		normalization:  normalization,
		repository:     repository,
	}, nil
}

// IngestSuricata ingests Suricata EVE lines.
func (p *IngestionPipelineService) IngestSuricata(lines []string) (domain.IngestionStats, error) {
	return p.ingest("suricata", lines, p.suricataParser)
}

// IngestZeek ingests Zeek conn-style lines.
func (p *IngestionPipelineService) IngestZeek(lines []string) (domain.IngestionStats, error) {
	return p.ingest("zeek", lines, p.zeekParser)
}

// IngestWazuh ingests Wazuh alert lines.
func (p *IngestionPipelineService) IngestWazuh(lines []string) (domain.IngestionStats, error) {
	return p.ingest("wazuh", lines, p.wazuhParser)
}

// IngestSuricataReader reads all lines from r and ingests them as Suricata
// EVE lines.
func (p *IngestionPipelineService) IngestSuricataReader(r io.Reader) (domain.IngestionStats, error) {
	lines, err := readLines(r)
	if err != nil {
		return domain.IngestionStats{}, err
	}
	return p.IngestSuricata(lines)
}

// IngestZeekReader reads all lines from r and ingests them as Zeek lines.
func (p *IngestionPipelineService) IngestZeekReader(r io.Reader) (domain.IngestionStats, error) {
	lines, err := readLines(r)
	if err != nil {
		return domain.IngestionStats{}, err
	}
	return p.IngestZeek(lines)
}

// IngestWazuhReader reads all lines from r and ingests them as Wazuh alerts.
func (p *IngestionPipelineService) IngestWazuhReader(r io.Reader) (domain.IngestionStats, error) {
	lines, err := readLines(r)
	if err != nil {
		return domain.IngestionStats{}, err
	}
	return p.IngestWazuh(lines)
}

func (p *IngestionPipelineService) ingest(sourceType string, lines []string, parser LineParser) (domain.IngestionStats, error) {
	if lines == nil {
		return domain.IngestionStats{}, errors.New("lines must not be null")
	}
	stored := 0
	duplicates := 0
	quarantined := 0
	quarantinedLineIndexes := make([]int, 0)
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			quarantined++
			quarantinedLineIndexes = append(quarantinedLineIndexes, i)
			continue
		}
		vendorEvent, err := parser.Parse(line)
		if err != nil {
			if domain.IsQuarantine(err) {
				quarantined++
				quarantinedLineIndexes = append(quarantinedLineIndexes, i)
				continue
			}
			return domain.IngestionStats{}, fmt.Errorf("ingest %s line %d: %w", sourceType, i, err)
		}
		normalizedEvent, err := p.normalization.Normalize(vendorEvent)
		if err != nil {
			if domain.IsQuarantine(err) {
				quarantined++
				quarantinedLineIndexes = append(quarantinedLineIndexes, i)
				continue
			}
			return domain.IngestionStats{}, fmt.Errorf("normalize %s line %d: %w", sourceType, i, err)
		}
		outcome, err := p.repository.Save(&normalizedEvent)
		if err != nil {
			return domain.IngestionStats{}, fmt.Errorf("save %s line %d: %w", sourceType, i, err)
		}
		if outcome.Stored {
			stored++
		} else {
			duplicates++
		}
	}
	return domain.NewIngestionStats(sourceType, len(lines), stored, duplicates, quarantined, quarantinedLineIndexes), nil
}

func readLines(r io.Reader) ([]string, error) {
	if r == nil {
		return nil, errors.New("reader must not be null")
	}
	reader := bufio.NewReader(r)
	lines := make([]string, 0)
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			line = strings.TrimSuffix(line, "\n")
			line = strings.TrimSuffix(line, "\r")
			lines = append(lines, line)
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read lines: %w", err)
		}
	}
	return lines, nil
}
