package com.freshstartaegis.core.infrastructure.adapters;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ObjectNode;
import com.freshstartaegis.core.domain.Disposition;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.QuarantineException;
import com.freshstartaegis.core.infrastructure.adapters.http.HttpTransport;
import java.time.Instant;
import java.time.OffsetDateTime;
import java.time.format.DateTimeParseException;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import java.util.Objects;

/**
 * Fixture adapter indexing {@link NormalizedEvent}s into (and searching them back from) an
 * OpenSearch-like HTTP endpoint over an injected {@link HttpTransport}. SYNTHETIC fixture shape,
 * TBD-verify RL06: no real OpenSearch client is wired; the transport is faked in tests.
 *
 * <p>{@link #indexEvent} PUTs a JSON document holding {@code eventId}, {@code schemaVersion},
 * {@code sourceType}, {@code sensorId}, {@code vendorEventId}, {@code disposition} (enum name when
 * present), {@code flowId}, {@code assetRef}, {@code ruleId}, {@code ruleVersion} and {@code
 * severityRaw} and {@code tenantId}, omitting null fields, to {@code /_doc/<eventId>} and returns
 * the transport response verbatim.
 *
 * <p>{@link #searchByFlowId} POSTs a {@code term} query on {@code flowId} to {@code /_search} and
 * parses {@code hits.hits[]._source} objects back into {@link NormalizedEvent}s tolerantly: missing
 * strings are null, ports are int-or-null, unparseable instants are null, an unknown or missing
 * disposition becomes {@code UNRESOLVED}, and {@code vendorSeverityRaw} falls back to the indexed
 * {@code severityRaw} name. A malformed search response is quarantined via {@link
 * QuarantineException} rather than producing partial events.
 */
public final class OpenSearchFixtureAdapter {

  private static final ObjectMapper MAPPER = new ObjectMapper();

  private final HttpTransport transport;

  public OpenSearchFixtureAdapter(HttpTransport transport) {
    this.transport = Objects.requireNonNull(transport, "transport must not be null");
  }

  public String indexEvent(NormalizedEvent event) {
    Objects.requireNonNull(event, "event must not be null");
    ObjectNode document = MAPPER.createObjectNode();
    putIfNonNull(document, "eventId", event.eventId());
    putIfNonNull(document, "schemaVersion", event.schemaVersion());
    putIfNonNull(document, "sourceType", event.sourceType());
    putIfNonNull(document, "sensorId", event.sensorId());
    putIfNonNull(document, "vendorEventId", event.vendorEventId());
    putIfNonNull(
        document, "disposition", event.disposition() == null ? null : event.disposition().name());
    putIfNonNull(document, "flowId", event.flowId());
    putIfNonNull(document, "assetRef", event.assetRef());
    putIfNonNull(document, "ruleId", event.ruleId());
    putIfNonNull(document, "ruleVersion", event.ruleVersion());
    putIfNonNull(document, "severityRaw", event.vendorSeverityRaw());
    putIfNonNull(document, "tenantId", event.tenantId());
    return transport.send("PUT", "/_doc/" + event.eventId(), writeJson(document));
  }

  public List<NormalizedEvent> searchByFlowId(String flowId) {
    ObjectNode term = MAPPER.createObjectNode();
    term.put("flowId", flowId);
    ObjectNode termFilter = MAPPER.createObjectNode();
    termFilter.set("term", term);
    ObjectNode body = MAPPER.createObjectNode();
    body.set("query", termFilter);
    String response = transport.send("POST", "/_search", writeJson(body));
    JsonNode hits = hitsArray(response);
    List<NormalizedEvent> events = new ArrayList<>();
    if (hits == null) {
      return events;
    }
    for (JsonNode hit : hits) {
      JsonNode source = hit == null ? null : objectOrNull(hit.get("_source"));
      if (source != null) {
        events.add(toNormalizedEvent(source));
      }
    }
    return events;
  }

  private static NormalizedEvent toNormalizedEvent(JsonNode source) {
    String severityRaw = stringified(source.get("vendorSeverityRaw"));
    if (severityRaw == null) {
      severityRaw = stringified(source.get("severityRaw"));
    }
    return new NormalizedEvent(
        stringified(source.get("schemaVersion")),
        stringified(source.get("sourceType")),
        stringified(source.get("sensorId")),
        stringified(source.get("vendorEventId")),
        dispositionOrUnresolved(stringified(source.get("disposition"))),
        stringified(source.get("eventId")),
        instantOrNull(source.get("eventTimeObserved")),
        instantOrNull(source.get("eventTimeIngested")),
        stringified(source.get("flowId")),
        stringified(source.get("assetRef")),
        stringified(source.get("ruleId")),
        stringified(source.get("ruleVersion")),
        severityRaw,
        stringified(source.get("srcIp")),
        stringified(source.get("dstIp")),
        portOrNull(source.get("srcPort")),
        portOrNull(source.get("dstPort")),
        stringified(source.get("protocol")),
        stringified(source.get("indicatorRef")),
        stringified(source.get("tenantId")));
  }

  private static JsonNode hitsArray(String response) {
    if (response == null) {
      throw new QuarantineException("OpenSearch search response must not be null");
    }
    JsonNode root;
    try {
      root = MAPPER.readTree(response);
    } catch (JsonProcessingException e) {
      throw new QuarantineException("malformed OpenSearch search response JSON", e);
    }
    if (root == null || !root.isObject()) {
      throw new QuarantineException("OpenSearch search response must be a JSON object");
    }
    JsonNode hits = objectOrNull(root.get("hits"));
    if (hits == null) {
      return null;
    }
    JsonNode hitList = hits.get("hits");
    return hitList != null && hitList.isArray() ? hitList : null;
  }

  private static Disposition dispositionOrUnresolved(String text) {
    if (text == null) {
      return Disposition.UNRESOLVED;
    }
    try {
      return Disposition.valueOf(text.trim().toUpperCase(Locale.ROOT));
    } catch (IllegalArgumentException e) {
      return Disposition.UNRESOLVED;
    }
  }

  private static Instant instantOrNull(JsonNode node) {
    if (node == null || node.isNull() || !node.isTextual() || node.asText().isBlank()) {
      return null;
    }
    String text = node.asText().trim();
    try {
      return Instant.parse(text);
    } catch (DateTimeParseException e) {
      try {
        return OffsetDateTime.parse(text).toInstant();
      } catch (DateTimeParseException offsetFailure) {
        return null;
      }
    }
  }

  private static String writeJson(JsonNode node) {
    try {
      return MAPPER.writeValueAsString(node);
    } catch (JsonProcessingException e) {
      throw new QuarantineException("malformed OpenSearch JSON document", e);
    }
  }

  private static void putIfNonNull(ObjectNode document, String field, String value) {
    if (value != null) {
      document.put(field, value);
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
