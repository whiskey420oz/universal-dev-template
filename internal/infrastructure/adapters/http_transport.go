package adapters

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"aegis-core/internal/domain"
)

const (
	httpConnectTimeout = 5 * time.Second
	httpRequestTimeout = 10 * time.Second
)

// HTTPTransport is the net/http-backed HTTPTransport port (port of Java
// JdkHttpTransport; Go stdlib only).
//
// The base URI is stripped of trailing '/' characters; relative URIs passed to
// Send (such as "/path") are resolved against it, while absolute http:// /
// https:// URIs are used as-is. Requests time out after 10 seconds and
// connections after 5 seconds.
//
// A response with status >= 400 returns StateError("http <status>"), and a
// transport failure returns StateError("http request failed: <METHOD>
// <resolved>"). Content-Type application/json is sent only when body is
// non-nil.
type HTTPTransport struct {
	baseURI string
	client  *http.Client
}

// NewHTTPTransport validates baseURI and builds the transport.
func NewHTTPTransport(baseURI string) (*HTTPTransport, error) {
	if strings.TrimSpace(baseURI) == "" {
		return nil, domain.NewValidationError("baseUri must not be null or blank")
	}
	stripped := strings.TrimSpace(baseURI)
	for strings.HasSuffix(stripped, "/") {
		stripped = stripped[:len(stripped)-1]
	}
	if stripped == "" {
		return nil, domain.NewValidationError("baseUri must not be null or blank")
	}
	dialer := &net.Dialer{Timeout: httpConnectTimeout}
	client := &http.Client{
		Timeout: httpRequestTimeout,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
				return dialer.DialContext(ctx, network, address)
			},
		},
	}
	return &HTTPTransport{baseURI: stripped, client: client}, nil
}

// Send performs one HTTP request through the transport and returns the
// response body verbatim for a status below 400.
func (t *HTTPTransport) Send(method, uri string, body *string) (string, error) {
	if strings.TrimSpace(method) == "" {
		return "", domain.NewValidationError("method must not be null or blank")
	}
	if strings.TrimSpace(uri) == "" {
		return "", domain.NewValidationError("uri must not be null or blank")
	}
	resolved := t.resolve(uri)
	var reader io.Reader
	if body != nil {
		reader = strings.NewReader(*body)
	} else if !strings.EqualFold(method, "GET") {
		reader = strings.NewReader("")
	}
	request, err := http.NewRequest(method, resolved, reader)
	if err != nil {
		return "", domain.NewValidationError("invalid http request: %s %s", method, resolved)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := t.client.Do(request)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return "", domain.NewStateError("http request interrupted: %s %s", method, resolved)
		}
		return "", domain.NewStateError("http request failed: %s %s", method, resolved)
	}
	defer func() { _ = response.Body.Close() }()
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return "", domain.NewStateError("http request failed: %s %s", method, resolved)
	}
	if response.StatusCode >= 400 {
		return "", domain.NewStateError("http %d", response.StatusCode)
	}
	return string(responseBody), nil
}

func (t *HTTPTransport) resolve(uri string) string {
	if strings.HasPrefix(uri, "http://") || strings.HasPrefix(uri, "https://") {
		return uri
	}
	if strings.HasPrefix(uri, "/") {
		return t.baseURI + uri
	}
	return t.baseURI + "/" + uri
}
