package application

import (
	"testing"

	"aegis-core/internal/domain"
)

func TestWorkflowSimulatorHappyPathFollowsSOrderToGoLiveInspecting(t *testing.T) {
	simulator := NewWorkflowSimulator()
	if got := simulator.CurrentState(); got != domain.WorkflowStateMediaVerification {
		t.Fatalf("currentState = %s, want MEDIA_VERIFICATION", got)
	}
	for _, state := range []domain.WorkflowState{
		domain.WorkflowStateInstalledUnconfigured,
		domain.WorkflowStateBootInert,
		domain.WorkflowStateIdentityStub,
		domain.WorkflowStatePlacementConfigured,
		domain.WorkflowStateConfigValidated,
		domain.WorkflowStateOrchestrated,
		domain.WorkflowStatePolicyVerified,
		domain.WorkflowStateHealthGated,
		domain.WorkflowStateDiscoveryActive,
	} {
		if err := simulator.TransitionTo(state); err != nil {
			t.Fatalf("TransitionTo(%s) returned error: %v", state, err)
		}
	}
	outcome, err := simulator.GoLiveComposite(allOKHealthSignals())
	if err != nil {
		t.Fatalf("GoLiveComposite returned error: %v", err)
	}
	if outcome != domain.WorkflowStateGoLiveInspecting {
		t.Fatalf("outcome = %s, want GO_LIVE_INSPECTING", outcome)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateGoLiveInspecting {
		t.Fatalf("currentState = %s, want GO_LIVE_INSPECTING", got)
	}
}

func TestWorkflowSimulatorIllegalJumpIsRejectedAndStateIsUnchanged(t *testing.T) {
	simulator := NewWorkflowSimulator()
	if err := simulator.TransitionTo(domain.WorkflowStateGoLiveInspecting); err == nil {
		t.Fatal("expected illegal transition to fail")
	} else if !domain.IsStateError(err) {
		t.Fatalf("expected StateError, got %T: %v", err, err)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateMediaVerification {
		t.Fatalf("currentState = %s, want MEDIA_VERIFICATION", got)
	}
}

func TestWorkflowSimulatorDegradedGoLiveIsNotInspecting(t *testing.T) {
	simulator := workflowSimulatorThroughHealthGated(t)
	signals := allOKHealthSignals()
	signals[domain.HealthSignalInspection] = domain.SignalStatusDegraded
	outcome, err := simulator.GoLiveComposite(signals)
	if err != nil {
		t.Fatalf("GoLiveComposite returned error: %v", err)
	}
	if outcome != domain.WorkflowStateGoLiveDegradedUninspected {
		t.Fatalf("outcome = %s, want GO_LIVE_DEGRADED_UNINSPECTED", outcome)
	}
	if outcome == domain.WorkflowStateGoLiveInspecting {
		t.Fatal("degraded outcome must not be GO_LIVE_INSPECTING")
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateGoLiveDegradedUninspected {
		t.Fatalf("currentState = %s, want GO_LIVE_DEGRADED_UNINSPECTED", got)
	}
}

func workflowSimulatorThroughHealthGated(t *testing.T) *WorkflowSimulator {
	t.Helper()
	return workflowSimulatorAt(t,
		domain.WorkflowStateInstalledUnconfigured,
		domain.WorkflowStateBootInert,
		domain.WorkflowStateIdentityStub,
		domain.WorkflowStatePlacementConfigured,
		domain.WorkflowStateConfigValidated,
		domain.WorkflowStateOrchestrated,
		domain.WorkflowStatePolicyVerified,
		domain.WorkflowStateHealthGated,
	)
}

func workflowSimulatorAt(t *testing.T, path ...domain.WorkflowState) *WorkflowSimulator {
	t.Helper()
	simulator := NewWorkflowSimulator()
	for _, state := range path {
		if err := simulator.TransitionTo(state); err != nil {
			t.Fatalf("TransitionTo(%s) returned error: %v", state, err)
		}
	}
	return simulator
}
