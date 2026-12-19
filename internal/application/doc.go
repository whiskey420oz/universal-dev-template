// Package application holds Aegis Core use-case services (ingestion,
// normalization, correlation, promotion, policy lifecycle, threat intel,
// incidents, reports, tenancy, enrolment, scans, verification, redaction).
// Dependencies point inward: this package may import domain, never
// infrastructure (RULES A1-A3, ADR-0012).
//
// M0 scaffold: populated slice by slice from M1-M2 (migration plan).
package application
