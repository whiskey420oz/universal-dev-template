package com.freshstartaegis.core.domain;

/** Per-signal health status; only OK counts toward go-live inspecting. */
public enum SignalStatus {
  OK,
  DEGRADED,
  CRITICAL,
  UNKNOWN
}
