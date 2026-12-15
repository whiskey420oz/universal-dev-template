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
