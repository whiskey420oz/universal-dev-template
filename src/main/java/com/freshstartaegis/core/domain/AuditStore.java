package com.freshstartaegis.core.domain;

import java.util.List;

/**
 * Audit trail store port: persistence behind each lifecycle service's {@code auditTrail()}, so
 * audit records survive a restart when a durable implementation is wired.
 *
 * <p>Append-only contract (D5-style immutability): records are only ever appended, never updated or
 * deleted, and this port deliberately exposes no update, delete, clear or replace operation. An
 * audit record is a historical fact about an action that already happened; rewriting history would
 * defeat the trail. {@link AuditRecord} is itself immutable, and implementations return defensive
 * copies from {@link #findAll()} so a caller cannot mutate the stored trail through a returned
 * list.
 *
 * <p>Each service owns its own {@code AuditStore} instance: {@link AuditRecord} has no "source
 * service" component, so two services sharing one store (same file and namespace in the SQLite
 * implementation) would see each other's records intermixed in insertion order and each {@code
 * auditTrail()} would change meaning. Wiring must give every service a disjoint store.
 *
 * <p>Implementations must preserve insertion order: {@link #findAll()} returns records in the order
 * they were appended. Records round-trip losslessly, including null components (notably a null
 * {@code tenantId} on an {@code AUTH_DENIED} audit against an unknown target, which must stay
 * distinct from a blank tenant id).
 *
 * <p>Callers depend only on this interface, never on a concrete implementation.
 */
public interface AuditStore {

  /**
   * Appends {@code record} to the end of the trail.
   *
   * @throws IllegalArgumentException if {@code record} is null
   */
  void append(AuditRecord record);

  /** Returns all records in the store in insertion (append) order, as a defensive copy. */
  List<AuditRecord> findAll();

  /** Returns the total number of records in the store. */
  int count();
}
