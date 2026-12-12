# #174: capture reconciler reachability audit

Status as of 2026-11-29: the exact candidate below is approved and applied.
See the [decision record](../adr/2026-11-29-issue174-bounded-dead-code-removals.md).
The audit and overlay receipts below describe the pre-approval source; they are
not a fresh full qualification. Live declarations and imports remain unchanged.
This audit implements the approved coverage programme's requirement to distinguish
uncovered behavior from code with no current call path.

The frozen RF full Windows engine profile records zero executions for all 47
statements of `reconcilePlanningCapture` in
`backend/local-engine-go/internal/prepare/planning_capture_reconcile.go`.
Zero coverage alone is not the removal argument.

Repository-wide identifier search across Go and native source finds the function
declaration and its comment only. It is an unexported package function, is not a
method implementing an interface, and has no function-value assignment or call.
Search excludes immutable `coverage/` copies of prior source. The identifier
is absent from current architecture prose. The package compiles the function on
both supported OSes; this is not an OS-only exclusion.

Current normal planning instead calls `captureNormalPlanningDB` from
`observePlanNormalContainerLiquibase`. That path reads protected capture,
parses ordered metadata, selects retention versus verified disposal, persists
capture/result/completion, and disposes executor/input according to the existing
handoff design. Connected workflow and planning lifecycle matrices exercise
that actual path. This is not evidence that the helper's saved-plan reconciliation
behavior is implemented by the normal worker or that #170 recovery is complete.

The containing file also declares live contracts. `ErrPlanningCaptureUnavailable`
is used by the normal path; `planningCaptureReader` and `planningCaptureJournal`
are embedded by the normal worker capability interfaces. These declarations must
remain. Absence of a producer is not a reason to remove public journal consumers
or their schema checks.

If removal is approved under root AGENTS.md §6, the bounded change is to remove
only the unreferenced function and imports used solely by that function, retaining
the three declarations above and their live imports. Preserve every test, schema
guard, externally callable method and deferred recovery requirement. Alternatives
are retaining the dormant helper with honest zero coverage, or separately designing
and approving an actual recovery caller under #170; calling it solely from a new
test would not demonstrate a shipped workflow.

Review: checked declaration kind, current identifier references, active replacement
flow, live neighboring types, deferred recovery scope and the 47-statement weight.
No known P0–P2 issue in this bounded candidate. It cannot close the overall coverage
gap on its own and is not credited to coverage before a separately approved change
and a new full command. No approval request for this candidate is being inferred
from the prior RF fixture exception.

## Concrete candidate and review, 2026-11-26

The reviewable patch is `coverage/issue174-capture-reconciler-removal-candidate.patch`;
the exact replacement is `coverage/issue174-capture-reconciler-removal-candidate.go.txt`.
It removes only the unreferenced function and its comment (100 physical lines,
47 product statements). All imports are still used by the live declarations and
are retained. Original SHA-256: `64a6c347b422851321ffb956af0ff4736e11ade53f7b54b5edd4ac8dd180cfa7`;
replacement: `d301e4ea41063ec5f5e6c51147f2b04dc8cb483549471ecadf166c51189657aa`.

The replacement hash denotes canonical LF Go bytes. The preserved CRLF overlay
copy has raw SHA-256 `2b4fe7b379d8c8e9dff8a808c69183c191aac9dd7be70cc2b89d6ae05d7f3697`,
matching its original verification receipt. The 2026-11-29 application receipt
records both hashes and the explicit line-ending normalization; the candidate
and historical receipts were not rewritten.

A fresh identifier audit still finds only the declaration and its comment in
current Go sources. The candidate was compiled through an overlay, with the
public connected workflow and approved cold/fresh entropy refusal tests: 13 pass
on each OS, zero failures/skips. The independent candidate receipts are
`backend/local-engine-go/coverage/issue174-reconciler-candidate-2026-11-26-{windows|linux}-qualified-overlay-v1.*`.
The working Go file is unchanged; this is experimental candidate evidence, not
approval, native qualification or a new acceptance percentage. Existing tests
are not edited or removed. The review found no known P0–P2 issue.

This is outside the original three DTO-Marshal deletions and was explicitly
excluded from the owned-artifact IO approval. Root AGENTS.md §6 says:
“The resulting plan for the test coverage increase should be approved by the user”.
A separate decision is therefore required before applying this exact patch.
Independent already approved tests and frozen package measurements continue.
