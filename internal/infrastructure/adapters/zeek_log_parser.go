package adapters

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"

	"aegis-core/internal/domain"
)

var errTenantRequired = errors.New("tenantId must not be null or blank")

// ZeekLogParser parses one Zeek conn-style JSON line into a VendorEvent.
//
// Field mapping:
//   - SourceType and SensorID are both "zeek"; ObservedAt comes from the
//     numeric epoch-seconds ts.
//   - VendorEventID and FlowID are both uid if present, else absent.
//   - VerdictAction is always absent: Zeek is a passive observer and never
//     issues a verdict, so the normalized disposition stays UNRESOLVED until
//     corroborated by an enforcing source.
//   - Tuple fields come from id.orig_h, id.resp_h, id.orig_p, id.resp_p and
//     id.proto; service is ignored.
//   - RuleID, RuleVersion, SeverityRaw, AssetRef and IndicatorRef are absent.
//
// Malformed JSON, a non-object line, or a missing/non-numeric ts is
// quarantined via *domain.QuarantineError. The parser is bound to one
// server-derived tenant at construction and stamps it on every VendorEvent.
type ZeekLogParser struct {
	tenantID string
}

// NewZeekLogParser binds a parser to a server-derived tenant.
func NewZeekLogParser(tenantID string) (*ZeekLogParser, error) {
	if strings.TrimSpace(tenantID) == "" {
		return nil, errTenantRequired
	}
	return &ZeekLogParser{tenantID: tenantID}, nil
}

// Parse parses one Zeek JSON line.
func (p *ZeekLogParser) Parse(jsonLine string) (domain.VendorEvent, error) {
	root, err := readJSONObject(jsonLine)
	if err != nil {
		if errors.Is(err, errNotJSONObject) {
			return domain.VendorEvent{}, domain.NewQuarantine("Zeek log line must be a JSON object")
		}
		return domain.VendorEvent{}, domain.QuarantineWrap(err, "malformed Zeek JSON")
	}
	observedAt, err := parseZeekTimestamp(root)
	if err != nil {
		return domain.VendorEvent{}, err
	}
	uid, _ := stringified(root["uid"])
	id := objectOrNil(root["id"])

	srcIP, _ := fieldString(id, "orig_h")
	dstIP, _ := fieldString(id, "resp_h")
	protocol, _ := fieldString(id, "proto")

	return domain.VendorEvent{
		SourceType:    "zeek",
		SensorID:      "zeek",
		VendorEventID: uid,
		ObservedAt:    observedAt,
		FlowID:        uid,
		SrcIP:         srcIP,
		DstIP:         dstIP,
		SrcPort:       tuplePort(id, nil, "orig_p"),
		DstPort:       tuplePort(id, nil, "resp_p"),
		Protocol:      protocol,
		TenantID:      p.tenantID,
	}, nil
}

func parseZeekTimestamp(root map[string]any) (time.Time, error) {
	raw, ok := root["ts"]
	if !ok || raw == nil {
		return time.Time{}, domain.NewQuarantine("Zeek ts (epoch seconds) is required")
	}
	number, ok := raw.(json.Number)
	if !ok {
		return time.Time{}, domain.NewQuarantine("Zeek ts (epoch seconds) is required")
	}
	seconds, err := number.Float64()
	if err != nil {
		return time.Time{}, domain.QuarantineWrap(err, "unparseable Zeek ts")
	}
	millis := int64(math.Round(seconds * 1000))
	return time.UnixMilli(millis).UTC(), nil
}
