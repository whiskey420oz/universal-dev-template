package application

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"aegis-core/internal/domain"
)

const (
	// MaxAttempts is the number of failed flush attempts after which a queued
	// record moves to DEAD (retained as a dead letter, never retried).
	MaxAttempts = 3

	outboxEnqueueAction = "outbox.enqueue"
	outboxFlushAction   = "outbox.flush"
	outboxTarget        = "outbox"
)

// OutboxService is the outbound SOC outbox use case (RL08 section 2:
// outbound-only, store-and-forward event egress; RL04 section 6 overload
// semantics).
//
// Path enforced here: QUEUED -> SENT when the transport acknowledges a flush
// attempt, QUEUED -> QUEUED (retry) when an attempt fails below MaxAttempts,
// and QUEUED -> DEAD when the MaxAttempts-th attempt fails. A record is marked
// SENT only after the transport returns without error (ack-before-discard); a
// failed attempt never discards the record. DEAD records are retained as dead
// letters for inspection, never silently dropped, and are never retried. Every
// flush attempt ends in exactly one counted outcome in the returned FlushStats
// (attempted == sent + failed + deadLettered); a transport error for one
// record is caught, counted and audited, and the flush continues with the next
// queued record of the tenant (in insertion order). Events of other tenants
// are never attempted by a tenant flush.
//
// Attempts counts failed attempts only: a successful attempt leaves it
// unchanged, so a record sent after two failures remains SENT with attempts ==
// 2 (its lastError likewise retains the most recent failure message). No
// method reads a clock; every instant is caller-supplied.
//
// Authorization gate (S2, S5, deny-by-default): every mutating method first
// requires a non-blank actor (ValidationError before any authorization check,
// writing no audit record) and identityPort.Authorize(actor, action) for its
// per-action gate ("outbox.enqueue" for Enqueue, "outbox.flush" for
// FlushTenant). A denied actor is audited as AUTH_DENIED (target is the
// attempted tenant id, or the literal "outbox" when that tenant is blank;
// detail is the authorize action string) and then rejected with
// StateError("unauthorized"); nothing is mutated and no sequence number is
// consumed. The gate runs before field checks: for Enqueue the attempted
// tenant is taken from the event when present (a nil event yields the "outbox"
// target), and the nil-event check runs after the gate.
//
// Enqueue is idempotent on (tenantId, eventId): enqueueing a tenant/event pair
// that is already known in any state returns the existing record unchanged
// (audited ENQUEUE_DEDUPED) and consumes no sequence number. New records get
// deterministic ids "outbox-1", "outbox-2", ... in creation order; only a
// newly created record consumes a sequence number. The payload captured at
// enqueue time is the JSON document sent verbatim on every attempt: eventId,
// tenantId, schemaVersion, sourceType, sensorId, vendorEventId, disposition
// (enum name), flowId, assetRef, ruleId and ruleVersion, with absent fields
// omitted except eventId/tenantId/disposition, which are always present (a
// null disposition is written as JSON null). Successful enqueue is audited
// ENQUEUED with the event id as detail; the flush outcomes are audited SENT
// (detail "sent" — the response body is never logged), FLUSH_FAILED and
// DEAD_LETTER (detail is the transport error message), each targeted at the
// message id.
//
// The passive lookups Get, Pending, DeadLetters and AuditTrail are not gated,
// consistent with the other lifecycle services; Pending fails closed (a blank
// tenant matches nothing). The audit trail lives in the injected AuditStore
// (this service's own disjoint instance), so it likewise survives a restart
// when a durable audit store is wired.
type OutboxService struct {
	identityPort domain.IdentityPort
	transport    domain.HTTPTransport
	outboxStore  domain.OutboxStore
	auditStore   domain.AuditStore
	eventWriter  domain.EventOutboxWriter
	nextSequence int
}

// NewOutboxService validates dependencies, seeds the id sequence from the
// store, and builds the outbox service.
func NewOutboxService(
	identityPort domain.IdentityPort,
	transport domain.HTTPTransport,
	outboxStore domain.OutboxStore,
	auditStore domain.AuditStore,
) (*OutboxService, error) {
	if identityPort == nil {
		return nil, domain.NewValidationError("identityPort must not be null")
	}
	if transport == nil {
		return nil, domain.NewValidationError("transport must not be null")
	}
	if outboxStore == nil {
		return nil, domain.NewValidationError("outboxStore must not be null")
	}
	if auditStore == nil {
		return nil, domain.NewValidationError("auditStore must not be null")
	}
	count, err := outboxStore.CountAll()
	if err != nil {
		return nil, fmt.Errorf("seed outbox sequence: %w", err)
	}
	return &OutboxService{
		identityPort: identityPort,
		transport:    transport,
		outboxStore:  outboxStore,
		auditStore:   auditStore,
		// Records are never deleted from the store, so seeding from the stored
		// count keeps the generated "outbox-<n>" ids unique across a restart
		// over a durable store.
		nextSequence: count,
	}, nil
}

// NewOutboxServiceWithEventWriter builds the outbox service with the unified
// event+outbox transaction writer wired (ADR-0011 section 7 remediation).
// The store and writer must address the same database file; EnqueueAndStore
// uses the writer to store an event and queue its outbox record atomically.
func NewOutboxServiceWithEventWriter(
	identityPort domain.IdentityPort,
	transport domain.HTTPTransport,
	outboxStore domain.OutboxStore,
	auditStore domain.AuditStore,
	eventWriter domain.EventOutboxWriter,
) (*OutboxService, error) {
	service, err := NewOutboxService(identityPort, transport, outboxStore, auditStore)
	if err != nil {
		return nil, err
	}
	if eventWriter == nil {
		return nil, domain.NewValidationError("eventWriter must not be null")
	}
	service.eventWriter = eventWriter
	return service, nil
}

// Enqueue queues event for store-and-forward delivery to the SOC, or returns
// the existing record unchanged when its (tenantId, eventId) pair is already
// known in any state.
func (s *OutboxService) Enqueue(event *domain.NormalizedEvent, actor string, at time.Time) (domain.OutboxRecord, error) {
	attemptedTenant := ""
	if event != nil {
		attemptedTenant = event.TenantID
	}
	if err := s.requireAuthorized(actor, outboxEnqueueAction, attemptedTenant, at); err != nil {
		return domain.OutboxRecord{}, err
	}
	if event == nil {
		return domain.OutboxRecord{}, domain.NewValidationError("event must not be null")
	}
	if err := requireNonBlank(event.TenantID, "tenantId"); err != nil {
		return domain.OutboxRecord{}, err
	}
	if err := requireNonBlank(event.EventID, "eventId"); err != nil {
		return domain.OutboxRecord{}, err
	}
	existing, found, err := s.outboxStore.FindByTenantAndEvent(event.TenantID, event.EventID)
	if err != nil {
		return domain.OutboxRecord{}, err
	}
	if found {
		if err := s.addAudit(actor, "ENQUEUE_DEDUPED", existing.MessageID, at, event.EventID, existing.TenantID); err != nil {
			return domain.OutboxRecord{}, err
		}
		return existing, nil
	}
	payload, err := outboxPayloadJSON(event)
	if err != nil {
		return domain.OutboxRecord{}, err
	}
	s.nextSequence++
	messageID := "outbox-" + strconv.Itoa(s.nextSequence)
	created := domain.OutboxRecord{
		MessageID:   messageID,
		TenantID:    event.TenantID,
		EventID:     event.EventID,
		PayloadJSON: payload,
		State:       domain.OutboxStateQueued,
		Attempts:    0,
		LastError:   "",
		EnqueuedAt:  at,
		UpdatedAt:   at,
	}
	if _, err := s.outboxStore.Insert(created); err != nil {
		return domain.OutboxRecord{}, err
	}
	if err := s.addAudit(actor, "ENQUEUED", messageID, at, event.EventID, event.TenantID); err != nil {
		return domain.OutboxRecord{}, err
	}
	return created, nil
}

// EnqueueAndStore stores event through the unified event+outbox transaction
// and queues its outbox record in the same atomic commit (ADR-0010 section 4,
// ADR-0011 section 7 remediation). Authorization, validation, payload capture,
// deterministic outbox-<n> ids and audit actions match Enqueue; the only
// difference is that the event and outbox rows are written together through
// the configured EventOutboxWriter, so a crash between event storage and
// enqueue cannot leave a stored event with no queue record.
func (s *OutboxService) EnqueueAndStore(event *domain.NormalizedEvent, actor string, at time.Time) (domain.SaveOutcome, domain.OutboxRecord, error) {
	attemptedTenant := ""
	if event != nil {
		attemptedTenant = event.TenantID
	}
	if err := s.requireAuthorized(actor, outboxEnqueueAction, attemptedTenant, at); err != nil {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, err
	}
	if s.eventWriter == nil {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, domain.NewStateError(
			"event outbox writer is not configured")
	}
	if event == nil {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, domain.NewValidationError("event must not be null")
	}
	if err := requireNonBlank(event.TenantID, "tenantId"); err != nil {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, err
	}
	if err := requireNonBlank(event.EventID, "eventId"); err != nil {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, err
	}
	existing, found, err := s.outboxStore.FindByTenantAndEvent(event.TenantID, event.EventID)
	if err != nil {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, err
	}
	if found {
		outcome, stored, err := s.eventWriter.SaveEventAndOutbox(event, existing)
		if err != nil {
			return domain.SaveOutcome{}, domain.OutboxRecord{}, err
		}
		if err := s.addAudit(actor, "ENQUEUE_DEDUPED", stored.MessageID, at, event.EventID, stored.TenantID); err != nil {
			return domain.SaveOutcome{}, domain.OutboxRecord{}, err
		}
		return outcome, stored, nil
	}
	payload, err := outboxPayloadJSON(event)
	if err != nil {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, err
	}
	s.nextSequence++
	messageID := "outbox-" + strconv.Itoa(s.nextSequence)
	created := domain.OutboxRecord{
		MessageID:   messageID,
		TenantID:    event.TenantID,
		EventID:     event.EventID,
		PayloadJSON: payload,
		State:       domain.OutboxStateQueued,
		Attempts:    0,
		LastError:   "",
		EnqueuedAt:  at,
		UpdatedAt:   at,
	}
	outcome, stored, err := s.eventWriter.SaveEventAndOutbox(event, created)
	if err != nil {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, err
	}
	auditAction := "ENQUEUED"
	if stored.MessageID != created.MessageID {
		auditAction = "ENQUEUE_DEDUPED"
	}
	if err := s.addAudit(actor, auditAction, stored.MessageID, at, event.EventID, stored.TenantID); err != nil {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, err
	}
	return outcome, stored, nil
}

// FlushTenant attempts delivery of every QUEUED record of tenantID, in
// insertion order, via PUT /tenants/<tenantId>/events/<eventId> with the
// payload captured at enqueue time, and returns the counted outcomes of this
// flush.
func (s *OutboxService) FlushTenant(tenantID, actor string, at time.Time) (domain.FlushStats, error) {
	if err := s.requireAuthorized(actor, outboxFlushAction, tenantID, at); err != nil {
		return domain.FlushStats{}, err
	}
	if err := requireNonBlank(tenantID, "tenantId"); err != nil {
		return domain.FlushStats{}, err
	}
	due, err := s.outboxStore.FindByTenantAndState(tenantID, domain.OutboxStateQueued)
	if err != nil {
		return domain.FlushStats{}, err
	}
	var stats domain.FlushStats
	for _, record := range due {
		stats.Attempted++
		body := record.PayloadJSON
		_, sendErr := s.transport.Send("PUT", "/tenants/"+tenantID+"/events/"+record.EventID, &body)
		if sendErr != nil {
			// Only the transport call is caught: a store failure while recording
			// the outcome below (or after a successful send) propagates, never
			// being counted as a transport failure.
			newAttempts := record.Attempts + 1
			errorText := sendErr.Error()
			if newAttempts >= MaxAttempts {
				if err := s.outboxStore.Update(record.WithState(domain.OutboxStateDead, newAttempts, errorText, at)); err != nil {
					return stats, err
				}
				if err := s.addAudit(actor, "DEAD_LETTER", record.MessageID, at, errorText, record.TenantID); err != nil {
					return stats, err
				}
				stats.DeadLettered++
			} else {
				if err := s.outboxStore.Update(record.WithState(domain.OutboxStateQueued, newAttempts, errorText, at)); err != nil {
					return stats, err
				}
				if err := s.addAudit(actor, "FLUSH_FAILED", record.MessageID, at, errorText, record.TenantID); err != nil {
					return stats, err
				}
				stats.Failed++
			}
			continue
		}
		updated := record.WithState(domain.OutboxStateSent, record.Attempts, record.LastError, at)
		if err := s.outboxStore.Update(updated); err != nil {
			return stats, err
		}
		if err := s.addAudit(actor, "SENT", record.MessageID, at, "sent", record.TenantID); err != nil {
			return stats, err
		}
		stats.Sent++
	}
	return stats, nil
}

// Get returns the record for messageID; blank or unknown ids raise a
// ValidationError.
func (s *OutboxService) Get(messageID string) (domain.OutboxRecord, error) {
	if err := requireNonBlank(messageID, "messageId"); err != nil {
		return domain.OutboxRecord{}, err
	}
	record, found, err := s.outboxStore.FindByMessageID(messageID)
	if err != nil {
		return domain.OutboxRecord{}, err
	}
	if !found {
		return domain.OutboxRecord{}, domain.NewValidationError("unknown messageId: %s", messageID)
	}
	return record, nil
}

// Pending returns a defensive copy of the QUEUED records of tenantID, in
// insertion order; a blank tenant matches nothing (fail-closed).
func (s *OutboxService) Pending(tenantID string) ([]domain.OutboxRecord, error) {
	if isBlank(tenantID) {
		return []domain.OutboxRecord{}, nil
	}
	records, err := s.outboxStore.FindByTenantAndState(tenantID, domain.OutboxStateQueued)
	if err != nil {
		return nil, err
	}
	return copyOutboxRecords(records), nil
}

// DeadLetters returns a defensive copy of all DEAD records, in insertion
// order.
func (s *OutboxService) DeadLetters() ([]domain.OutboxRecord, error) {
	records, err := s.outboxStore.FindByState(domain.OutboxStateDead)
	if err != nil {
		return nil, err
	}
	return copyOutboxRecords(records), nil
}

// AuditTrail returns a defensive copy of this service's audit records in the
// order written.
func (s *OutboxService) AuditTrail() ([]domain.AuditRecord, error) {
	records, err := s.auditStore.FindAll()
	if err != nil {
		return nil, err
	}
	copied := make([]domain.AuditRecord, len(records))
	copy(copied, records)
	return copied, nil
}

func (s *OutboxService) requireAuthorized(actor, action, tenantIDForAudit string, at time.Time) error {
	if err := requireNonBlank(actor, "actor"); err != nil {
		return err
	}
	if !s.identityPort.Authorize(actor, action) {
		tenant := blankToNull(tenantIDForAudit)
		target := outboxTarget
		if tenant != "" {
			target = tenantIDForAudit
		}
		if err := s.addAudit(actor, "AUTH_DENIED", target, at, action, tenant); err != nil {
			return err
		}
		return domain.NewStateError("unauthorized")
	}
	return nil
}

func (s *OutboxService) addAudit(actor, action, targetID string, at time.Time, detail, tenantID string) error {
	return s.auditStore.Append(domain.AuditRecord{
		Actor:    actor,
		Action:   action,
		TargetID: targetID,
		At:       at,
		Detail:   detail,
		TenantID: tenantID,
	})
}

func copyOutboxRecords(records []domain.OutboxRecord) []domain.OutboxRecord {
	copied := make([]domain.OutboxRecord, len(records))
	copy(copied, records)
	return copied
}

// outboxPayload is the JSON document captured at enqueue time. Field order
// mirrors the Java Jackson ObjectNode: eventId, tenantId, schemaVersion,
// sourceType, sensorId, vendorEventId, disposition, flowId, assetRef, ruleId,
// ruleVersion. Absent optional fields are omitted; disposition is always
// present and is JSON null when the event has no disposition.
type outboxPayload struct {
	EventID       string  `json:"eventId"`
	TenantID      string  `json:"tenantId"`
	SchemaVersion *string `json:"schemaVersion,omitempty"`
	SourceType    *string `json:"sourceType,omitempty"`
	SensorID      *string `json:"sensorId,omitempty"`
	VendorEventID *string `json:"vendorEventId,omitempty"`
	Disposition   *string `json:"disposition"`
	FlowID        *string `json:"flowId,omitempty"`
	AssetRef      *string `json:"assetRef,omitempty"`
	RuleID        *string `json:"ruleId,omitempty"`
	RuleVersion   *string `json:"ruleVersion,omitempty"`
}

func stringPointerIfNonBlank(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func outboxPayloadJSON(event *domain.NormalizedEvent) (string, error) {
	var disposition *string
	if event.Disposition != "" {
		value := string(event.Disposition)
		disposition = &value
	}
	document := outboxPayload{
		EventID:       event.EventID,
		TenantID:      event.TenantID,
		SchemaVersion: stringPointerIfNonBlank(event.SchemaVersion),
		SourceType:    event.SourceType,
		SensorID:      event.SensorID,
		VendorEventID: stringPointerIfNonBlank(event.VendorEventID),
		Disposition:   disposition,
		FlowID:        stringPointerIfNonBlank(event.FlowID),
		AssetRef:      stringPointerIfNonBlank(event.AssetRef),
		RuleID:        stringPointerIfNonBlank(event.RuleID),
		RuleVersion:   stringPointerIfNonBlank(event.RuleVersion),
	}
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(document); err != nil {
		return "", domain.NewStateError("failed to serialize outbox payload: %v", err)
	}
	return string(bytes.TrimRight(buffer.Bytes(), "\n")), nil
}
