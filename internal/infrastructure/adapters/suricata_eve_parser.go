package adapters

import (
	"errors"
	"strings"
	"time"

	"aegis-core/internal/domain"
)

// SuricataEveParser parses one Suricata EVE JSON line into a VendorEvent.
//
// Field mapping:
//   - SourceType and SensorID are both "suricata".
//   - VendorEventID is flow_id (number or text, stringified) if present, else
//     community_id, else absent.
//   - FlowID is community_id if present, else flow_id stringified, else
//     absent.
//   - VerdictAction is translated only for event_type "alert" from
//     alert.action: "allowed" -> "allow"; "blocked"/"dropped"/"reject" ->
//     "drop"; anything else, a missing action, or a non-alert/missing
//     event_type is absent (observational).
//   - Tuple fields come per-field from top-level src_ip, dest_ip, src_port,
//     dest_port and protocol if present, else from the same-named fields under
//     alert.
//   - RuleID is alert.signature_id stringified, RuleVersion is alert.rev,
//     SeverityRaw is alert.severity stringified. AssetRef and IndicatorRef
//     are absent.
//
// Malformed JSON, a non-object line, or a missing/unparseable timestamp is
// quarantined via *domain.QuarantineError. The parser is bound to one
// server-derived tenant at construction and stamps it on every VendorEvent.
type SuricataEveParser struct {
	tenantID string
}

// NewSuricataEveParser binds a parser to a server-derived tenant.
func NewSuricataEveParser(tenantID string) (*SuricataEveParser, error) {
	if strings.TrimSpace(tenantID) == "" {
		return nil, errTenantRequired
	}
	return &SuricataEveParser{tenantID: tenantID}, nil
}

// Parse parses one EVE JSON line.
func (p *SuricataEveParser) Parse(jsonLine string) (domain.VendorEvent, error) {
	root, err := readJSONObject(jsonLine)
	if err != nil {
		if errors.Is(err, errNotJSONObject) {
			return domain.VendorEvent{}, domain.NewQuarantine("Suricata EVE line must be a JSON object")
		}
		return domain.VendorEvent{}, domain.QuarantineWrap(err, "malformed Suricata EVE JSON")
	}
	observedAt, err := parseSuricataTimestamp(root)
	if err != nil {
		return domain.VendorEvent{}, err
	}
	alert := objectOrNil(root["alert"])
	flowIDValue, _ := stringified(root["flow_id"])
	communityID, _ := stringified(root["community_id"])

	vendorEventID := communityID
	if flowIDValue != "" {
		vendorEventID = flowIDValue
	} else if communityID == "" {
		vendorEventID = ""
	}
	flowID := flowIDValue
	if communityID != "" {
		flowID = communityID
	}

	ruleID, _ := fieldString(alert, "signature_id")
	ruleVersion, _ := fieldString(alert, "rev")
	severityRaw, _ := fieldString(alert, "severity")

	return domain.VendorEvent{
		SourceType:    "suricata",
		SensorID:      "suricata",
		VendorEventID: vendorEventID,
		ObservedAt:    observedAt,
		VerdictAction: suricataVerdictAction(root, alert),
		FlowID:        flowID,
		RuleID:        ruleID,
		RuleVersion:   ruleVersion,
		SeverityRaw:   severityRaw,
		SrcIP:         tupleString(root, alert, "src_ip"),
		DstIP:         tupleString(root, alert, "dest_ip"),
		SrcPort:       tuplePort(root, alert, "src_port"),
		DstPort:       tuplePort(root, alert, "dest_port"),
		Protocol:      tupleString(root, alert, "protocol"),
		TenantID:      p.tenantID,
	}, nil
}

func parseSuricataTimestamp(root map[string]any) (time.Time, error) {
	text, ok := fieldTextual(root, "timestamp")
	if !ok {
		return time.Time{}, domain.NewQuarantine("Suricata EVE timestamp is required")
	}
	parsed, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(text))
	if err != nil {
		return time.Time{}, domain.QuarantineWrap(err, "unparseable Suricata EVE timestamp")
	}
	return parsed.UTC(), nil
}

func suricataVerdictAction(root, alert map[string]any) string {
	if alert == nil {
		return ""
	}
	eventType, ok := fieldString(root, "event_type")
	if !ok || eventType != "alert" {
		return ""
	}
	action, ok := fieldString(alert, "action")
	if !ok {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "allowed":
		return "allow"
	case "blocked", "dropped", "reject":
		return "drop"
	default:
		return ""
	}
}

func tupleString(root, alert map[string]any, field string) string {
	if value, ok := fieldString(root, field); ok {
		return value
	}
	value, _ := fieldString(alert, field)
	return value
}

func tuplePort(root, alert map[string]any, field string) *int {
	if port, ok := fieldPort(root, field); ok {
		return port
	}
	port, _ := fieldPort(alert, field)
	return port
}
