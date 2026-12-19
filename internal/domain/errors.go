package domain

import (
	"errors"
	"fmt"
)

// ValidationError maps Java IllegalArgumentException: invalid caller input,
// a failed field check, an unknown lookup target, or a duplicate/conflict
// (RULES C10). Messages keep parity with the Java services.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

// NewValidationError builds a validation error with a formatted message.
func NewValidationError(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}

// IsValidationError reports whether err is (or wraps) a ValidationError.
func IsValidationError(err error) bool {
	var target *ValidationError
	return errors.As(err, &target)
}

// StateError maps Java IllegalStateException: a denied authorization gate,
// an illegal lifecycle transition, or an expired/revoked session state
// (RULES C10). Messages keep parity with the Java services.
type StateError struct {
	Message string
}

func (e *StateError) Error() string { return e.Message }

// NewStateError builds a state error with a formatted message.
func NewStateError(format string, args ...any) error {
	return &StateError{Message: fmt.Sprintf(format, args...)}
}

// IsStateError reports whether err is (or wraps) a StateError.
func IsStateError(err error) bool {
	var target *StateError
	return errors.As(err, &target)
}
