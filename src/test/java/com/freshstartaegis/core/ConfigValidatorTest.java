package com.freshstartaegis.core;

import com.freshstartaegis.core.application.ConfigValidator;
import com.freshstartaegis.core.domain.PlacementConfig;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

class ConfigValidatorTest {

  private final ConfigValidator validator = new ConfigValidator();

  @Test
  void validConfigPasses() {
    List<String> errors = validator.validate(config(1500, "eth0", "fail-closed", null));
    Assertions.assertTrue(errors.isEmpty(), "expected no errors but got: " + errors);
  }

  @Test
  void mtuMismatchIsRejected() {
    List<String> errors = validator.validate(config(9000, "eth0", "fail-closed", null));
    Assertions.assertTrue(
        errors.stream().anyMatch(e -> e.contains("MTU")), "expected MTU error but got: " + errors);
  }

  @Test
  void blankFailModeIsRejected() {
    List<String> errors = validator.validate(config(1500, "eth0", "", null));
    Assertions.assertTrue(
        errors.stream().anyMatch(e -> e.contains("fail-mode")),
        "expected fail-mode error but got: " + errors);
  }

  @Test
  void mgmtCollisionWithPeerIsRejected() {
    List<String> errors = validator.validate(config(1500, "eth1", "fail-closed", null));
    Assertions.assertTrue(
        errors.stream().anyMatch(e -> e.contains("management")),
        "expected management collision error but got: " + errors);
  }

  @Test
  void plaintextSecretPresentIsRejected() {
    List<String> errors =
        validator.validate(config(1500, "eth0", "fail-closed", "inline-plaintext-test-value"));
    Assertions.assertTrue(
        errors.stream().anyMatch(e -> e.contains("plaintext secret")),
        "expected plaintext secret error but got: " + errors);
  }

  private static PlacementConfig config(
      int mtuB, String managementInterface, String failModeIntent, String plaintextSecret) {
    return new PlacementConfig(
        "1.0", "eth1", "eth2", 1500, mtuB, managementInterface, failModeIntent, plaintextSecret);
  }
}
