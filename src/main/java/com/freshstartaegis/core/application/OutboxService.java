package com.freshstartaegis.core.application;

import com.fasterxml.jackson.core.JsonProcessingException;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.fasterxml.jackson.databind.node.ObjectNode;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.FlushStats;
import com.freshstartaegis.core.domain.IdentityPort;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.OutboxRecord;
import com.freshstartaegis.core.domain.OutboxState;
import com.freshstartaegis.core.infrastructure.adapters.http.HttpTransport;
import java.time.Instant;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * In-memory outbound SOC outbox (RL08 section 2: outbound-only, store-and-forward event egress;
 * RL04 section 6 overload semantics).
 *
 * <p>Path enforced here: {@code QUEUED -> SENT} when the transport acknowledges a flush attempt,
 * {@code QUEUED -> QUEUED} (retry) when an attempt fails below {@link #MAX_ATTEMPTS}, and {@code
 * QUEUED -> DEAD} when the {@code MAX_ATTEMPTS}-th attempt fails. A record is marked {@code SENT}
 * only after {@link HttpTransport#send} returns without raising (ack-before-discard: in this stub a
 * normal return is the ack, and the real {@code JdkHttpTransport} raises on HTTP error status); a
 * failed attempt never discards the record. {@code DEAD} records are retained as dead letters for
 * inspection, never silently dropped, and are never retried. Every flush attempt ends in exactly
 * one counted outcome in the returned {@link FlushStats} ({@code attempted == sent + failed +
 * deadLettered}); a transport {@link RuntimeException} for one record is caught, counted and
 * audited, and the flush continues with the next queued record of the tenant (in insertion order).
 * Events of other tenants are never attempted by a tenant flush.
 *
 * <p>{@code attempts} counts failed attempts only: a successful attempt leaves it unchanged, so a
 * record sent after two failures remains {@code SENT} with {@code attempts == 2} (its {@code
 * lastError} likewise retains the most recent failure message). No method reads a clock; every
 * instant is caller-supplied.
 *
 * <p>Authorization gate (S5, deny-by-default): every mutating method first requires a non-blank
 * actor (blank actor raises {@link IllegalArgumentException} before any authorization check and
 * writes no audit record) and {@code identityPort.authorize(actor, action)} for its per-action gate
 * ({@code "outbox.enqueue"} for {@link #enqueue}, {@code "outbox.flush"} for {@link #flushTenant}).
 * A denied actor is audited as {@code AUTH_DENIED} (target is the attempted tenant id, or the
 * literal {@code "outbox"} when that tenant is null/blank; detail is the authorize action string)
 * and then rejected with {@code IllegalStateException("unauthorized")}; nothing is mutated and no
 * sequence number is consumed. The gate runs before field checks: for {@code enqueue} the attempted
 * tenant is taken from the event when present (a null event yields the {@code "outbox"} target),
 * and the null-event check runs after the gate.
 *
 * <p>Enqueue is idempotent on {@code (tenantId, eventId)}: enqueueing a tenant/event pair that is
 * already known in any state returns the existing record unchanged (audited {@code
 * ENQUEUE_DEDUPED}) and consumes no sequence number. New records get deterministic ids {@code
 * "outbox-1"}, {@code "outbox-2"}, ... in creation order; only a newly created record consumes a
 * sequence number. The payload captured at enqueue time is the JSON document sent verbatim on every
 * attempt: {@code eventId}, {@code tenantId}, {@code schemaVersion}, {@code sourceType}, {@code
 * sensorId}, {@code vendorEventId}, {@code disposition} (enum name), {@code flowId}, {@code
 * assetRef}, {@code ruleId} and {@code ruleVersion}, with null fields omitted except {@code
 * eventId}/{@code tenantId}/{@code disposition}, which are always present (validated non-blank for
 * the first two; a null disposition is written as JSON {@code null}). Successful enqueue is audited
 * {@code ENQUEUED} with the event id as detail; the flush outcomes are audited {@code SENT} (detail
 * {@code "sent"} — the response body is never logged), {@code FLUSH_FAILED} and {@code DEAD_LETTER}
 * (detail is the transport error message), each targeted at the message id.
 *
 * <p>Stub limits: this outbox is in-memory only (a restart loses queued records — no durable
 * bounded store, backoff, priority ordering or bound enforcement yet; a flush walks the tenant's
 * queued records in insertion order). The passive lookups {@link #get(String)}, {@link
 * #pending(String)}, {@link #deadLetters()} and {@link #auditTrail()} are not gated, consistent
 * with the other lifecycle services; {@code pending} fails closed (a null/blank tenant matches
 * nothing).
 */
public final class OutboxService {

  public static final int MAX_ATTEMPTS = 3;

  private static final String ENQUEUE_ACTION = "outbox.enqueue";
  private static final String FLUSH_ACTION = "outbox.flush";
  private static final ObjectMapper MAPPER = new ObjectMapper();

  private final IdentityPort identityPort;
  private final HttpTransport transport;
  private final Map<String, OutboxRecord> recordsByMessageId = new LinkedHashMap<>();
  private final List<AuditRecord> auditRecords = new ArrayList<>();
  private int nextSequence;

  public OutboxService(IdentityPort identityPort, HttpTransport transport) {
    if (identityPort == null) {
      throw new IllegalArgumentException("identityPort must not be null");
    }
    if (transport == null) {
      throw new IllegalArgumentException("transport must not be null");
    }
    this.identityPort = identityPort;
    this.transport = transport;
  }

  /**
   * Queues {@code event} for store-and-forward delivery to the SOC, or returns the existing record
   * unchanged when its {@code (tenantId, eventId)} pair is already known in any state.
   */
  public OutboxRecord enqueue(NormalizedEvent event, String actor, Instant at) {
    String attemptedTenant = event == null ? null : event.tenantId();
    requireAuthorized(actor, ENQUEUE_ACTION, attemptedTenant, at);
    if (event == null) {
      throw new IllegalArgumentException("event must not be null");
    }
    requireNonBlank(event.tenantId(), "tenantId");
    requireNonBlank(event.eventId(), "eventId");
    for (OutboxRecord existing : recordsByMessageId.values()) {
      if (existing.tenantId().equals(event.tenantId())
          && existing.eventId().equals(event.eventId())) {
        addAudit(
            actor,
            "ENQUEUE_DEDUPED",
            existing.messageId(),
            at,
            event.eventId(),
            existing.tenantId());
        return existing;
      }
    }
    String messageId = "outbox-" + (++nextSequence);
    OutboxRecord created =
        new OutboxRecord(
            messageId,
            event.tenantId(),
            event.eventId(),
            payloadJson(event),
            OutboxState.QUEUED,
            0,
            null,
            at,
            at);
    recordsByMessageId.put(messageId, created);
    addAudit(actor, "ENQUEUED", messageId, at, event.eventId(), event.tenantId());
    return created;
  }

  /**
   * Attempts delivery of every {@code QUEUED} record of {@code tenantId}, in insertion order, via
   * {@code PUT /tenants/<tenantId>/events/<eventId>} with the payload captured at enqueue time, and
   * returns the counted outcomes of this flush.
   */
  public FlushStats flushTenant(String tenantId, String actor, Instant at) {
    requireAuthorized(actor, FLUSH_ACTION, tenantId, at);
    requireNonBlank(tenantId, "tenantId");
    List<OutboxRecord> due = new ArrayList<>();
    for (OutboxRecord record : recordsByMessageId.values()) {
      if (record.state() == OutboxState.QUEUED && tenantId.equals(record.tenantId())) {
        due.add(record);
      }
    }
    int attempted = 0;
    int sent = 0;
    int failed = 0;
    int deadLettered = 0;
    for (OutboxRecord record : due) {
      attempted++;
      try {
        transport.send(
            "PUT", "/tenants/" + tenantId + "/events/" + record.eventId(), record.payloadJson());
        OutboxRecord updated =
            record.withState(OutboxState.SENT, record.attempts(), record.lastError(), at);
        recordsByMessageId.put(record.messageId(), updated);
        addAudit(actor, "SENT", record.messageId(), at, "sent", record.tenantId());
        sent++;
      } catch (RuntimeException e) {
        int newAttempts = record.attempts() + 1;
        String error = e.getMessage();
        if (newAttempts >= MAX_ATTEMPTS) {
          recordsByMessageId.put(
              record.messageId(), record.withState(OutboxState.DEAD, newAttempts, error, at));
          addAudit(actor, "DEAD_LETTER", record.messageId(), at, error, record.tenantId());
          deadLettered++;
        } else {
          recordsByMessageId.put(
              record.messageId(), record.withState(OutboxState.QUEUED, newAttempts, error, at));
          addAudit(actor, "FLUSH_FAILED", record.messageId(), at, error, record.tenantId());
          failed++;
        }
      }
    }
    return new FlushStats(attempted, sent, failed, deadLettered);
  }

  /**
   * Returns the record for {@code messageId}; unknown ids raise {@link IllegalArgumentException}.
   */
  public OutboxRecord get(String messageId) {
    return requireRecord(messageId);
  }

  /**
   * Returns an unmodifiable copy of the {@code QUEUED} records of {@code tenantId}, in insertion
   * order; a null/blank tenant matches nothing (fail-closed).
   */
  public List<OutboxRecord> pending(String tenantId) {
    if (tenantId == null || tenantId.isBlank()) {
      return List.of();
    }
    List<OutboxRecord> matches = new ArrayList<>();
    for (OutboxRecord record : recordsByMessageId.values()) {
      if (record.state() == OutboxState.QUEUED && tenantId.equals(record.tenantId())) {
        matches.add(record);
      }
    }
    return List.copyOf(matches);
  }

  /** Returns an unmodifiable copy of all {@code DEAD} records, in insertion order. */
  public List<OutboxRecord> deadLetters() {
    List<OutboxRecord> matches = new ArrayList<>();
    for (OutboxRecord record : recordsByMessageId.values()) {
      if (record.state() == OutboxState.DEAD) {
        matches.add(record);
      }
    }
    return List.copyOf(matches);
  }

  public List<AuditRecord> auditTrail() {
    return List.copyOf(auditRecords);
  }

  private void requireAuthorized(String actor, String action, String tenantIdForAudit, Instant at) {
    requireNonBlank(actor, "actor");
    if (!identityPort.authorize(actor, action)) {
      String target = blankToNull(tenantIdForAudit) == null ? "outbox" : tenantIdForAudit;
      addAudit(actor, "AUTH_DENIED", target, at, action, blankToNull(tenantIdForAudit));
      throw new IllegalStateException("unauthorized");
    }
  }

  private OutboxRecord requireRecord(String messageId) {
    requireNonBlank(messageId, "messageId");
    OutboxRecord record = recordsByMessageId.get(messageId);
    if (record == null) {
      throw new IllegalArgumentException("unknown messageId: " + messageId);
    }
    return record;
  }

  private static String payloadJson(NormalizedEvent event) {
    ObjectNode document = MAPPER.createObjectNode();
    document.put("eventId", event.eventId());
    document.put("tenantId", event.tenantId());
    putIfNonNull(document, "schemaVersion", event.schemaVersion());
    putIfNonNull(document, "sourceType", event.sourceType());
    putIfNonNull(document, "sensorId", event.sensorId());
    putIfNonNull(document, "vendorEventId", event.vendorEventId());
    document.put(
        "disposition", event.disposition() == null ? (String) null : event.disposition().name());
    putIfNonNull(document, "flowId", event.flowId());
    putIfNonNull(document, "assetRef", event.assetRef());
    putIfNonNull(document, "ruleId", event.ruleId());
    putIfNonNull(document, "ruleVersion", event.ruleVersion());
    try {
      return MAPPER.writeValueAsString(document);
    } catch (JsonProcessingException e) {
      throw new IllegalStateException("failed to serialize outbox payload", e);
    }
  }

  private static void putIfNonNull(ObjectNode document, String field, String value) {
    if (value != null) {
      document.put(field, value);
    }
  }

  private void addAudit(
      String actor, String action, String targetId, Instant at, String detail, String tenantId) {
    auditRecords.add(new AuditRecord(actor, action, targetId, at, detail, tenantId));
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
