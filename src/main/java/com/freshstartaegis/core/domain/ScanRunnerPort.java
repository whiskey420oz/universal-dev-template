package com.freshstartaegis.core.domain;

/**
 * Async exposure-scan runner port (RL04 section 1: Amass/Nuclei/Naabu async exposure-scan job port;
 * future event sources only here, out of real-time pipeline scope).
 *
 * <p>Implementations run one scan of the given {@link ScanKind} against {@code target} and return a
 * short result summary. A failed scan is signalled by throwing a {@link RuntimeException}; the
 * caller ({@code ExposureScanService}) records that as a {@code FAILED} job rather than propagating
 * it. Until a live runner is selected, implementations are stubs behind this port.
 */
public interface ScanRunnerPort {

  /**
   * Runs one exposure scan.
   *
   * @return a short result summary for the completed scan
   * @throws RuntimeException if the scan fails
   */
  String run(ScanKind kind, String target);
}
