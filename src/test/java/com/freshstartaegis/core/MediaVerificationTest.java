package com.freshstartaegis.core;

import com.freshstartaegis.core.application.MediaVerificationService;
import com.freshstartaegis.core.domain.MediaManifest;
import com.freshstartaegis.core.domain.MediaVerificationResult;
import com.freshstartaegis.core.domain.QuarantineException;
import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.security.KeyPair;
import java.security.KeyPairGenerator;
import java.security.MessageDigest;
import java.security.PrivateKey;
import java.security.Signature;
import java.util.HexFormat;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.Test;

// SYNTHETIC test keys only: ephemeral RSA 2048 key pairs are generated in memory in @BeforeAll
// and discarded after the run. They are never persisted or committed, and are never production
// keys. The signer id below is only a fixture label for the expected-signer check.
class MediaVerificationTest {

  private static final String ARTIFACT_ID = "synthetic-install-media";
  private static final String SIGNER_ID = "prod-key";
  private static final String VALID_VERSION = "2.0.1";
  private static final String PAYLOAD_TEXT = "synthetic-install-media-payload";

  private static KeyPair trustedKeyPair;
  private static KeyPair untrustedKeyPair;

  @BeforeAll
  static void generateSyntheticKeys() throws GeneralSecurityException {
    KeyPairGenerator generator = KeyPairGenerator.getInstance("RSA");
    generator.initialize(2048);
    trustedKeyPair = generator.generateKeyPair();
    untrustedKeyPair = generator.generateKeyPair();
  }

  @Test
  void validSignedManifestIsAccepted() throws GeneralSecurityException {
    byte[] payload = payload();
    MediaManifest manifest =
        manifestFor(payload, VALID_VERSION, SIGNER_ID, trustedKeyPair.getPrivate());

    MediaVerificationResult result = service().verify(manifest, payload);

    Assertions.assertEquals(ARTIFACT_ID, result.artifactId());
    Assertions.assertEquals(VALID_VERSION, result.version());
    Assertions.assertTrue(result.accepted());
  }

  @Test
  void tamperedPayloadIsQuarantined() throws GeneralSecurityException {
    byte[] payload = payload();
    MediaManifest manifest =
        manifestFor(payload, VALID_VERSION, SIGNER_ID, trustedKeyPair.getPrivate());
    byte[] tampered = "synthetic-install-media-payload-TAMPERED".getBytes(StandardCharsets.UTF_8);

    Assertions.assertThrows(QuarantineException.class, () -> service().verify(manifest, tampered));
  }

  @Test
  void signatureForOtherBytesIsQuarantinedEvenWhenHashMatchesTamperedPayload()
      throws GeneralSecurityException {
    byte[] payload = payload();
    byte[] tampered = "synthetic-install-media-payload-TAMPERED".getBytes(StandardCharsets.UTF_8);
    MediaManifest manifest =
        new MediaManifest(
            ARTIFACT_ID,
            VALID_VERSION,
            independentSha256Hex(tampered),
            SIGNER_ID,
            sign(payload, trustedKeyPair.getPrivate()));

    QuarantineException exception =
        Assertions.assertThrows(
            QuarantineException.class, () -> service().verify(manifest, tampered));
    Assertions.assertTrue(
        exception.getMessage().contains("signature invalid"), exception.getMessage());
  }

  @Test
  void wrongSignerKeyIsQuarantined() throws GeneralSecurityException {
    byte[] payload = payload();
    MediaManifest manifest =
        manifestFor(payload, VALID_VERSION, SIGNER_ID, untrustedKeyPair.getPrivate());

    QuarantineException exception =
        Assertions.assertThrows(
            QuarantineException.class, () -> service().verify(manifest, payload));
    Assertions.assertTrue(
        exception.getMessage().contains("signature invalid"), exception.getMessage());
  }

  @Test
  void hashMismatchIsQuarantined() throws GeneralSecurityException {
    byte[] payload = payload();
    byte[] other = "some-other-payload".getBytes(StandardCharsets.UTF_8);
    MediaManifest manifest =
        new MediaManifest(
            ARTIFACT_ID,
            VALID_VERSION,
            independentSha256Hex(other),
            SIGNER_ID,
            sign(payload, trustedKeyPair.getPrivate()));

    QuarantineException exception =
        Assertions.assertThrows(
            QuarantineException.class, () -> service().verify(manifest, payload));
    Assertions.assertTrue(exception.getMessage().contains("hash mismatch"), exception.getMessage());
  }

  @Test
  void downgradeBelowMinimumVersionIsQuarantined() throws GeneralSecurityException {
    byte[] payload = payload();
    MediaManifest manifest = manifestFor(payload, "1.9.9", SIGNER_ID, trustedKeyPair.getPrivate());

    QuarantineException exception =
        Assertions.assertThrows(
            QuarantineException.class, () -> service().verify(manifest, payload));
    Assertions.assertTrue(exception.getMessage().contains("downgrade"), exception.getMessage());
  }

  @Test
  void malformedVersionIsQuarantined() throws GeneralSecurityException {
    byte[] payload = payload();
    MediaManifest manifest = manifestFor(payload, "2.x", SIGNER_ID, trustedKeyPair.getPrivate());

    QuarantineException exception =
        Assertions.assertThrows(
            QuarantineException.class, () -> service().verify(manifest, payload));
    Assertions.assertTrue(
        exception.getMessage().contains("malformed version"), exception.getMessage());
  }

  @Test
  void blankSignerKeyIdIsQuarantined() throws GeneralSecurityException {
    byte[] payload = payload();
    MediaManifest manifest = manifestFor(payload, VALID_VERSION, "  ", trustedKeyPair.getPrivate());

    QuarantineException exception =
        Assertions.assertThrows(
            QuarantineException.class, () -> service().verify(manifest, payload));
    Assertions.assertTrue(exception.getMessage().contains("signerKeyId"), exception.getMessage());
  }

  @Test
  void signerIdMismatchIsQuarantinedDespiteValidSignatureByTrustedKey()
      throws GeneralSecurityException {
    byte[] payload = payload();
    MediaManifest manifest =
        manifestFor(payload, VALID_VERSION, "other", trustedKeyPair.getPrivate());

    QuarantineException exception =
        Assertions.assertThrows(
            QuarantineException.class, () -> service().verify(manifest, payload));
    Assertions.assertTrue(
        exception.getMessage().contains("untrusted signer"), exception.getMessage());
  }

  @Test
  void emptyPayloadIsQuarantined() throws GeneralSecurityException {
    byte[] payload = payload();
    MediaManifest manifest =
        manifestFor(payload, VALID_VERSION, SIGNER_ID, trustedKeyPair.getPrivate());

    QuarantineException exception =
        Assertions.assertThrows(
            QuarantineException.class, () -> service().verify(manifest, new byte[0]));
    Assertions.assertTrue(exception.getMessage().contains("payload"), exception.getMessage());
    Assertions.assertThrows(QuarantineException.class, () -> service().verify(manifest, null));
  }

  @Test
  void constructorRejectsNullKeyBlankSignerBlankMinimumAndMalformedMinimumVersion() {
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> new MediaVerificationService(null, SIGNER_ID, "2.0"));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new MediaVerificationService(trustedKeyPair.getPublic(), "  ", "2.0"));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new MediaVerificationService(trustedKeyPair.getPublic(), SIGNER_ID, "  "));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> new MediaVerificationService(trustedKeyPair.getPublic(), SIGNER_ID, "2.x"));
  }

  private static MediaVerificationService service() {
    return new MediaVerificationService(trustedKeyPair.getPublic(), SIGNER_ID, "2.0");
  }

  private static byte[] payload() {
    return PAYLOAD_TEXT.getBytes(StandardCharsets.UTF_8);
  }

  private static byte[] sign(byte[] payload, PrivateKey privateKey)
      throws GeneralSecurityException {
    Signature signer = Signature.getInstance("SHA256withRSA");
    signer.initSign(privateKey);
    signer.update(payload);
    return signer.sign();
  }

  private static MediaManifest manifestFor(
      byte[] payload, String version, String signerKeyId, PrivateKey key)
      throws GeneralSecurityException {
    return new MediaManifest(
        ARTIFACT_ID, version, independentSha256Hex(payload), signerKeyId, sign(payload, key));
  }

  private static String independentSha256Hex(byte[] data) throws GeneralSecurityException {
    MessageDigest digest = MessageDigest.getInstance("SHA-256");
    return HexFormat.of().formatHex(digest.digest(data));
  }
}
