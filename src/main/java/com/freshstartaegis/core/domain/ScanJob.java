package com.freshstartaegis.core.domain;

import java.time.Instant;

/**
 * One async exposure-scan job (RL04 section 1: async exposure-scan job port; out of real-time
 * pipeline scope).
 *
 * <p>Immutable. {@code resultSummary} is nullable: it is {@code null} until a scan completes
 * successfully (and stays {@code null} for {@code FAILED} and {@code CANCELLED} jobs). Lifecycle
 * transitions are made by copying via {@link #withState(ScanJobState)} / {@link
 * #withResult(String)} / {@link #withStateAndResult(ScanJobState, String)}; the lifecycle rules
 * themselves live in {@code ExposureScanService}.
 */
public record ScanJob(
    String jobId,
    ScanKind kind,
    String target,
    ScanJobState state,
    Instant submittedAt,
    String submittedBy,
    String idempotencyKey,
    String resultSummary) {

  /** Returns a copy of this job with the given lifecycle state, preserving the result summary. */
  public ScanJob withState(ScanJobState newState) {
    return new ScanJob(
        jobId, kind, target, newState, submittedAt, submittedBy, idempotencyKey, resultSummary);
  }

  /** Returns a copy of this job with the given result summary, preserving the lifecycle state. */
  public ScanJob withResult(String newResultSummary) {
    return new ScanJob(
        jobId, kind, target, state, submittedAt, submittedBy, idempotencyKey, newResultSummary);
  }

  /** Returns a copy of this job with the given lifecycle state and result summary. */
  public ScanJob withStateAndResult(ScanJobState newState, String newResultSummary) {
    return new ScanJob(
        jobId, kind, target, newState, submittedAt, submittedBy, idempotencyKey, newResultSummary);
  }
}
