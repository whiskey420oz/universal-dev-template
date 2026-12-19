package domain

// MediaManifest is a signed-media manifest presented for verification before
// activation (RL06 S0; RL05 section 4: signed packages, verify-before-activate,
// downgrade protection).
//
// SHA256Hex is the expected lowercase SHA-256 hex digest of the payload,
// SignerKeyID names the purported signer, and the signature is the
// SHA256withRSA signature over the payload bytes. Every textual component is
// blank/empty when absent at this boundary; the verification service is the
// validator and quarantines malformed input instead of accepting a partial
// result.
//
// The signature bytes are defensively copied on construction and again in the
// Signature accessor, so later mutation of the caller's slice (or of a
// returned slice) cannot alter this manifest.
type MediaManifest struct {
	ArtifactID  string
	Version     string
	SHA256Hex   string
	SignerKeyID string
	signature   []byte
}

// NewMediaManifest builds a manifest with a defensive copy of signature; nil
// stays nil.
func NewMediaManifest(artifactID, version, sha256Hex, signerKeyID string, signature []byte) MediaManifest {
	var copied []byte
	if signature != nil {
		copied = make([]byte, len(signature))
		copy(copied, signature)
	}
	return MediaManifest{
		ArtifactID:  artifactID,
		Version:     version,
		SHA256Hex:   sha256Hex,
		SignerKeyID: signerKeyID,
		signature:   copied,
	}
}

// Signature returns a defensive copy of the signature bytes, or nil when none
// were supplied.
func (m MediaManifest) Signature() []byte {
	if m.signature == nil {
		return nil
	}
	copied := make([]byte, len(m.signature))
	copy(copied, m.signature)
	return copied
}

// MediaVerificationResult is the outcome of a successful media verification
// (RL06 S0; RL05 section 4).
//
// Accepted is always true if a result is returned at all: rejections return a
// *QuarantineError rather than a result with Accepted=false, so a caller
// cannot accidentally ignore a rejected manifest and activate it.
type MediaVerificationResult struct {
	ArtifactID string
	Version    string
	Accepted   bool
}
