package stubs

import (
	"testing"
	"time"

	"aegis-core/internal/domain"
)

func TestInMemoryOutboxStoreRoundTripDedupeAndOrder(t *testing.T) {
	store := NewInMemoryOutboxStore()
	at := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	first := domain.OutboxRecord{
		MessageID: "outbox-1", TenantID: "tenant-a", EventID: "evt-1", PayloadJSON: "{}",
		State: domain.OutboxStateQueued, Attempts: 0, EnqueuedAt: at, UpdatedAt: at,
	}
	second := domain.OutboxRecord{
		MessageID: "outbox-2", TenantID: "tenant-b", EventID: "evt-1", PayloadJSON: "{}",
		State: domain.OutboxStateQueued, EnqueuedAt: at, UpdatedAt: at,
	}
	third := domain.OutboxRecord{
		MessageID: "outbox-3", TenantID: "tenant-a", EventID: "evt-2", PayloadJSON: "{}",
		State: domain.OutboxStateQueued, EnqueuedAt: at, UpdatedAt: at,
	}
	for _, record := range []domain.OutboxRecord{first, second, third} {
		if _, err := store.Insert(record); err != nil {
			t.Fatalf("Insert(%s) error = %v", record.MessageID, err)
		}
	}
	if _, err := store.Insert(domain.OutboxRecord{MessageID: "outbox-1", TenantID: "tenant-c", EventID: "evt-9"}); !domain.IsStateError(err) {
		t.Fatalf("duplicate messageId error = %v, want StateError", err)
	}
	if _, err := store.Insert(domain.OutboxRecord{MessageID: "outbox-9", TenantID: "tenant-a", EventID: "evt-1"}); !domain.IsStateError(err) {
		t.Fatalf("duplicate tenant/event error = %v, want StateError", err)
	}
	got, found, err := store.FindByTenantAndEvent("tenant-b", "evt-1")
	if err != nil || !found || got.MessageID != "outbox-2" {
		t.Fatalf("FindByTenantAndEvent = %+v, %v, %v", got, found, err)
	}
	if _, found, _ := store.FindByTenantAndEvent("", "evt-1"); found {
		t.Fatalf("blank tenant lookup should match nothing")
	}
	// Update first in place: its position stays first.
	updated := first.WithState(domain.OutboxStateSent, 0, "", at.Add(time.Second))
	if err := store.Update(updated); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if err := store.Update(domain.OutboxRecord{MessageID: "missing"}); !domain.IsValidationError(err) {
		t.Fatalf("Update(unknown) error = %v, want ValidationError", err)
	}
	if err := store.Update(second.WithState(domain.OutboxStateSent, 0, "", at)); err != nil {
		t.Fatalf("Update(second) error = %v", err)
	}
	conflict := second.WithState(domain.OutboxStateQueued, 0, "", at)
	conflict.TenantID = "tenant-a"
	conflict.EventID = "evt-2"
	if err := store.Update(conflict); !domain.IsStateError(err) {
		t.Fatalf("Update(conflict) error = %v, want StateError", err)
	}
	queued, _ := store.FindByTenantAndState("tenant-a", domain.OutboxStateQueued)
	if len(queued) != 1 || queued[0].MessageID != "outbox-3" {
		t.Fatalf("queued = %+v", queued)
	}
	all, _ := store.FindByState(domain.OutboxStateSent)
	if len(all) != 2 || all[0].MessageID != "outbox-1" || all[1].MessageID != "outbox-2" {
		t.Fatalf("sent order = %+v, want outbox-1 then outbox-2", all)
	}
	blankState, _ := store.FindByState("")
	if len(blankState) != 0 {
		t.Fatalf("blank state matches should be empty")
	}
	count, _ := store.CountAll()
	if count != 3 {
		t.Fatalf("CountAll = %d, want 3", count)
	}
	// Defensive copy of the result slice.
	all[0].State = domain.OutboxStateDead
	again, _ := store.FindByState(domain.OutboxStateSent)
	if again[0].State != domain.OutboxStateSent {
		t.Fatalf("mutating returned slice affected store")
	}
}
