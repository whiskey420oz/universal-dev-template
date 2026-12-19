package application

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"aegis-core/internal/domain"
)

// SYNTHETIC test keys only: ephemeral RSA 2048 key pairs generated in memory
// during the test run and discarded afterwards. They are never persisted or
// committed, and are never production keys. The signer id below is only a
// fixture label for the expected-signer check.

const (
	mediaTestArtifactID  = "synthetic-install-media"
	mediaTestSignerID    = "prod-key"
	mediaTestValidVer    = "2.0.1"
	mediaTestPayloadText = "synthetic-install-media-payload"
)

var (
	mediaTestTrustedKey   *rsa.PrivateKey
	mediaTestUntrustedKey *rsa.PrivateKey
)

func init() {
	var err error
	mediaTestTrustedKey, err = rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	mediaTestUntrustedKey, err = rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
}

func mediaTestPublicKey(key *rsa.PrivateKey) *rsa.PublicKey {
	publicKey, ok := key.Public().(*rsa.PublicKey)
	if !ok {
		panic("expected RSA public key")
	}
	return publicKey
}

func mediaTestService(t *testing.T) *MediaVerificationService {
	t.Helper()
	service, err := NewMediaVerificationService(
		mediaTestPublicKey(mediaTestTrustedKey), mediaTestSignerID, "2.0")
	if err != nil {
		t.Fatalf("NewMediaVerificationService returned error: %v", err)
	}
	return service
}

func mediaTestPayload() []byte {
	return []byte(mediaTestPayloadText)
}

func independentSHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func mediaTestSign(t *testing.T, payload []byte, key *rsa.PrivateKey) []byte {
	t.Helper()
	digest := sha256.Sum256(payload)
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("SignPKCS1v15 returned error: %v", err)
	}
	return signature
}

func mediaTestManifest(
	t *testing.T,
	payload []byte,
	version, signerKeyID string,
	key *rsa.PrivateKey,
) *domain.MediaManifest {
	t.Helper()
	manifest := domain.NewMediaManifest(
		mediaTestArtifactID, version, independentSHA256Hex(payload), signerKeyID,
		mediaTestSign(t, payload, key))
	return &manifest
}

func requireQuarantineContaining(t *testing.T, err error, fragment string) {
	t.Helper()
	if err == nil {
		t.Fatal("expected quarantine error, got nil")
	}
	if !domain.IsQuarantine(err) {
		t.Fatalf("expected QuarantineError, got %T: %v", err, err)
	}
	if !strings.Contains(err.Error(), fragment) {
		t.Fatalf("error = %q, want substring %q", err.Error(), fragment)
	}
}

func TestMediaVerificationValidSignedManifestIsAccepted(t *testing.T) {
	payload := mediaTestPayload()
	manifest := mediaTestManifest(t, payload, mediaTestValidVer, mediaTestSignerID, mediaTestTrustedKey)

	result, err := mediaTestService(t).Verify(manifest, payload)
	if err != nil {
		t.Fatalf("Verify returned error: %v", err)
	}

	if result.ArtifactID != mediaTestArtifactID {
		t.Fatalf("artifactId = %q, want %q", result.ArtifactID, mediaTestArtifactID)
	}
	if result.Version != mediaTestValidVer {
		t.Fatalf("version = %q, want %q", result.Version, mediaTestValidVer)
	}
	if !result.Accepted {
		t.Fatal("accepted = false, want true")
	}
}

func TestMediaVerificationTamperedPayloadIsQuarantined(t *testing.T) {
	payload := mediaTestPayload()
	manifest := mediaTestManifest(t, payload, mediaTestValidVer, mediaTestSignerID, mediaTestTrustedKey)
	tampered := []byte("synthetic-install-media-payload-TAMPERED")

	_, err := mediaTestService(t).Verify(manifest, tampered)
	requireQuarantineContaining(t, err, "hash mismatch")
}

func TestMediaVerificationSignatureForOtherBytesIsQuarantinedEvenWhenHashMatchesTamperedPayload(t *testing.T) {
	payload := mediaTestPayload()
	tampered := []byte("synthetic-install-media-payload-TAMPERED")
	manifest := domain.NewMediaManifest(
		mediaTestArtifactID, mediaTestValidVer, independentSHA256Hex(tampered), mediaTestSignerID,
		mediaTestSign(t, payload, mediaTestTrustedKey))

	_, err := mediaTestService(t).Verify(&manifest, tampered)
	requireQuarantineContaining(t, err, "signature invalid")
}

func TestMediaVerificationWrongSignerKeyIsQuarantined(t *testing.T) {
	payload := mediaTestPayload()
	manifest := mediaTestManifest(t, payload, mediaTestValidVer, mediaTestSignerID, mediaTestUntrustedKey)

	_, err := mediaTestService(t).Verify(manifest, payload)
	requireQuarantineContaining(t, err, "signature invalid")
}

func TestMediaVerificationHashMismatchIsQuarantined(t *testing.T) {
	payload := mediaTestPayload()
	other := []byte("some-other-payload")
	manifest := domain.NewMediaManifest(
		mediaTestArtifactID, mediaTestValidVer, independentSHA256Hex(other), mediaTestSignerID,
		mediaTestSign(t, payload, mediaTestTrustedKey))

	_, err := mediaTestService(t).Verify(&manifest, payload)
	requireQuarantineContaining(t, err, "hash mismatch")
}

func TestMediaVerificationDowngradeBelowMinimumVersionIsQuarantined(t *testing.T) {
	payload := mediaTestPayload()
	manifest := mediaTestManifest(t, payload, "1.9.9", mediaTestSignerID, mediaTestTrustedKey)

	_, err := mediaTestService(t).Verify(manifest, payload)
	requireQuarantineContaining(t, err, "downgrade")
}

func TestMediaVerificationMalformedVersionIsQuarantined(t *testing.T) {
	payload := mediaTestPayload()
	manifest := mediaTestManifest(t, payload, "2.x", mediaTestSignerID, mediaTestTrustedKey)

	_, err := mediaTestService(t).Verify(manifest, payload)
	requireQuarantineContaining(t, err, "malformed version")
}

func TestMediaVerificationBlankSignerKeyIDIsQuarantined(t *testing.T) {
	payload := mediaTestPayload()
	manifest := mediaTestManifest(t, payload, mediaTestValidVer, "  ", mediaTestTrustedKey)

	_, err := mediaTestService(t).Verify(manifest, payload)
	requireQuarantineContaining(t, err, "signerKeyId")
}

func TestMediaVerificationSignerIDMismatchIsQuarantinedDespiteValidSignatureByTrustedKey(t *testing.T) {
	payload := mediaTestPayload()
	manifest := mediaTestManifest(t, payload, mediaTestValidVer, "other", mediaTestTrustedKey)

	_, err := mediaTestService(t).Verify(manifest, payload)
	requireQuarantineContaining(t, err, "untrusted signer")
}

func TestMediaVerificationEmptyPayloadIsQuarantined(t *testing.T) {
	payload := mediaTestPayload()
	manifest := mediaTestManifest(t, payload, mediaTestValidVer, mediaTestSignerID, mediaTestTrustedKey)

	_, err := mediaTestService(t).Verify(manifest, []byte{})
	requireQuarantineContaining(t, err, "payload")
	_, err = mediaTestService(t).Verify(manifest, nil)
	requireQuarantineContaining(t, err, "payload")
}

func TestMediaVerificationConstructorRejectsNullKeyBlankSignerBlankMinimumAndMalformedMinimumVersion(t *testing.T) {
	publicKey := mediaTestPublicKey(mediaTestTrustedKey)
	if _, err := NewMediaVerificationService(nil, mediaTestSignerID, "2.0"); err == nil {
		t.Fatal("expected nil key to be rejected")
	} else if !domain.IsValidationError(err) {
		t.Fatalf("expected ValidationError, got %T: %v", err, err)
	}
	if _, err := NewMediaVerificationService(publicKey, "  ", "2.0"); err == nil {
		t.Fatal("expected blank signer to be rejected")
	} else if !domain.IsValidationError(err) {
		t.Fatalf("expected ValidationError, got %T: %v", err, err)
	}
	if _, err := NewMediaVerificationService(publicKey, mediaTestSignerID, "  "); err == nil {
		t.Fatal("expected blank minimum version to be rejected")
	} else if !domain.IsValidationError(err) {
		t.Fatalf("expected ValidationError, got %T: %v", err, err)
	}
	if _, err := NewMediaVerificationService(publicKey, mediaTestSignerID, "2.x"); err == nil {
		t.Fatal("expected malformed minimum version to be rejected")
	} else if !domain.IsValidationError(err) {
		t.Fatalf("expected ValidationError, got %T: %v", err, err)
	}
}
