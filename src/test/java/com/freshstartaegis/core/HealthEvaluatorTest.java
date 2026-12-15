package com.freshstartaegis.core;

import com.freshstartaegis.core.application.HealthEvaluator;
import com.freshstartaegis.core.domain.HealthSignal;
import com.freshstartaegis.core.domain.SignalStatus;
import java.util.EnumMap;
import java.util.List;
import java.util.Map;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

class HealthEvaluatorTest {

  private final HealthEvaluator evaluator = new HealthEvaluator();

  @Test
  void allOkSignalsAllowInspecting() {
    Assertions.assertTrue(evaluator.evaluate(allOkSignals()));
  }

  @Test
  void anySingleNonOkSignalBlocksInspecting() {
    for (HealthSignal signal : HealthSignal.values()) {
      for (SignalStatus status :
          List.of(SignalStatus.DEGRADED, SignalStatus.CRITICAL, SignalStatus.UNKNOWN)) {
        Map<HealthSignal, SignalStatus> signals = allOkSignals();
        signals.put(signal, status);
        Assertions.assertFalse(
            evaluator.evaluate(signals), signal + "=" + status + " must never be green");
      }
    }
  }

  private static Map<HealthSignal, SignalStatus> allOkSignals() {
    Map<HealthSignal, SignalStatus> signals = new EnumMap<>(HealthSignal.class);
    for (HealthSignal signal : HealthSignal.values()) {
      signals.put(signal, SignalStatus.OK);
    }
    return signals;
  }
}
