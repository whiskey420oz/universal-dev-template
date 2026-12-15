package com.freshstartaegis.core.presentation;

import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

class MainSmokeTest {

  @Test
  void mainRunsStubDemoWithoutThrowing() {
    Assertions.assertDoesNotThrow(() -> Main.main(new String[0]));
  }
}
