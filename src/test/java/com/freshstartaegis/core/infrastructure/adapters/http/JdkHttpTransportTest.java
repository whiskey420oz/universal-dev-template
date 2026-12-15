package com.freshstartaegis.core.infrastructure.adapters.http;

import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;
import java.io.IOException;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import org.junit.jupiter.api.AfterAll;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.Test;

// SYNTHETIC fixture, shape TBD-verify RL06
class JdkHttpTransportTest {

  private static final String ATTRIBUTES_JSON =
      "{\"Attribute\":["
          + "{\"uuid\":\"11111111-1111-1111-1111-111111111111\",\"type\":\"ip-dst\","
          + "\"value\":\"203.0.113.10\",\"timestamp\":\"1765785600\",\"to_ids\":true},"
          + "{\"uuid\":\"22222222-2222-2222-2222-222222222222\",\"type\":\"domain\","
          + "\"value\":\"example.test\",\"timestamp\":1765785600,\"to_ids\":false}"
          + "]}";

  private static final String TWO_HITS =
      "{\"hits\":{\"hits\":["
          + "{\"_source\":{\"schemaVersion\":\"0.1\",\"sourceType\":\"suricata\","
          + "\"sensorId\":\"suricata\",\"vendorEventId\":\"987654321\","
          + "\"disposition\":\"PREVENTED\",\"eventId\":\"evt-1\","
          + "\"eventTimeObserved\":\"2026-12-15T00:00:00Z\","
          + "\"eventTimeIngested\":\"2026-12-15T00:00:00Z\",\"flowId\":\"flow-1\","
          + "\"assetRef\":\"host-a\",\"ruleId\":\"2021001\",\"ruleVersion\":\"2\","
          + "\"vendorSeverityRaw\":\"1\",\"srcIp\":\"192.0.2.10\",\"dstIp\":\"198.51.113.20\","
          + "\"srcPort\":12345,\"dstPort\":443,\"protocol\":\"tcp\"}},"
          + "{\"_source\":{\"schemaVersion\":\"0.1\",\"sourceType\":\"suricata\","
          + "\"sensorId\":\"suricata\",\"vendorEventId\":\"987654322\","
          + "\"disposition\":\"DETECTED\",\"eventId\":\"evt-2\","
          + "\"eventTimeObserved\":\"2026-12-15T00:01:00Z\","
          + "\"eventTimeIngested\":\"2026-12-15T00:01:00Z\",\"flowId\":\"flow-1\","
          + "\"ruleId\":\"2021002\",\"severityRaw\":\"2\"}}"
          + "]}}";

  private static HttpServer server;
  private static ExecutorService executor;
  private static JdkHttpTransport transport;
  private static volatile String lastMethod;
  private static volatile String lastPath;
  private static volatile String lastBody;

  @BeforeAll
  static void startServer() throws IOException {
    server = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
    server.createContext("/", JdkHttpTransportTest::handle);
    executor = Executors.newSingleThreadExecutor();
    server.setExecutor(executor);
    server.start();
    transport = new JdkHttpTransport("http://127.0.0.1:" + server.getAddress().getPort());
  }

  @AfterAll
  static void stopServer() {
    if (server != null) {
      server.stop(0);
    }
    if (executor != null) {
      executor.shutdownNow();
    }
  }

  private static void handle(HttpExchange exchange) throws IOException {
    lastMethod = exchange.getRequestMethod();
    lastPath = exchange.getRequestURI().getPath();
    lastBody = new String(exchange.getRequestBody().readAllBytes(), StandardCharsets.UTF_8);
    int status;
    String contentType;
    byte[] response;
    if ("/boom".equals(lastPath)) {
      status = 500;
      contentType = "text/plain";
      response = "boom".getBytes(StandardCharsets.UTF_8);
    } else if ("/attributes".equals(lastPath)) {
      status = 200;
      contentType = "application/json";
      response = ATTRIBUTES_JSON.getBytes(StandardCharsets.UTF_8);
    } else if (lastPath != null && lastPath.contains("/_search")) {
      status = 200;
      contentType = "application/json";
      response = TWO_HITS.getBytes(StandardCharsets.UTF_8);
    } else {
      status = 200;
      contentType = "application/json";
      response = "{}".getBytes(StandardCharsets.UTF_8);
    }
    exchange.getResponseHeaders().set("Content-Type", contentType);
    exchange.sendResponseHeaders(status, response.length);
    try (OutputStream out = exchange.getResponseBody()) {
      out.write(response);
    }
  }

  @Test
  void getReturnsResponseBody() {
    String body = transport.send("GET", "/attributes", null);

    Assertions.assertEquals(ATTRIBUTES_JSON, body);
    Assertions.assertEquals("GET", lastMethod);
    Assertions.assertEquals("/attributes", lastPath);
  }

  @Test
  void putSendsBodyAndServerCapturesIt() {
    String sent = "{\"eventId\":\"evt-9\"}";

    String body = transport.send("PUT", "/aegis-tenant-a/_doc/evt-9", sent);

    Assertions.assertEquals("{}", body);
    Assertions.assertEquals("PUT", lastMethod);
    Assertions.assertEquals("/aegis-tenant-a/_doc/evt-9", lastPath);
    Assertions.assertEquals(sent, lastBody);
  }

  @Test
  void serverErrorRaisesIllegalStateMentioningStatus() {
    IllegalStateException thrown =
        Assertions.assertThrows(
            IllegalStateException.class, () -> transport.send("GET", "/boom", null));

    Assertions.assertTrue(
        thrown.getMessage() != null && thrown.getMessage().contains("500"), thrown.getMessage());
  }

  @Test
  void blankBaseUriIsRejected() {
    Assertions.assertThrows(IllegalArgumentException.class, () -> new JdkHttpTransport(null));
    Assertions.assertThrows(IllegalArgumentException.class, () -> new JdkHttpTransport(""));
    Assertions.assertThrows(IllegalArgumentException.class, () -> new JdkHttpTransport("   "));
  }

  @Test
  void nullMethodIsRejected() {
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> transport.send(null, "/attributes", null));
  }
}
