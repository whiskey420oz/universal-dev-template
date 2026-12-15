package com.freshstartaegis.core.infrastructure.adapters;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ArrayNode;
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
 * <p>Tenancy convention (ADR-0009: {@code tenantId} is the partition key): at this fixture level
 * option (a) applies — documents carry a {@code tenantId} field and searches are scoped with a
 * {@code tenantId} term filter — but the index name is nonetheless derived per tenant ({@code
 * aegis-<sanitized-tenantId>}, see {@code indexForTenant}) so that a later migration to option (b),
 * index-per-tenant deployments, is mechanical. Sanitization lower-cases the tenant id ({@link
 * Locale#ROOT}), replaces every character outside {@code [a-z0-9-]} with {@code -}, and strips
 * leading/trailing {@code -}.
 *
 * <p>{@link #indexEvent} PUTs a JSON document holding {@code eventId}, {@code schemaVersion},
 * {@code sourceType}, {@code sensorId}, {@code vendorEventId}, {@code disposition} (enum name when
 * present), {@code flowId}, {@code assetRef}, {@code ruleId}, {@code ruleVersion}, {@code
 * severityRaw} and {@code tenantId}, omitting null fields, to {@code
 * /<tenant-index>/_doc/<eventId>} and returns the transport response verbatim.
 *
 * <p>{@link #searchByFlowId(String, String)} POSTs a {@code bool/filter} query combining {@code
 * term}s on {@code flowId} and {@code tenantId} to {@code /<tenant-index>/_search} and parses
 * {@code hits.hits[]._source} objects back into {@link NormalizedEvent}s tolerantly: missing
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

  private static String indexForTenant(String tenantId) {
    if (tenantId == null || tenantId.isBlank()) {
      throw new IllegalArgumentException("tenantId must not be blank");
    }
    String lower = tenantId.toLowerCase(Locale.ROOT);
    StringBuilder sanitized = new StringBuilder(lower.length());
    for (int i = 0; i < lower.length(); i++) {
      char c = lower.charAt(i);
      boolean allowed = (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-';
      sanitized.append(allowed ? c : '-');
    }
    int start = 0;
    int end = sanitized.length();
    while (start < end && sanitized.charAt(start) == '-') {
      start++;
    }
    while (end > start && sanitized.charAt(end - 1) == '-') {
      end--;
    }
    if (start >= end) {
      throw new IllegalArgumentException("tenantId must not be blank after sanitization");
    }
    return "aegis-" + sanitized.substring(start, end);
  }

  public String indexEvent(NormalizedEvent event) {
    if (event == null) {
      throw new IllegalArgumentException("event must not be null");
    }
    String index = indexForTenant(event.tenantId());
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
    return transport.send("PUT", "/" + index + "/_doc/" + event.eventId(), writeJson(document));
  }

  public List<NormalizedEvent> searchByFlowId(String tenantId, String flowId) {
    String index = indexForTenant(tenantId);
    if (flowId == null || flowId.isBlank()) {
      throw new IllegalArgumentException("flowId must not be blank");
    }
    ObjectNode flowTerm = MAPPER.createObjectNode();
    flowTerm.put("flowId", flowId);
    ObjectNode flowFilter = MAPPER.createObjectNode();
    flowFilter.set("term", flowTerm);
    ObjectNode tenantTerm = MAPPER.createObjectNode();
    tenantTerm.put("tenantId", tenantId);
    ObjectNode tenantFilter = MAPPER.createObjectNode();
    tenantFilter.set("term", tenantTerm);
    ArrayNode filter = MAPPER.createArrayNode();
    filter.add(flowFilter);
    filter.add(tenantFilter);
    ObjectNode bool = MAPPER.createObjectNode();
    bool.set("filter", filter);
    ObjectNode query = MAPPER.createObjectNode();
    query.set("bool", bool);
    ObjectNode body = MAPPER.createObjectNode();
    body.set("query", query);
    String response = transport.send("POST", "/" + index + "/_search", writeJson(body));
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
