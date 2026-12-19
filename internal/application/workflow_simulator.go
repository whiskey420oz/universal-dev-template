package application

import "aegis-core/internal/domain"

var workflowAllowedNext = map[domain.WorkflowState]map[domain.WorkflowState]struct{}{
	domain.WorkflowStateMediaVerification: setOf(
		domain.WorkflowStateInstalledUnconfigured, domain.WorkflowStateRejected, domain.WorkflowStateFailed),
	domain.WorkflowStateInstalledUnconfigured: setOf(
		domain.WorkflowStateBootInert, domain.WorkflowStateFailed),
	domain.WorkflowStateBootInert: setOf(
		domain.WorkflowStateIdentityStub, domain.WorkflowStateFailed),
	domain.WorkflowStateIdentityStub: setOf(
		domain.WorkflowStatePlacementConfigured, domain.WorkflowStateRejected, domain.WorkflowStateFailed),
	domain.WorkflowStatePlacementConfigured: setOf(
		domain.WorkflowStateConfigValidated, domain.WorkflowStateRejected, domain.WorkflowStateFailed),
	domain.WorkflowStateConfigValidated: setOf(
		domain.WorkflowStateOrchestrated, domain.WorkflowStateFailed),
	domain.WorkflowStateOrchestrated: setOf(
		domain.WorkflowStatePolicyVerified, domain.WorkflowStateFailed),
	domain.WorkflowStatePolicyVerified: setOf(
		domain.WorkflowStateHealthGated, domain.WorkflowStateFailed),
	domain.WorkflowStateHealthGated: setOf(
		domain.WorkflowStateDiscoveryActive,
		domain.WorkflowStateGoLiveInspecting,
		domain.WorkflowStateGoLiveDegradedUninspected,
		domain.WorkflowStateNotGoLive,
		domain.WorkflowStateFailed),
	domain.WorkflowStateDiscoveryActive: setOf(
		domain.WorkflowStateGoLiveInspecting,
		domain.WorkflowStateGoLiveDegradedUninspected,
		domain.WorkflowStateNotGoLive,
		domain.WorkflowStateFailed),
	domain.WorkflowStateGoLiveInspecting: setOf(
		domain.WorkflowStateFailed),
	domain.WorkflowStateGoLiveDegradedUninspected: setOf(
		domain.WorkflowStateHealthGated, domain.WorkflowStateFailed),
	domain.WorkflowStateNotGoLive: setOf(
		domain.WorkflowStateHealthGated, domain.WorkflowStateFailed),
	domain.WorkflowStateFailed:   {},
	domain.WorkflowStateRejected: setOf(domain.WorkflowStateMediaVerification),
}

func setOf(states ...domain.WorkflowState) map[domain.WorkflowState]struct{} {
	set := make(map[domain.WorkflowState]struct{}, len(states))
	for _, state := range states {
		set[state] = struct{}{}
	}
	return set
}

// WorkflowSimulator is the minimal RL06 S0-S11 workflow simulator over stub
// contracts (no hardware claims).
type WorkflowSimulator struct {
	healthEvaluator HealthEvaluator
	currentState    domain.WorkflowState
	preFailureState domain.WorkflowState
	failureReason   string
}

// NewWorkflowSimulator builds a simulator starting at MEDIA_VERIFICATION.
func NewWorkflowSimulator() *WorkflowSimulator {
	return &WorkflowSimulator{currentState: domain.WorkflowStateMediaVerification}
}

// NewWorkflowSimulatorWithInitial builds a simulator positioned directly at
// initialState without consulting the allowed-next map. A zero (null) initial
// state returns a ValidationError.
func NewWorkflowSimulatorWithInitial(initialState domain.WorkflowState) (*WorkflowSimulator, error) {
	if initialState == "" {
		return nil, domain.NewValidationError("initialState must not be null")
	}
	return &WorkflowSimulator{currentState: initialState}, nil
}

// CurrentState returns the current workflow state.
func (s *WorkflowSimulator) CurrentState() domain.WorkflowState {
	return s.currentState
}

// FailureReason returns the reason passed to Fail, or "" when no failure is
// recorded.
func (s *WorkflowSimulator) FailureReason() string {
	return s.failureReason
}

// PreFailureState returns the state captured by Fail as the resume target, or
// "" when none was recorded.
func (s *WorkflowSimulator) PreFailureState() domain.WorkflowState {
	return s.preFailureState
}

// IsFailed reports whether the current state is FAILED. This is state-based:
// FAILED reached via TransitionTo or RestoreFromSnapshot reports true even
// though no failure reason is recorded for it.
func (s *WorkflowSimulator) IsFailed() bool {
	return s.currentState == domain.WorkflowStateFailed
}

// Fail injects a failure, recording the current state as the rollback target
// for Resume and moving directly to FAILED (bypassing the allowed-next map).
// Allowed from every state except FAILED and REJECTED.
func (s *WorkflowSimulator) Fail(reason string) (domain.WorkflowState, error) {
	if err := requireWorkflowReason(reason); err != nil {
		return "", err
	}
	if s.currentState == domain.WorkflowStateFailed || s.currentState == domain.WorkflowStateRejected {
		return "", domain.NewStateError("cannot fail from %s", s.currentState)
	}
	s.preFailureState = s.currentState
	s.failureReason = reason
	s.currentState = domain.WorkflowStateFailed
	return s.currentState, nil
}

// Resume rolls back from FAILED to the state recorded by Fail, clearing the
// failure record. Rejected when not FAILED and when no pre-failure state was
// recorded.
func (s *WorkflowSimulator) Resume() (domain.WorkflowState, error) {
	if s.currentState != domain.WorkflowStateFailed {
		return "", domain.NewStateError("cannot resume from %s: not FAILED", s.currentState)
	}
	if s.preFailureState == "" {
		return "", domain.NewStateError("cannot resume: no pre-failure state recorded")
	}
	s.currentState = s.preFailureState
	s.preFailureState = ""
	s.failureReason = ""
	return s.currentState, nil
}

// Abort aborts directly to NOT_GO_LIVE from any state except FAILED, bypassing
// the allowed-next map. Abort records no failure. Aborting from NOT_GO_LIVE is
// an idempotent no-op.
func (s *WorkflowSimulator) Abort(reason string) (domain.WorkflowState, error) {
	if err := requireWorkflowReason(reason); err != nil {
		return "", err
	}
	if s.currentState == domain.WorkflowStateFailed {
		return "", domain.NewStateError("cannot abort from FAILED; resume first")
	}
	if s.currentState == domain.WorkflowStateNotGoLive {
		return s.currentState, nil
	}
	s.currentState = domain.WorkflowStateNotGoLive
	return s.currentState, nil
}

// Snapshot returns the current state as a snapshot. State only: any failure
// record is not carried over.
func (s *WorkflowSimulator) Snapshot() domain.WorkflowState {
	return s.currentState
}

// RestoreFromSnapshot creates a simulator positioned directly at state with no
// failure recorded. A zero (null) state returns a ValidationError.
func RestoreFromSnapshot(state domain.WorkflowState) (*WorkflowSimulator, error) {
	if state == "" {
		return nil, domain.NewValidationError("state must not be null")
	}
	return &WorkflowSimulator{currentState: state}, nil
}

func requireWorkflowReason(reason string) error {
	if isBlank(reason) {
		return domain.NewValidationError("reason must not be blank")
	}
	return nil
}

// TransitionTo moves to target if the allowed-next map permits it; otherwise
// it returns a StateError.
func (s *WorkflowSimulator) TransitionTo(target domain.WorkflowState) error {
	targetText := string(target)
	if target == "" {
		targetText = "null"
	}
	allowed, ok := workflowAllowedNext[s.currentState]
	if target == "" || !ok {
		return domain.NewStateError(
			"illegal workflow transition: %s -> %s", s.currentState, targetText)
	}
	if _, ok := allowed[target]; !ok {
		return domain.NewStateError(
			"illegal workflow transition: %s -> %s", s.currentState, targetText)
	}
	s.currentState = target
	return nil
}

// GoLiveComposite decides the S11 go-live outcome from health signals and
// transitions to it. All signals OK yields GO_LIVE_INSPECTING. Forwarding
// alive (LINK and FORWARDING OK) but not all OK yields
// GO_LIVE_DEGRADED_UNINSPECTED. Anything else yields NOT_GO_LIVE.
func (s *WorkflowSimulator) GoLiveComposite(signals map[domain.HealthSignal]domain.SignalStatus) (domain.WorkflowState, error) {
	outcome := s.decideGoLive(signals)
	if err := s.TransitionTo(outcome); err != nil {
		return "", err
	}
	return s.currentState, nil
}

func (s *WorkflowSimulator) decideGoLive(signals map[domain.HealthSignal]domain.SignalStatus) domain.WorkflowState {
	if s.healthEvaluator.Evaluate(signals) {
		return domain.WorkflowStateGoLiveInspecting
	}
	if signals != nil &&
		signals[domain.HealthSignalLink] == domain.SignalStatusOK &&
		signals[domain.HealthSignalForwarding] == domain.SignalStatusOK {
		return domain.WorkflowStateGoLiveDegradedUninspected
	}
	return domain.WorkflowStateNotGoLive
}
