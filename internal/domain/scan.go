package domain

import "time"

// ScanKind is the kind of async exposure-scan job (RL04 section 1:
// Amass/Nuclei/Naabu async exposure-scan job port; out of real-time pipeline
// scope).
type ScanKind string

const (
	ScanKindAmass  ScanKind = "AMASS"
	ScanKindNuclei ScanKind = "NUCLEI"
	ScanKindNaabu  ScanKind = "NAABU"
)

// ScanJobState is the lifecycle state of an async exposure-scan job (RL04
// section 1).
//
// Path enforced by ExposureScanService: QUEUED -> RUNNING -> COMPLETED|FAILED,
// with CANCELLED reachable from QUEUED only. COMPLETED, FAILED and CANCELLED
// are terminal.
type ScanJobState string

const (
	ScanJobStateQueued    ScanJobState = "QUEUED"
	ScanJobStateRunning   ScanJobState = "RUNNING"
	ScanJobStateCompleted ScanJobState = "COMPLETED"
	ScanJobStateFailed    ScanJobState = "FAILED"
	ScanJobStateCancelled ScanJobState = "CANCELLED"
)

// ScanJob is one async exposure-scan job (RL04 section 1).
//
// ResultSummary is empty (null) until a scan completes successfully and stays
// empty for FAILED and CANCELLED jobs. TenantID is blank in the record itself;
// ExposureScanService.Submit rejects a blank tenant.
type ScanJob struct {
	JobID          string
	Kind           ScanKind
	Target         string
	State          ScanJobState
	SubmittedAt    time.Time
	SubmittedBy    string
	IdempotencyKey string
	ResultSummary  string
	TenantID       string
}

// WithState returns a copy of this job with the given lifecycle state,
// preserving the result summary.
func (j ScanJob) WithState(newState ScanJobState) ScanJob {
	j.State = newState
	return j
}

// WithResult returns a copy of this job with the given result summary,
// preserving the lifecycle state.
func (j ScanJob) WithResult(newResultSummary string) ScanJob {
	j.ResultSummary = newResultSummary
	return j
}

// WithStateAndResult returns a copy of this job with the given lifecycle
// state and result summary.
func (j ScanJob) WithStateAndResult(newState ScanJobState, newResultSummary string) ScanJob {
	j.State = newState
	j.ResultSummary = newResultSummary
	return j
}

// ScanRunnerPort is the async exposure-scan runner port (RL04 section 1).
//
// Implementations run one scan of the given ScanKind against target and return
// a short result summary. A failed scan is signalled by returning a non-nil
// error; the caller records that as a FAILED job rather than propagating it.
type ScanRunnerPort interface {
	Run(kind ScanKind, target string) (string, error)
}

// ScanJobStore is the scan job store port behind ExposureScanService.
//
// Records are keyed globally by job id regardless of tenant, in insertion
// order. Save replaces an existing record in place without changing its
// position. Blank ids, idempotency keys or tenants match nothing
// (fail-closed). The service seeds its "scan-<n>" sequence from CountAll.
type ScanJobStore interface {
	// FindByJobID returns the record stored under jobID.
	FindByJobID(jobID string) (ScanJob, bool, error)

	// FindByIdempotencyKey returns the first-inserted record carrying
	// idempotencyKey across all tenants. Blank key matches nothing.
	FindByIdempotencyKey(idempotencyKey string) (ScanJob, bool, error)

	// Save inserts record under its job id, or replaces the record already
	// stored under that job id in place, and returns it.
	Save(record ScanJob) (ScanJob, error)

	// FindByTenant returns all records belonging to tenantID in insertion
	// order, as a defensive copy; blank tenant matches nothing.
	FindByTenant(tenantID string) ([]ScanJob, error)

	// FindAll returns all stored records in insertion order, as a defensive
	// copy.
	FindAll() ([]ScanJob, error)

	// CountAll returns the total number of stored records across all tenants.
	CountAll() (int, error)
}
