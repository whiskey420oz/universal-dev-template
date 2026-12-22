package domain

// HTTPTransport is the minimal HTTP transport port used by the outbox, signed
// policy pull and fixture adapters (port of the Java infrastructure.adapters.
// http.HttpTransport).
//
// The port lives in the domain layer so application services depend only on
// domain abstractions (RULES A2, A3); the concrete net/http implementation
// lives in internal/infrastructure/adapters. Body is a *string so a nil body
// represents Java's null body (bodyless GET requests) distinctly from a
// non-nil empty body. Send returns the response body verbatim on a status
// below 400 and a typed error on any transport failure or HTTP error status.
type HTTPTransport interface {
	Send(method, uri string, body *string) (string, error)
}
