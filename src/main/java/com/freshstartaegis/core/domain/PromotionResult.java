package com.freshstartaegis.core.domain;

import java.util.List;

/**
 * Outcome of promoting a {@link CorrelationGroup} (RL04 section 3, promotion paragraphs).
 *
 * <p>{@code groupKey} is the group's {@link CorrelationGroup#key()}, {@code disposition} the
 * promoted (or highest-source) disposition, and {@code reasons} the fired rule names (for example
 * {@code CORROBORATED_PREVENTED}). {@code reasons} is defensively copied and unmodifiable; a null
 * list is treated as empty.
 */
public record PromotionResult(String groupKey, Disposition disposition, List<String> reasons) {

  public PromotionResult {
    reasons = reasons == null ? List.of() : List.copyOf(reasons);
  }
}
