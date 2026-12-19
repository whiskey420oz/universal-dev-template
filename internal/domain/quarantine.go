package domain

import (
	"errors"
	"fmt"
)

// QuarantineError signals that an input event is malformed and must be
// quarantined rather than producing a partial NormalizedEvent (RL04 section 2,
// port of QuarantineException). Callers handle it explicitly by counting the
// line as quarantined; it is never a crash or silent drop.
type QuarantineError struct {
	Message string
	Cause   error
}

func (e *QuarantineError) Error() string {
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}
	return e.Message
}

func (e *QuarantineError) Unwrap() error { return e.Cause }

// NewQuarantine builds a quarantine error with a formatted message.
func NewQuarantine(format string, args ...any) *QuarantineError {
	return &QuarantineError{Message: fmt.Sprintf(format, args...)}
}

// QuarantineWrap builds a quarantine error preserving the underlying cause.
func QuarantineWrap(cause error, format string, args ...any) *QuarantineError {
	return &QuarantineError{Message: fmt.Sprintf(format, args...), Cause: cause}
}

// IsQuarantine reports whether err is (or wraps) a QuarantineError.
func IsQuarantine(err error) bool {
	var q *QuarantineError
	return errors.As(err, &q)
}
