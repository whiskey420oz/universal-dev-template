package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.Indicator;
import com.freshstartaegis.core.domain.IntelLookup;
import com.freshstartaegis.core.domain.IntelState;
import java.time.Duration;
import java.time.Instant;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Objects;
import java.util.Optional;

/**
 * In-memory threat-intel cache (cache-aside, RL04 section 4).
 *
 * <p>The cache is never treated as truth: every lookup flags provenance freshness instead of
 * trusting the entry. State precedence is revoked, then expired, then stale, then fresh; stale is
 * served flagged here, never silently as fresh. {@link #refresh(List)} upserts by {@code (tenantId,
 * sourceFeed, sourceRecordId)} with the later {@code fetchedAt} winning per key, so redelivery of
 * an older or equal record is a no-op. Lookups take the current instant from the caller; nothing
 * reads a clock.
 *
 * <p>Tenant (ADR-0009 section 4): indicators are private to their tenant by default. {@code
 * refresh} rejects any indicator with a null/blank {@code tenantId} with {@link
 * IllegalArgumentException} before upserting anything (the literal {@code "global"} is of course
 * allowed: it is the explicit public-feed classification, see {@link Indicator#GLOBAL_TENANT_ID});
 * a null list/entry keeps the legacy no-op/skip behaviour. {@link #lookup(String, String, String,
 * Instant)} requires a non-blank tenant and searches the exact tenant first, falling back to {@code
 * "global"} only on an exact miss; when both an exact-tenant and a global indicator match, the
 * exact-tenant one wins regardless of {@code fetchedAt}. Within one tier the latest {@code
 * fetchedAt} wins, as before.
 */
public final class ThreatIntelService {

  private final Duration staleAfter;
  private final Map<SourceKey, Indicator> cache = new LinkedHashMap<>();

  public ThreatIntelService(Duration staleAfter) {
    this.staleAfter = Objects.requireNonNull(staleAfter, "staleAfter must not be null");
  }

  public int refresh(List<Indicator> fetched) {
    if (fetched == null || fetched.isEmpty()) {
      return 0;
    }
    // Validate every tenant up front so a rejected refresh upserts nothing (not partial).
    for (Indicator indicator : fetched) {
      if (indicator != null && (indicator.tenantId() == null || indicator.tenantId().isBlank())) {
        throw new IllegalArgumentException("tenantId must not be null or blank");
      }
    }
    int upserted = 0;
    for (Indicator indicator : fetched) {
      if (indicator == null) {
        continue;
      }
      SourceKey key =
          new SourceKey(indicator.tenantId(), indicator.sourceFeed(), indicator.sourceRecordId());
      Indicator existing = cache.get(key);
      if (existing == null || isLater(indicator.fetchedAt(), existing.fetchedAt())) {
        cache.put(key, indicator);
        upserted++;
      }
    }
    return upserted;
  }

  public Optional<IntelLookup> lookup(String type, String value, String tenantId, Instant now) {
    if (tenantId == null || tenantId.isBlank()) {
      throw new IllegalArgumentException("tenantId must not be null or blank");
    }
    Objects.requireNonNull(now, "now must not be null");
    Indicator exact = null;
    Indicator global = null;
    for (Indicator candidate : cache.values()) {
      if (!Objects.equals(candidate.type(), type) || !Objects.equals(candidate.value(), value)) {
        continue;
      }
      if (tenantId.equals(candidate.tenantId())) {
        if (exact == null || isLater(candidate.fetchedAt(), exact.fetchedAt())) {
          exact = candidate;
        }
      } else if (Indicator.GLOBAL_TENANT_ID.equals(candidate.tenantId())) {
        if (global == null || isLater(candidate.fetchedAt(), global.fetchedAt())) {
          global = candidate;
        }
      }
    }
    Indicator best = exact != null ? exact : global;
    if (best == null) {
      return Optional.empty();
    }
    return Optional.of(new IntelLookup(best, stateOf(best, now)));
  }

  private IntelState stateOf(Indicator indicator, Instant now) {
    if (indicator.revoked()) {
      return IntelState.REVOKED;
    }
    if (indicator.validUntil() != null && now.isAfter(indicator.validUntil())) {
      return IntelState.EXPIRED;
    }
    if (indicator.fetchedAt() == null || indicator.fetchedAt().plus(staleAfter).isBefore(now)) {
      return IntelState.STALE;
    }
    return IntelState.FRESH;
  }

  private static boolean isLater(Instant candidate, Instant existing) {
    if (candidate == null) {
      return false;
    }
    if (existing == null) {
      return true;
    }
    return candidate.isAfter(existing);
  }

  private record SourceKey(String tenantId, String sourceFeed, String sourceRecordId) {}
}
