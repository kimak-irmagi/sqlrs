# #174: panic boundary implementation and qualification

Status: implementation checkpoint, 2026-11-24, Asia/Bangkok. The approved
[BP01–BP20 plan](issue174-sqlite-driver-panic-tests-2026-11-20.md) is implemented;
matching-source platform checks have completed. This is not overall #174
acceptance. The minimum remains 95% for the complete required campaigns.

## Implemented contract

`internal/sqliteconn` contains the connector adapter, per-physical fault record,
exclusive fault lease and guarded connection/transaction/statement/rows/result
objects. The shared factory, standalone store factory and private expected-schema
factory use this boundary. An already supplied unprotected pool stays caller-owned.

Queue finalization acquires the independent lease before configuration/work,
preserves it through error redaction, refuses settlement on interrupted ownership,
finishes cleanup and retires the borrower before delayed rethrow. Healthy release
detaches the drained lease before pool publication. Successful commit and unknown
commit responses retain their distinct outcomes.

Native metadata is captured inside error-returning boundaries; per-row metadata
is refreshed after Next. Returned panic values cannot authorize ErrBadConn retry
or ErrSkip fallback. Ordinary returned retry signals keep their SQL contracts.
Generic legacy Prepare/Begin fallback also performs post-acquisition cancellation
cleanup before returning the context error.

## Requirement-to-test inventory

Paths below are relative to `backend/local-engine-go/internal`.

| Families | Test files |
| --- | --- |
| BP01–BP03, BP09, BP16 | `sqliteconn/issue174_panic_ownership_test.go`, `issue174_optional_compatibility_test.go`, `issue174_panic_metadata_test.go` |
| BP02–BP06, BP08, BP18 | `sqliteconn/issue174_panic_requirements_test.go`, `issue174_boundary_completeness_test.go`, `issue174_reached_cancellation_test.go` |
| BP07–BP09 | `sqliteconn/issue174_panic_metadata_test.go` |
| BP10–BP11, BP17–BP18 | `sqliteconn/issue174_boundary_completeness_test.go`, `issue174_panic_ownership_test.go`, `issue174_secondary_retry_test.go` |
| BP12–BP15, BP17 | `prepare/queue/issue174_panic_boundary_internal_test.go` |
| BP19 | `store/sqlite/issue174_protected_factories_test.go`, `sqliteconn/issue174_optional_compatibility_test.go` |
| BP20 | Existing `prepare/queue/issue174_finalization_panic_test.go`; only import/connector wiring changed |

The shared fixture forwards real pinned SQLite. Synthetic children are limited
to optional interfaces and partial-handle contracts absent from that driver.
When deliberately interrupted Close cannot confirm native cleanup, assertions
check quarantine and one attempt, not native resource absence. Fixture-only
cleanup happens after product assertions.

## Retained evidence and completed checkpoints

All paths below are repository-relative, local evidence. Historical profiles and
archives remain unchanged. Percentages are from separate complete commands;
no OS, native, failed or focused profiles are merged for acceptance.

- Final source snapshot: `coverage/bp-2026-11-24-ctx-complete-build-sources.json`
  and its `-build-inputs/` directory: 726 Go/module files and 45 supporting files.
  `coverage/bp-ctx-complete-workspace-graph/manifest.json` supplements this with
  exact workspace/CLI dependency bytes, independently verified unchanged from
  the base commit. This evidence addition changed no build input.
- T04 preservation proof: `coverage/bp20-fixture-preservation.json`; exact
  comparison with the earlier frozen fixture permits only its authorized import
  and connector wiring. All original scenarios/assertions are unchanged.
- Observed toolchain binaries/archive, JDBC jar and Docker image digests:
  `coverage/bp-ctx-complete-prerequisites.json`. Native logs remain the separate
  execution evidence; an available image alone is not a successful workflow.
- Focused complete Windows sqliteconn: 205 passing cases, zero failures/skips;
  505/519 statements, **97.3025%**. Prefix:
  `backend/local-engine-go/coverage/issue174-bp-ctx-complete-windows`.
- Earlier complete Windows engine checkpoint: 6675 pass, zero failures, 57 skips;
  15982/17557 statements, **91.0292%**. Earlier complete Linux engine checkpoint:
  6707 pass, zero failures, 53 skips; 16137/17708 statements, **91.1283%**.
  Both use `-coverpkg ./...`, the `boundary-complete` source snapshot and log
  prefixes `issue174-bp-2026-11-24-{windows,linux}-engine-boundary-complete` under
  the engine's `coverage/`. They precede the final legacy cancellation correction
  and do not qualify the newer source snapshot.
- Meaningful red/green regressions are retained for secondary retry leakage,
  stale lease handover, nil child results and reached legacy cancellation under
  `issue174-bp-{secondary-retry,lease-handover,boundary-completeness,reached-cancellation}-*`.
  API construction also has compile-red evidence; that is not represented as a
  runtime failing test. The original unprotected T04 deadlock evidence is intact.

Current `ctx-complete` qualification:

| Command | Status | Cases / coverage |
| --- | --- | --- |
| Windows complete engine | Passed | 6679 pass, zero failures, 57 skips; 15993/17567 statements, 91.0400% |
| Linux complete engine | Passed | 6711 pass, zero failures, 53 skips; 16147/17718 statements, 91.1333% |
| Linux race | Passed | 118 pass, zero failures/skips |
| Linux native Liquibase | Passed | Five required workflows, zero failures/skips |
| Windows managed-native PostgreSQL | Passed | One required workflow, zero failures/skips |

The serial qualification plan is `coverage/bp-ctx-complete-serial-plan.json`:
complete Windows engine, complete Linux engine, Linux race, five Linux native
Liquibase workflows, and Windows managed-native PostgreSQL. Source hashes are
checked before and after each command. Runs are serial because the earlier
parallel campaign exhausted host memory. Failed/time-limited attempts are kept
as failures; they are not successful skips or cleanup evidence.

The completed checkpoint is frozen in
`coverage/issue174-bp-evidence-2026-11-24-ctx-complete.zip`, with a sibling
`.sha256` file and an internal per-file manifest. It retains this exact source
and command set; subsequent programme changes require their own qualification.

## Remaining acceptance boundaries

The whole-engine checkpoints remain below 95%; this boundary's focused 97.3%
does not close the accepted coverage programme. At the current Windows denominator,
the minimum requires 696 additional covered statements; future source changes
require a new measurement. The highest residual file is
`completion_session_disposal_journal.go`, with 293 uncovered lines / 143
statements at the Linux checkpoint. The separate
[consumer-fixture proposal](issue174-consumer-fixture-proposal-2026-11-24.md)
requires its own explicit decision before RF01–RF03 construction.

The search-path contradiction remains dependent on #173; its positive and
negative tests are retained. Native NW05/NW06 observations remain open until
explicitly demonstrated; a passing existing native workflow alone does not
close them. Fatal runtime errors, Goexit and non-returning native calls remain
outside panic recovery's guarantee. No roadmap completion or final PR-readiness
claim is made at this checkpoint.

For reviewability, propose delivering the panic boundary, factory/finalization
integration, BP tests and corresponding design/evidence as one separate PR slice
within the accepted programme. Keep the remaining worker/FileOps/coverage-CI
changes in their already proposed slices. Extracting a slice still requires its
own matching-source verification; these whole-branch runs do not certify an
unbuilt extraction. No commit, push or PR creation has been performed.
