package com.freshstartaegis.core.domain;

import java.time.Instant;

/**
 * One appliance-to-tenant binding (managed SOC / RL08 section 2).
 *
 * <p>Immutable. {@code boundAt} is supplied by the caller, never read from a clock here.
 *
 * <p>{@code credentialRef} is a vault reference <em>name</em> for the appliance's unique
 * credential, never a secret value: no secret material is stored in this record, in source, or in
 * VCS (S1).
 */
public record ApplianceBinding(
    String tenantId, String applianceId, String credentialRef, Instant boundAt) {}
