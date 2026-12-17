package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.AuditStore;
import com.freshstartaegis.core.domain.IdentityPort;
import com.freshstartaegis.core.domain.ScanJob;
import com.freshstartaegis.core.domain.ScanJobState;
import com.freshstartaegis.core.domain.ScanJobStore;
import com.freshstartaegis.core.domain.ScanKind;
import com.freshstartaegis.core.domain.ScanRunnerPort;
import java.time.Instant;
import java.util.List;
import java.util.Optional;

/**
 * Async exposure-scan job lifecycle (RL04 section 1: Amass/Nuclei/Naabu async exposure-scan job
 * port; out of real-time pipeline scope, future event sources only here).
 *
 * <p>Path enforced here: {@code QUEUED -> RUNNING -> COMPLETED|FAILED}, with {@code CANCELLED}
 * reachable from {@code QUEUED} only. {@code COMPLETED}, {@code FAILED} and {@code CANCELLED} are
 * terminal. Submission is idempotent on the caller-supplied idempotency key: resubmitting the same
 * key with the same kind and target returns the existing job unchanged (audited {@code
 * SUBMIT_DEDUPED}); the same key with a different kind or target is rejected with {@link
 * IllegalArgumentException} ("idempotency key conflict") and stores nothing new. New jobs get
 * deterministic ids {@code "scan-1"}, {@code "scan-2"}, ... in submission order; only a newly
 * created job consumes a sequence number. Every successful transition is audited with the
 * caller-supplied actor and instant; no transition reads a clock.
 *
 * <p>Authorization gate (S5, deny-by-default): {@link #submit}, {@link #poll} and {@link #cancel}
 * first require a non-blank actor (blank actor raises {@link IllegalArgumentException} before any
 * authorization check and writes no audit record) and {@code identityPort.authorize(actor,
 * "scan.manage")}. A denied actor is audited as {@code AUTH_DENIED} (with the attempted action —
 * {@code SUBMIT}, {@code POLL} or {@code CANCEL} — as the audit detail) and then rejected with
 * {@code IllegalStateException("unauthorized")}; nothing is mutated and no sequence number is
 * consumed. The gate runs before field, idempotency and unknown-id checks, mirroring {@code
 * EnrolmentService} (blank actor, authorization, then field checks): a denied actor submitting
 * blank fields therefore gets the {@code AUTH_DENIED} rejection, not an {@link
 * IllegalArgumentException}. For {@code submit} there is no job id before creation, so the {@code
 * AUTH_DENIED} target is the caller-supplied idempotency key, or the literal {@code "scan"} if that
 * key is null (by analogy with {@code PolicyLifecycleService.propose}). Stub simplification: {@link
 * #poll} is gated like a mutation even though it also reads state, because in this stub polling is
 * what executes the scan; the passive lookups {@link #get(String)}, {@link #jobs()} and {@link
 * #auditTrail()} are not gated (consistent with the other lifecycle services).
 *
 * <p>Execution is synchronous in this stub: polling a {@code QUEUED} job transitions it to {@code
 * RUNNING} (audited {@code RUNNING}) and immediately invokes the {@link ScanRunnerPort} on the same
 * call — success stores {@code COMPLETED} with the runner's result summary (audited {@code
 * COMPLETED} with the result as the audit detail), while a runner {@link RuntimeException} stores
 * {@code FAILED} with a {@code null} result summary (audited {@code FAILED} with the exception
 * message as the audit detail; the exception is not propagated). The {@code RUNNING} state
 * therefore never persists externally: it is observable only in the audit trail, never as the
 * stored state after {@link #poll} returns, and a real async runner would replace this later.
 * Polling an already {@code COMPLETED}/{@code FAILED}/{@code CANCELLED} job returns it unchanged
 * and writes no audit record. Unknown job ids raise {@link IllegalArgumentException} from {@link
 * #poll}, {@link #cancel} and {@link #get}; cancelling a non-{@code QUEUED} job raises {@link
 * IllegalStateException}. Submission field checks ({@code kind} non-null, {@code target}, {@code
 * tenantId} and idempotency key non-blank) run after the authorization gate.
 *
 * <p>Tenant (ADR-0009 section 4): {@link #submit(ScanKind, String, String, String, String,
 * Instant)} takes the server-derived {@code tenantId} after {@code target} and before {@code
 * idempotencyKey}; a blank tenant raises {@link IllegalArgumentException} after the gate. The
 * submitted {@link ScanJob} carries the tenant and every audit record carries the job's tenant; an
 * {@code AUTH_DENIED} {@code SUBMIT} audit carries the attempted tenant, and denied {@code
 * POLL}/{@code CANCEL} audits carry the existing job's tenant when known, else {@code null}. The
 * idempotency match now also requires the same tenant: resubmitting a key under a different tenant
 * is an idempotency-key conflict rather than returning another tenant's job. Scan-job records are
 * backed by a {@link ScanJobStore}; the audit trail lives in the injected {@link AuditStore} (this
 * service's own disjoint instance), so it likewise survives a restart when a durable audit store is
 * wired.
 */
public final class ExposureScanService {

  private static final String MANAGE_ACTION = "scan.manage";

  private final IdentityPort identityPort;
  private final ScanRunnerPort scanRunnerPort;
  private final ScanJobStore scanJobStore;
  private final AuditStore auditStore;
  private int nextSequence;

  public ExposureScanService(
      IdentityPort identityPort,
      ScanRunnerPort scanRunnerPort,
      ScanJobStore scanJobStore,
      AuditStore auditStore) {
    if (identityPort == null) {
      throw new IllegalArgumentException("identityPort must not be null");
    }
    if (scanRunnerPort == null) {
      throw new IllegalArgumentException("scanRunnerPort must not be null");
    }
    if (scanJobStore == null) {
      throw new IllegalArgumentException("scanJobStore must not be null");
    }
    if (auditStore == null) {
      throw new IllegalArgumentException("auditStore must not be null");
    }
    this.identityPort = identityPort;
    this.scanRunnerPort = scanRunnerPort;
    this.scanJobStore = scanJobStore;
    this.auditStore = auditStore;
    // Jobs are never deleted from the store, so seeding from the stored count keeps the
    // generated "scan-<n>" ids unique across a restart over a durable store.
    this.nextSequence = scanJobStore.countAll();
  }

  public ScanJob submit(
      ScanKind kind,
      String target,
      String tenantId,
      String idempotencyKey,
      String actor,
      Instant at) {
    requireAuthorized(
        actor,
        "SUBMIT",
        idempotencyKey != null ? idempotencyKey : "scan",
        at,
        blankToNull(tenantId));
    if (kind == null) {
      throw new IllegalArgumentException("kind must not be null");
    }
    requireNonBlank(target, "target");
    requireNonBlank(tenantId, "tenantId");
    requireNonBlank(idempotencyKey, "idempotencyKey");
    Optional<ScanJob> existing = scanJobStore.findByIdempotencyKey(idempotencyKey);
    if (existing.isPresent()) {
      ScanJob matched = existing.get();
      if (matched.kind() == kind
          && matched.target().equals(target)
          && matched.tenantId() != null
          && matched.tenantId().equals(tenantId)) {
        addAudit(actor, "SUBMIT_DEDUPED", matched.jobId(), at, null, matched.tenantId());
        return matched;
      }
      throw new IllegalArgumentException("idempotency key conflict");
    }
    String jobId = "scan-" + (++nextSequence);
    ScanJob created =
        new ScanJob(
            jobId, kind, target, ScanJobState.QUEUED, at, actor, idempotencyKey, null, tenantId);
    scanJobStore.save(created);
    addAudit(actor, "SUBMIT", jobId, at, null, tenantId);
    return created;
  }

  public ScanJob poll(String jobId, String actor, Instant at) {
    requireAuthorized(actor, "POLL", jobId, at, tenantOfJob(jobId));
    ScanJob current = requireJob(jobId);
    if (current.state() != ScanJobState.QUEUED) {
      return current;
    }
    ScanJob running = current.withState(ScanJobState.RUNNING);
    scanJobStore.save(running);
    addAudit(actor, "RUNNING", jobId, at, null, current.tenantId());
    try {
      String result = scanRunnerPort.run(current.kind(), current.target());
      ScanJob completed = running.withStateAndResult(ScanJobState.COMPLETED, result);
      scanJobStore.save(completed);
      addAudit(actor, "COMPLETED", jobId, at, result, current.tenantId());
      return completed;
    } catch (RuntimeException e) {
      ScanJob failed = running.withStateAndResult(ScanJobState.FAILED, null);
      scanJobStore.save(failed);
      addAudit(actor, "FAILED", jobId, at, e.getMessage(), current.tenantId());
      return failed;
    }
  }

  public ScanJob cancel(String jobId, String actor, Instant at) {
    requireAuthorized(actor, "CANCEL", jobId, at, tenantOfJob(jobId));
    ScanJob current = requireJob(jobId);
    if (current.state() != ScanJobState.QUEUED) {
      throw new IllegalStateException("job must be QUEUED to cancel: " + jobId);
    }
    ScanJob cancelled = current.withState(ScanJobState.CANCELLED);
    scanJobStore.save(cancelled);
    addAudit(actor, "CANCEL", jobId, at, null, current.tenantId());
    return cancelled;
  }

  /** Returns the job for {@code jobId}; unknown ids raise {@link IllegalArgumentException}. */
  public ScanJob get(String jobId) {
    return requireJob(jobId);
  }

  /** Returns an unmodifiable copy of all scan jobs, in submission order. */
  public List<ScanJob> jobs() {
    return List.copyOf(scanJobStore.findAll());
  }

  public List<AuditRecord> auditTrail() {
    return List.copyOf(auditStore.findAll());
  }

  private void requireAuthorized(
      String actor, String action, String targetIdForAudit, Instant at, String tenantIdForAudit) {
    requireNonBlank(actor, "actor");
    if (!identityPort.authorize(actor, MANAGE_ACTION)) {
      addAudit(actor, "AUTH_DENIED", targetIdForAudit, at, action, tenantIdForAudit);
      throw new IllegalStateException("unauthorized");
    }
  }

  private ScanJob requireJob(String jobId) {
    requireNonBlank(jobId, "jobId");
    return scanJobStore
        .findByJobId(jobId)
        .orElseThrow(() -> new IllegalArgumentException("unknown jobId: " + jobId));
  }

  private void addAudit(
      String actor, String action, String targetId, Instant at, String detail, String tenantId) {
    auditStore.append(new AuditRecord(actor, action, targetId, at, detail, tenantId));
  }

  /** Tenant of the stored job, or {@code null} when unknown (for denied audits). */
  private String tenantOfJob(String jobId) {
    if (jobId == null) {
      return null;
    }
    return scanJobStore.findByJobId(jobId).map(job -> blankToNull(job.tenantId())).orElse(null);
  }

  private static String blankToNull(String value) {
    return value == null || value.isBlank() ? null : value;
  }

  private static void requireNonBlank(String value, String fieldName) {
    if (value == null || value.isBlank()) {
      throw new IllegalArgumentException(fieldName + " must not be null or blank");
    }
  }
}
