package com.freshstartaegis.core;

import com.freshstartaegis.core.application.EnrolmentService;
import com.freshstartaegis.core.domain.AuditRecord;
import com.freshstartaegis.core.domain.EnrolmentRecord;
import com.freshstartaegis.core.domain.EnrolmentState;
import com.freshstartaegis.core.domain.IdentityPort;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryAuditStore;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryEnrolmentStore;
import com.freshstartaegis.core.infrastructure.stubs.StubIdentityPort;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.Assertions;
import org.junit.jupiter.api.Test;

/**
 * Stub enrolment lifecycle semantics shared by C7 / ST-6 / P3-SM-05 (RL07 alias group E): happy
 * path, illegal and unauthenticated transitions rejected, duplicate discovery idempotent.
 */
class EnrolmentLifecycleTest {

  private static final Instant AT = Instant.parse("2026-12-15T00:00:00Z");

  /** Allow-all fake for the {@code admin} operator actor only; everyone else is denied. */
  private static final class AllowAdminIdentityPort implements IdentityPort {

    @Override
    public boolean authenticate(String subjectRef) {
      return "admin".equals(subjectRef);
    }

    @Override
    public boolean authorize(String subjectRef, String action) {
      return "admin".equals(subjectRef) && "enrolment.manage".equals(action);
    }
  }

  @Test
  void happyPathDiscoverToActiveIsAuditedInOrder() {
    EnrolmentService service =
        new EnrolmentService(
            new AllowAdminIdentityPort(), new InMemoryEnrolmentStore(), new InMemoryAuditStore());
    service.discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", AT);
    service.beginEnrolment("ep-1", "admin", AT.plusSeconds(1));
    service.startEnrolment("ep-1", "admin", AT.plusSeconds(2));
    service.markAuthenticated("ep-1", "admin", AT.plusSeconds(3));
    service.markConfigured("ep-1", "admin", AT.plusSeconds(4));
    EnrolmentRecord active = service.markActive("ep-1", "admin", AT.plusSeconds(5));

    Assertions.assertEquals(EnrolmentState.ACTIVE, active.state());
    Assertions.assertEquals(EnrolmentState.ACTIVE, service.get("ep-1").state());
    Assertions.assertEquals(AT.plusSeconds(5), active.lastSeenAt());
    Assertions.assertEquals("agent-1", active.agentName());
    Assertions.assertEquals("vault/agent-1", active.credentialRef());
    Assertions.assertEquals(
        List.of(
            "DISCOVER",
            "BEGIN_ENROLMENT",
            "START_ENROLMENT",
            "AUTHENTICATED",
            "CONFIGURED",
            "ACTIVE"),
        service.auditTrail().stream().map(AuditRecord::action).toList());
  }

  @Test
  void illegalSkipFromDiscoveredToActiveIsRejectedAndStateUnchanged() {
    EnrolmentService service =
        new EnrolmentService(
            new AllowAdminIdentityPort(), new InMemoryEnrolmentStore(), new InMemoryAuditStore());
    service.discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", AT);

    Assertions.assertThrows(
        IllegalStateException.class, () -> service.markActive("ep-1", "admin", AT.plusSeconds(1)));
    Assertions.assertEquals(EnrolmentState.DISCOVERED, service.get("ep-1").state());
    Assertions.assertEquals(1, service.auditTrail().size());
  }

  @Test
  void duplicateDiscoverReturnsExistingRecordUnchanged() {
    EnrolmentService service =
        new EnrolmentService(
            new AllowAdminIdentityPort(), new InMemoryEnrolmentStore(), new InMemoryAuditStore());
    EnrolmentRecord first =
        service.discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", AT);

    EnrolmentRecord again =
        service.discover(
            "ep-1", "agent-other", "vault/other", "tenant-a", "admin", AT.plusSeconds(1));

    Assertions.assertSame(first, again);
    Assertions.assertEquals("agent-1", again.agentName());
    Assertions.assertEquals("vault/agent-1", again.credentialRef());
    Assertions.assertEquals(EnrolmentState.DISCOVERED, again.state());
    Assertions.assertEquals(1, service.endpoints().size());
    Assertions.assertEquals(1, service.auditTrail().size());
    Assertions.assertEquals("DISCOVER", service.auditTrail().get(0).action());
  }

  @Test
  void deniedActorDiscoverIsRejectedAuditedAndStoresNothing() {
    EnrolmentService service =
        new EnrolmentService(
            new StubIdentityPort(), new InMemoryEnrolmentStore(), new InMemoryAuditStore());

    IllegalStateException thrown =
        Assertions.assertThrows(
            IllegalStateException.class,
            () -> service.discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "intruder", AT));

    Assertions.assertEquals("unauthorized", thrown.getMessage());
    Assertions.assertTrue(service.endpoints().isEmpty());
    List<AuditRecord> trail = service.auditTrail();
    Assertions.assertEquals(1, trail.size());
    Assertions.assertEquals("AUTH_DENIED", trail.get(0).action());
    Assertions.assertEquals("intruder", trail.get(0).actor());
    Assertions.assertEquals("ep-1", trail.get(0).targetId());
    Assertions.assertEquals(AT, trail.get(0).at());
  }

  @Test
  void deniedActorTransitionLeavesStateUnchanged() {
    EnrolmentService service =
        new EnrolmentService(
            new AllowAdminIdentityPort(), new InMemoryEnrolmentStore(), new InMemoryAuditStore());
    service.discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", AT);

    Assertions.assertThrows(
        IllegalStateException.class,
        () -> service.beginEnrolment("ep-1", "intruder", AT.plusSeconds(1)));

    Assertions.assertEquals(EnrolmentState.DISCOVERED, service.get("ep-1").state());
    AuditRecord last = service.auditTrail().get(service.auditTrail().size() - 1);
    Assertions.assertEquals("AUTH_DENIED", last.action());
    Assertions.assertEquals("intruder", last.actor());
  }

  @Test
  void blankActorIsIllegalArgumentBeforeAuthorization() {
    EnrolmentService service =
        new EnrolmentService(
            new StubIdentityPort(), new InMemoryEnrolmentStore(), new InMemoryAuditStore());

    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "  ", AT));

    Assertions.assertTrue(service.endpoints().isEmpty());
    Assertions.assertTrue(service.auditTrail().isEmpty());
  }

  @Test
  void degradeThenHeartbeatRecoversToActive() {
    EnrolmentService service =
        new EnrolmentService(
            new AllowAdminIdentityPort(), new InMemoryEnrolmentStore(), new InMemoryAuditStore());
    activeEndpoint(service, "ep-1", AT);

    service.degrade("ep-1", "admin", AT.plusSeconds(10));
    Assertions.assertEquals(EnrolmentState.DEGRADED, service.get("ep-1").state());

    EnrolmentRecord recovered = service.heartbeat("ep-1", "admin", AT.plusSeconds(20));
    Assertions.assertEquals(EnrolmentState.ACTIVE, recovered.state());
    Assertions.assertEquals(AT.plusSeconds(20), recovered.lastSeenAt());
    Assertions.assertEquals(
        "HEARTBEAT", service.auditTrail().get(service.auditTrail().size() - 1).action());

    int auditSize = service.auditTrail().size();
    EnrolmentRecord stillActive = service.heartbeat("ep-1", "admin", AT.plusSeconds(30));
    Assertions.assertEquals(EnrolmentState.ACTIVE, stillActive.state());
    Assertions.assertEquals(AT.plusSeconds(30), stillActive.lastSeenAt());
    Assertions.assertEquals(auditSize, service.auditTrail().size());
  }

  @Test
  void activeToStaleThenDecommissionFromStale() {
    EnrolmentService service =
        new EnrolmentService(
            new AllowAdminIdentityPort(), new InMemoryEnrolmentStore(), new InMemoryAuditStore());
    activeEndpoint(service, "ep-1", AT);

    EnrolmentRecord stale = service.markStale("ep-1", "admin", AT.plusSeconds(10));
    Assertions.assertEquals(EnrolmentState.STALE, stale.state());
    Assertions.assertEquals(
        "STALE", service.auditTrail().get(service.auditTrail().size() - 1).action());
    Assertions.assertThrows(
        IllegalStateException.class, () -> service.heartbeat("ep-1", "admin", AT.plusSeconds(11)));
    Assertions.assertEquals(EnrolmentState.STALE, service.get("ep-1").state());

    EnrolmentRecord decommissioned = service.decommission("ep-1", "admin", AT.plusSeconds(12));
    Assertions.assertEquals(EnrolmentState.DECOMMISSIONED, decommissioned.state());
  }

  @Test
  void revokeIsTerminalThenDecommissionFromRevoked() {
    EnrolmentService service =
        new EnrolmentService(
            new AllowAdminIdentityPort(), new InMemoryEnrolmentStore(), new InMemoryAuditStore());
    activeEndpoint(service, "ep-1", AT);

    EnrolmentRecord revoked = service.revoke("ep-1", "admin", AT.plusSeconds(10));
    Assertions.assertEquals(EnrolmentState.REVOKED, revoked.state());
    Assertions.assertThrows(
        IllegalStateException.class, () -> service.markActive("ep-1", "admin", AT.plusSeconds(11)));
    Assertions.assertThrows(
        IllegalStateException.class, () -> service.revoke("ep-1", "admin", AT.plusSeconds(12)));
    Assertions.assertEquals(EnrolmentState.REVOKED, service.get("ep-1").state());

    EnrolmentRecord decommissioned = service.decommission("ep-1", "admin", AT.plusSeconds(13));
    Assertions.assertEquals(EnrolmentState.DECOMMISSIONED, decommissioned.state());
    Assertions.assertEquals(
        "DECOMMISSION", service.auditTrail().get(service.auditTrail().size() - 1).action());
  }

  @Test
  void rejectFromDiscoveredIsTerminal() {
    EnrolmentService service =
        new EnrolmentService(
            new AllowAdminIdentityPort(), new InMemoryEnrolmentStore(), new InMemoryAuditStore());
    service.discover("ep-1", "agent-1", "vault/agent-1", "tenant-a", "admin", AT);

    EnrolmentRecord rejected = service.reject("ep-1", "admin", AT.plusSeconds(1));

    Assertions.assertEquals(EnrolmentState.REJECTED, rejected.state());
    Assertions.assertThrows(
        IllegalStateException.class,
        () -> service.beginEnrolment("ep-1", "admin", AT.plusSeconds(2)));
    Assertions.assertEquals(EnrolmentState.REJECTED, service.get("ep-1").state());
  }

  @Test
  void unknownEndpointAndBlankEndpointIdAreIllegalArgument() {
    EnrolmentService service =
        new EnrolmentService(
            new AllowAdminIdentityPort(), new InMemoryEnrolmentStore(), new InMemoryAuditStore());

    Assertions.assertThrows(IllegalArgumentException.class, () -> service.get("missing"));
    Assertions.assertThrows(
        IllegalArgumentException.class, () -> service.beginEnrolment("missing", "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.discover(" ", "agent-1", null, "tenant-a", "admin", AT));
    Assertions.assertThrows(
        IllegalArgumentException.class,
        () -> service.discover(null, "agent-1", null, "tenant-a", "admin", AT));
    Assertions.assertThrows(IllegalArgumentException.class, () -> service.get(null));
  }

  @Test
  void endpointsAndAuditTrailAreUnmodifiableCopies() {
    EnrolmentService service =
        new EnrolmentService(
            new AllowAdminIdentityPort(), new InMemoryEnrolmentStore(), new InMemoryAuditStore());
    activeEndpoint(service, "ep-1", AT);

    Assertions.assertThrows(
        UnsupportedOperationException.class,
        () ->
            service
                .endpoints()
                .add(
                    new EnrolmentRecord(
                        "ep-2", null, EnrolmentState.DISCOVERED, null, null, "tenant-a")));
    Assertions.assertThrows(
        UnsupportedOperationException.class,
        () ->
            service.auditTrail().add(new AuditRecord("admin", "X", "ep-1", AT, null, "tenant-a")));
    Assertions.assertEquals(1, service.endpoints().size());
  }

  private static EnrolmentRecord activeEndpoint(
      EnrolmentService service, String endpointId, Instant at) {
    service.discover(endpointId, "agent-1", "vault/agent-1", "tenant-a", "admin", at);
    service.beginEnrolment(endpointId, "admin", at.plusSeconds(1));
    service.startEnrolment(endpointId, "admin", at.plusSeconds(2));
    service.markAuthenticated(endpointId, "admin", at.plusSeconds(3));
    service.markConfigured(endpointId, "admin", at.plusSeconds(4));
    return service.markActive(endpointId, "admin", at.plusSeconds(5));
  }
}
