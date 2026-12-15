package com.freshstartaegis.core.infrastructure.stubs;

import com.freshstartaegis.core.domain.IdentityPort;

/** Deny-by-default stub identity port until RL05 decides the live mechanism. */
public final class StubIdentityPort implements IdentityPort {

  /** Always denies. */
  @Override
  public boolean authenticate(String subjectRef) {
    return false;
  }

  /**
   * Always denies. Retained for compatibility with existing callers: {@code credentialRef} is an
   * opaque reference name, never a secret value.
   */
  public boolean authenticate(String principal, String credentialRef) {
    return false;
  }

  /** Always denies. Client-supplied role flags are never trusted here. */
  @Override
  public boolean authorize(String subjectRef, String action) {
    return false;
  }
}
