package adapters

import (
	"encoding/json"
	"strings"
	"time"

	"aegis-core/internal/domain"
)

const (
	mispFixtureSourceFeed = "misp-fixture"
	mispIndicatorPrefix   = "misp-"
)

// MispFixtureAdapter fetches threat-intel attributes from a MISP-like HTTP
// endpoint over an injected domain.HTTPTransport. SYNTHETIC fixture shape,
// TBD-verify RL06: no real MISP client is wired; the transport is faked in
// tests.
//
// FetchIndicators GETs /attributes and parses the response Attribute array
// into Indicators: uuid becomes sourceRecordId and indicatorId prefixed
// "misp-", type and value map verbatim, sourceFeed is "misp-fixture" and
// fetchedAt is the caller-supplied instant. Tolerant defaults: the
// epoch-seconds timestamp is not an expiry, so validUntil is always zero
// (null), and revoked is always false — to_ids only marks an attribute for IDS
// export and is not a revocation signal, so it is ignored. Entries missing
// type or value are skipped; other missing fields are empty. A malformed
// response is quarantined via *domain.QuarantineError rather than producing
// partial indicators.
//
// Tenant (ADR-0009 section 4): this fixture feed is classified as a public
// feed, so every produced Indicator carries tenantId = "global"
// (domain.GlobalTenantID).
type MispFixtureAdapter struct {
	transport domain.HTTPTransport
}

// NewMispFixtureAdapter validates transport and builds the fixture adapter.
func NewMispFixtureAdapter(transport domain.HTTPTransport) (*MispFixtureAdapter, error) {
	if transport == nil {
		return nil, domain.NewValidationError("transport must not be null")
	}
	return &MispFixtureAdapter{transport: transport}, nil
}

// FetchIndicators GETs /attributes and maps the response attributes to
// indicators fetched at fetchedAt.
func (a *MispFixtureAdapter) FetchIndicators(fetchedAt time.Time) ([]domain.Indicator, error) {
	response, err := a.transport.Send("GET", "/attributes", nil)
	if err != nil {
		return nil, err
	}
	attributes, err := mispAttributeArray(response)
	if err != nil {
		return nil, err
	}
	indicators := make([]domain.Indicator, 0)
	for _, attributeNode := range attributes {
		attribute, ok := attributeNode.(map[string]any)
		if !ok {
			continue
		}
		indicatorType, hasType := stringified(attribute["type"])
		value, hasValue := stringified(attribute["value"])
		if !hasType || !hasValue {
			continue
		}
		uuid, _ := stringified(attribute["uuid"])
		indicatorID := ""
		if uuid != "" {
			indicatorID = mispIndicatorPrefix + uuid
		}
		indicators = append(indicators, domain.Indicator{
			IndicatorID:    indicatorID,
			Type:           indicatorType,
			Value:          value,
			SourceFeed:     mispFixtureSourceFeed,
			SourceRecordID: uuid,
			FetchedAt:      fetchedAt,
			ValidUntil:     time.Time{},
			Revoked:        false,
			TenantID:       domain.GlobalTenantID,
		})
	}
	return indicators, nil
}

func mispAttributeArray(response string) ([]any, error) {
	if response == "" {
		return nil, domain.NewQuarantine("MISP attributes response must not be null")
	}
	var root any
	if strings.TrimSpace(response) != "" {
		decoded, err := decodeJSONValue(response)
		if err != nil {
			return nil, domain.QuarantineWrap(err, "malformed MISP attributes response JSON")
		}
		root = decoded
	}
	object, ok := root.(map[string]any)
	if !ok {
		return nil, domain.NewQuarantine("MISP attributes response must be a JSON object")
	}
	attributes, ok := object["Attribute"].([]any)
	if !ok {
		return nil, nil
	}
	return attributes, nil
}

// decodeJSONValue decodes one JSON value using json.Number so numbers keep
// their original text, mirroring Jackson readTree.
func decodeJSONValue(text string) (any, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var root any
	if err := decoder.Decode(&root); err != nil {
		return nil, err
	}
	return root, nil
}
