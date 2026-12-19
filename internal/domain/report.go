package domain

import "time"

// ReportKind is the kind of tenant report (RL08 section 4).
type ReportKind string

const (
	ReportKindPosture         ReportKind = "POSTURE"
	ReportKindIncidentSummary ReportKind = "INCIDENT_SUMMARY"
)

// TenantReport is one generated tenant report (RL08 section 4).
//
// Content is deterministic and contains no report id or generation timestamp,
// so regenerating over unchanged data yields identical content; SHA256Hex is
// the SHA-256 hex of Content in UTF-8. GeneratedAt is supplied by the caller.
type TenantReport struct {
	ReportID      string
	TenantID      string
	Kind          ReportKind
	GeneratedAt   time.Time
	GeneratedBy   string
	EventCount    int
	IncidentCount int
	SHA256Hex     string
	Content       string
}
