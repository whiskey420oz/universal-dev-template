package com.freshstartaegis.core.infrastructure.adapters.http;

/**
 * Minimal HTTP transport port used by the fixture adapters.
 *
 * <p>Declares no checked exceptions: test fakes implement it directly, and a real HTTP
 * implementation is deferred (no production backend is wired yet). {@code body} is nullable —
 * callers pass null for bodyless requests such as GET.
 */
public interface HttpTransport {

  String send(String method, String uri, String body);
}
