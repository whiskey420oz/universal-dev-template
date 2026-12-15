package com.freshstartaegis.core.infrastructure.stubs;

/** Deny-by-default stub identity port until RL05 decides the live mechanism. */
public final class StubIdentityPort {

  /** Always denies. credentialRef is an opaque reference name, never a secret value. */
  public boolean authenticate(String principal, String credentialRef) {
    return false;
  }

  /** Always denies. Client-supplied role flags are never trusted here. */
  public boolean authorize(String principal, String action) {
    return false;
  }
}
