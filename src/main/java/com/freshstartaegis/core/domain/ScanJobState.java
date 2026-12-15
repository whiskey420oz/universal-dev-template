package com.freshstartaegis.core.domain;

/**
 * Lifecycle state of an async exposure-scan job (RL04 section 1: async exposure-scan job port; out
 * of real-time pipeline scope).
 *
 * <p>Path enforced by {@code ExposureScanService}: {@code QUEUED -> RUNNING -> COMPLETED|FAILED},
 * with {@code CANCELLED} reachable from {@code QUEUED} only. {@code COMPLETED}, {@code FAILED} and
 * {@code CANCELLED} are terminal.
 */
public enum ScanJobState {
  QUEUED,
  RUNNING,
  COMPLETED,
  FAILED,
  CANCELLED
}
