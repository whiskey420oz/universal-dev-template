package com.freshstartaegis.core.infrastructure.adapters.http;

import java.io.IOException;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.util.Objects;

/**
 * {@link HttpTransport} backed by the JDK {@link HttpClient} (Java 21 stdlib only).
 *
 * <p>The base URI is stripped of trailing {@code '/'} characters; relative URIs passed to {@link
 * #send} (such as {@code "/path"}) are resolved against it, while absolute {@code http://} / {@code
 * https://} URIs are used as-is. Requests time out after 10 seconds (the default client connects
 * within 5 seconds).
 *
 * <p>No checked exceptions are declared, per the {@link HttpTransport} contract: a response with
 * status {@code >= 400} raises {@link IllegalStateException} with message {@code "http <status>"},
 * an {@link IOException} is wrapped in an {@link IllegalStateException}, and an {@link
 * InterruptedException} restores the interrupt flag before being wrapped the same way.
 */
public final class JdkHttpTransport implements HttpTransport {

  private static final Duration CONNECT_TIMEOUT = Duration.ofSeconds(5);
  private static final Duration REQUEST_TIMEOUT = Duration.ofSeconds(10);

  private final String baseUri;
  private final HttpClient client;

  public JdkHttpTransport(String baseUri) {
    this(baseUri, defaultClient());
  }

  public JdkHttpTransport(String baseUri, HttpClient client) {
    if (baseUri == null || baseUri.isBlank()) {
      throw new IllegalArgumentException("baseUri must not be null or blank");
    }
    String stripped = baseUri.strip();
    while (stripped.endsWith("/")) {
      stripped = stripped.substring(0, stripped.length() - 1);
    }
    if (stripped.isEmpty()) {
      throw new IllegalArgumentException("baseUri must not be null or blank");
    }
    this.baseUri = stripped;
    this.client = Objects.requireNonNull(client, "client must not be null");
  }

  private static HttpClient defaultClient() {
    return HttpClient.newBuilder().connectTimeout(CONNECT_TIMEOUT).build();
  }

  @Override
  public String send(String method, String uri, String body) {
    if (method == null || method.isBlank()) {
      throw new IllegalArgumentException("method must not be null or blank");
    }
    if (uri == null || uri.isBlank()) {
      throw new IllegalArgumentException("uri must not be null or blank");
    }
    String resolved = resolve(uri);
    HttpRequest.BodyPublisher publisher;
    if (body != null) {
      publisher = HttpRequest.BodyPublishers.ofString(body, StandardCharsets.UTF_8);
    } else if ("GET".equalsIgnoreCase(method)) {
      publisher = HttpRequest.BodyPublishers.noBody();
    } else {
      publisher = HttpRequest.BodyPublishers.ofString("", StandardCharsets.UTF_8);
    }
    HttpRequest.Builder builder =
        HttpRequest.newBuilder(URI.create(resolved))
            .timeout(REQUEST_TIMEOUT)
            .method(method, publisher);
    if (body != null) {
      builder.header("Content-Type", "application/json");
    }
    HttpRequest request = builder.build();
    HttpResponse<String> response;
    try {
      response = client.send(request, HttpResponse.BodyHandlers.ofString(StandardCharsets.UTF_8));
    } catch (IOException e) {
      throw new IllegalStateException("http request failed: " + method + " " + resolved, e);
    } catch (InterruptedException e) {
      Thread.currentThread().interrupt();
      throw new IllegalStateException("http request interrupted: " + method + " " + resolved, e);
    }
    if (response.statusCode() >= 400) {
      throw new IllegalStateException("http " + response.statusCode());
    }
    return response.body();
  }

  private String resolve(String uri) {
    if (uri.startsWith("http://") || uri.startsWith("https://")) {
      return uri;
    }
    if (uri.startsWith("/")) {
      return baseUri + uri;
    }
    return baseUri + "/" + uri;
  }
}
