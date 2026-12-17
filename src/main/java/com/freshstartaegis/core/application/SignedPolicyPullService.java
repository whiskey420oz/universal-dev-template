package com.freshstartaegis.core.application;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.AuditStore;
import com.freshstartaegis.core.domain.IdentityPort;
import com.freshstartaegis.core.domain.MediaManifest;
import com.freshstartaegis.core.domain.Policy;
import com.freshstartaegis.core.domain.PolicyState;
import com.freshstartaegis.core.domain.QuarantineException;
import com.freshstartaegis.core.infrastructure.adapters.http.HttpTransport;
import java.nio.charset.StandardCharsets;
import java.time.Instant;
import java.util.Base64;
import java.util.List;

/**
 * Pulls a signed policy bundle for a tenant and deploys it only after verification (RL06 S0; RL05
 * section 4: signed packages, verify-before-activate, downgrade protection; RL04 section 4
 * lifecycle).
 *
 * <p>Authorization gate (S5, deny-by-default), run first on every call: a blank actor raises {@link
 * IllegalArgumentException} before any authorization check and writes no audit record; an actor not
 * authorized for {@code "policy.pull"} is audited here as {@code AUTH_DENIED} (target is the
 * requested tenant id, or the literal {@code "policy-pull"} when that tenant is null/blank; detail
 * is {@code "policy.pull"}; tenant is the requested tenant id, or {@code null} when blank) and then
 * rejected with {@code IllegalStateException("unauthorized")}. Only after the gate are a blank
 * tenant id and a null instant rejected with {@link IllegalArgumentException}.
 *
 * <p>The bundle is fetched with {@code GET /tenants/<tenantId>/policy-bundle} and a null body. A
 * {@link RuntimeException} from the transport propagates to the caller as-is: it is neither wrapped
 * nor audited here, and no lifecycle call has happened at that point.
 *
 * <p>The response is a JSON envelope with a {@code manifest} object ({@code artifactId}, {@code
 * version}, {@code sha256Hex}, {@code signerKeyId}, {@code signatureB64}) and a {@code policy}
 * object ({@code policyId}, {@code version}, {@code action}, nullable {@code indicatorRef}, {@code
 * tenantId}). Malformed JSON, a non-object envelope, a missing or non-object section, a missing or
 * non-textual required field, and illegal Base64 in {@code signatureB64} all raise {@link
 * QuarantineException}. The envelope's policy tenant must equal the requested tenant, else {@link
 * QuarantineException} with message {@code "tenant mismatch"}.
 *
 * <p>STUB canonicalization: the signed payload is {@code
 * policyId|version|action|indicatorRef|tenantId} (with an empty segment for a null {@code
 * indicatorRef}) encoded as UTF-8, built from the envelope's policy fields. The real signed bundle
 * format is TBD (RL06); this pipe-joined form exists only so the stub envelope, its signer, and
 * {@link MediaVerificationService} agree on the bytes that are hashed and signed. Verification is
 * fail-closed and runs before any lifecycle call: {@link MediaVerificationService#verify} is
 * invoked with the manifest reconstructed from the envelope and the canonical payload, its {@link
 * QuarantineException} propagates unchanged, and no {@code propose}/{@code review}/{@code approve}/
 * {@code deploy} call happens before it succeeds (verify-before-activate).
 *
 * <p>After successful verification the policy is driven through the normal lifecycle as {@code
 * DRAFT} via {@code propose}, {@code review}, {@code approve} and {@code deploy} on {@link
 * PolicyLifecycleService} (whose {@code "policy.manage"} gate therefore also applies), this service
 * audits its own {@code POLICY_PULLED} record (target and detail are the policy id), and the
 * deployed policy is returned. The audit trail here lives in the injected {@link AuditStore} (this
 * service's own disjoint instance, separate from {@link PolicyLifecycleService}'s store) and holds
 * only this service's own {@code AUTH_DENIED}/{@code POLICY_PULLED} records; lifecycle transitions
 * are audited by {@link PolicyLifecycleService} itself. No method reads a clock; the instant is
 * caller-supplied.
 */
public final class SignedPolicyPullService {

  private static final String PULL_ACTION = "policy.pull";
  private static final ObjectMapper MAPPER = new ObjectMapper();

  private final IdentityPort identityPort;
  private final HttpTransport transport;
  private final MediaVerificationService mediaVerifier;
  private final PolicyLifecycleService policies;
  private final AuditStore auditStore;

  public SignedPolicyPullService(
      IdentityPort identityPort,
      HttpTransport transport,
      MediaVerificationService mediaVerifier,
      PolicyLifecycleService policies,
      AuditStore auditStore) {
    if (identityPort == null) {
      throw new IllegalArgumentException("identityPort must not be null");
    }
    if (transport == null) {
      throw new IllegalArgumentException("transport must not be null");
    }
    if (mediaVerifier == null) {
      throw new IllegalArgumentException("mediaVerifier must not be null");
    }
    if (policies == null) {
      throw new IllegalArgumentException("policies must not be null");
    }
    if (auditStore == null) {
      throw new IllegalArgumentException("auditStore must not be null");
    }
    this.identityPort = identityPort;
    this.transport = transport;
    this.mediaVerifier = mediaVerifier;
    this.policies = policies;
    this.auditStore = auditStore;
  }

  /**
   * Fetches, verifies and deploys the signed policy bundle for {@code tenantId}, returning the
   * deployed policy. See the class documentation for the gate, parsing, tenant-binding and
   * verify-before-lifecycle ordering.
   */
  public Policy pullAndDeploy(String tenantId, String actor, Instant at) {
    requireAuthorized(actor, tenantId, at);
    requireNonBlank(tenantId, "tenantId");
    if (at == null) {
      throw new IllegalArgumentException("at must not be null");
    }

    String response = transport.send("GET", "/tenants/" + tenantId + "/policy-bundle", null);

    JsonNode root = parseEnvelope(response);
    JsonNode manifestNode = requiredObject(root, "manifest");
    String artifactId = requiredText(manifestNode, "artifactId");
    String manifestVersion = requiredText(manifestNode, "version");
    String sha256Hex = requiredText(manifestNode, "sha256Hex");
    String signerKeyId = requiredText(manifestNode, "signerKeyId");
    String signatureB64 = requiredText(manifestNode, "signatureB64");

    JsonNode policyNode = requiredObject(root, "policy");
    String policyId = requiredText(policyNode, "policyId");
    String policyVersion = requiredText(policyNode, "version");
    String action = requiredText(policyNode, "action");
    String indicatorRef = optionalText(policyNode, "indicatorRef");
    String policyTenantId = requiredText(policyNode, "tenantId");

    byte[] signatureBytes;
    try {
      signatureBytes = Base64.getDecoder().decode(signatureB64);
    } catch (IllegalArgumentException e) {
      throw new QuarantineException("malformed policy bundle: illegal signatureB64", e);
    }

    if (!tenantId.equals(policyTenantId)) {
      throw new QuarantineException("tenant mismatch");
    }

    // STUB canonicalization (real bundle format TBD, RL06): the pipe-joined policy fields below
    // are the exact bytes the bundle signer hashes and signs.
    String canonical =
        policyId
            + "|"
            + policyVersion
            + "|"
            + action
            + "|"
            + (indicatorRef == null ? "" : indicatorRef)
            + "|"
            + policyTenantId;
    byte[] payload = canonical.getBytes(StandardCharsets.UTF_8);

    mediaVerifier.verify(
        new MediaManifest(artifactId, manifestVersion, sha256Hex, signerKeyId, signatureBytes),
        payload);

    policies.propose(
        new Policy(
            policyId, policyVersion, action, indicatorRef, PolicyState.DRAFT, policyTenantId),
        actor,
        at);
    policies.review(policyId, actor, at);
    policies.approve(policyId, actor, at);
    Policy deployed = policies.deploy(policyId, actor, at);
    addAudit(actor, "POLICY_PULLED", policyId, at, policyId, tenantId);
    return deployed;
  }

  /** Returns an unmodifiable copy of this service's own audit records, in the order written. */
  public List<AuditRecord> auditTrail() {
    return List.copyOf(auditStore.findAll());
  }

  private void requireAuthorized(String actor, String tenantIdForAudit, Instant at) {
    requireNonBlank(actor, "actor");
    if (!identityPort.authorize(actor, PULL_ACTION)) {
      String target = blankToNull(tenantIdForAudit) == null ? "policy-pull" : tenantIdForAudit;
      addAudit(actor, "AUTH_DENIED", target, at, PULL_ACTION, blankToNull(tenantIdForAudit));
      throw new IllegalStateException("unauthorized");
    }
  }

  private static JsonNode parseEnvelope(String response) {
    if (response == null || response.isBlank()) {
      throw new QuarantineException("malformed policy bundle: empty response");
    }
    JsonNode root;
    try {
      root = MAPPER.readTree(response);
    } catch (JsonProcessingException e) {
      throw new QuarantineException("malformed policy bundle: invalid JSON", e);
    }
    if (root == null || !root.isObject()) {
      throw new QuarantineException("malformed policy bundle: envelope must be a JSON object");
    }
    return root;
  }

  private static JsonNode requiredObject(JsonNode parent, String fieldName) {
    JsonNode node = parent.get(fieldName);
    if (node == null || !node.isObject()) {
      throw new QuarantineException(
          "malformed policy bundle: missing required object '" + fieldName + "'");
    }
    return node;
  }

  private static String requiredText(JsonNode parent, String fieldName) {
    JsonNode node = parent.get(fieldName);
    if (node == null || !node.isTextual()) {
      throw new QuarantineException(
          "malformed policy bundle: missing required field '" + fieldName + "'");
    }
    return node.textValue();
  }

  private static String optionalText(JsonNode parent, String fieldName) {
    JsonNode node = parent.get(fieldName);
    if (node == null || node.isNull()) {
      return null;
    }
    if (!node.isTextual()) {
      throw new QuarantineException(
          "malformed policy bundle: field '" + fieldName + "' must be a string or null");
    }
    return node.textValue();
  }

  private void addAudit(
      String actor, String action, String targetId, Instant at, String detail, String tenantId) {
    auditStore.append(new AuditRecord(actor, action, targetId, at, detail, tenantId));
  }

  private static String blankToNull(String value) {
    return value == null || value.isBlank() ? null : value;
  }

  private static void requireNonBlank(String value, String fieldName) {
    if (value == null || value.isBlank()) {
      throw new IllegalArgumentException(fieldName + " must not be null or blank");
    }
  }
}
