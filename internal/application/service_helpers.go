package application

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"aegis-core/internal/domain"
)

// blankToNull maps a blank Go string (which collapses Java null and blank) to
// the empty string used as the Go null representation throughout the M2
// services.
func blankToNull(value string) string {
	if isBlank(value) {
		return ""
	}
	return value
}

// requireNonBlank returns a ValidationError matching the Java
// IllegalArgumentException message when value is null/blank.
func requireNonBlank(value, fieldName string) error {
	if isBlank(value) {
		return domain.NewValidationError("%s must not be null or blank", fieldName)
	}
	return nil
}

// formatStateSet formats allowed states like Java EnumSet.toString:
// "[A, B]" in the supplied (declaration) order.
func formatStateSet(states []string) string {
	return "[" + strings.Join(states, ", ") + "]"
}

func sha256HexBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func sha256HexText(text string) string {
	return sha256HexBytes([]byte(text))
}

// copyStringSlice returns a non-nil defensive copy of values.
func copyStringSlice(values []string) []string {
	copied := make([]string, len(values))
	copy(copied, values)
	return copied
}
