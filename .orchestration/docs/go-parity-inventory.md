# Go Parity Inventory — Java 21 baseline to Go (M4)

```text
PURPOSE: Map every Java baseline test (325 at 993ab2a) to its Go port so M4 parity is auditable (RULES C9, DOM-4).
READ WHEN: Reviewing the M4 parity gate or adding/renaming Go tests.
SOURCE: Java baseline frozen at tag archive/java-phase3 (commit 993ab2a); generated from @Test methods
        and Go func Test* declarations on 2026-12-22 (branch feat/go-m4-parity-gate).
```

## Baseline

- **Java baseline:** 325 `@Test` methods across 42 test classes at tag `archive/java-phase3` (`993ab2a`). The Java sources are removed from `main` in the M4 retire commit; the tag is the permanent reference.
- **Go port:** 389 test functions in `*_test.go` files (388 unique names; `TestDuplicateSaveReturnsExistingAndCountsOnce` exists once in `internal/infrastructure/persistence` and once in `internal/infrastructure/stubs`, matching the two Java classes).
- **Coverage:** 325/325 Java tests map to an existing Go test; 0 unmapped, 0 dropped without replacement (`C9`).
- **Golden-path parity:** report SHA-256 prefix `72d81724dd0e` verified in `TestReportServiceHashAndContentAreStableAcrossGenerationsOverUnchangedData`, `TestGoldenPathFullLifecycleBlockedSuricataAndZeekConnCloseAsIncidentInPostureReport`, and the `cmd/aegis-core` demo.

## Summary by Java test class

| Java test class | Java tests | Go test file(s) | Mapped |
| --- | ---: | --- | ---: |
| `application/IngestionPipelineTest` | 6 | `internal/application/ingestion_pipeline_test.go` | 6/6 |
| `AuditCompletenessTest` | 4 | `internal/application/audit_completeness_test.go` | 4/4 |
| `ConfigValidatorTest` | 5 | `internal/application/config_validator_test.go` | 5/5 |
| `CorrelationRulesTest` | 18 | `internal/application/correlation_test.go` | 18/18 |
| `CorrelationTest` | 6 | `internal/application/correlation_test.go` | 6/6 |
| `EnrolmentLifecycleTest` | 12 | `internal/application/enrolment_lifecycle_test.go` | 12/12 |
| `GoldenPathIntegrationTest` | 2 | `internal/application/golden_path_m2_test.go` | 2/2 |
| `HealthEvaluatorTest` | 2 | `internal/application/health_evaluator_test.go` | 2/2 |
| `IncidentServiceTest` | 10 | `internal/application/incident_service_test.go` | 10/10 |
| `infrastructure/adapters/http/JdkHttpTransportTest` | 5 | `internal/infrastructure/adapters/http_transport_test.go` | 5/5 |
| `infrastructure/adapters/HttpLoopbackIntegrationTest` | 2 | `internal/infrastructure/adapters/http_loopback_integration_test.go` | 2/2 |
| `infrastructure/adapters/MispFixtureAdapterTest` | 4 | `internal/infrastructure/adapters/misp_fixture_adapter_test.go` | 4/4 |
| `infrastructure/adapters/OpenSearchFixtureAdapterTest` | 6 | `internal/infrastructure/adapters/opensearch_fixture_adapter_test.go` | 6/6 |
| `infrastructure/adapters/SuricataEveParserTest` | 7 | `internal/infrastructure/adapters/suricata_eve_parser_test.go` | 7/7 |
| `infrastructure/adapters/WazuhAlertParserTest` | 4 | `internal/infrastructure/adapters/wazuh_alert_parser_test.go` | 4/4 |
| `infrastructure/adapters/ZeekLogParserTest` | 3 | `internal/infrastructure/adapters/zeek_log_parser_test.go` | 3/3 |
| `infrastructure/persistence/SqliteAuditStoreTest` | 9 | `internal/infrastructure/persistence/sqlite_audit_store_test.go` | 9/9 |
| `infrastructure/persistence/SqliteEnrolmentStoreTest` | 8 | `internal/infrastructure/persistence/sqlite_enrolment_store_test.go` | 8/8 |
| `infrastructure/persistence/SqliteEventRepositoryTest` | 5 | `internal/infrastructure/persistence/sqlite_event_repository_test.go` | 5/5 |
| `infrastructure/persistence/SqliteIncidentStoreTest` | 7 | `internal/infrastructure/persistence/sqlite_incident_store_test.go` | 7/7 |
| `infrastructure/persistence/SqliteOutboxStoreTest` | 7 | `internal/infrastructure/persistence/sqlite_outbox_store_test.go` | 7/7 |
| `infrastructure/persistence/SqlitePolicyStoreTest` | 8 | `internal/infrastructure/persistence/sqlite_policy_store_test.go` | 8/8 |
| `infrastructure/persistence/SqliteScanJobStoreTest` | 7 | `internal/infrastructure/persistence/sqlite_scan_job_store_test.go` | 7/7 |
| `infrastructure/persistence/SqliteSessionStoreTest` | 7 | `internal/infrastructure/persistence/sqlite_session_store_test.go` | 7/7 |
| `infrastructure/persistence/SqliteTenantStoreTest` | 7 | `internal/infrastructure/persistence/sqlite_tenant_store_test.go` | 7/7 |
| `LogRedactionTest` | 10 | `internal/application/log_redaction_test.go` | 10/10 |
| `MediaVerificationTest` | 11 | `internal/application/media_verification_test.go` | 11/11 |
| `NormalizationTest` | 11 | `internal/application/normalization_service_test.go` | 11/11 |
| `OutboxServiceTest` | 11 | `internal/application/outbox_service_test.go` | 11/11 |
| `PolicyLifecycleTest` | 11 | `internal/application/policy_lifecycle_test.go` | 11/11 |
| `presentation/MainSmokeTest` | 1 | `cmd/aegis-core/main_test.go` | 1/1 |
| `PromotionTest` | 11 | `internal/application/promotion_test.go` | 11/11 |
| `ReportServiceTest` | 7 | `internal/application/report_service_test.go` | 7/7 |
| `ScanJobServiceTest` | 15 | `internal/application/scan_job_service_test.go` | 15/15 |
| `SessionServiceTest` | 17 | `internal/application/session_service_test.go` | 17/17 |
| `SignedPolicyPullTest` | 7 | `internal/application/signed_policy_pull_test.go` | 7/7 |
| `StubAdaptersTest` | 5 | `internal/infrastructure/stubs/identity_and_fakes_test.go`<br>`internal/infrastructure/stubs/in_memory_event_repository_test.go` | 5/5 |
| `TenantLifecycleTest` | 12 | `internal/application/tenant_lifecycle_test.go` | 12/12 |
| `TenantScopingTest` | 12 | `internal/application/tenant_scoping_test.go`<br>`internal/infrastructure/stubs/in_memory_event_repository_test.go` | 12/12 |
| `ThreatIntelTest` | 6 | `internal/application/threat_intel_test.go` | 6/6 |
| `WorkflowFailureResumeTest` | 14 | `internal/application/workflow_failure_resume_test.go` | 14/14 |
| `WorkflowSimulatorTest` | 3 | `internal/application/workflow_simulator_test.go` | 3/3 |
| **Total** | **325** | | **325/325** |

## Adaptations (behaviour preserved; Go form differs)

- **Nullability:** Java nullable strings collapse to `""`, nullable ports/dependencies to `nil`, nullable numbers/ports to pointers, and nullable instants to the zero `time.Time`; tests named `...Null...` verify the same fail-closed/validation behaviour through those Go forms.
- **Typed errors:** Java `IllegalArgumentException` → `domain.ValidationError`, `IllegalStateException` → `domain.StateError`, `QuarantineException` → `domain.QuarantineError`; assertions use `IsValidationError`/`IsStateError`/`IsQuarantineError`.
- **Unmodifiable copies:** Java `...AreUnmodifiableCopies` tests map to Go `...AreDefensiveCopies` tests that mutate the caller/list copy and assert the store/service state is unchanged.
- **Structural null-event case:** `CorrelationRulesTest.nullAndEmptyInputWithWindowYieldEmptyAndNullEventsAreSkipped` maps to `TestNilInputYieldsEmptyResult`; Go's `Correlate`/`CorrelateWithin` take `[]domain.NormalizedEvent` values, so a nil element cannot exist and needs no skip branch. Nil and empty slices are both covered (`TestNilInputYieldsEmptyResult`, `TestEmptyInputYieldsEmptyResult`).
- **Nullable window:** Java `null` window (treated as zero) maps to Go's zero `time.Duration` in `TestZeroWindowMergesOnlySameInstant`; negative-window and COR-1-under-zero behaviour are additionally covered by `TestNegativeWindowMergesNothingUnderTimeBoundRules` and `TestCOR1StillMergesUnderZeroWindow`.
- **Combined transport validation:** `JdkHttpTransportTest.blankBaseUriIsRejected` and `nullMethodIsRejected` both map to `TestHTTPTransportBlankBaseURIAndRequestParametersAreRejected`; Go additionally covers URI joining and network-failure wrapping.
- **Initialism naming:** Go test names follow Go initialism style (`ID`, `IDs`, `JSON`, `HTTP`, `URI`, `UID`, `TTL`, `OK`, `DB`, `APIKey`, `SHA256`, `MTU`, `COR1`–`COR4`); the per-test table below shows each exact rename.
- **Duplicate test name across packages:** `SqliteEventRepositoryTest.duplicateSaveReturnsExistingAndCountsOnce` and `StubAdaptersTest.duplicateSaveReturnsExistingAndCountsOnce` map to same-named Go tests in `persistence` and `stubs` respectively (both exist; neither was dropped).
- **Extra Go-only coverage:** beyond the 325-test baseline, Go adds tests for ADR-0011 §7 remediation (schema migrations, unified event+outbox writer, single-DEPLOYED index, audit triggers, `VACUUM INTO` backup), extra validation edges, loopback transport, and the demo failure path; these are listed below and are additive, not replacements.

## Go-only tests (additive beyond the Java baseline)

65 Go test functions are not direct ports of a Java baseline test:

| Go test file | Go test |
| --- | --- |
| `cmd/aegis-core/main_test.go` | `TestRunDemoFailureReturnsErrorWithoutOutput` |
| `internal/application/correlation_test.go` | `TestCOR1StillMergesUnderZeroWindow` |
| `internal/application/correlation_test.go` | `TestIdenticalFlowAndTupleAcrossTenantsIsNotMergedButSameTenantIsMerged` |
| `internal/application/correlation_test.go` | `TestNegativeWindowMergesNothingUnderTimeBoundRules` |
| `internal/application/correlation_test.go` | `TestNilSensorIDEventStillParticipatesInFlowCorrelation` |
| `internal/application/correlation_test.go` | `TestNullOrBlankTenantEventNeverMerges` |
| `internal/application/golden_path_core_test.go` | `TestGoldenPathBlockedSuricataAndZeekConnCorrelateAndPromoteToIncidentInput` |
| `internal/application/golden_path_core_test.go` | `TestGoldenPathTenantBZeekSameTupleStaysOutOfTenantACorrelation` |
| `internal/application/ingestion_pipeline_test.go` | `TestAllReaderOverloadsIngestTheirSources` |
| `internal/application/ingestion_pipeline_test.go` | `TestEmptyLineSliceYieldsZeroStats` |
| `internal/application/ingestion_pipeline_test.go` | `TestPipelineConstructorRejectsNilDependencies` |
| `internal/application/normalization_service_test.go` | `TestBlankTenantIsQuarantined` |
| `internal/application/normalization_service_test.go` | `TestProtocolIsTrimmedAndLowercased` |
| `internal/application/normalization_service_test.go` | `TestSameVendorEventUnderDifferentTenantsYieldsDifferentEventIDs` |
| `internal/application/outbox_service_test.go` | `TestDeniedEnqueueWithNilEventAuditsOutboxFallbackTarget` |
| `internal/application/outbox_service_test.go` | `TestOutboxFlushPropagatesStoreErrorsOnlyOutsideTransportCatching` |
| `internal/application/outbox_service_test.go` | `TestOutboxPayloadIncludesNullDispositionAndOmitsAbsentFields` |
| `internal/application/promotion_test.go` | `TestAllNullDispositionsFallBackToUnresolved` |
| `internal/application/promotion_test.go` | `TestBlankIndicatorDoesNotCountTowardsCorroboratedIndicatorDetection` |
| `internal/application/promotion_test.go` | `TestNilEventsSliceIsEmptyGroup` |
| `internal/application/signed_policy_pull_test.go` | `TestSignedPolicyBlankActorAndValidationAfterGate` |
| `internal/application/signed_policy_pull_test.go` | `TestSignedPolicyCanonicalPayloadWithIndicatorRef` |
| `internal/application/signed_policy_pull_test.go` | `TestSignedPolicyMalformedEnvelopeCasesAreQuarantined` |
| `internal/application/signed_policy_pull_test.go` | `TestSignedPolicyTransportErrorPropagatesWithoutAudit` |
| `internal/infrastructure/adapters/http_transport_test.go` | `TestHTTPTransportNetworkFailureReturnsStateErrorNamingMethodAndURI` |
| `internal/infrastructure/adapters/http_transport_test.go` | `TestHTTPTransportResolvesTrailingSlashRelativeAndAbsoluteURIs` |
| `internal/infrastructure/adapters/misp_fixture_adapter_test.go` | `TestMispConstructorRejectsNilTransport` |
| `internal/infrastructure/adapters/misp_fixture_adapter_test.go` | `TestMispMissingAttributeArrayYieldsEmptyList` |
| `internal/infrastructure/adapters/misp_fixture_adapter_test.go` | `TestMispTransportErrorPropagates` |
| `internal/infrastructure/adapters/opensearch_fixture_adapter_test.go` | `TestOpenSearchConstructorRejectsNilTransport` |
| `internal/infrastructure/adapters/opensearch_fixture_adapter_test.go` | `TestOpenSearchMissingHitsYieldEmptyList` |
| `internal/infrastructure/adapters/opensearch_fixture_adapter_test.go` | `TestOpenSearchTolerantHitsParsingDefaults` |
| `internal/infrastructure/adapters/suricata_eve_parser_test.go` | `TestSuricataParserRequiresTenant` |
| `internal/infrastructure/adapters/wazuh_alert_parser_test.go` | `TestWazuhParserRequiresTenant` |
| `internal/infrastructure/adapters/zeek_log_parser_test.go` | `TestZeekParserRequiresTenant` |
| `internal/infrastructure/persistence/sqlite_audit_store_test.go` | `TestSQLiteAuditStoreRejectsUpdateAndDeleteAtDatabaseLevel` |
| `internal/infrastructure/persistence/sqlite_driver_test.go` | `TestModerncSQLiteDriverSmoke` |
| `internal/infrastructure/persistence/sqlite_event_repository_test.go` | `TestClosedRepositoryReturnsErrors` |
| `internal/infrastructure/persistence/sqlite_event_repository_test.go` | `TestConcurrentDuplicateSavesStoreExactlyOnce` |
| `internal/infrastructure/persistence/sqlite_event_repository_test.go` | `TestConstructorRejectsEmptyDBFile` |
| `internal/infrastructure/persistence/sqlite_event_repository_test.go` | `TestNullSourceTypeAndSensorIDStillDedupeFirstWins` |
| `internal/infrastructure/persistence/sqlite_migrations_test.go` | `TestOpenSQLiteStoreMigrationDrillPreservesExistingRows` |
| `internal/infrastructure/persistence/sqlite_migrations_test.go` | `TestOpenSQLiteStoreRefusesSchemaNewerThanSupported` |
| `internal/infrastructure/persistence/sqlite_migrations_test.go` | `TestOpenSQLiteStoreRejectsNonContiguousMigrationsAndRollsBack` |
| `internal/infrastructure/persistence/sqlite_migrations_test.go` | `TestOutboxServiceEnqueueAndStoreUsesUnifiedTransaction` |
| `internal/infrastructure/persistence/sqlite_migrations_test.go` | `TestSQLiteBackupRestoresConsistentSnapshot` |
| `internal/infrastructure/persistence/sqlite_migrations_test.go` | `TestSQLiteEventOutboxWriterDedupesEventAndOutboxIdempotently` |
| `internal/infrastructure/persistence/sqlite_migrations_test.go` | `TestSQLiteEventOutboxWriterRollsBackBothWritesOnOutboxFailure` |
| `internal/infrastructure/persistence/sqlite_migrations_test.go` | `TestSQLiteEventOutboxWriterStoresEventAndOutboxAtomically` |
| `internal/infrastructure/persistence/sqlite_migrations_test.go` | `TestSchemaMigrationsAreRecordedPerComponentAndIdempotent` |
| `internal/infrastructure/persistence/sqlite_outbox_store_test.go` | `TestSQLiteOutboxStoreStateErrorWrapsCause` |
| `internal/infrastructure/persistence/sqlite_policy_store_test.go` | `TestSQLitePolicyStoreSingleDeployedInvariant` |
| `internal/infrastructure/persistence/sqlite_scan_job_store_test.go` | `TestSQLiteScanJobStoreIdempotencyKeyLookupReturnsFirstInsertedAcrossTenants` |
| `internal/infrastructure/stubs/identity_and_fakes_test.go` | `TestFakeThreatIntelRejectsNilIndicatorIDs` |
| `internal/infrastructure/stubs/in_memory_event_repository_test.go` | `TestBlankVendorEventIDRejectedWithContractMessage` |
| `internal/infrastructure/stubs/in_memory_event_repository_test.go` | `TestFindByTenantBlankReturnsEmpty` |
| `internal/infrastructure/stubs/in_memory_event_repository_test.go` | `TestFindByTenantPreservesInsertionOrder` |
| `internal/infrastructure/stubs/in_memory_event_repository_test.go` | `TestNilEventIsRejected` |
| `internal/infrastructure/stubs/in_memory_event_repository_test.go` | `TestNullAndBlankSourceComponentsAreDistinctKeyParts` |
| `internal/infrastructure/stubs/in_memory_event_repository_test.go` | `TestSaveDeepCopiesPointerFields` |
| `internal/infrastructure/stubs/in_memory_outbox_store_test.go` | `TestInMemoryOutboxStoreRoundTripDedupeAndOrder` |
| `internal/infrastructure/stubs/in_memory_stores_test.go` | `TestInMemoryEnrolmentTenantAndScanStores` |
| `internal/infrastructure/stubs/in_memory_stores_test.go` | `TestInMemoryIncidentStoreDefensivelyCopiesSlicesAndFiltersByTenant` |
| `internal/infrastructure/stubs/in_memory_stores_test.go` | `TestInMemoryPolicyStoreSaveValidatesKeysAndPreservesInsertionOrder` |
| `internal/infrastructure/stubs/in_memory_stores_test.go` | `TestInMemorySessionAndAuditStores` |

## Full per-test mapping (325 Java tests)

| # | Java test class | Java test method | Go test | Go test file |
| ---: | --- | --- | --- | --- |
| 1 | `application/IngestionPipelineTest` | `suricataMixedLinesAreStoredDuplicatedAndQuarantined` | `TestSuricataMixedLinesAreStoredDuplicatedAndQuarantined` | `internal/application/ingestion_pipeline_test.go` |
| 2 | `application/IngestionPipelineTest` | `zeekValidLineIsStoredUnresolvedAndMalformedLineIsQuarantined` | `TestZeekValidLineIsStoredUnresolvedAndMalformedLineIsQuarantined` | `internal/application/ingestion_pipeline_test.go` |
| 3 | `application/IngestionPipelineTest` | `wazuhValidLineIsStoredWithAssetRefPreserved` | `TestWazuhValidLineIsStoredWithAssetRefPreserved` | `internal/application/ingestion_pipeline_test.go` |
| 4 | `application/IngestionPipelineTest` | `blankAndNullLinesAreQuarantinedWithoutThrowing` | `TestBlankAndWhitespaceLinesAreQuarantinedWithoutThrowing` | `internal/application/ingestion_pipeline_test.go` |
| 5 | `application/IngestionPipelineTest` | `readerOverloadIngestsLinesFromReader` | `TestReaderOverloadIngestsLinesFromReader` | `internal/application/ingestion_pipeline_test.go` |
| 6 | `application/IngestionPipelineTest` | `nullLineListIsRejected` | `TestNilLineListIsRejected` | `internal/application/ingestion_pipeline_test.go` |
| 7 | `AuditCompletenessTest` | `enrolmentHappyChainProducesExactlyOneAuditRecordPerTransition` | `TestAuditCompletenessEnrolmentHappyChainProducesExactlyOneAuditRecordPerTransition` | `internal/application/audit_completeness_test.go` |
| 8 | `AuditCompletenessTest` | `policyChainViaApproveExceptionProducesExactlyOneAuditRecordPerTransition` | `TestAuditCompletenessPolicyChainViaApproveExceptionProducesExactlyOneAuditRecordPerTransition` | `internal/application/audit_completeness_test.go` |
| 9 | `AuditCompletenessTest` | `deniedEnrolmentDiscoverAddsAuthDeniedAndStoresNothing` | `TestAuditCompletenessDeniedEnrolmentDiscoverAddsAuthDeniedAndStoresNothing` | `internal/application/audit_completeness_test.go` |
| 10 | `AuditCompletenessTest` | `deniedEnrolmentTransitionAddsAuthDeniedAndLeavesStateUnchanged` | `TestAuditCompletenessDeniedEnrolmentTransitionAddsAuthDeniedAndLeavesStateUnchanged` | `internal/application/audit_completeness_test.go` |
| 11 | `ConfigValidatorTest` | `validConfigPasses` | `TestConfigValidatorValidConfigPasses` | `internal/application/config_validator_test.go` |
| 12 | `ConfigValidatorTest` | `mtuMismatchIsRejected` | `TestConfigValidatorMTUMismatchIsRejected` | `internal/application/config_validator_test.go` |
| 13 | `ConfigValidatorTest` | `blankFailModeIsRejected` | `TestConfigValidatorBlankFailModeIsRejected` | `internal/application/config_validator_test.go` |
| 14 | `ConfigValidatorTest` | `mgmtCollisionWithPeerIsRejected` | `TestConfigValidatorMgmtCollisionWithPeerIsRejected` | `internal/application/config_validator_test.go` |
| 15 | `ConfigValidatorTest` | `plaintextSecretPresentIsRejected` | `TestConfigValidatorPlaintextSecretPresentIsRejected` | `internal/application/config_validator_test.go` |
| 16 | `CorrelationRulesTest` | `cor2SameTupleDifferentSourcesWithinWindowGroups` | `TestCOR2SameTupleDifferentSourcesWithinWindowGroups` | `internal/application/correlation_test.go` |
| 17 | `CorrelationRulesTest` | `cor2SameTupleSameSourceTypeDifferentSensorWithinWindowGroups` | `TestCOR2SameTupleSameSourceTypeDifferentSensorWithinWindowGroups` | `internal/application/correlation_test.go` |
| 18 | `CorrelationRulesTest` | `cor2SameTupleDifferentSourceTypeSameSensorWithinWindowGroups` | `TestCOR2SameTupleDifferentSourceTypeSameSensorWithinWindowGroups` | `internal/application/correlation_test.go` |
| 19 | `CorrelationRulesTest` | `cor2SameTupleDifferentSourcesOutsideWindowStaySeparate` | `TestCOR2SameTupleDifferentSourcesOutsideWindowStaySeparate` | `internal/application/correlation_test.go` |
| 20 | `CorrelationRulesTest` | `cor2SameSourceSameTupleWithinWindowDoesNotMerge` | `TestCOR2SameSourceSameTupleWithinWindowDoesNotMerge` | `internal/application/correlation_test.go` |
| 21 | `CorrelationRulesTest` | `cor2IncompleteTupleDoesNotMerge` | `TestCOR2IncompleteTupleDoesNotMerge` | `internal/application/correlation_test.go` |
| 22 | `CorrelationRulesTest` | `cor2DistinctTupleDoesNotMerge` | `TestCOR2DistinctTupleDoesNotMerge` | `internal/application/correlation_test.go` |
| 23 | `CorrelationRulesTest` | `cor3SameAssetDifferentTuplesWithinWindowGroups` | `TestCOR3SameAssetDifferentTuplesWithinWindowGroups` | `internal/application/correlation_test.go` |
| 24 | `CorrelationRulesTest` | `cor3SameAssetOutsideWindowStaysSeparate` | `TestCOR3SameAssetOutsideWindowStaysSeparate` | `internal/application/correlation_test.go` |
| 25 | `CorrelationRulesTest` | `cor4SameIndicatorWithinWindowGroups` | `TestCOR4SameIndicatorWithinWindowGroups` | `internal/application/correlation_test.go` |
| 26 | `CorrelationRulesTest` | `cor4SameIndicatorOutsideWindowStaysSeparate` | `TestCOR4SameIndicatorOutsideWindowStaysSeparate` | `internal/application/correlation_test.go` |
| 27 | `CorrelationRulesTest` | `distinctTuplesAssetsAndIndicatorsStaySeparate` | `TestDistinctTuplesAssetsAndIndicatorsStaySeparate` | `internal/application/correlation_test.go` |
| 28 | `CorrelationRulesTest` | `nullHintsNeverMergeEvenWithinWindow` | `TestNullHintsNeverMergeEvenWithinWindow` | `internal/application/correlation_test.go` |
| 29 | `CorrelationRulesTest` | `cor1MergesRegardlessOfWindow` | `TestCOR1MergesRegardlessOfWindow` | `internal/application/correlation_test.go` |
| 30 | `CorrelationRulesTest` | `transitiveMergesViaDifferentRulesFormOneGroup` | `TestTransitiveMergesViaDifferentRulesFormOneGroup` | `internal/application/correlation_test.go` |
| 31 | `CorrelationRulesTest` | `groupOrderFollowsFirstAppearanceForCor2Group` | `TestGroupOrderFollowsFirstAppearanceForCOR2Group` | `internal/application/correlation_test.go` |
| 32 | `CorrelationRulesTest` | `nullWindowIsTreatedAsZero` | `TestZeroWindowMergesOnlySameInstant` | `internal/application/correlation_test.go` |
| 33 | `CorrelationRulesTest` | `nullAndEmptyInputWithWindowYieldEmptyAndNullEventsAreSkipped` | `TestNilInputYieldsEmptyResult` | `internal/application/correlation_test.go` |
| 34 | `CorrelationTest` | `sameFlowIdFormsOneGroupOfTwo` | `TestSameFlowIDFormsOneGroupOfTwo` | `internal/application/correlation_test.go` |
| 35 | `CorrelationTest` | `distinctFlowIdsNeverMerge` | `TestDistinctFlowIDsNeverMerge` | `internal/application/correlation_test.go` |
| 36 | `CorrelationTest` | `nullFlowIdsFormSingletonsKeyedByEventId` | `TestNullFlowIDsFormSingletonsKeyedByEventID` | `internal/application/correlation_test.go` |
| 37 | `CorrelationTest` | `blankFlowIdFormsSingleton` | `TestBlankFlowIDFormsSingleton` | `internal/application/correlation_test.go` |
| 38 | `CorrelationTest` | `groupOrderFollowsFirstAppearance` | `TestGroupOrderFollowsFirstAppearance` | `internal/application/correlation_test.go` |
| 39 | `CorrelationTest` | `emptyListYieldsEmptyResult` | `TestEmptyInputYieldsEmptyResult` | `internal/application/correlation_test.go` |
| 40 | `EnrolmentLifecycleTest` | `happyPathDiscoverToActiveIsAuditedInOrder` | `TestEnrolmentLifecycleHappyPathDiscoverToActiveIsAuditedInOrder` | `internal/application/enrolment_lifecycle_test.go` |
| 41 | `EnrolmentLifecycleTest` | `illegalSkipFromDiscoveredToActiveIsRejectedAndStateUnchanged` | `TestEnrolmentLifecycleIllegalSkipFromDiscoveredToActiveIsRejectedAndStateUnchanged` | `internal/application/enrolment_lifecycle_test.go` |
| 42 | `EnrolmentLifecycleTest` | `duplicateDiscoverReturnsExistingRecordUnchanged` | `TestEnrolmentLifecycleDuplicateDiscoverReturnsExistingRecordUnchanged` | `internal/application/enrolment_lifecycle_test.go` |
| 43 | `EnrolmentLifecycleTest` | `deniedActorDiscoverIsRejectedAuditedAndStoresNothing` | `TestEnrolmentLifecycleDeniedActorDiscoverIsRejectedAuditedAndStoresNothing` | `internal/application/enrolment_lifecycle_test.go` |
| 44 | `EnrolmentLifecycleTest` | `deniedActorTransitionLeavesStateUnchanged` | `TestEnrolmentLifecycleDeniedActorTransitionLeavesStateUnchanged` | `internal/application/enrolment_lifecycle_test.go` |
| 45 | `EnrolmentLifecycleTest` | `blankActorIsIllegalArgumentBeforeAuthorization` | `TestEnrolmentLifecycleBlankActorIsIllegalArgumentBeforeAuthorization` | `internal/application/enrolment_lifecycle_test.go` |
| 46 | `EnrolmentLifecycleTest` | `degradeThenHeartbeatRecoversToActive` | `TestEnrolmentLifecycleDegradeThenHeartbeatRecoversToActive` | `internal/application/enrolment_lifecycle_test.go` |
| 47 | `EnrolmentLifecycleTest` | `activeToStaleThenDecommissionFromStale` | `TestEnrolmentLifecycleActiveToStaleThenDecommissionFromStale` | `internal/application/enrolment_lifecycle_test.go` |
| 48 | `EnrolmentLifecycleTest` | `revokeIsTerminalThenDecommissionFromRevoked` | `TestEnrolmentLifecycleRevokeIsTerminalThenDecommissionFromRevoked` | `internal/application/enrolment_lifecycle_test.go` |
| 49 | `EnrolmentLifecycleTest` | `rejectFromDiscoveredIsTerminal` | `TestEnrolmentLifecycleRejectFromDiscoveredIsTerminal` | `internal/application/enrolment_lifecycle_test.go` |
| 50 | `EnrolmentLifecycleTest` | `unknownEndpointAndBlankEndpointIdAreIllegalArgument` | `TestEnrolmentLifecycleUnknownEndpointAndBlankEndpointIDAreIllegalArgument` | `internal/application/enrolment_lifecycle_test.go` |
| 51 | `EnrolmentLifecycleTest` | `endpointsAndAuditTrailAreUnmodifiableCopies` | `TestEnrolmentLifecycleEndpointsAndAuditTrailAreDefensiveCopies` | `internal/application/enrolment_lifecycle_test.go` |
| 52 | `GoldenPathIntegrationTest` | `blockedSuricataAndZeekConnSameTupleCloseAsIncidentInPostureReport` | `TestGoldenPathFullLifecycleBlockedSuricataAndZeekConnCloseAsIncidentInPostureReport` | `internal/application/golden_path_m2_test.go` |
| 53 | `GoldenPathIntegrationTest` | `tenantBZeekSameTupleStaysOutOfTenantACorrelationAndPosture` | `TestGoldenPathTenantBZeekSameTupleStaysOutOfTenantACorrelationAndPosture` | `internal/application/golden_path_m2_test.go` |
| 54 | `HealthEvaluatorTest` | `allOkSignalsAllowInspecting` | `TestHealthEvaluatorAllOKSignalsAllowInspecting` | `internal/application/health_evaluator_test.go` |
| 55 | `HealthEvaluatorTest` | `anySingleNonOkSignalBlocksInspecting` | `TestHealthEvaluatorAnySingleNonOKSignalBlocksInspecting` | `internal/application/health_evaluator_test.go` |
| 56 | `IncidentServiceTest` | `happyChainCandidateToClosedIsAuditedInOrder` | `TestIncidentServiceHappyChainCandidateToClosedIsAuditedInOrder` | `internal/application/incident_service_test.go` |
| 57 | `IncidentServiceTest` | `dismissAndUnresolvedBranches` | `TestIncidentServiceDismissAndUnresolvedBranches` | `internal/application/incident_service_test.go` |
| 58 | `IncidentServiceTest` | `crossTenantConstituentRejectedAtCreateAndNothingStored` | `TestIncidentServiceCrossTenantConstituentRejectedAtCreateAndNothingStored` | `internal/application/incident_service_test.go` |
| 59 | `IncidentServiceTest` | `deniedActorCreateIsRejectedAuditedAndStoresNothing` | `TestIncidentServiceDeniedActorCreateIsRejectedAuditedAndStoresNothing` | `internal/application/incident_service_test.go` |
| 60 | `IncidentServiceTest` | `deniedConfirmLeavesStateTriagedAndAuditsAuthDenied` | `TestIncidentServiceDeniedConfirmLeavesStateTriagedAndAuditsAuthDenied` | `internal/application/incident_service_test.go` |
| 61 | `IncidentServiceTest` | `illegalSkipCandidateToConfirmIsRejectedAndStateUnchanged` | `TestIncidentServiceIllegalSkipCandidateToConfirmIsRejectedAndStateUnchanged` | `internal/application/incident_service_test.go` |
| 62 | `IncidentServiceTest` | `scopedGetAndIncidentsFilterByTenant` | `TestIncidentServiceScopedGetAndIncidentsFilterByTenant` | `internal/application/incident_service_test.go` |
| 63 | `IncidentServiceTest` | `emptyGroupCreateIsIllegalArgument` | `TestIncidentServiceEmptyGroupCreateIsIllegalArgument` | `internal/application/incident_service_test.go` |
| 64 | `IncidentServiceTest` | `blankTenantCreateIsIllegalArgument` | `TestIncidentServiceBlankTenantCreateIsIllegalArgument` | `internal/application/incident_service_test.go` |
| 65 | `IncidentServiceTest` | `blankActorCreateIsIllegalArgumentBeforeAuthorization` | `TestIncidentServiceBlankActorCreateIsIllegalArgumentBeforeAuthorization` | `internal/application/incident_service_test.go` |
| 66 | `infrastructure/adapters/http/JdkHttpTransportTest` | `getReturnsResponseBody` | `TestHTTPTransportGETReturnsResponseBodyWithoutBody` | `internal/infrastructure/adapters/http_transport_test.go` |
| 67 | `infrastructure/adapters/http/JdkHttpTransportTest` | `putSendsBodyAndServerCapturesIt` | `TestHTTPTransportPUTSendsBodyAndServerCapturesIt` | `internal/infrastructure/adapters/http_transport_test.go` |
| 68 | `infrastructure/adapters/http/JdkHttpTransportTest` | `serverErrorRaisesIllegalStateMentioningStatus` | `TestHTTPTransportServerErrorRaisesStateErrorMentioningStatus` | `internal/infrastructure/adapters/http_transport_test.go` |
| 69 | `infrastructure/adapters/http/JdkHttpTransportTest` | `blankBaseUriIsRejected` | `TestHTTPTransportBlankBaseURIAndRequestParametersAreRejected` | `internal/infrastructure/adapters/http_transport_test.go` |
| 70 | `infrastructure/adapters/http/JdkHttpTransportTest` | `nullMethodIsRejected` | `TestHTTPTransportBlankBaseURIAndRequestParametersAreRejected` | `internal/infrastructure/adapters/http_transport_test.go` |
| 71 | `infrastructure/adapters/HttpLoopbackIntegrationTest` | `mispOverLoopbackFeedsThreatIntelServiceAsFresh` | `TestMispOverLoopbackFeedsThreatIntelServiceAsFresh` | `internal/infrastructure/adapters/http_loopback_integration_test.go` |
| 72 | `infrastructure/adapters/HttpLoopbackIntegrationTest` | `openSearchIndexAndSearchOverLoopback` | `TestOpenSearchIndexAndSearchOverLoopback` | `internal/infrastructure/adapters/http_loopback_integration_test.go` |
| 73 | `infrastructure/adapters/MispFixtureAdapterTest` | `fetchParsesAttributesWithFixtureProvenance` | `TestMispFixtureFetchParsesAttributesWithFixtureProvenance` | `internal/infrastructure/adapters/misp_fixture_adapter_test.go` |
| 74 | `infrastructure/adapters/MispFixtureAdapterTest` | `fetchedIndicatorsAreFreshInThreatIntelServiceWithinTtl` | `TestMispFetchedIndicatorsAreFreshInThreatIntelServiceWithinTTL` | `internal/infrastructure/adapters/misp_fixture_adapter_test.go` |
| 75 | `infrastructure/adapters/MispFixtureAdapterTest` | `entriesMissingTypeOrValueAreSkipped` | `TestMispEntriesMissingTypeOrValueAreSkipped` | `internal/infrastructure/adapters/misp_fixture_adapter_test.go` |
| 76 | `infrastructure/adapters/MispFixtureAdapterTest` | `malformedResponseIsQuarantined` | `TestMispMalformedNonObjectAndNilResponsesAreQuarantined` | `internal/infrastructure/adapters/misp_fixture_adapter_test.go` |
| 77 | `infrastructure/adapters/OpenSearchFixtureAdapterTest` | `indexPutsNonNullFieldsAndReturnsResponseVerbatim` | `TestOpenSearchIndexPutsNonNullFieldsAndReturnsResponseVerbatim` | `internal/infrastructure/adapters/opensearch_fixture_adapter_test.go` |
| 78 | `infrastructure/adapters/OpenSearchFixtureAdapterTest` | `searchPostsTermQueryAndParsesHitsPreservingDispositionAndFlowId` | `TestOpenSearchSearchPostsTermQueryAndParsesHitsPreservingDispositionAndFlowID` | `internal/infrastructure/adapters/opensearch_fixture_adapter_test.go` |
| 79 | `infrastructure/adapters/OpenSearchFixtureAdapterTest` | `malformedSearchResponseIsQuarantined` | `TestOpenSearchMalformedSearchResponseIsQuarantined` | `internal/infrastructure/adapters/opensearch_fixture_adapter_test.go` |
| 80 | `infrastructure/adapters/OpenSearchFixtureAdapterTest` | `sameEventIdInDifferentTenantsProducesDifferentUris` | `TestOpenSearchSameEventIDInDifferentTenantsProducesDifferentURIs` | `internal/infrastructure/adapters/opensearch_fixture_adapter_test.go` |
| 81 | `infrastructure/adapters/OpenSearchFixtureAdapterTest` | `tenantIdIsSanitizedForIndexName` | `TestOpenSearchTenantIDIsSanitizedForIndexName` | `internal/infrastructure/adapters/opensearch_fixture_adapter_test.go` |
| 82 | `infrastructure/adapters/OpenSearchFixtureAdapterTest` | `blankTenantIsRejectedForIndexAndSearch` | `TestOpenSearchBlankTenantIsRejectedForIndexAndSearch` | `internal/infrastructure/adapters/opensearch_fixture_adapter_test.go` |
| 83 | `infrastructure/adapters/SuricataEveParserTest` | `blockedAlertMapsToDropWithTupleRuleAndFlowIds` | `TestBlockedAlertMapsToDropWithTupleRuleAndFlowIDs` | `internal/infrastructure/adapters/suricata_eve_parser_test.go` |
| 84 | `infrastructure/adapters/SuricataEveParserTest` | `blockedAlertPipelineNormalizesToPreventedWithTuplePreserved` | `TestBlockedAlertPipelineNormalizesToPreventedWithTuplePreserved` | `internal/infrastructure/adapters/suricata_eve_parser_test.go` |
| 85 | `infrastructure/adapters/SuricataEveParserTest` | `allowedAlertMapsToAllowAndNormalizesToAllowed` | `TestAllowedAlertMapsToAllowAndNormalizesToAllowed` | `internal/infrastructure/adapters/suricata_eve_parser_test.go` |
| 86 | `infrastructure/adapters/SuricataEveParserTest` | `droppedAndRejectActionsAlsoMapToDrop` | `TestDroppedAndRejectActionsAlsoMapToDrop` | `internal/infrastructure/adapters/suricata_eve_parser_test.go` |
| 87 | `infrastructure/adapters/SuricataEveParserTest` | `flowEventWithoutAlertIsObservationalNullVerdictAndUnresolved` | `TestFlowEventWithoutAlertIsObservationalNullVerdictAndUnresolved` | `internal/infrastructure/adapters/suricata_eve_parser_test.go` |
| 88 | `infrastructure/adapters/SuricataEveParserTest` | `nestedAlertTupleIsUsedWhenTopLevelTupleAbsent` | `TestNestedAlertTupleIsUsedWhenTopLevelTupleAbsent` | `internal/infrastructure/adapters/suricata_eve_parser_test.go` |
| 89 | `infrastructure/adapters/SuricataEveParserTest` | `malformedJsonAndMissingTimestampAreQuarantined` | `TestMalformedJSONAndMissingTimestampAreQuarantined` | `internal/infrastructure/adapters/suricata_eve_parser_test.go` |
| 90 | `infrastructure/adapters/WazuhAlertParserTest` | `alertMapsAgentRuleAndSeverityWithNullVerdict` | `TestWazuhAlertMapsAgentRuleAndSeverityWithNullVerdict` | `internal/infrastructure/adapters/wazuh_alert_parser_test.go` |
| 91 | `infrastructure/adapters/WazuhAlertParserTest` | `alertPipelineNormalizesToUnresolvedWithAssetRuleAndSeverity` | `TestWazuhAlertPipelineNormalizesToUnresolvedWithAssetRuleAndSeverity` | `internal/infrastructure/adapters/wazuh_alert_parser_test.go` |
| 92 | `infrastructure/adapters/WazuhAlertParserTest` | `topLevelIdWinsAndOffsetTimestampAndAgentNameFallbackApply` | `TestWazuhTopLevelIDWinsAndOffsetTimestampAndAgentNameFallbackApply` | `internal/infrastructure/adapters/wazuh_alert_parser_test.go` |
| 93 | `infrastructure/adapters/WazuhAlertParserTest` | `malformedJsonAndMissingTimestampAreQuarantined` | `TestWazuhMalformedJSONAndMissingTimestampAreQuarantined` | `internal/infrastructure/adapters/wazuh_alert_parser_test.go` |
| 94 | `infrastructure/adapters/ZeekLogParserTest` | `connMapsTupleProtoAndUidWithNullVerdict` | `TestZeekConnMapsTupleProtoAndUIDWithNullVerdict` | `internal/infrastructure/adapters/zeek_log_parser_test.go` |
| 95 | `infrastructure/adapters/ZeekLogParserTest` | `connPipelineNormalizesToUnresolvedWithTuplePreserved` | `TestZeekConnPipelineNormalizesToUnresolvedWithTuplePreserved` | `internal/infrastructure/adapters/zeek_log_parser_test.go` |
| 96 | `infrastructure/adapters/ZeekLogParserTest` | `malformedJsonAndMissingTsAreQuarantined` | `TestZeekMalformedJSONAndMissingTsAreQuarantined` | `internal/infrastructure/adapters/zeek_log_parser_test.go` |
| 97 | `infrastructure/persistence/SqliteAuditStoreTest` | `appendAndFindAllRoundTripAllFieldsIncludingNullTenantId` | `TestSQLiteAuditStoreAppendAndFindAllRoundTripAllFields` | `internal/infrastructure/persistence/sqlite_audit_store_test.go` |
| 98 | `infrastructure/persistence/SqliteAuditStoreTest` | `findAllPreservesAppendOrder` | `TestSQLiteAuditStoreFindAllPreservesAppendOrder` | `internal/infrastructure/persistence/sqlite_audit_store_test.go` |
| 99 | `infrastructure/persistence/SqliteAuditStoreTest` | `auditPortIsAppendOnlyWithNoMutatorMethods` | `TestSQLiteAuditPortIsAppendOnlyWithNoMutatorMethods` | `internal/infrastructure/persistence/sqlite_audit_store_test.go` |
| 100 | `infrastructure/persistence/SqliteAuditStoreTest` | `closeAndReopenPreservesAuditTrail` | `TestSQLiteAuditStoreCloseAndReopenPreservesAuditTrail` | `internal/infrastructure/persistence/sqlite_audit_store_test.go` |
| 101 | `infrastructure/persistence/SqliteAuditStoreTest` | `singleArgumentConstructorUsesDedicatedDefaultNamespace` | `TestSQLiteAuditStoreSingleArgumentConstructorUsesDedicatedDefaultNamespace` | `internal/infrastructure/persistence/sqlite_audit_store_test.go` |
| 102 | `infrastructure/persistence/SqliteAuditStoreTest` | `namespacesInOneFileKeepTrailsDisjoint` | `TestSQLiteAuditStoreNamespacesInOneFileKeepTrailsDisjoint` | `internal/infrastructure/persistence/sqlite_audit_store_test.go` |
| 103 | `infrastructure/persistence/SqliteAuditStoreTest` | `tenantServiceAuditTrailSurvivesRestart` | `TestSQLiteAuditStoreTenantServiceAuditTrailSurvivesRestart` | `internal/infrastructure/persistence/sqlite_audit_store_test.go` |
| 104 | `infrastructure/persistence/SqliteAuditStoreTest` | `reportIdsDoNotRestartAtReportOneAfterRestart` | `TestSQLiteAuditStoreReportIDsDoNotRestartAtReportOneAfterRestart` | `internal/infrastructure/persistence/sqlite_audit_store_test.go` |
| 105 | `infrastructure/persistence/SqliteAuditStoreTest` | `constructorRejectsNullDbFileAndInvalidNamespaces` | `TestSQLiteAuditStoreRejectsBlankDBFileAndInvalidNamespaces` | `internal/infrastructure/persistence/sqlite_audit_store_test.go` |
| 106 | `infrastructure/persistence/SqliteEnrolmentStoreTest` | `saveAndFindByEndpointIdRoundTripAllFields` | `TestSQLiteEnrolmentStoreSaveAndFindRoundTripAllFields` | `internal/infrastructure/persistence/sqlite_enrolment_store_test.go` |
| 107 | `infrastructure/persistence/SqliteEnrolmentStoreTest` | `saveReplacesExistingRecordInPlace` | `TestSQLiteEnrolmentStoreSaveReplacesExistingRecordInPlace` | `internal/infrastructure/persistence/sqlite_enrolment_store_test.go` |
| 108 | `infrastructure/persistence/SqliteEnrolmentStoreTest` | `findByTenantAndFindAllKeepInsertionOrderAcrossTenants` | `TestSQLiteEnrolmentStoreListsKeepInsertionOrderAcrossTenants` | `internal/infrastructure/persistence/sqlite_enrolment_store_test.go` |
| 109 | `infrastructure/persistence/SqliteEnrolmentStoreTest` | `nullAndBlankLookupsFailClosedAndSaveRejectsBlankEndpointId` | `TestSQLiteEnrolmentStoreBlankLookupsFailClosedAndSaveRejectsBlankID` | `internal/infrastructure/persistence/sqlite_enrolment_store_test.go` |
| 110 | `infrastructure/persistence/SqliteEnrolmentStoreTest` | `closeAndReopenPreservesEnrolments` | `TestSQLiteEnrolmentStoreCloseAndReopenPreservesEnrolments` | `internal/infrastructure/persistence/sqlite_enrolment_store_test.go` |
| 111 | `infrastructure/persistence/SqliteEnrolmentStoreTest` | `idempotentDiscoverySurvivesServiceRestart` | `TestSQLiteEnrolmentIdempotentDiscoverySurvivesServiceRestart` | `internal/infrastructure/persistence/sqlite_enrolment_store_test.go` |
| 112 | `infrastructure/persistence/SqliteEnrolmentStoreTest` | `lifecycleTransitionAndHeartbeatSurviveServiceRestart` | `TestSQLiteEnrolmentLifecycleTransitionAndHeartbeatSurviveRestart` | `internal/infrastructure/persistence/sqlite_enrolment_store_test.go` |
| 113 | `infrastructure/persistence/SqliteEnrolmentStoreTest` | `constructorRejectsNullDbFileAndNullServiceDependencies` | `TestSQLiteEnrolmentStoreRejectsBlankDBFileAndNilServiceDependencies` | `internal/infrastructure/persistence/sqlite_enrolment_store_test.go` |
| 114 | `infrastructure/persistence/SqliteEventRepositoryTest` | `roundTripMaximalEventPreservesAllFields` | `TestRoundTripMaximalEventPreservesAllFields` | `internal/infrastructure/persistence/sqlite_event_repository_test.go` |
| 115 | `infrastructure/persistence/SqliteEventRepositoryTest` | `duplicateSaveReturnsExistingAndCountsOnce` | `TestDuplicateSaveReturnsExistingAndCountsOnce` | `internal/infrastructure/persistence/sqlite_event_repository_test.go` |
| 116 | `infrastructure/persistence/SqliteEventRepositoryTest` | `tenantIsolationSameVendorIdStoredPerTenantAndBlankTenantFailClosed` | `TestTenantIsolationSameVendorIDStoredPerTenantAndBlankTenantFailClosed` | `internal/infrastructure/persistence/sqlite_event_repository_test.go` |
| 117 | `infrastructure/persistence/SqliteEventRepositoryTest` | `restartPersistenceReturnsStoredEventAndStillDedupes` | `TestRestartPersistenceReturnsStoredEventAndStillDedupes` | `internal/infrastructure/persistence/sqlite_event_repository_test.go` |
| 118 | `infrastructure/persistence/SqliteEventRepositoryTest` | `validationMirrorsInMemoryMessages` | `TestValidationMirrorsInMemoryMessages` | `internal/infrastructure/persistence/sqlite_event_repository_test.go` |
| 119 | `infrastructure/persistence/SqliteIncidentStoreTest` | `saveAndFindByIncidentIdRoundTripAllFields` | `TestSQLiteIncidentStoreSaveAndFindRoundTripAllFields` | `internal/infrastructure/persistence/sqlite_incident_store_test.go` |
| 120 | `infrastructure/persistence/SqliteIncidentStoreTest` | `saveReplacesExistingRecordAndConstituentsExactly` | `TestSQLiteIncidentStoreSaveReplacesExistingRecordAndConstituentsExactly` | `internal/infrastructure/persistence/sqlite_incident_store_test.go` |
| 121 | `infrastructure/persistence/SqliteIncidentStoreTest` | `findByTenantKeepsInsertionOrderAndIsolatesTenants` | `TestSQLiteIncidentStoreFindByTenantKeepsInsertionOrderAndIsolatesTenants` | `internal/infrastructure/persistence/sqlite_incident_store_test.go` |
| 122 | `infrastructure/persistence/SqliteIncidentStoreTest` | `nullAndBlankLookupsFailClosedAndSaveRejectsBlankIncidentId` | `TestSQLiteIncidentStoreBlankLookupsFailClosedAndSaveRejectsBlankID` | `internal/infrastructure/persistence/sqlite_incident_store_test.go` |
| 123 | `infrastructure/persistence/SqliteIncidentStoreTest` | `closeAndReopenPreservesIncidents` | `TestSQLiteIncidentStoreCloseAndReopenPreservesIncidents` | `internal/infrastructure/persistence/sqlite_incident_store_test.go` |
| 124 | `infrastructure/persistence/SqliteIncidentStoreTest` | `incidentAndTransitionsSurviveServiceRestartAndIdCounterContinues` | `TestSQLiteIncidentStoreIncidentAndTransitionsSurviveServiceRestart` | `internal/infrastructure/persistence/sqlite_incident_store_test.go` |
| 125 | `infrastructure/persistence/SqliteIncidentStoreTest` | `constructorRejectsNullDbFileAndNullServiceDependencies` | `TestSQLiteIncidentStoreRejectsBlankDBFileAndNilServiceDependencies` | `internal/infrastructure/persistence/sqlite_incident_store_test.go` |
| 126 | `infrastructure/persistence/SqliteOutboxStoreTest` | `insertFindByTenantAndEventAndFindByMessageIdRoundTripAllFields` | `TestSQLiteOutboxStoreInsertFindRoundTripAllFields` | `internal/infrastructure/persistence/sqlite_outbox_store_test.go` |
| 127 | `infrastructure/persistence/SqliteOutboxStoreTest` | `updatePersistsStateAttemptsAndLastError` | `TestSQLiteOutboxStoreUpdatePersistsStateAttemptsAndLastError` | `internal/infrastructure/persistence/sqlite_outbox_store_test.go` |
| 128 | `infrastructure/persistence/SqliteOutboxStoreTest` | `findByTenantAndStateAndFindByStateFilterInInsertionOrder` | `TestSQLiteOutboxStoreFiltersInInsertionOrder` | `internal/infrastructure/persistence/sqlite_outbox_store_test.go` |
| 129 | `infrastructure/persistence/SqliteOutboxStoreTest` | `duplicateTenantAndEventInsertViolatesUniqueConstraint` | `TestSQLiteOutboxStoreDuplicateConstraintsSurfaceAsStateErrors` | `internal/infrastructure/persistence/sqlite_outbox_store_test.go` |
| 130 | `infrastructure/persistence/SqliteOutboxStoreTest` | `closeAndReopenPreservesStoredRecords` | `TestSQLiteOutboxStoreCloseAndReopenPreservesRecords` | `internal/infrastructure/persistence/sqlite_outbox_store_test.go` |
| 131 | `infrastructure/persistence/SqliteOutboxStoreTest` | `queuedRecordSurvivesServiceRestartAndFlushesSent` | `TestSQLiteOutboxQueuedRecordSurvivesServiceRestartAndFlushesSent` | `internal/infrastructure/persistence/sqlite_outbox_store_test.go` |
| 132 | `infrastructure/persistence/SqliteOutboxStoreTest` | `constructorRejectsNullDbFile` | `TestSQLiteOutboxStoreRejectsBlankDBFile` | `internal/infrastructure/persistence/sqlite_outbox_store_test.go` |
| 133 | `infrastructure/persistence/SqlitePolicyStoreTest` | `saveAndFindRoundTripAllFields` | `TestSQLitePolicyStoreSaveAndFindRoundTripAllFields` | `internal/infrastructure/persistence/sqlite_policy_store_test.go` |
| 134 | `infrastructure/persistence/SqlitePolicyStoreTest` | `listVersionsKeepsInsertionOrderAcrossInterleavedTenantsAndPolicies` | `TestSQLitePolicyStoreListVersionsKeepsInsertionOrder` | `internal/infrastructure/persistence/sqlite_policy_store_test.go` |
| 135 | `infrastructure/persistence/SqlitePolicyStoreTest` | `saveReplacesExistingRecordInPlace` | `TestSQLitePolicyStoreSaveReplacesExistingRecordInPlace` | `internal/infrastructure/persistence/sqlite_policy_store_test.go` |
| 136 | `infrastructure/persistence/SqlitePolicyStoreTest` | `nullAndBlankComponentsFailClosed` | `TestSQLitePolicyStoreBlankComponentsFailClosed` | `internal/infrastructure/persistence/sqlite_policy_store_test.go` |
| 137 | `infrastructure/persistence/SqlitePolicyStoreTest` | `deployedRecordAndRollbackTargetSaveAndFind` | `TestSQLitePolicyStoreDeployedRecordAndRollbackTarget` | `internal/infrastructure/persistence/sqlite_policy_store_test.go` |
| 138 | `infrastructure/persistence/SqlitePolicyStoreTest` | `closeAndReopenPreservesPoliciesDeployedAndRollbackTarget` | `TestSQLitePolicyStoreCloseAndReopenPreservesState` | `internal/infrastructure/persistence/sqlite_policy_store_test.go` |
| 139 | `infrastructure/persistence/SqlitePolicyStoreTest` | `deployedAndRollbackTargetSurviveServiceRestart` | `TestSQLitePolicyDeployedAndRollbackSurviveServiceRestart` | `internal/infrastructure/persistence/sqlite_policy_store_test.go` |
| 140 | `infrastructure/persistence/SqlitePolicyStoreTest` | `constructorRejectsNullDbFileAndNullServiceDependencies` | `TestSQLitePolicyStoreRejectsBlankDBFileAndNilServiceDependencies` | `internal/infrastructure/persistence/sqlite_policy_store_test.go` |
| 141 | `infrastructure/persistence/SqliteScanJobStoreTest` | `saveAndFindByJobIdRoundTripAllFields` | `TestSQLiteScanJobStoreSaveAndFindRoundTripAllFields` | `internal/infrastructure/persistence/sqlite_scan_job_store_test.go` |
| 142 | `infrastructure/persistence/SqliteScanJobStoreTest` | `saveReplacesExistingRecordExactlyInPlace` | `TestSQLiteScanJobStoreSaveReplacesRecordInPlace` | `internal/infrastructure/persistence/sqlite_scan_job_store_test.go` |
| 143 | `infrastructure/persistence/SqliteScanJobStoreTest` | `findByTenantKeepsInsertionOrderAndIsolatesTenants` | `TestSQLiteScanJobStoreListsKeepInsertionOrderAcrossTenants` | `internal/infrastructure/persistence/sqlite_scan_job_store_test.go` |
| 144 | `infrastructure/persistence/SqliteScanJobStoreTest` | `nullAndBlankLookupsFailClosedAndSaveRejectsBlankJobId` | `TestSQLiteScanJobStoreBlankLookupsFailClosedAndSaveRejectsBlankID` | `internal/infrastructure/persistence/sqlite_scan_job_store_test.go` |
| 145 | `infrastructure/persistence/SqliteScanJobStoreTest` | `closeAndReopenPreservesScanJobs` | `TestSQLiteScanJobStoreCloseAndReopenPreservesScanJobs` | `internal/infrastructure/persistence/sqlite_scan_job_store_test.go` |
| 146 | `infrastructure/persistence/SqliteScanJobStoreTest` | `scanJobsSurviveServiceRestartAndIdCounterContinues` | `TestSQLiteScanJobStoreScanJobsSurviveServiceRestartAndIDCounterContinues` | `internal/infrastructure/persistence/sqlite_scan_job_store_test.go` |
| 147 | `infrastructure/persistence/SqliteScanJobStoreTest` | `constructorRejectsNullDbFileAndNullServiceDependencies` | `TestSQLiteScanJobStoreRejectsBlankDBFileAndNilServiceDependencies` | `internal/infrastructure/persistence/sqlite_scan_job_store_test.go` |
| 148 | `infrastructure/persistence/SqliteSessionStoreTest` | `saveAndFindBySessionIdRoundTripAllFields` | `TestSQLiteSessionStoreSaveAndFindRoundTripAllFields` | `internal/infrastructure/persistence/sqlite_session_store_test.go` |
| 149 | `infrastructure/persistence/SqliteSessionStoreTest` | `saveReplacesExistingRecordUnderSameDigest` | `TestSQLiteSessionStoreSaveReplacesExistingRecord` | `internal/infrastructure/persistence/sqlite_session_store_test.go` |
| 150 | `infrastructure/persistence/SqliteSessionStoreTest` | `nullAndBlankLookupsFailClosedAndDeleteRemoves` | `TestSQLiteSessionStoreBlankLookupsFailClosedAndDeleteRemoves` | `internal/infrastructure/persistence/sqlite_session_store_test.go` |
| 151 | `infrastructure/persistence/SqliteSessionStoreTest` | `closeAndReopenPreservesStoredSessions` | `TestSQLiteSessionStoreCloseAndReopenPreservesSessions` | `internal/infrastructure/persistence/sqlite_session_store_test.go` |
| 152 | `infrastructure/persistence/SqliteSessionStoreTest` | `sessionSurvivesServiceRestartStoredByDigestNotRawToken` | `TestSQLiteSessionSurvivesServiceRestartStoredByDigestNotRawToken` | `internal/infrastructure/persistence/sqlite_session_store_test.go` |
| 153 | `infrastructure/persistence/SqliteSessionStoreTest` | `revokedSessionStaysRevokedAcrossServiceRestart` | `TestSQLiteSessionRevokedStaysRevokedAcrossServiceRestart` | `internal/infrastructure/persistence/sqlite_session_store_test.go` |
| 154 | `infrastructure/persistence/SqliteSessionStoreTest` | `constructorRejectsNullDbFile` | `TestSQLiteSessionStoreRejectsBlankDBFile` | `internal/infrastructure/persistence/sqlite_session_store_test.go` |
| 155 | `infrastructure/persistence/SqliteTenantStoreTest` | `saveTenantAndFindTenantRoundTripAllFields` | `TestSQLiteTenantStoreSaveTenantRoundTripAllFields` | `internal/infrastructure/persistence/sqlite_tenant_store_test.go` |
| 156 | `infrastructure/persistence/SqliteTenantStoreTest` | `saveBindingAndFindBindingByApplianceIdRoundTripAllFields` | `TestSQLiteTenantStoreSaveBindingRoundTripAllFields` | `internal/infrastructure/persistence/sqlite_tenant_store_test.go` |
| 157 | `infrastructure/persistence/SqliteTenantStoreTest` | `saveTenantAndSaveBindingReplaceInPlace` | `TestSQLiteTenantStoreUpsertsInPlace` | `internal/infrastructure/persistence/sqlite_tenant_store_test.go` |
| 158 | `infrastructure/persistence/SqliteTenantStoreTest` | `nullAndBlankLookupsFailClosedAndDeleteBindingRemoves` | `TestSQLiteTenantStoreBlankLookupsFailClosedAndDeleteRemoves` | `internal/infrastructure/persistence/sqlite_tenant_store_test.go` |
| 159 | `infrastructure/persistence/SqliteTenantStoreTest` | `closeAndReopenPreservesTenantsAndBindings` | `TestSQLiteTenantStoreCloseAndReopenPreservesTenantsAndBindings` | `internal/infrastructure/persistence/sqlite_tenant_store_test.go` |
| 160 | `infrastructure/persistence/SqliteTenantStoreTest` | `bindingSurvivesServiceRestartAndStaysEnforced` | `TestSQLiteTenantBindingSurvivesServiceRestartAndStaysEnforced` | `internal/infrastructure/persistence/sqlite_tenant_store_test.go` |
| 161 | `infrastructure/persistence/SqliteTenantStoreTest` | `constructorRejectsNullDbFile` | `TestSQLiteTenantStoreRejectsBlankDBFile` | `internal/infrastructure/persistence/sqlite_tenant_store_test.go` |
| 162 | `LogRedactionTest` | `keyValuePasswordCanaryIsRedactedAndBenignTextPreserved` | `TestLogRedactionKeyValuePasswordCanaryIsRedactedAndBenignTextPreserved` | `internal/application/log_redaction_test.go` |
| 163 | `LogRedactionTest` | `jsonTokenCanaryIsRedacted` | `TestLogRedactionJSONTokenCanaryIsRedacted` | `internal/application/log_redaction_test.go` |
| 164 | `LogRedactionTest` | `authorizationBearerCanaryIsRedacted` | `TestLogRedactionAuthorizationBearerCanaryIsRedacted` | `internal/application/log_redaction_test.go` |
| 165 | `LogRedactionTest` | `sensitiveKeysAreMatchedCaseInsensitively` | `TestLogRedactionSensitiveKeysAreMatchedCaseInsensitively` | `internal/application/log_redaction_test.go` |
| 166 | `LogRedactionTest` | `attributesMapSensitiveValueIsRedactedAndBenignValuePreserved` | `TestLogRedactionAttributesSensitiveValueIsRedactedAndBenignValuePreserved` | `internal/application/log_redaction_test.go` |
| 167 | `LogRedactionTest` | `combinedMessageAndAttributesLeaveNoCanaryInSink` | `TestLogRedactionCombinedMessageAndAttributesLeaveNoCanaryInSink` | `internal/application/log_redaction_test.go` |
| 168 | `LogRedactionTest` | `benignMessageIsUnchangedExactly` | `TestLogRedactionBenignMessageIsUnchangedExactly` | `internal/application/log_redaction_test.go` |
| 169 | `LogRedactionTest` | `nullHandlingForRedactLogLevelAttributesAndMessage` | `TestLogRedactionNullHandlingForRedactLogLevelAttributesAndMessage` | `internal/application/log_redaction_test.go` |
| 170 | `LogRedactionTest` | `apiKeyUnderscoreVariantIsRedacted` | `TestLogRedactionAPIKeyUnderscoreVariantIsRedacted` | `internal/application/log_redaction_test.go` |
| 171 | `LogRedactionTest` | `linesReturnsUnmodifiableSnapshotCopy` | `TestLogRedactionLinesReturnsDefensiveSnapshotCopy` | `internal/application/log_redaction_test.go` |
| 172 | `MediaVerificationTest` | `validSignedManifestIsAccepted` | `TestMediaVerificationValidSignedManifestIsAccepted` | `internal/application/media_verification_test.go` |
| 173 | `MediaVerificationTest` | `tamperedPayloadIsQuarantined` | `TestMediaVerificationTamperedPayloadIsQuarantined` | `internal/application/media_verification_test.go` |
| 174 | `MediaVerificationTest` | `signatureForOtherBytesIsQuarantinedEvenWhenHashMatchesTamperedPayload` | `TestMediaVerificationSignatureForOtherBytesIsQuarantinedEvenWhenHashMatchesTamperedPayload` | `internal/application/media_verification_test.go` |
| 175 | `MediaVerificationTest` | `wrongSignerKeyIsQuarantined` | `TestMediaVerificationWrongSignerKeyIsQuarantined` | `internal/application/media_verification_test.go` |
| 176 | `MediaVerificationTest` | `hashMismatchIsQuarantined` | `TestMediaVerificationHashMismatchIsQuarantined` | `internal/application/media_verification_test.go` |
| 177 | `MediaVerificationTest` | `downgradeBelowMinimumVersionIsQuarantined` | `TestMediaVerificationDowngradeBelowMinimumVersionIsQuarantined` | `internal/application/media_verification_test.go` |
| 178 | `MediaVerificationTest` | `malformedVersionIsQuarantined` | `TestMediaVerificationMalformedVersionIsQuarantined` | `internal/application/media_verification_test.go` |
| 179 | `MediaVerificationTest` | `blankSignerKeyIdIsQuarantined` | `TestMediaVerificationBlankSignerKeyIDIsQuarantined` | `internal/application/media_verification_test.go` |
| 180 | `MediaVerificationTest` | `signerIdMismatchIsQuarantinedDespiteValidSignatureByTrustedKey` | `TestMediaVerificationSignerIDMismatchIsQuarantinedDespiteValidSignatureByTrustedKey` | `internal/application/media_verification_test.go` |
| 181 | `MediaVerificationTest` | `emptyPayloadIsQuarantined` | `TestMediaVerificationEmptyPayloadIsQuarantined` | `internal/application/media_verification_test.go` |
| 182 | `MediaVerificationTest` | `constructorRejectsNullKeyBlankSignerBlankMinimumAndMalformedMinimumVersion` | `TestMediaVerificationConstructorRejectsNullKeyBlankSignerBlankMinimumAndMalformedMinimumVersion` | `internal/application/media_verification_test.go` |
| 183 | `NormalizationTest` | `allowedVerdictsMapToAllowed` | `TestAllowedVerdictsMapToAllowed` | `internal/application/normalization_service_test.go` |
| 184 | `NormalizationTest` | `detectedVerdictsMapToDetected` | `TestDetectedVerdictsMapToDetected` | `internal/application/normalization_service_test.go` |
| 185 | `NormalizationTest` | `preventedVerdictsMapToPrevented` | `TestPreventedVerdictsMapToPrevented` | `internal/application/normalization_service_test.go` |
| 186 | `NormalizationTest` | `incidentVerdictMapsToIncident` | `TestIncidentVerdictMapsToIncident` | `internal/application/normalization_service_test.go` |
| 187 | `NormalizationTest` | `unknownAndNullVerdictsMapToUnresolvedNeverAllowed` | `TestUnknownAndNullVerdictsMapToUnresolvedNeverAllowed` | `internal/application/normalization_service_test.go` |
| 188 | `NormalizationTest` | `verdictMatchingTrimsAndIgnoresCase` | `TestVerdictMatchingTrimsAndIgnoresCase` | `internal/application/normalization_service_test.go` |
| 189 | `NormalizationTest` | `blankVendorEventIdIsQuarantined` | `TestBlankVendorEventIDIsQuarantined` | `internal/application/normalization_service_test.go` |
| 190 | `NormalizationTest` | `blankSourceOrSensorAndMissingObservedAtAreQuarantined` | `TestBlankSourceOrSensorAndMissingObservedAtAreQuarantined` | `internal/application/normalization_service_test.go` |
| 191 | `NormalizationTest` | `eventIdIsDeterministicForSameInput` | `TestEventIDIsDeterministicForSameInput` | `internal/application/normalization_service_test.go` |
| 192 | `NormalizationTest` | `fieldsArePreservedAndSchemaAndTimesAreSet` | `TestFieldsArePreservedAndSchemaAndTimesAreSet` | `internal/application/normalization_service_test.go` |
| 193 | `NormalizationTest` | `redeliveryIsDedupedByRepository` | `TestRedeliveryIsDedupedByRepository` | `internal/application/normalization_service_test.go` |
| 194 | `OutboxServiceTest` | `enqueueAndFlushSuccessSendsPayloadAndMarksSent` | `TestEnqueueAndFlushSuccessSendsPayloadAndMarksSent` | `internal/application/outbox_service_test.go` |
| 195 | `OutboxServiceTest` | `dedupeReturnsExistingRecordAndFlushSendsOnce` | `TestDedupeReturnsExistingRecordAndFlushSendsOnce` | `internal/application/outbox_service_test.go` |
| 196 | `OutboxServiceTest` | `flakyTransportRetriesTwiceThenSendsWithAttemptsCountingFailuresOnly` | `TestFlakyTransportRetriesTwiceThenSendsWithAttemptsCountingFailuresOnly` | `internal/application/outbox_service_test.go` |
| 197 | `OutboxServiceTest` | `alwaysFailingTransportDeadLettersAfterThreeAttemptsAndIsNotRetried` | `TestAlwaysFailingTransportDeadLettersAfterThreeAttemptsAndIsNotRetried` | `internal/application/outbox_service_test.go` |
| 198 | `OutboxServiceTest` | `flushOnlySendsFlushedTenantRecords` | `TestFlushOnlySendsFlushedTenantRecords` | `internal/application/outbox_service_test.go` |
| 199 | `OutboxServiceTest` | `deniedEnqueueIsRejectedAuditedAndNeverCallsTransport` | `TestDeniedEnqueueIsRejectedAuditedAndNeverCallsTransport` | `internal/application/outbox_service_test.go` |
| 200 | `OutboxServiceTest` | `deniedFlushIsRejectedAuditedAndNeverCallsTransport` | `TestDeniedFlushIsRejectedAuditedAndNeverCallsTransport` | `internal/application/outbox_service_test.go` |
| 201 | `OutboxServiceTest` | `blankActorIsIllegalArgumentBeforeAuthorizationAndWritesNoAudit` | `TestBlankActorIsIllegalArgumentBeforeAuthorizationAndWritesNoAudit` | `internal/application/outbox_service_test.go` |
| 202 | `OutboxServiceTest` | `blankTenantAndEventIdsAreIllegalArgumentAfterGate` | `TestBlankTenantAndEventIDsAreIllegalArgumentAfterGate` | `internal/application/outbox_service_test.go` |
| 203 | `OutboxServiceTest` | `constructorRejectsNullsUnknownMessageIdIsIllegalArgumentAndCopiesAreUnmodifiable` | `TestConstructorRejectsNullsUnknownMessageIDIsIllegalArgumentAndCopiesAreUnmodifiable` | `internal/application/outbox_service_test.go` |
| 204 | `OutboxServiceTest` | `loopbackFlushViaJdkHttpTransportSendsPutAndMarksSent` | `TestLoopbackFlushViaHTTPTransportSendsPutAndMarksSent` | `internal/application/outbox_service_test.go` |
| 205 | `PolicyLifecycleTest` | `happyPathProposeReviewApproveDeployIsAudited` | `TestPolicyLifecycleHappyPathProposeReviewApproveDeployIsAudited` | `internal/application/policy_lifecycle_test.go` |
| 206 | `PolicyLifecycleTest` | `deployFromDraftIsRejected` | `TestPolicyLifecycleDeployFromDraftIsRejected` | `internal/application/policy_lifecycle_test.go` |
| 207 | `PolicyLifecycleTest` | `rollbackAfterSecondDeployRestoresFirst` | `TestPolicyLifecycleRollbackAfterSecondDeployRestoresFirst` | `internal/application/policy_lifecycle_test.go` |
| 208 | `PolicyLifecycleTest` | `approveExceptionBlankJustificationIsRejected` | `TestPolicyLifecycleApproveExceptionBlankJustificationIsRejected` | `internal/application/policy_lifecycle_test.go` |
| 209 | `PolicyLifecycleTest` | `approveExceptionExpiredIsRejected` | `TestPolicyLifecycleApproveExceptionExpiredIsRejected` | `internal/application/policy_lifecycle_test.go` |
| 210 | `PolicyLifecycleTest` | `approveExceptionWithJustificationAndFutureExpiryApprovesAndAuditsJustification` | `TestPolicyLifecycleApproveExceptionWithJustificationAndFutureExpiryApprovesAndAuditsJustification` | `internal/application/policy_lifecycle_test.go` |
| 211 | `PolicyLifecycleTest` | `rejectFromReviewEndsInRejected` | `TestPolicyLifecycleRejectFromReviewEndsInRejected` | `internal/application/policy_lifecycle_test.go` |
| 212 | `PolicyLifecycleTest` | `unknownIdIsRejected` | `TestPolicyLifecycleUnknownIDIsRejected` | `internal/application/policy_lifecycle_test.go` |
| 213 | `PolicyLifecycleTest` | `deniedActorCannotPropose` | `TestPolicyLifecycleDeniedActorCannotPropose` | `internal/application/policy_lifecycle_test.go` |
| 214 | `PolicyLifecycleTest` | `deniedDeployLeavesStateApproved` | `TestPolicyLifecycleDeniedDeployLeavesStateApproved` | `internal/application/policy_lifecycle_test.go` |
| 215 | `PolicyLifecycleTest` | `blankActorRejected` | `TestPolicyLifecycleBlankActorRejected` | `internal/application/policy_lifecycle_test.go` |
| 216 | `presentation/MainSmokeTest` | `mainRunsStubDemoWithoutThrowing` | `TestRunStubDemoWithoutThrowing` | `cmd/aegis-core/main_test.go` |
| 217 | `PromotionTest` | `corroboratedPreventedPromotesToIncident` | `TestCorroboratedPreventedPromotesToIncident` | `internal/application/promotion_test.go` |
| 218 | `PromotionTest` | `corroboratedIndicatorDetectionPromotesToIncident` | `TestCorroboratedIndicatorDetectionPromotesToIncident` | `internal/application/promotion_test.go` |
| 219 | `PromotionTest` | `corroboratedPreventedTakesPrecedenceOverIndicatorDetection` | `TestCorroboratedPreventedTakesPrecedenceOverIndicatorDetection` | `internal/application/promotion_test.go` |
| 220 | `PromotionTest` | `singleSourcePreventedStaysPreventedWithoutPromotionReason` | `TestSingleSourcePreventedStaysPreventedWithoutPromotionReason` | `internal/application/promotion_test.go` |
| 221 | `PromotionTest` | `allowedOnlyStaysAllowed` | `TestAllowedOnlyStaysAllowed` | `internal/application/promotion_test.go` |
| 222 | `PromotionTest` | `detectedWithIndicatorFromSingleSourceStaysDetected` | `TestDetectedWithIndicatorFromSingleSourceStaysDetected` | `internal/application/promotion_test.go` |
| 223 | `PromotionTest` | `highestPrecedenceWinsWithoutCorroboration` | `TestHighestPrecedenceWinsWithoutCorroboration` | `internal/application/promotion_test.go` |
| 224 | `PromotionTest` | `unresolvedOutranksAllowed` | `TestUnresolvedOutranksAllowed` | `internal/application/promotion_test.go` |
| 225 | `PromotionTest` | `nullSourceTypeDoesNotCountTowardsCorroboration` | `TestNullSourceTypeDoesNotCountTowardsCorroboration` | `internal/application/promotion_test.go` |
| 226 | `PromotionTest` | `emptyGroupIsUnresolved` | `TestEmptyGroupIsUnresolved` | `internal/application/promotion_test.go` |
| 227 | `PromotionTest` | `nullGroupThrows` | `TestNullGroupThrows` | `internal/application/promotion_test.go` |
| 228 | `ReportServiceTest` | `postureReportCountsDispositionsExactly` | `TestReportServicePostureReportCountsDispositionsExactly` | `internal/application/report_service_test.go` |
| 229 | `ReportServiceTest` | `incidentSummaryListsSeededIncident` | `TestReportServiceIncidentSummaryListsSeededIncident` | `internal/application/report_service_test.go` |
| 230 | `ReportServiceTest` | `crossTenantReportsOnlyCountOwnEventsAndIncidents` | `TestReportServiceCrossTenantReportsOnlyCountOwnEventsAndIncidents` | `internal/application/report_service_test.go` |
| 231 | `ReportServiceTest` | `deniedActorIsAuditedAndConsumesNoReportId` | `TestReportServiceDeniedActorIsAuditedAndConsumesNoReportID` | `internal/application/report_service_test.go` |
| 232 | `ReportServiceTest` | `hashAndContentAreStableAcrossGenerationsOverUnchangedData` | `TestReportServiceHashAndContentAreStableAcrossGenerationsOverUnchangedData` | `internal/application/report_service_test.go` |
| 233 | `ReportServiceTest` | `blankTenantNullKindNullInstantAndBlankActorAreRejected` | `TestReportServiceBlankTenantNullKindNullInstantAndBlankActorAreRejected` | `internal/application/report_service_test.go` |
| 234 | `ReportServiceTest` | `nullConstructorArgumentsAreRejected` | `TestReportServiceNullConstructorArgumentsAreRejected` | `internal/application/report_service_test.go` |
| 235 | `ScanJobServiceTest` | `submitThenPollCompletesWithResultSummary` | `TestScanJobSubmitThenPollCompletesWithResultSummary` | `internal/application/scan_job_service_test.go` |
| 236 | `ScanJobServiceTest` | `idempotentResubmitReturnsSameJobWithoutNewJob` | `TestScanJobIdempotentResubmitReturnsSameJobWithoutNewJob` | `internal/application/scan_job_service_test.go` |
| 237 | `ScanJobServiceTest` | `sameKeyWithDifferentTargetOrKindIsConflictAndStoresNothingNew` | `TestScanJobSameKeyWithDifferentTargetOrKindIsConflictAndStoresNothingNew` | `internal/application/scan_job_service_test.go` |
| 238 | `ScanJobServiceTest` | `runnerFailureTargetEndsFailedAfterPollWithNullResult` | `TestScanJobRunnerFailureTargetEndsFailedAfterPollWithBlankResult` | `internal/application/scan_job_service_test.go` |
| 239 | `ScanJobServiceTest` | `cancelQueuedWorksAndPollAfterwardsIsUnchanged` | `TestScanJobCancelQueuedWorksAndPollAfterwardsIsUnchanged` | `internal/application/scan_job_service_test.go` |
| 240 | `ScanJobServiceTest` | `cancelCompletedIsRejected` | `TestScanJobCancelCompletedIsRejected` | `internal/application/scan_job_service_test.go` |
| 241 | `ScanJobServiceTest` | `pollCompletedAgainReturnsUnchangedWithoutAudit` | `TestScanJobPollCompletedAgainReturnsUnchangedWithoutAudit` | `internal/application/scan_job_service_test.go` |
| 242 | `ScanJobServiceTest` | `unknownJobIdIsIllegalArgumentForPollCancelAndGet` | `TestScanJobUnknownJobIDIsIllegalArgumentForPollCancelAndGet` | `internal/application/scan_job_service_test.go` |
| 243 | `ScanJobServiceTest` | `deniedActorSubmitIsRejectedAuditedAndStoresNothing` | `TestScanJobDeniedActorSubmitIsRejectedAuditedAndStoresNothing` | `internal/application/scan_job_service_test.go` |
| 244 | `ScanJobServiceTest` | `deniedActorPollAndCancelAreAlsoGated` | `TestScanJobDeniedActorPollAndCancelAreAlsoGated` | `internal/application/scan_job_service_test.go` |
| 245 | `ScanJobServiceTest` | `blankActorIsIllegalArgumentBeforeAuthorizationAndWritesNoAudit` | `TestScanJobBlankActorIsIllegalArgumentBeforeAuthorizationAndWritesNoAudit` | `internal/application/scan_job_service_test.go` |
| 246 | `ScanJobServiceTest` | `blankFieldsAndNullKindAreIllegalArgumentAfterGate` | `TestScanJobBlankFieldsAndBlankKindAreIllegalArgumentAfterGate` | `internal/application/scan_job_service_test.go` |
| 247 | `ScanJobServiceTest` | `jobIdsAreDeterministicAndOnlyNewJobsConsumeSequence` | `TestScanJobIDsAreDeterministicAndOnlyNewJobsConsumeSequence` | `internal/application/scan_job_service_test.go` |
| 248 | `ScanJobServiceTest` | `nullConstructorArgumentsAreIllegalArgument` | `TestScanJobNullConstructorArgumentsAreIllegalArgument` | `internal/application/scan_job_service_test.go` |
| 249 | `ScanJobServiceTest` | `jobsAndAuditTrailAreUnmodifiableCopies` | `TestScanJobJobsAndAuditTrailAreDefensiveCopies` | `internal/application/scan_job_service_test.go` |
| 250 | `SessionServiceTest` | `createAndValidateHappyPathUsesSupplierToken` | `TestSessionServiceCreateAndValidateHappyPathUsesSupplierToken` | `internal/application/session_service_test.go` |
| 251 | `SessionServiceTest` | `storedRecordHoldsSha256HashNotRawToken` | `TestSessionServiceStoredRecordHoldsSHA256HashNotRawToken` | `internal/application/session_service_test.go` |
| 252 | `SessionServiceTest` | `fixationAttackerFixedIdIsInvalidAndCreatedIdComesFromSupplier` | `TestSessionServiceFixationAttackerFixedIDIsInvalidAndCreatedIDComesFromSupplier` | `internal/application/session_service_test.go` |
| 253 | `SessionServiceTest` | `expiryInstantItselfIsInvalid` | `TestSessionServiceExpiryInstantItselfIsInvalid` | `internal/application/session_service_test.go` |
| 254 | `SessionServiceTest` | `validateNeverThrowsForBlankUnknownOrNullNow` | `TestSessionServiceValidateNeverThrowsForBlankUnknownOrNullNow` | `internal/application/session_service_test.go` |
| 255 | `SessionServiceTest` | `validateRechecksAuthenticationOnEveryCall` | `TestSessionServiceValidateRechecksAuthenticationOnEveryCall` | `internal/application/session_service_test.go` |
| 256 | `SessionServiceTest` | `logoutRevokesAndIsIdempotent` | `TestSessionServiceLogoutRevokesAndIsIdempotent` | `internal/application/session_service_test.go` |
| 257 | `SessionServiceTest` | `rotateRevokesOldPreservesSubjectAndAbsoluteExpiry` | `TestSessionServiceRotateRevokesOldPreservesSubjectAndAbsoluteExpiry` | `internal/application/session_service_test.go` |
| 258 | `SessionServiceTest` | `rotateExpiredSessionIsRejectedAndLeavesRecordUnchanged` | `TestSessionServiceRotateExpiredSessionIsRejectedAndLeavesRecordUnchanged` | `internal/application/session_service_test.go` |
| 259 | `SessionServiceTest` | `rotateUnknownOrRevokedSessionIsRejected` | `TestSessionServiceRotateUnknownOrRevokedSessionIsRejected` | `internal/application/session_service_test.go` |
| 260 | `SessionServiceTest` | `rotateDuplicateTokenLeavesOldSessionUnchanged` | `TestSessionServiceRotateDuplicateTokenLeavesOldSessionUnchanged` | `internal/application/session_service_test.go` |
| 261 | `SessionServiceTest` | `deniedAuthenticationCreateThrowsAndStoresNothing` | `TestSessionServiceDeniedAuthenticationCreateThrowsAndStoresNothing` | `internal/application/session_service_test.go` |
| 262 | `SessionServiceTest` | `blankSubjectNullNowAndNonPositiveTtlAreIllegalArgument` | `TestSessionServiceBlankSubjectNullNowAndNonPositiveTTLAreIllegalArgument` | `internal/application/session_service_test.go` |
| 263 | `SessionServiceTest` | `duplicateTokenFromSupplierIsIllegalState` | `TestSessionServiceDuplicateTokenFromSupplierIsIllegalState` | `internal/application/session_service_test.go` |
| 264 | `SessionServiceTest` | `blankOrNullTokenFromSupplierIsIllegalState` | `TestSessionServiceBlankOrNullTokenFromSupplierIsIllegalState` | `internal/application/session_service_test.go` |
| 265 | `SessionServiceTest` | `unknownGetAndLogoutAreIllegalArgument` | `TestSessionServiceUnknownGetAndLogoutAreIllegalArgument` | `internal/application/session_service_test.go` |
| 266 | `SessionServiceTest` | `nullConstructorArgumentsAreIllegalArgument` | `TestSessionServiceNullConstructorArgumentsAreIllegalArgument` | `internal/application/session_service_test.go` |
| 267 | `SignedPolicyPullTest` | `happyPathPullsVerifiesAndDeploys` | `TestSignedPolicyHappyPathPullsVerifiesAndDeploys` | `internal/application/signed_policy_pull_test.go` |
| 268 | `SignedPolicyPullTest` | `tamperedActionIsQuarantinedAndNothingIsDeployed` | `TestSignedPolicyTamperedActionIsQuarantinedAndNothingIsDeployed` | `internal/application/signed_policy_pull_test.go` |
| 269 | `SignedPolicyPullTest` | `downgradedVersionIsQuarantinedAndNothingIsDeployed` | `TestSignedPolicyDowngradedVersionIsQuarantinedAndNothingIsDeployed` | `internal/application/signed_policy_pull_test.go` |
| 270 | `SignedPolicyPullTest` | `tenantMismatchIsQuarantinedWithoutAnyLifecycleCall` | `TestSignedPolicyTenantMismatchIsQuarantinedWithoutAnyLifecycleCall` | `internal/application/signed_policy_pull_test.go` |
| 271 | `SignedPolicyPullTest` | `deniedActorIsRejectedBeforeAnyTransportCall` | `TestSignedPolicyDeniedActorIsRejectedBeforeAnyTransportCall` | `internal/application/signed_policy_pull_test.go` |
| 272 | `SignedPolicyPullTest` | `malformedEnvelopeJsonIsQuarantined` | `TestSignedPolicyMalformedEnvelopeJSONIsQuarantined` | `internal/application/signed_policy_pull_test.go` |
| 273 | `SignedPolicyPullTest` | `constructorRejectsNullDependencies` | `TestSignedPolicyConstructorRejectsNullDependencies` | `internal/application/signed_policy_pull_test.go` |
| 274 | `StubAdaptersTest` | `duplicateSaveReturnsExistingAndCountsOnce` | `TestDuplicateSaveReturnsExistingAndCountsOnce` | `internal/infrastructure/stubs/in_memory_event_repository_test.go` |
| 275 | `StubAdaptersTest` | `saveOutcomeReportsFirstWinsForDuplicateKey` | `TestSaveOutcomeReportsFirstWinsForDuplicateKey` | `internal/infrastructure/stubs/in_memory_event_repository_test.go` |
| 276 | `StubAdaptersTest` | `nullVendorEventIdIsRejected` | `TestNullVendorEventIDIsRejected` | `internal/infrastructure/stubs/in_memory_event_repository_test.go` |
| 277 | `StubAdaptersTest` | `stubIdentityAlwaysDenies` | `TestStubIdentityAlwaysDenies` | `internal/infrastructure/stubs/identity_and_fakes_test.go` |
| 278 | `StubAdaptersTest` | `fakeThreatIntelReturnsScriptedIndicatorsAndStalenessFlag` | `TestFakeThreatIntelReturnsScriptedIndicatorsAndStalenessFlag` | `internal/infrastructure/stubs/identity_and_fakes_test.go` |
| 279 | `TenantLifecycleTest` | `happyPathCreateBindSuspendOffboardExportDeleteIsAuditedInOrder` | `TestTenantLifecycleHappyPathCreateBindSuspendOffboardExportDeleteIsAuditedInOrder` | `internal/application/tenant_lifecycle_test.go` |
| 280 | `TenantLifecycleTest` | `duplicateTenantIdIsIllegalArgument` | `TestTenantLifecycleDuplicateTenantIDIsIllegalArgument` | `internal/application/tenant_lifecycle_test.go` |
| 281 | `TenantLifecycleTest` | `bindingSameApplianceToSecondTenantIsIllegalState` | `TestTenantLifecycleBindingSameApplianceToSecondTenantIsIllegalState` | `internal/application/tenant_lifecycle_test.go` |
| 282 | `TenantLifecycleTest` | `bindingToSuspendedTenantIsIllegalState` | `TestTenantLifecycleBindingToSuspendedTenantIsIllegalState` | `internal/application/tenant_lifecycle_test.go` |
| 283 | `TenantLifecycleTest` | `revokeBindingThenRebindOtherTenantWorks` | `TestTenantLifecycleRevokeBindingThenRebindOtherTenantWorks` | `internal/application/tenant_lifecycle_test.go` |
| 284 | `TenantLifecycleTest` | `deniedCreateIsRejectedAndAuditedWithAttemptedTenant` | `TestTenantLifecycleDeniedCreateIsRejectedAndAuditedWithAttemptedTenant` | `internal/application/tenant_lifecycle_test.go` |
| 285 | `TenantLifecycleTest` | `blankActorIsIllegalArgumentBeforeAuthorizationAndWritesNoAudit` | `TestTenantLifecycleBlankActorIsIllegalArgumentBeforeAuthorizationAndWritesNoAudit` | `internal/application/tenant_lifecycle_test.go` |
| 286 | `TenantLifecycleTest` | `deleteActiveDirectlyAndExportWithoutOffboardingAreIllegalState` | `TestTenantLifecycleDeleteActiveDirectlyAndExportWithoutOffboardingAreIllegalState` | `internal/application/tenant_lifecycle_test.go` |
| 287 | `TenantLifecycleTest` | `blankFieldsAreIllegalArgument` | `TestTenantLifecycleBlankFieldsAreIllegalArgument` | `internal/application/tenant_lifecycle_test.go` |
| 288 | `TenantLifecycleTest` | `unknownTenantAndApplianceIdsAreIllegalArgument` | `TestTenantLifecycleUnknownTenantAndApplianceIDsAreIllegalArgument` | `internal/application/tenant_lifecycle_test.go` |
| 289 | `TenantLifecycleTest` | `tenantsBindingsAndAuditTrailAreUnmodifiableCopies` | `TestTenantLifecycleTenantsBindingsAndAuditTrailAreDefensiveCopies` | `internal/application/tenant_lifecycle_test.go` |
| 290 | `TenantLifecycleTest` | `constructorRejectsNullIdentityPortAndNullTenantStore` | `TestTenantLifecycleConstructorRejectsNullIdentityPortAndNullTenantStore` | `internal/application/tenant_lifecycle_test.go` |
| 291 | `TenantScopingTest` | `sameVendorEventUnderDifferentTenantsIsStoredPerTenant` | `TestSameVendorEventUnderDifferentTenantsIsStoredPerTenant` | `internal/infrastructure/stubs/in_memory_event_repository_test.go` |
| 292 | `TenantScopingTest` | `findByTenantIsIsolatedAndReturnsACopy` | `TestFindByTenantIsIsolatedAndReturnsACopy` | `internal/infrastructure/stubs/in_memory_event_repository_test.go` |
| 293 | `TenantScopingTest` | `blankOrNullTenantSaveIsRejected` | `TestBlankOrNullTenantSaveIsRejected` | `internal/infrastructure/stubs/in_memory_event_repository_test.go` |
| 294 | `TenantScopingTest` | `identicalFlowAndTupleAcrossTenantsIsNotMergedButSameTenantIsMerged` | `TestTenantScopingIdenticalFlowAndTupleAcrossTenantsIsNotMergedButSameTenantIsMerged` | `internal/application/tenant_scoping_test.go` |
| 295 | `TenantScopingTest` | `nullTenantEventNeverMerges` | `TestTenantScopingUnscopedTenantEventNeverMerges` | `internal/application/tenant_scoping_test.go` |
| 296 | `TenantScopingTest` | `vendorEventWithNullOrBlankTenantIsQuarantined` | `TestTenantScopingVendorEventWithBlankTenantIsQuarantined` | `internal/application/tenant_scoping_test.go` |
| 297 | `TenantScopingTest` | `scopedPolicyGetRejectsTenantMismatchIndistinguishablyFromUnknownId` | `TestTenantScopingScopedPolicyGetRejectsTenantMismatchIndistinguishablyFromUnknownID` | `internal/application/tenant_scoping_test.go` |
| 298 | `TenantScopingTest` | `scopedDeployedPolicyIsOnlyVisibleToItsTenant` | `TestTenantScopingScopedDeployedPolicyIsOnlyVisibleToItsTenant` | `internal/application/tenant_scoping_test.go` |
| 299 | `TenantScopingTest` | `scopedEnrolmentGetRejectsTenantMismatchAndEndpointsFilterByTenant` | `TestTenantScopingScopedEnrolmentGetRejectsTenantMismatchAndEndpointsFilterByTenant` | `internal/application/tenant_scoping_test.go` |
| 300 | `TenantScopingTest` | `privateIndicatorIsInvisibleToOtherTenantAndGlobalIsVisibleToBoth` | `TestTenantScopingPrivateIndicatorIsInvisibleToOtherTenantAndGlobalIsVisibleToBoth` | `internal/application/tenant_scoping_test.go` |
| 301 | `TenantScopingTest` | `exactTenantIndicatorWinsOverGlobal` | `TestTenantScopingExactTenantIndicatorWinsOverGlobal` | `internal/application/tenant_scoping_test.go` |
| 302 | `TenantScopingTest` | `refreshRejectsBlankTenantAndLookupRejectsBlankTenantParam` | `TestTenantScopingRefreshRejectsBlankTenantAndLookupRejectsBlankTenantParam` | `internal/application/tenant_scoping_test.go` |
| 303 | `ThreatIntelTest` | `freshWithinTtl` | `TestThreatIntelFreshWithinTTL` | `internal/application/threat_intel_test.go` |
| 304 | `ThreatIntelTest` | `staleAfterTtlBeforeValidUntil` | `TestThreatIntelStaleAfterTTLBeforeValidUntil` | `internal/application/threat_intel_test.go` |
| 305 | `ThreatIntelTest` | `expiredAfterValidUntil` | `TestThreatIntelExpiredAfterValidUntil` | `internal/application/threat_intel_test.go` |
| 306 | `ThreatIntelTest` | `revokedWinsOverFreshDates` | `TestThreatIntelRevokedWinsOverFreshDates` | `internal/application/threat_intel_test.go` |
| 307 | `ThreatIntelTest` | `refreshDedupeByTenantSourceFeedAndRecordIdLatestFetchedAtWins` | `TestThreatIntelRefreshDedupeByTenantSourceFeedAndRecordIDLatestFetchedAtWins` | `internal/application/threat_intel_test.go` |
| 308 | `ThreatIntelTest` | `lookupMissIsEmpty` | `TestThreatIntelLookupMissIsEmpty` | `internal/application/threat_intel_test.go` |
| 309 | `WorkflowFailureResumeTest` | `failureAtBootInertResumesToBootInertAndContinues` | `TestWorkflowFailureResumeFailureAtBootInertResumesToBootInertAndContinues` | `internal/application/workflow_failure_resume_test.go` |
| 310 | `WorkflowFailureResumeTest` | `failureAtPolicyVerifiedResumesToSameStage` | `TestWorkflowFailureResumeFailureAtPolicyVerifiedResumesToSameStage` | `internal/application/workflow_failure_resume_test.go` |
| 311 | `WorkflowFailureResumeTest` | `happyPathWithInjectedFailureAndResumeEndsGoLiveInspecting` | `TestWorkflowFailureResumeHappyPathWithInjectedFailureAndResumeEndsGoLiveInspecting` | `internal/application/workflow_failure_resume_test.go` |
| 312 | `WorkflowFailureResumeTest` | `resumeWhenNeverFailedIsRejected` | `TestWorkflowFailureResumeResumeWhenNeverFailedIsRejected` | `internal/application/workflow_failure_resume_test.go` |
| 313 | `WorkflowFailureResumeTest` | `doubleResumeIsRejected` | `TestWorkflowFailureResumeDoubleResumeIsRejected` | `internal/application/workflow_failure_resume_test.go` |
| 314 | `WorkflowFailureResumeTest` | `failFromFailedIsRejectedAndKeepsFirstFailure` | `TestWorkflowFailureResumeFailFromFailedIsRejectedAndKeepsFirstFailure` | `internal/application/workflow_failure_resume_test.go` |
| 315 | `WorkflowFailureResumeTest` | `failFromRejectedIsRejected` | `TestWorkflowFailureResumeFailFromRejectedIsRejected` | `internal/application/workflow_failure_resume_test.go` |
| 316 | `WorkflowFailureResumeTest` | `abortMidFlowGoesToNotGoLiveAndIsIdempotent` | `TestWorkflowFailureResumeAbortMidFlowGoesToNotGoLiveAndIsIdempotent` | `internal/application/workflow_failure_resume_test.go` |
| 317 | `WorkflowFailureResumeTest` | `abortFromFailedIsRejectedUntilResumed` | `TestWorkflowFailureResumeAbortFromFailedIsRejectedUntilResumed` | `internal/application/workflow_failure_resume_test.go` |
| 318 | `WorkflowFailureResumeTest` | `failFromNotGoLiveIsAllowedAndResumesToNotGoLive` | `TestWorkflowFailureResumeFailFromNotGoLiveIsAllowedAndResumesToNotGoLive` | `internal/application/workflow_failure_resume_test.go` |
| 319 | `WorkflowFailureResumeTest` | `snapshotAndRestorePreservesStateAndTransitionRules` | `TestWorkflowFailureResumeSnapshotAndRestorePreservesStateAndTransitionRules` | `internal/application/workflow_failure_resume_test.go` |
| 320 | `WorkflowFailureResumeTest` | `restoredFailedSnapshotHasNoFailureRecordToResume` | `TestWorkflowFailureResumeRestoredFailedSnapshotHasNoFailureRecordToResume` | `internal/application/workflow_failure_resume_test.go` |
| 321 | `WorkflowFailureResumeTest` | `restoreFromSnapshotRejectsNull` | `TestWorkflowFailureResumeRestoreFromSnapshotRejectsNull` | `internal/application/workflow_failure_resume_test.go` |
| 322 | `WorkflowFailureResumeTest` | `blankReasonsAreRejectedForFailAndAbort` | `TestWorkflowFailureResumeBlankReasonsAreRejectedForFailAndAbort` | `internal/application/workflow_failure_resume_test.go` |
| 323 | `WorkflowSimulatorTest` | `happyPathFollowsSOrderToGoLiveInspecting` | `TestWorkflowSimulatorHappyPathFollowsSOrderToGoLiveInspecting` | `internal/application/workflow_simulator_test.go` |
| 324 | `WorkflowSimulatorTest` | `illegalJumpIsRejectedAndStateIsUnchanged` | `TestWorkflowSimulatorIllegalJumpIsRejectedAndStateIsUnchanged` | `internal/application/workflow_simulator_test.go` |
| 325 | `WorkflowSimulatorTest` | `degradedGoLiveIsNotInspecting` | `TestWorkflowSimulatorDegradedGoLiveIsNotInspecting` | `internal/application/workflow_simulator_test.go` |
