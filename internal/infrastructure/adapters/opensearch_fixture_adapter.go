package adapters

import (
	"bytes"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf16"

	"aegis-core/internal/domain"
)

// OpenSearchFixtureAdapter indexes NormalizedEvents into (and searches them
// back from) an OpenSearch-like HTTP endpoint over an injected
// domain.HTTPTransport. SYNTHETIC fixture shape, TBD-verify RL06: no real
// OpenSearch client is wired; the transport is faked in tests.
//
// Tenancy convention (ADR-0009: tenantId is the partition key): at this
// fixture level option (a) applies — documents carry a tenantId field and
// searches are scoped with a tenantId term filter — but the index name is
// nonetheless derived per tenant (aegis-<sanitized-tenantId>) so that a later
// migration to option (b), index-per-tenant deployments, is mechanical.
// Sanitization lower-cases the tenant id, replaces every character outside
// [a-z0-9-] with '-', and strips leading/trailing '-'.
//
// IndexEvent PUTs a JSON document holding eventId, schemaVersion, sourceType,
// sensorId, vendorEventId, disposition (enum name when present), flowId,
// assetRef, ruleId, ruleVersion, severityRaw and tenantId, omitting absent
// fields, to /<tenant-index>/_doc/<eventId> and returns the transport response
// verbatim.
//
// SearchByFlowID POSTs a bool/filter query combining terms on flowId and
// tenantId to /<tenant-index>/_search and parses hits.hits[]._source objects
// back into NormalizedEvents tolerantly: missing strings are empty/nil, ports
// are int-or-nil, unparseable instants are zero, an unknown or missing
// disposition becomes UNRESOLVED, and vendorSeverityRaw falls back to the
// indexed severityRaw name. A malformed search response is quarantined via
// *domain.QuarantineError rather than producing partial events.
type OpenSearchFixtureAdapter struct {
	transport domain.HTTPTransport
}

// NewOpenSearchFixtureAdapter validates transport and builds the fixture
// adapter.
func NewOpenSearchFixtureAdapter(transport domain.HTTPTransport) (*OpenSearchFixtureAdapter, error) {
	if transport == nil {
		return nil, domain.NewValidationError("transport must not be null")
	}
	return &OpenSearchFixtureAdapter{transport: transport}, nil
}

func indexForTenant(tenantID string) (string, error) {
	if strings.TrimSpace(tenantID) == "" {
		return "", domain.NewValidationError("tenantId must not be blank")
	}
	lower := strings.ToLower(tenantID)
	// Iterate UTF-16 code units to mirror Java's char loop: every unit outside
	// [a-z0-9-] becomes '-' (astral characters yield two dashes).
	units := utf16.Encode([]rune(lower))
	var sanitized strings.Builder
	for _, unit := range units {
		allowed := (unit >= 'a' && unit <= 'z') || (unit >= '0' && unit <= '9') || unit == '-'
		if allowed {
			sanitized.WriteRune(rune(unit))
		} else {
			sanitized.WriteByte('-')
		}
	}
	text := sanitized.String()
	text = strings.Trim(text, "-")
	if text == "" {
		return "", domain.NewValidationError("tenantId must not be blank after sanitization")
	}
	return "aegis-" + text, nil
}

func nonEmptyStringPointer(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

type openSearchDocument struct {
	EventID       *string `json:"eventId,omitempty"`
	SchemaVersion *string `json:"schemaVersion,omitempty"`
	SourceType    *string `json:"sourceType,omitempty"`
	SensorID      *string `json:"sensorId,omitempty"`
	VendorEventID *string `json:"vendorEventId,omitempty"`
	Disposition   *string `json:"disposition,omitempty"`
	FlowID        *string `json:"flowId,omitempty"`
	AssetRef      *string `json:"assetRef,omitempty"`
	RuleID        *string `json:"ruleId,omitempty"`
	RuleVersion   *string `json:"ruleVersion,omitempty"`
	SeverityRaw   *string `json:"severityRaw,omitempty"`
	TenantID      *string `json:"tenantId,omitempty"`
}

// IndexEvent PUTs event's searchable fields to /<tenant-index>/_doc/<eventId>
// and returns the transport response verbatim.
func (a *OpenSearchFixtureAdapter) IndexEvent(event *domain.NormalizedEvent) (string, error) {
	if event == nil {
		return "", domain.NewValidationError("event must not be null")
	}
	index, err := indexForTenant(event.TenantID)
	if err != nil {
		return "", err
	}
	var disposition *string
	if event.Disposition != "" {
		value := string(event.Disposition)
		disposition = &value
	}
	document := openSearchDocument{
		EventID:       nonEmptyStringPointer(event.EventID),
		SchemaVersion: nonEmptyStringPointer(event.SchemaVersion),
		SourceType:    event.SourceType,
		SensorID:      event.SensorID,
		VendorEventID: nonEmptyStringPointer(event.VendorEventID),
		Disposition:   disposition,
		FlowID:        nonEmptyStringPointer(event.FlowID),
		AssetRef:      nonEmptyStringPointer(event.AssetRef),
		RuleID:        nonEmptyStringPointer(event.RuleID),
		RuleVersion:   nonEmptyStringPointer(event.RuleVersion),
		SeverityRaw:   nonEmptyStringPointer(event.VendorSeverityRaw),
		TenantID:      nonEmptyStringPointer(event.TenantID),
	}
	body, err := writeOpenSearchJSON(document)
	if err != nil {
		return "", err
	}
	return a.transport.Send("PUT", "/"+index+"/_doc/"+event.EventID, &body)
}

type openSearchQuery struct {
	Query struct {
		Bool struct {
			Filter []map[string]map[string]string `json:"filter"`
		} `json:"bool"`
	} `json:"query"`
}

// SearchByFlowID POSTs a bool/filter query combining terms on flowId and
// tenantId and returns the parsed hit sources.
func (a *OpenSearchFixtureAdapter) SearchByFlowID(tenantID, flowID string) ([]domain.NormalizedEvent, error) {
	index, err := indexForTenant(tenantID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(flowID) == "" {
		return nil, domain.NewValidationError("flowId must not be blank")
	}
	query := openSearchQuery{}
	query.Query.Bool.Filter = []map[string]map[string]string{
		{"term": {"flowId": flowID}},
		{"term": {"tenantId": tenantID}},
	}
	body, err := writeOpenSearchJSON(query)
	if err != nil {
		return nil, err
	}
	response, err := a.transport.Send("POST", "/"+index+"/_search", &body)
	if err != nil {
		return nil, err
	}
	hits, err := openSearchHitsArray(response)
	if err != nil {
		return nil, err
	}
	events := make([]domain.NormalizedEvent, 0)
	for _, hitNode := range hits {
		hit, ok := hitNode.(map[string]any)
		if !ok {
			continue
		}
		source, ok := hit["_source"].(map[string]any)
		if !ok {
			continue
		}
		events = append(events, openSearchEvent(source))
	}
	return events, nil
}

func openSearchEvent(source map[string]any) domain.NormalizedEvent {
	severityRaw, ok := stringified(source["vendorSeverityRaw"])
	if !ok {
		severityRaw, _ = stringified(source["severityRaw"])
	}
	text := func(field string) string {
		value, _ := stringified(source[field])
		return value
	}
	var sourceType *string
	if value, ok := stringified(source["sourceType"]); ok {
		sourceType = &value
	}
	var sensorID *string
	if value, ok := stringified(source["sensorId"]); ok {
		sensorID = &value
	}
	dispositionText, hasDisposition := stringified(source["disposition"])
	disposition := domain.DispositionUnresolved
	if hasDisposition {
		candidate := domain.Disposition(strings.ToUpper(strings.TrimSpace(dispositionText)))
		if candidate.Valid() {
			disposition = candidate
		}
	}
	srcPort, _ := portOrNil(source["srcPort"])
	dstPort, _ := portOrNil(source["dstPort"])
	return domain.NormalizedEvent{
		SchemaVersion:     text("schemaVersion"),
		SourceType:        sourceType,
		SensorID:          sensorID,
		VendorEventID:     text("vendorEventId"),
		Disposition:       disposition,
		EventID:           text("eventId"),
		EventTimeObserved: instantOrZero(source["eventTimeObserved"]),
		EventTimeIngested: instantOrZero(source["eventTimeIngested"]),
		FlowID:            text("flowId"),
		AssetRef:          text("assetRef"),
		RuleID:            text("ruleId"),
		RuleVersion:       text("ruleVersion"),
		VendorSeverityRaw: severityRaw,
		SrcIP:             text("srcIp"),
		DstIP:             text("dstIp"),
		SrcPort:           srcPort,
		DstPort:           dstPort,
		Protocol:          text("protocol"),
		IndicatorRef:      text("indicatorRef"),
		TenantID:          text("tenantId"),
	}
}

func openSearchHitsArray(response string) ([]any, error) {
	if response == "" {
		return nil, domain.NewQuarantine("OpenSearch search response must not be null")
	}
	var root any
	if strings.TrimSpace(response) != "" {
		decoded, err := decodeJSONValue(response)
		if err != nil {
			return nil, domain.QuarantineWrap(err, "malformed OpenSearch search response JSON")
		}
		root = decoded
	}
	object, ok := root.(map[string]any)
	if !ok {
		return nil, domain.NewQuarantine("OpenSearch search response must be a JSON object")
	}
	hitsObject, ok := object["hits"].(map[string]any)
	if !ok {
		return nil, nil
	}
	hits, ok := hitsObject["hits"].([]any)
	if !ok {
		return nil, nil
	}
	return hits, nil
}

func instantOrZero(node any) time.Time {
	text, ok := node.(string)
	if !ok || strings.TrimSpace(text) == "" {
		return time.Time{}
	}
	parsed, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(text))
	if err != nil {
		return time.Time{}
	}
	return parsed.UTC()
}

func writeOpenSearchJSON(value any) (string, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return "", domain.QuarantineWrap(err, "malformed OpenSearch JSON document")
	}
	return string(bytes.TrimRight(buffer.Bytes(), "\n")), nil
}
