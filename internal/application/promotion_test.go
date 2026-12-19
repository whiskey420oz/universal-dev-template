package application

import (
	"errors"
	"reflect"
	"testing"

	"aegis-core/internal/domain"
)

// Ported from Java PromotionTest.

func assertPromotion(
	t *testing.T,
	result domain.PromotionResult,
	groupKey string,
	disposition domain.Disposition,
	reasons []string,
) {
	t.Helper()
	if result.GroupKey != groupKey {
		t.Errorf("groupKey = %q, want %q", result.GroupKey, groupKey)
	}
	if result.Disposition != disposition {
		t.Errorf("disposition = %q, want %q", result.Disposition, disposition)
	}
	if !reflect.DeepEqual(result.Reasons, reasons) {
		t.Errorf("reasons = %v, want %v", result.Reasons, reasons)
	}
}

func TestCorroboratedPreventedPromotesToIncident(t *testing.T) {
	service := NewPromotionService()
	prevented := testEvent("core-1").sourceType("suricata").disposition(domain.DispositionPrevented).build()
	detected := testEvent("core-2").sourceType("zeek").sensorID("sensor-2").disposition(domain.DispositionDetected).build()

	result, err := service.Promote(&domain.CorrelationGroup{
		Key:    "flow-1",
		Events: []domain.NormalizedEvent{prevented, detected},
	})
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	assertPromotion(t, result, "flow-1", domain.DispositionIncident, []string{"CORROBORATED_PREVENTED"})
}

func TestCorroboratedIndicatorDetectionPromotesToIncident(t *testing.T) {
	service := NewPromotionService()
	detectedWithIndicator := testEvent("core-1").
		sourceType("suricata").
		disposition(domain.DispositionDetected).
		indicatorRef("indicator-1").
		build()
	allowed := testEvent("core-2").sourceType("zeek").sensorID("sensor-2").disposition(domain.DispositionAllowed).build()

	result, err := service.Promote(&domain.CorrelationGroup{
		Key:    "flow-1",
		Events: []domain.NormalizedEvent{detectedWithIndicator, allowed},
	})
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	assertPromotion(t, result, "flow-1", domain.DispositionIncident, []string{"CORROBORATED_INDICATOR_DETECTION"})
}

func TestCorroboratedPreventedTakesPrecedenceOverIndicatorDetection(t *testing.T) {
	service := NewPromotionService()
	prevented := testEvent("core-1").sourceType("suricata").disposition(domain.DispositionPrevented).build()
	detectedWithIndicator := testEvent("core-2").
		sourceType("zeek").
		sensorID("sensor-2").
		disposition(domain.DispositionDetected).
		indicatorRef("indicator-1").
		build()

	result, err := service.Promote(&domain.CorrelationGroup{
		Key:    "flow-1",
		Events: []domain.NormalizedEvent{prevented, detectedWithIndicator},
	})
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	assertPromotion(t, result, "flow-1", domain.DispositionIncident, []string{"CORROBORATED_PREVENTED"})
}

func TestSingleSourcePreventedStaysPreventedWithoutPromotionReason(t *testing.T) {
	service := NewPromotionService()
	prevented := testEvent("core-1").sourceType("suricata").disposition(domain.DispositionPrevented).build()
	detected := testEvent("core-2").sourceType("suricata").sensorID("sensor-2").disposition(domain.DispositionDetected).build()

	result, err := service.Promote(&domain.CorrelationGroup{
		Key:    "flow-1",
		Events: []domain.NormalizedEvent{prevented, detected},
	})
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	assertPromotion(t, result, "flow-1", domain.DispositionPrevented, []string{"HIGHEST_SOURCE_DISPOSITION"})
}

func TestAllowedOnlyStaysAllowed(t *testing.T) {
	service := NewPromotionService()
	first := testEvent("core-1").sourceType("suricata").disposition(domain.DispositionAllowed).build()
	second := testEvent("core-2").sourceType("zeek").sensorID("sensor-2").disposition(domain.DispositionAllowed).build()

	result, err := service.Promote(&domain.CorrelationGroup{
		Key:    "flow-1",
		Events: []domain.NormalizedEvent{first, second},
	})
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	assertPromotion(t, result, "flow-1", domain.DispositionAllowed, []string{"HIGHEST_SOURCE_DISPOSITION"})
}

func TestDetectedWithIndicatorFromSingleSourceStaysDetected(t *testing.T) {
	service := NewPromotionService()
	first := testEvent("core-1").
		sourceType("suricata").
		disposition(domain.DispositionDetected).
		indicatorRef("indicator-1").
		build()
	second := testEvent("core-2").
		sourceType("suricata").
		sensorID("sensor-2").
		disposition(domain.DispositionDetected).
		indicatorRef("indicator-1").
		build()

	result, err := service.Promote(&domain.CorrelationGroup{
		Key:    "flow-1",
		Events: []domain.NormalizedEvent{first, second},
	})
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	assertPromotion(t, result, "flow-1", domain.DispositionDetected, []string{"HIGHEST_SOURCE_DISPOSITION"})
}

func TestHighestPrecedenceWinsWithoutCorroboration(t *testing.T) {
	service := NewPromotionService()
	incident := testEvent("core-1").sourceType("suricata").disposition(domain.DispositionIncident).build()
	detected := testEvent("core-2").sourceType("suricata").disposition(domain.DispositionDetected).build()

	result, err := service.Promote(&domain.CorrelationGroup{
		Key:    "flow-1",
		Events: []domain.NormalizedEvent{detected, incident},
	})
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	assertPromotion(t, result, "flow-1", domain.DispositionIncident, []string{"HIGHEST_SOURCE_DISPOSITION"})
}

func TestUnresolvedOutranksAllowed(t *testing.T) {
	service := NewPromotionService()
	allowed := testEvent("core-1").sourceType("suricata").disposition(domain.DispositionAllowed).build()
	unresolved := testEvent("core-2").sourceType("suricata").disposition(domain.DispositionUnresolved).build()

	result, err := service.Promote(&domain.CorrelationGroup{
		Key:    "flow-1",
		Events: []domain.NormalizedEvent{allowed, unresolved},
	})
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	assertPromotion(t, result, "flow-1", domain.DispositionUnresolved, []string{"HIGHEST_SOURCE_DISPOSITION"})
}

func TestNullSourceTypeDoesNotCountTowardsCorroboration(t *testing.T) {
	service := NewPromotionService()
	prevented := testEvent("core-1").nilSourceType().disposition(domain.DispositionPrevented).build()
	detected := testEvent("core-2").sourceType("suricata").disposition(domain.DispositionDetected).build()

	result, err := service.Promote(&domain.CorrelationGroup{
		Key:    "flow-1",
		Events: []domain.NormalizedEvent{prevented, detected},
	})
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	assertPromotion(t, result, "flow-1", domain.DispositionPrevented, []string{"HIGHEST_SOURCE_DISPOSITION"})
}

func TestEmptyGroupIsUnresolved(t *testing.T) {
	service := NewPromotionService()
	result, err := service.Promote(&domain.CorrelationGroup{Key: "empty", Events: []domain.NormalizedEvent{}})
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	assertPromotion(t, result, "empty", domain.DispositionUnresolved, []string{"EMPTY_GROUP"})
}

func TestNilEventsSliceIsEmptyGroup(t *testing.T) {
	service := NewPromotionService()
	result, err := service.Promote(&domain.CorrelationGroup{Key: "empty"})
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	assertPromotion(t, result, "empty", domain.DispositionUnresolved, []string{"EMPTY_GROUP"})
}

func TestNullGroupThrows(t *testing.T) {
	service := NewPromotionService()
	_, err := service.Promote(nil)
	if err == nil {
		t.Fatal("Promote(nil) succeeded, want error")
	}
	if !errors.Is(err, ErrNilGroup) {
		t.Errorf("error = %v, want ErrNilGroup", err)
	}
	if err.Error() != "group must not be null" {
		t.Errorf("error message = %q, want group must not be null", err.Error())
	}
}

func TestAllNullDispositionsFallBackToUnresolved(t *testing.T) {
	service := NewPromotionService()
	first := testEvent("core-1").sourceType("suricata").disposition("").build()
	second := testEvent("core-2").sourceType("zeek").disposition("").build()

	result, err := service.Promote(&domain.CorrelationGroup{
		Key:    "flow-1",
		Events: []domain.NormalizedEvent{first, second},
	})
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	assertPromotion(t, result, "flow-1", domain.DispositionUnresolved, []string{"HIGHEST_SOURCE_DISPOSITION"})
}

func TestBlankIndicatorDoesNotCountTowardsCorroboratedIndicatorDetection(t *testing.T) {
	service := NewPromotionService()
	detected := testEvent("core-1").
		sourceType("suricata").
		disposition(domain.DispositionDetected).
		indicatorRef("   ").
		build()
	allowed := testEvent("core-2").sourceType("zeek").disposition(domain.DispositionAllowed).build()

	result, err := service.Promote(&domain.CorrelationGroup{
		Key:    "flow-1",
		Events: []domain.NormalizedEvent{detected, allowed},
	})
	if err != nil {
		t.Fatalf("Promote: %v", err)
	}
	assertPromotion(t, result, "flow-1", domain.DispositionDetected, []string{"HIGHEST_SOURCE_DISPOSITION"})
}
