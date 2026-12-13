# Liquibase container components: main delivery

The approved [O5–O7 amendment](issue89-measured-overhead-reduction.md) adds
retained preview-to-session DB ownership, a per-service successful inventory
cache and same-exec bounded results. It preserves driver selection and private
capture proofs; exact storage/tests are separately pending. Below, independent
preview teardown and per-prepare inventory describe the pre-amendment path.

This is the bounded #89 view of the previously approved container design,
following the delivery split accepted by @evilguest on 2026-11-06. It does not
introduce a new recovery policy or storage schema.

Current status: [connected normal execution](issue89-main-path-execution.md).
The foundation/journal checkpoints below are historical, not the current wiring.

## Ownership and boundaries

The approved [complete-timeline amendment](issue89-complete-timeline.md) adds
default-off diagnostic request/admission/worker ownership and shared-clock
attribution in memory only. It does not change the runtime/JDBC/capture/queue
responsibilities below. TL01–TL14 are separately approved and implementation
is in progress; the complete timeline and new campaign are not yet available.

| Component | Responsibility | Owned data |
| --- | --- | --- |
| CLI | Select a Liquibase tag, defaulting to latest; never select a host executable or environment. | User declaration and invocation-local source discovery. |
| prepare/inputbundle | Capture, hash and verify immutable source bytes; materialize read-only container inputs. BundleRef identifies content, not a client or worker path. | Content-addressed manifests/blobs and disposable verified views. The coordinator must retain a durable lease before use. |
| prepare/driverbundle | Select a compatible embedded driver or the checksum-locked release artifact; reject duplicates and unsupported image/Java/database combinations. | Verified driver binding and disposable read-only materialization. |
| prepare/effectiveconfig | Parse admitted project properties, reject connection/classpath overrides, and create private engine-owned connection settings. | Ordinary properties in memory; a temporary protected file, immediately owned by the caller for cleanup. Passwords are not execution identity. |
| runtime | Resolve a fresh trusted tag for the Docker daemon platform, ensure the exact manifest digest, and operate on exact container identities. | Registry/Docker observations; no durable job decisions. |
| prepare and queue | Persist the admitted source and resolved execution before planning; serialize step execution, publication and cleanup. | Job binding, resource ownership, cursor, outcomes and artifact protection. Their integration is not included in the foundation checkpoint. |

The selected repository is liquibase/liquibase. A user tag remains user intent;
resolution produces a platform-specific immutable manifest. Planning, execution
and cache identity must use the same resolved image, verified driver and input
bundle. There is no host-runner fallback in the target delivery. Cache keys are
domain-separated from former host execution.

The runner and managed PostgreSQL container are reused through ordinary state
steps. Each step starts the stock Liquibase CLI for at most one change; it does
not retain a live JVM. Snapshot preparation may stop/restart PostgreSQL inside
the same database container. Private output belongs to the exact runner layer,
not a host capture directory; completion and permission to discard output are
separate facts. A failed observation never authorizes a blind SQL retry.

The [approved cost amendment §6](issue89-cost-attribution-and-trimming.md#6-combined-completionprune-observation)
combines native completion/prior-prune observation under shared exact pre/post
container checks. Its runtime-owned in-memory receipt is checked against saved
queue authority; a manifest alone does not prove absence. Standalone/stopped
paths and queue transactions remain separate as specified there. Components
and CPR01–CPR09 are approved; runtime/coordinator are connected with only
separately approved OT-CPR01–OT-CPR03 old-test alignment. Native Actions
qualification passed in `42994708398`; CT13 `43000348314` is incomplete on the
second old-v2 control. Unchanged same-VM whole retry `43002214752` completes,
but +15.77% fresh / +19.78% cached versus actual v1 still blocks speed acceptance.

The [JDBC artifact decision](../adr/2026-10-06-postgresql-jdbc-artifact-delivery.md)
uses the existing external dependency resolver. Build/release verifies the
pinned Maven artifact before placing it under lib/postgresql-42.7.13.jar.
The engine verifies bytes again before use. WSL transfer/installation must carry
and recheck the same JAR; that installation/validation integration is now connected.

## Admission contract

Both prepare-shaped API routes use the same strict decoder before admission.
Client executable, mode and environment keys are forbidden by presence, even
when empty/null or case-varied/escaped. Duplicate and unknown fields fail;
plan-only and source metadata do not grant runner authority. The optional
liquibase_version is a tag only for lb, with omission meaning latest. Typed
service calls apply the same ownership and selector rules. This extracts the
already approved admission contract, without enabling replay or new storage.

The public configuration namespace cannot select a runner either. Editor hints
and configuration documentation reject the obsolete executable/mode/environment
settings. The resolved-input fingerprint builder rejects unpinned values and
separates container identity from former host states. Its hash is not permission
to replay; #170 remains a separate delivery.

The complete engine regression passed after admission integration. The strict
HTTP, typed-service and public-configuration controls passed, as did the
resolved-input fingerprint matrix. These results do not prove that production
planning/execution already uses the new binding: that wiring is still pending.

The session coordinator and its record types have also been extracted, without
installing tables or connecting a production worker. Its unchanged tests pass
for three calls/one runner, exact predecessor-disposal dispatch, denial before
execution, and retention after an ambiguous response. Those tests use journal
doubles; they do not qualify SQLite slot ownership or the complete prepare flow.

## Delivery separation

[#89](https://github.com/kimak-irmagi/sqlrs/issues/89) retains the normal container
path, tag/digest/JDBC binding, correct cache results, reuse and normal cleanup.
Advanced restart/replay belongs to [#170](https://github.com/kimak-irmagi/sqlrs/issues/170),
cache/deletion/finalization recovery to [#171](https://github.com/kimak-irmagi/sqlrs/issues/171),
SQLite ownership/migration qualification to [#172](https://github.com/kimak-irmagi/sqlrs/issues/172),
expanded search compatibility to [#173](https://github.com/kimak-irmagi/sqlrs/issues/173),
and broad coverage work to [#174](https://github.com/kimak-irmagi/sqlrs/issues/174).
Shared correctness prerequisites are not waived by this separation.

On 2026-11-07 the [installation boundary](issue89-normal-path-storage-extraction.md)
was approved: retain the exact referenced catalog, install final definitions
directly, keep only the bounded released-baseline bridge, and do not activate
deferred recovery or the common psql executor. NI01–NI08 were separately approved
and the direct installer is implemented. Their Windows and Linux UID 1001 runs
pass, including real COMMIT BUSY and rollback visibility. Approved IC01–IC05
also pass on both platforms: complete-package block unions give managedstore
96.41% and queue 97.22%, meeting 95% for those two packages. These installation
results do not qualify production planning/session integration, other packages'
coverage or the remaining release gates.

## Foundation checkpoint, 2026-11-06

The independent input/driver/settings packages, JDBC packaging and runtime
primitives have been extracted. No new database schema is installed by this
checkpoint. The production engine still has its previous host-runner wiring;
the new CLI alone is not a complete or releasable container implementation.

Full client tests passed. The full engine module passed before the last runtime
transfer, and the transferred runtime's unit tests/vet passed separately.
The real moving-registry-tag test passed. Native private-output, initialization,
child and pruning checks passed on Windows and Linux UID 1001. The older
three-JVM fixture still fails before its intended boundaries and awaits the
separately proposed OT-MP02. A subsequent full module run also exposed first-start
deadline sensitivity in TestCaptureAccessBoundedBinaryRunner/binary (one failure,
then four passes in a five-repeat diagnostic); OT-MP03 proposes separating its
ordinary-start and cancellation budgets. The test has not been changed and
the latest full module run is not green.
These are component results, not end-to-end acceptance of #89.

### Approved follow-up: OT-MP02 and OT-MP03

@evilguest approved both limited test changes on 2026-11-06; see the
[fixture decision](../adr/2026-11-06-liquibase-main-path-test-fixtures.md).
The updated three-JVM/incomplete-manifest/surviving-child test passed on
Windows (30.83 s) and Linux UID 1001 (87.19 s). All 11 bounded-process cases
passed three times on Windows and once on Linux, retaining the original
cancellation, quota and cleanup constraints. The subsequent complete engine
module passed. Neither production code nor production timeouts changed.

These results supersede the two open fixture failures recorded at the
foundation checkpoint, not the remaining integration/release gates.

Coverage thresholds, complete current-branch regression, native multi-step
execution/cache/cleanup and the agreed v1 performance comparison remain release
gates. No roadmap item or issue is marked complete by this checkpoint.

## Normal journal checkpoint, 2026-11-07

Historical checkpoint: the production-wiring, WSL and coverage blockers below
are superseded by the later [execution evidence](issue89-main-path-execution.md).
The actual container path and JDBC delivery are connected; regressions pass.
The explicit #89 coverage exception moves aggregate remediation to #174, not
the shared CI threshold. Performance acceptance remains open. Working-instance
handoff components, schema and WH01–WH09/OT-WH01–OT-WH03 are approved. Its
implementation is under verification; this does not make the PR ready to merge.

The real SQLite admission, execution binding, preview planning, working-session,
invocation, readiness, state publication and bounded capture-retirement methods
have now been extracted. Fourteen files group these operations by responsibility;
the final catalog and its guards are unchanged. A narrow physical-connection
owner and publication-marker reader are prerequisites, not completion of #172.
Neither automatic replay nor the #173 search-binding decoder is activated.

The new `TestMainPathPlanningJournal` exercises actual planning milestones,
metadata, saved disposal authority and exact observed resource retirement without
inserting imaginary apply tasks. `TestMainPathCapturePrune*` exercises real state
publication A, exact predecessor binding B, slot reuse C, refusal without writes,
a failed second write and genuine COMMIT BUSY. These tests pass on Windows and
in a native Linux test binary as UID 1001. They are SQLite/observer tests, not
native Docker proof of the product workflow.

Complete Windows client and engine regressions pass, including the engine run
after the final mechanical file grouping. Current ordinary package coverage is
queue 63.0%, prepare 93.2%, runtime 92.1%, managedstore 96.4%, sqliteconn 99.2%
and statefs 99.1%; CLI app is 93.7%, CLI commands 97.0%, client module total 95.3%.
The previous 96.41%/97.22% installation-checkpoint coverage does not describe the
expanded queue package. Its new methods need additional applicable tests; the
95% release gate is not claimed met.

Production `NewPrepareService` still defaults to the previous host runner and
does not yet connect the new binding/planning/session path. Therefore this
branch is **not deployable as the completed #89 fix**. It must stay a draft PR:
no `Closes #89`, ready-for-review status, release claim or issue closure until
the complete real container workflow, cleanup, performance and coverage gates
are satisfied. WSL JDBC installation also remains open.

Provider filesystem ownership: inputbundle, driverbundle and effectiveconfig retain
one process-local FileOps capability per provider/returned cleanup handle, with
stateless native defaults. Nested driver/bundle operations retain the same
capability. Validation, immutable content identity, credentials and namespace
authority remain in their existing providers; no client option or schema changes.
See the approved [S01 structure](issue174-s01-residual-plan-2026-11-18.md).


Owned local artifact IO: PrepareService freezes one private FileOps/projection-marker
pair and retains it on projection/job/copy/config handles. Selection/cache uses
the projection mutex; filesystem and SQLite work occur outside it. Every owner
lookup revalidates its root, including cached owners. A marked OpenJob revalidates
SQLite/marker authority and successfully syncs its directory before allocation.
Effectiveconfig's trusted factory retains the selected Ops through Close; normal
worker helper removal and local state-build markers use the same capability.
CAS providers keep their own selected capabilities; PGDATA/runtime and StateFS
ownership are unchanged. See the approved [flow, structure and OA01–OA07](issue174-owned-artifact-io-proposal-2026-11-25.md).

## Exact source capture amendment approved 2026-12-06 (#173)

The [approved exact-capture boundary](issue173-engine-source-capture-proposal-2026-12-06.md)
refines source ownership for the #173 adapter over the delivered #89 path.
A private `prepare/liquibase_source_closure*.go` collector uses the frozen root
and resource binding to select the supported changelog/SQL/data/defaults closure,
required logical directories and lookup/includeAll witnesses. It grants no
permission to enumerate a common host ancestor or an explicit defaults parent.

The existing `inputbundle.Store` adds `SelectedFile{File, ExpectedDigest}` and
`PublishView(ctx, files, directories)`: exact stable regular-file capture,
expected-hash verification before manifest publication and existing directory
metadata for empty roots/cwd. Existing publication methods retain their contracts.
The collector rechecks witnesses before ordinary atomic queue admission. On
owned materialization, recompute the closure from CAS bytes and compare it with
the saved manifest/binding before image resolution. No public wire field, SQL
schema, runtime API, durable owner, cleanup or #170 replay authority is added.

