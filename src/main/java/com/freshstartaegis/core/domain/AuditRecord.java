package com.freshstartaegis.core.domain;

import java.time.Instant;

/**
 * One audited lifecycle action (RL04 section 4, RL05 section 1).
 *
 * <p>Immutable. {@code detail} is nullable; exception approvals carry the recorded justification
 * there. {@code at} is supplied by the caller, never read from a clock here.
 *
 * <p>{@code tenantId} (ADR-0009 section 4 reservation) is the last component, copied from the
 * audited object's tenant where known (see the lifecycle services) and {@code null} when the target
 * object's tenant is not known (e.g. an {@code AUTH_DENIED} attempt against an unknown id).
 */
public record AuditRecord(
    String actor, String action, String targetId, Instant at, String detail, String tenantId) {}
