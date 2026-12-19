package application

import (
	"testing"

	"aegis-core/internal/domain"
)

func workflowSimulatorAtBootInert(t *testing.T) *WorkflowSimulator {
	t.Helper()
	return workflowSimulatorAt(t,
		domain.WorkflowStateInstalledUnconfigured,
		domain.WorkflowStateBootInert,
	)
}

func TestWorkflowFailureResumeFailureAtBootInertResumesToBootInertAndContinues(t *testing.T) {
	simulator := workflowSimulatorAtBootInert(t)
	if simulator.IsFailed() {
		t.Fatal("fresh simulator must not be failed")
	}
	if simulator.FailureReason() != "" {
		t.Fatalf("failureReason = %q, want blank", simulator.FailureReason())
	}
	if simulator.PreFailureState() != "" {
		t.Fatalf("preFailureState = %q, want blank", simulator.PreFailureState())
	}

	failed, err := simulator.Fail("inert boot sensor timeout")
	if err != nil {
		t.Fatalf("Fail returned error: %v", err)
	}
	if failed != domain.WorkflowStateFailed {
		t.Fatalf("failed = %s, want FAILED", failed)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateFailed {
		t.Fatalf("currentState = %s, want FAILED", got)
	}
	if !simulator.IsFailed() {
		t.Fatal("IsFailed = false, want true")
	}
	if got := simulator.FailureReason(); got != "inert boot sensor timeout" {
		t.Fatalf("failureReason = %q, want %q", got, "inert boot sensor timeout")
	}
	if got := simulator.PreFailureState(); got != domain.WorkflowStateBootInert {
		t.Fatalf("preFailureState = %s, want BOOT_INERT", got)
	}

	restored, err := simulator.Resume()
	if err != nil {
		t.Fatalf("Resume returned error: %v", err)
	}
	if restored != domain.WorkflowStateBootInert {
		t.Fatalf("restored = %s, want BOOT_INERT", restored)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateBootInert {
		t.Fatalf("currentState = %s, want BOOT_INERT", got)
	}
	if simulator.IsFailed() {
		t.Fatal("IsFailed = true after resume, want false")
	}
	if simulator.FailureReason() != "" {
		t.Fatalf("failureReason = %q, want blank", simulator.FailureReason())
	}
	if simulator.PreFailureState() != "" {
		t.Fatalf("preFailureState = %q, want blank", simulator.PreFailureState())
	}

	if err := simulator.TransitionTo(domain.WorkflowStateIdentityStub); err != nil {
		t.Fatalf("TransitionTo(IDENTITY_STUB) returned error: %v", err)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateIdentityStub {
		t.Fatalf("currentState = %s, want IDENTITY_STUB", got)
	}
}

func TestWorkflowFailureResumeFailureAtPolicyVerifiedResumesToSameStage(t *testing.T) {
	simulator := workflowSimulatorAt(t,
		domain.WorkflowStateInstalledUnconfigured,
		domain.WorkflowStateBootInert,
		domain.WorkflowStateIdentityStub,
		domain.WorkflowStatePlacementConfigured,
		domain.WorkflowStateConfigValidated,
		domain.WorkflowStateOrchestrated,
		domain.WorkflowStatePolicyVerified,
	)

	if _, err := simulator.Fail("policy verification failed"); err != nil {
		t.Fatalf("Fail returned error: %v", err)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateFailed {
		t.Fatalf("currentState = %s, want FAILED", got)
	}
	if got := simulator.PreFailureState(); got != domain.WorkflowStatePolicyVerified {
		t.Fatalf("preFailureState = %s, want POLICY_VERIFIED", got)
	}

	resumed, err := simulator.Resume()
	if err != nil {
		t.Fatalf("Resume returned error: %v", err)
	}
	if resumed != domain.WorkflowStatePolicyVerified {
		t.Fatalf("resumed = %s, want POLICY_VERIFIED", resumed)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStatePolicyVerified {
		t.Fatalf("currentState = %s, want POLICY_VERIFIED", got)
	}

	if err := simulator.TransitionTo(domain.WorkflowStateHealthGated); err != nil {
		t.Fatalf("TransitionTo(HEALTH_GATED) returned error: %v", err)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateHealthGated {
		t.Fatalf("currentState = %s, want HEALTH_GATED", got)
	}
}

func TestWorkflowFailureResumeHappyPathWithInjectedFailureAndResumeEndsGoLiveInspecting(t *testing.T) {
	simulator := workflowSimulatorThroughHealthGated(t)

	if _, err := simulator.Fail("health gate timed out"); err != nil {
		t.Fatalf("Fail returned error: %v", err)
	}
	resumed, err := simulator.Resume()
	if err != nil {
		t.Fatalf("Resume returned error: %v", err)
	}
	if resumed != domain.WorkflowStateHealthGated {
		t.Fatalf("resumed = %s, want HEALTH_GATED", resumed)
	}

	if err := simulator.TransitionTo(domain.WorkflowStateDiscoveryActive); err != nil {
		t.Fatalf("TransitionTo(DISCOVERY_ACTIVE) returned error: %v", err)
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
	if simulator.IsFailed() {
		t.Fatal("IsFailed = true, want false")
	}
	if simulator.FailureReason() != "" {
		t.Fatalf("failureReason = %q, want blank", simulator.FailureReason())
	}
}

func TestWorkflowFailureResumeResumeWhenNeverFailedIsRejected(t *testing.T) {
	simulator := NewWorkflowSimulator()
	if _, err := simulator.Resume(); err == nil {
		t.Fatal("expected resume from non-failed state to fail")
	} else if !domain.IsStateError(err) {
		t.Fatalf("expected StateError, got %T: %v", err, err)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateMediaVerification {
		t.Fatalf("currentState = %s, want MEDIA_VERIFICATION", got)
	}
}

func TestWorkflowFailureResumeDoubleResumeIsRejected(t *testing.T) {
	simulator := workflowSimulatorAtBootInert(t)
	if _, err := simulator.Fail("inert boot sensor timeout"); err != nil {
		t.Fatalf("Fail returned error: %v", err)
	}
	resumed, err := simulator.Resume()
	if err != nil {
		t.Fatalf("Resume returned error: %v", err)
	}
	if resumed != domain.WorkflowStateBootInert {
		t.Fatalf("resumed = %s, want BOOT_INERT", resumed)
	}
	if _, err := simulator.Resume(); err == nil {
		t.Fatal("expected second resume to fail")
	} else if !domain.IsStateError(err) {
		t.Fatalf("expected StateError, got %T: %v", err, err)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateBootInert {
		t.Fatalf("currentState = %s, want BOOT_INERT", got)
	}
}

func TestWorkflowFailureResumeFailFromFailedIsRejectedAndKeepsFirstFailure(t *testing.T) {
	simulator := workflowSimulatorAtBootInert(t)
	if _, err := simulator.Fail("first failure"); err != nil {
		t.Fatalf("Fail returned error: %v", err)
	}
	if _, err := simulator.Fail("second failure"); err == nil {
		t.Fatal("expected fail from FAILED to fail")
	} else if !domain.IsStateError(err) {
		t.Fatalf("expected StateError, got %T: %v", err, err)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateFailed {
		t.Fatalf("currentState = %s, want FAILED", got)
	}
	if got := simulator.FailureReason(); got != "first failure" {
		t.Fatalf("failureReason = %q, want %q", got, "first failure")
	}
	if got := simulator.PreFailureState(); got != domain.WorkflowStateBootInert {
		t.Fatalf("preFailureState = %s, want BOOT_INERT", got)
	}
}

func TestWorkflowFailureResumeFailFromRejectedIsRejected(t *testing.T) {
	simulator, err := NewWorkflowSimulatorWithInitial(domain.WorkflowStateRejected)
	if err != nil {
		t.Fatalf("NewWorkflowSimulatorWithInitial returned error: %v", err)
	}
	if _, err := simulator.Fail("too late"); err == nil {
		t.Fatal("expected fail from REJECTED to fail")
	} else if !domain.IsStateError(err) {
		t.Fatalf("expected StateError, got %T: %v", err, err)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateRejected {
		t.Fatalf("currentState = %s, want REJECTED", got)
	}
	if simulator.FailureReason() != "" {
		t.Fatalf("failureReason = %q, want blank", simulator.FailureReason())
	}
}

func TestWorkflowFailureResumeAbortMidFlowGoesToNotGoLiveAndIsIdempotent(t *testing.T) {
	simulator := workflowSimulatorAtBootInert(t)

	aborted, err := simulator.Abort("operator aborted install")
	if err != nil {
		t.Fatalf("Abort returned error: %v", err)
	}
	if aborted != domain.WorkflowStateNotGoLive {
		t.Fatalf("aborted = %s, want NOT_GO_LIVE", aborted)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateNotGoLive {
		t.Fatalf("currentState = %s, want NOT_GO_LIVE", got)
	}
	if simulator.IsFailed() {
		t.Fatal("IsFailed = true, want false")
	}
	if simulator.FailureReason() != "" {
		t.Fatalf("failureReason = %q, want blank", simulator.FailureReason())
	}
	if simulator.PreFailureState() != "" {
		t.Fatalf("preFailureState = %q, want blank", simulator.PreFailureState())
	}

	abortedAgain, err := simulator.Abort("operator aborted install again")
	if err != nil {
		t.Fatalf("second Abort returned error: %v", err)
	}
	if abortedAgain != domain.WorkflowStateNotGoLive {
		t.Fatalf("abortedAgain = %s, want NOT_GO_LIVE", abortedAgain)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateNotGoLive {
		t.Fatalf("currentState = %s, want NOT_GO_LIVE", got)
	}

	if _, err := simulator.Resume(); err == nil {
		t.Fatal("expected resume to fail")
	} else if !domain.IsStateError(err) {
		t.Fatalf("expected StateError, got %T: %v", err, err)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateNotGoLive {
		t.Fatalf("currentState = %s, want NOT_GO_LIVE", got)
	}
}

func TestWorkflowFailureResumeAbortFromFailedIsRejectedUntilResumed(t *testing.T) {
	simulator := workflowSimulatorAtBootInert(t)
	if _, err := simulator.Fail("inert boot sensor timeout"); err != nil {
		t.Fatalf("Fail returned error: %v", err)
	}

	if _, err := simulator.Abort("operator aborted install"); err == nil {
		t.Fatal("expected abort from FAILED to fail")
	} else if !domain.IsStateError(err) {
		t.Fatalf("expected StateError, got %T: %v", err, err)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateFailed {
		t.Fatalf("currentState = %s, want FAILED", got)
	}

	if _, err := simulator.Resume(); err != nil {
		t.Fatalf("Resume returned error: %v", err)
	}
	aborted, err := simulator.Abort("operator aborted install")
	if err != nil {
		t.Fatalf("Abort returned error: %v", err)
	}
	if aborted != domain.WorkflowStateNotGoLive {
		t.Fatalf("aborted = %s, want NOT_GO_LIVE", aborted)
	}
}

func TestWorkflowFailureResumeFailFromNotGoLiveIsAllowedAndResumesToNotGoLive(t *testing.T) {
	simulator := workflowSimulatorAtBootInert(t)
	if _, err := simulator.Abort("operator aborted install"); err != nil {
		t.Fatalf("Abort returned error: %v", err)
	}

	if _, err := simulator.Fail("post-abort diagnostic failure"); err != nil {
		t.Fatalf("Fail returned error: %v", err)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateFailed {
		t.Fatalf("currentState = %s, want FAILED", got)
	}
	if got := simulator.PreFailureState(); got != domain.WorkflowStateNotGoLive {
		t.Fatalf("preFailureState = %s, want NOT_GO_LIVE", got)
	}
	if got := simulator.FailureReason(); got != "post-abort diagnostic failure" {
		t.Fatalf("failureReason = %q, want %q", got, "post-abort diagnostic failure")
	}

	resumed, err := simulator.Resume()
	if err != nil {
		t.Fatalf("Resume returned error: %v", err)
	}
	if resumed != domain.WorkflowStateNotGoLive {
		t.Fatalf("resumed = %s, want NOT_GO_LIVE", resumed)
	}
	if err := simulator.TransitionTo(domain.WorkflowStateHealthGated); err != nil {
		t.Fatalf("TransitionTo(HEALTH_GATED) returned error: %v", err)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateHealthGated {
		t.Fatalf("currentState = %s, want HEALTH_GATED", got)
	}
}

func TestWorkflowFailureResumeSnapshotAndRestorePreservesStateAndTransitionRules(t *testing.T) {
	simulator := workflowSimulatorAt(t,
		domain.WorkflowStateInstalledUnconfigured,
		domain.WorkflowStateBootInert,
		domain.WorkflowStateIdentityStub,
		domain.WorkflowStatePlacementConfigured,
		domain.WorkflowStateConfigValidated,
	)

	snapshot := simulator.Snapshot()
	if snapshot != domain.WorkflowStateConfigValidated {
		t.Fatalf("snapshot = %s, want CONFIG_VALIDATED", snapshot)
	}

	restored, err := RestoreFromSnapshot(snapshot)
	if err != nil {
		t.Fatalf("RestoreFromSnapshot returned error: %v", err)
	}
	if got := restored.CurrentState(); got != domain.WorkflowStateConfigValidated {
		t.Fatalf("currentState = %s, want CONFIG_VALIDATED", got)
	}
	if restored.IsFailed() {
		t.Fatal("IsFailed = true, want false")
	}
	if restored.FailureReason() != "" {
		t.Fatalf("failureReason = %q, want blank", restored.FailureReason())
	}
	if restored.PreFailureState() != "" {
		t.Fatalf("preFailureState = %q, want blank", restored.PreFailureState())
	}

	if err := restored.TransitionTo(domain.WorkflowStateGoLiveInspecting); err == nil {
		t.Fatal("expected illegal transition to fail")
	} else if !domain.IsStateError(err) {
		t.Fatalf("expected StateError, got %T: %v", err, err)
	}
	if got := restored.CurrentState(); got != domain.WorkflowStateConfigValidated {
		t.Fatalf("currentState = %s, want CONFIG_VALIDATED", got)
	}

	if err := restored.TransitionTo(domain.WorkflowStateOrchestrated); err != nil {
		t.Fatalf("TransitionTo(ORCHESTRATED) returned error: %v", err)
	}
	if got := restored.CurrentState(); got != domain.WorkflowStateOrchestrated {
		t.Fatalf("currentState = %s, want ORCHESTRATED", got)
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateConfigValidated {
		t.Fatalf("original currentState = %s, want CONFIG_VALIDATED", got)
	}
}

func TestWorkflowFailureResumeRestoredFailedSnapshotHasNoFailureRecordToResume(t *testing.T) {
	simulator := workflowSimulatorAtBootInert(t)
	if _, err := simulator.Fail("inert boot sensor timeout"); err != nil {
		t.Fatalf("Fail returned error: %v", err)
	}

	restored, err := RestoreFromSnapshot(simulator.Snapshot())
	if err != nil {
		t.Fatalf("RestoreFromSnapshot returned error: %v", err)
	}
	if got := restored.CurrentState(); got != domain.WorkflowStateFailed {
		t.Fatalf("currentState = %s, want FAILED", got)
	}
	if !restored.IsFailed() {
		t.Fatal("IsFailed = false, want true")
	}
	if restored.FailureReason() != "" {
		t.Fatalf("failureReason = %q, want blank", restored.FailureReason())
	}
	if restored.PreFailureState() != "" {
		t.Fatalf("preFailureState = %q, want blank", restored.PreFailureState())
	}
	if _, err := restored.Resume(); err == nil {
		t.Fatal("expected resume to fail")
	} else if !domain.IsStateError(err) {
		t.Fatalf("expected StateError, got %T: %v", err, err)
	}
}

func TestWorkflowFailureResumeRestoreFromSnapshotRejectsNull(t *testing.T) {
	if _, err := RestoreFromSnapshot(""); err == nil {
		t.Fatal("expected nil state to be rejected")
	} else if !domain.IsValidationError(err) {
		t.Fatalf("expected ValidationError, got %T: %v", err, err)
	}
}

func TestWorkflowFailureResumeBlankReasonsAreRejectedForFailAndAbort(t *testing.T) {
	simulator := NewWorkflowSimulator()

	for _, reason := range []string{"", "   "} {
		if _, err := simulator.Fail(reason); err == nil {
			t.Fatalf("expected Fail(%q) to fail", reason)
		} else if !domain.IsValidationError(err) {
			t.Fatalf("expected ValidationError, got %T: %v", err, err)
		}
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateMediaVerification {
		t.Fatalf("currentState = %s, want MEDIA_VERIFICATION", got)
	}
	if simulator.IsFailed() {
		t.Fatal("IsFailed = true, want false")
	}
	if simulator.FailureReason() != "" {
		t.Fatalf("failureReason = %q, want blank", simulator.FailureReason())
	}

	for _, reason := range []string{"", "   "} {
		if _, err := simulator.Abort(reason); err == nil {
			t.Fatalf("expected Abort(%q) to fail", reason)
		} else if !domain.IsValidationError(err) {
			t.Fatalf("expected ValidationError, got %T: %v", err, err)
		}
	}
	if got := simulator.CurrentState(); got != domain.WorkflowStateMediaVerification {
		t.Fatalf("currentState = %s, want MEDIA_VERIFICATION", got)
	}
}
