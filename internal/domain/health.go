package domain

// HealthSignal is the health signal vocabulary reporting actual state
// (ADR-0002 section 4).
type HealthSignal string

const (
	HealthSignalLink         HealthSignal = "LINK"
	HealthSignalForwarding   HealthSignal = "FORWARDING"
	HealthSignalInspection   HealthSignal = "INSPECTION"
	HealthSignalRules        HealthSignal = "RULES"
	HealthSignalPipeline     HealthSignal = "PIPELINE"
	HealthSignalBypassActual HealthSignal = "BYPASS_ACTUAL"
	HealthSignalWatchdog     HealthSignal = "WATCHDOG"
)

// AllHealthSignals lists the complete health signal vocabulary in Java enum
// declaration order.
func AllHealthSignals() []HealthSignal {
	return []HealthSignal{
		HealthSignalLink,
		HealthSignalForwarding,
		HealthSignalInspection,
		HealthSignalRules,
		HealthSignalPipeline,
		HealthSignalBypassActual,
		HealthSignalWatchdog,
	}
}

// SignalStatus is the per-signal health status; only OK counts toward go-live
// inspecting.
type SignalStatus string

const (
	SignalStatusOK       SignalStatus = "OK"
	SignalStatusDegraded SignalStatus = "DEGRADED"
	SignalStatusCritical SignalStatus = "CRITICAL"
	SignalStatusUnknown  SignalStatus = "UNKNOWN"
)
