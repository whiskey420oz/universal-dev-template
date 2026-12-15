package com.freshstartaegis.core.domain;

import java.util.List;

/**
 * Outcome counts for one ingestion run over a list of vendor log lines.
 *
 * <p>Invariant: {@code stored + duplicates + quarantined == totalLines}. Every input line is
 * accounted for exactly once: it is either stored as a new event, counted as a duplicate of an
 * already-stored event, or quarantined. {@code quarantinedLineIndexes} holds the 0-based indexes of
 * the quarantined lines, in input order, and {@code quarantined} is its size for a run produced by
 * the ingestion pipeline.
 *
 * <p>{@code quarantinedLineIndexes} is defensively copied and unmodifiable; a null list is treated
 * as empty.
 */
public record IngestionStats(
    String sourceType,
    int totalLines,
    int stored,
    int duplicates,
    int quarantined,
    List<Integer> quarantinedLineIndexes) {

  public IngestionStats {
    quarantinedLineIndexes =
        quarantinedLineIndexes == null ? List.of() : List.copyOf(quarantinedLineIndexes);
  }
}
