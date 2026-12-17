package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.AuditStore;
import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.EventRepository;
import com.freshstartaegis.core.domain.IdentityPort;
import com.freshstartaegis.core.domain.IncidentRecord;
import com.freshstartaegis.core.domain.IncidentState;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.ReportKind;
import com.freshstartaegis.core.domain.TenantReport;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.time.Instant;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.EnumMap;
import java.util.HexFormat;
import java.util.List;
import java.util.Map;

/**
 * In-memory tenant report generation (RL08 section 4: reporting derived only from collected
 * normalized events and incident records, generated server-side tenant-scoped, export audited).
 *
 * <p>Reports are {@code POSTURE} disposition/enforcement and incident-state counts, or an {@code
 * INCIDENT_SUMMARY} listing incident ids and states (constituent references only, never event
 * payloads). Content lines are joined by {@code \n} with no trailing newline and contain no report
 * id or generation timestamp, so regenerating over unchanged data yields identical content and the
 * same SHA-256 hex (UTF-8); report ids ({@code "report-1"}, {@code "report-2"}, ...) are consumed
 * only by successful generations. Every successful generation is audited as {@code EXPORTED} with
 * the kind name as detail; no method reads a clock. The audit trail lives in the injected {@link
 * AuditStore} (this service's own disjoint instance), and the id sequence is seeded from its count
 * on construction (mirroring the incident/outbox seeding) so ids never restart at {@code report-1}
 * over a durable store; because {@code AUTH_DENIED} records also count, a denied attempt before a
 * restart can leave a gap in the ids after that restart, but ids remain unique and increasing.
 *
 * <p>Authorization gate (S5, deny-by-default, RL08 section 4 audited export): {@link #generate}
 * first requires a non-blank actor (blank actor raises {@link IllegalArgumentException} before any
 * authorization check and writes no audit record) and {@code identityPort.authorize(actor,
 * "report.export")}. A denied actor is audited as {@code AUTH_DENIED} (target {@code "report"},
 * detail {@code "report.export"}, tenant the attempted tenant or {@code null} when blank) and then
 * rejected with {@code IllegalStateException("unauthorized")}; no report id is consumed. The gate
 * runs before the kind/tenant/instant field checks. Data is read only through the tenant-scoped
 * {@code findByTenant} / {@code incidents(tenantId)} lookups, so a report never counts another
 * tenant's events or incidents.
 */
public final class ReportService {

  private static final String EXPORT_ACTION = "report.export";

  private final IdentityPort identityPort;
  private final EventRepository events;
  private final IncidentService incidents;
  private final AuditStore auditStore;
  private int nextSequence;

  public ReportService(
      IdentityPort identityPort,
      EventRepository events,
      IncidentService incidents,
      AuditStore auditStore) {
    if (identityPort == null) {
      throw new IllegalArgumentException("identityPort must not be null");
    }
    if (events == null) {
      throw new IllegalArgumentException("events must not be null");
    }
    if (incidents == null) {
      throw new IllegalArgumentException("incidents must not be null");
    }
    if (auditStore == null) {
      throw new IllegalArgumentException("auditStore must not be null");
    }
    this.identityPort = identityPort;
    this.events = events;
    this.incidents = incidents;
    this.auditStore = auditStore;
    // Seed from the stored audit count (mirroring IncidentService/OutboxService seeding from their
    // record counts), so generated "report-<n>" ids never restart at report-1 over a durable
    // store. AUTH_DENIED records are counted too, so a denial before a restart may leave a gap;
    // ids still never collide.
    this.nextSequence = auditStore.count();
  }

  /** Generates a tenant-scoped {@code kind} report over the tenant's collected data. */
  public TenantReport generate(ReportKind kind, String tenantId, String actor, Instant at) {
    requireNonBlank(actor, "actor");
    if (!identityPort.authorize(actor, EXPORT_ACTION)) {
      addAudit(actor, "AUTH_DENIED", "report", at, EXPORT_ACTION, blankToNull(tenantId));
      throw new IllegalStateException("unauthorized");
    }
    if (kind == null) {
      throw new IllegalArgumentException("kind must not be null");
    }
    requireNonBlank(tenantId, "tenantId");
    if (at == null) {
      throw new IllegalArgumentException("at must not be null");
    }
    List<NormalizedEvent> tenantEvents = events.findByTenant(tenantId);
    List<IncidentRecord> tenantIncidents = incidents.incidents(tenantId);
    String content = buildContent(kind, tenantId, tenantEvents, tenantIncidents);
    String sha256Hex = sha256Hex(content);
    String reportId = "report-" + (++nextSequence);
    TenantReport report =
        new TenantReport(
            reportId,
            tenantId,
            kind,
            at,
            actor,
            tenantEvents.size(),
            tenantIncidents.size(),
            sha256Hex,
            content);
    addAudit(actor, "EXPORTED", reportId, at, kind.name(), tenantId);
    return report;
  }

  public List<AuditRecord> auditTrail() {
    return List.copyOf(auditStore.findAll());
  }

  private static String buildContent(
      ReportKind kind,
      String tenantId,
      List<NormalizedEvent> tenantEvents,
      List<IncidentRecord> tenantIncidents) {
    List<String> lines = new ArrayList<>();
    lines.add("kind=" + kind.name());
    lines.add("tenant=" + tenantId);
    if (kind == ReportKind.POSTURE) {
      lines.add("events=" + tenantEvents.size());
      Map<Disposition, Integer> dispositionCounts = new EnumMap<>(Disposition.class);
      for (NormalizedEvent event : tenantEvents) {
        if (event.disposition() != null) {
          dispositionCounts.merge(event.disposition(), 1, Integer::sum);
        }
      }
      List<Disposition> dispositions =
          List.of(Disposition.values()).stream()
              .sorted(Comparator.comparing(Disposition::name))
              .toList();
      for (Disposition disposition : dispositions) {
        int count = dispositionCounts.getOrDefault(disposition, 0);
        lines.add("disposition." + disposition.name() + "=" + count);
      }
      lines.add("incidents=" + tenantIncidents.size());
      Map<IncidentState, Integer> incidentStateCounts = new EnumMap<>(IncidentState.class);
      for (IncidentRecord incident : tenantIncidents) {
        if (incident.state() != null) {
          incidentStateCounts.merge(incident.state(), 1, Integer::sum);
        }
      }
      List<IncidentState> states =
          List.of(IncidentState.values()).stream()
              .sorted(Comparator.comparing(IncidentState::name))
              .toList();
      for (IncidentState state : states) {
        int count = incidentStateCounts.getOrDefault(state, 0);
        lines.add("incidentState." + state.name() + "=" + count);
      }
    } else {
      lines.add("incidents=" + tenantIncidents.size());
      for (IncidentRecord incident : tenantIncidents) {
        lines.add("incident." + incident.incidentId() + "=" + incident.state());
      }
    }
    return String.join("\n", lines);
  }

  private static String sha256Hex(String content) {
    try {
      MessageDigest digest = MessageDigest.getInstance("SHA-256");
      return HexFormat.of().formatHex(digest.digest(content.getBytes(StandardCharsets.UTF_8)));
    } catch (NoSuchAlgorithmException e) {
      throw new IllegalStateException("SHA-256 not available", e);
    }
  }

  private void addAudit(
      String actor, String action, String targetId, Instant at, String detail, String tenantId) {
    auditStore.append(new AuditRecord(actor, action, targetId, at, detail, tenantId));
  }

  private static String blankToNull(String value) {
    return value == null || value.isBlank() ? null : value;
  }

  private static void requireNonBlank(String value, String fieldName) {
    if (value == null || value.isBlank()) {
      throw new IllegalArgumentException(fieldName + " must not be null or blank");
    }
  }
}
