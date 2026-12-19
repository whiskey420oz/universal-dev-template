package application

import (
	"crypto/md5"
	"fmt"
	"strings"

	"aegis-core/internal/domain"
)

const schemaVersion = "0.1"

// NormalizationService converts a VendorEvent into a NormalizedEvent
// (schema v0.1, RL04 section 2).
//
// Malformed input (blank sourceType, sensorId, vendorEventId or tenantId, or
// a missing observedAt) is quarantined via a *domain.QuarantineError; no
// partial event is ever produced.
//
// Determinism: EventID is a name-based UUID (version 3, MD5 - identical to
// Java's UUID.nameUUIDFromBytes) over
// tenantId|sourceType|sensorId|vendorEventId, so redelivery of the same
// vendor event yields the same id and is deduped by the repository. For the
// same reason EventTimeIngested is set to ObservedAt rather than the wall
// clock, keeping replay and tests deterministic.
type NormalizationService struct{}

// NewNormalizationService constructs a NormalizationService.
func NewNormalizationService() *NormalizationService { return &NormalizationService{} }

// Normalize validates and converts a vendor event. It returns a
// *domain.QuarantineError for malformed input.
func (s *NormalizationService) Normalize(vendorEvent domain.VendorEvent) (domain.NormalizedEvent, error) {
	if strings.TrimSpace(vendorEvent.SourceType) == "" {
		return domain.NormalizedEvent{}, domain.NewQuarantine("sourceType must not be null or blank")
	}
	if strings.TrimSpace(vendorEvent.SensorID) == "" {
		return domain.NormalizedEvent{}, domain.NewQuarantine("sensorId must not be null or blank")
	}
	if strings.TrimSpace(vendorEvent.VendorEventID) == "" {
		return domain.NormalizedEvent{}, domain.NewQuarantine("vendorEventId must not be null or blank")
	}
	if strings.TrimSpace(vendorEvent.TenantID) == "" {
		return domain.NormalizedEvent{}, domain.NewQuarantine("tenantId must not be null or blank")
	}
	if vendorEvent.ObservedAt.IsZero() {
		return domain.NormalizedEvent{}, domain.NewQuarantine("observedAt must not be null: event time is required")
	}

	sourceType := vendorEvent.SourceType
	sensorID := vendorEvent.SensorID
	dedupeBasis := vendorEvent.TenantID + "|" + vendorEvent.SourceType + "|" + vendorEvent.SensorID + "|" + vendorEvent.VendorEventID
	eventID := nameUUIDFromBytes([]byte(dedupeBasis))

	protocol := ""
	if vendorEvent.Protocol != "" {
		// Protocol case is normalized here (Suricata "TCP" vs Zeek "tcp") so
		// COR-2 5-tuple equality can match cross-sensor.
		protocol = strings.ToLower(strings.TrimSpace(vendorEvent.Protocol))
	}

	return domain.NormalizedEvent{
		SchemaVersion:     schemaVersion,
		SourceType:        &sourceType,
		SensorID:          &sensorID,
		VendorEventID:     vendorEvent.VendorEventID,
		Disposition:       mapDisposition(vendorEvent.VerdictAction),
		EventID:           eventID,
		EventTimeObserved: vendorEvent.ObservedAt.UTC(),
		EventTimeIngested: vendorEvent.ObservedAt.UTC(),
		FlowID:            vendorEvent.FlowID,
		AssetRef:          vendorEvent.AssetRef,
		RuleID:            vendorEvent.RuleID,
		RuleVersion:       vendorEvent.RuleVersion,
		VendorSeverityRaw: vendorEvent.SeverityRaw,
		SrcIP:             vendorEvent.SrcIP,
		DstIP:             vendorEvent.DstIP,
		SrcPort:           vendorEvent.SrcPort,
		DstPort:           vendorEvent.DstPort,
		Protocol:          protocol,
		IndicatorRef:      vendorEvent.IndicatorRef,
		TenantID:          vendorEvent.TenantID,
	}, nil
}

// mapDisposition maps a vendor verdict to a disposition. Matching trims and
// lowercases first; empty or unrecognized values become UNRESOLVED, never
// ALLOWED (RL04 section 2).
func mapDisposition(verdictAction string) domain.Disposition {
	switch strings.ToLower(strings.TrimSpace(verdictAction)) {
	case "allow", "allowed", "pass":
		return domain.DispositionAllowed
	case "alert", "detected", "detect":
		return domain.DispositionDetected
	case "drop", "prevented", "silent-drop", "block":
		return domain.DispositionPrevented
	case "incident":
		return domain.DispositionIncident
	default:
		return domain.DispositionUnresolved
	}
}

// nameUUIDFromBytes reproduces java.util.UUID.nameUUIDFromBytes: a version-3
// (MD5) UUID with IETF variant bits, lowercase string form.
func nameUUIDFromBytes(name []byte) string {
	sum := md5.Sum(name)
	sum[6] = (sum[6] & 0x0f) | 0x30
	sum[8] = (sum[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}
