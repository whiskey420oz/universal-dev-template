package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.CorrelationGroup;
import com.freshstartaegis.core.domain.NormalizedEvent;
import java.time.Duration;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Objects;

/**
 * Deterministic, replayable correlation over normalized events (RL04 section 3).
 *
 * <p>Grouping is the transitive closure (union-find) over event pairs: a pair merges if
 * <em>any</em> rule fires. Tenant partitioning comes first (ADR-0009 section 4): a pair merges only
 * when both {@code tenantId}s are non-blank and equal; events with a null/blank tenant never merge
 * with anything and are always singletons, and events from different tenants never merge even on an
 * identical flowId/tuple (COR-1..COR-4 all sit behind this partition).
 *
 * <ul>
 *   <li>COR-1 (same flow): non-blank equal {@code flowId}. No time constraint.
 *   <li>COR-2 (cross-sensor 5-tuple): all of {@code srcIp}, {@code dstIp}, {@code srcPort}, {@code
 *       dstPort} and {@code protocol} non-null and equal, a different source ({@code sourceType} or
 *       {@code sensorId} differs), and {@code |eventTimeObserved} difference| {@code <= window}
 *       (both observed times non-null).
 *   <li>COR-3 (asset-anchored): non-blank equal {@code assetRef} and observed times within window.
 *   <li>COR-4 (indicator): non-blank equal {@code indicatorRef} and observed times within window.
 * </ul>
 *
 * <p>Groups are ordered by first appearance in the input and events within a group keep input
 * order; unmatched events form singleton groups. A group's key is the first non-blank {@code
 * flowId} in the group (input order), or the first event's {@code eventId} when the group has no
 * usable flowId, so flow-correlated groups are keyed by flowId and other/singleton groups by the
 * first event's id. A null or empty input yields an empty result and null events are skipped.
 *
 * <p>A null {@code window} is treated as {@link Duration#ZERO}: the time-bound rules (COR-2 to
 * COR-4) then merge only events observed at exactly the same instant, while COR-1 is unaffected.
 * The single-argument {@link #correlate(List)} delegates with {@code Duration.ZERO}.
 */
public final class CorrelationService {

  public List<CorrelationGroup> correlate(List<NormalizedEvent> events) {
    return correlate(events, Duration.ZERO);
  }

  public List<CorrelationGroup> correlate(List<NormalizedEvent> events, Duration window) {
    Duration effectiveWindow = window == null ? Duration.ZERO : window;
    if (events == null || events.isEmpty()) {
      return List.of();
    }
    List<NormalizedEvent> present = new ArrayList<>();
    for (NormalizedEvent event : events) {
      if (event != null) {
        present.add(event);
      }
    }
    if (present.isEmpty()) {
      return List.of();
    }
    UnionFind unionFind = new UnionFind(present.size());
    for (int i = 0; i < present.size(); i++) {
      for (int j = i + 1; j < present.size(); j++) {
        if (merges(present.get(i), present.get(j), effectiveWindow)) {
          unionFind.union(i, j);
        }
      }
    }
    Map<Integer, List<NormalizedEvent>> eventsByRoot = new LinkedHashMap<>();
    for (int i = 0; i < present.size(); i++) {
      eventsByRoot
          .computeIfAbsent(unionFind.find(i), root -> new ArrayList<>())
          .add(present.get(i));
    }
    List<CorrelationGroup> groups = new ArrayList<>(eventsByRoot.size());
    for (List<NormalizedEvent> groupEvents : eventsByRoot.values()) {
      groups.add(new CorrelationGroup(groupKey(groupEvents), groupEvents));
    }
    return List.copyOf(groups);
  }

  private static boolean merges(NormalizedEvent first, NormalizedEvent second, Duration window) {
    // Tenant partition first: cross-tenant and unscoped (null/blank tenant) pairs never merge.
    if (!isNonBlank(first.tenantId()) || !first.tenantId().equals(second.tenantId())) {
      return false;
    }
    return sameFlow(first, second)
        || sameTupleCrossSource(first, second, window)
        || sameAsset(first, second, window)
        || sameIndicator(first, second, window);
  }

  private static boolean sameFlow(NormalizedEvent first, NormalizedEvent second) {
    return isNonBlank(first.flowId()) && first.flowId().equals(second.flowId());
  }

  private static boolean sameTupleCrossSource(
      NormalizedEvent first, NormalizedEvent second, Duration window) {
    return sameFiveTuple(first, second)
        && isDifferentSource(first, second)
        && withinWindow(first, second, window);
  }

  private static boolean sameFiveTuple(NormalizedEvent first, NormalizedEvent second) {
    return first.srcIp() != null
        && first.dstIp() != null
        && first.srcPort() != null
        && first.dstPort() != null
        && first.protocol() != null
        && Objects.equals(first.srcIp(), second.srcIp())
        && Objects.equals(first.dstIp(), second.dstIp())
        && Objects.equals(first.srcPort(), second.srcPort())
        && Objects.equals(first.dstPort(), second.dstPort())
        && Objects.equals(first.protocol(), second.protocol());
  }

  private static boolean isDifferentSource(NormalizedEvent first, NormalizedEvent second) {
    return !Objects.equals(first.sourceType(), second.sourceType())
        || !Objects.equals(first.sensorId(), second.sensorId());
  }

  private static boolean sameAsset(NormalizedEvent first, NormalizedEvent second, Duration window) {
    return isNonBlank(first.assetRef())
        && first.assetRef().equals(second.assetRef())
        && withinWindow(first, second, window);
  }

  private static boolean sameIndicator(
      NormalizedEvent first, NormalizedEvent second, Duration window) {
    return isNonBlank(first.indicatorRef())
        && first.indicatorRef().equals(second.indicatorRef())
        && withinWindow(first, second, window);
  }

  private static boolean withinWindow(
      NormalizedEvent first, NormalizedEvent second, Duration window) {
    if (first.eventTimeObserved() == null || second.eventTimeObserved() == null) {
      return false;
    }
    Duration difference =
        Duration.between(first.eventTimeObserved(), second.eventTimeObserved()).abs();
    return difference.compareTo(window) <= 0;
  }

  private static boolean isNonBlank(String value) {
    return value != null && !value.isBlank();
  }

  private static String groupKey(List<NormalizedEvent> groupEvents) {
    for (NormalizedEvent event : groupEvents) {
      if (isNonBlank(event.flowId())) {
        return event.flowId();
      }
    }
    return groupEvents.get(0).eventId();
  }

  /** Union-find whose representative is always the smallest index in the set (deterministic). */
  private static final class UnionFind {

    private final int[] parent;

    private UnionFind(int size) {
      parent = new int[size];
      for (int i = 0; i < size; i++) {
        parent[i] = i;
      }
    }

    private int find(int index) {
      int root = index;
      while (parent[root] != root) {
        root = parent[root];
      }
      int current = index;
      while (parent[current] != root) {
        int next = parent[current];
        parent[current] = root;
        current = next;
      }
      return root;
    }

    private void union(int first, int second) {
      int firstRoot = find(first);
      int secondRoot = find(second);
      if (firstRoot == secondRoot) {
        return;
      }
      if (firstRoot < secondRoot) {
        parent[secondRoot] = firstRoot;
      } else {
        parent[firstRoot] = secondRoot;
      }
    }
  }
}
