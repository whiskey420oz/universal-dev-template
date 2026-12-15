package com.freshstartaegis.core;

import com.freshstartaegis.core.application.WorkflowSimulator;
import com.freshstartaegis.core.domain.HealthSignal;
import com.freshstartaegis.core.domain.SignalStatus;
import com.freshstartaegis.core.domain.WorkflowState;
import java.util.EnumMap;
import java.util.Map;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

class WorkflowSimulatorTest {

  @Test
  void happyPathFollowsSOrderToGoLiveInspecting() {
    WorkflowSimulator simulator = new WorkflowSimulator();
    Assertions.assertEquals(WorkflowState.MEDIA_VERIFICATION, simulator.currentState());
    simulator.transitionTo(WorkflowState.INSTALLED_UNCONFIGURED);
    simulator.transitionTo(WorkflowState.BOOT_INERT);
    simulator.transitionTo(WorkflowState.IDENTITY_STUB);
    simulator.transitionTo(WorkflowState.PLACEMENT_CONFIGURED);
    simulator.transitionTo(WorkflowState.CONFIG_VALIDATED);
    simulator.transitionTo(WorkflowState.ORCHESTRATED);
    simulator.transitionTo(WorkflowState.POLICY_VERIFIED);
    simulator.transitionTo(WorkflowState.HEALTH_GATED);
    simulator.transitionTo(WorkflowState.DISCOVERY_ACTIVE);
    WorkflowState outcome = simulator.goLiveComposite(allOkSignals());
    Assertions.assertEquals(WorkflowState.GO_LIVE_INSPECTING, outcome);
    Assertions.assertEquals(WorkflowState.GO_LIVE_INSPECTING, simulator.currentState());
  }

  @Test
  void illegalJumpIsRejectedAndStateIsUnchanged() {
    WorkflowSimulator simulator = new WorkflowSimulator();
    Assertions.assertThrows(
        IllegalStateException.class,
        () -> simulator.transitionTo(WorkflowState.GO_LIVE_INSPECTING));
    Assertions.assertEquals(WorkflowState.MEDIA_VERIFICATION, simulator.currentState());
  }

  @Test
  void degradedGoLiveIsNotInspecting() {
    WorkflowSimulator simulator = simulatorThroughHealthGated();
    WorkflowState outcome =
        simulator.goLiveComposite(signalsWith(HealthSignal.INSPECTION, SignalStatus.DEGRADED));
    Assertions.assertEquals(WorkflowState.GO_LIVE_DEGRADED_UNINSPECTED, outcome);
    Assertions.assertNotEquals(WorkflowState.GO_LIVE_INSPECTING, outcome);
    Assertions.assertEquals(WorkflowState.GO_LIVE_DEGRADED_UNINSPECTED, simulator.currentState());
  }

  private static WorkflowSimulator simulatorThroughHealthGated() {
    WorkflowSimulator simulator = new WorkflowSimulator();
    simulator.transitionTo(WorkflowState.INSTALLED_UNCONFIGURED);
    simulator.transitionTo(WorkflowState.BOOT_INERT);
    simulator.transitionTo(WorkflowState.IDENTITY_STUB);
    simulator.transitionTo(WorkflowState.PLACEMENT_CONFIGURED);
    simulator.transitionTo(WorkflowState.CONFIG_VALIDATED);
    simulator.transitionTo(WorkflowState.ORCHESTRATED);
    simulator.transitionTo(WorkflowState.POLICY_VERIFIED);
    simulator.transitionTo(WorkflowState.HEALTH_GATED);
    return simulator;
  }

  private static Map<HealthSignal, SignalStatus> allOkSignals() {
    Map<HealthSignal, SignalStatus> signals = new EnumMap<>(HealthSignal.class);
    for (HealthSignal signal : HealthSignal.values()) {
      signals.put(signal, SignalStatus.OK);
    }
    return signals;
  }

  private static Map<HealthSignal, SignalStatus> signalsWith(
      HealthSignal signal, SignalStatus status) {
    Map<HealthSignal, SignalStatus> signals = allOkSignals();
    signals.put(signal, status);
    return signals;
  }
}
