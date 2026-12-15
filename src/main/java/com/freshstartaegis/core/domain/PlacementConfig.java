package com.freshstartaegis.core.domain;

/** Typed placement config (RL06 S4-S5); plaintextSecret is a stub-only probe and must be null. */
public record PlacementConfig(
    String schemaVersion,
    String peerInterfaceA,
    String peerInterfaceB,
    int mtuA,
    int mtuB,
    String managementInterface,
    String failModeIntent,
    String plaintextSecret) {}
