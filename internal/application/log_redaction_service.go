package application

import (
	"regexp"
	"strings"
	"unicode"

	"aegis-core/internal/domain"
)

const (
	redactedMarker       = "REDACTED"
	bearerRedactedMarker = "Bearer REDACTED"
)

// LogAttribute is one ordered log attribute key/value pair. A slice of
// LogAttribute preserves insertion order, mirroring the iteration order of the
// Java LinkedHashMap used by the canary tests.
type LogAttribute struct {
	Key   string
	Value string
}

var sensitiveKeys = map[string]struct{}{
	"password":      {},
	"passwd":        {},
	"pwd":           {},
	"token":         {},
	"secret":        {},
	"apikey":        {},
	"api_key":       {},
	"api-key":       {},
	"authorization": {},
	"credential":    {},
	"credentials":   {},
	"session":       {},
	"sessionid":     {},
	"session_id":    {},
	"session-id":    {},
	"cookie":        {},
	"privatekey":    {},
	"private_key":   {},
}

const keyTokenPattern = `[A-Za-z0-9_\-]+`

var (
	bearerPattern   = regexp.MustCompile(`(?i)\bBearer[ \t]+[^\s,}"]+`)
	jsonPattern     = regexp.MustCompile(`"(` + keyTokenPattern + `)"\s*:\s*"[^"]*"`)
	keyValuePattern = regexp.MustCompile(
		`(` + keyTokenPattern + `)(\s*[:=]\s*)((?i:Bearer[ \t]+[^\s,}"]+)|"[^"]*"|'[^']*'|[^\s,}"]+)`)
)

// LogRedactionService is the redacting logger implementing canary redaction
// (RL05 section 7, ST-4; RULES S4: never log secrets, tokens, passwords, or
// session data; redact by default).
//
// Redact recognises only the documented shapes, matched case-insensitively
// against the whole captured key (so a benign key such as port is untouched):
//
//   - JSON style "key" : "value" for a sensitive key becomes "key":"REDACTED",
//     preserving the key text as matched.
//   - key=value and key: value for a sensitive key become key=REDACTED or
//     key: REDACTED: the matched key and separator character (= or :) are
//     preserved, surrounding whitespace is normalised (= gets no space, : gets
//     one space), and any surrounding quotes on the value are stripped. An
//     unquoted value is a run of characters other than whitespace, comma,
//     closing brace, or quote; a quoted value is consumed whole.
//   - Bearer <token> (the bearer scheme matched case-insensitively) becomes
//     Bearer REDACTED. Bearer redaction runs first so that a composite such as
//     Authorization: Bearer <token> keeps its Bearer REDACTED value instead
//     of truncating the value at the first space.
//
// A bare secret in free text with no sensitive key, =/: separator, JSON
// framing, or Bearer scheme is not detectable by shape and is therefore not
// redacted; callers must not log such values (or must pass them under a
// sensitive attribute key, see Log). This class is the ST-4 canary guarantee
// for the recognised shapes only, not a general secret scanner.
//
// Lines are appended to an in-memory sink for inspection in tests and stubs;
// no production log destination is wired here.
type LogRedactionService struct {
	sink []string
}

// NewLogRedactionService builds an empty redacting logger.
func NewLogRedactionService() *LogRedactionService {
	return &LogRedactionService{sink: make([]string, 0)}
}

// Redact returns text with recognised sensitive values replaced by REDACTED;
// a blank (null) text becomes "" and benign text is returned unchanged.
func (s *LogRedactionService) Redact(text string) string {
	return Redact(text)
}

// Redact returns text with recognised sensitive values replaced by REDACTED;
// a blank (null) text becomes "" and benign text is returned unchanged.
func Redact(text string) string {
	if text == "" {
		return ""
	}
	result := redactBearer(text)
	result = redactJSON(result)
	result = redactKeyValue(result)
	return result
}

func redactBearer(text string) string {
	return bearerPattern.ReplaceAllString(text, bearerRedactedMarker)
}

func redactJSON(text string) string {
	matches := jsonPattern.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return text
	}
	var builder strings.Builder
	last := 0
	for _, match := range matches {
		builder.WriteString(text[last:match[0]])
		key := text[match[2]:match[3]]
		if isSensitiveKey(key) {
			builder.WriteString(`"` + key + `":"` + redactedMarker + `"`)
		} else {
			builder.WriteString(text[match[0]:match[1]])
		}
		last = match[1]
	}
	builder.WriteString(text[last:])
	return builder.String()
}

func redactKeyValue(text string) string {
	matches := keyValuePattern.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return text
	}
	var builder strings.Builder
	last := 0
	for _, match := range matches {
		builder.WriteString(text[last:match[0]])
		key := text[match[2]:match[3]]
		if isSensitiveKey(key) {
			separatorRaw := text[match[4]:match[5]]
			separator := "="
			if strings.Contains(separatorRaw, ":") {
				separator = ": "
			}
			value := text[match[6]:match[7]]
			replacement := redactedMarker
			if isBearerValue(value) {
				replacement = bearerRedactedMarker
			}
			builder.WriteString(key + separator + replacement)
		} else {
			builder.WriteString(text[match[0]:match[1]])
		}
		last = match[1]
	}
	builder.WriteString(text[last:])
	return builder.String()
}

func isBearerValue(value string) bool {
	unquoted := value
	if len(value) >= 2 &&
		((value[0] == '"' && value[len(value)-1] == '"') ||
			(value[0] == '\'' && value[len(value)-1] == '\'')) {
		unquoted = value[1 : len(value)-1]
	}
	runes := []rune(unquoted)
	if len(unquoted) <= 7 || len(runes) <= 6 {
		return false
	}
	if !strings.EqualFold(string(runes[:6]), "Bearer") {
		return false
	}
	return unicode.IsSpace(runes[6])
}

func isSensitiveKey(key string) bool {
	_, ok := sensitiveKeys[strings.ToLower(strings.TrimSpace(key))]
	return ok
}

// Log builds LEVEL + " " + Redact(message), appends " key=value" for each
// attribute in order, stores the line in the sink, and returns it.
//
// Attribute keys are field names and are printed as supplied. If a key itself
// (trimmed, case-insensitively) is a sensitive key, its value is printed as
// REDACTED regardless of its content, so a bare secret passed under a
// sensitive key cannot leak; other values are passed through Redact. A zero
// level returns a ValidationError; a blank message is treated as "" and no
// attributes as empty. A blank attribute key is treated as "" and a blank
// attribute value as "" (or REDACTED under a sensitive key).
func (s *LogRedactionService) Log(level domain.LogLevel, message string, attributes ...LogAttribute) (string, error) {
	if level == "" {
		return "", domain.NewValidationError("level must not be null")
	}
	var line strings.Builder
	line.WriteString(string(level))
	line.WriteByte(' ')
	line.WriteString(Redact(message))
	for _, attribute := range attributes {
		key := attribute.Key
		value := Redact(attribute.Value)
		if isSensitiveKey(key) {
			value = redactedMarker
		}
		line.WriteByte(' ')
		line.WriteString(key)
		line.WriteByte('=')
		line.WriteString(value)
	}
	result := line.String()
	s.sink = append(s.sink, result)
	return result, nil
}

// Lines returns a defensive snapshot copy of the lines logged so far, in
// logging order.
func (s *LogRedactionService) Lines() []string {
	return copyStringSlice(s.sink)
}
