package persistence

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"

	"aegis-core/internal/domain"
)

// SQLiteEventOutboxWriter stores a NormalizedEvent and its queued outbox
// record in a single SQLite transaction on one database file, closing the
// ADR-0011 section 7 critical gap where event storage and outbox enqueue
// spanned two stores and a crash between them could lose the queue record.
//
// The database hosts the events and outbox schemas (versioned independently
// through schema_migrations). Event dedupe follows SQLiteEventRepository
// exactly (first-wins on tenantId, sourceType, sensorId, vendorEventId,
// including nil sourceType/sensorId handled with IS-based matching); outbox
// dedupe is (tenant_id, event_id). When the event already exists its stored
// value is returned with Stored == false; when the outbox record already
// exists it is returned unchanged. A failure of either write rolls back the
// whole transaction.
type SQLiteEventOutboxWriter struct {
	mu     sync.Mutex
	db     *sql.DB
	closed bool
}

// NewSQLiteEventOutboxWriter opens (creating if needed) the SQLite database
// at dbFile and ensures both the events and outbox schemas are at their
// supported versions.
func NewSQLiteEventOutboxWriter(dbFile string) (*SQLiteEventOutboxWriter, error) {
	db, err := openSQLiteStore(dbFile, "event outbox",
		sqliteComponent{
			name: "events",
			migrations: []sqliteMigration{
				{version: 1, statements: []string{createEventsTableSQL}},
			},
		},
		outboxMigration(),
	)
	if err != nil {
		return nil, err
	}
	return &SQLiteEventOutboxWriter{db: db}, nil
}

// SaveEventAndOutbox atomically stores event and ensures record exists for its
// (tenantId, eventId) pair. Either both the event row and the outbox row are
// committed or neither is.
func (w *SQLiteEventOutboxWriter) SaveEventAndOutbox(
	event *domain.NormalizedEvent,
	record domain.OutboxRecord,
) (domain.SaveOutcome, domain.OutboxRecord, error) {
	if event == nil {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, errors.New("event must not be null")
	}
	if strings.TrimSpace(event.TenantID) == "" {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, errors.New(
			"tenantId is required for tenant-scoped storage; unscoped events belong in quarantine")
	}
	if strings.TrimSpace(event.VendorEventID) == "" {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, errors.New(
			"vendorEventId is required for dedupe; malformed events belong in quarantine")
	}
	if blankText(record.MessageID) || blankText(record.TenantID) || blankText(record.EventID) {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, domain.NewValidationError(
			"messageId, tenantId and eventId must not be null or blank")
	}
	if record.TenantID != event.TenantID || record.EventID != event.EventID {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, domain.NewValidationError(
			"outbox record must target the same tenantId and eventId as the stored event")
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, errors.New(
			"failed to save event and outbox record: writer is closed")
	}
	tx, err := w.db.Begin()
	if err != nil {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, sqliteStateError("failed to save event and outbox record to SQLite event outbox database", err)
	}
	defer func() { _ = tx.Rollback() }()

	outcome, err := saveEventInTx(tx, event)
	if err != nil {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, sqliteStateError("failed to save event and outbox record to SQLite event outbox database", err)
	}
	// A first-wins dedupe hit for another event id means this event was not
	// stored; queuing an outbox record for it would point at an unstored event,
	// so fail closed and roll the transaction back.
	if outcome.Event.EventID != record.EventID {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, domain.NewValidationError(
			"dedupe key already stored under eventId %s, not %s", outcome.Event.EventID, record.EventID)
	}
	existing, found, err := findOutboxByTenantAndEventInTx(tx, record.TenantID, record.EventID)
	if err != nil {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, sqliteStateError("failed to save event and outbox record to SQLite event outbox database", err)
	}
	storedRecord := existing
	if !found {
		if _, err := tx.Exec(insertOutboxSQL, outboxArgs(record)...); err != nil {
			return domain.SaveOutcome{}, domain.OutboxRecord{}, sqliteStateError(
				"failed to save event and outbox record to SQLite event outbox database", err)
		}
		storedRecord = record
	}
	if err := tx.Commit(); err != nil {
		return domain.SaveOutcome{}, domain.OutboxRecord{}, sqliteStateError("failed to save event and outbox record to SQLite event outbox database", err)
	}
	return outcome, storedRecord, nil
}

// Close closes the underlying connection. Idempotent: subsequent calls are
// no-ops.
func (w *SQLiteEventOutboxWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil
	}
	w.closed = true
	if err := w.db.Close(); err != nil {
		return fmt.Errorf("failed to close SQLite event outbox database connection: %w", err)
	}
	return nil
}

// saveEventInTx implements the first-wins event dedupe inside tx.
func saveEventInTx(tx *sql.Tx, event *domain.NormalizedEvent) (domain.SaveOutcome, error) {
	if event.SourceType == nil || event.SensorID == nil {
		existing, found, err := selectEventByKeyInTx(tx, event)
		if err != nil {
			return domain.SaveOutcome{}, err
		}
		if found {
			return domain.SaveOutcome{Event: existing, Stored: false}, nil
		}
	}
	result, err := tx.Exec(insertEventSQL, eventArgs(event)...)
	if err != nil {
		return domain.SaveOutcome{}, err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return domain.SaveOutcome{}, err
	}
	if updated == 1 {
		return domain.SaveOutcome{Event: *event, Stored: true}, nil
	}
	existing, found, err := selectEventByKeyInTx(tx, event)
	if err != nil {
		return domain.SaveOutcome{}, err
	}
	if !found {
		return domain.SaveOutcome{}, fmt.Errorf(
			"insert reported a duplicate key but no existing event was found for tenantId=%s, vendorEventId=%s",
			event.TenantID, event.VendorEventID)
	}
	return domain.SaveOutcome{Event: existing, Stored: false}, nil
}

func selectEventByKeyInTx(tx *sql.Tx, event *domain.NormalizedEvent) (domain.NormalizedEvent, bool, error) {
	row := tx.QueryRow(selectByKeySQL,
		event.TenantID,
		nullableStringArg(event.SourceType),
		nullableStringArg(event.SensorID),
		event.VendorEventID,
	)
	existing, err := scanEvent(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.NormalizedEvent{}, false, nil
	}
	if err != nil {
		return domain.NormalizedEvent{}, false, err
	}
	return existing, true, nil
}

func findOutboxByTenantAndEventInTx(tx *sql.Tx, tenantID, eventID string) (domain.OutboxRecord, bool, error) {
	row := tx.QueryRow(selectOutboxByTenantAndEventSQL, tenantID, eventID)
	record, err := scanOutboxRecord(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.OutboxRecord{}, false, nil
	}
	if err != nil {
		return domain.OutboxRecord{}, false, err
	}
	return record, true, nil
}
