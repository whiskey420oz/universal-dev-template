package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.HealthSignal;
import com.freshstartaegis.core.domain.SignalStatus;
import com.freshstartaegis.core.domain.WorkflowState;
import java.util.EnumMap;
import java.util.EnumSet;
import java.util.Map;
import java.util.Set;

/** Minimal RL06 S0-S11 workflow simulator over stub contracts (no hardware claims). */
public final class WorkflowSimulator {

  private static final Map<WorkflowState, Set<WorkflowState>> ALLOWED_NEXT = allowedNext();

  private final HealthEvaluator healthEvaluator = new HealthEvaluator();
  private WorkflowState currentState;
  private WorkflowState preFailureState;
  private String failureReason;

  public WorkflowSimulator() {
    this(WorkflowState.MEDIA_VERIFICATION);
  }

  public WorkflowSimulator(WorkflowState initialState) {
    if (initialState == null) {
      throw new IllegalArgumentException("initialState must not be null");
    }
    this.currentState = initialState;
  }

  public WorkflowState currentState() {
    return currentState;
  }

  /** Reason passed to {@link #fail(String)}, or {@code null} if no failure is recorded. */
  public String failureReason() {
    return failureReason;
  }

  /** State captured by {@link #fail(String)} as the resume target, or {@code null} if none. */
  public WorkflowState preFailureState() {
    return preFailureState;
  }

  /**
   * Whether the current state is {@code FAILED}. This is state-based: FAILED reached via {@link
   * #transitionTo(WorkflowState)} or {@link #restoreFromSnapshot(WorkflowState)} reports true even
   * though no failure reason is recorded for it.
   */
  public boolean isFailed() {
    return currentState == WorkflowState.FAILED;
  }

  /**
   * Injects a failure, recording the current state as the rollback target for {@link #resume()} and
   * moving directly to {@code FAILED} (bypassing the allowed-next map). Allowed from every state
   * except {@code FAILED} and {@code REJECTED}; in particular {@code NOT_GO_LIVE} may fail and
   * later resume to {@code NOT_GO_LIVE}.
   */
  public WorkflowState fail(String reason) {
    requireReason(reason);
    if (currentState == WorkflowState.FAILED || currentState == WorkflowState.REJECTED) {
      throw new IllegalStateException("cannot fail from " + currentState);
    }
    preFailureState = currentState;
    failureReason = reason;
    currentState = WorkflowState.FAILED;
    return currentState;
  }

  /**
   * Rolls back from {@code FAILED} to the state recorded by {@link #fail(String)}, clearing the
   * failure record. Rejected when not {@code FAILED} (so a second consecutive resume, or resume
   * after {@link #abort(String) abort}, always throws) and when no pre-failure state was recorded.
   */
  public WorkflowState resume() {
    if (currentState != WorkflowState.FAILED) {
      throw new IllegalStateException("cannot resume from " + currentState + ": not FAILED");
    }
    if (preFailureState == null) {
      throw new IllegalStateException("cannot resume: no pre-failure state recorded");
    }
    WorkflowState restored = preFailureState;
    currentState = restored;
    preFailureState = null;
    failureReason = null;
    return currentState;
  }

  /**
   * Aborts directly to {@code NOT_GO_LIVE} from any state except {@code FAILED}, bypassing the
   * allowed-next map. Abort records no failure ({@code preFailureState} and {@code failureReason}
   * are left untouched), so {@link #resume()} after abort is rejected. Aborting from {@code FAILED}
   * is rejected — resume first. Aborting from {@code NOT_GO_LIVE} is an idempotent no-op.
   */
  public WorkflowState abort(String reason) {
    requireReason(reason);
    if (currentState == WorkflowState.FAILED) {
      throw new IllegalStateException("cannot abort from FAILED; resume first");
    }
    if (currentState == WorkflowState.NOT_GO_LIVE) {
      return currentState;
    }
    currentState = WorkflowState.NOT_GO_LIVE;
    return currentState;
  }

  /**
   * Returns the current state as a snapshot. State only: any failure record is not carried over.
   */
  public WorkflowState snapshot() {
    return currentState;
  }

  /**
   * Creates a simulator positioned directly at {@code state} (the constructor seam sets the state
   * without consulting the allowed-next map) with no failure recorded. Restoring {@code FAILED}
   * therefore yields a simulator whose {@link #resume()} is rejected.
   */
  public static WorkflowSimulator restoreFromSnapshot(WorkflowState state) {
    if (state == null) {
      throw new IllegalArgumentException("state must not be null");
    }
    return new WorkflowSimulator(state);
  }

  private static void requireReason(String reason) {
    if (reason == null || reason.isBlank()) {
      throw new IllegalArgumentException("reason must not be blank");
    }
  }

  public void transitionTo(WorkflowState target) {
    Set<WorkflowState> allowed = ALLOWED_NEXT.getOrDefault(currentState, Set.of());
    if (target == null || !allowed.contains(target)) {
      throw new IllegalStateException(
          "illegal workflow transition: " + currentState + " -> " + target);
    }
    currentState = target;
  }

  /**
   * Decides the S11 go-live outcome from health signals and transitions to it.
   *
   * <p>All signals OK yields GO_LIVE_INSPECTING. Forwarding alive (LINK and FORWARDING OK) but not
   * all OK yields GO_LIVE_DEGRADED_UNINSPECTED. Anything else yields NOT_GO_LIVE. Never green
   * unless the health evaluator reports inspecting.
   */
  public WorkflowState goLiveComposite(Map<HealthSignal, SignalStatus> signals) {
    WorkflowState outcome = decideGoLive(signals);
    transitionTo(outcome);
    return currentState;
  }

  private WorkflowState decideGoLive(Map<HealthSignal, SignalStatus> signals) {
    if (healthEvaluator.evaluate(signals)) {
      return WorkflowState.GO_LIVE_INSPECTING;
    }
    if (signals != null
        && signals.get(HealthSignal.LINK) == SignalStatus.OK
        && signals.get(HealthSignal.FORWARDING) == SignalStatus.OK) {
      return WorkflowState.GO_LIVE_DEGRADED_UNINSPECTED;
    }
    return WorkflowState.NOT_GO_LIVE;
  }

  private static Map<WorkflowState, Set<WorkflowState>> allowedNext() {
    Map<WorkflowState, Set<WorkflowState>> allowed = new EnumMap<>(WorkflowState.class);
    allowed.put(
        WorkflowState.MEDIA_VERIFICATION,
        EnumSet.of(
            WorkflowState.INSTALLED_UNCONFIGURED, WorkflowState.REJECTED, WorkflowState.FAILED));
    allowed.put(
        WorkflowState.INSTALLED_UNCONFIGURED,
        EnumSet.of(WorkflowState.BOOT_INERT, WorkflowState.FAILED));
    allowed.put(
        WorkflowState.BOOT_INERT, EnumSet.of(WorkflowState.IDENTITY_STUB, WorkflowState.FAILED));
    allowed.put(
        WorkflowState.IDENTITY_STUB,
        EnumSet.of(
            WorkflowState.PLACEMENT_CONFIGURED, WorkflowState.REJECTED, WorkflowState.FAILED));
    allowed.put(
        WorkflowState.PLACEMENT_CONFIGURED,
        EnumSet.of(WorkflowState.CONFIG_VALIDATED, WorkflowState.REJECTED, WorkflowState.FAILED));
    allowed.put(
        WorkflowState.CONFIG_VALIDATED,
        EnumSet.of(WorkflowState.ORCHESTRATED, WorkflowState.FAILED));
    allowed.put(
        WorkflowState.ORCHESTRATED,
        EnumSet.of(WorkflowState.POLICY_VERIFIED, WorkflowState.FAILED));
    allowed.put(
        WorkflowState.POLICY_VERIFIED,
        EnumSet.of(WorkflowState.HEALTH_GATED, WorkflowState.FAILED));
    allowed.put(
        WorkflowState.HEALTH_GATED,
        EnumSet.of(
            WorkflowState.DISCOVERY_ACTIVE,
            WorkflowState.GO_LIVE_INSPECTING,
            WorkflowState.GO_LIVE_DEGRADED_UNINSPECTED,
            WorkflowState.NOT_GO_LIVE,
            WorkflowState.FAILED));
    allowed.put(
        WorkflowState.DISCOVERY_ACTIVE,
        EnumSet.of(
            WorkflowState.GO_LIVE_INSPECTING,
            WorkflowState.GO_LIVE_DEGRADED_UNINSPECTED,
            WorkflowState.NOT_GO_LIVE,
            WorkflowState.FAILED));
    allowed.put(WorkflowState.GO_LIVE_INSPECTING, EnumSet.of(WorkflowState.FAILED));
    allowed.put(
        WorkflowState.GO_LIVE_DEGRADED_UNINSPECTED,
        EnumSet.of(WorkflowState.HEALTH_GATED, WorkflowState.FAILED));
    allowed.put(
        WorkflowState.NOT_GO_LIVE, EnumSet.of(WorkflowState.HEALTH_GATED, WorkflowState.FAILED));
    allowed.put(WorkflowState.FAILED, EnumSet.noneOf(WorkflowState.class));
    allowed.put(WorkflowState.REJECTED, EnumSet.of(WorkflowState.MEDIA_VERIFICATION));
    return allowed;
  }
}
