package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.CorrelationGroup;
import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.PromotionResult;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

/**
 * Deterministic promotion of a correlated group to a disposition (RL04 section 3, promotion
 * paragraphs).
 *
 * <p>Rules, in order:
 *
 * <ul>
 *   <li>{@code CORROBORATED_PREVENTED}: at least two distinct non-null {@code sourceType} values
 *       and any event {@code PREVENTED} -&gt; {@code INCIDENT}.
 *   <li>{@code CORROBORATED_INDICATOR_DETECTION}: at least two distinct non-null {@code sourceType}
 *       values and any {@code DETECTED} event with a non-blank {@code indicatorRef} -&gt; {@code
 *       INCIDENT}.
 *   <li>Otherwise the highest-precedence event disposition ({@code INCIDENT > PREVENTED > DETECTED
 *       > UNRESOLVED > ALLOWED}) with reason {@code HIGHEST_SOURCE_DISPOSITION}.
 * </ul>
 *
 * <p>An empty group (no events) yields {@code UNRESOLVED} with reason {@code EMPTY_GROUP}. Null
 * events and null dispositions within a group are ignored; a group whose events all have null
 * dispositions falls back to {@code UNRESOLVED} with {@code HIGHEST_SOURCE_DISPOSITION}.
 *
 * @throws IllegalArgumentException if {@code group} is null
 */
public final class PromotionService {

  public PromotionResult promote(CorrelationGroup group) {
    if (group == null) {
      throw new IllegalArgumentException("group must not be null");
    }
    List<NormalizedEvent> events = group.events();
    if (events == null || events.isEmpty()) {
      return new PromotionResult(group.key(), Disposition.UNRESOLVED, List.of("EMPTY_GROUP"));
    }
    Set<String> distinctSources = new HashSet<>();
    boolean anyPrevented = false;
    boolean anyDetectedWithIndicator = false;
    Disposition highest = null;
    boolean anyEvent = false;
    for (NormalizedEvent event : events) {
      if (event == null) {
        continue;
      }
      anyEvent = true;
      if (event.sourceType() != null) {
        distinctSources.add(event.sourceType());
      }
      if (event.disposition() == Disposition.PREVENTED) {
        anyPrevented = true;
      }
      if (event.disposition() == Disposition.DETECTED
          && event.indicatorRef() != null
          && !event.indicatorRef().isBlank()) {
        anyDetectedWithIndicator = true;
      }
      if (event.disposition() != null
          && (highest == null || precedence(event.disposition()) > precedence(highest))) {
        highest = event.disposition();
      }
    }
    if (!anyEvent) {
      return new PromotionResult(group.key(), Disposition.UNRESOLVED, List.of("EMPTY_GROUP"));
    }
    if (distinctSources.size() >= 2 && anyPrevented) {
      return new PromotionResult(
          group.key(), Disposition.INCIDENT, List.of("CORROBORATED_PREVENTED"));
    }
    if (distinctSources.size() >= 2 && anyDetectedWithIndicator) {
      return new PromotionResult(
          group.key(), Disposition.INCIDENT, List.of("CORROBORATED_INDICATOR_DETECTION"));
    }
    Disposition disposition = highest == null ? Disposition.UNRESOLVED : highest;
    return new PromotionResult(group.key(), disposition, List.of("HIGHEST_SOURCE_DISPOSITION"));
  }

  private static int precedence(Disposition disposition) {
    return switch (disposition) {
      case INCIDENT -> 4;
      case PREVENTED -> 3;
      case DETECTED -> 2;
      case UNRESOLVED -> 1;
      case ALLOWED -> 0;
    };
  }
}
