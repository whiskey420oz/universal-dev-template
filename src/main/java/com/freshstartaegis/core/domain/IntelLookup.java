package com.freshstartaegis.core.domain;

/** A cached indicator together with its freshness {@link IntelState} at lookup time. */
public record IntelLookup(Indicator indicator, IntelState state) {}
