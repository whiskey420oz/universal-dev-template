package application

import (
	"time"

	"aegis-core/internal/domain"
)

type sourceKey struct {
	tenantID       string
	sourceFeed     string
	sourceRecordID string
}

// ThreatIntelService is the in-memory threat-intel cache (cache-aside, RL04
// section 4).
//
// The cache is never treated as truth: every lookup flags provenance freshness.
// State precedence is REVOKED, then EXPIRED, then STALE, then FRESH; stale is
// served flagged, never silently as fresh. Refresh upserts by
// (tenantId, sourceFeed, sourceRecordId) with the strictly later fetchedAt
// winning; redelivery of an older or equal record is a no-op. Lookups take the
// current instant from the caller; nothing reads a clock.
//
// Tenant visibility (ADR-0009 section 4): indicators are private to their
// tenant; the literal "global" is the explicit public-feed classification.
// Refresh validates every tenant before upserting anything. Lookup requires a
// non-blank tenant and searches the exact tenant first, falling back to
// "global" only on an exact miss; an exact-tenant match wins regardless of
// fetchedAt. Within one tier the latest fetchedAt wins, and insertion order
// breaks ties.
type ThreatIntelService struct {
	staleAfter time.Duration
	cache      map[sourceKey]domain.Indicator
	order      []sourceKey
}

// NewThreatIntelService builds a cache with the given staleness horizon.
func NewThreatIntelService(staleAfter time.Duration) *ThreatIntelService {
	return &ThreatIntelService{
		staleAfter: staleAfter,
		cache:      make(map[sourceKey]domain.Indicator),
		order:      make([]sourceKey, 0),
	}
}

// Refresh upserts the fetched indicators and returns how many were stored
// (new keys or strictly later fetchedAt). A blank tenant anywhere rejects the
// whole refresh before any upsert.
func (s *ThreatIntelService) Refresh(fetched []domain.Indicator) (int, error) {
	if len(fetched) == 0 {
		return 0, nil
	}
	for i := range fetched {
		if isBlank(fetched[i].TenantID) {
			return 0, domain.NewValidationError("tenantId must not be null or blank")
		}
	}
	upserted := 0
	for i := range fetched {
		indicator := fetched[i]
		key := sourceKey{
			tenantID:       indicator.TenantID,
			sourceFeed:     indicator.SourceFeed,
			sourceRecordID: indicator.SourceRecordID,
		}
		existing, present := s.cache[key]
		if !present || isLater(indicator.FetchedAt, existing.FetchedAt) {
			if !present {
				s.order = append(s.order, key)
			}
			s.cache[key] = indicator
			upserted++
		}
	}
	return upserted, nil
}

// Lookup returns the freshest matching indicator for tenantID and its state at
// now, preferring the exact tenant over global.
func (s *ThreatIntelService) Lookup(typ, value, tenantID string, now time.Time) (domain.IntelLookup, bool, error) {
	if isBlank(tenantID) {
		return domain.IntelLookup{}, false, domain.NewValidationError("tenantId must not be null or blank")
	}
	if now.IsZero() {
		return domain.IntelLookup{}, false, domain.NewValidationError("now must not be null")
	}
	hasExact := false
	var exact domain.Indicator
	hasGlobal := false
	var global domain.Indicator
	for _, key := range s.order {
		candidate := s.cache[key]
		if candidate.Type != typ || candidate.Value != value {
			continue
		}
		switch candidate.TenantID {
		case tenantID:
			if !hasExact || isLater(candidate.FetchedAt, exact.FetchedAt) {
				exact = candidate
				hasExact = true
			}
		case domain.GlobalTenantID:
			if !hasGlobal || isLater(candidate.FetchedAt, global.FetchedAt) {
				global = candidate
				hasGlobal = true
			}
		}
	}
	if hasExact {
		return domain.IntelLookup{Indicator: exact, State: s.stateOf(exact, now)}, true, nil
	}
	if hasGlobal {
		return domain.IntelLookup{Indicator: global, State: s.stateOf(global, now)}, true, nil
	}
	return domain.IntelLookup{}, false, nil
}

func (s *ThreatIntelService) stateOf(indicator domain.Indicator, now time.Time) domain.IntelState {
	if indicator.Revoked {
		return domain.IntelStateRevoked
	}
	if !indicator.ValidUntil.IsZero() && now.After(indicator.ValidUntil) {
		return domain.IntelStateExpired
	}
	if indicator.FetchedAt.IsZero() || indicator.FetchedAt.Add(s.staleAfter).Before(now) {
		return domain.IntelStateStale
	}
	return domain.IntelStateFresh
}

func isLater(candidate, existing time.Time) bool {
	if candidate.IsZero() {
		return false
	}
	if existing.IsZero() {
		return true
	}
	return candidate.After(existing)
}
