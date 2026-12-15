package com.freshstartaegis.core.infrastructure.stubs;

import java.util.List;
import java.util.Objects;

/** Scripted threat-intel stub port; the cached view is never treated as truth (RL04 section 4). */
public final class FakeThreatIntelPort {

  private final List<String> indicatorIds;
  private final String stalenessFlag;

  public FakeThreatIntelPort(List<String> indicatorIds, String stalenessFlag) {
    this.indicatorIds =
        List.copyOf(Objects.requireNonNull(indicatorIds, "indicatorIds must not be null"));
    this.stalenessFlag = Objects.requireNonNull(stalenessFlag, "stalenessFlag must not be null");
  }

  public List<String> fetchIndicatorIds() {
    return indicatorIds;
  }

  public String stalenessFlag() {
    return stalenessFlag;
  }
}
