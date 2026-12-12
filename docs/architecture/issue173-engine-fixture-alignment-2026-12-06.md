# #173: engine regression and fixture alignment

Status: E01–E15 approved by the user on 2026-12-06; implementation in progress. Earlier OT approvals and A01–A09/H01–H02 remain
valid. This is one inventory for engine fixture adaptation, not permission to
weaken the contract or add recovery architecture.

## Approved inventory implementation checkpoint

- E01–E11 applied: complete Windows regressions passed, prepare 1167 pass /
  24 skip, queue 398 pass, managedstore 125 pass. Inputs were unchanged.
- E12 applied and passed, including blocked-root and partial-close/retry checks.
  The subsequent complete prepare run passed 1170 events with 24 skips.
- E13 imported using the current initializer, actual managed identity, captured
  source bundle/admitted guard lease and independent psql history. Revision,
  corruption and read-fault checks passed. The `unfinished_psql` setup still
  fails: retiring the fixture LB job with its retained source lease is refused
  as `unresolved attempt or retained clone`. The assertion/guard is retained;
  no direct lease deletion, invented absence or lifecycle backfill was added.
  The complete managedstore command has 185 pass / 2 failed events, including
  the parent. Its profile is diagnostic, not passing acceptance.
  Subsequently completed E13 within its approved setup scope: construct a
  separate current-owner psql-only seed for that positive control, with explicit
  checks for one queued psql job, zero LB jobs and zero source leases. LB matrices
  retain their actual admitted guard and lease. The complete package then passed
  187 events, zero failures/skips, 181/189 statements (95.77%). The terminal-old
  control was then made genuinely unversioned on the current seed; its focused
  two-reopen command also passed. No source lease was deleted or falsely retired.
  Evidence: `coverage/issue173-managedstore-e13-independent-control-v1-20261206.*`
  and `coverage/issue173-e13-terminal-history-v1-20261206.jsonl`.
- E14 applied with the existing component reader `LoadContainerJobView` for
  purpose, which the base `GetJob` intentionally omits. All ten SQL cuts and
  both physical reopens pass; exact tuple, rollback, COMMIT reply loss and
  zero execution/task/attempt assertions are retained. The earlier full queue
  run before this reader adapter has 398 pass / 11 failed events and is retained
  as diagnostic evidence, not relabelled as a passing command.
- Compatible E15 normal/reference fixtures compile under the explicit native
  tag. The original K2/K3/K4 continuation fixture remains unported: current
  `PrepareService.Recover` deliberately pauses admitted container jobs for
  #170. No replacement dispatcher or refusal-as-success test was introduced.
  Pinned reference/projected comparisons passed 111 events with zero skips on
  their recorded source set. Clean-environment normal native reaches successful
  migration/journal/cache checks but fails the old historical-container absence
  assertion for a DB transferred to the published instance. The bounded
  [E16 amendment](issue173-native-handoff-observer-alignment-2026-12-06.md) awaits
  approval; neither the assertion nor production handoff behavior was changed.

Evidence: `coverage/issue173-engine-regressions-issue173-engine-regressions-windows-v3-20261206.*`,
`coverage/issue173-engine-regressions-windows-v4-20261206.*`,
`coverage/issue173-e14-reader-v1-20261206.jsonl`,
`coverage/issue173-e15-compile-v1-20261206.jsonl`. Import receipts retain the
original test hashes. Neither #173 nor #174 is complete.

The complete Windows regression command observed prepare: 1143 pass / 24 skip /
16 failed events; queue: 57 pass / 284 failed events; managedstore: 125 pass.
Parent events are included. All Go hashes match before/after. The failed profiles
are diagnostic. Of the prepare failures, three leaf changes are already allowed
by OT07/OT15 and are being applied separately. The other named contradictions
are below. Queue failures stop at the old snapshot shared by
`mainPathSessionJournal`, rather than proving their later journal boundaries.

The newly imported identity, saved roots, captured selection, projection faults,
admission reply loss and rollback diagnostics reached their checks successfully.
They use only the two approved constructor replacements and existing image/
real-SQLite fault helpers. Standalone admission still fails at schema setup.

## Exact remaining old-test changes

| ID | Test | Allowed adjustment; retained checks |
| --- | --- | --- |
| E01 | `TestPrepareLiquibaseArgsRewritesChangelogPath` | Assert one read-only parent/source view and exact relative changelog resource, replacing file-only/pathN expectations. |
| E02 | `TestPrepareLiquibaseArgsRewritesDefaultsFile` | Use valid ordinary properties for the positive case and exact projected defaults filename. Keep `classpath=.` as explicit protected-property refusal. |
| E03 | `TestPrepareLiquibaseArgsRewritesSearchPath` | Verify exact ordered selected roots and their coherent projection separately from the logical cwd. Preserve read-only mounts and both roots; require no added search fallback. Do not prescribe broad host mounting of cwd. |
| E04 | `TestPrepareLiquibaseArgsResolvesRelativeSearchPath` | Check exact bound root and projected search argument plus independent cwd; replace the assumption that the only physical view must be the nested root. |
| E05 | `TestPrepareLiquibaseArgsWindowsModeCollectsSearchPathValueErrors` | Existing empty operand inherits with no override; genuinely absent operand still refuses. Retain Windows mode. |
| E06 | `TestPrepareLiquibaseArgsReusesMountForSamePath` | Use distinct valid changelog/defaults files in the same directory, rather than parsing XML as properties. Check one shared read-only parent view and exact resource/defaults coordinates; retain deduplication. |
| E07 | `TestNormalizeHostPathBranches` | Change only URI validation from passthrough to typed `unsupported_resource` refusal. Keep empty, cwd, canonical local path and missing-file controls. URI-only introspection helpers remain unchanged. |
| E08 | `TestNormalizeLiquibaseHostPathValueSearchPath` | Trailing genuinely empty item is removed: check exact single remaining root. Preserve the two-root control and independent missing-operand tests. |
| E09 | `TestRewriteSinglePathAddsMountAndReuses` | Check the read-only parent directory and filename beneath its allocated mount; repeat must return exactly the same coordinate without another mount. |

## Setup adaptation for already approved SP families

| ID | Named fixture/family | Allowed setup adaptation |
| --- | --- | --- |
| E10 | `TestLiquibaseSearchPathAdmissionSnapshot` | Use the existing complete `managedExecutionFixture` with a real managed base selection. Retain the owned install/verify transaction with `InstallLiquibaseMainPathSchema`. Bind the request/job to that actual image/lineage/identity; preserve every JSON, moved-source, corruption and unchanged-row assertion. The previous constructor-only substitution is insufficient because queue-only setup is not a complete managed store. |
| E11 | `queue_test.mainPathSessionJournal` | Replace only its current positive literal request with revision-1 inheritance metadata, exact `master.xml` resource and `/sqlrs/view/project` coordinates. Keep existing generated identity, real schema/admission/session/readiness operations, execution tuple, faults and downstream assertions. Do not change negative/historical records. |
| E12 | `TestLiquibaseSearchPathProtectedSettings` | Replace removed `liquibaseContainerRequestAtRoot` with current `liquibaseContainerRequestWithConfig`, supplying `effectiveconfig.CreateProtected` at the exact test-owned root through the existing factory callback. Obtain runtime identity through real `access.Assign`/`Attach` using the fixture's managed binding, not fabricated positive owner fields. Preserve blocked-root, protected aliases/context, one defaults/search option, read-only mounts and partial Close/retry checks. This is a configuration test, not native execution proof. |
| E13 | `TestLiquibaseSearchPathStartupRevision`, `...StartupBindingCorruption`, `...StartupReadFailures` | Replace unavailable prototype-migration seed helpers with a fresh current store initialized through its public owner, actual managed identity, admitted guard job/source lease and independent psql history. Reuse unchanged catalog/data observers and real driver read/write observers where compatible. Preserve all revision/corruption/read cuts, two physical reopens, zero writes/inventory on refusal and exact data/catalog/ownership checks. Do not import prototype migrations or fill historical metadata. |
| E14 | `TestLiquibaseSearchPathAdmissionTransaction` | Replace legacy migration helpers with a current complete test-owned store. If needed, put the boundary test in external `queue_test` to call the real coordinated initializer without an import cycle; pass its owned DB explicitly to observers instead of accessing private `q.db`. Retain all ten semantic SQL cuts, stable IDs, exact request/binding/lease tuple, commit-reply readback, rollback convergence and zero invented executions/tasks/attempts. |
| E15 | `TestLiquibaseSearchPathEngineNative`, `...NativeComparison`, `...RecoveryNative` fixture adapters | Reuse current `newMainPathNativeFixture` for the genuine normal service instead of missing prototype Docker fixtures; retain separate independent reference execution. Adapt test helper names/fields only, preserving pinned PostgreSQL/Liquibase/JDBC, actual journal/checksum/data comparisons, cache/reuse observations, source removal, owned container cleanup and all selected fault cuts. Missing #170 continuation authority remains an explicit unmet prerequisite; never substitute early refusal for native success or implement a hidden dispatcher. Prior OT16 stays limited to its named comparison cases. |

E10–E15 authorize fixture plumbing, not expected-outcome changes. If a positive
control cannot be constructed through real current owners, record the missing
prerequisite; do not manufacture absence, source ownership, credentials, lifecycle
facts or successful native rows. No new product seam, schema migration, recovery
permission or general positive-metadata backfill is proposed.

## Review and next work

Review found no known P0–P2 in this bounded plan: unsafe inputs retain explicit
negative controls, normal positives use actual owners, observer independence is
preserved, and unsupported lifecycle prerequisites stay visible. The exact
expected outcomes and fault inventory remain approved SP requirements. No tests
have been skipped to obtain a passing total. AGENTS.md §§2/4 require approval of
these additional ready-test modifications before applying them.

Evidence: `coverage/issue173-engine-regressions-windows-v2-20261206.*`, including
per-package raw JSONL, profiles and commands; source inventory is stored beside
the campaign. Passing Windows CLI evidence is separately
`coverage/issue173-cli-windows-v3-20261206.*`: 3080 pass / 21 skip, 12287/12870
statements (95.47%) overall. Affected package gaps remain (alias 94.67%, app
94.24%, discover 94.95%, inputset/liquibase 92.66%); this plan does not declare
coverage complete or authorize an unrelated coverage programme.


## Subsequent approval: exact capture and E16

On 2026-12-06 the user accepted both the exact-source-capture boundary and E16
("оба предложения приняты"). The pending-approval statements above describe
the preceding checkpoint. Both decisions are now recorded in the corresponding
2026-12-06 ADRs. E16 is being applied and requalified against actual Docker;
PublishView and the private source collector are authorized. This approval does
not include the separate delivery-split proposal or #170 continuation.
