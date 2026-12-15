package com.freshstartaegis.core.infrastructure.stubs;

import com.freshstartaegis.core.domain.ScanKind;
import com.freshstartaegis.core.domain.ScanRunnerPort;

/**
 * Scripted fake scan runner stub (RL04 section 1 async exposure-scan job port).
 *
 * <p>A target containing {@code "fail"} fails with a simulated {@link RuntimeException}; any other
 * target succeeds, returning {@code "<kind>:ok:<target>"} with the kind name lowercased.
 */
public final class FakeScanRunner implements ScanRunnerPort {

  @Override
  public String run(ScanKind kind, String target) {
    if (target != null && target.contains("fail")) {
      throw new RuntimeException("simulated scan failure");
    }
    return kind.name().toLowerCase() + ":ok:" + target;
  }
}
