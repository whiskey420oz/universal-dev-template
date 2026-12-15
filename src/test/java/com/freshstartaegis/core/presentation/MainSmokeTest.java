package com.freshstartaegis.core.presentation;

import java.io.ByteArrayOutputStream;
import java.io.PrintStream;
import java.nio.charset.StandardCharsets;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

class MainSmokeTest {

  @Test
  void mainRunsStubDemoWithoutThrowing() {
    PrintStream originalOut = System.out;
    ByteArrayOutputStream captured = new ByteArrayOutputStream();
    try {
      System.setOut(new PrintStream(captured, true, StandardCharsets.UTF_8));
      Assertions.assertDoesNotThrow(() -> Main.main(new String[0]));
    } finally {
      System.setOut(originalOut);
    }
    String output = captured.toString(StandardCharsets.UTF_8);
    Assertions.assertTrue(output.contains("disposition=INCIDENT"), output);
    Assertions.assertTrue(output.contains("state=CLOSED"), output);
  }
}
