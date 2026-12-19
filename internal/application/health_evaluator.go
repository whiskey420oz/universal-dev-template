package application

import "aegis-core/internal/domain"

// HealthEvaluator is the health-gate evaluator (ADR-0002 section 4):
// inspecting only when every signal is OK.
type HealthEvaluator struct{}

// NewHealthEvaluator builds the health evaluator.
func NewHealthEvaluator() *HealthEvaluator {
	return &HealthEvaluator{}
}

// Evaluate reports whether every HealthSignal is present and OK. A nil map
// returns false.
func (e *HealthEvaluator) Evaluate(signals map[domain.HealthSignal]domain.SignalStatus) bool {
	if signals == nil {
		return false
	}
	for _, signal := range domain.AllHealthSignals() {
		if signals[signal] != domain.SignalStatusOK {
			return false
		}
	}
	return true
}
