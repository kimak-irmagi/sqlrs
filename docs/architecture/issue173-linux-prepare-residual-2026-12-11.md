# #173: final measured prepare residual

Status: approved by the user on 2026-12-11 (Asia/Novosibirsk; exact message
time unavailable). E01–E03/C01–C03 and this bounded coverage iteration are
authorized. The [decision is recorded](../adr/2026-12-11-issue173-prepare-residual.md).
This is one bounded supplement to F04/F05, not a new architecture or a waiver.

## Measurement and priority

The complete post-UC Windows command passed 11993 events / 57 skips, no failures.
Its engine coverage is 17353/18175 (95.4773039890%); all 31 packages meet 95%,
including `prepare`, 6394/6728 (95.0356718193%).

The separate complete Linux command
`issue173-full-engine-linux-uc-v1-20261211` passed 11811 events / 53 skips,
no failures, under UID1000. All 901 source inputs and the host inventory stayed
unchanged. Coverage is 17499/18326 (95.4872858234%); 30 of 31 packages meet 95%.
Only `prepare` remains below: 6372/6714 (94.9061662198%), seven statements short.
These are separate profiles, not a union or a predicted result.

The retained `.residual-inventory.json` contains exact source hashes, every
uncovered range and its enclosing function. Ranked package residuals begin:

| File | Uncovered range lines | Uncovered statements | Disposition |
| --- | ---: | ---: | --- |
| `execution.go` | 95 | 36 | E01–E03 below cover existing initialization, diagnostics and cached-state contracts. Preserve platform-specific branches and other meaningful errors. |
| `planning_capture_reconcile.go` | 92 | 47 | Existing interrupted-planning reconciliation. No dispatcher or recovery authority is added; #170 remains a named dependency. Do not remove it or claim normal execution qualifies recovery. |
| `liquibase.go` | 70 | 25 | Existing host/container parsing and failure controls remain; not selected for expansion in this supplement. |
| `liquibase_source_closure.go` | 64 | 22 | Existing F06 source-access controls remain; no broader read capability. |
| `manager.go` | 51 | 18 | Existing manager controls remain; no additional closed-DTO deletion. |
| `liquibase_container_binding.go` | 45 | 15 | Existing admission/source-binding controls remain; no new producer or admission authority. |
| `capacity.go` | 43 | 23 | C01–C03 below cover reliable native measurement and refusal before eviction. |

Range-line counts include partially covered/non-executable source lines and are
not executable-line counts. Capacity rank must be checked against the exact
inventory; the table's other figures do not predict a coverage gain.

## Exact additional test list

Each failure has a positive control. Reuse an existing equivalent selector if
one already proves the complete contract; record it rather than duplicate it.
All existing tests and assertions remain unchanged.

| ID | Cases and observable requirement |
| --- | --- |
| E01 | Base initialization: successful control; `StateFS.EnsureBaseDir` refusal; runtime `InitBase` refusal. Exercise the execution orchestrator with valid prepared input through existing collaborators. Preserve the original cause and public error classification; no runtime start, SQL or publication after refusal. Do not inject a synthetic invalid image/root merely to select an error return. |
| E02 | Initialization and runtime-start diagnostics: forward distinct markers through each existing runtime log-sink context. Assert exact job association and `docker: ` prefix, ordering and single delivery; the successful operation still has its ordinary result. No new logger/global or product hook. |
| E03 | Cached-state inspection: valid stored state with real `PG_VERSION`; Linux non-root denial of inspection. A valid state is retained; inability to inspect is an error, never evidence of absence. Preserve SQL rows, state bytes and owner, with no deletion, runtime launch or SQL invocation on refusal. |
| C01 | Native measurement control: cached state files contribute their exact bytes; ordinary files at the engine/version directory levels and transient job/foreign sentinels outside the cache subtree do not become cached states. Capacity preflight succeeds without eviction or journal mutation when under budget. |
| C02 | Linux native permission refusals at engine listing, version listing and recursive state walk. Reach each actual filesystem operation as UID1000. Capacity preflight returns `cache_enforcement_unavailable` with the original error and phase; no eviction, SQL, publication or foreign deletion. |
| C03 | Pressure with an unwritable eviction-lock parent and no existing target lock. Native measurement first establishes actual pressure; exclusive lock creation then fails. Preserve the original error, cache/state/foreign bytes, a separate foreign lock sentinel and SQLite ownership; do not enter eviction or create a target lock. |

These requirements derive from the approved F04/F05 execution/error-ordering
families and [capacity failure semantics](state-cache-capacity-control.md#10-failure-semantics),
especially reliable measurement and refusal to enforce a budget without it.
The additional coverage iteration was explicitly approved under AGENTS §6.

## Construction and verification

Use the existing StateFS/runtime/config collaborators and real owned temporary
directories. Permission controls are Linux-only build-tagged tests, run without
root; lack of the required capability is a failed prerequisite, not a successful
skip. Restore permissions before cleanup and validate every chmod target is
within the owned temporary root. No timed races, call-number injection, global
replacement of OS functions, new product seam, schema/API change or deletion.

Review existing assertions for contradictions before implementation. Build the
tests first. Run focused feedback, then complete applicable package/module
qualification against frozen inputs on each OS. Keep all profiles separate;
measure the actual denominator and every package instead of adding these tests'
diagnostic profiles to earlier totals. Aim for a buffer above 95%; no numerical
gain or final pass is promised before measurement. Stop further test expansion
once the approved minimum is met.

F13 native/public checks can continue independently on the current frozen
product sources. Any changed test inputs are classified explicitly before
reusing a receipt. #170/#171 continuation, external gateway and applicable
performance obligations stay open; no issue closure, completed roadmap or
merge-ready claim follows from this approval alone.

## Review disposition

Reviewed for P0/P1/P2 issues. Corrections: distinguish module success from the
failing package; avoid synthetic invalid-request/helper-only error coverage;
require actual pressure before lock failure; keep E03 permission denial distinct
from absence; retain positive controls, exact phase/cause, SQL/owner/foreign
invariants and permission restoration. No known P0–P2 remains in this scope.
Final review also corrected capacity's range-line count to 43 and made the
foreign-sentinel location and absent target lock explicit, avoiding a different
cache-size rule or accidental stale-lock wait.

## Existing-test consistency review after approval

`TestEnsureBaseStateInitBaseError` and
`TestSnapshotOrchestratorEnsureBaseStateInitGuard` retain their existing error
and idempotence controls; E01 adds the reached execution boundary.
`TestInvalidateDirtyCachedStateMissingPGVersion` and its removal-error controls
concern actual absence, whereas E03 concerns inspection denial. The existing
cache-usage/transient-tree, lock exclusivity and cancellation tests retain
their assertions; C01–C03 add native layout/permission observations. No
contradiction or ready-test change was identified.

E01/E02 use the existing standalone execution fixture, real queue constraints
and observed StateFS/runtime/catalog collaborators, matching the retained
execution tests. A managed service is never stripped of access authority to
enter this path; these controls do not qualify managed/native success.
E03/C01–C03 use the actual initialized managed SQLite catalog and native Linux
filesystem, retaining its immutable binding and ownership constraints.

## Complete Linux result

`issue173-full-engine-linux-residual-final-v1-20261211` passed 11823 events,
53 skips and no failures under UID1000; all 903 source inputs remained unchanged.
Its own profile covers 17512/18326 statements (95.5582232893%); all 31 packages
meet 95%. Prepare is 6386/6714 (95.1146857313%). No selected/native/Windows profile
was added. The approved Linux deficit is resolved; no further test expansion
is planned. Complete Windows qualification also passed: 11998 events, 57 skips,
no failures, unchanged inputs; 17355/18175 statements (95.4883081155%), prepare
6397/6728 (95.0802615933%), all 31 packages at least 95%. Its separate receipt is
`issue173-full-engine-windows-residual-final-v1-20261211`. Both skip inventories
match their ROP baselines exactly. Independent F13 cases continue.
