// Package persistence holds SQLite store implementations behind domain ports
// (events + the eight transactional record stores, ADR-0010/0011).
//
// M0 scaffold: populated from M1 (events) and M3 (remaining stores); the
// ADR-0011 §7 gaps are fixed in Go rather than reproduced (ADR-0012).
package persistence
