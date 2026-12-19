package application

import (
	"strings"
	"time"

	"aegis-core/internal/domain"
)

// CorrelationService performs deterministic, replayable correlation over
// normalized events (RL04 section 3).
//
// Grouping is the transitive closure (union-find) over event pairs: a pair
// merges if any rule fires. Tenant partitioning comes first: a pair merges
// only when both tenant IDs are non-blank and equal; unscoped events never
// merge with anything and events from different tenants never merge.
//
//   - COR-1 (same flow): non-blank equal FlowID. No time constraint.
//   - COR-2 (cross-sensor 5-tuple): all of SrcIP, DstIP, SrcPort, DstPort and
//     Protocol present and equal, a different source (SourceType or SensorID
//     differs), and |observed time difference| <= window.
//   - COR-3 (asset-anchored): non-blank equal AssetRef and observed times
//     within window.
//   - COR-4 (indicator): non-blank equal IndicatorRef and observed times
//     within window.
//
// Groups are ordered by first appearance in the input and events within a
// group keep input order; unmatched events form singleton groups. A group's
// key is the first non-blank FlowID in the group, else the first event's
// EventID. A zero window merges time-bound rules only for equal observed
// instants; a negative window merges nothing under the time-bound rules
// (|diff| is never <= a negative duration), while COR-1 is unaffected.
//
// Nil or empty input yields an empty result. Go value slices cannot contain
// nil events (the Java null-element skip is not representable); every value
// in the slice participates.
type CorrelationService struct{}

// NewCorrelationService constructs a CorrelationService.
func NewCorrelationService() *CorrelationService { return &CorrelationService{} }

// Correlate groups events with a zero correlation window (time-bound rules
// merge only events observed at exactly the same instant).
func (s *CorrelationService) Correlate(events []domain.NormalizedEvent) []domain.CorrelationGroup {
	return s.CorrelateWithin(events, 0)
}

// CorrelateWithin groups events with the given correlation window.
func (s *CorrelationService) CorrelateWithin(events []domain.NormalizedEvent, window time.Duration) []domain.CorrelationGroup {
	if len(events) == 0 {
		return []domain.CorrelationGroup{}
	}
	uf := newUnionFind(len(events))
	for i := 0; i < len(events); i++ {
		for j := i + 1; j < len(events); j++ {
			if merges(&events[i], &events[j], window) {
				uf.union(i, j)
			}
		}
	}
	byRoot := make(map[int][]domain.NormalizedEvent)
	rootOrder := make([]int, 0)
	for i := range events {
		root := uf.find(i)
		if _, seen := byRoot[root]; !seen {
			rootOrder = append(rootOrder, root)
		}
		byRoot[root] = append(byRoot[root], events[i])
	}
	groups := make([]domain.CorrelationGroup, 0, len(rootOrder))
	for _, root := range rootOrder {
		groupEvents := byRoot[root]
		groups = append(groups, domain.NewCorrelationGroup(groupKey(groupEvents), groupEvents))
	}
	return groups
}

func merges(first, second *domain.NormalizedEvent, window time.Duration) bool {
	if isBlank(first.TenantID) || first.TenantID != second.TenantID {
		return false
	}
	return sameFlow(first, second) ||
		sameTupleCrossSource(first, second, window) ||
		sameAsset(first, second, window) ||
		sameIndicator(first, second, window)
}

func sameFlow(first, second *domain.NormalizedEvent) bool {
	return !isBlank(first.FlowID) && first.FlowID == second.FlowID
}

func sameTupleCrossSource(first, second *domain.NormalizedEvent, window time.Duration) bool {
	return sameFiveTuple(first, second) &&
		isDifferentSource(first, second) &&
		withinWindow(first, second, window)
}

func sameFiveTuple(first, second *domain.NormalizedEvent) bool {
	if first.SrcIP == "" || first.DstIP == "" || first.SrcPort == nil ||
		first.DstPort == nil || first.Protocol == "" {
		return false
	}
	return first.SrcIP == second.SrcIP &&
		first.DstIP == second.DstIP &&
		intPtrEqual(first.SrcPort, second.SrcPort) &&
		intPtrEqual(first.DstPort, second.DstPort) &&
		first.Protocol == second.Protocol
}

func intPtrEqual(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func isDifferentSource(first, second *domain.NormalizedEvent) bool {
	return !strPtrEqual(first.SourceType, second.SourceType) ||
		!strPtrEqual(first.SensorID, second.SensorID)
}

func strPtrEqual(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func sameAsset(first, second *domain.NormalizedEvent, window time.Duration) bool {
	return !isBlank(first.AssetRef) &&
		first.AssetRef == second.AssetRef &&
		withinWindow(first, second, window)
}

func sameIndicator(first, second *domain.NormalizedEvent, window time.Duration) bool {
	return !isBlank(first.IndicatorRef) &&
		first.IndicatorRef == second.IndicatorRef &&
		withinWindow(first, second, window)
}

func withinWindow(first, second *domain.NormalizedEvent, window time.Duration) bool {
	if first.EventTimeObserved.IsZero() || second.EventTimeObserved.IsZero() {
		return false
	}
	diff := first.EventTimeObserved.Sub(second.EventTimeObserved)
	if diff < 0 {
		diff = -diff
	}
	return diff <= window
}

func isBlank(value string) bool {
	return strings.TrimSpace(value) == ""
}

func groupKey(groupEvents []domain.NormalizedEvent) string {
	for i := range groupEvents {
		if !isBlank(groupEvents[i].FlowID) {
			return groupEvents[i].FlowID
		}
	}
	return groupEvents[0].EventID
}

// unionFind is a union-find whose representative is always the smallest index
// in the set (deterministic).
type unionFind struct {
	parent []int
}

func newUnionFind(size int) *unionFind {
	parent := make([]int, size)
	for i := range parent {
		parent[i] = i
	}
	return &unionFind{parent: parent}
}

func (u *unionFind) find(index int) int {
	root := index
	for u.parent[root] != root {
		root = u.parent[root]
	}
	current := index
	for u.parent[current] != root {
		next := u.parent[current]
		u.parent[current] = root
		current = next
	}
	return root
}

func (u *unionFind) union(first, second int) {
	firstRoot := u.find(first)
	secondRoot := u.find(second)
	if firstRoot == secondRoot {
		return
	}
	if firstRoot < secondRoot {
		u.parent[secondRoot] = firstRoot
	} else {
		u.parent[firstRoot] = secondRoot
	}
}
