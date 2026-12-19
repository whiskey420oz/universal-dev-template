package application

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"strconv"
	"strings"

	"aegis-core/internal/domain"
)

// MediaVerificationService verifies signed install media before activation
// (RL06 S0; RL05 section 4: signed packages, verify-before-activate, downgrade
// protection).
//
// The trusted public key, expected signer key id, and minimum acceptable
// version are supplied by the caller (the trust-anchor boundary this stub does
// not manage); only the Go standard library crypto is used. Verification is
// fail-closed in the quarantine style of NormalizationService: every rejection
// returns a QuarantineError and no result is produced, so rejected media
// cannot be accidentally activated. A returned MediaVerificationResult
// therefore always has Accepted=true.
//
// Checks run in a fixed order: nil manifest/payload, blank or missing manifest
// fields, untrusted signer id, malformed or downgraded version, SHA-256 hash
// mismatch, then SHA256withRSA signature verification over the payload.
type MediaVerificationService struct {
	trustedKey             *rsa.PublicKey
	expectedSignerKeyID    string
	minimumVersion         string
	minimumVersionSegments []int
}

// NewMediaVerificationService validates the trust-anchor inputs and builds the
// media verification service.
func NewMediaVerificationService(
	trustedKey *rsa.PublicKey,
	expectedSignerKeyID, minimumVersion string,
) (*MediaVerificationService, error) {
	if trustedKey == nil {
		return nil, domain.NewValidationError("trustedKey must not be null")
	}
	if isBlank(expectedSignerKeyID) {
		return nil, domain.NewValidationError("expectedSignerKeyId must not be null or blank")
	}
	if isBlank(minimumVersion) {
		return nil, domain.NewValidationError("minimumVersion must not be null or blank")
	}
	segments, err := parseVersion(minimumVersion)
	if err != nil {
		return nil, err
	}
	return &MediaVerificationService{
		trustedKey:             trustedKey,
		expectedSignerKeyID:    expectedSignerKeyID,
		minimumVersion:         minimumVersion,
		minimumVersionSegments: segments,
	}, nil
}

// Verify checks manifest against payload and returns the accepted result, or a
// *domain.QuarantineError on any rejection.
func (s *MediaVerificationService) Verify(manifest *domain.MediaManifest, payload []byte) (domain.MediaVerificationResult, error) {
	if manifest == nil {
		return domain.MediaVerificationResult{}, domain.NewQuarantine("media manifest must not be null")
	}
	if len(payload) == 0 {
		return domain.MediaVerificationResult{}, domain.NewQuarantine("payload must not be null or empty")
	}
	if isBlank(manifest.ArtifactID) {
		return domain.MediaVerificationResult{}, domain.NewQuarantine("artifactId must not be null or blank")
	}
	if isBlank(manifest.Version) {
		return domain.MediaVerificationResult{}, domain.NewQuarantine("version must not be null or blank")
	}
	if isBlank(manifest.SHA256Hex) {
		return domain.MediaVerificationResult{}, domain.NewQuarantine("sha256Hex must not be null or blank")
	}
	if isBlank(manifest.SignerKeyID) {
		return domain.MediaVerificationResult{}, domain.NewQuarantine("signerKeyId must not be null or blank")
	}
	signature := manifest.Signature()
	if len(signature) == 0 {
		return domain.MediaVerificationResult{}, domain.NewQuarantine("signature must not be null or empty")
	}
	if s.expectedSignerKeyID != manifest.SignerKeyID {
		return domain.MediaVerificationResult{}, domain.NewQuarantine(
			"untrusted signer: '%s' (expected '%s')", manifest.SignerKeyID, s.expectedSignerKeyID)
	}
	versionSegments, err := parseVersion(manifest.Version)
	if err != nil {
		return domain.MediaVerificationResult{}, domain.NewQuarantine("%s", err.Error())
	}
	if compareVersions(versionSegments, s.minimumVersionSegments) < 0 {
		return domain.MediaVerificationResult{}, domain.NewQuarantine(
			"downgrade protection: version '%s' is below minimum version '%s'",
			manifest.Version, s.minimumVersion)
	}
	actualSHA256Hex := sha256HexBytes(payload)
	expectedSHA256Hex := strings.ToLower(strings.TrimSpace(manifest.SHA256Hex))
	if actualSHA256Hex != expectedSHA256Hex {
		return domain.MediaVerificationResult{}, domain.NewQuarantine(
			"hash mismatch: manifest sha256Hex does not match payload digest")
	}
	digest := sha256.Sum256(payload)
	if err := rsa.VerifyPKCS1v15(s.trustedKey, crypto.SHA256, digest[:], signature); err != nil {
		return domain.MediaVerificationResult{}, domain.NewQuarantine("signature invalid: verification failed")
	}
	return domain.MediaVerificationResult{
		ArtifactID: manifest.ArtifactID,
		Version:    manifest.Version,
		Accepted:   true,
	}, nil
}

func parseVersion(version string) ([]int, error) {
	if isBlank(version) {
		return nil, domain.NewValidationError("malformed version: version must not be null or blank")
	}
	parts := strings.Split(version, ".")
	segments := make([]int, len(parts))
	for i, part := range parts {
		if part == "" {
			return nil, domain.NewValidationError("malformed version: '%s' (empty segment)", version)
		}
		for j := 0; j < len(part); j++ {
			c := part[j]
			if c < '0' || c > '9' {
				return nil, domain.NewValidationError(
					"malformed version: '%s' (non-numeric or negative segment '%s')", version, part)
			}
		}
		value, err := strconv.ParseInt(part, 10, 32)
		if err != nil {
			return nil, domain.NewValidationError(
				"malformed version: '%s' (segment out of range '%s')", version, part)
		}
		segments[i] = int(value)
	}
	return segments, nil
}

func compareVersions(version, other []int) int {
	length := len(version)
	if len(other) > length {
		length = len(other)
	}
	for i := 0; i < length; i++ {
		left := 0
		if i < len(version) {
			left = version[i]
		}
		right := 0
		if i < len(other) {
			right = other[i]
		}
		if left != right {
			switch {
			case left < right:
				return -1
			default:
				return 1
			}
		}
	}
	return 0
}
