package com.freshstartaegis.core.application;

import com.freshstartaegis.core.domain.MediaManifest;
import com.freshstartaegis.core.domain.MediaVerificationResult;
import com.freshstartaegis.core.domain.QuarantineException;
import java.security.GeneralSecurityException;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.security.PublicKey;
import java.security.Signature;
import java.util.HexFormat;
import java.util.Locale;

/**
 * Verifies signed install media before activation (RL06 S0; RL05 section 4: signed packages,
 * verify-before-activate, downgrade protection).
 *
 * <p>The trusted public key, expected signer key id, and minimum acceptable version are supplied by
 * the caller (the trust-anchor boundary this stub does not manage); only Java standard-library
 * crypto is used. Verification is fail-closed in the quarantine style of {@link
 * NormalizationService}: every rejection throws {@link QuarantineException} and no result is
 * produced, so rejected media cannot be accidentally activated. A returned {@link
 * MediaVerificationResult} therefore always has {@code accepted=true}.
 *
 * <p>Checks run in a fixed order: null manifest/payload, blank or missing manifest fields,
 * untrusted signer id, malformed or downgraded version, SHA-256 hash mismatch, then {@code
 * SHA256withRSA} signature verification over the payload.
 */
public final class MediaVerificationService {

  private final PublicKey trustedKey;
  private final String expectedSignerKeyId;
  private final String minimumVersion;
  private final int[] minimumVersionSegments;

  public MediaVerificationService(
      PublicKey trustedKey, String expectedSignerKeyId, String minimumVersion) {
    if (trustedKey == null) {
      throw new IllegalArgumentException("trustedKey must not be null");
    }
    if (expectedSignerKeyId == null || expectedSignerKeyId.isBlank()) {
      throw new IllegalArgumentException("expectedSignerKeyId must not be null or blank");
    }
    if (minimumVersion == null || minimumVersion.isBlank()) {
      throw new IllegalArgumentException("minimumVersion must not be null or blank");
    }
    this.trustedKey = trustedKey;
    this.expectedSignerKeyId = expectedSignerKeyId;
    this.minimumVersion = minimumVersion;
    this.minimumVersionSegments = parseVersion(minimumVersion);
  }

  public MediaVerificationResult verify(MediaManifest manifest, byte[] payload) {
    if (manifest == null) {
      throw new QuarantineException("media manifest must not be null");
    }
    if (payload == null || payload.length == 0) {
      throw new QuarantineException("payload must not be null or empty");
    }
    requireNonBlank(manifest.artifactId(), "artifactId");
    requireNonBlank(manifest.version(), "version");
    requireNonBlank(manifest.sha256Hex(), "sha256Hex");
    requireNonBlank(manifest.signerKeyId(), "signerKeyId");
    if (manifest.signature() == null || manifest.signature().length == 0) {
      throw new QuarantineException("signature must not be null or empty");
    }
    if (!expectedSignerKeyId.equals(manifest.signerKeyId())) {
      throw new QuarantineException(
          "untrusted signer: '"
              + manifest.signerKeyId()
              + "' (expected '"
              + expectedSignerKeyId
              + "')");
    }
    int[] versionSegments;
    try {
      versionSegments = parseVersion(manifest.version());
    } catch (IllegalArgumentException e) {
      throw new QuarantineException(e.getMessage(), e);
    }
    if (compareVersions(versionSegments, minimumVersionSegments) < 0) {
      throw new QuarantineException(
          "downgrade protection: version '"
              + manifest.version()
              + "' is below minimum version '"
              + minimumVersion
              + "'");
    }
    String actualSha256Hex = sha256Hex(payload);
    String expectedSha256Hex = manifest.sha256Hex().trim().toLowerCase(Locale.ROOT);
    if (!actualSha256Hex.equals(expectedSha256Hex)) {
      throw new QuarantineException(
          "hash mismatch: manifest sha256Hex does not match payload digest");
    }
    try {
      Signature verifier = Signature.getInstance("SHA256withRSA");
      verifier.initVerify(trustedKey);
      verifier.update(payload);
      if (!verifier.verify(manifest.signature())) {
        throw new QuarantineException("signature invalid: verification failed");
      }
    } catch (QuarantineException e) {
      throw e;
    } catch (GeneralSecurityException | RuntimeException e) {
      throw new QuarantineException("signature invalid: verification failed", e);
    }
    return new MediaVerificationResult(manifest.artifactId(), manifest.version(), true);
  }

  static String sha256Hex(byte[] data) {
    if (data == null) {
      throw new IllegalArgumentException("data must not be null");
    }
    try {
      MessageDigest digest = MessageDigest.getInstance("SHA-256");
      return HexFormat.of().formatHex(digest.digest(data));
    } catch (NoSuchAlgorithmException e) {
      throw new IllegalStateException("SHA-256 digest unavailable", e);
    }
  }

  private static int[] parseVersion(String version) {
    if (version == null || version.isBlank()) {
      throw new IllegalArgumentException("malformed version: version must not be null or blank");
    }
    String[] parts = version.split("\\.", -1);
    int[] segments = new int[parts.length];
    for (int i = 0; i < parts.length; i++) {
      String part = parts[i];
      if (part.isEmpty()) {
        throw new IllegalArgumentException("malformed version: '" + version + "' (empty segment)");
      }
      for (int j = 0; j < part.length(); j++) {
        char c = part.charAt(j);
        if (c < '0' || c > '9') {
          throw new IllegalArgumentException(
              "malformed version: '"
                  + version
                  + "' (non-numeric or negative segment '"
                  + part
                  + "')");
        }
      }
      try {
        segments[i] = Integer.parseInt(part);
      } catch (NumberFormatException e) {
        throw new IllegalArgumentException(
            "malformed version: '" + version + "' (segment out of range '" + part + "')", e);
      }
    }
    return segments;
  }

  private static int compareVersions(int[] version, int[] other) {
    int length = Math.max(version.length, other.length);
    for (int i = 0; i < length; i++) {
      int left = i < version.length ? version[i] : 0;
      int right = i < other.length ? other[i] : 0;
      if (left != right) {
        return Integer.compare(left, right);
      }
    }
    return 0;
  }

  private static void requireNonBlank(String value, String fieldName) {
    if (value == null || value.isBlank()) {
      throw new QuarantineException(fieldName + " must not be null or blank");
    }
  }
}
