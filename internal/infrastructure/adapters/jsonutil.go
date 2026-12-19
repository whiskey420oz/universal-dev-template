package adapters

import (
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
)

// errNotJSONObject distinguishes a well-formed non-object JSON value (or an
// empty/blank line, which Jackson readTree turns into a missing node) from
// malformed JSON, so parsers can keep the Java quarantine messages.
var errNotJSONObject = errors.New("JSON value is not an object")

// readJSONObject decodes exactly one JSON object from line using json.Number
// so numeric values keep their original text (port of Jackson readTree object
// handling). Malformed JSON, trailing tokens, and non-object lines fail.
func readJSONObject(line string) (map[string]any, error) {
	if strings.TrimSpace(line) == "" {
		return nil, errNotJSONObject
	}
	decoder := json.NewDecoder(strings.NewReader(line))
	decoder.UseNumber()
	var root any
	if err := decoder.Decode(&root); err != nil {
		return nil, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("trailing JSON content")
		}
		return nil, err
	}
	object, ok := root.(map[string]any)
	if !ok {
		return nil, errNotJSONObject
	}
	return object, nil
}

// objectOrNil returns the value as a JSON object when it is one, else nil.
func objectOrNil(node any) map[string]any {
	if object, ok := node.(map[string]any); ok {
		return object
	}
	return nil
}

// stringified mirrors the Java parser helper: null/missing -> absent; textual
// values are returned verbatim unless blank; numbers and booleans are
// stringified from their original JSON text; arrays/objects are absent.
func stringified(node any) (string, bool) {
	switch value := node.(type) {
	case nil:
		return "", false
	case string:
		if strings.TrimSpace(value) == "" {
			return "", false
		}
		return value, true
	case json.Number:
		return value.String(), true
	case bool:
		if value {
			return "true", true
		}
		return "false", true
	default:
		return "", false
	}
}

// portOrNil mirrors the Java parser helper: numbers are truncated to a
// 32-bit int, non-blank textual integers in 32-bit range parse, everything
// else is absent.
func portOrNil(node any) (*int, bool) {
	switch value := node.(type) {
	case nil:
		return nil, false
	case json.Number:
		text := value.String()
		if n, err := strconv.ParseInt(text, 10, 64); err == nil {
			truncated := int(int32(n))
			return &truncated, true
		}
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, false
		}
		truncated := int(int32(f))
		return &truncated, true
	case string:
		if strings.TrimSpace(value) == "" {
			return nil, false
		}
		n, err := strconv.ParseInt(strings.TrimSpace(value), 10, 32)
		if err != nil {
			return nil, false
		}
		port := int(n)
		return &port, true
	default:
		return nil, false
	}
}

func fieldString(object map[string]any, field string) (string, bool) {
	if object == nil {
		return "", false
	}
	return stringified(object[field])
}

// fieldTextual returns a non-blank JSON string field verbatim (numbers and
// booleans are not accepted), mirroring Jackson's isTextual checks for
// timestamps. Callers trim when Java trims.
func fieldTextual(object map[string]any, field string) (string, bool) {
	if object == nil {
		return "", false
	}
	value, ok := object[field].(string)
	if !ok || strings.TrimSpace(value) == "" {
		return "", false
	}
	return value, true
}

func fieldPort(object map[string]any, field string) (*int, bool) {
	if object == nil {
		return nil, false
	}
	return portOrNil(object[field])
}
