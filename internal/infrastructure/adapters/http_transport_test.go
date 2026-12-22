package adapters

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"aegis-core/internal/domain"
)

// SYNTHETIC fixture, shape TBD-verify RL06

const httpTransportAttributesJSON = `{"Attribute":[` +
	`{"uuid":"11111111-1111-1111-1111-111111111111","type":"ip-dst",` +
	`"value":"203.0.113.10","timestamp":"1765785600","to_ids":true},` +
	`{"uuid":"22222222-2222-2222-2222-222222222222","type":"domain",` +
	`"value":"example.test","timestamp":1765785600,"to_ids":false}` +
	`]}`

type recordedHTTPRequest struct {
	method      string
	path        string
	body        string
	contentType string
}

type recordingHTTPServer struct {
	server   *httptest.Server
	mu       sync.Mutex
	requests []recordedHTTPRequest
}

func newRecordingHTTPServer(t *testing.T) *recordingHTTPServer {
	t.Helper()
	recorder := &recordingHTTPServer{}
	recorder.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		recorder.mu.Lock()
		recorder.requests = append(recorder.requests, recordedHTTPRequest{
			method:      r.Method,
			path:        r.URL.Path,
			body:        string(raw),
			contentType: r.Header.Get("Content-Type"),
		})
		recorder.mu.Unlock()
		switch {
		case r.URL.Path == "/boom":
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("boom"))
		case r.URL.Path == "/attributes":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(httpTransportAttributesJSON))
		case strings.Contains(r.URL.Path, "/_search"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(loopbackTwoHitsJSON))
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte("{}"))
		}
	}))
	t.Cleanup(recorder.server.Close)
	return recorder
}

func (s *recordingHTTPServer) last(t *testing.T) recordedHTTPRequest {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.requests) == 0 {
		t.Fatalf("no HTTP requests recorded")
	}
	return s.requests[len(s.requests)-1]
}

func TestHTTPTransportGETReturnsResponseBodyWithoutBody(t *testing.T) {
	server := newRecordingHTTPServer(t)
	transport, err := NewHTTPTransport(server.server.URL)
	if err != nil {
		t.Fatalf("NewHTTPTransport() error = %v", err)
	}
	body, err := transport.Send("GET", "/attributes", nil)
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if body != httpTransportAttributesJSON {
		t.Fatalf("body = %q, want attributes JSON", body)
	}
	recorded := server.last(t)
	if recorded.method != "GET" || recorded.path != "/attributes" || recorded.body != "" {
		t.Fatalf("recorded = %+v", recorded)
	}
	if recorded.contentType != "" {
		t.Fatalf("GET with nil body Content-Type = %q, want empty", recorded.contentType)
	}
}

func TestHTTPTransportPUTSendsBodyAndServerCapturesIt(t *testing.T) {
	server := newRecordingHTTPServer(t)
	transport, err := NewHTTPTransport(server.server.URL)
	if err != nil {
		t.Fatalf("NewHTTPTransport() error = %v", err)
	}
	sent := `{"eventId":"evt-9"}`
	body, err := transport.Send("PUT", "/aegis-tenant-a/_doc/evt-9", &sent)
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if body != "{}" {
		t.Fatalf("body = %q, want {}", body)
	}
	recorded := server.last(t)
	if recorded.method != "PUT" || recorded.path != "/aegis-tenant-a/_doc/evt-9" || recorded.body != sent {
		t.Fatalf("recorded = %+v", recorded)
	}
	if recorded.contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", recorded.contentType)
	}
}

func TestHTTPTransportServerErrorRaisesStateErrorMentioningStatus(t *testing.T) {
	server := newRecordingHTTPServer(t)
	transport, err := NewHTTPTransport(server.server.URL)
	if err != nil {
		t.Fatalf("NewHTTPTransport() error = %v", err)
	}
	_, err = transport.Send("GET", "/boom", nil)
	if err == nil {
		t.Fatalf("Send(/boom) error = nil, want state error")
	}
	if !domain.IsStateError(err) || !strings.Contains(err.Error(), "500") {
		t.Fatalf("Send(/boom) error = %v, want StateError mentioning 500", err)
	}
}

func TestHTTPTransportBlankBaseURIAndRequestParametersAreRejected(t *testing.T) {
	for _, candidate := range []string{"", "   ", "/", "///"} {
		if _, err := NewHTTPTransport(candidate); !domain.IsValidationError(err) {
			t.Fatalf("NewHTTPTransport(%q) error = %v, want ValidationError", candidate, err)
		}
	}
	transport, err := NewHTTPTransport("http://127.0.0.1:1")
	if err != nil {
		t.Fatalf("NewHTTPTransport() error = %v", err)
	}
	if _, err := transport.Send("", "/attributes", nil); !domain.IsValidationError(err) ||
		err.Error() != "method must not be null or blank" {
		t.Fatalf("blank method error = %v", err)
	}
	if _, err := transport.Send("   ", "/attributes", nil); !domain.IsValidationError(err) ||
		err.Error() != "method must not be null or blank" {
		t.Fatalf("whitespace method error = %v", err)
	}
	if _, err := transport.Send("GET", "", nil); !domain.IsValidationError(err) ||
		err.Error() != "uri must not be null or blank" {
		t.Fatalf("blank uri error = %v", err)
	}
	if _, err := transport.Send("GET", "   ", nil); !domain.IsValidationError(err) ||
		err.Error() != "uri must not be null or blank" {
		t.Fatalf("whitespace uri error = %v", err)
	}
}

func TestHTTPTransportResolvesTrailingSlashRelativeAndAbsoluteURIs(t *testing.T) {
	server := newRecordingHTTPServer(t)
	transport, err := NewHTTPTransport("  " + server.server.URL + "///  ")
	if err != nil {
		t.Fatalf("NewHTTPTransport() error = %v", err)
	}
	if _, err := transport.Send("GET", "attributes", nil); err != nil {
		t.Fatalf("relative Send() error = %v", err)
	}
	if recorded := server.last(t); recorded.path != "/attributes" {
		t.Fatalf("relative path = %q", recorded.path)
	}
	if _, err := transport.Send("GET", "/attributes", nil); err != nil {
		t.Fatalf("absolute-path Send() error = %v", err)
	}
	if recorded := server.last(t); recorded.path != "/attributes" {
		t.Fatalf("absolute-path path = %q", recorded.path)
	}
	if _, err := transport.Send("GET", server.server.URL+"/attributes", nil); err != nil {
		t.Fatalf("absolute-URI Send() error = %v", err)
	}
	if recorded := server.last(t); recorded.path != "/attributes" {
		t.Fatalf("absolute-URI path = %q", recorded.path)
	}
}

func TestHTTPTransportNetworkFailureReturnsStateErrorNamingMethodAndURI(t *testing.T) {
	transport, err := NewHTTPTransport("http://127.0.0.1:1")
	if err != nil {
		t.Fatalf("NewHTTPTransport() error = %v", err)
	}
	_, err = transport.Send("GET", "/attributes", nil)
	if !domain.IsStateError(err) || !strings.Contains(err.Error(), "http request failed: GET http://127.0.0.1:1/attributes") {
		t.Fatalf("Send() error = %v, want StateError naming method and resolved URI", err)
	}
}
