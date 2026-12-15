package com.freshstartaegis.core.domain;

/**
 * Counted outcomes of one {@code OutboxService.flushTenant} call (RL04 section 6 overload
 * semantics: every attempted event ends in exactly one counted outcome, never silently lost).
 *
 * <p>{@code attempted} is the number of {@code QUEUED} records of the flushed tenant that were
 * tried in this call; each is counted exactly once as either {@code sent} (transport acked, now
 * {@code SENT}), {@code failed} (transport raised, still {@code QUEUED} for retry) or {@code
 * deadLettered} (transport raised on the final allowed attempt, now {@code DEAD}). Hence {@code
 * attempted == sent + failed + deadLettered} for every flush.
 *
 * @param attempted records tried in this flush
 * @param sent records acknowledged and marked {@code SENT} in this flush
 * @param failed records whose attempt failed in this flush and remain {@code QUEUED}
 * @param deadLettered records moved to {@code DEAD} in this flush
 */
public record FlushStats(int attempted, int sent, int failed, int deadLettered) {}
