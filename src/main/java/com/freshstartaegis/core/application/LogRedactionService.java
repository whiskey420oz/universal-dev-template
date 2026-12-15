package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.LogLevel;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Set;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * Redacting logger implementing canary redaction (RL05 section 7, ST-4; RULES S4: never log
 * secrets, tokens, passwords, or session data; redact by default).
 *
 * <p>{@link #redact(String)} recognises only the documented shapes, matched case-insensitively
 * against the whole captured key (so a benign key such as {@code port} is untouched):
 *
 * <ul>
 *   <li>JSON style {@code "key" : "value"} for a sensitive key becomes {@code "key":"REDACTED"},
 *       preserving the key text as matched.
 *   <li>{@code key=value} and {@code key: value} for a sensitive key become {@code key=REDACTED} or
 *       {@code key: REDACTED}: the matched key and separator character ({@code =} or {@code :}) are
 *       preserved, surrounding whitespace is normalised ({@code =} gets no space, {@code :} gets
 *       one space), and any surrounding quotes on the value are stripped. An unquoted value is a
 *       run of characters other than whitespace, comma, closing brace, or quote; a quoted value is
 *       consumed whole.
 *   <li>{@code Bearer <token>} (the {@code bearer} scheme matched case-insensitively) becomes
 *       {@code Bearer REDACTED}. Bearer redaction runs first so that a composite such as {@code
 *       Authorization: Bearer <token>} keeps its {@code Bearer REDACTED} value instead of
 *       truncating the value at the first space.
 * </ul>
 *
 * <p>A bare secret in free text with no sensitive key, {@code =}/{@code :} separator, JSON framing,
 * or {@code Bearer} scheme is not detectable by shape and is therefore <em>not</em> redacted;
 * callers must not log such values (or must pass them under a sensitive attribute key, see {@link
 * #log(LogLevel, String, Map)}). This class is the ST-4 canary guarantee for the recognised shapes
 * only, not a general secret scanner.
 *
 * <p>Lines are appended to an in-memory sink for inspection in tests and stubs; no production log
 * destination is wired here.
 */
public final class LogRedactionService {

  private static final String REDACTED = "REDACTED";
  private static final String BEARER_REDACTED = "Bearer REDACTED";

  /** Sensitive field names, lowercase; keys are matched case-insensitively as whole tokens. */
  private static final Set<String> SENSITIVE_KEYS =
      Set.of(
          "password",
          "passwd",
          "pwd",
          "token",
          "secret",
          "apikey",
          "api_key",
          "api-key",
          "authorization",
          "credential",
          "credentials",
          "session",
          "sessionid",
          "session_id",
          "session-id",
          "cookie",
          "privatekey",
          "private_key");

  private static final String KEY_TOKEN = "[A-Za-z0-9_\\-]+";

  private static final Pattern JSON_PATTERN =
      Pattern.compile("\"(" + KEY_TOKEN + ")\"\\s*:\\s*\"[^\"]*\"");

  private static final Pattern BEARER_PATTERN = Pattern.compile("(?i)\\bBearer[ \\t]+[^\\s,}\"]+");

  private static final Pattern KEY_VALUE_PATTERN =
      Pattern.compile(
          "("
              + KEY_TOKEN
              + ")(\\s*[:=]\\s*)((?i:Bearer[ \\t]+[^\\s,}\"]+)|\"[^\"]*\"|'[^']*'|[^\\s,}\"]+)");

  private final List<String> sink = new ArrayList<>();

  /**
   * Returns {@code text} with recognised sensitive values replaced by {@code REDACTED}; {@code
   * null} becomes {@code ""} and benign text is returned unchanged. See the class documentation for
   * the recognised shapes and their exact output forms.
   */
  public static String redact(String text) {
    if (text == null) {
      return "";
    }
    String result = redactBearer(text);
    result = redactJson(result);
    result = redactKeyValue(result);
    return result;
  }

  /**
   * Builds {@code LEVEL + " " + redact(message)}, appends {@code " key=value"} for each attribute
   * in the map's iteration order, stores the line in the sink, and returns it.
   *
   * <p>Attribute keys are field names and are printed as supplied. If a key itself (trimmed,
   * case-insensitively) is a sensitive key, its value is printed as {@code REDACTED} regardless of
   * its content, so a bare secret passed under a sensitive key cannot leak; other values are passed
   * through {@link #redact(String)}. A {@code null} level raises {@link IllegalArgumentException};
   * a {@code null} message is treated as {@code ""} and {@code null} attributes as empty. A {@code
   * null} attribute key is treated as {@code ""} and a {@code null} attribute value as {@code ""}
   * (or {@code REDACTED} under a sensitive key).
   */
  public String log(LogLevel level, String message, Map<String, String> attributes) {
    if (level == null) {
      throw new IllegalArgumentException("level must not be null");
    }
    StringBuilder line = new StringBuilder();
    line.append(level.name()).append(' ').append(redact(message));
    if (attributes != null) {
      for (Map.Entry<String, String> attribute : attributes.entrySet()) {
        String key = attribute.getKey() == null ? "" : attribute.getKey();
        String value = isSensitiveKey(key) ? REDACTED : redact(attribute.getValue());
        line.append(' ').append(key).append('=').append(value);
      }
    }
    String result = line.toString();
    sink.add(result);
    return result;
  }

  /** Convenience form of {@link #log(LogLevel, String, Map)} with no attributes. */
  public String log(LogLevel level, String message) {
    return log(level, message, Map.of());
  }

  /** Returns an unmodifiable snapshot copy of the lines logged so far, in logging order. */
  public List<String> lines() {
    return List.copyOf(sink);
  }

  private static String redactBearer(String text) {
    Matcher matcher = BEARER_PATTERN.matcher(text);
    StringBuilder result = new StringBuilder();
    while (matcher.find()) {
      matcher.appendReplacement(result, Matcher.quoteReplacement(BEARER_REDACTED));
    }
    matcher.appendTail(result);
    return result.toString();
  }

  private static String redactJson(String text) {
    Matcher matcher = JSON_PATTERN.matcher(text);
    StringBuilder result = new StringBuilder();
    while (matcher.find()) {
      String key = matcher.group(1);
      String replacement =
          isSensitiveKey(key) ? "\"" + key + "\":\"" + REDACTED + "\"" : matcher.group();
      matcher.appendReplacement(result, Matcher.quoteReplacement(replacement));
    }
    matcher.appendTail(result);
    return result.toString();
  }

  private static String redactKeyValue(String text) {
    Matcher matcher = KEY_VALUE_PATTERN.matcher(text);
    StringBuilder result = new StringBuilder();
    while (matcher.find()) {
      String key = matcher.group(1);
      String replacement = matcher.group();
      if (isSensitiveKey(key)) {
        String separator = matcher.group(2).contains(":") ? ": " : "=";
        String value = isBearerValue(matcher.group(3)) ? BEARER_REDACTED : REDACTED;
        replacement = key + separator + value;
      }
      matcher.appendReplacement(result, Matcher.quoteReplacement(replacement));
    }
    matcher.appendTail(result);
    return result.toString();
  }

  private static boolean isBearerValue(String value) {
    String unquoted = value;
    if (value.length() >= 2
        && ((value.charAt(0) == '"' && value.charAt(value.length() - 1) == '"')
            || (value.charAt(0) == '\'' && value.charAt(value.length() - 1) == '\''))) {
      unquoted = value.substring(1, value.length() - 1);
    }
    return unquoted.length() > 7
        && unquoted.regionMatches(true, 0, "Bearer", 0, 6)
        && Character.isWhitespace(unquoted.charAt(6));
  }

  private static boolean isSensitiveKey(String key) {
    return key != null && SENSITIVE_KEYS.contains(key.trim().toLowerCase(Locale.ROOT));
  }
}
