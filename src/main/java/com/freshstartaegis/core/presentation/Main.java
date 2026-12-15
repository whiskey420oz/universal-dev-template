package com.freshstartaegis.core.presentation;

import com.freshstartaegis.core.application.NormalizationService;
import com.freshstartaegis.core.domain.NormalizedEvent;
import com.freshstartaegis.core.domain.VendorEvent;
import com.freshstartaegis.core.infrastructure.stubs.InMemoryEventRepository;
import java.time.Instant;

/** Stub entrypoint: normalizes one synthetic vendor event and stores it in memory. */
public final class Main {

  private Main() {}

  public static void main(String[] args) {
    VendorEvent vendorEvent =
        new VendorEvent(
            "suricata",
            "sensor-1",
            "vendor-1",
            Instant.parse("2026-12-15T00:00:00Z"),
            "drop",
            "flow-1",
            null,
            "rule-1",
            "1.0",
            "critical",
            null,
            null,
            null,
            null,
            null,
            null,
            "stub-tenant");
    NormalizedEvent normalized = new NormalizationService().normalize(vendorEvent);
    InMemoryEventRepository repository = new InMemoryEventRepository();
    NormalizedEvent saved = repository.save(normalized);
    System.out.println(
        "Aegis Core stub: stored=" + repository.count() + " disposition=" + saved.disposition());
  }
}
