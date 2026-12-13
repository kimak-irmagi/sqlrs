> Restored from the local working directory for #174 on 2026-11-14. Approvals and measurements below are historical, not current-main qualification. References to absent documents/source files are retained as textual historical references; the original is preserved in the evidence archive. Current status: [#174 plan](issue174-quality-program-2026-11-14.md).

# Coverage remediation for issue #89, 2026-10-19

Status: approved by @evilguest on 2026-10-19 ("ок, выполняй"); execution in
progress. Approval recorded at 18:50:34 UTC / 21:50:34 Europe/Moscow; the approval
message itself exposes no precise timestamp. This is one complete rebased work
programme, not permission to remove code. No product code or tests were changed
while preparing the proposal.

The approved complete programme (historical reference: `liquibase-reusable-container-tests.md#complete-coverage-remediation-plan-2026-10-17`)
and local cleanup/cancellation list (historical reference: `liquibase-local-projection-cleanup-tests.md`)
remain the requirement sources. Their older inventories are historical
snapshots, not current denominators. This proposal allocates the entire current
residual in both packages, including shared psql code and subsequent finalization
work. It adds no CLI/API/schema/recovery-policy decision.

## Baseline and exact inventory

The [machine-readable inventory](liquibase-coverage-remediation-2026-10-19.json)
records all 159 instrumented source files, their current SHA-256, the 11 input
profile hashes, and every one of the **2057 zero-hit blocks** in **141 files**.
Each block includes line/column bounds, statement count, containing function and
responsible test family. Nothing is allocated only to an unspecified "tail".

| Entire Linux package | Covered / total statements | Coverage | Remaining | More hits needed for 95%, unchanged denominator |
| --- | --- | --- | --- | --- |
| prepare | 6033 / 7797 | 77.38% | 1764 | 1375 |
| prepare/queue | 3868 / 4534 | 85.31% | 666 | 440 |
| Both (inventory only, not a pooled acceptance gate) | 9901 / 12331 | — | **2430** | **1815** |

Inputs: five successful default prepare parts (1a/1b/2/3/4), four successful
default queue parts (1/2/3/4), current native cancelled-preview inventory, and the
prepare-coordinator selection instrumented for queue. The inventory assigns
each profile to its package. Failed/timeout profiles, superseded prepare part 1
and Windows profiles are excluded. The 771/226 default parent-name selections
cover their default subcases, but do not imply that opt-in Docker tests ran.

Union keys are filename plus exact start/end positions; statement counts must
match; any positive count covers that block once. Current source hashes are
captured for the plan, not retrospectively invented per-run build manifests.
Matching positions alone are not build provenance. These are a diagnostic
baseline, not a new release-acceptance claim; subsequent accepted runs must
record build-time production hashes, Go/dependency versions, exact test names,
exit status, skips, platform and profile hash.

For ordering, "range lines" means distinct source lines intersected by zero-hit
Go coverage spans (excluding an end at column 1). This is an inspectable
per-line ranking, **not executable-line coverage**: braces, control headers,
comments and multiline literals can occur inside a span. Two blocks sharing a
line retain their columns in the inventory. Go's statement metric governs the
95% gate, not a misleading 5480-line denominator.

First 15 files by uncovered range lines:

| File | Range lines | Missing statements | Owner |
| --- | --- | --- | --- |
| [manager.go](../../backend/local-engine-go/internal/prepare/manager.go) | 333 | 163 | CP01 |
| liquibase_session_execution.go (historical reference: `../../backend/local-engine-go/internal/prepare/liquibase_session_execution.go`) | 276 | 168 | CP03 |
| [execution.go](../../backend/local-engine-go/internal/prepare/execution.go) | 209 | 96 | CP02 |
| common_attempt_execution.go (historical reference: `../../backend/local-engine-go/internal/prepare/common_attempt_execution.go`) | 190 | 118 | CP05 |
| [liquibase_projection_owner.go](../../backend/local-engine-go/internal/prepare/liquibase_projection_owner.go) | 157 | 52 | CP13 |
| planning_replay_execute.go (historical reference: `../../backend/local-engine-go/internal/prepare/planning_replay_execute.go`) | 142 | 87 | CP04 |
| common_never_started.go (historical reference: `../../backend/local-engine-go/internal/prepare/common_never_started.go`) | 118 | 60 | CP05 |
| liquibase_session_restore.go (historical reference: `../../backend/local-engine-go/internal/prepare/liquibase_session_restore.go`) | 112 | 83 | CP03 |
| common_attempt_recovery.go (historical reference: `../../backend/local-engine-go/internal/prepare/common_attempt_recovery.go`) | 105 | 48 | CP05 |
| [liquibase.go](../../backend/local-engine-go/internal/prepare/liquibase.go) | 96 | 35 | CP06 |
| queue/liquibase_session_schema.go (historical reference: `../../backend/local-engine-go/internal/prepare/queue/liquibase_session_schema.go`) | 95 | 33 | CP07 |
| `liquibase_attempt_execution.go` (historical; removed by D04 LB launch cleanup) | 94 | 44 | CP04 |
| queue/common_attempt_v2.go (historical reference: `../../backend/local-engine-go/internal/prepare/queue/common_attempt_v2.go`) | 94 | 33 | CP07 |
| liquibase_finalization_cancel.go (historical reference: `../../backend/local-engine-go/internal/prepare/liquibase_finalization_cancel.go`) | 91 | 47 | CP13 |
| [managed_execution.go](../../backend/local-engine-go/internal/prepare/managed_execution.go) | 89 | 47 | CP02 |

The largest queue files start with session schema (95 lines/33 statements),
common v2 schema (94/33), finalization commit (71/24), common pause (68/27)
and instance publication (62/28). After every material measurement, re-rank
actual remaining files; work-package order is not a substitute for this rule.

## What the uncovered code does

1. **Existing behavior, missing current measurement.** New-session
   materialization, native replay, DB reconnection and cache restoration have
   positive paths absent from the default run. For example, session creation
   at lines 94–107 and materialization at 174–248 are mostly unhit, and planning
   replay is 0/87. Inspect existing opted-in tests and run exact current-source
   selections before writing equivalent controls. Zero percent does not prove
   dead code. Existing publication/pin/authority tests already added 98 queue
   statement hits through cross-package instrumentation; those are not missing
   tests to recreate.
2. **Missing failure/concurrency evidence.** Manager recovery/cancellation/
   deletion, session launch/checkpoint/restart, restore, common psql execution,
   projection filesystem operations and finalization transactions still contain
   unhit rejection/reconciliation paths. They need requirement-level checks of
   durable ownership and effects, not merely an expected error string.
3. **Candidates requiring reachability proof.** Old per-step Liquibase routes,
   private constant-schema construction, concrete serialization/result APIs
   and OS-specific paths need an audit before proposing tests or removals.
   No such branch is declared dead by this report.

No new product requirement has been established by an uncovered return alone.
For any residual block not explained by the references below, record its
caller/input invariant and proposed requirement first. Obtain normal design
and test-list approval before adding a new obligation. Do not invent a fake
driver behavior to make an impossible operation fail.

## CP00: recover measurements before duplicating tests

- Build current Linux and Windows test binaries with unchanged standard Go
  caches. Record production-source/dependency hashes at build time; reject
  drift before union. Use explicit, disjoint, enumerated parts when aggregate
  deadlines are insufficient, with every expected parent accounted for.
- Run existing ordinary suites and exact native selections covering reusable
  session normal execution, launch/reconnection, checkpoint recovery, late cache
  restore/supersession, one replay, planning replay and common psql recovery.
  Inspect required opt-in flags and observed subcase names; a public-fixture
  override can replace the session suite's ordinary cases and is not equivalent
  evidence. Keep the successful UP25 Windows/WSL results as historical functional
  evidence; rerun when their production dependencies change.
- Instrument coordinator tests for the queue as well as prepare; use callers in
  managedstore/httpapi only where they actually exercise the owned source.
  Deduplicate queue blocks, not percentages. Never merge platforms.
- Rebase the 2057-block inventory against those successful measurements. Mark an
  already passing equivalent variant by exact selector and oracle. Build only
  the remaining cases below; there is no estimated percentage credit for a
  planned Docker run.
- Measure touched packages outside this inventory separately (including
  managedstore, runtime, httpapi and affected CLI packages). Historical results
  such as 81.8% managedstore or 94.4% httpapi are not current closure evidence.
  Report their own gaps; do not silently enlarge this two-package test list.

## Complete work allocation

CP01–12 retain the prior approved requirement families. CP13 allocates the
subsequently approved LC/UP requirements. Counts below are **current missing
statements**, not numbers of tests. Every file/block has one coverage owner,
although a test may exercise several owners.

| Owner | Responsibility / requirement basis | Files | Missing statements |
| --- | --- | --- | --- |
| CP01 | Manager/lifecycle/public projections; planning A01–A05/P05, common S/C, LC13/17/18 | 5 | 177 |
| CP02 | State/managed execution, psql inputs/runtime/instances; common A/Q/I, managed identity | 11 | 199 |
| CP03 | Reusable session execution/reconnect/restore/replay/retirement; N01–06/R01–07/C01–04 | 10 | 458 |
| CP04 | Planning launch/capture/non-start/replay/historical cleanup; planning C/R/P | 17 | 343 |
| CP05 | Common binding/execution/recovery/credentials; common P/A/Q/C/I | 10 | 318 |
| CP06 | Pinned Liquibase settings/inputs/fingerprints; container I/S/F | 7 | 91 |
| CP07 | Common/planning/session schema and supported migrations; M requirements | 12 | 162 |
| CP08 | Common attempt evidence/decisions/retention transactions; common D/A/P/C | 18 | 137 |
| CP09 | Planning admission/results/decisions/projections/retirement; planning A/P/R | 16 | 126 |
| CP10 | Session launch/invocation/restore/replay/pins transactions; S/N/R/C | 14 | 92 |
| CP11 | Queue metadata/events/bindings/terminal history; F/A/M | 4 | 42 |
| CP12 | Capacity/eviction/locks/OS probes; capacity contract, common C04/session S04 | 3 | 21 |
| CP13 | Owned projections, outcome publication/finalization, cancelled preview; LC01–20/UP01–26 | 14 | 264 |
| Total | No uncovered block omitted | **141** | **2430** |

Requirement references: common recovery (historical reference: `transformation-attempt-recovery-tests.md`),
planning (historical reference: `liquibase-planning-recovery-tests.md`),
container binding (historical reference: `liquibase-container-tests.md`),
session (historical reference: `liquibase-reusable-container-tests.md`),
local cleanup (historical reference: `liquibase-local-projection-cleanup-tests.md`),
[managed identity](managed-database-identity-internals.md),
[capacity](state-cache-capacity-control.md).

### Finite scenario classes for retained code

Extend existing approved CP family tests or use an equivalent existing selector.
Each applicable semantic operation listed in the inventory is named once as a
subcase: valid control, one-invalid-fact rejection, or a real failure boundary.
Do not multiply unrelated faults into an arbitrary Cartesian product.
"After effect" applies only where that effect is real; already-completed
idempotent reads do not acquire imaginary write cuts.

| Owner / test families | Required remaining scenario classes and observations |
| --- | --- |
| CP01-D/L/P | Recovery dispatch for selected finalization/accepted cancellation, sync and async; unavailable required snapshot/capability/pause write; cancellation before/after saved planning and selected outcome; force-delete waits for the actual worker then rereads durable status; cleanup/job-directory and terminal-status failures; plan/signature/cache drift. Verify no new worker/suffix on unknown authority, retained owner/leases and no repeat of published SQL. Manager lines 263–307, 746–836, 875–957, 1087–1347 are the principal anchors, not the only allocated blocks. |
| CP03-L/S/C/R/T | Real coordinator paths for new/reconnected session, saved DB identity attachment, helper/settings/directory failures; cached prefix/all-cache/late hit with and without suffix; saved failed child versus incomplete capture; stop/checkpoint/publication/restart failures and response loss; running/stopped/ambiguous restore, changed immutable marker/seal/copied bytes/native ID; interrupted copy and cache supersession; exact replay cap and cancellation during setup/child/between steps. Check one normal DB/runner, correct ordered application rows/checkpoints, source/cursor pins, no successful SQL repeat and only one authorized replacement after a fault. Cover session restore's production orchestration, not only its queue methods. |
| CP02-I/E/R | psql capture/source drift and binding, provenance/cache/build-lock rejection; no-space and actual filesystem failures before/after snapshot/publication; managed source/operation/runtime/secret identity, instance registration and cleanup failures. Check real retained SQLite operation/seal/files, redacted output and no instance from an unverified clone. Required common psql execution is retained regardless of the LB audit. |
| CP05-B/E/R/T | Exercise full tracked psql success and unknown/nonzero outcomes through executeCommonStateTask; exact bound-attempt reads, protected credentials, create/start/wait, stopped executor removal, DB quiescence, seal/snapshot/size/marker/publication/release; published continuation and unavailable recovery writes. Verify no unproved psql retry/probe or early credential removal. Historical cleanup remains required even when a neighbouring LB-only function becomes a deletion candidate. |
| CP04-L/S/R/T | Existing current-source native planning controls first; then actual coordinator boundaries for non-start, ambiguous create/start, exact clone adoption/activation, ordered stop proof, replay commit/reload, captured output/plan save and predecessor retirement. Check original/new physical references, same pinned source/helper, zero/one warning as appropriate, no third attempt, no name-only adoption and no synthetic plan on cancellation. A routing spy or a direct queue replay test does not exercise executeJournaledPlanningAttempt. |
| CP06-B/S/I | Missing/changed bundle, defaults/search-root precedence, path/URI/DBMS/platform validation, pinned image/JDBC/provider failures, canonical changeset output/checksum/step-chain edge cases. Existing bound recovery must not resolve again; reject before external effects where required, preserve saved bytes and privacy. OS path cases run on their actual platform. |
| CP07-C/M/F | Remaining supported installation/migration verification, trigger suspension/rebuild/restore, row/digest/FK/marker read and commit boundaries; missing/altered/current/partial catalog controls. Whole real SQLite rollback or complete committed schema after lost reply, two file reopens and no worker/GC on unknown schema. Terminal-only historical upgrade remains positive; unfinished legacy upgrade is not added. Private compiled-schema construction branches are audited separately before inventing impossible faults. |
| CP08-A/E/D/T | Exact attempt/binding/generation/evidence reads and ordered evidence-ID listing; pause reasons/proof links, retry-original/publication/replay/clone release. Inject each remaining reachable query/write/commit boundary, check whole transaction, original resources, one decision/event and no duplicate execution after two reopens. Absence of a probe is not a success proof. |
| CP09-A/S/P/T | Exact preview admission and saved stream/result validation, empty/nonempty plan, cache decision/public projection, suffix append, quiescence/artifact/clone retirement and explanation terminal result. Corrupt/foreign/missing reads yield no partial authority; committed replies preserve the immutable plan/point-in-time answer and never create executable predicted tasks. |
| CP10-A/S/C/T | Remaining runner/session/invocation identity guards, complete/failed child result, stopped DB, atomic task/cursor/checkpoint publication, restore/replay/supersession and boundary cancellation/retirement. Recheck exact stopped/absent objects outside SQL, then transaction authority. No overlapping writer, cursor jump, early pin release or new suffix after cancellation. |
| CP11-B/Q | Invalid/missing job/task/binding, required field read failures, event/result JSON and filters, admission/terminal deletion/retention failures. Public projection must reflect durable state; no partial result, secret or silent destructive success. Concrete RowsAffected error handling is an audit candidate; cardinality verification remains required. |
| CP12-C/L | Real usage-tree read/stat/remove failure, live/malformed/unowned persistent eviction locks, pinned/unresolved states, OS filesystem probe failure and cancellation. Use unprivileged filesystem checks where permissions matter. Preserve unrelated files/new output and never guess free space or steal a live descriptor lock; CC09 supersedes age-based deletion. |
| CP13-N | Extend projection owner/gate/locator tests for durable marker publication, interrupted pending marker, denied authority, substituted ancestor/copy/leaf, noncanonical ownership, failed read/write/sync/rename/remove and partial removal. No adoption/repair of unknown bytes, no cleanup-created namespace and no CAS/source/other-owner deletion; retain exact locators after an effect. |
| CP13-F | Extend combined instance-publication and finalization tests at begin/read/revalidation/instance insert/pin/commit/readback boundaries; existing versus conflicting intent, selected outcome, projections-removed confirmation, terminal rows/events/lease conversion and pin removal. Observe before/after transaction via independent connection; rejected commit differs from committed reply loss. One immutable outcome/event set/time/retention expiry; a published live DB is not temporary cleanup. |
| CP13-C / UP | Complete only still-unsatisfied UP variants: exact phase/authority/read/stop-signal protocol; C retained, R released, T terminal boundaries; image/state and admitted attempt 1/2 controls where assigned; historical physical cleanup; create/start and late-observation races; plan-save versus outcome-selection winners; concurrent cleanup; cleanup-only two-reopen recovery with all providers unavailable. Use actual transaction barriers, not sleeps or sequential calls labelled concurrent. UP23/26 and native inventory are separate gates below. |

### Shared failure and recovery oracle

Use a valid positive fixture, then one semantic fault. Delegate to actual pinned
SQLite for unaffected operations; the test-only wrapper selects the named
operation/stage, not the Nth query. Check that each injected cut fired.
For a durable write test applicable pre-write, post-real-write/precommit,
commit rejection, committed response loss with readable/unavailable readback,
and postcommit verification. Do not infer rollback of native/filesystem effects
from SQL rollback. Reopen the file-backed store twice and recover through the
production coordinator where that is the subject, not just replay store calls.

Independently inspect exact identities, journal rows/proof order, clone/cursor/
publication pins, leases, existing decision/warning counts, real residual files,
published DB contents where assigned and public redacted events. Compare against
legitimate prior history, not an assumed empty store. C alone is closed/retained;
R needs fresh absence and required physical/artifact retirement; T needs every
current/historical resource retired. Accepted cancellation never authorizes
another attempt, replay warning or changeset.

## Separate reachability/removal audit (not deletion approval)

- The executable wiring sets CommonAttempts=true; inspect every supported
  constructor/caller and saved entry condition before classifying the unhit
  !commonAttempts paths in manager/execution and old runLiquibaseAttempt helpers.
  Test construction alone is not evidence of a supported production route.
- Revisit recoverNeverStartedCommon, resumeJournaledCommonReplayClone and
  planCommonReplayClone with the session dispatcher and persisted policy.
  Do not delete whole files: releaseHistoricalCommonClone and shared psql
  recovery/publication/ownership remain required; commonReplayOwnerID has
  shared callers. Map retained blocks back to CP05.
- Inspect the pinned concrete RowsAffected implementation, serialization of
  fixed concrete values, entropy APIs for the recorded Go version, and private
  expected-schema builders. Preserve the meaningful affected-row/catalog check;
  an impossible error operand is not a new failure requirement. No invented
  unsupported driver errors or production injection hooks just for coverage.
- Linux cannot execute Windows-only branches simply because their file also
  compiles on Linux. Assign actual OS evidence separately; never combine
  Windows hits into the Linux denominator or quietly drop platform source.

For each candidate, produce exact ranges, call graph/dependency invariant,
retained requirement, affected tests and proposed minimal diff. Ask separately
before removal. Until approved and applied, its statements stay in the
denominator and the plan does not book any coverage gain. If the audit finds
the route supported, test it instead. Any new behavior requirement goes through
documentation/design/test approval, not implicit expansion of this plan.

### Reachability audit and removal status

Subsequent approval: @evilguest approved removal with "все согласовано" on
2026-10-20 (Europe/Moscow), recorded in coverage-program ADR decision 4. The
following table is the pre-removal audit snapshot. Apply D01–D03 first; the
larger cleanup requires a caller/test inventory before editing. D01–D03 and
the inventoried D05 private-helper cleanup are now applied. D04's broader
per-step path/test migration remains open. Shared requirements and fresh
measurement gates remain; the counts/ranges in the table are historical.

The audit separates logical impossibility from production-only reachability.
The following counts are currently **uncovered statements**, not source lines
or an already earned coverage gain. Ranges refer to the current hashed source.

| ID | Finding and proof | Minimal removal proposal and retained tests |
| --- | --- | --- |
| D01 | `manager.go:794–801,816–823`: two old LB-running deletion guards are logically unreachable (9 statements). At 736–753 every nonterminal container-LB job either returns blocked or is reread and required to be terminal. The later local job cannot satisfy LB + running, including dry-run and force. | Remove only these two blocks and the obsolete comment. Retain early durable cancellation, worker wait, status reread and queue retention guards. Keep `TestManagerForcedDeleteWaitsForCleanupAndRechecksAuthority`, forced-selected cancellation and dry-run/deletion regressions. |
| D02 | `manager.go:945–958`: old LB cancellation reconciliation is logically unreachable (10 statements). The same LB/container predicate already returns through `cancelLocalLiquibase` at 860–862; the local job is not replaced afterward. The LB operand of the OR at 876 is redundant for the same reason. Dependencies are immutable after construction. | Remove only the lower guard and redundant OR operand, not the whole cache-explain branch from this proof alone. Keep durable-admission, selected-outcome and `TestUnjournaledLiquibaseAttemptRejectsCurrentCancellationAndDeletion` regressions. |
| D03 | `manager.go:548–550,2185–2187,2251–2253,2283–2285`: four JSON error returns are impossible for current concrete `Request`, `Result`, `ErrorResponse` (4 statements). Exported fields contain only strings, booleans, string slices/maps and string pointers; there are no custom marshalers, cycles, floating-point or interface payloads. Process death/concurrent unsafe mutation is not a recoverable JSON error. | After approval, discard only impossible error operands with an invariant comment. Keep real storage failures and all JSON decoding/validation failures. Revisit the proof if fields or marshalers change. |
| D04 | The sole shipped constructor call (`cmd/sqlrs-engine/main.go:572–590`) fixes `CommonAttempts=true` and supplies `ContainerLiquibase`; no supported runtime switch or production write changes them. `execution.go:354–360` returns to the LB session or common psql executor before the old per-step path. Corresponding `!commonAttempts` recovery/cached-task paths are inactive in the shipped product. | A larger removal proposal still needs its complete caller/test migration inventory. Private calls and test constructors with the flag disabled are not a supported production route. Do not remove shared/psql logic indiscriminately; no count is booked here. |
| D05 | Old LB **state-step** replay has no current launch source: the only `executeCommonStateTask` caller excludes LB; current LB invocations use `executor_kind='session_exec'` and planned/exec_requested/exec_completed/closed phases, not old create/start phases. `resumeStoppedCommonAttempt` excludes planning tasks. Thus `recoverNeverStartedCommon`, `commonNeverStartedEligible`, `planCommonReplayClone`, `resumeJournaledCommonReplayClone` belong to the old state-step route. This proof covers supported current states, not arbitrary damaged or unfinished old stores. | Four private helpers contain 92 uncovered statements, but transitive caller/test cleanup is a separate unapproved proposal. Keep `releaseHistoricalCommonClone`, `commonReplayOwnerID`, shared psql recovery/publication/retirement and queue `CommitReplayFresh`/`CommitNeverStartedFresh`: planning still calls those queue methods. Do not delete whole files. |

Pinned `modernc.org/sqlite v1.29.0` returns a nil error from `RowsAffected`
(`sqlite.go:157–163`). This does not justify removing `oneRowChanged`: its
nil-result/cardinality checks remain required, its operand is an interface and
the combined condition has no standalone unreachable statement to remove.
Windows-only branches and concrete-schema verification are not classified dead
merely because Linux does not hit them.

D01–D03 identified 23 unnecessary unhit statements before removal, without
counting the larger production-only groups. Approval and the exact D05 test
migration are recorded below. Current coverage requires fresh successful runs
for changed files, never guessed remapping of historical profiles.

### D04 unused invalidation inventory, 2026-10-21

The independently separable `invalidateDirtyCachedState` chain has no
production caller: `components.go` declares the private snapshot interface and
facade, and the facade only delegates to `execution.go:1089–1133`. Repository-wide
Go references outside these declarations are tests. Remove those three members
only, not the snapshot orchestrator or shared filesystem helpers.

Its entire behavioral subject is obsolete: PID presence or missing
`PG_VERSION` used to authorize unconditional byte/metadata deletion, without
managed identity, journal authority or the eviction fence. Current cache/source
admission instead verifies exact published identity, provenance and readable
ownership, retaining uncertainty rather than deleting unknown bytes.

Test disposition under approved D04 decision 4:

- Remove the ten `TestInvalidateDirtyCachedState*` parents and their private
  `errorStore`/`newManagerWithStoreAndStateFS` helpers; repository search found no
  other users. Keep the file if needed by subsequent retained tests.
- Remove only `TestSnapshotOrchestratorInvalidatesDirtyCachedState`; keep
  `TestSnapshotOrchestratorEnsureBaseStateInitGuard` unchanged.
- Remove the invalidation flag, stub method and final invalidation assertion
  from `snapshotSpy` / `TestManagerDelegatesToExecutorAndSnapshot`. Preserve
  every remaining executor/base-initialization delegation assertion.
- Keep `postmasterPIDPath`, `hasPGVersion`, their tests and all current base,
  clone, managed validation, size-backfill and capacity tests: these helpers
  have other callers, and presence checks are not themselves deletion authority.
- Retained current requirements are exercised by
  `TestCommonCachedExecutionRequiresExactReadablePublication`,
  `TestCheckpointCloneSourceAdmissionIsFencedAndRevalidated`,
  `TestCheckpointPublishedSourceMustSurviveBeforeOriginalRetirement`,
  `TestCheckpointCachedPsqlAdmissionEvictionOrder` and
  `TestCommonCheckpointFilesystemFailuresRetainOriginalAttempt`.

This inventory does not authorize removal of the larger old per-step path.
Apply this bounded change under the existing approved audit/removal decision;
run the retained tests and full current suites before accepting coverage.
No historical profile is remapped to shifted source positions.

### D04 recovery caller/test inventory, 2026-10-20

The first separable D04 change removes only the two `!commonAttempts` LB
recovery branches in `Recover` and their private reconciliation helpers.
`liquibaseRecoveryNeedsReconciliation` has no other production caller;
`liquibasePublishedState` serves only that helper and
`liquibaseHasUnresolvedAttempt`, which has no callers after D01. These two
helpers must also go: a marker alone is not current session recovery authority.
Keep the one-shot launch helper until the remaining execution/test migration;
keep shared queue APIs and all psql paths.

Test migration before code removal:

- Remove six old `TestLiquibaseRecovery*` tests for absent/running/unowned
  containers, saved created ID, interrupted unstarted removal and pre-attempt
  resume. They directly call the removed one-shot reconciler. Current session
  requirements remain in `TestLiquibaseSessionCoordinatorReconcilesAttributedLaunch`,
  `TestLiquibaseSessionCoordinatorRetainsAmbiguousBoundaries`,
  `TestLiquibaseSessionReconnectReusesOnlyExactRetainedResources` and
  `TestLiquibaseRestoreAdmissionPreservesUnverifiedWorkingCopy`.
- Keep uncertain-create/no-second-create assertions; remove only the call to
  the obsolete reconciler. Keep durable-before-start, failed-exit, preflight,
  paused status and cancellation/deletion guard tests unchanged.
- Replace old published-state acceptance with
  `TestLiquibasePublishedMarkerDoesNotAuthorizeJobDeletion`: keep both real
  marker states; require that forced deletion and its preview neither change
  the saved attempt nor touch Docker. Current session publication proof remains
  in `TestLiquibaseCheckpointRecoveryRequiresAllPublicationProofs` and native
  `resume_captured_success_after_snapshot_failure`.

Run migrated tests before removing production code, then repeat them with
manager/session/planning/psql regressions. Changed sources need fresh Linux
measurement, not transferred old percentages. The broad old execution path
and disabled-flag fixtures remain a later D04 sub-batch.

The first full Linux run exposed one further contradiction:
`TestStrictRecoveryDoesNotLaunchLegacyClientRunner` requires preservation of a
legacy queued job as `recovery_required`. Such upgrade compatibility was
explicitly excluded. Replace that test with
`TestSavedLiquibaseRequestRejectsClientRunnerOverrides`: validate persisted
exec/mode/env overrides twice without launching anything or changing saved
data; retain all direct submission/explanation rejection cases. Do not change
production behavior to restore the obsolete status guarantee. Exclude the
failed aggregate profile completely; repeat the complete ordinary suite in
disjoint exhaustive shards, including the replacement test.

## Execution order and completion gates

Approved D05 caller/test inventory (2026-10-20): remove the four private helpers
and the LB-only replay/termination branches calling them from common execution
and stopped-step recovery. A common psql execution finding a second attempt
must retain uncertainty, not materialize a replay. Current LB state recovery
must use its session journal, never the one-shot recovery path. Keep queue
replay APIs, historical-clone retirement, owner-ID mapping and generic psql
publication/recovery. No schema/API or public recovery-policy change is involved.

Test migration before implementation: remove `TestCommonNeverStartedEligibility`
with its obsolete private predicate; replace the obsolete clone-builder portion
of `TestCommonStateReplayCloneUsesDistinctOwner` with the unchanged owner mapping
assertions under `TestCommonAttemptOwnerMapping`. Keep the real session replay,
never-started and queue planning tests as the fresh-clone requirement evidence.
Extend `TestCommonExecutionAdmissionNeverRepeatsUnresolvedWork` with unexpected
second-attempt refusal, keeping the existing cases/reading-order assertion;
add `TestCommonStoppedRecoveryDoesNotAdoptLiquibaseSession` to assert that a
misrouted LB request cannot touch a valid retained psql attempt. All remaining
common checkpoint/publication/retirement assertions remain unchanged.
The previous fake one-shot LB termination test is renamed
`TestCommonRecoveryRejectsOldLiquibaseExecutorShape`, retaining every assertion;
it now states its actual boundary rather than claiming current session
termination-capability evidence.

1. CP00 measurement audit; then the largest remaining source-line file
   (currently manager), session execution, execution, common execution,
   projection owner, planning replay, common non-start, session restore and
   onward through the complete ranked inventory. Reachability audit accompanies
   each candidate encountered; storage families support the caller under test.
2. Build approved missing tests first, retain assertions in equivalent existing
   tests. Report any real contradiction before revising an oracle. Implement
   only fixes justified by those requirements.
3. After each coherent batch, run its regression and remeasure/re-rank. This is
   one complete programme across all 141 residual files, not requests for a
   new iteration after each file. Every baseline block ends as measured covered,
   approved removal, actual-platform obligation, or explicitly unresolved.
4. Collect actual process-death evidence UP23 (three named cuts) and UP26
   (Windows and WSL engine death after C/before R), including normal-child
   controls, parent-owned identity manifest, cut acknowledgement, forced death,
   released process/store locks, absence of orderly cleanup and two reopens.
   Complete original LN01–04 Windows/WSL cells with each assigned oracle; UP25
   does not replace them. Inventory owned resources before fallback cleanup.
5. Confirm full Windows and Linux default suites; report separate 100%-target /
   95%-minimum results for each whole package/platform. No averaged gate,
   failed profile, skipped required case or excluded shared code. Every
   residual block below 100% remains explained; 95% is not permission to leave
   an agreed safety test unimplemented. If the complete programme still misses
   the minimum, present the rebased residual and request the next iteration.
6. Functional acceptance, original compatibility/performance requirements and
   qualifying pinned-v1 comparisons remain separate #89 gates. Coverage cannot
   close an unrun performance or process-death requirement. Update roadmap and
   prepare the branch-wide PR description only after the required gates pass.

Approval covers this complete rebased measurement/test programme, including
the listed scenario classes and audit, **without automatic deletion permission**.

## Execution results: first CP00/CP01 batch, 2026-10-19

Approval is recorded in decision 3 of the coverage-program ADR. The first batch
adds 11 H variants, using real file-backed SQLite and actual coordinator workers:

- Four selected-outcome/accepted-cancellation × sync/async controls recover
  without reconstructible requests or input/JDBC/image providers, across two
  genuine file reopens. Finish time, outcome and events do not change on retry.
- Four unavailable-reader/capability cases retain the original job/input with
  no cancellation, selected outcome, worker or public event. The missing planning
  capability case enters the real one-plan-task route, not an ordinary unbound job.
- Three forced-deletion cases use barriers around a real worker. Cancellation
  is durable before signalling; deletion waits for retirement and rereads status.
  Unavailable/missing post-retirement authority retains the actual terminal
  journal/events; the successful control deletes only its job.

The final 11 cases pass on Windows and Linux/WSL. Current Windows result:
120.293 seconds, `coverage/remediation-cp01-final-windows.out`; Linux result:
`coverage/remediation-cp01-final-wsl.out`. The related existing cancellation,
cleanup-only recovery and finalization selection also passes on Windows in
177.320 seconds (`coverage/remediation-cp01-regression-windows.out`). That
regression selector does not include the new parents and is not counted as
a second run of them. The final async fixture observes coordinator return,
not merely runner.done (which closes before registration is removed).

Production code and existing test assertions are unchanged. The diagnostic
Linux union with the frozen baseline becomes 6047/7797 (77.56%) for prepare,
3868/4534 (85.31%) for queue. All 14 added statement hits are in manager.go:
163 missing statements become 149. Windows is not merged into these numbers.
Build/run source hashes and profile hashes are retained in the ignored coverage
directory (`remediation-20261019-linux-build.json` and
`remediation-cp01-final-runs.json`). Neither whole-package 95% gate is met.

CP00 native measurement exposed a runner-context mistake: initial WSL session
checks ran as the distro user and could not read root-owned protected capture
files. The shipped launcher in frontend/cli-go/internal/daemon/spawn.go and
orchestrator.go explicitly uses `-u root`. The failed non-root runs are excluded;
the root rerun does not weaken permissions or establish generic unprivileged
native-engine support. The native psql aggregate then exceeded its twelve-minute
deadline during Go TempDir removal; it is not passing evidence and its profile
is excluded. The root session aggregate also exhausted its eighteen-minute
deadline in its third scenario, during Docker inspection in runner retirement.
Its partial 29.7% profile is excluded. Neither aggregate is evidence of a new
assertion failure or a diagnosed deadlock. Retry the session cases separately;
the psql aggregate needs its own teardown-inclusive budget or a separately
reviewed fixture split, not weakened runtime oracles. Four containers belonging
to that exact interrupted session fixture were removed after ID/name/mount
verification; the resulting sqlrs inventory was empty. Disposable test data
and secrets in the two exact failed fixture roots were removed separately;
coverage reports remain outside those roots.
No native count, performance/crash credit or complete CP-family acceptance is
inferred from partial output. The full approved programme remains in progress.

### Isolated native follow-up and stronger retention oracle

The isolated `TestLiquibaseReusableSessionManagerDocker/lost_exec_response_retains_completed_child`
passed in 157.29 seconds under the shipped WSL root context, exit 0, without the
other native aggregate running. It checks three real steps, one session, no
replay/warning and recovery of retained complete child output. Its successful
profile is `coverage/remediation-cp00-lost-response-root-wsl.out`; the earlier
aggregate timeout remains excluded, not retroactively accepted. Final Docker
inventory was empty.

The 11 CP01 variants were further strengthened with independent SQLite reads of
the actual artifact lease: unknown authority preserves job ownership, terminal
cleanup converts it to retention, original identity/creation time remain and
expiry is exactly original finish plus 24 hours on both reopens. This final
version passes Windows in 78.385 seconds and Linux/WSL (all 11 cases), reports
`remediation-cp01-retention-{windows,wsl}.out`. No product fix was required.

The [rebased residual](liquibase-coverage-remediation-progress-2026-10-19.json)
adds only those successful Linux profiles to the diagnostic baseline:
**6170/7797 = 79.13% prepare; 3872/4534 = 85.40% queue**. Largest remaining
source-range counts are manager 292 lines/143 statements, session execution
212/102, execution 206/95 and common execution 190/118. Continue the approved
programme from those files; the remaining 1627/662 statements and mandatory
native/crash/performance gates are not closed. No new iteration or deletion
permission is inferred or requested per file.

### Continuation after the main-branch pull

After the fast-forward to `c1104770f8752a8d41b8bb0a01061b77dc97933a`,
all 265 production-file hashes in the saved native-build manifest still match.
The approved programme continues without a new per-file approval. Two new test
parents add nine H cases:

- `TestManagerCompletionRequiresReadableJobAuthority`: unavailable/missing job
  responses at prepare-success, plan-success and failure entry points. Two calls
  followed by two genuine file reopens preserve the original admission, exact
  independently read lease and private input; no outcome or event is fabricated.
- `TestManagerDriftPauseFailureRetainsStartedAttempt`: a valid stopped psql
  attempt with changed saved signature, with a working recovery-status writer,
  a rejected write or no writer capability. Two worker passes preserve tasks and
  attempt/lease ownership without execution or retirement. Repairing the original
  signature and storage permits one snapshot/instance, with no repeated SQL.

All nine cases pass on Windows and Linux/WSL. Reports are
`remediation-cp01-completion-windows.out`,
`remediation-cp01-drift-retention-windows.out` and
`remediation-cp01-authority-wsl.out`. Production code and previous assertions are
unchanged; the injected external effects are not native execution evidence.

The separate existing native
`TestLiquibaseReusableSessionManagerDocker/ordinary_checkpoints_and_cache`
passes in 600.48 seconds (including fixture teardown): three real changes reuse
one working runner/database, all three sealed prefixes restore independently,
and a cached prepare launches no further Liquibase child. Its successful profile
is `remediation-cp00-ordinary-root-wsl.out`; the final sqlrs container inventory is
empty. This elapsed time is not a v1 performance comparison. The separate
`resume_captured_success_after_snapshot_failure` case also passes, in 206.92
seconds (`remediation-cp00-captured-success-root-wsl.out`): the saved successful
child survives a real checkpoint-path failure and the original chain resumes
without repeated SQL. Its final container inventory is also empty.

The diagnostic Linux union becomes **6208/7797 = 79.62% prepare;
3873/4534 = 85.42% queue**, adding 38/1 statement hits. The remaining manager
inventory is 264 source-range lines/133 statements. Profile, binary and test
source hashes are recorded in `coverage/remediation-cp01-authority-runs.json`.
Windows stays separate. The 95% whole-package gates and the remainder of the
approved programme are still open; neither legacy-code removal nor issue closure
is implied by these focused passes.

### Admission boundaries and reachability audit

The next CP01-D batch adds nine H cases in
`manager_admission_boundary_requirements_test.go`: current/missing common binding
journal at construction (2), resolver/managed-image/job-admission rejection before
a worker (3), and exact saved identity restoration for psql/LB under the original
or a different owner domain (4). Real SQLite rejects an inconsistent managed job
at insertion, so the final restoration fixture keeps a valid stored job and
changes only the current owner's authority; it does not bypass schema guards.
Two calls leave the saved job unchanged, reserve no replacement lineage and
create no runtime, clone, task, attempt or lease from a rejected admission.

All nine final cases pass on Windows (25.051 seconds) and Linux/WSL. The earlier
fixture-construction failures are not product failures or accepted coverage.
Final profiles: `remediation-cp01-admission-boundary-{windows,wsl}.out`.
The saved 265 production-file hashes still match; no product code or existing
assertion has changed. Build/test/profile evidence is retained in
`coverage/remediation-cp01-admission-boundary-runs.json`.

Only the successful Linux profile enters the diagnostic union:
**6213/7797 = 79.68% prepare; 3873/4534 = 85.42% queue**. It adds five manager
statement hits; manager now has 251 source-range lines/128 statements missing.
The reachability findings D01–D05 above do not reduce either denominator.
Removal of D01–D03 has been requested separately; until approved and applied,
all 23 identified unnecessary statements remain present. The larger D04/D05
cleanup and the 95% whole-package gates remain open.

### Approved removal results, 2026-10-20

D01–D03 are applied: shadowed Delete/Cancel guards and four impossible concrete
JSON error returns are removed; serialization bytes, real storage failures,
durable cancellation and retention checks are unchanged. D05 removes the four
private old LB state-step helpers and their common-executor/recovery callers.
Three exclusive files were removed: `common_never_started_policy.go`, its test,
and `common_replay_execution.go`. Their exact contents match the retained
pre-pull stash `526a37e389e49ca3aa60f93d44734526a04f0697` third parent and can
be recovered without resetting other work. Shared historical-clone cleanup,
owner-ID mapping and queue planning replay methods remain.

The migrated tests retain owner mapping and all surviving assertions. The new
misrouting test failed before the guard because an LB-shaped request modified
the valid retained psql attempt; it now rejects before touching that attempt,
and its original psql control still publishes normally. Unexpected common psql
replay is also refused before materialization. The broad D04 per-step path and
its larger legacy-test migration are not removed by this batch.

Passing evidence on the current production source:

- Windows D01–D03 regression: 71.701 seconds; D05 common/manager regression:
  127.499 seconds. These are focused regressions, not a whole-Windows gate.
  The four final D05 test parents (including the renamed old-shape check) also
  pass on Windows in 9.975 seconds with their final names and assertions.
- Full default prepare suite on Linux/WSL, instrumenting both packages:
  `remediation-d01-d05-full-wsl.out`. Opt-in native/crash tests are not implied.
- Separate native LB snapshot-failure recovery: 212.27 seconds,
  `remediation-d01-d05-lb-recovery-root-wsl.out`.
- Separate full native common-psql aggregate: 373.22 seconds,
  `remediation-d01-d05-psql-root-wsl.out`, including successful publication,
  lost responses, retained credentials and killing a client with active
  server-side SQL. The final independent sqlrs Docker inventory is empty.

The independently checked [rebased inventory](liquibase-coverage-remediation-progress-2026-10-19.json)
uses historical hits **only for unchanged source hashes**; all five edited
files use only successful profiles of the current binary. Deleted files are
absent, not remapped. The Go denominator decreases from 7797 to 7610 prepare
statements (net code change, including the new guards). Diagnostic Linux
coverage is now **6265/7610 = 82.33% prepare; 3891/4534 = 85.82% queue**.
Windows remains separate. Producer/source/test hashes and accepted run hashes
are in `coverage/remediation-d01-d05-{build,accepted-runs}.json`.

There are 1345/643 missing statements across 138 files. The largest ranges
remain manager (213 lines/105 statements), session execution (212/102), and
execution (198/86). The approved complete programme, D04 migration and separate
native/crash/performance obligations continue; 95% and issue closure are not met.

### D04 recovery cleanup results, 2026-10-20

The bounded recovery change inventoried above is applied: two inactive LB
recovery branches and three private helpers are removed. The remaining
one-shot launcher, old state executor, shared queue APIs, all psql paths and
current session/planning recovery are retained. No schema, public API or
unfinished-legacy upgrade guarantee is added.

The migrated marker/deletion tests passed before production removal (Windows,
9.746 seconds). The expanded Windows manager/common/session regression then
passed in 662.270 seconds. The first full Linux aggregate exposed the obsolete
legacy-status assertion described above; its entire profile
`remediation-d04-recovery-full-wsl.out` is excluded. After the test-only policy
migration, its three override cases, direct admission controls and marker
controls passed on Windows (13.811 seconds), without another production change.

The final Linux ordinary suite passed as three disjoint exhaustive partitions:
772 listed test/example/fuzz parents, split 258/257/257. The list and selectors
are checked independently for missing or duplicate parents. Accepted profiles
are `remediation-d04-recovery-shard{1,2,3}-wsl.out`. Opt-in native/crash tests
still need their separate evidence; ordinary selection is not acceptance of
skipped scenarios. The native captured-success/snapshot-failure recovery also
passed (439.55 seconds); its selected test and production source did not change
in the final test-only rebuild. Its profile retains its own producer identity.
An independent Docker listing afterward was empty. Timing with concurrent
checks is functional evidence, not the v1 performance comparison.

The independently checked current residual is
**6220/7518 = 82.73% prepare; 3891/4534 = 85.82% queue**. The denominator falls
by 92 statements, including formerly test-covered legacy code. The two changed
files use only successful profiles whose producer source hashes match; older
coordinates are not remapped. All 157 instrumented source hashes, fresh block
coordinates/counters, package arithmetic and the unchanged-file comparison
were verified. There are 1298/643 missing statements and 1715 missing blocks
across 138 files. Producer/source/test hashes and the failed-run exclusion are
recorded in `coverage/remediation-d04-recovery-{final-build,accepted-runs}.json`.

The largest remaining ranges are session execution (212 lines/102 statements),
execution (198/86) and manager (195/94). The remaining D04 execution migration
has 30 direct calls to the old three private methods across 25 test parents in
seven files, in addition to generic state-entry tests. Capacity, input capture,
logging and protected-credential requirements must survive that migration.
The approved complete programme and independent native/crash/performance gates
remain open; neither the 95% minimum nor issue closure is claimed.

### D04 LB launch migration inventory, 2026-10-20

Next remove only `executeLiquibaseStep`, its interface/forwarder and obsolete
dispatcher case, then its sole private launcher `runLiquibaseAttempt` and its
private lifecycle interfaces. The supported dispatcher already sends LB to
sessions with `CommonAttempts=true`; planning and common psql are untouched.
The remaining disabled-flag psql state executor is a separate migration.

Before removal, migrate the old LB tests as follows:

- Replace six direct executor tests in `liquibase_execution_test.go` with
  current request-builder tests for pinned image, managed username, private
  DB network, read-only protected settings, retained settings across requests,
  explicit retirement, and bounded `update-count --count 1`. Remove checks for
  the obsolete runner field; current launch/restore capability rejection stays
  in the session requirement tests.
- Migrate `TestLiquibasePlanningAndExecutionRequestConsistency` to the shared
  current builder. Require a nonempty pinned image and identical ordinary
  input mounts/connection bytes, differing only in planning versus step command.
  Existing changeset-parsing and planning tests retain actual planner coverage.
- Remove old LB diagnostic fallback/line-output and context-cancel direct-call
  tests from the two execution coverage files. Current C05b deliberately keeps
  LB diagnostics private; retain output-policy, invocation-recovery, durable
  cancellation and exact stop tests. A cancelled context is not a stop proof.
  Keep every psql test and unrelated helper test in those files.
- Remove the four launcher-only tests (durable start, failed exit, uncertain
  create, preflight). Current runner/invocation journals enforce those launch
  and uncertainty requirements; retain their session coordinator/reconnect and
  pinned-input launch tests. Keep the three negative deletion/status tests in
  the old attempt test file, constructing only their SQLite records directly,
  without pretending to launch a container. Preserve all their assertions.
- Remove only the old LB method from the delegation spy/assertions. Preserve
  all other coordinator, psql, planning and snapshot delegation checks.

Run migrated builder/guard tests before code removal, then the surviving
regressions, exhaustive ordinary Linux partitions and isolated native session
recovery. Changed files need matching-source coverage; no old counters transfer.

### D04 LB launch migration results, 2026-10-20

Removed the old LB step, dispatcher case, delegation method and its now-unused
private launcher file. An exact local copy of the removed launcher is retained
at `backend/local-engine-go/coverage/remediation-d04-lb-removed-launcher.go.txt`;
its SHA matches the previous producer manifest. The request-builder tests were
migrated before removal. All three negative historical-attempt deletion/status
guards retain their assertions and now construct only untrusted SQLite rows,
without launching a legacy executor. No public API or schema changed.

Windows passed the new request/guard tests before removal (6.657 and 6.544
seconds), then the focused current-path regression after removal (5.787 seconds).
These are not full Windows acceptance. The engine command and HTTP packages also
compiled; compile-only runs contribute no coverage. The exhaustive ordinary
Linux selection passed in three non-overlapping partitions: 757 unique parents,
253/252/252. Opt-in scenarios skipped by that selection remain separate gates.

The first native captured-success/snapshot-failure recovery failed after
916.83 seconds, while the ordinary partitions ran concurrently. All three
expected child invocations completed, but final session retirement/publication
left `prepare_instance` in `recovery_required`. Its entire profile is excluded.
Bounded, non-secret journal diagnostics were added only on the existing failure
branch; neither assertions nor timeouts were relaxed. An isolated repeat then
passed in 567.54 seconds with exactly three invocations and a successful result.
Its separate binary/producer identity is recorded. Docker inventories after
both runs contained no `sqlrs-*` containers. The cause of the first failure is
**not established**; a successful repeat is not a diagnosis or proof that the
failure cannot recur. These timings are functional evidence, not a v1 benchmark.

The independently verified residual is **6143/7429 = 82.69% prepare** and
**3891/4534 = 85.82% queue**: 1286/643 missing statements, 1702 missing blocks
across 137 files. Removing 89 statements also removes formerly test-covered
legacy code, so the percentage is not required to increase. The two changed
instrumented files use only matching-producer fresh counters; all 156 source
hashes, block arithmetic, source ranges and 154 unchanged-file comparisons were
checked independently. The removed file is absent from the denominator.
Producer, accepted-run and failed-run metadata are in
`coverage/remediation-d04-lb-{build,diagnostics-build,accepted-runs}.json`.
The machine-readable progress inventory is now version 4.

The largest remaining source ranges are session execution (212 lines/102
statements), manager (195/94), execution (173/82), projection ownership (157/52)
and planning replay (142/87). The remaining old psql execution migration has
15 direct calls across 11 test parents in five files, plus generic state-entry
fixtures. Do not carry over old raw-error/cancelled-context expectations as
proof of safe completion: the current executor keeps ambiguous DB effects for
reconciliation. Preserve capacity preflight, redacted psql progress, captured
input/working-directory and durable cancellation requirements on the current
path before removing that executor. D04, the complete approved programme,
the 95% gates and #89 remain open.

### D04 psql direct-test migration inventory, 2026-10-20

This bounded batch changes tests only; the remaining disabled-flag state
executor and capacity tests stay until their entire caller inventory is ready.
The approved CP02/CP05 and D04 requirements map as follows:

- Replace `TestExecutePsqlStepErrors` with current sidecar request rejection
  and existing common capability-admission tests. Reject missing credentials,
  mutable images, unknown databases, unmapped/malformed file arguments and
  missing/changed stdin before a runtime can receive the request.
- Replace old output details/fallback/runs-and-logs/line-output tests with
  `TestCurrentPsqlOutputKeepsRedactedNonemptyLines`. Check actual saved events,
  empty output, line order and credential redaction. Arbitrary runner errors
  remain excluded from public recovery status by the existing C05b test.
- Replace both old context-cancellation tests with
  `TestCurrentPsqlCancellationKeepsExactAttemptOpen`: use the real SQLite
  launch/evidence store and substitute only external create/start/wait results.
  Cancellation after start with no exit keeps `start_requested`; a genuine
  returned exit after cancellation is saved without inventing DB quiescence.
  Zero/nonzero/no-space exits do not publish or release the clone or credential
  at this boundary. Re-entering the first attempt must not start it again.
  Existing manager cancellation and native psql tests retain their separate
  status, physical stop and DB-effect obligations.
- Remove only the old direct step-lookup test; the unchanged
  `TestExecuteStateTaskReturnsStepLookupErrorWithEphemeralRunner` keeps the
  same requirement at the current state entry before either executor route.
  Remove the two now-unused test-only context runners, not product adapters.

New request rejection coverage is
`TestCurrentPsqlRequestValidatesCapturedInputsAndCredential`; successful cases
also check managed username, captured working directory, read-only mounts,
unchanged arguments, pinned image and private DB network. Run these new tests
before deleting the eight obsolete test parents, then the retained requirement
regressions and the exhaustive ordinary Linux set. Production source is
unchanged, so no historical source-coordinate remapping is necessary.

Capacity migration remains a functional prerequisite, not a dead-test deletion:
`state-cache-capacity-control.md` sections 6/9/10 require enforcement before a
snapshot and after its metadata commit. The old state executor calls
`ensureCacheCapacity` for `prepare_step`, `snapshot` and `metadata_commit`
(protecting the just-published output). Current `common_attempt_execution.go`
and `liquibase_session_execution.go` call it only for `prepare_step`.
No equivalent post-publication call was found elsewhere in prepare. Keep the
existing snapshot/metadata capacity tests and their protected-output assertions.
The current protocols need those gates with durable post-SQL ownership and
recovery, not a return to the old executor or a synthetic safe-to-repeat error.
This gap is not fixed by the direct-test migration and remains open under
CP02/CP05 and the approved D04 requirement-preservation rule.

### D04 psql direct-test migration results, 2026-10-20

The three new test parents (17 request, 5 output and 4 cancellation cases)
passed in Windows before removal (11.672 seconds). Eight obsolete direct-test
parents and two unused test-only runners were then removed according to the
inventory above. The retained lookup, capacity, managed-input, tracked-executor,
output-policy, cancellation and delegation regression passed (23.331 seconds).
That regression preceded additional job/task non-finalization assertions;
only the final full-suite evidence qualifies those assertions.

The final ordinary Linux executable passed all 752 listed parents exactly once
in three verified partitions (251/251/250). All 262 production-source hashes
remain unchanged; the producer also records 274 test-source hashes. This batch
changes no product behavior, schema, API or runtime timeout. Native opt-in
scenarios are not claimed as rerun by these ordinary checks.

Diagnostic matching-source coverage is now **6149/7429 = 82.77% prepare** and
**3891/4534 = 85.82% queue**, with 1280/643 missing statements and 1696 missing
blocks across 137 files. New tests cover five previously missing statements
in `psql_sidecar.go` and one in `tracked_executor.go`. The denominator did not
change. Independent subtraction of fresh hits from the previous missing-block
set agrees with every record in the generated version-5 progress inventory.
Source hashes, positive statement counts, range endpoints, exact test partition
membership and the final inventory fingerprint were independently checked.

This diagnostic union retains earlier successful matching-source evidence;
it is not a claim that deleted tests remain maintained acceptance tests.
The new ordinary Linux prepare suite alone covers **5884/7429 = 79.20%**.
Its imported queue counters are not a full queue-suite measurement. Windows
evidence is kept separately in
`coverage/remediation-d04-psql-accepted-runs.json`; no Windows counters enter
the Linux union. Full build/partition details are in the adjacent
`remediation-d04-psql-{build,shards}.json` files.

The final full ordinary Windows run also passed: prepare 789.895 seconds,
queue 807.203 seconds. Independent per-package coverage is
**5903/7443 = 79.31% prepare; 3770/4534 = 83.15% queue**. The platform-specific
denominator differs from Linux; these counters are not merged across OSes.
Native opt-in flags were disabled. The Windows producer/source hashes and
profile checksum are recorded separately in
`coverage/remediation-d04-psql-windows-build.json`. Thus the final additional
job/task assertions passed on both platforms; none of these results reaches
the 95% whole-package/platform acceptance threshold.

Four direct old-helper calls remain in three test parents/files, besides the
generic state-entry fixtures. In particular, capacity tests cannot be deleted
until the functional gap above is fixed on the current protocols. D04, native
and crash/performance gates, the 95% minimum and #89 remain open.

The next capacity repair is specified in the approved
checkpoint capacity/recovery design (historical reference: `checkpoint-capacity-recovery.md`), including
durable protection of psql outputs between publication and continuation and
the revised CC01–CC14 test list. The post-SQL policy was approved on
2026-10-20. The eight first-review findings are addressed, with additional
corrections for live-lock age stealing and the psql/Liquibase final-result
boundary. Revised component/locking detail and the test list were approved on
2026-10-20 ("утверждаем"); test-first implementation has started. Gates, lock
replacement and all new tests are not claimed as completed by that approval.

On 2026-10-21 the user approved migrating contradictory old assertions
("обновляй"). Lock tests now use persistent files/actual descriptor contention;
session retirement preserves unfinished-job output protection. The unused
age-cleanup helper/constant were removed after the migrated checks passed.
See checkpoint-capacity recovery section 10 for fresh Windows/Linux evidence;
CC04/CC09 and the full-program acceptance gates remain only partially complete.

