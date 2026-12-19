package application

import (
	"reflect"
	"testing"
	"time"

	"aegis-core/internal/domain"
)

func strPtr(value string) *string { return &value }

func intPtr(value int) *int { return &value }

func derefString(t *testing.T, value *string, label string) string {
	t.Helper()
	if value == nil {
		t.Fatalf("%s = nil, want non-nil", label)
	}
	return *value
}

// eventBuilder is the Go port of the Java NormalizedEventFactory test helper:
// unset correlation hints default to absent so they never merge by accident;
// tenantId defaults to "tenant-a".
type eventBuilder struct {
	event domain.NormalizedEvent
}

func testEvent(eventID string) *eventBuilder {
	vendorEventID := ""
	if eventID != "" {
		vendorEventID = "vendor-" + eventID
	}
	observed := time.Unix(0, 0).UTC()
	return &eventBuilder{event: domain.NormalizedEvent{
		SchemaVersion:     "0.1",
		SourceType:        strPtr("suricata"),
		SensorID:          strPtr("sensor-1"),
		VendorEventID:     vendorEventID,
		Disposition:       domain.DispositionDetected,
		EventID:           eventID,
		EventTimeObserved: observed,
		EventTimeIngested: observed,
		TenantID:          "tenant-a",
	}}
}

func (b *eventBuilder) sourceType(value string) *eventBuilder {
	b.event.SourceType = strPtr(value)
	return b
}

func (b *eventBuilder) nilSourceType() *eventBuilder {
	b.event.SourceType = nil
	return b
}

func (b *eventBuilder) sensorID(value string) *eventBuilder {
	b.event.SensorID = strPtr(value)
	return b
}

func (b *eventBuilder) nilSensorID() *eventBuilder {
	b.event.SensorID = nil
	return b
}

func (b *eventBuilder) vendorEventID(value string) *eventBuilder {
	b.event.VendorEventID = value
	return b
}

func (b *eventBuilder) disposition(value domain.Disposition) *eventBuilder {
	b.event.Disposition = value
	return b
}

func (b *eventBuilder) observed(value time.Time) *eventBuilder {
	b.event.EventTimeObserved = value
	b.event.EventTimeIngested = value
	return b
}

func (b *eventBuilder) flowID(value string) *eventBuilder {
	b.event.FlowID = value
	return b
}

func (b *eventBuilder) assetRef(value string) *eventBuilder {
	b.event.AssetRef = value
	return b
}

func (b *eventBuilder) tuple(srcIP, dstIP string, srcPort, dstPort *int, protocol string) *eventBuilder {
	b.event.SrcIP = srcIP
	b.event.DstIP = dstIP
	b.event.SrcPort = srcPort
	b.event.DstPort = dstPort
	b.event.Protocol = protocol
	return b
}

func (b *eventBuilder) indicatorRef(value string) *eventBuilder {
	b.event.IndicatorRef = value
	return b
}

func (b *eventBuilder) tenantID(value string) *eventBuilder {
	b.event.TenantID = value
	return b
}

func (b *eventBuilder) build() domain.NormalizedEvent {
	return b.event
}

func assertEventsEqual(t *testing.T, got, want []domain.NormalizedEvent) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("events = %+v, want %+v", got, want)
	}
}
