package domain

// PlacementConfig is the typed placement config (RL06 S4-S5);
// PlaintextSecret is a stub-only probe and must be blank/absent.
type PlacementConfig struct {
	SchemaVersion       string
	PeerInterfaceA      string
	PeerInterfaceB      string
	MTUA                int
	MTUB                int
	ManagementInterface string
	FailModeIntent      string
	PlaintextSecret     string
}
