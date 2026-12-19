package stubs

import "aegis-core/internal/domain"

// FakeThreatIntelPort is the scripted threat-intel stub port; the cached view
// is never treated as truth (RL04 section 4).
type FakeThreatIntelPort struct {
	indicatorIDs  []string
	stalenessFlag string
}

// NewFakeThreatIntelPort validates inputs and builds the fake port. A nil
// indicator id slice returns a ValidationError matching the Java null check.
func NewFakeThreatIntelPort(indicatorIDs []string, stalenessFlag string) (*FakeThreatIntelPort, error) {
	if indicatorIDs == nil {
		return nil, domain.NewValidationError("indicatorIds must not be null")
	}
	copied := make([]string, len(indicatorIDs))
	copy(copied, indicatorIDs)
	return &FakeThreatIntelPort{
		indicatorIDs:  copied,
		stalenessFlag: stalenessFlag,
	}, nil
}

// FetchIndicatorIDs returns a defensive copy of the scripted indicator ids.
func (f *FakeThreatIntelPort) FetchIndicatorIDs() []string {
	copied := make([]string, len(f.indicatorIDs))
	copy(copied, f.indicatorIDs)
	return copied
}

// StalenessFlag returns the scripted staleness flag.
func (f *FakeThreatIntelPort) StalenessFlag() string {
	return f.stalenessFlag
}
