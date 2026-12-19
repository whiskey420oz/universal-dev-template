package application

import (
	"errors"
	"strings"

	"aegis-core/internal/domain"
)

// PromotionService deterministically promotes a correlated group to a
// disposition (RL04 section 3).
//
// Rules, in order:
//   - CORROBORATED_PREVENTED: at least two distinct non-null source types and
//     any PREVENTED event -> INCIDENT.
//   - CORROBORATED_INDICATOR_DETECTION: at least two distinct non-null source
//     types and any DETECTED event with a non-blank IndicatorRef -> INCIDENT.
//   - Otherwise the highest-precedence event disposition
//     (INCIDENT > PREVENTED > DETECTED > UNRESOLVED > ALLOWED) with reason
//     HIGHEST_SOURCE_DISPOSITION.
//
// An empty group yields UNRESOLVED with reason EMPTY_GROUP. Null dispositions
// are ignored; a group whose events all have null dispositions falls back to
// UNRESOLVED with HIGHEST_SOURCE_DISPOSITION.
type PromotionService struct{}

// NewPromotionService constructs a PromotionService.
func NewPromotionService() *PromotionService { return &PromotionService{} }

// ErrNilGroup is returned when Promote is called with a nil group.
var ErrNilGroup = errors.New("group must not be null")

// Promote promotes a correlation group. It returns ErrNilGroup for a nil
// group.
func (s *PromotionService) Promote(group *domain.CorrelationGroup) (domain.PromotionResult, error) {
	if group == nil {
		return domain.PromotionResult{}, ErrNilGroup
	}
	if len(group.Events) == 0 {
		return domain.NewPromotionResult(group.Key, domain.DispositionUnresolved, []string{"EMPTY_GROUP"}), nil
	}

	distinctSources := make(map[string]struct{})
	anyPrevented := false
	anyDetectedWithIndicator := false
	hasHighest := false
	var highest domain.Disposition

	for i := range group.Events {
		event := &group.Events[i]
		if event.SourceType != nil {
			distinctSources[*event.SourceType] = struct{}{}
		}
		if event.Disposition == domain.DispositionPrevented {
			anyPrevented = true
		}
		if event.Disposition == domain.DispositionDetected &&
			strings.TrimSpace(event.IndicatorRef) != "" {
			anyDetectedWithIndicator = true
		}
		if event.Disposition.Valid() &&
			(!hasHighest || precedence(event.Disposition) > precedence(highest)) {
			highest = event.Disposition
			hasHighest = true
		}
	}

	if len(distinctSources) >= 2 && anyPrevented {
		return domain.NewPromotionResult(group.Key, domain.DispositionIncident, []string{"CORROBORATED_PREVENTED"}), nil
	}
	if len(distinctSources) >= 2 && anyDetectedWithIndicator {
		return domain.NewPromotionResult(group.Key, domain.DispositionIncident, []string{"CORROBORATED_INDICATOR_DETECTION"}), nil
	}
	disposition := domain.DispositionUnresolved
	if hasHighest {
		disposition = highest
	}
	return domain.NewPromotionResult(group.Key, disposition, []string{"HIGHEST_SOURCE_DISPOSITION"}), nil
}

func precedence(disposition domain.Disposition) int {
	switch disposition {
	case domain.DispositionIncident:
		return 4
	case domain.DispositionPrevented:
		return 3
	case domain.DispositionDetected:
		return 2
	case domain.DispositionUnresolved:
		return 1
	case domain.DispositionAllowed:
		return 0
	default:
		return -1
	}
}
