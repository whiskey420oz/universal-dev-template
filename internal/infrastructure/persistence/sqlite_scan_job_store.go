package persistence

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"

	"aegis-core/internal/domain"
)

const scanJobColumns = "job_id, kind, target, state, submitted_at, submitted_by, idempotency_key," +
	" result_summary, tenant_id"

const createScanJobsTableSQL = "CREATE TABLE IF NOT EXISTS scan_jobs(" +
	"job_id TEXT PRIMARY KEY, " +
	"kind TEXT, " +
	"target TEXT, " +
	"state TEXT, " +
	"submitted_at TEXT, " +
	"submitted_by TEXT, " +
	"idempotency_key TEXT, " +
	"result_summary TEXT, " +
	"tenant_id TEXT)"

const createScanJobsTenantIndexSQL = "CREATE INDEX IF NOT EXISTS idx_scan_jobs_tenant_id ON scan_jobs(tenant_id)"
const createScanJobsIdempotencyIndexSQL = "CREATE INDEX IF NOT EXISTS idx_scan_jobs_idempotency_key" +
	" ON scan_jobs(idempotency_key)"

const saveScanJobSQL = "INSERT INTO scan_jobs (" + scanJobColumns + ") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) " +
	"ON CONFLICT(job_id) DO UPDATE SET " +
	"kind = excluded.kind, " +
	"target = excluded.target, " +
	"state = excluded.state, " +
	"submitted_at = excluded.submitted_at, " +
	"submitted_by = excluded.submitted_by, " +
	"idempotency_key = excluded.idempotency_key, " +
	"result_summary = excluded.result_summary, " +
	"tenant_id = excluded.tenant_id"

const selectScanJobSQL = "SELECT " + scanJobColumns + " FROM scan_jobs WHERE job_id = ?"

const selectScanJobByIdempotencyKeySQL = "SELECT " + scanJobColumns +
	" FROM scan_jobs WHERE idempotency_key = ? ORDER BY rowid ASC LIMIT 1"

const selectScanJobsByTenantSQL = "SELECT " + scanJobColumns +
	" FROM scan_jobs WHERE tenant_id = ? ORDER BY rowid ASC"

const selectAllScanJobsSQL = "SELECT " + scanJobColumns + " FROM scan_jobs ORDER BY rowid ASC"
const countScanJobsSQL = "SELECT COUNT(*) FROM scan_jobs"

// SQLiteScanJobStore is the SQLite-backed scan job store: records survive a
// restart keyed globally by job_id regardless of tenant (mirroring the
// service's global keying), listed in rowid insertion order. tenant_id and
// idempotency_key are plain indexed columns, so idempotency-key uniqueness is
// enforced by the service through the global FindByIdempotencyKey lookup, not
// by the store.
type SQLiteScanJobStore struct {
	mu     sync.Mutex
	db     *sql.DB
	closed bool
}

// NewSQLiteScanJobStore opens (creating if needed) the SQLite database at
// dbFile and ensures the scan job schema is at the supported version.
func NewSQLiteScanJobStore(dbFile string) (*SQLiteScanJobStore, error) {
	db, err := openSQLiteStore(dbFile, "scan job", sqliteComponent{
		name: "scan_job",
		migrations: []sqliteMigration{
			{version: 1, statements: []string{
				createScanJobsTableSQL,
				createScanJobsTenantIndexSQL,
				createScanJobsIdempotencyIndexSQL,
			}},
		},
	})
	if err != nil {
		return nil, err
	}
	return &SQLiteScanJobStore{db: db}, nil
}

// FindByJobID returns the record stored under jobID, if one is stored. A blank
// job id matches nothing.
func (s *SQLiteScanJobStore) FindByJobID(jobID string) (domain.ScanJob, bool, error) {
	if blankText(jobID) {
		return domain.ScanJob{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	job, err := scanScanJobRow(s.db.QueryRow(selectScanJobSQL, jobID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ScanJob{}, false, nil
	}
	if err != nil {
		return domain.ScanJob{}, false, sqliteStateError("failed to query scan job from SQLite scan job database", err)
	}
	return job, true, nil
}

// FindByIdempotencyKey returns the first-inserted record carrying
// idempotencyKey across all tenants, if one is stored. A blank key matches
// nothing.
func (s *SQLiteScanJobStore) FindByIdempotencyKey(idempotencyKey string) (domain.ScanJob, bool, error) {
	if blankText(idempotencyKey) {
		return domain.ScanJob{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	job, err := scanScanJobRow(s.db.QueryRow(selectScanJobByIdempotencyKeySQL, idempotencyKey))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ScanJob{}, false, nil
	}
	if err != nil {
		return domain.ScanJob{}, false, sqliteStateError(
			"failed to query scan job by idempotency key from SQLite scan job database", err)
	}
	return job, true, nil
}

// Save inserts record under its job id, or replaces the record already stored
// under that id in place, and returns it. A blank job id returns a
// domain.ValidationError.
func (s *SQLiteScanJobStore) Save(record domain.ScanJob) (domain.ScanJob, error) {
	if err := requireNonBlankField(record.JobID, "jobId"); err != nil {
		return domain.ScanJob{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.db.Exec(
		saveScanJobSQL,
		record.JobID,
		nullableText(string(record.Kind)),
		nullableText(record.Target),
		nullableText(string(record.State)),
		formatInstant(record.SubmittedAt),
		nullableText(record.SubmittedBy),
		nullableText(record.IdempotencyKey),
		nullableText(record.ResultSummary),
		nullableText(record.TenantID),
	); err != nil {
		return domain.ScanJob{}, sqliteStateError("failed to save scan job into SQLite scan job database", err)
	}
	return record, nil
}

// FindByTenant returns all records belonging to tenantID in insertion order,
// as a defensive copy; a blank tenant matches nothing.
func (s *SQLiteScanJobStore) FindByTenant(tenantID string) ([]domain.ScanJob, error) {
	matches := make([]domain.ScanJob, 0)
	if blankText(tenantID) {
		return matches, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(selectScanJobsByTenantSQL, tenantID)
	if err != nil {
		return nil, sqliteStateError(
			"failed to query scan jobs by tenant from SQLite scan job database", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		job, err := scanScanJobRow(rows)
		if err != nil {
			return nil, sqliteStateError(
				"failed to query scan jobs by tenant from SQLite scan job database", err)
		}
		matches = append(matches, job)
	}
	if err := rows.Err(); err != nil {
		return nil, sqliteStateError(
			"failed to query scan jobs by tenant from SQLite scan job database", err)
	}
	return matches, nil
}

// FindAll returns a copy of all stored records in insertion order.
func (s *SQLiteScanJobStore) FindAll() ([]domain.ScanJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.Query(selectAllScanJobsSQL)
	if err != nil {
		return nil, sqliteStateError("failed to query scan jobs from SQLite scan job database", err)
	}
	defer func() { _ = rows.Close() }()
	jobs := make([]domain.ScanJob, 0)
	for rows.Next() {
		job, err := scanScanJobRow(rows)
		if err != nil {
			return nil, sqliteStateError("failed to query scan jobs from SQLite scan job database", err)
		}
		jobs = append(jobs, job)
	}
	if err := rows.Err(); err != nil {
		return nil, sqliteStateError("failed to query scan jobs from SQLite scan job database", err)
	}
	return jobs, nil
}

// CountAll returns the total number of stored records across all tenants.
func (s *SQLiteScanJobStore) CountAll() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var count int
	if err := s.db.QueryRow(countScanJobsSQL).Scan(&count); err != nil {
		return 0, sqliteStateError("failed to count scan jobs in SQLite scan job database", err)
	}
	return count, nil
}

// Close closes the underlying connection. Idempotent: subsequent calls are
// no-ops.
func (s *SQLiteScanJobStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("failed to close SQLite scan job database connection: %w", err)
	}
	return nil
}

func scanScanJobRow(scanner rowScanner) (domain.ScanJob, error) {
	var (
		jobID          sql.NullString
		kind           sql.NullString
		target         sql.NullString
		state          sql.NullString
		submittedAt    sql.NullString
		submittedBy    sql.NullString
		idempotencyKey sql.NullString
		resultSummary  sql.NullString
		tenantID       sql.NullString
	)
	if err := scanner.Scan(
		&jobID, &kind, &target, &state, &submittedAt, &submittedBy,
		&idempotencyKey, &resultSummary, &tenantID,
	); err != nil {
		return domain.ScanJob{}, err
	}
	submitted, err := parseTableInstant(submittedAt, "scan_jobs")
	if err != nil {
		return domain.ScanJob{}, err
	}
	return domain.ScanJob{
		JobID:          jobID.String,
		Kind:           domain.ScanKind(kind.String),
		Target:         target.String,
		State:          domain.ScanJobState(state.String),
		SubmittedAt:    submitted,
		SubmittedBy:    submittedBy.String,
		IdempotencyKey: idempotencyKey.String,
		ResultSummary:  resultSummary.String,
		TenantID:       tenantID.String,
	}, nil
}
