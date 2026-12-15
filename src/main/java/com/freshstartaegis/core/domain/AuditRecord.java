package com.freshstartaegis.core.domain;

import java.time.Instant;

/**
 * One audited lifecycle action (RL04 section 4, RL05 section 1).
 *
 * <p>Immutable. {@code detail} is nullable; exception approvals carry the recorded justification
 * there. {@code at} is supplied by the caller, never read from a clock here.
 */
public record AuditRecord(
    String actor, String action, String targetId, Instant at, String detail) {}
