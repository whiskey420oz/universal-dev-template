package com.freshstartaegis.core.domain;

/** Freshness state of a cached {@link Indicator} (RL04 section 4). */
public enum IntelState {
  FRESH,
  STALE,
  EXPIRED,
  REVOKED
}
