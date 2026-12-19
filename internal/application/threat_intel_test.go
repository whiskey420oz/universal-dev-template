package application

import (
	"testing"
	"time"

	"aegis-core/internal/domain"
)

var (
	threatIntelFetched    = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	threatIntelStaleAfter = 24 * time.Hour
)

func threatIntelTestIndicator(
	indicatorID, tenantID string,
	fetchedAt, validUntil time.Time,
	revoked bool,
) domain.Indicator {
	return domain.Indicator{
		IndicatorID:    indicatorID,
		Type:           "ip",
		Value:          "203.0.113.10",
		SourceFeed:     "feed-a",
		SourceRecordID: "record-1",
		FetchedAt:      fetchedAt,
		ValidUntil:     validUntil,
		Revoked:        revoked,
		TenantID:       tenantID,
	}
}

func threatIntelLookup(t *testing.T, service *ThreatIntelService, now time.Time) domain.IntelLookup {
	t.Helper()
	lookup, found, err := service.Lookup("ip", "203.0.113.10", "tenant-a", now)
	if err != nil {
		t.Fatalf("Lookup returned error: %v", err)
	}
	if !found {
		t.Fatal("Lookup found = false, want true")
	}
	return lookup
}

func TestThreatIntelFreshWithinTTL(t *testing.T) {
	service := NewThreatIntelService(threatIntelStaleAfter)
	indicator := threatIntelTestIndicator(
		"ind-1", "tenant-a", threatIntelFetched, threatIntelFetched.Add(7*24*time.Hour), false)
	upserted, err := service.Refresh([]domain.Indicator{indicator})
	if err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	if upserted != 1 {
		t.Fatalf("upserted = %d, want 1", upserted)
	}

	lookup := threatIntelLookup(t, service, threatIntelFetched.Add(time.Hour))
	if lookup.State != domain.IntelStateFresh {
		t.Fatalf("state = %s, want FRESH", lookup.State)
	}
	if lookup.Indicator.IndicatorID != "ind-1" {
		t.Fatalf("indicatorId = %q, want ind-1", lookup.Indicator.IndicatorID)
	}
	atBoundary := threatIntelLookup(t, service, threatIntelFetched.Add(threatIntelStaleAfter))
	if atBoundary.State != domain.IntelStateFresh {
		t.Fatalf("state at boundary = %s, want FRESH", atBoundary.State)
	}
}

func TestThreatIntelStaleAfterTTLBeforeValidUntil(t *testing.T) {
	service := NewThreatIntelService(threatIntelStaleAfter)
	if _, err := service.Refresh([]domain.Indicator{
		threatIntelTestIndicator(
			"ind-1", "tenant-a", threatIntelFetched, threatIntelFetched.Add(7*24*time.Hour), false),
	}); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}

	lookup := threatIntelLookup(t, service, threatIntelFetched.Add(25*time.Hour))
	if lookup.State != domain.IntelStateStale {
		t.Fatalf("state = %s, want STALE", lookup.State)
	}
}

func TestThreatIntelExpiredAfterValidUntil(t *testing.T) {
	service := NewThreatIntelService(threatIntelStaleAfter)
	if _, err := service.Refresh([]domain.Indicator{
		threatIntelTestIndicator(
			"ind-1", "tenant-a", threatIntelFetched, threatIntelFetched.Add(2*24*time.Hour), false),
	}); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}

	lookup := threatIntelLookup(t, service, threatIntelFetched.Add(3*24*time.Hour))
	if lookup.State != domain.IntelStateExpired {
		t.Fatalf("state = %s, want EXPIRED", lookup.State)
	}
}

func TestThreatIntelRevokedWinsOverFreshDates(t *testing.T) {
	service := NewThreatIntelService(threatIntelStaleAfter)
	if _, err := service.Refresh([]domain.Indicator{
		threatIntelTestIndicator(
			"ind-1", "tenant-a", threatIntelFetched, threatIntelFetched.Add(7*24*time.Hour), true),
	}); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}

	lookup := threatIntelLookup(t, service, threatIntelFetched.Add(time.Hour))
	if lookup.State != domain.IntelStateRevoked {
		t.Fatalf("state = %s, want REVOKED", lookup.State)
	}
}

func TestThreatIntelRefreshDedupeByTenantSourceFeedAndRecordIDLatestFetchedAtWins(t *testing.T) {
	service := NewThreatIntelService(threatIntelStaleAfter)
	older := threatIntelTestIndicator("ind-old", "tenant-a", threatIntelFetched, time.Time{}, false)
	newer := threatIntelTestIndicator(
		"ind-new", "tenant-a", threatIntelFetched.Add(time.Hour), time.Time{}, false)

	upserted, err := service.Refresh([]domain.Indicator{older, newer})
	if err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	if upserted != 2 {
		t.Fatalf("upserted = %d, want 2", upserted)
	}
	lookup := threatIntelLookup(t, service, threatIntelFetched.Add(2*time.Hour))
	if lookup.Indicator.IndicatorID != "ind-new" {
		t.Fatalf("indicatorId = %q, want ind-new", lookup.Indicator.IndicatorID)
	}

	upserted, err = service.Refresh([]domain.Indicator{older})
	if err != nil {
		t.Fatalf("second Refresh returned error: %v", err)
	}
	if upserted != 0 {
		t.Fatalf("second upserted = %d, want 0", upserted)
	}
	lookup = threatIntelLookup(t, service, threatIntelFetched.Add(2*time.Hour))
	if lookup.Indicator.IndicatorID != "ind-new" {
		t.Fatalf("after stale redelivery indicatorId = %q, want ind-new", lookup.Indicator.IndicatorID)
	}
}

func TestThreatIntelLookupMissIsEmpty(t *testing.T) {
	service := NewThreatIntelService(threatIntelStaleAfter)
	if _, err := service.Refresh([]domain.Indicator{
		threatIntelTestIndicator("ind-1", "tenant-a", threatIntelFetched, time.Time{}, false),
	}); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}

	if _, found, err := service.Lookup("ip", "198.51.100.9", "tenant-a", threatIntelFetched); err != nil {
		t.Fatalf("Lookup returned error: %v", err)
	} else if found {
		t.Fatal("Lookup for unknown value found = true, want false")
	}
	empty := NewThreatIntelService(threatIntelStaleAfter)
	if _, found, err := empty.Lookup("ip", "203.0.113.10", "tenant-a", threatIntelFetched); err != nil {
		t.Fatalf("Lookup on empty service returned error: %v", err)
	} else if found {
		t.Fatal("Lookup on empty service found = true, want false")
	}
}
