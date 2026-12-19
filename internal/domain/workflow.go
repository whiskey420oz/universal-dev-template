package domain

// WorkflowState covers the RL06 S0-S11 installation workflow plus go-live and
// failure outcomes. The zero value represents a null/absent state.
type WorkflowState string

const (
	WorkflowStateMediaVerification         WorkflowState = "MEDIA_VERIFICATION"
	WorkflowStateInstalledUnconfigured     WorkflowState = "INSTALLED_UNCONFIGURED"
	WorkflowStateBootInert                 WorkflowState = "BOOT_INERT"
	WorkflowStateIdentityStub              WorkflowState = "IDENTITY_STUB"
	WorkflowStatePlacementConfigured       WorkflowState = "PLACEMENT_CONFIGURED"
	WorkflowStateConfigValidated           WorkflowState = "CONFIG_VALIDATED"
	WorkflowStateOrchestrated              WorkflowState = "ORCHESTRATED"
	WorkflowStatePolicyVerified            WorkflowState = "POLICY_VERIFIED"
	WorkflowStateHealthGated               WorkflowState = "HEALTH_GATED"
	WorkflowStateDiscoveryActive           WorkflowState = "DISCOVERY_ACTIVE"
	WorkflowStateGoLiveInspecting          WorkflowState = "GO_LIVE_INSPECTING"
	WorkflowStateGoLiveDegradedUninspected WorkflowState = "GO_LIVE_DEGRADED_UNINSPECTED"
	WorkflowStateNotGoLive                 WorkflowState = "NOT_GO_LIVE"
	WorkflowStateFailed                    WorkflowState = "FAILED"
	WorkflowStateRejected                  WorkflowState = "REJECTED"
)
