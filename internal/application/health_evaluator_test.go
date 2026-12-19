package application

import (
	"testing"

	"aegis-core/internal/domain"
)

func allOKHealthSignals() map[domain.HealthSignal]domain.SignalStatus {
	signals := make(map[domain.HealthSignal]domain.SignalStatus, len(domain.AllHealthSignals()))
	for _, signal := range domain.AllHealthSignals() {
		signals[signal] = domain.SignalStatusOK
	}
	return signals
}

func TestHealthEvaluatorAllOKSignalsAllowInspecting(t *testing.T) {
	evaluator := NewHealthEvaluator()
	if !evaluator.Evaluate(allOKHealthSignals()) {
		t.Fatal("expected all-OK signals to allow inspecting")
	}
}

func TestHealthEvaluatorAnySingleNonOKSignalBlocksInspecting(t *testing.T) {
	evaluator := NewHealthEvaluator()
	for _, signal := range domain.AllHealthSignals() {
		for _, status := range []domain.SignalStatus{
			domain.SignalStatusDegraded,
			domain.SignalStatusCritical,
			domain.SignalStatusUnknown,
		} {
			signals := allOKHealthSignals()
			signals[signal] = status
			if evaluator.Evaluate(signals) {
				t.Fatalf("%s=%s must never be green", signal, status)
			}
		}
	}
}
