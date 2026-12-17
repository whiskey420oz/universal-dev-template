package com.freshstartaegis.core;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ObjectNode;
import com.freshstartaegis.core.application.MediaVerificationService;
import com.freshstartaegis.core.application.PolicyLifecycleService;
import com.freshstartaegis.core.application.SignedPolicyPullService;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.Policy;
import com.freshstartaegis.core.domain.PolicyState;
import com.freshstartaegis.core.domain.QuarantineException;
import com.freshstartaegis.core.infrastructure.adapters.http.HttpTransport;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryAuditStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryPolicyStore;
import com.freshstartaegis.core.infrastructure.stubs.StubIdentityPort;
import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.security.KeyPair;
import java.security.KeyPairGenerator;
import java.security.MessageDigest;
import java.security.PrivateKey;
import java.security.Signature;
import java.time.Instant;
import java.util.ArrayList;
import java.util.Base64;
import java.util.HexFormat;
import java.util.List;
import java.util.Optional;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.Test;

// SYNTHETIC test keys only: an ephemeral RSA 2048 key pair is generated in memory in @BeforeAll
// and discarded after the run. It is never persisted or committed, and is never a production key.
// The signer id below is only a fixture label for the expected-signer check.
class SignedPolicyPullTest {

  private static final String ARTIFACT_ID = "synthetic-policy-bundle";
  private static final String SIGNER_ID = "prod-key";
  private static final String POLICY_ID = "policy-1";
  private static final String TENANT_A = "tenant-a";
  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");
  private static final ObjectMapper MAPPER = new ObjectMapper();

  private static KeyPair trustedKeyPair;

  @BeforeAll
  static void generateSyntheticKeys() throws GeneralSecurityException {
    KeyPairGenerator generator = KeyPairGenerator.getInstance("RSA");
    generator.initialize(2048);
    trustedKeyPair = generator.generateKeyPair();
  }

  /** Records every call and always returns the configured response body. */
  private static final class FakeTransport implements HttpTransport {

    private final String response;
    private final List<String> methods = new ArrayList<>();
    private final List<String> uris = new ArrayList<>();
    private final List<String> bodies = new ArrayList<>();

    private FakeTransport(String response) {
      this.response = response;
    }

    @Override
    public String send(String method, String uri, String body) {
      methods.add(method);
      uris.add(uri);
      bodies.add(body);
      return response;
    }

    private int calls() {
      return methods.size();
    }
  }

  @Test
  void happyPathPullsVerifiesAndDeploys() throws Exception {
    FakeTransport transport =
        new FakeTransport(
            buildEnvelope(
                trustedKeyPair.getPrivate(),
                SIGNER_ID,
                "2.0",
                POLICY_ID,
                "deny",
                null,
                TENANT_A,
                false));
    PolicyLifecycleService policies =
        new PolicyLifecycleService(
            new AllowAllIdentityPort(), new InMemoryPolicyStore(), new InMemoryAuditStore());
    SignedPolicyPullService service =
        new SignedPolicyPullService(
            new AllowAllIdentityPort(),
            transport,
            verifier("2.0"),
            policies,
            new InMemoryAuditStore());

    Policy deployed = service.pullAndDeploy(TENANT_A, "admin", AT);

    Assertions.assertEquals(PolicyState.DEPLOYED, deployed.state());
    Assertions.assertEquals(POLICY_ID, deployed.policyId());
    Assertions.assertEquals("2.0", deployed.version());
    Assertions.assertEquals(TENANT_A, deployed.tenantId());
    Assertions.assertNull(deployed.indicatorRef());

    Optional<Policy> deployedScoped = policies.deployedPolicy(TENANT_A);
    Assertions.assertTrue(deployedScoped.isPresent());
    Assertions.assertEquals("2.0", deployedScoped.get().version());

    Assertions.assertEquals(1, transport.calls());
    Assertions.assertEquals("GET", transport.methods.get(0));
    Assertions.assertEquals("/tenants/tenant-a/policy-bundle", transport.uris.get(0));
    Assertions.assertNull(transport.bodies.get(0));

    Assertions.assertTrue(
        service.auditTrail().stream()
            .anyMatch(
                record ->
                    "POLICY_PULLED".equals(record.action()) && POLICY_ID.equals(record.detail())));
  }

  @Test
  void tamperedActionIsQuarantinedAndNothingIsDeployed() throws Exception {
    FakeTransport transport =
        new FakeTransport(
            buildEnvelope(
                trustedKeyPair.getPrivate(),
                SIGNER_ID,
                "2.0",
                POLICY_ID,
                "deny",
                "indicator-1",
                TENANT_A,
                true));
    PolicyLifecycleService policies =
        new PolicyLifecycleService(
            new AllowAllIdentityPort(), new InMemoryPolicyStore(), new InMemoryAuditStore());
    SignedPolicyPullService service =
        new SignedPolicyPullService(
            new AllowAllIdentityPort(),
            transport,
            verifier("2.0"),
            policies,
            new InMemoryAuditStore());

    Assertions.assertThrows(
        QuarantineException.class, () -> service.pullAndDeploy(TENANT_A, "admin", AT));

    Assertions.assertTrue(policies.deployedPolicy(TENANT_A).isEmpty());
    Assertions.assertTrue(policies.auditTrail().isEmpty());
  }

  @Test
  void downgradedVersionIsQuarantinedAndNothingIsDeployed() throws Exception {
    FakeTransport transport =
        new FakeTransport(
            buildEnvelope(
                trustedKeyPair.getPrivate(),
                SIGNER_ID,
                "1.9",
                POLICY_ID,
                "deny",
                null,
                TENANT_A,
                false));
    PolicyLifecycleService policies =
        new PolicyLifecycleService(
            new AllowAllIdentityPort(), new InMemoryPolicyStore(), new InMemoryAuditStore());
    SignedPolicyPullService service =
        new SignedPolicyPullService(
            new AllowAllIdentityPort(),
            transport,
            verifier("2.0"),
            policies,
            new InMemoryAuditStore());

    Assertions.assertThrows(
        QuarantineException.class, () -> service.pullAndDeploy(TENANT_A, "admin", AT));

    Assertions.assertTrue(policies.deployedPolicy(TENANT_A).isEmpty());
    Assertions.assertTrue(policies.auditTrail().isEmpty());
  }

  @Test
  void tenantMismatchIsQuarantinedWithoutAnyLifecycleCall() throws Exception {
    FakeTransport transport =
        new FakeTransport(
            buildEnvelope(
                trustedKeyPair.getPrivate(),
                SIGNER_ID,
                "2.0",
                POLICY_ID,
                "deny",
                null,
                "tenant-b",
                false));
    PolicyLifecycleService policies =
        new PolicyLifecycleService(
            new AllowAllIdentityPort(), new InMemoryPolicyStore(), new InMemoryAuditStore());
    SignedPolicyPullService service =
        new SignedPolicyPullService(
            new AllowAllIdentityPort(),
            transport,
            verifier("2.0"),
            policies,
            new InMemoryAuditStore());

    QuarantineException exception =
        Assertions.assertThrows(
            QuarantineException.class, () -> service.pullAndDeploy(TENANT_A, "admin", AT));

    Assertions.assertTrue(
        exception.getMessage().contains("tenant mismatch"), exception.getMessage());
    Assertions.assertEquals(1, transport.calls());
    Assertions.assertTrue(policies.auditTrail().isEmpty());
    Assertions.assertTrue(policies.deployedPolicy(TENANT_A).isEmpty());
  }

  @Test
  void deniedActorIsRejectedBeforeAnyTransportCall() throws Exception {
    FakeTransport transport =
        new FakeTransport(
            buildEnvelope(
                trustedKeyPair.getPrivate(),
                SIGNER_ID,
                "2.0",
                POLICY_ID,
                "deny",
                null,
                TENANT_A,
                false));
    StubIdentityPort denied = new StubIdentityPort();
    PolicyLifecycleService policies =
        new PolicyLifecycleService(denied, new InMemoryPolicyStore(), new InMemoryAuditStore());
    SignedPolicyPullService service =
        new SignedPolicyPullService(
            denied, transport, verifier("2.0"), policies, new InMemoryAuditStore());

    IllegalStateException exception =
        Assertions.assertThrows(
            IllegalStateException.class, () -> service.pullAndDeploy(TENANT_A, "admin", AT));

    Assertions.assertEquals("unauthorized", exception.getMessage());
    Assertions.assertEquals(0, transport.calls());
    Assertions.assertEquals(1, service.auditTrail().size());
    AuditRecord deniedRecord = service.auditTrail().get(0);
    Assertions.assertEquals("AUTH_DENIED", deniedRecord.action());
    Assertions.assertEquals(TENANT_A, deniedRecord.targetId());
    Assertions.assertEquals("policy.pull", deniedRecord.detail());
    Assertions.assertEquals(TENANT_A, deniedRecord.tenantId());
  }

  @Test
  void malformedEnvelopeJsonIsQuarantined() {
    FakeTransport transport = new FakeTransport("{not valid json");
    PolicyLifecycleService policies =
        new PolicyLifecycleService(
            new AllowAllIdentityPort(), new InMemoryPolicyStore(), new InMemoryAuditStore());
    SignedPolicyPullService service =
        new SignedPolicyPullService(
            new AllowAllIdentityPort(),
            transport,
            verifier("2.0"),
            policies,
            new InMemoryAuditStore());

    Assertions.assertThrows(
        QuarantineException.class, () -> service.pullAndDeploy(TENANT_A, "admin", AT));

    Assertions.assertTrue(policies.deployedPolicy(TENANT_A).isEmpty());
    Assertions.assertTrue(policies.auditTrail().isEmpty());
  }

  @Test
  void constructorRejectsNullDependencies() {
    FakeTransport transport = new FakeTransport("{}");
    MediaVerificationService verifier = verifier("2.0");
    PolicyLifecycleService policies =
        new PolicyLifecycleService(
            new AllowAllIdentityPort(), new InMemoryPolicyStore(), new InMemoryAuditStore());

    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new SignedPolicyPullService(
                null, transport, verifier, policies, new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new SignedPolicyPullService(
                new AllowAllIdentityPort(), null, verifier, policies, new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new SignedPolicyPullService(
                new AllowAllIdentityPort(), transport, null, policies, new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new SignedPolicyPullService(
                new AllowAllIdentityPort(), transport, verifier, null, new InMemoryAuditStore()));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () ->
            new SignedPolicyPullService(
                new AllowAllIdentityPort(), transport, verifier, policies, null));
  }

  private static MediaVerificationService verifier(String minimumVersion) {
    return new MediaVerificationService(trustedKeyPair.getPublic(), SIGNER_ID, minimumVersion);
  }

  /**
   * Builds a signed envelope exactly as the service expects it: the manifest hash and signature are
   * computed over the canonical payload. When {@code tamperAction} is set, the emitted policy
   * action differs from the signed action while the manifest is left unchanged.
   */
  private static String buildEnvelope(
      PrivateKey signingKey,
      String signerId,
      String version,
      String policyId,
      String action,
      String indicatorRef,
      String tenantId,
      boolean tamperAction)
      throws GeneralSecurityException, JsonProcessingException {
    byte[] payload = canonicalPayload(policyId, version, action, indicatorRef, tenantId);

    ObjectNode manifest = MAPPER.createObjectNode();
    manifest.put("artifactId", ARTIFACT_ID);
    manifest.put("version", version);
    manifest.put("sha256Hex", independentSha256Hex(payload));
    manifest.put("signerKeyId", signerId);
    manifest.put("signatureB64", Base64.getEncoder().encodeToString(sign(payload, signingKey)));

    ObjectNode policy = MAPPER.createObjectNode();
    policy.put("policyId", policyId);
    policy.put("version", version);
    policy.put("action", tamperAction ? action + "-tampered" : action);
    if (indicatorRef == null) {
      policy.putNull("indicatorRef");
    } else {
      policy.put("indicatorRef", indicatorRef);
    }
    policy.put("tenantId", tenantId);

    ObjectNode root = MAPPER.createObjectNode();
    root.set("manifest", manifest);
    root.set("policy", policy);
    return MAPPER.writeValueAsString(root);
  }

  private static byte[] canonicalPayload(
      String policyId, String version, String action, String indicatorRef, String tenantId) {
    String canonical =
        policyId
            + "|"
            + version
            + "|"
            + action
            + "|"
            + (indicatorRef == null ? "" : indicatorRef)
            + "|"
            + tenantId;
    return canonical.getBytes(StandardCharsets.UTF_8);
  }

  private static byte[] sign(byte[] payload, PrivateKey privateKey)
      throws GeneralSecurityException {
    Signature signer = Signature.getInstance("SHA256withRSA");
    signer.initSign(privateKey);
    signer.update(payload);
    return signer.sign();
  }

  private static String independentSha256Hex(byte[] data) throws GeneralSecurityException {
    MessageDigest digest = MessageDigest.getInstance("SHA-256");
    return HexFormat.of().formatHex(digest.digest(data));
  }
}
