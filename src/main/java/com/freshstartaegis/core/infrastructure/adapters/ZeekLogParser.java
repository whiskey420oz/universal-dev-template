package com.freshstartaegis.core.infrastructure.adapters;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.freshstartaegis.core.domain.QuarantineException;
import com.freshstartaegis.core.domain.VendorEvent;
import java.time.Instant;

/**
 * Parses one Zeek conn-style JSON line into a {@link VendorEvent}.
 *
 * <p>Field mapping:
 *
 * <ul>
 *   <li>{@code sourceType} and {@code sensorId} are both {@code "zeek"}, and {@code observedAt}
 *       comes from the numeric epoch-seconds {@code ts}.
 *   <li>{@code vendorEventId} and {@code flowId} are both {@code uid} if present, else null. A null
 *       {@code vendorEventId} is quarantined by {@code NormalizationService} during normalization.
 *   <li>{@code verdictAction} is always null: Zeek is a passive observer and never issues a
 *       verdict, so the normalized disposition stays {@code UNRESOLVED} until corroborated by an
 *       enforcing source.
 *   <li>The tuple fields come from {@code id.orig_h}, {@code id.resp_h}, {@code id.orig_p}, {@code
 *       id.resp_p} and {@code id.proto} (taken as-is, lowercased as emitted by Zeek); the {@code
 *       service} field is ignored and absent fields are null.
 *   <li>{@code ruleId}, {@code ruleVersion}, {@code severityRaw}, {@code assetRef} and {@code
 *       indicatorRef} are null.
 * </ul>
 *
 * <p>Malformed JSON, a non-object line, or a missing/non-numeric {@code ts} is quarantined via
 * {@link QuarantineException} rather than producing a partial event.
 *
 * <p>Tenant (ADR-0009 section 4): the parser is bound to one server-derived {@code tenantId} at
 * construction (blank raises {@link IllegalArgumentException}) and stamps it on every produced
 * {@link VendorEvent}; the tenant never comes from the Zeek payload.
 */
public final class ZeekLogParser {

  private static final ObjectMapper MAPPER = new ObjectMapper();

  private final String tenantId;

  public ZeekLogParser(String tenantId) {
    if (tenantId == null || tenantId.isBlank()) {
      throw new IllegalArgumentException("tenantId must not be null or blank");
    }
    this.tenantId = tenantId;
  }

  public VendorEvent parse(String jsonLine) {
    JsonNode root = readObject(jsonLine);
    Instant observedAt = parseTimestamp(root);
    String uid = stringified(root.get("uid"));
    JsonNode id = objectOrNull(root.get("id"));
    return new VendorEvent(
        "zeek",
        "zeek",
        uid,
        observedAt,
        null,
        uid,
        null,
        null,
        null,
        null,
        id == null ? null : stringified(id.get("orig_h")),
        id == null ? null : stringified(id.get("resp_h")),
        id == null ? null : portOrNull(id.get("orig_p")),
        id == null ? null : portOrNull(id.get("resp_p")),
        id == null ? null : stringified(id.get("proto")),
        null,
        tenantId);
  }

  private static JsonNode readObject(String jsonLine) {
    if (jsonLine == null) {
      throw new QuarantineException("Zeek log line must not be null");
    }
    JsonNode root;
    try {
      root = MAPPER.readTree(jsonLine);
    } catch (JsonProcessingException e) {
      throw new QuarantineException("malformed Zeek JSON", e);
    }
    if (root == null || !root.isObject()) {
      throw new QuarantineException("Zeek log line must be a JSON object");
    }
    return root;
  }

  private static Instant parseTimestamp(JsonNode root) {
    JsonNode ts = root.get("ts");
    if (ts == null || ts.isNull() || !ts.isNumber()) {
      throw new QuarantineException("Zeek ts (epoch seconds) is required");
    }
    return Instant.ofEpochMilli(Math.round(ts.doubleValue() * 1000));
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
