package com.freshstartaegis.core.domain;

/**
 * Signals that an input event is malformed and must be quarantined (RL04 section 2).
 *
 * <p>Chosen over a result type so normalizer callers cannot accidentally ignore a rejected event:
 * the exception propagates until a caller explicitly handles it by recording the event in
 * quarantine (counted outcome, never crash or silent drop). A quarantined event produces no partial
 * {@link NormalizedEvent}.
 */
public class QuarantineException extends RuntimeException {

  public QuarantineException(String message) {
    super(message);
  }

  public QuarantineException(String message, Throwable cause) {
    super(message, cause);
  }
}
