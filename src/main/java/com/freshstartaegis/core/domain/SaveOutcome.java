package com.freshstartaegis.core.domain;

import java.util.Objects;

/**
 * Outcome of an {@link EventRepository#save} attempt.
 *
 * <p>{@code event} is the event held by the repository after the call: the newly stored event when
 * {@code stored} is true, or the previously stored event for the same dedupe key when {@code
 * stored} is false (first-wins). The previously stored event is equal by value to the event
 * originally saved under that key, but identity is not guaranteed.
 */
public record SaveOutcome(NormalizedEvent event, boolean stored) {

  public SaveOutcome {
    Objects.requireNonNull(event, "event must not be null");
  }
}
