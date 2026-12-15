package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.HealthSignal;
import com.freshstartaegis.core.domain.SignalStatus;
import java.util.Map;

/** Health-gate evaluator (ADR-0002 section 4): inspecting only when every signal is OK. */
public final class HealthEvaluator {

  public boolean evaluate(Map<HealthSignal, SignalStatus> signals) {
    if (signals == null) {
      return false;
    }
    for (HealthSignal signal : HealthSignal.values()) {
      if (signals.get(signal) != SignalStatus.OK) {
        return false;
      }
    }
    return true;
  }
}
