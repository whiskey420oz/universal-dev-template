package com.freshstartaegis.core.domain;

import java.time.Instant;

/**
 * One generated tenant report (RL08 section 4: server-side, tenant-scoped, derived only from
 * collected events and incidents; export is audited with actor/scope/counts/hash).
 *
 * <p>Immutable. {@code content} is deterministic and contains no report id or generation timestamp,
 * so regenerating over unchanged data yields identical content; {@code sha256Hex} is the SHA-256
 * hex of {@code content} in UTF-8. {@code generatedAt} is supplied by the caller, never read from a
 * clock here.
 */
public record TenantReport(
    String reportId,
    String tenantId,
    ReportKind kind,
    Instant generatedAt,
    String generatedBy,
    int eventCount,
    int incidentCount,
    String sha256Hex,
    String content) {}
