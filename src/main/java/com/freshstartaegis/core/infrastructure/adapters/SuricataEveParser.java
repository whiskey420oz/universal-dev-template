package com.freshstartaegis.core.infrastructure.adapters;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.freshstartaegis.core.domain.QuarantineException;
import com.freshstartaegis.core.domain.VendorEvent;
import java.time.Instant;
import java.time.OffsetDateTime;
import java.time.format.DateTimeParseException;
import java.util.Locale;

/**
 * Parses one Suricata EVE JSON line into a {@link VendorEvent}.
 *
 * <p>Field mapping:
 *
 * <ul>
 *   <li>{@code sourceType} and {@code sensorId} are both {@code "suricata"}.
 *   <li>{@code vendorEventId} is {@code flow_id} (number or text, stringified) if present, else
 *       {@code community_id}, else null. A null {@code vendorEventId} is quarantined by {@code
 *       NormalizationService} during normalization; for EVE alert events {@code flow_id} is
 *       normally present.
 *   <li>{@code flowId} is {@code community_id} if present, else {@code flow_id} stringified, else
 *       null.
 *   <li>{@code verdictAction} is translated only for {@code event_type} {@code "alert"} from {@code
 *       alert.action}: {@code "allowed"} becomes {@code "allow"}, and {@code "blocked"}, {@code
 *       "dropped"} or {@code "reject"} become {@code "drop"}. Anything else, a missing action, or a
 *       non-alert/missing {@code event_type} becomes null (observational).
 *   <li>The tuple fields come per-field from top-level {@code src_ip}, {@code dest_ip}, {@code
 *       src_port}, {@code dest_port} and {@code protocol} if present, else from the same-named
 *       fields under {@code alert}; absent fields are null.
 *   <li>{@code ruleId} is {@code alert.signature_id} stringified if present, {@code ruleVersion} is
 *       {@code alert.rev} if present, and {@code severityRaw} is {@code alert.severity} stringified
 *       if present. {@code assetRef} and {@code indicatorRef} are null.
 * </ul>
 *
 * <p>Malformed JSON, a non-object line, or a missing/unparseable {@code timestamp} is quarantined
 * via {@link QuarantineException} rather than producing a partial event.
 *
 * <p>Tenant (ADR-0009 section 4): the parser is bound to one server-derived {@code tenantId} at
 * construction (blank raises {@link IllegalArgumentException}) and stamps it on every produced
 * {@link VendorEvent}; the tenant never comes from the EVE payload.
 */
public final class SuricataEveParser {

  private static final ObjectMapper MAPPER = new ObjectMapper();

  private final String tenantId;

  public SuricataEveParser(String tenantId) {
    if (tenantId == null || tenantId.isBlank()) {
      throw new IllegalArgumentException("tenantId must not be null or blank");
    }
    this.tenantId = tenantId;
  }

  public VendorEvent parse(String jsonLine) {
    JsonNode root = readObject(jsonLine);
    Instant observedAt = parseTimestamp(root);
    JsonNode alert = objectOrNull(root.get("alert"));
    String flowIdValue = stringified(root.get("flow_id"));
    String communityId = stringified(root.get("community_id"));
    String vendorEventId = flowIdValue != null ? flowIdValue : communityId;
    String flowId = communityId != null ? communityId : flowIdValue;
    return new VendorEvent(
        "suricata",
        "suricata",
        vendorEventId,
        observedAt,
        verdictAction(root, alert),
        flowId,
        null,
        alert == null ? null : stringified(alert.get("signature_id")),
        alert == null ? null : stringified(alert.get("rev")),
        alert == null ? null : stringified(alert.get("severity")),
        tupleString(root, alert, "src_ip"),
        tupleString(root, alert, "dest_ip"),
        tuplePort(root, alert, "src_port"),
        tuplePort(root, alert, "dest_port"),
        tupleString(root, alert, "protocol"),
        null,
        tenantId);
  }

  private static JsonNode readObject(String jsonLine) {
    if (jsonLine == null) {
      throw new QuarantineException("Suricata EVE line must not be null");
    }
    JsonNode root;
    try {
      root = MAPPER.readTree(jsonLine);
    } catch (JsonProcessingException e) {
      throw new QuarantineException("malformed Suricata EVE JSON", e);
    }
    if (root == null || !root.isObject()) {
      throw new QuarantineException("Suricata EVE line must be a JSON object");
    }
    return root;
  }

  private static Instant parseTimestamp(JsonNode root) {
    JsonNode timestamp = root.get("timestamp");
    if (timestamp == null
        || timestamp.isNull()
        || !timestamp.isTextual()
        || timestamp.asText().isBlank()) {
      throw new QuarantineException("Suricata EVE timestamp is required");
    }
    try {
      return OffsetDateTime.parse(timestamp.asText().trim()).toInstant();
    } catch (DateTimeParseException e) {
      throw new QuarantineException("unparseable Suricata EVE timestamp", e);
    }
  }

  private static String verdictAction(JsonNode root, JsonNode alert) {
    if (alert == null || !"alert".equals(stringified(root.get("event_type")))) {
      return null;
    }
    String action = stringified(alert.get("action"));
    if (action == null) {
      return null;
    }
    return switch (action.trim().toLowerCase(Locale.ROOT)) {
      case "allowed" -> "allow";
      case "blocked", "dropped", "reject" -> "drop";
      default -> null;
    };
  }

  private static String tupleString(JsonNode root, JsonNode alert, String field) {
    String topLevel = stringified(root.get(field));
    if (topLevel != null) {
      return topLevel;
    }
    return alert == null ? null : stringified(alert.get(field));
  }

  private static Integer tuplePort(JsonNode root, JsonNode alert, String field) {
    Integer topLevel = portOrNull(root.get(field));
    if (topLevel != null) {
      return topLevel;
    }
    return alert == null ? null : portOrNull(alert.get(field));
  }

  private static JsonNode objectOrNull(JsonNode node) {
    return node != null && node.isObject() ? node : null;
  }

  private static String stringified(JsonNode node) {
    if (node == null || node.isNull()) {
      return null;
    }
    if (node.isTextual()) {
      String text = node.asText();
      return text.isBlank() ? null : text;
    }
    if (node.isNumber() || node.isBoolean()) {
      return node.asText();
    }
    return null;
  }

  private static Integer portOrNull(JsonNode node) {
    if (node == null || node.isNull()) {
      return null;
    }
    if (node.isNumber()) {
      return node.intValue();
    }
    if (node.isTextual() && !node.asText().isBlank()) {
      try {
        return Integer.valueOf(node.asText().trim());
      } catch (NumberFormatException e) {
        return null;
      }
    }
    return null;
  }
}
