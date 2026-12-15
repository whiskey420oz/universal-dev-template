package com.freshstartaegis.core.domain;

/**
 * Identity port (RL04 section 5; RL05 section 1).
 *
 * <p>The subject reference is an opaque operator or machine identity name, never a secret value.
 * Identity classes stay distinct (RL05): an operator is a human on the management plane, a machine
 * is an agent/sensor/feed identity, and a traffic subject is never authenticated. Server-side
 * authorization is checked on every operation; client-supplied role flags are never an input here
 * (S5). Until RL05 decides the live mechanism, implementations are stubs behind this port.
 */
public interface IdentityPort {

  /** Returns whether {@code subjectRef} is authenticated. */
  boolean authenticate(String subjectRef);

  /** Returns whether {@code subjectRef} may perform {@code action}. Deny by default (S2/S5). */
  boolean authorize(String subjectRef, String action);
}
