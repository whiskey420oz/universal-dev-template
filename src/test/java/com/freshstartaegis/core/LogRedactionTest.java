package com.freshstartaegis.core;

import com.freshstartaegis.core.application.LogRedactionService;
import com.freshstartaegis.core.domain.LogLevel;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

/**
 * ST-4 canary redaction (RL05 section 7; RULES S4): synthetic canaries planted in inputs, messages,
 * and attributes must appear nowhere in redacted output or logged lines, while benign text is
 * preserved.
 */
class LogRedactionTest {

  private static final String CANARY = "CANARY-SECRET-12345";
  private static final String CANARY_TOKEN = "CANARYTOKEN999";

  @Test
  void keyValuePasswordCanaryIsRedactedAndBenignTextPreserved() {
    LogRedactionService service = new LogRedactionService();

    String redacted = service.redact("login failed password=" + CANARY + " user=admin");

    Assertions.assertFalse(redacted.contains(CANARY));
    Assertions.assertTrue(redacted.contains("password=REDACTED"));
    Assertions.assertTrue(redacted.contains("login failed"));
    Assertions.assertTrue(redacted.contains("user=admin"));
    Assertions.assertEquals("password=REDACTED", service.redact("password=\"" + CANARY + "\""));
  }

  @Test
  void jsonTokenCanaryIsRedacted() {
    LogRedactionService service = new LogRedactionService();

    String redacted = service.redact("{\"token\" : \"" + CANARY_TOKEN + "\", \"user\": \"admin\"}");

    Assertions.assertFalse(redacted.contains(CANARY_TOKEN));
    Assertions.assertTrue(redacted.contains("\"token\":\"REDACTED\""));
    Assertions.assertTrue(redacted.contains("\"admin\""));
  }

  @Test
  void authorizationBearerCanaryIsRedacted() {
    LogRedactionService service = new LogRedactionService();

    String redacted = service.redact("Authorization: Bearer " + CANARY_TOKEN);

    Assertions.assertEquals("Authorization: Bearer REDACTED", redacted);
    Assertions.assertFalse(redacted.contains(CANARY_TOKEN));
    Assertions.assertEquals("Bearer REDACTED", service.redact("bearer " + CANARY_TOKEN));
  }

  @Test
  void sensitiveKeysAreMatchedCaseInsensitively() {
    LogRedactionService service = new LogRedactionService();

    String redacted = service.redact("Password=" + CANARY + " TOKEN: " + CANARY_TOKEN);

    Assertions.assertFalse(redacted.contains(CANARY));
    Assertions.assertFalse(redacted.contains(CANARY_TOKEN));
    Assertions.assertTrue(redacted.contains("Password=REDACTED"));
    Assertions.assertTrue(redacted.contains("TOKEN: REDACTED"));
  }

  @Test
  void attributesMapSensitiveValueIsRedactedAndBenignValuePreserved() {
    LogRedactionService service = new LogRedactionService();
    Map<String, String> attributes = new LinkedHashMap<>();
    attributes.put("password", CANARY);
    attributes.put("user", "admin");

    String line = service.log(LogLevel.INFO, "login", attributes);

    Assertions.assertEquals("INFO login password=REDACTED user=admin", line);
    Assertions.assertFalse(line.contains(CANARY));
    Assertions.assertTrue(line.contains("REDACTED"));
    Assertions.assertTrue(line.contains("admin"));
  }

  @Test
  void combinedMessageAndAttributesLeaveNoCanaryInSink() {
    LogRedactionService service = new LogRedactionService();

    service.log(
        LogLevel.INFO, "password=" + CANARY, Map.of("token", CANARY_TOKEN, "action", "login"));
    service.log(LogLevel.ERROR, "Authorization: Bearer " + CANARY_TOKEN + " secret=" + CANARY);
    service.log(LogLevel.WARN, "{\"api_key\":\"" + CANARY + "\"}");

    String joined = String.join("\n", service.lines());
    Assertions.assertFalse(joined.contains(CANARY));
    Assertions.assertFalse(joined.contains(CANARY_TOKEN));
    Assertions.assertTrue(joined.contains("REDACTED"));
  }

  @Test
  void benignMessageIsUnchangedExactly() {
    LogRedactionService service = new LogRedactionService();

    Assertions.assertEquals(
        "service started port=8080", service.redact("service started port=8080"));
    Assertions.assertEquals(
        "INFO service started port=8080", service.log(LogLevel.INFO, "service started port=8080"));
  }

  @Test
  void nullHandlingForRedactLogLevelAttributesAndMessage() {
    LogRedactionService service = new LogRedactionService();

    Assertions.assertEquals("", service.redact(null));
    Assertions.assertThrows(IllegalArgumentException.class, () -> service.log(null, "message"));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.log(null, "message", Map.of()));

    String line = service.log(LogLevel.INFO, "message", null);

    Assertions.assertEquals("INFO message", line);
    Assertions.assertEquals(List.of("INFO message"), service.lines());
    Assertions.assertEquals("INFO ", service.log(LogLevel.INFO, null, null));
  }

  @Test
  void apiKeyUnderscoreVariantIsRedacted() {
    LogRedactionService service = new LogRedactionService();

    String redacted = service.redact("api_key=" + CANARY);

    Assertions.assertFalse(redacted.contains(CANARY));
    Assertions.assertTrue(redacted.contains("api_key=REDACTED"));
    Assertions.assertTrue(service.redact("api-key=" + CANARY).contains("api-key=REDACTED"));
    Assertions.assertTrue(service.redact("apikey=" + CANARY).contains("apikey=REDACTED"));
  }

  @Test
  void linesReturnsUnmodifiableSnapshotCopy() {
    LogRedactionService service = new LogRedactionService();
    service.log(LogLevel.INFO, "first");

    List<String> snapshot = service.lines();
    service.log(LogLevel.INFO, "second");

    Assertions.assertEquals(List.of("INFO first"), snapshot);
    Assertions.assertEquals(List.of("INFO first", "INFO second"), service.lines());
    Assertions.assertThrows(UnsupportedOperationException.class, () -> snapshot.add("INFO forged"));
  }
}
