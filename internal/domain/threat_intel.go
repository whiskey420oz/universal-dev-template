package domain

import "time"

// GlobalTenantID is the tenant classification for explicitly public-feed
// indicators, visible to all tenants as a fallback only.
const GlobalTenantID = "global"

// Indicator is a cached threat-intel indicator with provenance (RL04 section
// 4).
//
// ValidUntil is zero when the source feed supplies no expiry. FetchedAt is
// when Core fetched the record, not the source's own timestamp; zero
// represents a null fetchedAt. Indicators are private to their tenant by
// default; the literal GlobalTenantID is the sole shared classification.
type Indicator struct {
	IndicatorID    string
	Type           string
	Value          string
	SourceFeed     string
	SourceRecordID string
	FetchedAt      time.Time
	ValidUntil     time.Time
	Revoked        bool
	TenantID       string
}

// IntelState is the freshness state of a cached Indicator (RL04 section 4).
type IntelState string

const (
	IntelStateFresh   IntelState = "FRESH"
	IntelStateStale   IntelState = "STALE"
	IntelStateExpired IntelState = "EXPIRED"
	IntelStateRevoked IntelState = "REVOKED"
)

// IntelLookup is a cached indicator together with its freshness state at
// lookup time.
type IntelLookup struct {
	Indicator Indicator
	State     IntelState
}
