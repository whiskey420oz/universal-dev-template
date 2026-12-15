package com.freshstartaegis.core.domain;

/** Enforcement disposition of a normalized event (DOM-2 vocabulary). */
public enum Disposition {
  ALLOWED,
  DETECTED,
  PREVENTED,
  UNRESOLVED,
  INCIDENT
}
