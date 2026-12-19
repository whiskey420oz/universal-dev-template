package adapters

import (
	"errors"
	"strings"
	"time"

	"aegis-core/internal/domain"
)

// WazuhAlertParser parses one synthetic Wazuh-like alert JSON line into a
// VendorEvent. SYNTHETIC fixture shape, TBD-verify RL06:
//
//	{"timestamp":"2026-...Z","agent":{"id":"007","name":"host-a"},
//	 "rule":{"id":"1001","level":7,"description":"..."},"data":{...}}
//
// Field mapping:
//   - SourceType is "wazuh"; SensorID is agent.id if present, else "wazuh".
//   - VendorEventID is top-level id text if present, else agent.id + "-" +
//     timestamp text; if both are absent it is absent.
//   - ObservedAt comes from the timestamp ISO instant/offset date-time.
//   - VerdictAction is always absent: endpoint telemetry here is
//     observational, so the normalized disposition stays UNRESOLVED until
//     corroborated by an enforcing source.
//   - AssetRef is agent.id if present, else agent.name, else absent. RuleID
//     is rule.id text, RuleVersion is absent, SeverityRaw is rule.level
//     stringified if present.
//   - FlowID and the tuple/indicator fields are absent.
//
// Malformed JSON, a non-object line, or a missing/unparseable timestamp is
// quarantined via *domain.QuarantineError. The parser is bound to one
// server-derived tenant at construction and stamps it on every VendorEvent.
type WazuhAlertParser struct {
	tenantID string
}

// NewWazuhAlertParser binds a parser to a server-derived tenant.
func NewWazuhAlertParser(tenantID string) (*WazuhAlertParser, error) {
	if strings.TrimSpace(tenantID) == "" {
		return nil, errTenantRequired
	}
	return &WazuhAlertParser{tenantID: tenantID}, nil
}

// Parse parses one Wazuh alert JSON line.
func (p *WazuhAlertParser) Parse(jsonLine string) (domain.VendorEvent, error) {
	root, err := readJSONObject(jsonLine)
	if err != nil {
		if errors.Is(err, errNotJSONObject) {
			return domain.VendorEvent{}, domain.NewQuarantine("Wazuh alert line must be a JSON object")
		}
		return domain.VendorEvent{}, domain.QuarantineWrap(err, "malformed Wazuh alert JSON")
	}
	timestampText, ok := fieldTextual(root, "timestamp")
	if !ok {
		return domain.VendorEvent{}, domain.NewQuarantine("Wazuh timestamp is required")
	}
	timestampText = strings.TrimSpace(timestampText)
	observedAt, err := parseWazuhTimestamp(timestampText)
	if err != nil {
		return domain.VendorEvent{}, err
	}
	agent := objectOrNil(root["agent"])
	rule := objectOrNil(root["rule"])
	agentID, _ := fieldString(agent, "id")
	topLevelID, _ := fieldString(root, "id")

	vendorEventID := ""
	if topLevelID != "" {
		vendorEventID = topLevelID
	} else if agentID != "" {
		vendorEventID = agentID + "-" + timestampText
	}

	sensorID := "wazuh"
	if agentID != "" {
		sensorID = agentID
	}

	assetRef := agentID
	if assetRef == "" {
		assetRef, _ = fieldString(agent, "name")
	}
	ruleID, _ := fieldString(rule, "id")
	severityRaw, _ := fieldString(rule, "level")

	return domain.VendorEvent{
		SourceType:    "wazuh",
		SensorID:      sensorID,
		VendorEventID: vendorEventID,
		ObservedAt:    observedAt,
		AssetRef:      assetRef,
		RuleID:        ruleID,
		SeverityRaw:   severityRaw,
		TenantID:      p.tenantID,
	}, nil
}

func parseWazuhTimestamp(timestampText string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339Nano, timestampText)
	if err != nil {
		return time.Time{}, domain.QuarantineWrap(err, "unparseable Wazuh timestamp")
	}
	return parsed.UTC(), nil
}
