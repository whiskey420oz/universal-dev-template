package domain

import "time"

// VendorEvent is the vendor-native-ish input event before normalization
// (RL04 section 2). Every component is optional; NormalizationService is the
// validator and quarantines malformed input instead of producing a partial
// NormalizedEvent. Empty strings represent absent/null values, and a zero
// ObservedAt represents a missing time.
//
// TenantID is server-derived (bound by the parser at construction) and never
// taken from the vendor payload; NormalizationService requires it non-blank.
type VendorEvent struct {
	SourceType    string
	SensorID      string
	VendorEventID string
	ObservedAt    time.Time
	VerdictAction string
	FlowID        string
	AssetRef      string
	RuleID        string
	RuleVersion   string
	SeverityRaw   string
	SrcIP         string
	DstIP         string
	SrcPort       *int
	DstPort       *int
	Protocol      string
	IndicatorRef  string
	TenantID      string
}
