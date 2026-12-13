# #174: coverage closure programme

Status: approved on 2026-11-18: «Утверждаю программу и ManagedAccess». Replaces the rejected NW10–NW12 proposal and the
practice of approving a few additional refusal tests at a time. Implementation of the named scope and ManagedAccess is approved. Old-test assertions
remain unchanged. The precise S01 list, FileOps and three bounded removals were
approved on 2026-11-19: «Утверждаю S01, FileOps и три удаления».

## Outcome and baseline

Deliver the complete public CLI/local-engine quality scope of
[#174](https://github.com/kimak-irmagi/sqlrs/issues/174), with 100% as the target,
95% as the minimum, green applicable regressions and separate Windows/Linux and
native evidence. Reaching a number in prepare/queue alone does not finish #174.

The [PF full runs](issue174-published-failure-evidence-2026-11-18.json) give:

| Package / platform | Covered / total | Missing to 100% | Additional for 95% |
| --- | ---: | ---: | ---: |
| prepare Windows | 4848 / 5842 | 994 | 702 |
| prepare Linux | 4838 / 5828 | 990 | 699 |
| queue, each OS | 2656 / 4136 | 1480 | 1274 |

`ceil(total * .95) - covered` governs the last column. Queue needs 3930 covered
statements, not 3920. Denominators will be recomputed when production changes.
The [complete allocation](issue174-coverage-program-inventory-2026-11-18.json)
contains every zero-hit block: 2086 Windows / 2083 Linux, exact coordinates,
statement weights, source hashes, enclosing declaration and responsible family.
Allocation assigns work; it does not prove reachability or forecast a gain.

## Why the previous approach cannot close the gap efficiently

1. It favoured reachable rejection guards while successful worker flows stopped
   at direct native access/password calls. A new small fixture repeated that
   stop, leaving planning, SQL completion, snapshots and publication untested.
2. The full prepare/queue command lacked `-coverpkg`. Real SQLite operations
   performed by prepare tests were not credited to queue's instrumented code.
   The amount recoverable is unknown until measured; no gain is booked now.
3. It treated every API/fault as a new fixture instead of a reusable scenario
   builder plus a common, phase-aware transaction-fault matrix.
4. It kept running two large suites and producing a separate evidence archive
   for roughly 17 additional queue statements. At that rate the current queue
   deficit alone implies about 75 more batches, not a useful delivery plan.

Changing instrumentation will not substitute for missing requirements, native
proof or product assertions. Existing tests and immutable evidence remain intact.

## Architecture proposal: managed native operations as an owned dependency

The native calls are `dbms.VerifyManagedAccess` in
`prepare/managed_execution.go` and `dbms.EnsureManagedPassword` in managed and
normal-worker publication callbacks. Introduce a small internal capability:

```go
type ManagedAccess interface {
    Verify(context.Context, dbms.ManagedConnection) (dbms.ManagedAccessProof, error)
    EnsurePassword(context.Context, dbms.ManagedConnection, string) error
}
```

The production adapter forwards to those existing functions. Add an optional
dependency to prepare Options, defaulting to that adapter during construction;
the service owns its immutable reference. Existing constructors/callers and old
tests retain the native default. No Connector interface expansion, global hook,
environment test mode, public CLI/API or SQLite schema change is needed.

Place the interface and stateless native adapter in
`internal/prepare/managed_access.go`; Options and PrepareService own the injected
reference, while `internal/dbms` retains the native implementation and its
contract tests. Route all prepare access/password call sites through this one
reference. State, seals and ownership remain in the existing SQLite/access
components; the adapter persists nothing. Runtime/Docker and StateFS remain
separate existing dependencies. No new deployment unit is introduced.

Flow stays: exact operation/access lookup -> build ephemeral connection ->
Verify -> check returned binding equals the current runtime -> existing journal
transition. Publication stays: access.Activate -> EnsurePassword -> existing
SQLite publication -> parent/private cleanup -> terminal finalization. Existing
ownership rechecks and error/cancellation rules remain in place. No proof is
cached. Credentials remain ephemeral and absent from journals/events/generic logs.

New deterministic worker tests explicitly inject an observing implementation
and qualify consumer state transitions, not real SCRAM/password verification.
The native adapter and successful product workflow retain separate real
PostgreSQL/Docker controls. A double returning a wrong binding must be rejected.
Production without an override must always use the native implementation.

Alternatives: native-only coverage leaves portable fault matrices slow and
Windows default coverage dependent on a Linux Docker environment; global
function replacement obscures ownership and parallel safety; accepting earlier
refusals repeats the current problem. Recommend the small dependency plus real
native acceptance. The user approved this design before implementation; the
[accepted ADR](../adr/2026-11-18-issue174-managed-access-dependency.md) records it.

Completed checkpoints: [M01](issue174-m01-results-2026-11-18.md) and
[connected workflows](issue174-connected-results-2026-11-18.md), followed by
[transaction matrices](issue174-transactions-results-2026-11-18.md). Their frozen
measurements supersede the baseline for prioritization, without combining profiles.
The next [ownership/public lifecycle checkpoint](issue174-ownership-results-2026-11-18.md)
also passes on both OSes. The [complete engine refresh](issue174-engine-refresh-results-2026-11-18.md)
includes whole-engine callers and T03 and passes on both OSes. The reserved
[exact S01 proposal](issue174-s01-residual-plan-2026-11-18.md) was approved on 2026-11-19
with FileOps and three bounded dead-code removals by explicit user approval.

The [S01 provider checkpoint](issue174-s01-provider-results-2026-11-19.md)
records complete engine and separate native results after provider changes.
The later [independent continuation](issue174-s01-continuation-results-2026-11-19.md)
records T/P/J matrices and complete runtime/store runs, including a fixed stream
error. The [T04 driver-panic boundary](issue174-t04-panic-boundary-2026-11-19.md)
now has an explicit user scope extension (2026-11-19): design and approve a
[shared driver boundary](issue174-sqlite-driver-panic-boundary-2026-11-19.md)
inside #174. The architecture, including the independent first-panic record,
was accepted on 2026-11-20. BP01–BP20 were approved on 2026-11-24; implementation
and qualification are in progress. Focused Windows T04 now passes, but complete
engine/native qualification and overall coverage acceptance remain open.

## Work allocation and feasibility budget

Families partition the existing missing statements; there is no overlap in this
accounting. Execute by the largest current uncovered-line file within them.

| Family | prepare Windows / Linux missing | queue missing | Work and requirement source |
| --- | ---: | ---: | --- |
| W | 330 / 330 | 0 | Complete normal worker; main-path and working-handoff designs |
| T | 0 / 0 | 682 | Disposal, finalization, projections, cancellation/failure, connection settlement; normal storage boundary |
| P | 154 / 154 | 309 | Planning launch/capture/result/read/release/continuation; planning-DB handoff requirements |
| J | 0 / 0 | 489 | Binding, attempts, session/invocation, publication/pruning, installation/read; installation and handoff requirements |
| O | 510 / 506 | 0 | Manager/execution, inputs, projections, capacity, shared psql/host and OS requirements |

W alone cannot close prepare: even covering all 330 statements still leaves
372 Windows statements needed for 95%. T alone cannot close queue either.
There is no honest plan consisting only of a successful Docker run or NW10–NW12.

Planning budgets at the current denominator, **not predicted test yields**:

| Family | Maximum remaining prepare statements | Maximum remaining queue statements |
| --- | ---: | ---: |
| W | 60 | — |
| T | — | 52 |
| P | 34 | 49 |
| J | — | 64 |
| O | 180 | — |
| Total budget | 274 | 165 |

Meeting these budgets would give prepare Windows 5568/5842 = 95.31%, Linux
5554/5828 = 95.30%, queue 3971/4136 = 96.01%. They leave margin over the minimum;
the actual target is still all genuine requirements/100%. M01 must revise the
budget after cross-package instrumentation. Every residual gets a requirement,
reachability proof and disposition; “miscellaneous tail” is not a disposition.
No deadline or percentage gain is promised before M01/W01 demonstrates reachability.

## One complete proposed test programme

The following are scenario families, not one trivial test per row. Build a
scenario once, parameterize its applicable phases and outcomes, and reuse it.
Inventory file/function/block assignments identify each family's backlog.
Do not recreate an already equivalent current test; record its exact selector
and oracle, then execute it in the complete campaign.

| ID | Proposed tests / acceptance observations |
| --- | --- |
| M01 | Reproduce full CLI/engine Windows/Linux with frozen source/test/dependency hashes. Compare complete default prepare/queue with one complete run using `-coverpkg=./internal/prepare,./internal/prepare/queue`; report per-package differences by exact block. A same-source comparison is diagnostic, not a merged acceptance profile. Inventory all other engine packages below 95%, actual failures/skips and native prerequisites. |
| D01 | New capability: default delegates to real adapter; exact context/request and password passed once; error/cancel preserved; wrong proof binding refused; no later journal transition or secret leakage. Existing native tests remain independent controls. |
| W01 | Full admitted request -> binding -> real planning journal -> plan projection -> three child completions -> snapshot/seal/state publication -> instance handoff -> cleanup -> terminal result, with real SQLite/access/files and observing runtime/native capability. Cold path, retained planning DB, stopped DB resume, exact cache hit, partial cache, plan-only and cache-explain. Assert task/event/result and complete persistent ownership, not just return success. |
| W02 | On the same successful scenarios, refuse each meaningful launch/readiness/invocation/capture/verification/snapshot/seal/state-publication/instance-publication/cleanup boundary. Exact locator and first timestamps survive; no replay, replacement DB, false terminal success or downstream call. This includes pending NW05/NW06 consumer cases and useful NW10–NW12 cases without a separate tiny batch. |
| W03 | Known nonzero child, cancellation before/after invocation and after publication, uncertain invocation/result: exact chosen outcome, complete stop/disposal order and cleanup authority; no conversion of uncertainty to retry permission. |
| W04 | Reuse real `TestMainPathLiquibasePrepareDocker`, `TestMainPathLiquibaseKnownFailureDocker`, `TestMainPathLiquibaseCancellationDocker`, `TestPlanningDBHandoffDocker` and `TestStepResultMainPathNativeDocker`. Actual SQL rows/checksums, same runtime, fresh native credential checks, published result, cleanup before fixture fallback. Complete pending native-success observations explicitly; observing W01 alone cannot close native NW05/NW06. |
| T01 | Table-driven real SQLite histories for plan/explain success, published success, selected failure, cancellation, and preexisting publication then failure. Complete outcome/owner/state/invocation/projection/pin/retention inventories, repeat idempotence and independent peer visibility. |
| T02 | For each applicable effectful writer in T01: real statement ABORT/COMMIT BUSY, real committed lost reply, unreadable/contradictory settlement and caller cancellation at reached boundaries. One owned connection, original cause/uncertainty preserved, no business SQL or destructive verifier retry. Shared fault driver forwards real SQLite rather than fabricating success. |
| T03 | Exact projection cleanup authority, files still present/removed, foreign owner, partial cleanup and cancellation. Mandatory filesystem evidence before terminal commit; published instance pin/access survives until proper release. |
| T04 | Connection acquisition/PRAGMA/BEGIN/COMMIT/rollback/close/reconciliation failure and panic ownership: exact release/retirement, no contaminated pool reuse or pool-based certification of uncommitted work. The shared driver-panic boundary is the explicitly accepted #174 exception (architecture 2026-11-20; BP01–BP20 2026-11-24); the rest of #172 remains separate. |
| P01 | Planning launch -> executor/capture -> canonical result -> saved projection -> private artifact retirement -> clone release/transfer. Real normal-history writers, exact plan/fingerprint/provenance, no synthetic historical rows. Empty/full-cache/retained-preview cases. |
| P02 | Shared planning matrix: malformed/foreign/missing artifact, bounded output/read/capture failure, stale generation, repeated read/retire, cancellation and statement/commit/readback refusal at each durable boundary. Preserve source state and private locators. |
| P03 | First-session transfer, source mismatch/full-cache disposal and interruption: exclusive exact owner, one DB allocation and independent committed inventory; no resurrection of retired planning authority or recovery dispatcher activation. |
| J01 | One reusable real job/plan/session builder covers binding, attempt reserve/admit/complete, readiness, stop/restart, state publish, capture prune, working-instance handoff. Exact current owner, complete existing histories and repeats; valid control for every refusal. |
| J02 | Parameterized identity/phase/outcome matrix for J01: wrong job/session/clone/runtime/generation/execution/parent; stale or conflicting result, malformed proof, missing/stream-refused read. Refuse before side effects and preserve independent full inventory. Apply transaction matrix only where its writer has that contract. |
| J03 | Existing released-installation fixture: fresh/current reopen, version/object/FK conflicts, real installer rollback, old rows unchanged, two independent reopens. Do not regenerate expected history from current schema. |
| O01 | Real submit/manager/runner lifecycle, terminal projection and cancellation/deletion races; actual task/result/event observations, no waiter leak. Diagnose idle-timeout full-suite failure with deterministic phase synchronization, preserving its assertions. |
| O02 | Owned bundle/driver/config/helper/projection/capacity fixtures: complete happy path and meaningful corruption, permission/read/write/cleanup refusal; preserve immutable inputs, signatures and access authority. Covers shared files by current per-line ranking. |
| O03 | Existing psql/host and Windows/WSL/Linux branches: exact inputs, safe errors, paths, cancellation and filesystem effects. No silent auth/search-path redesign. |
| S01 | After M01, complete existing dbms/driverbundle/effectiveconfig/inputbundle/planningcodec/runtime/snapshot/store/preparecost requirement matrices by exact current block inventory; new missing requirements get an explicit test list before implementation. Zero standalone codec coverage may become exercised through W/P; measure first. No library deletion or scope exclusion to raise the rate. |
| C01 | Retain all CI/CR/CF/CN requirements and four CN05.1 cases, get the actual #173 implementation/dependency into the qualification source set, then run full CLI on each OS. Linux app's last failed-suite diagnostic is 4786/5042 (four additional statements needed for 95%); a green focused test does not qualify the full CLI. |
| R01 | Full final engine/CLI suites, required native workflows and unchanged thresholds; per-OS module and affected-package reports, exact skips and test inventory, source/test/toolchain/image hashes. Reject incomplete/failed qualification and cross-OS merge credit. Roadmap and final PR only after acceptance. |

## Execution and stop rules

1. **Measurement and capability, M01/D01.** First recover existing cross-package
   evidence and diagnose the native IPv6/replication failure. Native fixture
   uses the existing `SQLRS_LIQUIBASE_DOCKER_E2E=1` and verified JDBC input; it
   does not require pretending this local process is GitHub Actions. Confirm
   Linux-container daemon reachability/loopback and pinned PostgreSQL/Liquibase
   images. Missing infrastructure is a failed prerequisite, not a successful skip.
2. **Connected workflows, W/P and native W04.** Build the shared successful
   scenario before its fault matrix. If W01 cannot pass the complete workflow,
   resolve that blocker before adding more isolated refusal cases. Map the
   remaining blocks and revise budgets with evidence.
3. **Storage matrices, T/J, then shared O/S/C.** Reuse the connected histories and
   phase-aware forwarding driver. Start each material chunk with the highest
   remaining uncovered-line file; progress through the allocated backlog, not
   repeated cosmetic guards. S01's precise residual list followed M01 and was approved separately on
   2026-11-19; execute that finite list without micro-batch approvals.
4. **Qualification, R01.** Single complete source set per run; default portable
   suites and required native controls reported separately. Use cross-package
   instrumentation inside the full campaign. Do not add percentages or merge
   old/new, failed, focused, native/default or OS profiles to claim acceptance.

Targeted scenario/matrix checks are cheap internal feedback. Run full affected
packages at a completed work-package boundary, full CLI/engine at M01 and R01,
and earlier if a new cross-package change/failure warrants it. Freeze milestone
evidence, not an archive per new guard. An intermediate diagnostic below 95%
does not become a new tiny plan; this proposal is one finite remediation scope.
Root AGENTS.md §6 still applies at its completed iteration boundary. Any scope
extension, altered old assertion, new production behavior or unplanned dependency
requires the corresponding explicit approval, not indefinite authorization.

Checkpoint failure criteria: a family cannot meet its residual budget; a block
has no documented requirement/reachable input; native access cannot pass its
real proof; W01 needs another product seam; or the fresh entire-engine inventory
changes scope materially. Report the exact blocker and revise the complete plan,
not a new three-guard iteration. Unreachable candidates need a separate removal
proposal with caller/invariant proof; no removals are authorized here.

## CI, scope and review

The original `ci.yml` grouped engine tests without `-coverpkg` and max-merged
different OSes and managed-native/default profiles. R01 now implements the
approved correction: retain both default shards and all three OSes, use
`-coverpkg=./...`, bind successful commands to source/runner/scope/profile hashes,
and qualify one explicit default campaign per OS. The pure maintenance module
`scripts/maintenance/coverage-campaign.mjs` rejects mixed, failed, conflicting,
native and incomplete input; exact statement weights decide the unchanged 95%
module and affected-package gates. The same-OS combined figure is diagnostic.
See the [decision](../adr/2026-11-18-issue174-per-os-coverage-campaigns.md).

Existing managed-native CI remains required. A separate Linux job requires all
five W04 selectors to pass without skips, verifies the locked JDBC artifact and
retains real image identities. Native profiles do not fill default gaps. Local
reporter tests cover duplicate weights, exact thresholds, missing/foreign scope,
OS/revision/hash mismatch and failed commands; line/function coverage is 100%,
branch coverage 97.33%. YAML and embedded shell/Node syntax pass local checks.
The changed remote workflow has not run and is not qualified by these checks.

The November 14 baseline also shows deficiencies outside prepare/queue, notably
dbms, driverbundle, effectiveconfig, inputbundle, planningcodec, runtime and
store; Linux snapshot and Windows preparecost have platform-specific gaps.
These older figures are not a current estimate of S01's required work. M01 must
refresh them and record ownership, including full-suite idle/native failures.
#170/#171/#172/#173 retain their delivery scopes; #174 tests existing contracts,
does not silently implement their deferred dispatcher/lifecycle/protocol work.
The explicit 2026-11-19 driver-panic design extension above is the bounded
exception to T04's original #172 exclusion. Its technical design was approved
on 2026-11-20; the rest of SQLite infrastructure work remains outside this scope.

Keep implementation reviewable in four proposed delivery slices: measurement/
dependency/harness; connected worker/planning; storage/shared matrices; final
CLI/CI/release evidence. They are one closure programme, not fifty micro-approvals.
No commit, push or PR creation is implied by approving this document.

### Execution checkpoint, 2026-11-24

The approved BP01–BP20 extension is implemented. Matching `ctx-complete` source
passed complete Windows/Linux engine commands, Linux race (118 cases), all five
native Liquibase workflows and Windows managed-native PostgreSQL. The frozen
[BP report](issue174-panic-boundary-results-2026-11-24.md) retains source/evidence
identities. Full default coverage is 91.0400% Windows and 91.1333% Linux, below
the unchanged 95% minimum; this does not complete the programme.

O01/J02 continued with real admitted histories: unavailable public
projections, refused cancellation/admission, interrupted container recovery
without replay, and reached legacy plan/worker refusal. The four added manager
test files also cover terminal repeats, cancellation/deletion interleaving,
unavailable published access, unconfirmed live-directory ownership and admission
with an unavailable diagnostic clock. Complete prepare passed on both OSes:
Windows 1396 pass / 24 skip, 5340/5847 statements (91.3289%); Linux 1394 pass /
22 skip, 5330/5833 statements (91.3767%). No failures occurred.

These tests were added after the BP snapshot. The provenance proof
`coverage/issue174-o01-manager-provenance.json` verifies exactly four added test
files, no changed existing Go/module/supporting inputs, and no removals.
Matching source is retained as `coverage/bp-2026-11-24-o01-manager-build-sources.json`
and `-build-inputs/`; command/profile/line reports have prefixes
`backend/local-engine-go/coverage/issue174-bp-2026-11-24-{windows,linux}-prepare-o01-manager`.
This is a full package checkpoint, not a new full-engine campaign or completion
of O01/J02. The next prepare file by uncovered lines is execution.go (167 Windows,
155 Linux). No old assertion or product boundary changed in this continuation.
The separate [RF01–RF03 fixture-policy proposal](issue174-consumer-fixture-proposal-2026-11-24.md)
was approved on 2026-11-25 (reply: «да»), including the explicit guarded SQL
fixture exception. Construction and qualification remain to be demonstrated.
Independent approved work continues without per-row approvals.

Checkpoint 2026-11-25: the [RF consumer report](issue174-consumer-results-2026-11-25.md)
records complete Windows engine (7231 pass, 0 fail, 57 skip; 16109/17567 =
91.7003%) and standalone Linux queue (3024 pass, 0 fail, 0 skip). Both qualified
the same frozen 732-file Go/module source set. The evidence archive and exact
remaining RF cases are recorded there; no platform/profile union is credited.

The programme continues with O03/T01/T02/J01/J02/P01–P03: Psql publication and
state-read refusals, cancellation after the actual retirement INSERT, late
finalization selection/reference/retention, and normal session/planning lifecycle
matrices. The first development overlay passed 103 cases and the session matrix
178; planning controls pass and its refusal matrix is in progress. These are
focused development checks after the frozen checkpoint, not a new full-engine
coverage result. Existing Go files, assertions, product boundaries and module
dependencies remain unchanged. Real query_only READONLY supplements row-trigger
ABORT where a reached UPDATE matches zero rows; all schema guards stay active.

Plan review: no known P0–P2 specification issue after checking arithmetic,
complete allocation, independent oracles, cross-package/native limits and prior
approvals. Remaining uncertainties are stated as M01/checkpoint obligations,
not invented coverage credit. The architecture and named M/D/W/T/P/J/O/C/R
families are approved together; the exact post-M01 S01 was separately approved on 2026-11-19.

Checkpoint 2026-11-25: the [normal lifecycle report](issue174-lifecycle-results-2026-11-25.md)
records full engine qualification on one frozen 743-file Go/module set:
Windows 8417 pass / 0 fail / 57 skip, 16266/17567 = 92.5941%; Linux
8449 / 0 / 53, 16417/17718 = 92.6572%. Per-line reports remain separate.
The verified evidence archive is
`coverage/issue174-programme-evidence-2026-11-25-lifecycle-v2.zip`, SHA-256
`5dc6a2c69472ce3ccbf431260bbabf73963c093f475c716e8cb1e03ecad98e04`.

After that immutable checkpoint, four passing test-only continuations were
integrated byte-for-byte from their recorded development inputs: fresh working
DB after a real partial cache (45 pass), six additional typed metadata refusals
(7 pass events), pre-finalization cancellation lifecycle (192), and additional
worker journal-port refusals across seven connected outcomes (180). They reuse
existing product capabilities and normal writers. No prior Go/module file is
changed or removed by this integration. A broad duplicate Scan draft was reduced
before integration; its 762 passes are diagnosis only, not installed test volume.
The new 747-file source set needs its own qualification; neither the focused rates
nor the old full profiles are relabeled as current aggregate acceptance.

The [unreferenced capture helper audit](issue174-capture-reconciler-audit-2026-11-25.md)
is a separate optional deletion proposal under AGENTS.md §6, with a decision
pending. No deletion is inferred from the earlier three S01 removals. Native
NW05/NW06, RF discharged/closed histories, CLI CN05.1/#173 and the overall 95%
minimum remain open. Independent approved programme work continues.

The four integrated continuations also pass together on Linux: 424 pass, 0 fail,
on the verified 747-file snapshot `programme-2026-11-25-continuation-v3`
(SHA-256 `43fcbaee0990e5b2b3192bab40483693453b6d4b962c328d8c85abc1bd726fae`).
This focused command is not a new whole-engine percentage. A further Windows
projection IO test file passed 9 events using actual sharing denial for directory
enumeration and payload/copy/job removal, followed by successful cleanup recovery.
It was integrated without changing prior source; the next snapshot has 748 files.

The [complete CLI refresh](issue174-cli-refresh-results-2026-11-25.md) records
Windows 2922 pass / 21 skip and Linux 2966 / 38, with only four CN05.1/#173 leaf
failures and their parent on each OS. Failed-command rates are 96.3125% and
95.5441%; neither is green acceptance. All 525 CLI/runtime-go Go/module files
match M01 unchanged. The verified 575-file diagnostic archive is
`coverage/issue174-cli-evidence-2026-11-25-v1.zip`, SHA-256
`8be470ea0a931ba4faf96af9d260f37a1847a376867840f7d73994a30141ccb9`.

The [consumer continuation](issue174-consumer-continuation-results-2026-11-25.md)
adds six test files without changing prior Go/module source. Their joint exact
754-file qualification passes 129 Windows / 113 Linux events; Windows also
includes sharing-denial tests. The 833-file focused archive is
`coverage/issue174-consumer-evidence-2026-11-25-v5.zip`, SHA-256
`ad389c483b4e4868842a2389e62cb7be838718f00748cc34e7db53ea03fa29f3`.
These are not whole-engine percentages.

Two further test-only groups pass Windows development: alternate hit/failure/
cancellation and preview-disposal consumers (142 events), and real SQLite
acquisition/COMMIT settlement/rollback/physical-retirement refusals (11). They
retain the accepted cancellation contract: an unavailable completion response
cannot override independently admitted cancellation and its exact stop/disposal/
finalization path. No old test is changed. The next 756-file checkpoint requires
its own complete engine measurements before residual budgets can be reassessed.

The complete Windows command on that verified 756-file source now passes:
9116 pass, 57 skip, zero failures, 16409/17567 statements (93.4081%). Its prefix
is `backend/local-engine-go/coverage/issue174-programme-2026-11-25-windows-engine-continuation-v6`.
This is a Windows-only checkpoint, not a claimed matching Linux qualification.
The seven subsequent groups (failure selection, canonical projection, planning
metadata repeats, snapshot authority, credential loss, pre-transfer cancellation
and helper IO) pass 114 development events on each OS using the same immutable
overlay inputs. They are not added arithmetically to the complete percentage.
The next integrated source contains 763 Go/module files, with prior source intact.


The [integrated v7 checkpoint](issue174-engine-checkpoint-results-2026-11-25.md)
completed full engine qualification on both OSes: Windows 9230 pass / 57 skip,
16466/17567 (93.7326%); Linux 9253 pass / 53 skip, 16612/17718 (93.7578%).
Both have zero failures and exact source verification. Independent native
Liquibase 5, native DBMS 1 and targeted race 224 controls pass without skips or
failures. Implemented NW05/NW06 native observations have fresh 763-file evidence;
this does not close RF discharged/closed prerequisites or final R01.
The immutable 867-file archive is
`coverage/issue174-engine-evidence-2026-11-25-v7.zip`, SHA-256
`f3072912291d7894d47196a1a86a67a0d6273f9559adb7a2373a7bec72834098`.

Four additional test files are now installed byte-for-byte from matching passing
Windows/Linux joint overlays (293 test events per command): current lifecycle
pool/COMMIT, mandatory input refusal, planning reader integrity and capture-prune
transactions/settlement. The installation receipt records the exact v7-plus-four
Go input equivalence. No prior Go/module file or old assertion changed. The next
source checkpoint contains 767 files; the full v7 rates above are not relabeled
as rates of that source, and focused profiles are not combined with them.
Module, prepare and queue remain below 95%; cmd/sqlrs-engine lacks one statement
on both OSes and Linux snapshot lacks three at the measured full checkpoint.
The owned-artifact IO boundary and unused reconciler deletion remain unapproved
proposals. CLI CN05.1/#173 remains open. No roadmap completion or ready PR is
claimed; the approved finite programme remains unfinished.


## 2026-11-26: approved owned-artifact IO and current continuation

The approved OA01–OA07 boundary is implemented. [Results](issue174-owned-artifact-results-2026-11-26.md) retain exact v9 full-engine rates: Windows 16615/17611 (94.3444%), Linux 16768/17762 (94.4038%); prepare/queue still miss 95%. Required native roots pass 5+1; IO-selection race passes 2 and the prior targeted race passes 224 with a 12m command limit. Its earlier 6m timeout remains a failed diagnostic. JDBC/images and source hashes are preserved.

Four further approved OA02/OA04/J02/P02/O01/O03 test files are integrated unchanged after exact joint overlays, 52 pass per OS. Source inventory v10 has 776 files; all 772 base Go/module files are unchanged. No full v10 rate, cross-command/profile union or final acceptance is claimed. The programme continues by remaining genuine requirements. Unused reconciler deletion, RF discharged/closed histories and CN05.1/#173 remain separate open items.

## 2026-11-26: protocol continuation

Nine further approved T02/J02/W02/O02/O03/P02/RF01–RF03/S01-M01 test files
are integrated byte-for-byte after disjoint overlay selections of 845, 18 and
46 passing cases on each OS. The complete nine-file overlay compiles together;
all 780 previous Go/module files and all existing tests remain unchanged.
The new test-only source checkpoint is protocol-v12 (789 files).

Before integration, complete prepare/queue commands on v11 passed: Windows
7701 pass / 24 skip and Linux 7480 pass / 22 skip, zero failures. Their narrower
package scope is separate from the last full-module v9 profile. The complete
command package plus its exact M01 overlay passes 101 cases on each OS and
reaches 375/394 (95.1777%). No module/native acceptance or cross-profile union
is inferred. The 12m attempt was stopped after checking the preceding measured
runtime; the successful repeat uses the established 30m budget and serial packages.

Details and exact receipts are in
[protocol continuation results](issue174-protocol-continuation-results-2026-11-26.md).
The reconciler and closed-DTO/parser candidates remain unapproved and unapplied.
The legacy optional-owner SQLite positive-control assumption was rejected by
normal managed admission and is not integrated or credited. Existing RF
transferred/released/closed positive histories and local CN05.1/#173 remain open;
roadmap completion and a ready PR still require acceptance.

## 2026-11-29: approved removals and combined final-command inputs

The two exact audited candidates are now approved and applied: the unused
reconciler function, four closed-DTO Marshal error arms, one closed container
DTO error arm and two infallible local flush error arms. Other product inputs
and all existing tests are unchanged. The full Windows v13 checkpoint passes
11425 events / 57 skips: module 16733/17552 (95.3339%), prepare 5533/5823
(95.0197%), queue 3912/4167 (93.8805%). Queue still misses its gate.

The approved T01/T02/J02/P02 continuation adds 94 successful overlay events
per OS. The separately approved SB01–SB02 adds the real default command failure
and pre-cancellation contracts, with no native Btrfs claim or product seam.
The complete Linux snapshot overlay passes 88 events / one existing skip,
270/285 statements (94.7368%); its narrower package-only scope is distinct from
full-engine acceptance. New tests integrate byte-for-byte as combined v15,
791 Go/module inputs and 45 supporting inputs.

Intermediate Linux engine v13 and Windows queue v14 commands were stopped to
avoid duplicating their expensive matrices before expanded-source commands.
Their original raw data, nonzero exits and source checks remain unqualified.
Complete Windows/Linux combined v15 campaigns are in progress. See the
[November 29 results](issue174-approved-removals-results-2026-11-29.md) for exact
hashes and receipts. No profile union or native/race credit is inferred.
RF discharged/closed positive histories and CN05.1/#173 remain open; roadmap
completion and ready-PR status still require all programme acceptance gates.

## 2026-11-30: complete Windows gate and current qualification

The complete combined-v15 Windows retry passes 11519 events / 57 skips, no
failures: module 16784/17552 (95.6244%). Every package meets 95%, including
prepare 5533/5823 (95.0197%) and queue 3963/4167 (95.1044%). These are actual
full-command totals. Linux, required native roots and targeted races are running
serially on the same source snapshot. The first sleeping-host Windows attempt
is retained as failed/unqualified; its exact interrupted subcase subsequently
passed in 0.52s. No assertion, source or full-command timeout changed.

Fresh complete CLI diagnostics are queued after the engine controls to produce
current per-line reports without hiding the known CN05.1/#173 failure. All 556
old CLI/runtime/support inputs were separately verified unchanged. GitHub #170,
#171, #173 and #174 were checked open on November 30. RF discharged/closed
positive histories remain explicitly incomplete. See
[current qualification](issue174-combined-qualification-2026-11-30.md).
No roadmap completion or ready PR is claimed.

## 2026-12-05: combined qualification checkpoint

Complete v15 engine commands passed on both OS: Windows 16784/17552
(95.6244%), Linux 16940/17703 (95.6900%); every engine package meets 95%.
The required PostgreSQL root and all five Liquibase roots qualified on the same
inputs. Owned IO race passed two events; the full expanded SQLite race passed
all 881 expected events with exact inventory, zero skips/failures and no race.
Source hashes matched before and after. Failed/interrupted attempts remain
separate; no profiles or test passes are combined.

Complete CLI commands retain only the known CN05.1/#173 failures. Module rates
are Windows 96.3045% and Linux 95.5441%, but affected Linux `internal/app` is
4785/5042 (94.9028%), five statements short of 95%. C01/R01 remain open along
with RF01 transferred/released reads and RF02 legitimately closed nonstart
child. The approved prerequisite rule preserves those requirements; this is
neither completion nor a coverage waiver. See the
[current results](issue174-qualification-results-2026-12-04.md), consolidated
`coverage/issue174-current-qualification-20261204.json` and the verified evidence
archive named there. Roadmap completion and a ready PR still await acceptance.

## Integration after #173, 2026-12-12

Most of the programme shipped through #173. RA01–RA05 were approved/applied;
619 focused events passed without failures/skips. Complete integrated engine
and CLI commands remain separate; historical percentages are not added.

R01 preserves per-OS default-only qualification. Linux/macOS require fast/slow;
Windows explicitly requires fast/slow/prepare/queue. Missing files cannot select
the legacy layout. All contributor manifests bind successful same-revision/OS
commands and raw profile hashes. Existing reporter assertions remain; current
layout counterparts use the same approved complete/missing/foreign/failed
provenance families. All 33 cases pass with 100% line coverage. See the
[integration record](../adr/2026-12-12-issue174-coverage-layout-integration.md).
Five native Liquibase workflows remain separate and mandatory; image identities
must match before/after. Exact statement weights, not display rounding, decide
gates. #174 acceptance remains open. The user approved the
[completion boundary](issue174-closure-boundary-2026-12-12.md) on 2026-12-13:
RF01's two historical reads remain mandatory and unpassed in #171, and RF02's
closed never-started child in #170, dependent on #171. Their issue bodies now
retain the obligations and links; existing tests, guards and fields remain.

## Integrated qualification, 2026-12-13

Complete Windows/Linux engine and CLI commands now pass independently, with
every local package at least 95%. Current code CI passes all 21 jobs and exact
per-OS module/affected-package gates, including the approved AM01–AM06 macOS
app remainder. The required actual PostgreSQL root and all five Liquibase
workflows qualify separately. Both race controls pass all 901 + 2 expected
events with exact inventories and no skips, failures or detected races.
Source, SDK, image and JDBC checks pass. The [integrated results](issue174-integrated-qualification-results-2026-12-13.md)
retain detailed per-block reports and the verified archive; failed/interrupted
attempts receive no credit. Unmodified macOS baseline packages outside the
approved affected-package gates remain explicitly measured. Final documentation
CI and merge still precede closing #174 under its approved RF boundary.
