package com.freshstartaegis.core;

import com.freshstartaegis.core.application.WorkflowSimulator;
import com.freshstartaegis.core.domain.HealthSignal;
import com.freshstartaegis.core.domain.SignalStatus;
import com.freshstartaegis.core.domain.WorkflowState;
import java.util.EnumMap;
import java.util.Map;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

class WorkflowFailureResumeTest {

  @Test
  void failureAtBootInertResumesToBootInertAndContinues() {
    WorkflowSimulator simulator = simulatorAtBootInert();
    Assertions.assertFalse(simulator.isFailed());
    Assertions.assertNull(simulator.failureReason());
    Assertions.assertNull(simulator.preFailureState());

    WorkflowState failed = simulator.fail("inert boot sensor timeout");
    Assertions.assertEquals(WorkflowState.FAILED, failed);
    Assertions.assertEquals(WorkflowState.FAILED, simulator.currentState());
    Assertions.assertTrue(simulator.isFailed());
    Assertions.assertEquals("inert boot sensor timeout", simulator.failureReason());
    Assertions.assertEquals(WorkflowState.BOOT_INERT, simulator.preFailureState());

    WorkflowState restored = simulator.resume();
    Assertions.assertEquals(WorkflowState.BOOT_INERT, restored);
    Assertions.assertEquals(WorkflowState.BOOT_INERT, simulator.currentState());
    Assertions.assertFalse(simulator.isFailed());
    Assertions.assertNull(simulator.failureReason());
    Assertions.assertNull(simulator.preFailureState());

    simulator.transitionTo(WorkflowState.IDENTITY_STUB);
    Assertions.assertEquals(WorkflowState.IDENTITY_STUB, simulator.currentState());
  }

  @Test
  void failureAtPolicyVerifiedResumesToSameStage() {
    WorkflowSimulator simulator =
        simulatorAt(
            WorkflowState.INSTALLED_UNCONFIGURED,
            WorkflowState.BOOT_INERT,
            WorkflowState.IDENTITY_STUB,
            WorkflowState.PLACEMENT_CONFIGURED,
            WorkflowState.CONFIG_VALIDATED,
            WorkflowState.ORCHESTRATED,
            WorkflowState.POLICY_VERIFIED);

    simulator.fail("policy verification failed");
    Assertions.assertEquals(WorkflowState.FAILED, simulator.currentState());
    Assertions.assertEquals(WorkflowState.POLICY_VERIFIED, simulator.preFailureState());

    Assertions.assertEquals(WorkflowState.POLICY_VERIFIED, simulator.resume());
    Assertions.assertEquals(WorkflowState.POLICY_VERIFIED, simulator.currentState());

    simulator.transitionTo(WorkflowState.HEALTH_GATED);
    Assertions.assertEquals(WorkflowState.HEALTH_GATED, simulator.currentState());
  }

  @Test
  void happyPathWithInjectedFailureAndResumeEndsGoLiveInspecting() {
    WorkflowSimulator simulator = simulatorThroughHealthGated();

    simulator.fail("health gate timed out");
    Assertions.assertEquals(WorkflowState.HEALTH_GATED, simulator.resume());

    simulator.transitionTo(WorkflowState.DISCOVERY_ACTIVE);
    WorkflowState outcome = simulator.goLiveComposite(allOkSignals());
    Assertions.assertEquals(WorkflowState.GO_LIVE_INSPECTING, outcome);
    Assertions.assertEquals(WorkflowState.GO_LIVE_INSPECTING, simulator.currentState());
    Assertions.assertFalse(simulator.isFailed());
    Assertions.assertNull(simulator.failureReason());
  }

  @Test
  void resumeWhenNeverFailedIsRejected() {
    WorkflowSimulator simulator = new WorkflowSimulator();
    Assertions.assertThrows(IllegalStateException.class, simulator::resume);
    Assertions.assertEquals(WorkflowState.MEDIA_VERIFICATION, simulator.currentState());
  }

  @Test
  void doubleResumeIsRejected() {
    WorkflowSimulator simulator = simulatorAtBootInert();
    simulator.fail("inert boot sensor timeout");
    Assertions.assertEquals(WorkflowState.BOOT_INERT, simulator.resume());
    Assertions.assertThrows(IllegalStateException.class, simulator::resume);
    Assertions.assertEquals(WorkflowState.BOOT_INERT, simulator.currentState());
  }

  @Test
  void failFromFailedIsRejectedAndKeepsFirstFailure() {
    WorkflowSimulator simulator = simulatorAtBootInert();
    simulator.fail("first failure");
    Assertions.assertThrows(IllegalStateException.class, () -> simulator.fail("second failure"));
    Assertions.assertEquals(WorkflowState.FAILED, simulator.currentState());
    Assertions.assertEquals("first failure", simulator.failureReason());
    Assertions.assertEquals(WorkflowState.BOOT_INERT, simulator.preFailureState());
  }

  @Test
  void failFromRejectedIsRejected() {
    WorkflowSimulator simulator = new WorkflowSimulator(WorkflowState.REJECTED);
    Assertions.assertThrows(IllegalStateException.class, () -> simulator.fail("too late"));
    Assertions.assertEquals(WorkflowState.REJECTED, simulator.currentState());
    Assertions.assertNull(simulator.failureReason());
  }

  @Test
  void abortMidFlowGoesToNotGoLiveAndIsIdempotent() {
    WorkflowSimulator simulator = simulatorAtBootInert();

    // Abort bypasses the allowed-next map: BOOT_INERT cannot transitionTo NOT_GO_LIVE directly.
    Assertions.assertEquals(WorkflowState.NOT_GO_LIVE, simulator.abort("operator aborted install"));
    Assertions.assertEquals(WorkflowState.NOT_GO_LIVE, simulator.currentState());
    Assertions.assertFalse(simulator.isFailed());
    // Abort records no failure, so there is nothing for resume() to restore.
    Assertions.assertNull(simulator.failureReason());
    Assertions.assertNull(simulator.preFailureState());

    Assertions.assertEquals(
        WorkflowState.NOT_GO_LIVE, simulator.abort("operator aborted install again"));
    Assertions.assertEquals(WorkflowState.NOT_GO_LIVE, simulator.currentState());

    Assertions.assertThrows(IllegalStateException.class, simulator::resume);
    Assertions.assertEquals(WorkflowState.NOT_GO_LIVE, simulator.currentState());
  }

  @Test
  void abortFromFailedIsRejectedUntilResumed() {
    WorkflowSimulator simulator = simulatorAtBootInert();
    simulator.fail("inert boot sensor timeout");

    Assertions.assertThrows(
        IllegalStateException.class, () -> simulator.abort("operator aborted install"));
    Assertions.assertEquals(WorkflowState.FAILED, simulator.currentState());

    Assertions.assertEquals(WorkflowState.BOOT_INERT, simulator.resume());
    Assertions.assertEquals(WorkflowState.NOT_GO_LIVE, simulator.abort("operator aborted install"));
  }

  @Test
  void failFromNotGoLiveIsAllowedAndResumesToNotGoLive() {
    // Decision: fail() is allowed from every state except FAILED/REJECTED, including
    // NOT_GO_LIVE, so resume() after such a failure returns to NOT_GO_LIVE.
    WorkflowSimulator simulator = simulatorAtBootInert();
    simulator.abort("operator aborted install");

    simulator.fail("post-abort diagnostic failure");
    Assertions.assertEquals(WorkflowState.FAILED, simulator.currentState());
    Assertions.assertEquals(WorkflowState.NOT_GO_LIVE, simulator.preFailureState());
    Assertions.assertEquals("post-abort diagnostic failure", simulator.failureReason());

    Assertions.assertEquals(WorkflowState.NOT_GO_LIVE, simulator.resume());
    // NOT_GO_LIVE is not terminal for ordinary transitions either.
    simulator.transitionTo(WorkflowState.HEALTH_GATED);
    Assertions.assertEquals(WorkflowState.HEALTH_GATED, simulator.currentState());
  }

  @Test
  void snapshotAndRestorePreservesStateAndTransitionRules() {
    WorkflowSimulator simulator =
        simulatorAt(
            WorkflowState.INSTALLED_UNCONFIGURED,
            WorkflowState.BOOT_INERT,
            WorkflowState.IDENTITY_STUB,
            WorkflowState.PLACEMENT_CONFIGURED,
            WorkflowState.CONFIG_VALIDATED);

    WorkflowState snapshot = simulator.snapshot();
    Assertions.assertEquals(WorkflowState.CONFIG_VALIDATED, snapshot);

    WorkflowSimulator restored = WorkflowSimulator.restoreFromSnapshot(snapshot);
    Assertions.assertEquals(WorkflowState.CONFIG_VALIDATED, restored.currentState());
    Assertions.assertFalse(restored.isFailed());
    Assertions.assertNull(restored.failureReason());
    Assertions.assertNull(restored.preFailureState());

    Assertions.assertThrows(
        IllegalStateException.class, () -> restored.transitionTo(WorkflowState.GO_LIVE_INSPECTING));
    Assertions.assertEquals(WorkflowState.CONFIG_VALIDATED, restored.currentState());

    restored.transitionTo(WorkflowState.ORCHESTRATED);
    Assertions.assertEquals(WorkflowState.ORCHESTRATED, restored.currentState());
    // Restoring created an independent simulator: the original is unaffected.
    Assertions.assertEquals(WorkflowState.CONFIG_VALIDATED, simulator.currentState());
  }

  @Test
  void restoredFailedSnapshotHasNoFailureRecordToResume() {
    WorkflowSimulator simulator = simulatorAtBootInert();
    simulator.fail("inert boot sensor timeout");

    WorkflowSimulator restored = WorkflowSimulator.restoreFromSnapshot(simulator.snapshot());
    Assertions.assertEquals(WorkflowState.FAILED, restored.currentState());
    Assertions.assertTrue(restored.isFailed());
    Assertions.assertNull(restored.failureReason());
    Assertions.assertNull(restored.preFailureState());
    Assertions.assertThrows(IllegalStateException.class, restored::resume);
  }

  @Test
  void restoreFromSnapshotRejectsNull() {
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> WorkflowSimulator.restoreFromSnapshot(null));
  }

  @Test
  void blankReasonsAreRejectedForFailAndAbort() {
    WorkflowSimulator simulator = new WorkflowSimulator();

    Assertions.assertThrows(IllegalArgumentException.class, () -> simulator.fail(null));
    Assertions.assertThrows(IllegalArgumentException.class, () -> simulator.fail(""));
    Assertions.assertThrows(IllegalArgumentException.class, () -> simulator.fail("   "));
    Assertions.assertEquals(WorkflowState.MEDIA_VERIFICATION, simulator.currentState());
    Assertions.assertFalse(simulator.isFailed());
    Assertions.assertNull(simulator.failureReason());

    Assertions.assertThrows(IllegalArgumentException.class, () -> simulator.abort(null));
    Assertions.assertThrows(IllegalArgumentException.class, () -> simulator.abort(""));
    Assertions.assertThrows(IllegalArgumentException.class, () -> simulator.abort("   "));
    Assertions.assertEquals(WorkflowState.MEDIA_VERIFICATION, simulator.currentState());
  }

  private static WorkflowSimulator simulatorAtBootInert() {
    return simulatorAt(WorkflowState.INSTALLED_UNCONFIGURED, WorkflowState.BOOT_INERT);
  }

  private static WorkflowSimulator simulatorThroughHealthGated() {
    return simulatorAt(
        WorkflowState.INSTALLED_UNCONFIGURED,
        WorkflowState.BOOT_INERT,
        WorkflowState.IDENTITY_STUB,
        WorkflowState.PLACEMENT_CONFIGURED,
        WorkflowState.CONFIG_VALIDATED,
        WorkflowState.ORCHESTRATED,
        WorkflowState.POLICY_VERIFIED,
        WorkflowState.HEALTH_GATED);
  }

  private static WorkflowSimulator simulatorAt(WorkflowState... path) {
    WorkflowSimulator simulator = new WorkflowSimulator();
    for (WorkflowState state : path) {
      simulator.transitionTo(state);
    }
    return simulator;
  }

  private static Map<HealthSignal, SignalStatus> allOkSignals() {
    Map<HealthSignal, SignalStatus> signals = new EnumMap<>(HealthSignal.class);
    for (HealthSignal signal : HealthSignal.values()) {
      signals.put(signal, SignalStatus.OK);
    }
    return signals;
  }
}
