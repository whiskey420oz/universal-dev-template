package application

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"

	"aegis-core/internal/domain"
)

const (
	policyPullAction   = "policy.pull"
	policyPullFallback = "policy-pull"
)

// SignedPolicyPullService pulls a signed policy bundle for a tenant and
// deploys it only after verification (RL06 S0; RL05 section 4: signed
// packages, verify-before-activate, downgrade protection; RL04 section 4
// lifecycle).
//
// Authorization gate (S2, S5, deny-by-default), run first on every call: a
// blank actor raises a ValidationError before any authorization check and
// writes no audit record; an actor not authorized for "policy.pull" is audited
// here as AUTH_DENIED (target is the requested tenant id, or the literal
// "policy-pull" when that tenant is blank; detail is "policy.pull"; tenant is
// the requested tenant id, or empty when blank) and then rejected with
// StateError("unauthorized"). Only after the gate are a blank tenant id and a
// zero instant rejected with a ValidationError.
//
// The bundle is fetched with GET /tenants/<tenantId>/policy-bundle and a nil
// body. A transport error propagates to the caller as-is: it is neither
// wrapped nor audited here, and no lifecycle call has happened at that point.
//
// The response is a JSON envelope with a manifest object (artifactId,
// version, sha256Hex, signerKeyId, signatureB64) and a policy object (policyId,
// version, action, nullable indicatorRef, tenantId). Malformed JSON, a
// non-object envelope, a missing or non-object section, a missing or
// non-textual required field, and illegal Base64 in signatureB64 all return a
// *domain.QuarantineError. The envelope's policy tenant must equal the
// requested tenant, else *domain.QuarantineError("tenant mismatch").
//
// STUB canonicalization: the signed payload is
// policyId|version|action|indicatorRef|tenantId (with an empty segment for a
// blank indicatorRef) encoded as UTF-8, built from the envelope's policy
// fields. The real signed bundle format is TBD (RL06); this pipe-joined form
// exists only so the stub envelope, its signer, and MediaVerificationService
// agree on the bytes that are hashed and signed. Verification is fail-closed
// and runs before any lifecycle call: MediaVerificationService.Verify is
// invoked with the manifest reconstructed from the envelope and the canonical
// payload, its QuarantineError propagates unchanged, and no Propose/Review/
// Approve/Deploy call happens before it succeeds (verify-before-activate).
//
// After successful verification the policy is driven through the normal
// lifecycle as DRAFT via Propose, Review, Approve and Deploy on
// PolicyLifecycleService (whose "policy.manage" gate therefore also applies),
// this service audits its own POLICY_PULLED record (target and detail are the
// policy id), and the deployed policy is returned. The audit trail here lives
// in the injected AuditStore (this service's own disjoint instance, separate
// from PolicyLifecycleService's store) and holds only this service's own
// AUTH_DENIED/POLICY_PULLED records; lifecycle transitions are audited by
// PolicyLifecycleService itself. No method reads a clock; the instant is
// caller-supplied.
type SignedPolicyPullService struct {
	identityPort  domain.IdentityPort
	transport     domain.HTTPTransport
	mediaVerifier *MediaVerificationService
	policies      *PolicyLifecycleService
	auditStore    domain.AuditStore
}

// NewSignedPolicyPullService validates dependencies and builds the signed
// policy pull service.
func NewSignedPolicyPullService(
	identityPort domain.IdentityPort,
	transport domain.HTTPTransport,
	mediaVerifier *MediaVerificationService,
	policies *PolicyLifecycleService,
	auditStore domain.AuditStore,
) (*SignedPolicyPullService, error) {
	if identityPort == nil {
		return nil, domain.NewValidationError("identityPort must not be null")
	}
	if transport == nil {
		return nil, domain.NewValidationError("transport must not be null")
	}
	if mediaVerifier == nil {
		return nil, domain.NewValidationError("mediaVerifier must not be null")
	}
	if policies == nil {
		return nil, domain.NewValidationError("policies must not be null")
	}
	if auditStore == nil {
		return nil, domain.NewValidationError("auditStore must not be null")
	}
	return &SignedPolicyPullService{
		identityPort:  identityPort,
		transport:     transport,
		mediaVerifier: mediaVerifier,
		policies:      policies,
		auditStore:    auditStore,
	}, nil
}

// PullAndDeploy fetches, verifies and deploys the signed policy bundle for
// tenantID, returning the deployed policy.
func (s *SignedPolicyPullService) PullAndDeploy(tenantID, actor string, at time.Time) (domain.Policy, error) {
	if err := s.requireAuthorized(actor, tenantID, at); err != nil {
		return domain.Policy{}, err
	}
	if err := requireNonBlank(tenantID, "tenantId"); err != nil {
		return domain.Policy{}, err
	}
	if at.IsZero() {
		return domain.Policy{}, domain.NewValidationError("at must not be null")
	}
	response, err := s.transport.Send("GET", "/tenants/"+tenantID+"/policy-bundle", nil)
	if err != nil {
		return domain.Policy{}, err
	}
	root, err := parsePolicyEnvelope(response)
	if err != nil {
		return domain.Policy{}, err
	}
	manifestNode, err := requiredPolicyObject(root, "manifest")
	if err != nil {
		return domain.Policy{}, err
	}
	artifactID, err := requiredPolicyText(manifestNode, "artifactId")
	if err != nil {
		return domain.Policy{}, err
	}
	manifestVersion, err := requiredPolicyText(manifestNode, "version")
	if err != nil {
		return domain.Policy{}, err
	}
	sha256Hex, err := requiredPolicyText(manifestNode, "sha256Hex")
	if err != nil {
		return domain.Policy{}, err
	}
	signerKeyID, err := requiredPolicyText(manifestNode, "signerKeyId")
	if err != nil {
		return domain.Policy{}, err
	}
	signatureB64, err := requiredPolicyText(manifestNode, "signatureB64")
	if err != nil {
		return domain.Policy{}, err
	}
	policyNode, err := requiredPolicyObject(root, "policy")
	if err != nil {
		return domain.Policy{}, err
	}
	policyID, err := requiredPolicyText(policyNode, "policyId")
	if err != nil {
		return domain.Policy{}, err
	}
	policyVersion, err := requiredPolicyText(policyNode, "version")
	if err != nil {
		return domain.Policy{}, err
	}
	action, err := requiredPolicyText(policyNode, "action")
	if err != nil {
		return domain.Policy{}, err
	}
	indicatorRef, err := optionalPolicyText(policyNode, "indicatorRef")
	if err != nil {
		return domain.Policy{}, err
	}
	policyTenantID, err := requiredPolicyText(policyNode, "tenantId")
	if err != nil {
		return domain.Policy{}, err
	}
	signatureBytes, err := decodePolicySignature(signatureB64)
	if err != nil {
		return domain.Policy{}, domain.QuarantineWrap(err, "malformed policy bundle: illegal signatureB64")
	}
	if tenantID != policyTenantID {
		return domain.Policy{}, domain.NewQuarantine("tenant mismatch")
	}
	// STUB canonicalization (real bundle format TBD, RL06): the pipe-joined
	// policy fields below are the exact bytes the bundle signer hashes and signs.
	canonical := policyID + "|" + policyVersion + "|" + action + "|" + indicatorRef + "|" + policyTenantID
	payload := []byte(canonical)
	manifest := domain.NewMediaManifest(artifactID, manifestVersion, sha256Hex, signerKeyID, signatureBytes)
	if _, err := s.mediaVerifier.Verify(&manifest, payload); err != nil {
		return domain.Policy{}, err
	}
	policy := domain.Policy{
		PolicyID:     policyID,
		Version:      policyVersion,
		Action:       action,
		IndicatorRef: indicatorRef,
		State:        domain.PolicyStateDraft,
		TenantID:     policyTenantID,
	}
	if _, err := s.policies.Propose(&policy, actor, at); err != nil {
		return domain.Policy{}, err
	}
	if _, err := s.policies.Review(policyID, actor, at); err != nil {
		return domain.Policy{}, err
	}
	if _, err := s.policies.Approve(policyID, actor, at); err != nil {
		return domain.Policy{}, err
	}
	deployed, err := s.policies.Deploy(policyID, actor, at)
	if err != nil {
		return domain.Policy{}, err
	}
	if err := s.addAudit(actor, "POLICY_PULLED", policyID, at, policyID, tenantID); err != nil {
		return domain.Policy{}, err
	}
	return deployed, nil
}

// AuditTrail returns a defensive copy of this service's own audit records, in
// the order written.
func (s *SignedPolicyPullService) AuditTrail() ([]domain.AuditRecord, error) {
	records, err := s.auditStore.FindAll()
	if err != nil {
		return nil, err
	}
	copied := make([]domain.AuditRecord, len(records))
	copy(copied, records)
	return copied, nil
}

func (s *SignedPolicyPullService) requireAuthorized(actor, tenantIDForAudit string, at time.Time) error {
	if err := requireNonBlank(actor, "actor"); err != nil {
		return err
	}
	if !s.identityPort.Authorize(actor, policyPullAction) {
		tenant := blankToNull(tenantIDForAudit)
		target := policyPullFallback
		if tenant != "" {
			target = tenantIDForAudit
		}
		if err := s.addAudit(actor, "AUTH_DENIED", target, at, policyPullAction, tenant); err != nil {
			return err
		}
		return domain.NewStateError("unauthorized")
	}
	return nil
}

func (s *SignedPolicyPullService) addAudit(actor, action, targetID string, at time.Time, detail, tenantID string) error {
	return s.auditStore.Append(domain.AuditRecord{
		Actor:    actor,
		Action:   action,
		TargetID: targetID,
		At:       at,
		Detail:   detail,
		TenantID: tenantID,
	})
}

func parsePolicyEnvelope(response string) (map[string]any, error) {
	if strings.TrimSpace(response) == "" {
		return nil, domain.NewQuarantine("malformed policy bundle: empty response")
	}
	decoder := json.NewDecoder(strings.NewReader(response))
	decoder.UseNumber()
	var root any
	if err := decoder.Decode(&root); err != nil {
		return nil, domain.QuarantineWrap(err, "malformed policy bundle: invalid JSON")
	}
	object, ok := root.(map[string]any)
	if !ok {
		return nil, domain.NewQuarantine("malformed policy bundle: envelope must be a JSON object")
	}
	return object, nil
}

func requiredPolicyObject(parent map[string]any, fieldName string) (map[string]any, error) {
	node, ok := parent[fieldName].(map[string]any)
	if !ok {
		return nil, domain.NewQuarantine("malformed policy bundle: missing required object '%s'", fieldName)
	}
	return node, nil
}

func requiredPolicyText(parent map[string]any, fieldName string) (string, error) {
	value, ok := parent[fieldName].(string)
	if !ok {
		return "", domain.NewQuarantine("malformed policy bundle: missing required field '%s'", fieldName)
	}
	return value, nil
}

func optionalPolicyText(parent map[string]any, fieldName string) (string, error) {
	node, present := parent[fieldName]
	if !present || node == nil {
		return "", nil
	}
	value, ok := node.(string)
	if !ok {
		return "", domain.NewQuarantine("malformed policy bundle: field '%s' must be a string or null", fieldName)
	}
	return value, nil
}

// decodePolicySignature mirrors Java Base64.getDecoder(): standard alphabet
// only, no whitespace, padding optional, '=' only as trailing padding.
func decodePolicySignature(encoded string) ([]byte, error) {
	for i := 0; i < len(encoded); i++ {
		c := encoded[i]
		valid := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '+' || c == '/' || c == '='
		if !valid {
			return nil, errIllegalBase64
		}
	}
	if strings.Contains(encoded, "=") {
		trimmed := strings.TrimRight(encoded, "=")
		if strings.Contains(trimmed, "=") || len(encoded)-len(trimmed) > 2 {
			return nil, errIllegalBase64
		}
		return base64.StdEncoding.DecodeString(encoded)
	}
	if decoded, err := base64.StdEncoding.DecodeString(encoded); err == nil {
		return decoded, nil
	}
	decoded, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, errIllegalBase64
	}
	return decoded, nil
}

var errIllegalBase64 = &base64SyntaxError{}

type base64SyntaxError struct{}

func (*base64SyntaxError) Error() string { return "illegal base64" }
