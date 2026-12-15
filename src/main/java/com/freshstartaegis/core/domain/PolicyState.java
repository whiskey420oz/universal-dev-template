package com.freshstartaegis.core.domain;

/** Lifecycle state of a versioned {@link Policy} (RL04 section 4). */
public enum PolicyState {
  DRAFT,
  IN_REVIEW,
  APPROVED,
  DEPLOYED,
  REJECTED,
  SUPERSEDED
}
