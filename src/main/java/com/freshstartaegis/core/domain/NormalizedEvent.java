package com.freshstartaegis.core.domain;

/** Minimal normalized event (RL04 schema v0.1 essentials; vendorEventId is nullable upstream). */
public record NormalizedEvent(
    String schemaVersion,
    String sourceType,
    String sensorId,
    String vendorEventId,
    Disposition disposition,
    String eventId) {}
