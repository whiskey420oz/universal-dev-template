package application

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/adapters"
	"aegis-core/internal/infrastructure/stubs"
)

var outboxAt = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

// outboxFakeTransport records every call and fails the first
// failuresBeforeSuccess calls with "http 500".
type outboxFakeTransport struct {
	failuresBeforeSuccess int
	methods               []string
	uris                  []string
	bodies                []*string
}

func (f *outboxFakeTransport) Send(method, uri string, body *string) (string, error) {
	f.methods = append(f.methods, method)
	f.uris = append(f.uris, uri)
	f.bodies = append(f.bodies, body)
	if len(f.methods) <= f.failuresBeforeSuccess {
		return "", domain.NewStateError("http 500")
	}
	return "{}", nil
}

func (f *outboxFakeTransport) calls() int { return len(f.methods) }

// enqueueOnlyIdentityPort allows outbox.enqueue only for "admin".
type enqueueOnlyIdentityPort struct{}

func (enqueueOnlyIdentityPort) Authenticate(subjectRef string) bool { return subjectRef == "admin" }
func (enqueueOnlyIdentityPort) Authorize(subjectRef, action string) bool {
	return subjectRef == "admin" && action == "outbox.enqueue"
}

func outboxEvent(eventID, tenantID string) domain.NormalizedEvent {
	builder := testEvent(eventID)
	builder.disposition(domain.DispositionPrevented)
	if tenantID != "" {
		builder.tenantID(tenantID)
	}
	return builder.build()
}

func newTestOutboxService(
	t *testing.T,
	identity domain.IdentityPort,
	transport domain.HTTPTransport,
) (*OutboxService, *stubs.InMemoryOutboxStore, *stubs.InMemoryAuditStore) {
	t.Helper()
	outboxStore := stubs.NewInMemoryOutboxStore()
	auditStore := stubs.NewInMemoryAuditStore()
	service, err := NewOutboxService(identity, transport, outboxStore, auditStore)
	if err != nil {
		t.Fatalf("NewOutboxService() error = %v", err)
	}
	return service, outboxStore, auditStore
}

func auditActions(t *testing.T, records []domain.AuditRecord) []string {
	t.Helper()
	actions := make([]string, len(records))
	for i := range records {
		actions[i] = records[i].Action
	}
	return actions
}

func TestEnqueueAndFlushSuccessSendsPayloadAndMarksSent(t *testing.T) {
	transport := &outboxFakeTransport{}
	service, _, _ := newTestOutboxService(t, allowAllIdentityPort{}, transport)

	queued, err := service.Enqueue(nil, "admin", outboxAt)
	if err == nil {
		t.Fatalf("Enqueue(nil) = %+v, want error", queued)
	}
	if !domain.IsValidationError(err) || err.Error() != "event must not be null" {
		t.Fatalf("Enqueue(nil) error = %v, want validation error", err)
	}
	event := outboxEvent("evt-1", "tenant-a")
	queued, err = service.Enqueue(&event, "admin", outboxAt)
	if err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	if queued.MessageID != "outbox-1" || queued.State != domain.OutboxStateQueued || queued.Attempts != 0 {
		t.Fatalf("queued = %+v", queued)
	}
	if queued.LastError != "" {
		t.Fatalf("queued.LastError = %q, want empty", queued.LastError)
	}
	if !queued.EnqueuedAt.Equal(outboxAt) || !queued.UpdatedAt.Equal(outboxAt) {
		t.Fatalf("queued timestamps = %v/%v", queued.EnqueuedAt, queued.UpdatedAt)
	}

	stats, err := service.FlushTenant("tenant-a", "admin", outboxAt.Add(time.Second))
	if err != nil {
		t.Fatalf("FlushTenant() error = %v", err)
	}
	if stats != (domain.FlushStats{Attempted: 1, Sent: 1}) {
		t.Fatalf("stats = %+v, want 1 attempted 1 sent", stats)
	}
	if transport.calls() != 1 || transport.methods[0] != "PUT" || transport.uris[0] != "/tenants/tenant-a/events/evt-1" {
		t.Fatalf("transport calls = %v %v", transport.methods, transport.uris)
	}
	body := *transport.bodies[0]
	for _, fragment := range []string{`"eventId":"evt-1"`, `"tenantId":"tenant-a"`, `"disposition":"PREVENTED"`} {
		if !strings.Contains(body, fragment) {
			t.Fatalf("body = %s, want %s", body, fragment)
		}
	}
	sent, err := service.Get(queued.MessageID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if sent.State != domain.OutboxStateSent || sent.Attempts != 0 || !sent.UpdatedAt.Equal(outboxAt.Add(time.Second)) {
		t.Fatalf("sent = %+v", sent)
	}
	pending, _ := service.Pending("tenant-a")
	if len(pending) != 0 {
		t.Fatalf("pending = %+v, want empty", pending)
	}
	dead, _ := service.DeadLetters()
	if len(dead) != 0 {
		t.Fatalf("deadLetters = %+v, want empty", dead)
	}
	trail, _ := service.AuditTrail()
	if !reflect.DeepEqual(auditActions(t, trail), []string{"ENQUEUED", "SENT"}) {
		t.Fatalf("audit actions = %v", auditActions(t, trail))
	}
	if trail[1].Detail != "sent" {
		t.Fatalf("SENT detail = %q, want sent", trail[1].Detail)
	}
}

func TestOutboxPayloadIncludesNullDispositionAndOmitsAbsentFields(t *testing.T) {
	transport := &outboxFakeTransport{}
	service, _, _ := newTestOutboxService(t, allowAllIdentityPort{}, transport)
	event := testEvent("evt-null")
	event.disposition("")
	event.nilSourceType()
	event.nilSensorID()
	event.vendorEventID("")
	built := event.build()
	if _, err := service.Enqueue(&built, "admin", outboxAt); err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	if _, err := service.FlushTenant("tenant-a", "admin", outboxAt); err != nil {
		t.Fatalf("FlushTenant() error = %v", err)
	}
	body := *transport.bodies[0]
	if !strings.Contains(body, `"disposition":null`) {
		t.Fatalf("body = %s, want disposition null", body)
	}
	for _, absent := range []string{"sourceType", "sensorId", "vendorEventId", "flowId", "assetRef", "ruleId", "ruleVersion"} {
		if strings.Contains(body, absent) {
			t.Fatalf("body = %s, want %s omitted", body, absent)
		}
	}
}

func TestDedupeReturnsExistingRecordAndFlushSendsOnce(t *testing.T) {
	transport := &outboxFakeTransport{}
	service, _, _ := newTestOutboxService(t, allowAllIdentityPort{}, transport)
	event := outboxEvent("evt-1", "tenant-a")

	first, err := service.Enqueue(&event, "admin", outboxAt)
	if err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	again, err := service.Enqueue(&event, "admin", outboxAt.Add(time.Second))
	if err != nil {
		t.Fatalf("Enqueue() second error = %v", err)
	}
	if first != again {
		t.Fatalf("dedupe record = %+v, want first %+v", again, first)
	}
	pending, _ := service.Pending("tenant-a")
	if len(pending) != 1 {
		t.Fatalf("pending len = %d, want 1", len(pending))
	}
	trail, _ := service.AuditTrail()
	foundDeduped := false
	for _, record := range trail {
		if record.Action == "ENQUEUE_DEDUPED" {
			foundDeduped = true
			if record.TargetID != first.MessageID || record.Detail != "evt-1" || record.TenantID != "tenant-a" {
				t.Fatalf("dedupe audit = %+v", record)
			}
		}
	}
	if !foundDeduped {
		t.Fatalf("audit trail missing ENQUEUE_DEDUPED: %+v", trail)
	}
	stats, err := service.FlushTenant("tenant-a", "admin", outboxAt.Add(2*time.Second))
	if err != nil || stats != (domain.FlushStats{Attempted: 1, Sent: 1}) || transport.calls() != 1 {
		t.Fatalf("flush = %+v, %v, calls %d", stats, err, transport.calls())
	}
	afterSent, err := service.Enqueue(&event, "admin", outboxAt.Add(3*time.Second))
	if err != nil {
		t.Fatalf("Enqueue() after sent error = %v", err)
	}
	if afterSent.MessageID != first.MessageID {
		t.Fatalf("afterSent messageId = %q, want %q", afterSent.MessageID, first.MessageID)
	}
	stats, err = service.FlushTenant("tenant-a", "admin", outboxAt.Add(4*time.Second))
	if err != nil || stats != (domain.FlushStats{}) || transport.calls() != 1 {
		t.Fatalf("second flush = %+v, %v, calls %d", stats, err, transport.calls())
	}
}

func TestFlakyTransportRetriesTwiceThenSendsWithAttemptsCountingFailuresOnly(t *testing.T) {
	transport := &outboxFakeTransport{failuresBeforeSuccess: 2}
	service, _, _ := newTestOutboxService(t, allowAllIdentityPort{}, transport)
	event := outboxEvent("evt-1", "tenant-a")
	queued, err := service.Enqueue(&event, "admin", outboxAt)
	if err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	stats, err := service.FlushTenant("tenant-a", "admin", outboxAt.Add(time.Second))
	if err != nil || stats != (domain.FlushStats{Attempted: 1, Failed: 1}) {
		t.Fatalf("first flush = %+v, %v", stats, err)
	}
	record, _ := service.Get(queued.MessageID)
	if record.State != domain.OutboxStateQueued || record.Attempts != 1 || record.LastError != "http 500" {
		t.Fatalf("after first = %+v", record)
	}
	stats, err = service.FlushTenant("tenant-a", "admin", outboxAt.Add(2*time.Second))
	if err != nil || stats != (domain.FlushStats{Attempted: 1, Failed: 1}) {
		t.Fatalf("second flush = %+v, %v", stats, err)
	}
	record, _ = service.Get(queued.MessageID)
	if record.State != domain.OutboxStateQueued || record.Attempts != 2 || record.LastError != "http 500" {
		t.Fatalf("after second = %+v", record)
	}
	stats, err = service.FlushTenant("tenant-a", "admin", outboxAt.Add(3*time.Second))
	if err != nil || stats != (domain.FlushStats{Attempted: 1, Sent: 1}) {
		t.Fatalf("third flush = %+v, %v", stats, err)
	}
	sent, _ := service.Get(queued.MessageID)
	if sent.State != domain.OutboxStateSent || sent.Attempts != 2 || !sent.UpdatedAt.Equal(outboxAt.Add(3*time.Second)) || transport.calls() != 3 {
		t.Fatalf("sent = %+v, calls = %d", sent, transport.calls())
	}
}

func TestAlwaysFailingTransportDeadLettersAfterThreeAttemptsAndIsNotRetried(t *testing.T) {
	transport := &outboxFakeTransport{failuresBeforeSuccess: int(^uint(0) >> 1)}
	service, _, _ := newTestOutboxService(t, allowAllIdentityPort{}, transport)
	event := outboxEvent("evt-1", "tenant-a")
	queued, _ := service.Enqueue(&event, "admin", outboxAt)

	for _, want := range []domain.FlushStats{
		{Attempted: 1, Failed: 1},
		{Attempted: 1, Failed: 1},
		{Attempted: 1, DeadLettered: 1},
	} {
		stats, err := service.FlushTenant("tenant-a", "admin", outboxAt.Add(time.Second))
		if err != nil || stats != want {
			t.Fatalf("flush = %+v, %v; want %+v", stats, err, want)
		}
	}
	dead, err := service.Get(queued.MessageID)
	if err != nil || dead.State != domain.OutboxStateDead || dead.Attempts != MaxAttempts || dead.LastError != "http 500" {
		t.Fatalf("dead = %+v, %v", dead, err)
	}
	deadLetters, _ := service.DeadLetters()
	if len(deadLetters) != 1 || deadLetters[0].MessageID != queued.MessageID {
		t.Fatalf("deadLetters = %+v", deadLetters)
	}
	pending, _ := service.Pending("tenant-a")
	if len(pending) != 0 {
		t.Fatalf("pending = %+v, want empty", pending)
	}
	trail, _ := service.AuditTrail()
	hasDeadLetter := false
	for _, record := range trail {
		if record.Action == "DEAD_LETTER" {
			hasDeadLetter = true
		}
	}
	if !hasDeadLetter {
		t.Fatalf("audit trail missing DEAD_LETTER: %+v", trail)
	}
	stats, err := service.FlushTenant("tenant-a", "admin", outboxAt.Add(4*time.Second))
	if err != nil || stats != (domain.FlushStats{}) || transport.calls() != 3 {
		t.Fatalf("post-dead flush = %+v, %v, calls %d", stats, err, transport.calls())
	}
}

func TestFlushOnlySendsFlushedTenantRecords(t *testing.T) {
	transport := &outboxFakeTransport{}
	service, _, _ := newTestOutboxService(t, allowAllIdentityPort{}, transport)
	eventA := outboxEvent("evt-1", "tenant-a")
	eventB := outboxEvent("evt-1", "tenant-b")
	tenantA, _ := service.Enqueue(&eventA, "admin", outboxAt)
	tenantB, _ := service.Enqueue(&eventB, "admin", outboxAt)
	if tenantA.MessageID == tenantB.MessageID {
		t.Fatalf("tenant records share messageId %q", tenantA.MessageID)
	}
	stats, err := service.FlushTenant("tenant-a", "admin", outboxAt.Add(time.Second))
	if err != nil || stats != (domain.FlushStats{Attempted: 1, Sent: 1}) || transport.calls() != 1 {
		t.Fatalf("flush = %+v, %v, calls %d", stats, err, transport.calls())
	}
	if transport.uris[0] != "/tenants/tenant-a/events/evt-1" {
		t.Fatalf("uri = %q", transport.uris[0])
	}
	sentA, _ := service.Get(tenantA.MessageID)
	queuedB, _ := service.Get(tenantB.MessageID)
	if sentA.State != domain.OutboxStateSent || queuedB.State != domain.OutboxStateQueued {
		t.Fatalf("states = %v / %v", sentA.State, queuedB.State)
	}
	pendingA, _ := service.Pending("tenant-a")
	pendingB, _ := service.Pending("tenant-b")
	if len(pendingA) != 0 || len(pendingB) != 1 {
		t.Fatalf("pending = %d / %d", len(pendingA), len(pendingB))
	}
}

func TestDeniedEnqueueIsRejectedAuditedAndNeverCallsTransport(t *testing.T) {
	transport := &outboxFakeTransport{}
	service, _, _ := newTestOutboxService(t, stubs.NewStubIdentityPort(), transport)
	event := outboxEvent("evt-1", "tenant-a")

	_, err := service.Enqueue(&event, "intruder", outboxAt)
	requireStateError(t, err, "unauthorized")
	if transport.calls() != 0 {
		t.Fatalf("transport calls = %d, want 0", transport.calls())
	}
	pending, _ := service.Pending("tenant-a")
	if len(pending) != 0 {
		t.Fatalf("pending = %+v, want empty", pending)
	}
	trail, _ := service.AuditTrail()
	if len(trail) != 1 {
		t.Fatalf("audit trail = %+v, want one record", trail)
	}
	denied := trail[0]
	if denied.Action != "AUTH_DENIED" || denied.Actor != "intruder" || denied.TargetID != "tenant-a" ||
		denied.Detail != "outbox.enqueue" || denied.TenantID != "tenant-a" || !denied.At.Equal(outboxAt) {
		t.Fatalf("denied audit = %+v", denied)
	}
	_, err = service.FlushTenant("tenant-a", "intruder", outboxAt)
	requireStateError(t, err, "unauthorized")
	if transport.calls() != 0 {
		t.Fatalf("transport calls after denied flush = %d, want 0", transport.calls())
	}
	trail, _ = service.AuditTrail()
	if len(trail) != 2 || trail[1].Detail != "outbox.flush" || trail[1].TargetID != "tenant-a" {
		t.Fatalf("flush denied audit = %+v", trail)
	}
}

func TestDeniedEnqueueWithNilEventAuditsOutboxFallbackTarget(t *testing.T) {
	transport := &outboxFakeTransport{}
	service, _, _ := newTestOutboxService(t, stubs.NewStubIdentityPort(), transport)
	_, err := service.Enqueue(nil, "intruder", outboxAt)
	requireStateError(t, err, "unauthorized")
	trail, _ := service.AuditTrail()
	if len(trail) != 1 || trail[0].TargetID != "outbox" || trail[0].TenantID != "" {
		t.Fatalf("denied nil-event audit = %+v", trail)
	}
}

func TestDeniedFlushIsRejectedAuditedAndNeverCallsTransport(t *testing.T) {
	transport := &outboxFakeTransport{}
	service, _, _ := newTestOutboxService(t, enqueueOnlyIdentityPort{}, transport)
	event := outboxEvent("evt-1", "tenant-a")
	queued, err := service.Enqueue(&event, "admin", outboxAt)
	if err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	_, err = service.FlushTenant("tenant-a", "admin", outboxAt.Add(time.Second))
	requireStateError(t, err, "unauthorized")
	if transport.calls() != 0 {
		t.Fatalf("transport calls = %d, want 0", transport.calls())
	}
	record, _ := service.Get(queued.MessageID)
	if record.State != domain.OutboxStateQueued {
		t.Fatalf("record state = %v, want QUEUED", record.State)
	}
	pending, _ := service.Pending("tenant-a")
	if len(pending) != 1 {
		t.Fatalf("pending len = %d, want 1", len(pending))
	}
	trail, _ := service.AuditTrail()
	denied := trail[len(trail)-1]
	if denied.Action != "AUTH_DENIED" || denied.TargetID != "tenant-a" || denied.Detail != "outbox.flush" || denied.TenantID != "tenant-a" {
		t.Fatalf("denied audit = %+v", denied)
	}
}

func TestBlankActorIsIllegalArgumentBeforeAuthorizationAndWritesNoAudit(t *testing.T) {
	transport := &outboxFakeTransport{}
	service, _, _ := newTestOutboxService(t, stubs.NewStubIdentityPort(), transport)
	event := outboxEvent("evt-1", "tenant-a")
	_, err := service.Enqueue(&event, "  ", outboxAt)
	requireValidationError(t, err, "actor must not be null or blank")
	_, err = service.FlushTenant("tenant-a", "", outboxAt)
	requireValidationError(t, err, "actor must not be null or blank")
	trail, _ := service.AuditTrail()
	if len(trail) != 0 {
		t.Fatalf("audit trail = %+v, want empty", trail)
	}
	if transport.calls() != 0 {
		t.Fatalf("transport calls = %d, want 0", transport.calls())
	}
}

func TestBlankTenantAndEventIDsAreIllegalArgumentAfterGate(t *testing.T) {
	transport := &outboxFakeTransport{}
	service, _, _ := newTestOutboxService(t, allowAllIdentityPort{}, transport)

	cases := []struct {
		name  string
		event *domain.NormalizedEvent
	}{
		{"blank tenant", eventPtr(outboxEventWithTenant("evt-1", " "))},
		{"empty tenant", eventPtr(outboxEventWithTenant("evt-1", ""))},
		{"blank eventId", eventPtr(outboxEventWithTenant(" ", "tenant-a"))},
		{"empty eventId", eventPtr(outboxEventWithTenant("", "tenant-a"))},
		{"nil event", nil},
	}
	for _, tc := range cases {
		_, err := service.Enqueue(tc.event, "admin", outboxAt)
		requireValidationError(t, err, "")
	}
	_, err := service.FlushTenant(" ", "admin", outboxAt)
	requireValidationError(t, err, "")
	_, err = service.FlushTenant("", "admin", outboxAt)
	requireValidationError(t, err, "")

	pending, _ := service.Pending("tenant-a")
	dead, _ := service.DeadLetters()
	trail, _ := service.AuditTrail()
	if len(pending) != 0 || len(dead) != 0 || len(trail) != 0 {
		t.Fatalf("pending/dead/audit = %d/%d/%d, want 0/0/0", len(pending), len(dead), len(trail))
	}
	if transport.calls() != 0 {
		t.Fatalf("transport calls = %d, want 0", transport.calls())
	}
	event := outboxEvent("evt-1", "tenant-a")
	created, err := service.Enqueue(&event, "admin", outboxAt)
	if err != nil || created.MessageID != "outbox-1" {
		t.Fatalf("created = %+v, %v; want outbox-1", created, err)
	}
}

func eventPtr(event domain.NormalizedEvent) *domain.NormalizedEvent { return &event }

func outboxEventWithTenant(eventID, tenantID string) domain.NormalizedEvent {
	builder := testEvent(eventID)
	builder.disposition(domain.DispositionPrevented)
	builder.tenantID(tenantID)
	return builder.build()
}

func TestConstructorRejectsNullsUnknownMessageIDIsIllegalArgumentAndCopiesAreUnmodifiable(t *testing.T) {
	transport := &outboxFakeTransport{}
	if _, err := NewOutboxService(nil, transport, stubs.NewInMemoryOutboxStore(), stubs.NewInMemoryAuditStore()); err == nil {
		t.Fatalf("NewOutboxService(nil identity) = nil error, want error")
	}
	if _, err := NewOutboxService(allowAllIdentityPort{}, nil, stubs.NewInMemoryOutboxStore(), stubs.NewInMemoryAuditStore()); err == nil {
		t.Fatalf("NewOutboxService(nil transport) = nil error, want error")
	}
	if _, err := NewOutboxService(allowAllIdentityPort{}, transport, nil, stubs.NewInMemoryAuditStore()); err == nil {
		t.Fatalf("NewOutboxService(nil outboxStore) = nil error, want error")
	}
	if _, err := NewOutboxService(allowAllIdentityPort{}, transport, stubs.NewInMemoryOutboxStore(), nil); err == nil {
		t.Fatalf("NewOutboxService(nil auditStore) = nil error, want error")
	}
	service, _, _ := newTestOutboxService(t, allowAllIdentityPort{}, transport)
	_, err := service.Get("missing")
	requireValidationError(t, err, "unknown messageId: missing")
	_, err = service.Get("")
	requireValidationError(t, err, "messageId must not be null or blank")
	_, err = service.Get(" ")
	requireValidationError(t, err, "messageId must not be null or blank")

	event := outboxEvent("evt-1", "tenant-a")
	queued, err := service.Enqueue(&event, "admin", outboxAt)
	if err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	pending, _ := service.Pending("tenant-a")
	pending[0].State = domain.OutboxStateDead
	pendingAgain, _ := service.Pending("tenant-a")
	if len(pendingAgain) != 1 || pendingAgain[0].State != domain.OutboxStateQueued {
		t.Fatalf("mutating pending copy affected store: %+v", pendingAgain)
	}
	dead, _ := service.DeadLetters()
	if len(dead) != 0 {
		t.Fatalf("deadLetters = %+v, want empty", dead)
	}
	trail, _ := service.AuditTrail()
	trail[0].Action = "MUTATED"
	trailAgain, _ := service.AuditTrail()
	if len(trailAgain) == 0 || trailAgain[0].Action == "MUTATED" {
		t.Fatalf("mutating audit copy affected store: %+v", trailAgain)
	}
	_ = queued
}

func TestOutboxFlushPropagatesStoreErrorsOnlyOutsideTransportCatching(t *testing.T) {
	transport := &outboxFakeTransport{}
	outboxStore := &failingUpdateOutboxStore{InMemoryOutboxStore: stubs.NewInMemoryOutboxStore(), failUpdate: errors.New("update failed")}
	auditStore := stubs.NewInMemoryAuditStore()
	service, err := NewOutboxService(allowAllIdentityPort{}, transport, outboxStore, auditStore)
	if err != nil {
		t.Fatalf("NewOutboxService() error = %v", err)
	}
	event := outboxEvent("evt-1", "tenant-a")
	queued, err := service.Enqueue(&event, "admin", outboxAt)
	if err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	stats, err := service.FlushTenant("tenant-a", "admin", outboxAt)
	if err == nil || !strings.Contains(err.Error(), "update failed") {
		t.Fatalf("FlushTenant() error = %v, want store error", err)
	}
	if stats.Attempted != 1 || stats.Sent != 0 || stats.Failed != 0 || stats.DeadLettered != 0 {
		t.Fatalf("stats = %+v, want attempted 1 without counted outcome", stats)
	}
	record, _ := service.Get(queued.MessageID)
	if record.State != domain.OutboxStateQueued {
		t.Fatalf("record state = %v, want QUEUED", record.State)
	}
}

type failingUpdateOutboxStore struct {
	*stubs.InMemoryOutboxStore
	failUpdate error
}

func (s *failingUpdateOutboxStore) Update(domain.OutboxRecord) error {
	return s.failUpdate
}

func TestLoopbackFlushViaHTTPTransportSendsPutAndMarksSent(t *testing.T) {
	var capturedMethod, capturedPath, capturedBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedMethod = r.Method
		capturedPath = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		capturedBody = string(raw)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{}"))
	}))
	defer server.Close()
	transport, err := adapters.NewHTTPTransport(server.URL)
	if err != nil {
		t.Fatalf("NewHTTPTransport() error = %v", err)
	}
	service, _, _ := newTestOutboxService(t, allowAllIdentityPort{}, transport)
	event := outboxEvent("evt-loopback", "tenant-a")
	queued, err := service.Enqueue(&event, "admin", outboxAt)
	if err != nil {
		t.Fatalf("Enqueue() error = %v", err)
	}
	stats, err := service.FlushTenant("tenant-a", "admin", outboxAt.Add(time.Second))
	if err != nil || stats != (domain.FlushStats{Attempted: 1, Sent: 1}) {
		t.Fatalf("flush = %+v, %v", stats, err)
	}
	record, _ := service.Get(queued.MessageID)
	if record.State != domain.OutboxStateSent {
		t.Fatalf("state = %v, want SENT", record.State)
	}
	if capturedMethod != "PUT" || capturedPath != "/tenants/tenant-a/events/evt-loopback" {
		t.Fatalf("captured = %s %s", capturedMethod, capturedPath)
	}
	if !strings.Contains(capturedBody, `"tenantId":"tenant-a"`) {
		t.Fatalf("captured body = %s", capturedBody)
	}
}
