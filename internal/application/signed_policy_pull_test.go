package application

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"aegis-core/internal/domain"
	"aegis-core/internal/infrastructure/stubs"
)

const (
	signedPolicyArtifactID = "synthetic-policy-bundle"
	signedPolicySignerID   = "prod-key"
	signedPolicyID         = "policy-1"
	signedPolicyTenantA    = "tenant-a"
)

var signedPolicyAt = time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

type signedPolicyFakeTransport struct {
	response string
	methods  []string
	uris     []string
	bodies   []*string
}

func (f *signedPolicyFakeTransport) Send(method, uri string, body *string) (string, error) {
	f.methods = append(f.methods, method)
	f.uris = append(f.uris, uri)
	f.bodies = append(f.bodies, body)
	return f.response, nil
}

func (f *signedPolicyFakeTransport) calls() int { return len(f.methods) }

type signedBundlePolicy struct {
	PolicyID     string  `json:"policyId"`
	Version      string  `json:"version"`
	Action       string  `json:"action"`
	IndicatorRef *string `json:"indicatorRef"`
	TenantID     string  `json:"tenantId"`
}

type signedBundleManifest struct {
	ArtifactID   string `json:"artifactId"`
	Version      string `json:"version"`
	SHA256Hex    string `json:"sha256Hex"`
	SignerKeyID  string `json:"signerKeyId"`
	SignatureB64 string `json:"signatureB64"`
}

type signedBundleEnvelope struct {
	Manifest signedBundleManifest `json:"manifest"`
	Policy   signedBundlePolicy   `json:"policy"`
}

func signedCanonicalPayload(policyID, version, action, indicatorRef, tenantID string) []byte {
	return []byte(policyID + "|" + version + "|" + action + "|" + indicatorRef + "|" + tenantID)
}

func signedBuildEnvelope(
	t *testing.T,
	signingKey *rsa.PrivateKey,
	signerID, version, policyID, action string,
	indicatorRef *string,
	tenantID string,
	tamperAction bool,
) string {
	t.Helper()
	indicatorText := ""
	if indicatorRef != nil {
		indicatorText = *indicatorRef
	}
	payload := signedCanonicalPayload(policyID, version, action, indicatorText, tenantID)
	digest := sha256.Sum256(payload)
	signature, err := rsa.SignPKCS1v15(rand.Reader, signingKey, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	emittedAction := action
	if tamperAction {
		emittedAction = action + "-tampered"
	}
	envelope := signedBundleEnvelope{
		Manifest: signedBundleManifest{
			ArtifactID:   signedPolicyArtifactID,
			Version:      version,
			SHA256Hex:    hex.EncodeToString(digest[:]),
			SignerKeyID:  signerID,
			SignatureB64: base64.StdEncoding.EncodeToString(signature),
		},
		Policy: signedBundlePolicy{
			PolicyID:     policyID,
			Version:      version,
			Action:       emittedAction,
			IndicatorRef: indicatorRef,
			TenantID:     tenantID,
		},
	}
	encoded, err := json.Marshal(envelope)
	if err != nil {
		t.Fatalf("marshal envelope: %v", err)
	}
	return string(encoded)
}

func signedPolicyVerifier(t *testing.T, key *rsa.PrivateKey, minimumVersion string) *MediaVerificationService {
	t.Helper()
	verifier, err := NewMediaVerificationService(&key.PublicKey, signedPolicySignerID, minimumVersion)
	if err != nil {
		t.Fatalf("NewMediaVerificationService() error = %v", err)
	}
	return verifier
}

func signedNewPolicies(t *testing.T, identity domain.IdentityPort) *PolicyLifecycleService {
	t.Helper()
	service, err := NewPolicyLifecycleService(identity, stubs.NewInMemoryPolicyStore(), stubs.NewInMemoryAuditStore())
	if err != nil {
		t.Fatalf("NewPolicyLifecycleService() error = %v", err)
	}
	return service
}

func signedNewService(
	t *testing.T,
	identity domain.IdentityPort,
	transport domain.HTTPTransport,
	verifier *MediaVerificationService,
	policies *PolicyLifecycleService,
) (*SignedPolicyPullService, *stubs.InMemoryAuditStore) {
	t.Helper()
	audit := stubs.NewInMemoryAuditStore()
	service, err := NewSignedPolicyPullService(identity, transport, verifier, policies, audit)
	if err != nil {
		t.Fatalf("NewSignedPolicyPullService() error = %v", err)
	}
	return service, audit
}

func signedGenerateKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	return key
}

func TestSignedPolicyHappyPathPullsVerifiesAndDeploys(t *testing.T) {
	key := signedGenerateKey(t)
	transport := &signedPolicyFakeTransport{
		response: signedBuildEnvelope(t, key, signedPolicySignerID, "2.0", signedPolicyID, "deny", nil, signedPolicyTenantA, false),
	}
	policies := signedNewPolicies(t, allowAllIdentityPort{})
	service, _ := signedNewService(t, allowAllIdentityPort{}, transport, signedPolicyVerifier(t, key, "2.0"), policies)

	deployed, err := service.PullAndDeploy(signedPolicyTenantA, "admin", signedPolicyAt)
	if err != nil {
		t.Fatalf("PullAndDeploy() error = %v", err)
	}
	if deployed.State != domain.PolicyStateDeployed || deployed.PolicyID != signedPolicyID ||
		deployed.Version != "2.0" || deployed.TenantID != signedPolicyTenantA || deployed.IndicatorRef != "" {
		t.Fatalf("deployed = %+v", deployed)
	}
	scoped, found, err := policies.DeployedPolicyForTenant(signedPolicyTenantA)
	if err != nil || !found || scoped.Version != "2.0" {
		t.Fatalf("DeployedPolicyForTenant = %+v, %v, %v", scoped, found, err)
	}
	if transport.calls() != 1 || transport.methods[0] != "GET" ||
		transport.uris[0] != "/tenants/tenant-a/policy-bundle" || transport.bodies[0] != nil {
		t.Fatalf("transport = %+v", transport)
	}
	trail, _ := service.AuditTrail()
	foundPulled := false
	for _, record := range trail {
		if record.Action == "POLICY_PULLED" && record.Detail == signedPolicyID && record.TargetID == signedPolicyID &&
			record.TenantID == signedPolicyTenantA {
			foundPulled = true
		}
	}
	if !foundPulled {
		t.Fatalf("audit trail missing POLICY_PULLED: %+v", trail)
	}
}

func TestSignedPolicyTamperedActionIsQuarantinedAndNothingIsDeployed(t *testing.T) {
	key := signedGenerateKey(t)
	indicatorRef := "indicator-1"
	transport := &signedPolicyFakeTransport{
		response: signedBuildEnvelope(t, key, signedPolicySignerID, "2.0", signedPolicyID, "deny", &indicatorRef, signedPolicyTenantA, true),
	}
	policies := signedNewPolicies(t, allowAllIdentityPort{})
	service, _ := signedNewService(t, allowAllIdentityPort{}, transport, signedPolicyVerifier(t, key, "2.0"), policies)

	_, err := service.PullAndDeploy(signedPolicyTenantA, "admin", signedPolicyAt)
	if !domain.IsQuarantine(err) {
		t.Fatalf("PullAndDeploy() error = %v, want quarantine", err)
	}
	if deployed, found, _ := policies.DeployedPolicyForTenant(signedPolicyTenantA); found {
		t.Fatalf("deployed = %+v, want none", deployed)
	}
	trail, _ := policies.AuditTrail()
	if len(trail) != 0 {
		t.Fatalf("policy audit trail = %+v, want empty", trail)
	}
}

func TestSignedPolicyDowngradedVersionIsQuarantinedAndNothingIsDeployed(t *testing.T) {
	key := signedGenerateKey(t)
	transport := &signedPolicyFakeTransport{
		response: signedBuildEnvelope(t, key, signedPolicySignerID, "1.9", signedPolicyID, "deny", nil, signedPolicyTenantA, false),
	}
	policies := signedNewPolicies(t, allowAllIdentityPort{})
	service, _ := signedNewService(t, allowAllIdentityPort{}, transport, signedPolicyVerifier(t, key, "2.0"), policies)

	_, err := service.PullAndDeploy(signedPolicyTenantA, "admin", signedPolicyAt)
	if !domain.IsQuarantine(err) {
		t.Fatalf("PullAndDeploy() error = %v, want quarantine", err)
	}
	if deployed, found, _ := policies.DeployedPolicyForTenant(signedPolicyTenantA); found {
		t.Fatalf("deployed = %+v, want none", deployed)
	}
	trail, _ := policies.AuditTrail()
	if len(trail) != 0 {
		t.Fatalf("policy audit trail = %+v, want empty", trail)
	}
}

func TestSignedPolicyTenantMismatchIsQuarantinedWithoutAnyLifecycleCall(t *testing.T) {
	key := signedGenerateKey(t)
	transport := &signedPolicyFakeTransport{
		response: signedBuildEnvelope(t, key, signedPolicySignerID, "2.0", signedPolicyID, "deny", nil, "tenant-b", false),
	}
	policies := signedNewPolicies(t, allowAllIdentityPort{})
	service, _ := signedNewService(t, allowAllIdentityPort{}, transport, signedPolicyVerifier(t, key, "2.0"), policies)

	_, err := service.PullAndDeploy(signedPolicyTenantA, "admin", signedPolicyAt)
	if !domain.IsQuarantine(err) || !strings.Contains(err.Error(), "tenant mismatch") {
		t.Fatalf("PullAndDeploy() error = %v, want tenant mismatch quarantine", err)
	}
	if transport.calls() != 1 {
		t.Fatalf("transport calls = %d, want 1", transport.calls())
	}
	trail, _ := policies.AuditTrail()
	if len(trail) != 0 {
		t.Fatalf("policy audit trail = %+v, want empty", trail)
	}
	if deployed, found, _ := policies.DeployedPolicyForTenant(signedPolicyTenantA); found {
		t.Fatalf("deployed = %+v, want none", deployed)
	}
}

func TestSignedPolicyDeniedActorIsRejectedBeforeAnyTransportCall(t *testing.T) {
	key := signedGenerateKey(t)
	indicatorRef := ""
	_ = indicatorRef
	transport := &signedPolicyFakeTransport{
		response: signedBuildEnvelope(t, key, signedPolicySignerID, "2.0", signedPolicyID, "deny", nil, signedPolicyTenantA, false),
	}
	denied := stubs.NewStubIdentityPort()
	policies := signedNewPolicies(t, denied)
	service, _ := signedNewService(t, denied, transport, signedPolicyVerifier(t, key, "2.0"), policies)

	_, err := service.PullAndDeploy(signedPolicyTenantA, "admin", signedPolicyAt)
	requireStateError(t, err, "unauthorized")
	if transport.calls() != 0 {
		t.Fatalf("transport calls = %d, want 0", transport.calls())
	}
	trail, _ := service.AuditTrail()
	if len(trail) != 1 {
		t.Fatalf("audit trail = %+v, want one record", trail)
	}
	deniedRecord := trail[0]
	if deniedRecord.Action != "AUTH_DENIED" || deniedRecord.TargetID != signedPolicyTenantA ||
		deniedRecord.Detail != "policy.pull" || deniedRecord.TenantID != signedPolicyTenantA {
		t.Fatalf("denied audit = %+v", deniedRecord)
	}
}

func TestSignedPolicyMalformedEnvelopeJSONIsQuarantined(t *testing.T) {
	key := signedGenerateKey(t)
	transport := &signedPolicyFakeTransport{response: "{not valid json"}
	policies := signedNewPolicies(t, allowAllIdentityPort{})
	service, _ := signedNewService(t, allowAllIdentityPort{}, transport, signedPolicyVerifier(t, key, "2.0"), policies)

	_, err := service.PullAndDeploy(signedPolicyTenantA, "admin", signedPolicyAt)
	if !domain.IsQuarantine(err) {
		t.Fatalf("PullAndDeploy() error = %v, want quarantine", err)
	}
	if deployed, found, _ := policies.DeployedPolicyForTenant(signedPolicyTenantA); found {
		t.Fatalf("deployed = %+v, want none", deployed)
	}
	trail, _ := policies.AuditTrail()
	if len(trail) != 0 {
		t.Fatalf("policy audit trail = %+v, want empty", trail)
	}
}

func TestSignedPolicyMalformedEnvelopeCasesAreQuarantined(t *testing.T) {
	key := signedGenerateKey(t)
	cases := []struct {
		name     string
		response string
		fragment string
	}{
		{"empty response", "   ", "malformed policy bundle: empty response"},
		{"non-object envelope", "[]", "malformed policy bundle: envelope must be a JSON object"},
		{"missing manifest", `{"policy":{}}`, "malformed policy bundle: missing required object 'manifest'"},
		{"missing policy", `{"manifest":{"artifactId":"a","version":"2.0","sha256Hex":"x","signerKeyId":"k","signatureB64":"AAAA"}}`, "malformed policy bundle: missing required object 'policy'"},
		{"missing manifest field", `{"manifest":{},"policy":{}}`, "malformed policy bundle: missing required field 'artifactId'"},
		{"non-textual manifest field", `{"manifest":{"artifactId":1},"policy":{}}`, "malformed policy bundle: missing required field 'artifactId'"},
		{"illegal base64", `{"manifest":{"artifactId":"a","version":"2.0","sha256Hex":"x","signerKeyId":"k","signatureB64":"!!!"},"policy":{"policyId":"p","version":"2.0","action":"deny","indicatorRef":null,"tenantId":"tenant-a"}}`, "malformed policy bundle: illegal signatureB64"},
		{"non-textual indicatorRef", `{"manifest":{"artifactId":"a","version":"2.0","sha256Hex":"x","signerKeyId":"k","signatureB64":"AAAA"},"policy":{"policyId":"p","version":"2.0","action":"deny","indicatorRef":5,"tenantId":"tenant-a"}}`, "malformed policy bundle: field 'indicatorRef' must be a string or null"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			transport := &signedPolicyFakeTransport{response: tc.response}
			policies := signedNewPolicies(t, allowAllIdentityPort{})
			service, _ := signedNewService(t, allowAllIdentityPort{}, transport, signedPolicyVerifier(t, key, "2.0"), policies)
			_, err := service.PullAndDeploy(signedPolicyTenantA, "admin", signedPolicyAt)
			if !domain.IsQuarantine(err) || !strings.Contains(err.Error(), tc.fragment) {
				t.Fatalf("PullAndDeploy() error = %v, want quarantine containing %q", err, tc.fragment)
			}
		})
	}
}

func TestSignedPolicyBlankActorAndValidationAfterGate(t *testing.T) {
	key := signedGenerateKey(t)
	transport := &signedPolicyFakeTransport{response: "{}"}
	policies := signedNewPolicies(t, allowAllIdentityPort{})
	service, _ := signedNewService(t, allowAllIdentityPort{}, transport, signedPolicyVerifier(t, key, "2.0"), policies)

	_, err := service.PullAndDeploy(signedPolicyTenantA, " ", signedPolicyAt)
	requireValidationError(t, err, "actor must not be null or blank")
	trail, _ := service.AuditTrail()
	if len(trail) != 0 {
		t.Fatalf("audit trail = %+v, want empty", trail)
	}
	_, err = service.PullAndDeploy(" ", "admin", signedPolicyAt)
	requireValidationError(t, err, "tenantId must not be null or blank")
	_, err = service.PullAndDeploy(signedPolicyTenantA, "admin", time.Time{})
	requireValidationError(t, err, "at must not be null")
	if transport.calls() != 0 {
		t.Fatalf("transport calls = %d, want 0", transport.calls())
	}
}

func TestSignedPolicyConstructorRejectsNullDependencies(t *testing.T) {
	key := signedGenerateKey(t)
	transport := &signedPolicyFakeTransport{response: "{}"}
	verifier := signedPolicyVerifier(t, key, "2.0")
	policies := signedNewPolicies(t, allowAllIdentityPort{})
	audit := stubs.NewInMemoryAuditStore()
	if _, err := NewSignedPolicyPullService(nil, transport, verifier, policies, audit); err == nil {
		t.Fatalf("nil identityPort accepted")
	}
	if _, err := NewSignedPolicyPullService(allowAllIdentityPort{}, nil, verifier, policies, audit); err == nil {
		t.Fatalf("nil transport accepted")
	}
	if _, err := NewSignedPolicyPullService(allowAllIdentityPort{}, transport, nil, policies, audit); err == nil {
		t.Fatalf("nil mediaVerifier accepted")
	}
	if _, err := NewSignedPolicyPullService(allowAllIdentityPort{}, transport, verifier, nil, audit); err == nil {
		t.Fatalf("nil policies accepted")
	}
	if _, err := NewSignedPolicyPullService(allowAllIdentityPort{}, transport, verifier, policies, nil); err == nil {
		t.Fatalf("nil auditStore accepted")
	}
}

func TestSignedPolicyTransportErrorPropagatesWithoutAudit(t *testing.T) {
	key := signedGenerateKey(t)
	transport := &errorSignedPolicyTransport{err: domain.NewStateError("http 503")}
	policies := signedNewPolicies(t, allowAllIdentityPort{})
	audit := stubs.NewInMemoryAuditStore()
	service, err := NewSignedPolicyPullService(allowAllIdentityPort{}, transport, signedPolicyVerifier(t, key, "2.0"), policies, audit)
	if err != nil {
		t.Fatalf("NewSignedPolicyPullService() error = %v", err)
	}
	_, err = service.PullAndDeploy(signedPolicyTenantA, "admin", signedPolicyAt)
	requireStateError(t, err, "http 503")
	trail, _ := service.AuditTrail()
	if len(trail) != 0 {
		t.Fatalf("audit trail = %+v, want empty", trail)
	}
}

type errorSignedPolicyTransport struct{ err error }

func (t *errorSignedPolicyTransport) Send(string, string, *string) (string, error) {
	return "", t.err
}

func TestSignedPolicyCanonicalPayloadWithIndicatorRef(t *testing.T) {
	key := signedGenerateKey(t)
	indicatorRef := "indicator-7"
	transport := &signedPolicyFakeTransport{
		response: signedBuildEnvelope(t, key, signedPolicySignerID, "2.0", signedPolicyID, "deny", &indicatorRef, signedPolicyTenantA, false),
	}
	policies := signedNewPolicies(t, allowAllIdentityPort{})
	service, _ := signedNewService(t, allowAllIdentityPort{}, transport, signedPolicyVerifier(t, key, "2.0"), policies)
	deployed, err := service.PullAndDeploy(signedPolicyTenantA, "admin", signedPolicyAt)
	if err != nil || deployed.IndicatorRef != indicatorRef {
		t.Fatalf("deployed = %+v, %v", deployed, err)
	}
	_ = bytes.MinRead
}
