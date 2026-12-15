package com.freshstartaegis.core;

import com.freshstartaegis.core.application.ThreatIntelService;
import com.freshstartaegis.core.domain.Indicator;
import com.freshstartaegis.core.domain.IntelLookup;
import com.freshstartaegis.core.domain.IntelState;
import java.time.Duration;
import java.time.Instant;
import java.util.Arrays;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

class ThreatIntelTest {

  private static final Instant FETCHED = Instant.parse("2026-12-15T00:00:00Z");
  private static final Duration STALE_AFTER = Duration.ofHours(24);

  private final ThreatIntelService service = new ThreatIntelService(STALE_AFTER);

  @Test
  void freshWithinTtl() {
    Indicator indicator =
        indicator("ind-1", "tenant-a", FETCHED, FETCHED.plus(Duration.ofDays(7)), false);
    Assertions.assertEquals(1, service.refresh(Arrays.asList(indicator, null)));

    IntelLookup lookup = lookup(FETCHED.plus(Duration.ofHours(1)));
    Assertions.assertEquals(IntelState.FRESH, lookup.state());
    Assertions.assertEquals("ind-1", lookup.indicator().indicatorId());
    Assertions.assertEquals(IntelState.FRESH, lookup(FETCHED.plus(STALE_AFTER)).state());
  }

  @Test
  void staleAfterTtlBeforeValidUntil() {
    service.refresh(
        List.of(indicator("ind-1", "tenant-a", FETCHED, FETCHED.plus(Duration.ofDays(7)), false)));

    IntelLookup lookup = lookup(FETCHED.plus(Duration.ofHours(25)));

    Assertions.assertEquals(IntelState.STALE, lookup.state());
  }

  @Test
  void expiredAfterValidUntil() {
    service.refresh(
        List.of(indicator("ind-1", "tenant-a", FETCHED, FETCHED.plus(Duration.ofDays(2)), false)));

    IntelLookup lookup = lookup(FETCHED.plus(Duration.ofDays(3)));

    Assertions.assertEquals(IntelState.EXPIRED, lookup.state());
  }

  @Test
  void revokedWinsOverFreshDates() {
    service.refresh(
        List.of(indicator("ind-1", "tenant-a", FETCHED, FETCHED.plus(Duration.ofDays(7)), true)));

    IntelLookup lookup = lookup(FETCHED.plus(Duration.ofHours(1)));

    Assertions.assertEquals(IntelState.REVOKED, lookup.state());
  }

  @Test
  void refreshDedupeByTenantSourceFeedAndRecordIdLatestFetchedAtWins() {
    Indicator older = indicator("ind-old", "tenant-a", FETCHED, null, false);
    Indicator newer =
        indicator("ind-new", "tenant-a", FETCHED.plus(Duration.ofHours(1)), null, false);

    Assertions.assertEquals(2, service.refresh(List.of(older, newer)));
    Assertions.assertEquals(
        "ind-new", lookup(FETCHED.plus(Duration.ofHours(2))).indicator().indicatorId());

    Assertions.assertEquals(0, service.refresh(List.of(older)));
    Assertions.assertEquals(
        "ind-new", lookup(FETCHED.plus(Duration.ofHours(2))).indicator().indicatorId());
  }

  @Test
  void lookupMissIsEmpty() {
    service.refresh(List.of(indicator("ind-1", "tenant-a", FETCHED, null, false)));

    Assertions.assertTrue(service.lookup("ip", "198.51.100.9", "tenant-a", FETCHED).isEmpty());
    Assertions.assertTrue(
        new ThreatIntelService(STALE_AFTER)
            .lookup("ip", "203.0.113.10", "tenant-a", FETCHED)
            .isEmpty());
  }

  private IntelLookup lookup(Instant now) {
    return service.lookup("ip", "203.0.113.10", "tenant-a", now).orElseThrow();
  }

  private static Indicator indicator(
      String indicatorId, String tenantId, Instant fetchedAt, Instant validUntil, boolean revoked) {
    return new Indicator(
        indicatorId,
        "ip",
        "203.0.113.10",
        "feed-a",
        "record-1",
        fetchedAt,
        validUntil,
        revoked,
        tenantId);
  }
}
