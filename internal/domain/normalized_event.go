package domain

import "time"

// NormalizedEvent is the normalized event (RL04 schema v0.1 essentials).
//
// SourceType and SensorID are pointers so the null-vs-blank distinction that
// the EventRepository dedupe key contract depends on is preserved. For the
// other textual fields an empty string represents an absent/null value; a
// zero time.Time represents a null timestamp.
//
// EventTimeObserved is the sensor-claimed time and EventTimeIngested the Core
// receipt time (the stub normalizer sets both to the observed time for replay
// determinism; see NormalizationService).
type NormalizedEvent struct {
	SchemaVersion     string
	SourceType        *string
	SensorID          *string
	VendorEventID     string
	Disposition       Disposition
	EventID           string
	EventTimeObserved time.Time
	EventTimeIngested time.Time
	FlowID            string
	AssetRef          string
	RuleID            string
	RuleVersion       string
	VendorSeverityRaw string
	SrcIP             string
	DstIP             string
	SrcPort           *int
	DstPort           *int
	Protocol          string
	IndicatorRef      string
	TenantID          string
}

// SaveOutcome is the outcome of an EventRepository.Save attempt.
//
// Event is the event held by the repository after the call: the newly stored
// event when Stored is true, or the previously stored event for the same
// dedupe key when Stored is false (first-wins).
type SaveOutcome struct {
	Event  NormalizedEvent
	Stored bool
}

// IngestionStats holds the outcome counts for one ingestion run over vendor
// log lines. Invariant: Stored + Duplicates + Quarantined == TotalLines.
// QuarantinedLineIndexes holds the 0-based indexes of quarantined lines in
// input order.
type IngestionStats struct {
	SourceType             string
	TotalLines             int
	Stored                 int
	Duplicates             int
	Quarantined            int
	QuarantinedLineIndexes []int
}

// NewIngestionStats builds stats with a defensive copy of the indexes; a nil
// slice becomes an empty non-nil slice.
func NewIngestionStats(sourceType string, totalLines, stored, duplicates, quarantined int, quarantinedLineIndexes []int) IngestionStats {
	indexes := make([]int, len(quarantinedLineIndexes))
	copy(indexes, quarantinedLineIndexes)
	return IngestionStats{
		SourceType:             sourceType,
		TotalLines:             totalLines,
		Stored:                 stored,
		Duplicates:             duplicates,
		Quarantined:            quarantined,
		QuarantinedLineIndexes: indexes,
	}
}

// CorrelationGroup is a group of correlated normalized events (RL04 section 3).
// Key is the first non-blank FlowID in the group, or the first event's EventID
// when the group has no usable flow id. Events retain input order.
type CorrelationGroup struct {
	Key    string
	Events []NormalizedEvent
}

// NewCorrelationGroup builds a group with a defensive copy of events.
func NewCorrelationGroup(key string, events []NormalizedEvent) CorrelationGroup {
	copied := make([]NormalizedEvent, len(events))
	copy(copied, events)
	return CorrelationGroup{Key: key, Events: copied}
}

// PromotionResult is the outcome of promoting a CorrelationGroup (RL04
// section 3). Reasons holds the fired rule names.
type PromotionResult struct {
	GroupKey    string
	Disposition Disposition
	Reasons     []string
}

// NewPromotionResult builds a result with a defensive copy of reasons; a nil
// slice becomes an empty non-nil slice.
func NewPromotionResult(groupKey string, disposition Disposition, reasons []string) PromotionResult {
	copied := make([]string, len(reasons))
	copy(copied, reasons)
	return PromotionResult{GroupKey: groupKey, Disposition: disposition, Reasons: copied}
}
