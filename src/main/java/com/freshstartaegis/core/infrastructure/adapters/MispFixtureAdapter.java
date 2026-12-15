package com.freshstartaegis.core.infrastructure.adapters;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.freshstartaegis.core.domain.Indicator;
import com.freshstartaegis.core.domain.QuarantineException;
import com.freshstartaegis.core.infrastructure.adapters.http.HttpTransport;
import java.time.Instant;
import java.util.ArrayList;
import java.util.List;
import java.util.Objects;

/**
 * Fixture adapter fetching threat-intel attributes from a MISP-like HTTP endpoint over an injected
 * {@link HttpTransport}. SYNTHETIC fixture shape, TBD-verify RL06: no real MISP client is wired;
 * the transport is faked in tests.
 *
 * <p>{@link #fetchIndicators} GETs {@code /attributes} and parses the response {@code Attribute}
 * array into {@link Indicator}s: {@code uuid} becomes {@code sourceRecordId} and {@code
 * indicatorId} prefixed {@code "misp-"}, {@code type} and {@code value} map verbatim, {@code
 * sourceFeed} is {@code "misp-fixture"} and {@code fetchedAt} is the caller-supplied instant.
 * Tolerant defaults: the epoch-seconds {@code timestamp} is not an expiry, so {@code validUntil} is
 * always null, and {@code revoked} is always false — {@code to_ids} only marks an attribute for IDS
 * export and is not a revocation signal, so it is ignored. Entries missing {@code type} or {@code
 * value} are skipped; other missing fields are null. A malformed response is quarantined via {@link
 * QuarantineException} rather than producing partial indicators.
 *
 * <p>Tenant (ADR-0009 section 4): this fixture feed is classified as a public feed, so every
 * produced {@link Indicator} carries {@code tenantId = "global"} ({@link
 * Indicator#GLOBAL_TENANT_ID}). That is the documented exception to the default-private rule
 * elsewhere (private indicators must carry an explicit tenant; {@code ThreatIntelService} serves
 * global indicators to any tenant as a fallback only).
 */
public final class MispFixtureAdapter {

  private static final ObjectMapper MAPPER = new ObjectMapper();

  private final HttpTransport transport;

  public MispFixtureAdapter(HttpTransport transport) {
    this.transport = Objects.requireNonNull(transport, "transport must not be null");
  }

  public List<Indicator> fetchIndicators(Instant fetchedAt) {
    String response = transport.send("GET", "/attributes", null);
    JsonNode attributes = attributeArray(response);
    List<Indicator> indicators = new ArrayList<>();
    if (attributes == null) {
      return indicators;
    }
    for (JsonNode attribute : attributes) {
      Indicator indicator = toIndicator(attribute, fetchedAt);
      if (indicator != null) {
        indicators.add(indicator);
      }
    }
    return indicators;
  }

  private static Indicator toIndicator(JsonNode attribute, Instant fetchedAt) {
    if (attribute == null || !attribute.isObject()) {
      return null;
    }
    String type = stringified(attribute.get("type"));
    String value = stringified(attribute.get("value"));
    if (type == null || value == null) {
      return null;
    }
    String uuid = stringified(attribute.get("uuid"));
    return new Indicator(
        uuid == null ? null : "misp-" + uuid,
        type,
        value,
        "misp-fixture",
        uuid,
        fetchedAt,
        null,
        false,
        Indicator.GLOBAL_TENANT_ID);
  }

  private static JsonNode attributeArray(String response) {
    if (response == null) {
      throw new QuarantineException("MISP attributes response must not be null");
    }
    JsonNode root;
    try {
      root = MAPPER.readTree(response);
    } catch (JsonProcessingException e) {
      throw new QuarantineException("malformed MISP attributes response JSON", e);
    }
    if (root == null || !root.isObject()) {
      throw new QuarantineException("MISP attributes response must be a JSON object");
    }
    JsonNode attributes = root.get("Attribute");
    return attributes != null && attributes.isArray() ? attributes : null;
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
