package application

import (
	"reflect"
	"strings"
	"testing"

	"aegis-core/internal/domain"
)

const (
	redactionCanary      = "CANARY-SECRET-12345"
	redactionCanaryToken = "CANARYTOKEN999"
)

func TestLogRedactionKeyValuePasswordCanaryIsRedactedAndBenignTextPreserved(t *testing.T) {
	service := NewLogRedactionService()

	redacted := service.Redact("login failed password=" + redactionCanary + " user=admin")

	if strings.Contains(redacted, redactionCanary) {
		t.Fatalf("redacted = %q still contains canary", redacted)
	}
	if !strings.Contains(redacted, "password=REDACTED") {
		t.Fatalf("redacted = %q missing password=REDACTED", redacted)
	}
	if !strings.Contains(redacted, "login failed") {
		t.Fatalf("redacted = %q missing benign prefix", redacted)
	}
	if !strings.Contains(redacted, "user=admin") {
		t.Fatalf("redacted = %q missing benign suffix", redacted)
	}
	quoted := service.Redact("password=\"" + redactionCanary + "\"")
	if quoted != "password=REDACTED" {
		t.Fatalf("quoted redacted = %q, want password=REDACTED", quoted)
	}
}

func TestLogRedactionJSONTokenCanaryIsRedacted(t *testing.T) {
	service := NewLogRedactionService()

	redacted := service.Redact("{\"token\" : \"" + redactionCanaryToken + "\", \"user\": \"admin\"}")

	if strings.Contains(redacted, redactionCanaryToken) {
		t.Fatalf("redacted = %q still contains canary token", redacted)
	}
	if !strings.Contains(redacted, "\"token\":\"REDACTED\"") {
		t.Fatalf("redacted = %q missing \"token\":\"REDACTED\"", redacted)
	}
	if !strings.Contains(redacted, "\"admin\"") {
		t.Fatalf("redacted = %q missing \"admin\"", redacted)
	}
}

func TestLogRedactionAuthorizationBearerCanaryIsRedacted(t *testing.T) {
	service := NewLogRedactionService()

	redacted := service.Redact("Authorization: Bearer " + redactionCanaryToken)
	if redacted != "Authorization: Bearer REDACTED" {
		t.Fatalf("redacted = %q, want Authorization: Bearer REDACTED", redacted)
	}
	if strings.Contains(redacted, redactionCanaryToken) {
		t.Fatalf("redacted = %q still contains canary token", redacted)
	}
	lower := service.Redact("bearer " + redactionCanaryToken)
	if lower != "Bearer REDACTED" {
		t.Fatalf("lower redacted = %q, want Bearer REDACTED", lower)
	}
}

func TestLogRedactionSensitiveKeysAreMatchedCaseInsensitively(t *testing.T) {
	service := NewLogRedactionService()

	redacted := service.Redact("Password=" + redactionCanary + " TOKEN: " + redactionCanaryToken)

	if strings.Contains(redacted, redactionCanary) {
		t.Fatalf("redacted = %q still contains canary", redacted)
	}
	if strings.Contains(redacted, redactionCanaryToken) {
		t.Fatalf("redacted = %q still contains canary token", redacted)
	}
	if !strings.Contains(redacted, "Password=REDACTED") {
		t.Fatalf("redacted = %q missing Password=REDACTED", redacted)
	}
	if !strings.Contains(redacted, "TOKEN: REDACTED") {
		t.Fatalf("redacted = %q missing TOKEN: REDACTED", redacted)
	}
}

func TestLogRedactionAttributesSensitiveValueIsRedactedAndBenignValuePreserved(t *testing.T) {
	service := NewLogRedactionService()
	attributes := []LogAttribute{
		{Key: "password", Value: redactionCanary},
		{Key: "user", Value: "admin"},
	}

	line, err := service.Log(domain.LogLevelInfo, "login", attributes...)
	if err != nil {
		t.Fatalf("Log returned error: %v", err)
	}

	if line != "INFO login password=REDACTED user=admin" {
		t.Fatalf("line = %q, want %q", line, "INFO login password=REDACTED user=admin")
	}
	if strings.Contains(line, redactionCanary) {
		t.Fatalf("line = %q still contains canary", line)
	}
	if !strings.Contains(line, "REDACTED") {
		t.Fatalf("line = %q missing REDACTED", line)
	}
	if !strings.Contains(line, "admin") {
		t.Fatalf("line = %q missing admin", line)
	}
}

func TestLogRedactionCombinedMessageAndAttributesLeaveNoCanaryInSink(t *testing.T) {
	service := NewLogRedactionService()

	if _, err := service.Log(domain.LogLevelInfo, "password="+redactionCanary,
		LogAttribute{Key: "token", Value: redactionCanaryToken},
		LogAttribute{Key: "action", Value: "login"},
	); err != nil {
		t.Fatalf("first Log returned error: %v", err)
	}
	if _, err := service.Log(domain.LogLevelError,
		"Authorization: Bearer "+redactionCanaryToken+" secret="+redactionCanary,
	); err != nil {
		t.Fatalf("second Log returned error: %v", err)
	}
	if _, err := service.Log(domain.LogLevelWarn, "{\"api_key\":\""+redactionCanary+"\"}"); err != nil {
		t.Fatalf("third Log returned error: %v", err)
	}

	joined := strings.Join(service.Lines(), "\n")
	if strings.Contains(joined, redactionCanary) {
		t.Fatalf("sink = %q still contains canary", joined)
	}
	if strings.Contains(joined, redactionCanaryToken) {
		t.Fatalf("sink = %q still contains canary token", joined)
	}
	if !strings.Contains(joined, "REDACTED") {
		t.Fatalf("sink = %q missing REDACTED", joined)
	}
}

func TestLogRedactionBenignMessageIsUnchangedExactly(t *testing.T) {
	service := NewLogRedactionService()

	if got := service.Redact("service started port=8080"); got != "service started port=8080" {
		t.Fatalf("redact = %q, want unchanged", got)
	}
	line, err := service.Log(domain.LogLevelInfo, "service started port=8080")
	if err != nil {
		t.Fatalf("Log returned error: %v", err)
	}
	if line != "INFO service started port=8080" {
		t.Fatalf("line = %q, want INFO service started port=8080", line)
	}
}

func TestLogRedactionNullHandlingForRedactLogLevelAttributesAndMessage(t *testing.T) {
	service := NewLogRedactionService()

	if got := service.Redact(""); got != "" {
		t.Fatalf("Redact(\"\") = %q, want empty", got)
	}
	if _, err := service.Log("", "message"); err == nil {
		t.Fatal("expected null level to be rejected")
	} else if !domain.IsValidationError(err) {
		t.Fatalf("expected ValidationError, got %T: %v", err, err)
	}

	line, err := service.Log(domain.LogLevelInfo, "message")
	if err != nil {
		t.Fatalf("Log returned error: %v", err)
	}
	if line != "INFO message" {
		t.Fatalf("line = %q, want INFO message", line)
	}
	if got := service.Lines(); !reflect.DeepEqual(got, []string{"INFO message"}) {
		t.Fatalf("lines = %v, want [INFO message]", got)
	}
	blankMessage, err := service.Log(domain.LogLevelInfo, "")
	if err != nil {
		t.Fatalf("Log with blank message returned error: %v", err)
	}
	if blankMessage != "INFO " {
		t.Fatalf("blankMessage line = %q, want %q", blankMessage, "INFO ")
	}
}

func TestLogRedactionAPIKeyUnderscoreVariantIsRedacted(t *testing.T) {
	service := NewLogRedactionService()

	redacted := service.Redact("api_key=" + redactionCanary)
	if strings.Contains(redacted, redactionCanary) {
		t.Fatalf("redacted = %q still contains canary", redacted)
	}
	if !strings.Contains(redacted, "api_key=REDACTED") {
		t.Fatalf("redacted = %q missing api_key=REDACTED", redacted)
	}
	if got := service.Redact("api-key=" + redactionCanary); !strings.Contains(got, "api-key=REDACTED") {
		t.Fatalf("hyphen redacted = %q missing api-key=REDACTED", got)
	}
	if got := service.Redact("apikey=" + redactionCanary); !strings.Contains(got, "apikey=REDACTED") {
		t.Fatalf("plain redacted = %q missing apikey=REDACTED", got)
	}
}

func TestLogRedactionLinesReturnsDefensiveSnapshotCopy(t *testing.T) {
	service := NewLogRedactionService()
	if _, err := service.Log(domain.LogLevelInfo, "first"); err != nil {
		t.Fatalf("first Log returned error: %v", err)
	}

	snapshot := service.Lines()
	if _, err := service.Log(domain.LogLevelInfo, "second"); err != nil {
		t.Fatalf("second Log returned error: %v", err)
	}

	if !reflect.DeepEqual(snapshot, []string{"INFO first"}) {
		t.Fatalf("snapshot = %v, want [INFO first]", snapshot)
	}
	if got := service.Lines(); !reflect.DeepEqual(got, []string{"INFO first", "INFO second"}) {
		t.Fatalf("lines = %v, want [INFO first INFO second]", got)
	}
	_ = append(snapshot, "INFO forged")
	if got := service.Lines(); len(got) != 2 || got[1] != "INFO second" {
		t.Fatalf("mutating snapshot changed service lines: %v", got)
	}
}
