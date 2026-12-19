package application

import (
	"fmt"
	"time"

	"aegis-core/internal/domain"
)

const scanManageAction = "scan.manage"

// ExposureScanService is the async exposure-scan job lifecycle use case (RL04
// section 1: Amass/Nuclei/Naabu async exposure-scan job port; out of
// real-time pipeline scope, future event sources only here).
//
// Path enforced here: QUEUED -> RUNNING -> COMPLETED|FAILED, with CANCELLED
// reachable from QUEUED only. COMPLETED, FAILED and CANCELLED are terminal.
// Submission is idempotent on the caller-supplied idempotency key: resubmitting
// the same key with the same kind, target and tenant returns the existing job
// unchanged (audited SUBMIT_DEDUPED); the same key with a different kind,
// target or tenant is rejected with ValidationError("idempotency key conflict")
// and stores nothing new. New jobs get deterministic ids "scan-1", "scan-2",
// ... in submission order; only a newly created job consumes a sequence
// number. Every successful transition is audited with the caller-supplied
// actor and instant; no transition reads a clock.
//
// Authorization gate (S5, deny-by-default): Submit, Poll and Cancel first
// require a non-blank actor (ValidationError, no audit record) and
// identityPort.Authorize(actor, "scan.manage"). A denied actor is audited as
// AUTH_DENIED (detail is the attempted action: SUBMIT, POLL or CANCEL) and
// rejected with StateError("unauthorized"); nothing is mutated and no
// sequence number is consumed. The gate runs before field, idempotency and
// unknown-id checks. For Submit there is no job id before creation, so the
// AUTH_DENIED target is the caller-supplied idempotency key, or "scan" if that
// key is blank. Poll is gated like a mutation because in this stub polling is
// what executes the scan; the passive lookups Get, Jobs and AuditTrail are not
// gated.
//
// Execution is synchronous in this stub: polling a QUEUED job transitions it
// to RUNNING (audited RUNNING) and immediately invokes the ScanRunnerPort on
// the same call. Success stores COMPLETED with the runner's result summary
// (audited COMPLETED with the result as detail); a runner error stores FAILED
// with an empty result summary (audited FAILED with the error message as
// detail; the error is not propagated). The RUNNING state therefore never
// persists externally: it is observable only in the audit trail, never as the
// stored state after Poll returns, and a real async runner would replace this
// later. Polling an already COMPLETED/FAILED/CANCELLED job returns it unchanged
// and writes no audit record. Unknown job ids return a ValidationError from
// Poll, Cancel and Get; cancelling a non-QUEUED job returns a StateError.
//
// Tenant (ADR-0009 section 4): Submit takes the server-derived tenantID after
// target and before idempotencyKey; a blank tenant fails after the gate. The
// submitted ScanJob carries the tenant and every audit record carries the job's
// tenant; an AUTH_DENIED SUBMIT audit carries the attempted tenant, and denied
// POLL/CANCEL audits carry the existing job's tenant when known, else empty.
type ExposureScanService struct {
	identityPort   domain.IdentityPort
	scanRunnerPort domain.ScanRunnerPort
	scanJobStore   domain.ScanJobStore
	auditStore     domain.AuditStore
	nextSequence   int
}

// NewExposureScanService validates dependencies, seeds the id sequence from
// the store, and builds the scan service.
func NewExposureScanService(
	identityPort domain.IdentityPort,
	scanRunnerPort domain.ScanRunnerPort,
	scanJobStore domain.ScanJobStore,
	auditStore domain.AuditStore,
) (*ExposureScanService, error) {
	if identityPort == nil {
		return nil, domain.NewValidationError("identityPort must not be null")
	}
	if scanRunnerPort == nil {
		return nil, domain.NewValidationError("scanRunnerPort must not be null")
	}
	if scanJobStore == nil {
		return nil, domain.NewValidationError("scanJobStore must not be null")
	}
	if auditStore == nil {
		return nil, domain.NewValidationError("auditStore must not be null")
	}
	count, err := scanJobStore.CountAll()
	if err != nil {
		return nil, fmt.Errorf("seed scan sequence: %w", err)
	}
	return &ExposureScanService{
		identityPort:   identityPort,
		scanRunnerPort: scanRunnerPort,
		scanJobStore:   scanJobStore,
		auditStore:     auditStore,
		nextSequence:   count,
	}, nil
}

// Submit submits a scan job, idempotent on idempotencyKey (same kind, target
// and tenant returns the existing job and audits SUBMIT_DEDUPED).
func (s *ExposureScanService) Submit(
	kind domain.ScanKind,
	target, tenantID, idempotencyKey, actor string,
	at time.Time,
) (domain.ScanJob, error) {
	targetForAudit := idempotencyKey
	if targetForAudit == "" {
		targetForAudit = "scan"
	}
	if err := s.requireAuthorized(actor, "SUBMIT", targetForAudit, at, blankToNull(tenantID)); err != nil {
		return domain.ScanJob{}, err
	}
	if kind == "" {
		return domain.ScanJob{}, domain.NewValidationError("kind must not be null")
	}
	if err := requireNonBlank(target, "target"); err != nil {
		return domain.ScanJob{}, err
	}
	if err := requireNonBlank(tenantID, "tenantId"); err != nil {
		return domain.ScanJob{}, err
	}
	if err := requireNonBlank(idempotencyKey, "idempotencyKey"); err != nil {
		return domain.ScanJob{}, err
	}
	existing, found, err := s.scanJobStore.FindByIdempotencyKey(idempotencyKey)
	if err != nil {
		return domain.ScanJob{}, err
	}
	if found {
		if existing.Kind == kind &&
			existing.Target == target &&
			existing.TenantID != "" &&
			existing.TenantID == tenantID {
			if err := s.addAudit(actor, "SUBMIT_DEDUPED", existing.JobID, at, "", existing.TenantID); err != nil {
				return domain.ScanJob{}, err
			}
			return existing, nil
		}
		return domain.ScanJob{}, domain.NewValidationError("idempotency key conflict")
	}
	s.nextSequence++
	jobID := fmt.Sprintf("scan-%d", s.nextSequence)
	created := domain.ScanJob{
		JobID:          jobID,
		Kind:           kind,
		Target:         target,
		State:          domain.ScanJobStateQueued,
		SubmittedAt:    at,
		SubmittedBy:    actor,
		IdempotencyKey: idempotencyKey,
		TenantID:       tenantID,
	}
	stored, err := s.scanJobStore.Save(created)
	if err != nil {
		return domain.ScanJob{}, err
	}
	if err := s.addAudit(actor, "SUBMIT", jobID, at, "", tenantID); err != nil {
		return domain.ScanJob{}, err
	}
	return stored, nil
}

// Poll executes a QUEUED job synchronously via the runner, or returns a
// terminal job unchanged without writing an audit record.
func (s *ExposureScanService) Poll(jobID, actor string, at time.Time) (domain.ScanJob, error) {
	if err := s.requireAuthorized(actor, "POLL", jobID, at, s.tenantOfJob(jobID)); err != nil {
		return domain.ScanJob{}, err
	}
	current, err := s.requireJob(jobID)
	if err != nil {
		return domain.ScanJob{}, err
	}
	if current.State != domain.ScanJobStateQueued {
		return current, nil
	}
	running := current.WithState(domain.ScanJobStateRunning)
	if _, err := s.scanJobStore.Save(running); err != nil {
		return domain.ScanJob{}, err
	}
	if err := s.addAudit(actor, "RUNNING", jobID, at, "", current.TenantID); err != nil {
		return domain.ScanJob{}, err
	}
	result, runErr := s.scanRunnerPort.Run(current.Kind, current.Target)
	if runErr != nil {
		failed := running.WithStateAndResult(domain.ScanJobStateFailed, "")
		if _, err := s.scanJobStore.Save(failed); err != nil {
			return domain.ScanJob{}, err
		}
		if err := s.addAudit(actor, "FAILED", jobID, at, runErr.Error(), current.TenantID); err != nil {
			return domain.ScanJob{}, err
		}
		return failed, nil
	}
	completed := running.WithStateAndResult(domain.ScanJobStateCompleted, result)
	if _, err := s.scanJobStore.Save(completed); err != nil {
		return domain.ScanJob{}, err
	}
	if err := s.addAudit(actor, "COMPLETED", jobID, at, result, current.TenantID); err != nil {
		return domain.ScanJob{}, err
	}
	return completed, nil
}

// Cancel cancels a QUEUED job; any other state returns a StateError.
func (s *ExposureScanService) Cancel(jobID, actor string, at time.Time) (domain.ScanJob, error) {
	if err := s.requireAuthorized(actor, "CANCEL", jobID, at, s.tenantOfJob(jobID)); err != nil {
		return domain.ScanJob{}, err
	}
	current, err := s.requireJob(jobID)
	if err != nil {
		return domain.ScanJob{}, err
	}
	if current.State != domain.ScanJobStateQueued {
		return domain.ScanJob{}, domain.NewStateError("job must be QUEUED to cancel: %s", jobID)
	}
	cancelled := current.WithState(domain.ScanJobStateCancelled)
	if _, err := s.scanJobStore.Save(cancelled); err != nil {
		return domain.ScanJob{}, err
	}
	if err := s.addAudit(actor, "CANCEL", jobID, at, "", current.TenantID); err != nil {
		return domain.ScanJob{}, err
	}
	return cancelled, nil
}

// Get returns the job for jobID; unknown ids return a ValidationError.
func (s *ExposureScanService) Get(jobID string) (domain.ScanJob, error) {
	return s.requireJob(jobID)
}

// Jobs returns a copy of all scan jobs, in submission order.
func (s *ExposureScanService) Jobs() ([]domain.ScanJob, error) {
	return s.scanJobStore.FindAll()
}

// AuditTrail returns the audit store's records in append order.
func (s *ExposureScanService) AuditTrail() ([]domain.AuditRecord, error) {
	return s.auditStore.FindAll()
}

func (s *ExposureScanService) requireAuthorized(
	actor, action, targetIDForAudit string,
	at time.Time,
	tenantIDForAudit string,
) error {
	if err := requireNonBlank(actor, "actor"); err != nil {
		return err
	}
	if !s.identityPort.Authorize(actor, scanManageAction) {
		if err := s.addAudit(actor, "AUTH_DENIED", targetIDForAudit, at, action, tenantIDForAudit); err != nil {
			return err
		}
		return domain.NewStateError("unauthorized")
	}
	return nil
}

func (s *ExposureScanService) requireJob(jobID string) (domain.ScanJob, error) {
	if err := requireNonBlank(jobID, "jobId"); err != nil {
		return domain.ScanJob{}, err
	}
	job, found, err := s.scanJobStore.FindByJobID(jobID)
	if err != nil {
		return domain.ScanJob{}, err
	}
	if !found {
		return domain.ScanJob{}, domain.NewValidationError("unknown jobId: %s", jobID)
	}
	return job, nil
}

func (s *ExposureScanService) addAudit(
	actor, action, targetID string,
	at time.Time,
	detail, tenantID string,
) error {
	return s.auditStore.Append(domain.AuditRecord{
		Actor:    actor,
		Action:   action,
		TargetID: targetID,
		At:       at,
		Detail:   detail,
		TenantID: tenantID,
	})
}

// tenantOfJob returns the stored job's tenant, or "" when unknown (for denied
// audits).
func (s *ExposureScanService) tenantOfJob(jobID string) string {
	if jobID == "" {
		return ""
	}
	job, found, err := s.scanJobStore.FindByJobID(jobID)
	if err != nil || !found {
		return ""
	}
	return blankToNull(job.TenantID)
}
