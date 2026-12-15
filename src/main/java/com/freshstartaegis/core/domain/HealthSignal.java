package com.freshstartaegis.core.domain;

/** Health signal vocabulary reporting actual state (ADR-0002 section 4). */
public enum HealthSignal {
  LINK,
  FORWARDING,
  INSPECTION,
  RULES,
  PIPELINE,
  BYPASS_ACTUAL,
  WATCHDOG
}
