package persistence

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"aegis-core/internal/domain"

	_ "modernc.org/sqlite"
)

const eventColumns = "tenant_id, source_type, sensor_id, vendor_event_id, schema_version, event_id, disposition," +
	" event_time_observed, event_time_ingested, flow_id, asset_ref, rule_id, rule_version," +
	" vendor_severity_raw, src_ip, dst_ip, src_port, dst_port, protocol, indicator_ref"

const createEventsTableSQL = "CREATE TABLE IF NOT EXISTS events(" +
	"seq INTEGER PRIMARY KEY AUTOINCREMENT, " +
	"tenant_id TEXT NOT NULL, " +
	"source_type TEXT, " +
	"sensor_id TEXT, " +
	"vendor_event_id TEXT NOT NULL, " +
	"schema_version TEXT, " +
	"event_id TEXT, " +
	"disposition TEXT, " +
	"event_time_observed TEXT, " +
	"event_time_ingested TEXT, " +
	"flow_id TEXT, " +
	"asset_ref TEXT, " +
	"rule_id TEXT, " +
	"rule_version TEXT, " +
	"vendor_severity_raw TEXT, " +
	"src_ip TEXT, " +
	"dst_ip TEXT, " +
	"src_port INTEGER, " +
	"dst_port INTEGER, " +
	"protocol TEXT, " +
	"indicator_ref TEXT, " +
	"UNIQUE(tenant_id, source_type, sensor_id, vendor_event_id))"

const insertEventSQL = "INSERT INTO events (tenant_id, source_type, sensor_id, vendor_event_id, schema_version," +
	" event_id, disposition, event_time_observed, event_time_ingested, flow_id, asset_ref," +
	" rule_id, rule_version, vendor_severity_raw, src_ip, dst_ip, src_port, dst_port," +
	" protocol, indicator_ref)" +
	" VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)" +
	" ON CONFLICT(tenant_id, source_type, sensor_id, vendor_event_id) DO NOTHING"

// IS (not =) for source_type/sensor_id: null-safe equality, so a null
// component still matches the row stored under the same null component.
const selectByKeySQL = "SELECT " + eventColumns +
	" FROM events WHERE tenant_id = ? AND source_type IS ? AND sensor_id IS ?" +
	" AND vendor_event_id = ? ORDER BY seq ASC LIMIT 1"

const selectByTenantSQL = "SELECT " + eventColumns + " FROM events WHERE tenant_id = ? ORDER BY seq ASC"
const countByTenantSQL = "SELECT COUNT(*) FROM events WHERE tenant_id = ?"
const countEventsSQL = "SELECT COUNT(*) FROM events"

// SQLiteEventRepository is the SQLite-backed event repository with
// first-wins dedupe by (tenantId, sourceType, sensorId, vendorEventId).
//
// It holds a single SQLite connection (database/sql MaxOpenConns=1) and
// guards every public method with a mutex, mirroring the Java synchronized
// single-connection implementation. SQLite runs in WAL mode with
// busy_timeout=5000 and synchronous=FULL. Timestamps are stored as UTC
// RFC3339Nano text, preserving nanoseconds.
type SQLiteEventRepository struct {
	mu     sync.Mutex
	db     *sql.DB
	closed bool
}

// NewSQLiteEventRepository opens (creating if needed) the SQLite database at
// dbFile and ensures the events table exists.
func NewSQLiteEventRepository(dbFile string) (*SQLiteEventRepository, error) {
	if dbFile == "" {
		return nil, errors.New("dbFile must not be null")
	}
	absolute, err := filepath.Abs(dbFile)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve SQLite event database path: %s: %w", dbFile, err)
	}
	if parent := filepath.Dir(absolute); parent != "" {
		if err := os.MkdirAll(parent, 0o755); err != nil {
			return nil, fmt.Errorf("failed to create parent directory for SQLite event database: %s: %w", dbFile, err)
		}
	}
	db, err := sql.Open("sqlite", absolute)
	if err != nil {
		return nil, fmt.Errorf("failed to open SQLite event database: %s: %w", dbFile, err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	db.SetConnMaxIdleTime(0)

	initStatements := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA busy_timeout=5000",
		"PRAGMA synchronous=FULL",
		createEventsTableSQL,
	}
	for _, statement := range initStatements {
		if _, err := db.Exec(statement); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("failed to open SQLite event database: %s: %w", dbFile, err)
		}
	}
	return &SQLiteEventRepository{db: db}, nil
}

// Save stores event, or reports the previously stored event for the same
// dedupe key (first-wins). Validation messages mirror the in-memory
// repository.
func (r *SQLiteEventRepository) Save(event *domain.NormalizedEvent) (domain.SaveOutcome, error) {
	if event == nil {
		return domain.SaveOutcome{}, errors.New("event must not be null")
	}
	if strings.TrimSpace(event.TenantID) == "" {
		return domain.SaveOutcome{}, errors.New("tenantId is required for tenant-scoped storage; unscoped events belong in quarantine")
	}
	if strings.TrimSpace(event.VendorEventID) == "" {
		return domain.SaveOutcome{}, errors.New("vendorEventId is required for dedupe; malformed events belong in quarantine")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return domain.SaveOutcome{}, errors.New("failed to save event to SQLite event database: repository is closed")
	}
	// SQLite UNIQUE treats NULLs as distinct, so ON CONFLICT alone would never
	// fire for a nil sourceType/sensorId; pre-check with IS-based equality to
	// keep first-wins there.
	if event.SourceType == nil || event.SensorID == nil {
		existing, found, err := r.selectByKeyLocked(event)
		if err != nil {
			return domain.SaveOutcome{}, fmt.Errorf("failed to save event to SQLite event database: %w", err)
		}
		if found {
			return domain.SaveOutcome{Event: existing, Stored: false}, nil
		}
	}
	result, err := r.db.Exec(insertEventSQL, eventArgs(event)...)
	if err != nil {
		return domain.SaveOutcome{}, fmt.Errorf("failed to save event to SQLite event database: %w", err)
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return domain.SaveOutcome{}, fmt.Errorf("failed to save event to SQLite event database: %w", err)
	}
	if updated == 1 {
		return domain.SaveOutcome{Event: *event, Stored: true}, nil
	}
	existing, found, err := r.selectByKeyLocked(event)
	if err != nil {
		return domain.SaveOutcome{}, fmt.Errorf("failed to save event to SQLite event database: %w", err)
	}
	if !found {
		return domain.SaveOutcome{}, fmt.Errorf(
			"insert reported a duplicate key but no existing event was found for tenantId=%s, vendorEventId=%s",
			event.TenantID, event.VendorEventID)
	}
	return domain.SaveOutcome{Event: existing, Stored: false}, nil
}

// FindByTenant returns the events stored for tenantID, in insertion order.
// A null/blank tenant matches nothing (fail-closed).
func (r *SQLiteEventRepository) FindByTenant(tenantID string) ([]domain.NormalizedEvent, error) {
	if strings.TrimSpace(tenantID) == "" {
		return []domain.NormalizedEvent{}, nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil, errors.New("failed to query events from SQLite event database: repository is closed")
	}
	rows, err := r.db.Query(selectByTenantSQL, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to query events from SQLite event database: %w", err)
	}
	defer func() { _ = rows.Close() }()
	matches := make([]domain.NormalizedEvent, 0)
	for rows.Next() {
		event, err := scanEvent(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to query events from SQLite event database: %w", err)
		}
		matches = append(matches, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to query events from SQLite event database: %w", err)
	}
	return matches, nil
}

// CountByTenant returns how many events are stored for tenantID (0 for a
// null/blank tenant).
func (r *SQLiteEventRepository) CountByTenant(tenantID string) (int, error) {
	if strings.TrimSpace(tenantID) == "" {
		return 0, nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return 0, errors.New("failed to count events in SQLite event database: repository is closed")
	}
	var count int
	if err := r.db.QueryRow(countByTenantSQL, tenantID).Scan(&count); err != nil {
		return 0, fmt.Errorf("failed to count events in SQLite event database: %w", err)
	}
	return count, nil
}

// Count returns the total number of stored events across all tenants.
// Diagnostics only.
func (r *SQLiteEventRepository) Count() (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return 0, errors.New("failed to count events in SQLite event database: repository is closed")
	}
	var count int
	if err := r.db.QueryRow(countEventsSQL).Scan(&count); err != nil {
		return 0, fmt.Errorf("failed to count events in SQLite event database: %w", err)
	}
	return count, nil
}

// Close closes the underlying connection. Idempotent: subsequent calls are
// no-ops.
func (r *SQLiteEventRepository) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil
	}
	r.closed = true
	if err := r.db.Close(); err != nil {
		return fmt.Errorf("failed to close SQLite event database connection: %w", err)
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func (r *SQLiteEventRepository) selectByKeyLocked(event *domain.NormalizedEvent) (domain.NormalizedEvent, bool, error) {
	row := r.db.QueryRow(selectByKeySQL,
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

func nullableStringArg(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func eventArgs(event *domain.NormalizedEvent) []any {
	disposition := any(nil)
	if event.Disposition != "" {
		disposition = string(event.Disposition)
	}
	return []any{
		event.TenantID,
		nullableStringArg(event.SourceType),
		nullableStringArg(event.SensorID),
		event.VendorEventID,
		nullableText(event.SchemaVersion),
		nullableText(event.EventID),
		disposition,
		formatInstant(event.EventTimeObserved),
		formatInstant(event.EventTimeIngested),
		nullableText(event.FlowID),
		nullableText(event.AssetRef),
		nullableText(event.RuleID),
		nullableText(event.RuleVersion),
		nullableText(event.VendorSeverityRaw),
		nullableText(event.SrcIP),
		nullableText(event.DstIP),
		nullableIntArg(event.SrcPort),
		nullableIntArg(event.DstPort),
		nullableText(event.Protocol),
		nullableText(event.IndicatorRef),
	}
}

func nullableText(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func nullableIntArg(port *int) any {
	if port == nil {
		return nil
	}
	return *port
}

func formatInstant(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func scanEvent(scanner rowScanner) (domain.NormalizedEvent, error) {
	var (
		tenantID      sql.NullString
		sourceType    sql.NullString
		sensorID      sql.NullString
		vendorEventID sql.NullString
		schemaVersion sql.NullString
		eventID       sql.NullString
		disposition   sql.NullString
		observed      sql.NullString
		ingested      sql.NullString
		flowID        sql.NullString
		assetRef      sql.NullString
		ruleID        sql.NullString
		ruleVersion   sql.NullString
		severityRaw   sql.NullString
		srcIP         sql.NullString
		dstIP         sql.NullString
		srcPort       sql.NullInt64
		dstPort       sql.NullInt64
		protocol      sql.NullString
		indicatorRef  sql.NullString
	)
	if err := scanner.Scan(
		&tenantID,
		&sourceType,
		&sensorID,
		&vendorEventID,
		&schemaVersion,
		&eventID,
		&disposition,
		&observed,
		&ingested,
		&flowID,
		&assetRef,
		&ruleID,
		&ruleVersion,
		&severityRaw,
		&srcIP,
		&dstIP,
		&srcPort,
		&dstPort,
		&protocol,
		&indicatorRef,
	); err != nil {
		return domain.NormalizedEvent{}, err
	}
	dispositionValue := domain.Disposition(disposition.String)
	if disposition.Valid && !dispositionValue.Valid() {
		return domain.NormalizedEvent{}, fmt.Errorf("unknown disposition %q in events table", disposition.String)
	}
	observedAt, err := parseInstant(observed)
	if err != nil {
		return domain.NormalizedEvent{}, err
	}
	ingestedAt, err := parseInstant(ingested)
	if err != nil {
		return domain.NormalizedEvent{}, err
	}
	event := domain.NormalizedEvent{
		SchemaVersion:     schemaVersion.String,
		SourceType:        nullableString(sourceType),
		SensorID:          nullableString(sensorID),
		VendorEventID:     vendorEventID.String,
		Disposition:       dispositionValue,
		EventID:           eventID.String,
		EventTimeObserved: observedAt,
		EventTimeIngested: ingestedAt,
		FlowID:            flowID.String,
		AssetRef:          assetRef.String,
		RuleID:            ruleID.String,
		RuleVersion:       ruleVersion.String,
		VendorSeverityRaw: severityRaw.String,
		SrcIP:             srcIP.String,
		DstIP:             dstIP.String,
		SrcPort:           nullableInt(srcPort),
		DstPort:           nullableInt(dstPort),
		Protocol:          protocol.String,
		IndicatorRef:      indicatorRef.String,
		TenantID:          tenantID.String,
	}
	return event, nil
}

func nullableString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	text := value.String
	return &text
}

func nullableInt(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}
	number := int(value.Int64)
	return &number
}

func parseInstant(value sql.NullString) (time.Time, error) {
	if !value.Valid {
		return time.Time{}, nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, value.String)
	if err != nil {
		return time.Time{}, fmt.Errorf("unparseable timestamp in events table: %w", err)
	}
	return parsed.UTC(), nil
}
