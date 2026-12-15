package com.freshstartaegis.core.infrastructure.adapters;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.freshstartaegis.core.domain.QuarantineException;
import com.freshstartaegis.core.domain.VendorEvent;
import java.time.Instant;
import java.time.OffsetDateTime;
import java.time.format.DateTimeParseException;

/**
 * Parses one synthetic Wazuh-like alert JSON line into a {@link VendorEvent}.
 *
 * <p>SYNTHETIC fixture shape, TBD-verify RL06:
 *
 * <pre>{@code
 * {"timestamp":"2026-...Z","agent":{"id":"007","name":"host-a"},
 *  "rule":{"id":"1001","level":7,"description":"..."},"data":{...}}
 * }</pre>
 *
 * <p>Field mapping:
 *
 * <ul>
 *   <li>{@code sourceType} is {@code "wazuh"}; {@code sensorId} is {@code agent.id} if present,
 *       else {@code "wazuh"}.
 *   <li>{@code vendorEventId} is the top-level {@code id} text if present, else {@code agent.id} +
 *       {@code "-"} + the {@code timestamp} text; if both are absent it is null (quarantined by
 *       {@code NormalizationService} during normalization).
 *   <li>{@code observedAt} comes from the {@code timestamp} ISO instant ({@link Instant#parse}
 *       first, falling back to {@link OffsetDateTime}).
 *   <li>{@code verdictAction} is always null: endpoint telemetry here is observational and issues
 *       no enforcement verdict, so the normalized disposition stays {@code UNRESOLVED} until
 *       corroborated by an enforcing source.
 *   <li>{@code assetRef} is {@code agent.id} if present, else {@code agent.name}, else null. {@code
 *       ruleId} is {@code rule.id} text, {@code ruleVersion} is null, and {@code severityRaw} is
 *       {@code rule.level} stringified if present.
 *   <li>{@code flowId} and the tuple/indicator fields are null.
 * </ul>
 *
 * <p>Malformed JSON, a non-object line, or a missing/unparseable {@code timestamp} is quarantined
 * via {@link QuarantineException} rather than producing a partial event.
 *
 * <p>Tenant (ADR-0009 section 4): the parser is bound to one server-derived {@code tenantId} at
 * construction (blank raises {@link IllegalArgumentException}) and stamps it on every produced
 * {@link VendorEvent}; the tenant never comes from the Wazuh payload.
 */
public final class WazuhAlertParser {

  private static final ObjectMapper MAPPER = new ObjectMapper();

  private final String tenantId;

  public WazuhAlertParser(String tenantId) {
    if (tenantId == null || tenantId.isBlank()) {
      throw new IllegalArgumentException("tenantId must not be null or blank");
    }
    this.tenantId = tenantId;
  }

  public VendorEvent parse(String jsonLine) {
    JsonNode root = readObject(jsonLine);
    String timestampText = requiredTimestampText(root);
    Instant observedAt = parseTimestamp(timestampText);
    JsonNode agent = objectOrNull(root.get("agent"));
    JsonNode rule = objectOrNull(root.get("rule"));
    String agentId = agent == null ? null : stringified(agent.get("id"));
    String topLevelId = stringified(root.get("id"));
    String vendorEventId =
        topLevelId != null ? topLevelId : agentId == null ? null : agentId + "-" + timestampText;
    String assetRef =
        agentId != null ? agentId : agent == null ? null : stringified(agent.get("name"));
    return new VendorEvent(
        "wazuh",
        agentId != null ? agentId : "wazuh",
        vendorEventId,
        observedAt,
        null,
        null,
        assetRef,
        rule == null ? null : stringified(rule.get("id")),
        null,
        rule == null ? null : stringified(rule.get("level")),
        null,
        null,
        null,
        null,
        null,
        null,
        tenantId);
  }

  private static JsonNode readObject(String jsonLine) {
    if (jsonLine == null) {
      throw new QuarantineException("Wazuh alert line must not be null");
    }
    JsonNode root;
    try {
      root = MAPPER.readTree(jsonLine);
    } catch (JsonProcessingException e) {
      throw new QuarantineException("malformed Wazuh alert JSON", e);
    }
    if (root == null || !root.isObject()) {
      throw new QuarantineException("Wazuh alert line must be a JSON object");
    }
    return root;
  }

  private static String requiredTimestampText(JsonNode root) {
    JsonNode timestamp = root.get("timestamp");
    if (timestamp == null
        || timestamp.isNull()
        || !timestamp.isTextual()
        || timestamp.asText().isBlank()) {
      throw new QuarantineException("Wazuh timestamp is required");
    }
    return timestamp.asText().trim();
  }

  private static Instant parseTimestamp(String timestampText) {
    try {
      return Instant.parse(timestampText);
    } catch (DateTimeParseException e) {
      try {
        return OffsetDateTime.parse(timestampText).toInstant();
      } catch (DateTimeParseException offsetFailure) {
        throw new QuarantineException("unparseable Wazuh timestamp", offsetFailure);
      }
    }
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
}
