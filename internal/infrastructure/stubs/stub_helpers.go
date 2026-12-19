package stubs

import "strings"

// stubIsBlank mirrors Java String.isBlank: empty or whitespace only.
func stubIsBlank(value string) bool {
	return strings.TrimSpace(value) == ""
}
