package com.freshstartaegis.core.domain;

/**
 * Signed-media manifest presented for verification before activation (RL06 S0; RL05 section 4:
 * signed packages, verify-before-activate, downgrade protection).
 *
 * <p>{@code sha256Hex} is the expected lowercase SHA-256 hex digest of the payload, {@code
 * signerKeyId} names the purported signer, and {@code signature} is the {@code SHA256withRSA}
 * signature over the payload bytes. Every component is nullable / possibly empty at this boundary;
 * the verification service is the validator and quarantines malformed input instead of accepting a
 * partial result.
 *
 * <p>The {@code signature} array is defensively copied in the compact constructor and again in the
 * {@link #signature()} accessor, so later mutation of the caller's array (or of a returned array)
 * cannot alter this manifest.
 *
 * <p>Equality caveat: the record-generated {@code equals}/{@code hashCode} compare an array
 * component by reference, not by content. Two manifests with equal signature bytes held in
 * different arrays are therefore not equal and may have different hash codes; do not rely on record
 * equality for manifests. Compare signatures with {@code Arrays.equals} or {@code
 * MessageDigest.isEqual} when value equality is needed.
 */
public record MediaManifest(
    String artifactId, String version, String sha256Hex, String signerKeyId, byte[] signature) {

  public MediaManifest {
    signature = signature == null ? null : signature.clone();
  }

  @Override
  public byte[] signature() {
    return signature == null ? null : signature.clone();
  }
}
