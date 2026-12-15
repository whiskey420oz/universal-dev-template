package com.freshstartaegis.core.domain;

/**
 * Outcome of a successful media verification (RL06 S0; RL05 section 4).
 *
 * <p>{@code accepted} is always {@code true} if a result is returned at all: rejections throw
 * {@link QuarantineException} rather than returning a result with {@code accepted=false}, mirroring
 * the quarantine style of the normalizer so a caller cannot accidentally ignore a rejected manifest
 * and activate it. Callers must not activate media when an exception is thrown.
 */
public record MediaVerificationResult(String artifactId, String version, boolean accepted) {}
