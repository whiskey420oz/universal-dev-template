package com.freshstartaegis.core.domain;

/** Installation workflow states covering RL06 S0-S11 plus go-live and failure outcomes. */
public enum WorkflowState {
  MEDIA_VERIFICATION,
  INSTALLED_UNCONFIGURED,
  BOOT_INERT,
  IDENTITY_STUB,
  PLACEMENT_CONFIGURED,
  CONFIG_VALIDATED,
  ORCHESTRATED,
  POLICY_VERIFIED,
  HEALTH_GATED,
  DISCOVERY_ACTIVE,
  GO_LIVE_INSPECTING,
  GO_LIVE_DEGRADED_UNINSPECTED,
  NOT_GO_LIVE,
  FAILED,
  REJECTED
}
