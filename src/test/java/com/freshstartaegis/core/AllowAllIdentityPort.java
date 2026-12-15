package com.freshstartaegis.core;

import com.freshstartaegis.core.domain.IdentityPort;

/**
 * Shared test fake identity port that authenticates and authorizes every subject.
 *
 * <p>Test-only counterpart to the deny-by-default {@code StubIdentityPort}: production stub
 * semantics stay deny-by-default (S2/S5); this fake exists so happy-path lifecycle tests do not
 * each re-declare an allow-all inner class. It is deliberately unconditional — a test that needs a
 * denied actor should use {@code StubIdentityPort} (denies everyone) or a purpose-built fake, not
 * this one.
 */
public final class AllowAllIdentityPort implements IdentityPort {

  /** Always authenticates. */
  @Override
  public boolean authenticate(String subjectRef) {
    return true;
  }

  /** Always authorizes. */
  @Override
  public boolean authorize(String subjectRef, String action) {
    return true;
  }
}
