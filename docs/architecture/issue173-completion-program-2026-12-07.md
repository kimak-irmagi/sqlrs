# #173: finite completion programme

Status: approved by the user on 2026-12-08 (Asia/Novosibirsk; exact message timestamp unavailable). F01–F15, selective ManagedAccess/FileOps reuse and the three named removals are authorized. Internal checkpoints require no microbatch approval; the separate delivery split remains proposed.

Closure update, approved December 12: [the closure boundary](issue173-closure-boundary-2026-12-12.md)
resolves the cross-delivery obligation. K2–K4/D04–D06 remain unpassed mandatory
#170 cases with dependent #171 authority; they no longer block closure of the
qualified #173 search-path portion. No test or technical requirement is removed.

## Baseline and completion conditions

The complete ordinary Windows engine run passed: **3937 passing / 57 skipped
test events, zero failures**, with unchanged input hashes. One command instruments
the whole engine (`go test ./... -p=1 -count=1 -timeout=40m -json -coverpkg=./...`).
Its coverage is **14529/18129 = 80.1423%**; at the current denominator, at least
**2694 additional statements** are needed for module-wide 95%. Cross-package
instrumentation alone leaves prepare at 5372/6721 and queue at 2431/4135.
The preceding package-local figures must not be added to this profile.

The complete Linux engine rerun passed as UID 1000: **4013 pass / 53 skip,
zero failures**, unchanged host/stage inputs and standard caches. Coverage is
**14704/18280 = 80.4376%**, requiring 2662 additional statements for module
95%. The first full run had no failing test events but two build failures:
the absolute SDK was available while child `go` was absent from PATH. It is
retained as diagnostic; the complete successful rerun supersedes it.

The unchanged complete CLI profiles are Windows 12316/12912 (95.3841%) and Linux
12406/13121 (94.5507%). Linux needs 59 additional statements for module-wide
95%; affected packages still need their own checks. Module totals alone hide
the Linux app result (4708/5073), alias (639/675), discover and inputset/liquibase.

Detailed inventories, with current measured-source SHA-256 verification,
containing functions, source text for every zero-hit range and separate package
totals, are retained in `coverage/*residual-inventory.json`. They canonicalize
repeated blocks within one command only. Source-range line counts include
partial lines and are not executable-line counts. Work starts with the largest
remaining source ranges, using statement counts as an additional priority signal.
Windows begins with disposal journal (771 range lines / 385 statements), normal
worker (709 / 521), finalization journal (395 / 183), cancellation completion
(249 / 126), manager (246 / 110), failure completion (239 / 149), projection
owner (238 / 110), then planning journals. CLI starts with init, inputset,
ref preparation and alias creation. Linux can change the order, not the contracts.

Acceptance requires successful complete Windows/Linux CLI and engine commands,
at least 95% module and affected-package coverage on each OS, separate genuine
native qualification, and a traceable SP01–SP24 disposition. The target remains
100%. Every skip and unavailable gate is named; partial, failed, old, native
and platform profiles are never combined to manufacture acceptance.


The [finite file/range assignment](../../coverage/issue173-completion-backlog-20261208.json)
references all four separate detailed inventories: 121/126 engine and 73/78 CLI
files with zero-hit ranges. Assignment is work allocation, not coverage union.
The current additional statements needed per below-95% package are:

| Package | Windows | Linux |
| --- | ---: | ---: |
| engine `cmd/sqlrs-engine` | 1 | 1 |
| engine `dbms` | 55 | 55 |
| engine `prepare` | 1013 | 1005 |
| engine `prepare/driverbundle` | 20 | 18 |
| engine `prepare/effectiveconfig` | 26 | 26 |
| engine `prepare/inputbundle` | 73 | 68 |
| engine `prepare/planningcodec` | 21 | 21 |
| engine `prepare/queue` | 1498 | 1498 |
| engine `preparecost` | 7 | 0 |
| engine `runtime` | 31 | 30 |
| engine `snapshot` | 0 | 5 |
| CLI `alias` | 3 | 3 |
| CLI `app` | 48 | 112 |
| CLI `daemon` | 0 | 24 |
| CLI `discover` | 1 | 3 |
| CLI `enginebin` | 4 | 3 |
| CLI `inputset` | 2 | 2 |
| CLI `inputset/liquibase` | 18 | 18 |
| CLI `pathutil` | 3 | 3 |
| CLI `refctx` | 5 | 5 |

These are denominator-based deficits, not additive promises of test gains.
Qualifying packages retain complete regressions and the 100% target; the matrix
also names the shared packages currently below the acceptable minimum.

## Reuse instead of a second quality implementation

Use the already designed #174 requirement matrices as audited candidates for
the current #173 source. Do not copy the #174 branch wholesale: its SQLite panic
boundary, service/projection artifact-I/O boundary and unrelated lifecycle work
are outside this proposal. Its old qualification numbers are not #173 evidence.
Retain the #174 worktree and qualification archive.

The original scope below is extended only by the approved [R/O/P amendment](issue173-coverage-boundary-amendment-2026-12-08.md). Its service/projection IO and guarded consumer-fixture exceptions supersede the corresponding exclusions below; source collection remains unchanged.

Two process-local dependencies are proposed for this branch, with the same
ownership/defaults as their approved #174 designs:

```go
type ManagedAccess interface {
    Verify(context.Context, dbms.ManagedConnection) (dbms.ManagedAccessProof, error)
    EnsurePassword(context.Context, dbms.ManagedConnection, string) error
}
```

`internal/prepare/managed_access.go` contains the interface and stateless native
adapter. Options selects the reference once; PrepareService retains it. All
prepare verify/password calls use it, including normal worker publication.
Native defaults call the existing dbms functions; connection credentials and
proofs remain ephemeral. Exact access/runtime binding is checked before journal
transitions; injection never grants publication, replay or cleanup authority.

`internal/prepare/fileops` contains `StagedFile` (`io.WriteCloser`, `Name`,
`Chmod`, `Sync`), `Ops` and stateless `Native`. Ops forwards the existing
Chmod/CreateTemp/Link/Lstat/Mkdir/MkdirAll/MkdirTemp/Open/ReadDir/ReadFile/
Remove/RemoveAll/Rename/WriteFile/WalkDir operations with their standard-library
arguments/results; CreateTemp returns StagedFile, Open returns io.ReadCloser.
Only inputbundle, driverbundle and effectiveconfig retain this capability.
Existing keyed Store literals and public functions preserve native defaults;
`inputbundle.NewWithFileOps(root, ops)` propagates one immutable reference through
nested provider calls and returned cleanup handles. No global hooks, environment
test mode, client option, schema or Runtime Go API is introduced.

For `PublishView`, this explicitly proposes relaxing **only** the earlier
proposal's prohibition on a provider-owned FileOps dependency. Expected-digest
checks, two-read stability, symlink rejection, exact manifest grammar, CAS
ownership and witness recheck remain mandatory. The private source collector
does not gain FileOps, a fault callback or broader source permission. Effective
configuration uses the same capability through its private helpers; this does
not import #174's later service-level factory/owned-artifact boundary.

Alternatives: importing all of #174 expands delivery and creates unrelated
conflicts; native-only failure matrices repeatedly create databases for portable
consumer transitions; global replacements obscure lifetime and parallel safety.
The recommendation is narrow dependency reuse plus independent native tests.

## Finite test and requirement list

Rows are finite scenario families. Reuse an equivalent existing control instead
of writing another one; record its selector and oracle. New tests are built
before product changes. Ready tests keep their assertions. Import adapters may
only wire the current real SQLite initializer, source/driver/config providers,
current constructors and the two explicit dependencies; changed expectations or
an unavailable lifecycle authority require a separate contradiction decision.

| ID | Cases and observable requirements |
| --- | --- |
| F01 | **Disposal:** selected failure/cancellation, final-published success and a later selected failure; exact owner/session/clone/outcome authority, active pin at transfer versus discharged pin after terminal completion; logical retirement before physical disposal; no foreign/ambiguous cleanup. Actual SQLite rows, reopened readers and owned inventory; retain QF/QP/PF controls. |
| F02 | **Finalization and completion:** canonical outcome/digest/ref/pin round-trip and corruption, selected-outcome precedence, required projections, cancellation/failure versus publication. Reached BEGIN/body/COMMIT/Close cuts, actual action with lost reply, stable-ID readback and unresolved settlement; no false terminal result or duplicate authority. Use the existing forwarding-driver boundary, not a new panic injector. |
| F03 | **Planning/session/attempt journals:** launch request, capture/result/read/release, first-session admission, instance transfer, invocation and retained/pruned projections. Exact immutable IDs, legal/illegal predecessor states and foreign/stale observations; atomic rows/leases and two reopens. Test existing journal operations directly; do not invent a #170 dispatcher. |
| F04 | **ManagedAccess and connected worker:** native default and injected forwarding, exact request/context, preserved error/cancellation, wrong-runtime proof refusal and no secrets. Full real-SQLite normal worker for cold multi-step success, retained planning DB, stopped-DB resume where currently authorized, exact cache hit, cached prefix/uncached suffix, plan-only and cache explain. Independently assert persistent state, SQL invocation counts, access activation/password, publication, handoff and terminal cleanup. |
| F05 | **Worker cuts and shared orchestration:** admission/binding/planning/readiness/invocation/capture/verification/snapshot/seal/state/instance publication and retirement failures; cancellation before invocation, after invocation and after publication; known child failure versus uncertain result. Assert first-error/locator preservation, exact ordering, retained unresolved owners and zero unauthorized downstream calls. Include manager, execution, capacity and projection-owner paths reached through those operations; no artificial success on unavailable prerequisites. |
| F06 | **Exact source closure:** missing/appearing/replaced earlier candidate; byte/listing mutation; denied/nonregular/symlink inputs; malformed supported XML/JSON/YAML and unsupported loader/SQL include constructs; nested/overlapping/repeated roots; ERROR/WARN precedence; exact explicit defaults permission; required empty directories. Capture and CAS-only restore verify exact names, bytes and directories before image resolution, never live rediscovery or unrelated root copying. Existing SP11/SP12/SP18 controls remain. |
| F07 | **Input/driver providers and FileOps:** native forwarding/defaults and immutable owner propagation; manifest grammar/digest/path/collision/corruption; bounded blob read, exact materialized view, changed/missing/extra files/directories and no driver fallback on reopen. Reached read/write/chmod/staged-write/sync/close/link/rename/walk/cancellation failures; successful publication with lost reply needs exact readback. Cleanup retries retain their locator, preserve foreign/CAS bytes and remove only owned staging. |
| F08 | **Settings/codecs:** Java file-bearing properties and protected-alias errors, malformed escapes and reader refusal; planned/protected create/open/retire and reached provider I/O failures. Saved revision-1 binding, plan and decision canonical literal bytes/digests, invalid size/path/mode/JSON controls, no raw SQL/secrets. Preserve old ready vectors. |
| F09 | **DBMS:** existing loopback PostgreSQL protocol fixture or equivalent current adapter tests for native proof, unsupported/trust auth, wrong/absent privilege evidence, transport/replication/probe errors and cancellation. Password already active, old-password activation, quiet settings, one ALTER and fresh verification; an unknown outcome is not success or automatic retry. Keep real PostgreSQL controls separate. |
| F10 | **Other engine residuals:** existing Docker command capability with malformed IDs/status/exit/output, inspect/list/create/start/wait/remove refusals and cancellation; image-resolution HTTP parsing/body-close/credential-origin controls; snapshot exec runner output/error/pre-cancel without native mount credit; SQLite/runtime-state read/write/commit conflicts; preparecost short/error emission and platform clock refusal; engine startup factory refusal after real initialization. These are the current S01 R02/R01/S01/Q01/C01/M01 contracts, not infrastructure redesign. |
| F11 | **CLI inputset/alias/discovery:** all four flag spellings, omitted/empty/none/retained-empty roots, automatic versus explicit defaults, same-key precedence, relative names, duplicates and typed resource refusals; malformed nested XML/JSON/YAML/includeAll and regular-file/read/root errors. Alias rebase/create preserves exact selected inputs and refuses a changed base; discovery strips only the known root prefix. Existing filesystem/resolver capabilities, no new globals or product seam. |
| F12 | **CLI orchestration/transfer residuals:** app init local/remote validation and WSL resolution/repair/fallback through existing injected collaborators; owned config/credential failure and no request on shape error. Ref worktree/blob binding, Git SHA-1/SHA-256 verification, partial owned-stage errors, cleanup retry, original/foreign sentinels, request negotiation and plan/cache consumers. Reuse CI/CR/CF/CN contracts and all four accepted CN05.1 cases with the implemented #173 semantics; do not weaken the URI/security controls. |
| F13 | **Existing native/SP22:** D01/D02/D03 and V01–V18 with pinned images/JDBC; direct mounts read-only, real runner UID and private source parents on non-root Linux. D07 JHipster at commit `6b000b5d23a36c45e01472471b84a44fa2464044` / 5.0.3; D08 MobilityData at `ed866e07b9af277ae78305d17e87ea34f4e6674b` / 5.0.4, both existing main/user routes. Explicit roots and empty CLI override with captured defaults; independent native/product databases, exact raw ordered journal identities/checksums, existing schema/data oracles, verified source bytes, warm cache and normal zero-owned cleanup before fallback. No mutable versions or reduced upstream workload. This family is already approved by SP22. |
| F14 | **Shared CLI residuals:** daemon readiness/retry/start refusal and cancellation through existing collaborators; enginebin explicit/package source selection and malformed/incompatible artifact metadata without unsafe fallback; inputset canonical merge/digest and filesystem errors; Windows/UNC/WSL path conversion errors; refctx selected-revision projection, malformed/missing paths and owned cleanup. Preserve source/foreign sentinels, credential/diagnostic rules and command/request counts. These name the other below-95% packages; use existing capabilities, no new globals. |
| F15 | **Final qualification:** complete separate Windows/Linux engine and CLI campaigns with cross-package instrumentation, hashes for all code/tests/fixtures/dependencies/toolchain and actual skips; required native/performance observations classified separately. Link every SP row to exact selectors/results or its named dependency. Freeze a final evidence bundle, then update roadmap and prepare the branch-wide Markdown PR description only when the applicable gates pass. |

The only proposed dead-code removals are the three already proved closed-DTO
json.Marshal error branches: planningcodec.PlanDigest, CanonicalDecision and
inputbundle manifest encoding. Recheck that the current DTOs still have no
interfaces, custom marshalers or cycles; preserve literal canonical-byte/hash
tests. No other guard, library, fallback or error path is authorized for removal.

## Work order and boundaries

1. Finish baseline and requirement-to-range assignment; review retained tests
   for contradictions. F01–F03 start with disposal/finalization, F04–F06 with the
   complete successful worker. Wire the two dependencies with their native-default
   tests, then build connected matrices instead of isolated guard batches.
2. Execute the finite F01–F12/F14 backlog by remaining range rank. Reuse passing
   #174 scenarios only after current-source audit. Run focused feedback at each
   family; full module runs at baseline and the completed programme, or earlier
   for a genuine cross-package failure/change. Internal remeasurement is not
   a new request to approve a handful of guards.
3. Complete F13 and the unchanged security/error regressions. The prepared
   immutable public inputs (13 JHipster / 125 MobilityData files, Git blob IDs
   and SHA-256) are prerequisites, not already successful native tests.
4. Perform F15. Recompute denominators after product changes. If this **whole**
   programme still leaves coverage below 95%, report the remaining exact
   requirements and request the additional iteration required by AGENTS §6;
   do not silently expand architecture or claim a predicted percentage passed.

K2/K3/K4 and the C-level continuation part of SP17/SP20 still require #170's
actual restart/cancellation authority. Preserve the cases and report them open;
do not replace continuation with refusal, fake cleanup proof or skipped success.
The existing delivery map owns this availability in #170. This proposal does
not authorize a dispatcher, test deletion, an issue closure while its applicable
acceptance remains unmet, or a new interpretation of the #89 performance gate.
Independent #173 work can proceed; complete issue acceptance must explicitly
resolve these cross-delivery obligations rather than hide them in a percentage.

Review checklist: exact source capture and native-default behavior preserved;
no admission/replay authority from test dependencies; source/test provenance
separate from coverage; no profile union; finite test families and precisely
bounded removals; #170 and delivery/performance limitations retained. The Linux supplement and range assignment are complete. Final review and
SP22 preparation findings are recorded below before requesting approval.


## Review disposition, December 8

The full Linux supplement, exact range inventory and below-threshold shared CLI
packages are now included. The programme has been reviewed for P0/P1/P2 issues.
Corrections made during review: name all low-coverage packages rather than only
prepare/queue; keep source capture’s FileOps exception explicit; preserve #170
and #89 gates; distinguish statement deficits from predicted gains; keep worker
consumer tests separate from native credential proof. No known P0–P2 remains
in this proposed scope.

SP22 preparation found an actual native-default discrepancy. The separate
[ND01–ND03 / RF01–RF02 proposal](issue173-relative-default-alignment-2026-12-08.md)
requires its own explicit contradiction decision under AGENTS §§2/4. It has
priority over coverage once approved. This coverage proposal does not silently
authorize changing those ready fixtures or the retained relative default.


2026-12-08 amendment: the user approved [R/O/P](issue173-coverage-boundary-amendment-2026-12-08.md). Only that amendment extends the former normal-producer fixture and three-provider FileOps limits: guarded consumer fixtures RF01–RF03, immutable owned-artifact IO/OA01–OA07 and daemon/pathutil platform organization with one exact removal. Source/CAS capabilities remain separate. Panic infrastructure, producers/dispatcher and native continuation are neither authorized nor proved by this decision.


The user approved the exact additional UC01–UC19 cleanup on 2026-12-10.
The [decision record](../adr/2026-12-10-issue173-closed-contract-cleanup.md)
supersedes only the exhaustive removal limit; all tests, scope boundaries and
qualification gates remain in force.
