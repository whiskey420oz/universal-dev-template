package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.PlacementConfig;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import java.util.Set;

/** Validates typed placement config before orchestration (RL06 S4-S5 gate). */
public final class ConfigValidator {

  // Stub vocabulary only; DOM-3 intent granularity and any default are decided at RL03/ADR.
  private static final Set<String> KNOWN_FAIL_MODES = Set.of("fail-open", "fail-closed");

  public List<String> validate(PlacementConfig config) {
    List<String> errors = new ArrayList<>();
    if (config == null) {
      errors.add("placement config must not be null");
      return errors;
    }
    validateSchemaVersion(config.schemaVersion(), errors);
    if (config.mtuA() != config.mtuB()) {
      errors.add(
          "peer MTU mismatch: mtuA=" + config.mtuA() + " mtuB=" + config.mtuB() + " must be equal");
    }
    validateFailMode(config.failModeIntent(), errors);
    if (isEqual(config.managementInterface(), config.peerInterfaceA())
        || isEqual(config.managementInterface(), config.peerInterfaceB())) {
      errors.add(
          "management interface collides with a peer interface: mgmt must be a separate NIC");
    }
    if (config.plaintextSecret() != null && !config.plaintextSecret().isBlank()) {
      errors.add("plaintext secret field present: secrets must come from environment only");
    }
    return errors;
  }

  private static void validateSchemaVersion(String schemaVersion, List<String> errors) {
    if (schemaVersion == null || schemaVersion.isBlank()) {
      errors.add("unsupported schemaVersion: blank (expected major 1)");
      return;
    }
    String majorPart = schemaVersion.trim().split("\\.")[0].trim();
    int major;
    try {
      major = Integer.parseInt(majorPart);
    } catch (NumberFormatException e) {
      errors.add("unsupported schemaVersion: '" + schemaVersion + "' (expected major 1)");
      return;
    }
    if (major != 1) {
      errors.add("unsupported schemaVersion: '" + schemaVersion + "' (expected major 1)");
    }
  }

  private static void validateFailMode(String failModeIntent, List<String> errors) {
    if (failModeIntent == null || failModeIntent.isBlank()) {
      errors.add("fail-mode intent is blank: explicit intent required, no default allowed");
      return;
    }
    String normalized = failModeIntent.trim().toLowerCase(Locale.ROOT);
    if (!KNOWN_FAIL_MODES.contains(normalized)) {
      errors.add(
          "unknown fail-mode intent: '"
              + failModeIntent
              + "' (stub vocabulary: fail-open, fail-closed)");
    }
  }

  private static boolean isEqual(String a, String b) {
    return a != null && b != null && a.trim().equalsIgnoreCase(b.trim());
  }
}
