package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.IngestionStats;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.QuarantineException;
import com.freshstartaegis.core.domain.VendorEvent;
import com.freshstartaegis.core.infrastructure.adapters.SuricataEveParser;
import com.freshstartaegis.core.infrastructure.adapters.WazuhAlertParser;
import com.freshstartaegis.core.infrastructure.adapters.ZeekLogParser;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryEventRepository;
import java.io.BufferedReader;
import java.io.IOException;
import java.io.UncheckedIOException;
import java.util.ArrayList;
import java.util.List;
import java.util.function.Function;

/**
 * Ingests vendor log lines end to end: parse, normalize, and store, counting the outcome of every
 * line.
 *
 * <p>For each line (iterated with its 0-based index) the pipeline parses it with the parser for the
 * source, normalizes the result, and saves the normalized event. Duplicate detection compares
 * {@link InMemoryEventRepository#count()} immediately before and after the save: if the count is
 * unchanged, the repository already held an event for the same dedupe key, so the line is counted
 * as a duplicate; otherwise it is counted as stored.
 *
 * <p>A {@link QuarantineException} from parsing or normalization never crashes the pipeline: the
 * line is counted as quarantined, its index is recorded in {@link
 * IngestionStats#quarantinedLineIndexes()}, and ingestion continues with the next line. Null and
 * blank line elements are likewise counted as quarantined without reaching a parser (the parsers
 * also quarantine a null line themselves, but the pipeline guards first so no {@code
 * NullPointerException} can escape for a null element). The resulting counts always satisfy {@code
 * stored + duplicates + quarantined == totalLines}.
 *
 * <p>The tenant for every stored event is the server-derived tenant bound to the parser at
 * construction; it never comes from the vendor payload.
 */
public final class IngestionPipelineService {

  private final SuricataEveParser suricataParser;
  private final ZeekLogParser zeekParser;
  private final WazuhAlertParser wazuhParser;
  private final NormalizationService normalization;
  private final InMemoryEventRepository repository;

  public IngestionPipelineService(
      SuricataEveParser suricataParser,
      ZeekLogParser zeekParser,
      WazuhAlertParser wazuhParser,
      NormalizationService normalization,
      InMemoryEventRepository repository) {
    if (suricataParser == null) {
      throw new IllegalArgumentException("suricataParser must not be null");
    }
    if (zeekParser == null) {
      throw new IllegalArgumentException("zeekParser must not be null");
    }
    if (wazuhParser == null) {
      throw new IllegalArgumentException("wazuhParser must not be null");
    }
    if (normalization == null) {
      throw new IllegalArgumentException("normalization must not be null");
    }
    if (repository == null) {
      throw new IllegalArgumentException("repository must not be null");
    }
    this.suricataParser = suricataParser;
    this.zeekParser = zeekParser;
    this.wazuhParser = wazuhParser;
    this.normalization = normalization;
    this.repository = repository;
  }

  /** Ingests Suricata EVE lines; see the class documentation for counting and quarantine rules. */
  public IngestionStats ingestSuricata(List<String> lines) {
    return ingest("suricata", lines, suricataParser::parse);
  }

  /**
   * Ingests Zeek conn-style lines; see the class documentation for counting and quarantine rules.
   */
  public IngestionStats ingestZeek(List<String> lines) {
    return ingest("zeek", lines, zeekParser::parse);
  }

  /** Ingests Wazuh alert lines; see the class documentation for counting and quarantine rules. */
  public IngestionStats ingestWazuh(List<String> lines) {
    return ingest("wazuh", lines, wazuhParser::parse);
  }

  /** Reads all lines from {@code reader} and ingests them as Suricata EVE lines. */
  public IngestionStats ingestSuricata(BufferedReader reader) {
    return ingestSuricata(readLines(reader));
  }

  /** Reads all lines from {@code reader} and ingests them as Zeek conn-style lines. */
  public IngestionStats ingestZeek(BufferedReader reader) {
    return ingestZeek(readLines(reader));
  }

  /** Reads all lines from {@code reader} and ingests them as Wazuh alert lines. */
  public IngestionStats ingestWazuh(BufferedReader reader) {
    return ingestWazuh(readLines(reader));
  }

  private IngestionStats ingest(
      String sourceType, List<String> lines, Function<String, VendorEvent> parser) {
    if (lines == null) {
      throw new IllegalArgumentException("lines must not be null");
    }
    int stored = 0;
    int duplicates = 0;
    int quarantined = 0;
    List<Integer> quarantinedLineIndexes = new ArrayList<>();
    for (int i = 0; i < lines.size(); i++) {
      String line = lines.get(i);
      if (line == null || line.isBlank()) {
        quarantined++;
        quarantinedLineIndexes.add(i);
        continue;
      }
      try {
        VendorEvent vendorEvent = parser.apply(line);
        NormalizedEvent normalizedEvent = normalization.normalize(vendorEvent);
        int countBefore = repository.count();
        repository.save(normalizedEvent);
        if (repository.count() == countBefore) {
          duplicates++;
        } else {
          stored++;
        }
      } catch (QuarantineException e) {
        quarantined++;
        quarantinedLineIndexes.add(i);
      }
    }
    return new IngestionStats(
        sourceType, lines.size(), stored, duplicates, quarantined, quarantinedLineIndexes);
  }

  private static List<String> readLines(BufferedReader reader) {
    if (reader == null) {
      throw new IllegalArgumentException("reader must not be null");
    }
    try {
      return reader.lines().toList();
    } catch (UncheckedIOException e) {
      // BufferedReader.lines() already surfaces an IOException as UncheckedIOException;
      // unwrap it so the cause is the underlying IOException, not a nested wrapper.
      if (e.getCause() instanceof IOException ioException) {
        throw new UncheckedIOException(ioException);
      }
      throw e;
    }
  }
}
