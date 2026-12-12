# #174: approved failure after saved publication disposal

Status: approved on 2026-11-18: «Утверждаю PF01–PF03». Implemented and qualified under root AGENTS.md §§2/6. No old test change, product seam, schema,
protocol, recovery dispatch or source removal is proposed.

## Requirement audit and proposed clarification

The final [NW07–NW09 report](issue174-continuation-evidence-2026-11-18.json) ranks
disposal journal first on both OSes at 457 zero-hit block-intersected source lines /
200 missing statements; worker is second at 446 / 330. These line intersections
are not executable-line coverage. Target `queue/completion_session_disposal_journal.go`, focusing
on the existing queue API contract when a saved `final_published` physical reason
precedes a selected job failure. QP covered publication and QF covered fresh
`selected_failure`; their combination remains a distinct authority boundary.

The current consumer comments require preserving the original physical reason
and validating its complete state/execution provenance while the current immutable
job outcome is failure. This is not permission to rewrite that reason to failure,
claim job success, replay a child or turn on cache/nonstart/unknown recovery.
The [normal storage boundary](issue89-normal-path-storage-extraction.md), §6,
retains ordinary failure/cleanup consumers and exact-connection settlement.

As part of this proposal, explicitly document the following existing requirement
in the current issue174 quality/iteration documents: an existing publication
disposal remains bound to its original state/runtime/time, while subsequent
selected failure is independently retained as the job outcome. Logical retirement
preserves already published child resolutions and all original state bindings.
This qualifies existing queue APIs; it does not add a new worker call path.
QP's refusal of a new publication save after failure remains unchanged: PF uses
`SaveLiquibaseSessionFailureDisposal` with an already saved publication reason,
not `SaveLiquibaseSessionPublishedDisposal` after failure.
The retained physical-reason/provenance branches have this storage requirement
and are not proposed for deletion merely because they are unhit in current tests.

## Final approved tests

| ID / test | Cases and required observations |
| --- | --- |
| PF01 — `TestIssue174FailureAfterPublishedDisposalAuthority` | Use the actual complete planning/three-publication/stop fixture, save publication disposal, then select ordinary immutable failure. Saving failure disposal and repeating preserve original `final_published` reason, state/runtime identity, first timestamp, capture locators and complete inventory. Wrong failure intent/session/generation and unreadable original publication/provenance refuse without row changes. Positive controls reach the original-publication proof and complete state-provenance read before each injected refusal. No fabricated old histories or direct private-helper tests. |
| PF02 — `TestIssue174FailureAfterPublishedDisposalRetirement` | With that exact history, retire the real owned access operation and perform DB absence, runner/capture absence and selected-failure logical retirement in order. Refusal/cancellation/stale owner cannot advance later phases; a valid control remains reachable. Preserve all published child resolutions and original state/execution rows, selected failure, unrelated jobs/planning history, first timestamps and confirmed pruning. Repeating completed logical retirement performs no new native probe and invents no terminal success. Verifier doubles qualify identity/order only. |
| PF03 — `TestIssue174FailureAfterPublishedDisposalSettlement` | Fault the effectful logical-retirement writer with real SQLite statement ABORT, COMMIT BUSY, committed-but-lost reply, unreadable and contradictory full readback. Arm the commit fault after preliminary read transactions at the reached verifier boundary. Independently compare full committed inventories, original publication/failure/provenance bindings and exact linked evidence; preserve uncertainty and original commit cause when settlement cannot prove the outcome. No repeated destructive verifier to settle a reply. |

Reuse coordinated initializers, current queue/access writers, existing actual
SQLite forwarding fault drivers and an independent peer. Keep guards and FKs
enabled. Review current QF/QP and handoff assertions for contradictions before
coding. If any required case needs a new protocol/seam or a deferred recovery
producer, stop it for separate design; do not manufacture a happy path.

Draft review found no P0–P2 issue: queue/API scope, explicit missing requirement
clarification, original authority vs current outcome, full-state settlement and
native limits are stated. After approval, run full prepare/queue on Windows/Linux,
freeze source hashes/events/per-line profiles, re-rank and seek another approval
below 95%. Do not union OS/old/new/focused/native profiles or infer whole-engine
coverage. Native-success NW05/NW06, CLI CN05.1/#173 and prior gates remain open.

## Implementation and measured results

PF01–PF03 are implemented in one new queue test file. Existing QF/QP and handoff
assertions have no contradiction; all 1120 prior Go/build inputs are unchanged.
The real three-publication fixture saves publication disposal before selecting
failure. Complete inventories preserve original authority/time/runtime, published
resolutions, immutable state/execution/evidence, current failure and unrelated
planning/job history. No new logical-disposal evidence is invented for already
published children. Existing evidence checksums and FK integrity are verified.
Metadata verifiers qualify identity/order only; no worker path or native proof
was added. Both focused development runs pass.

| Full prepare/queue | Windows | Linux |
| --- | ---: | ---: |
| Pass / fail / skip events | 1642 / 0 / 24 | 1647 / 0 / 22 |
| New PF events | 19 / 0 / 0 | 19 / 0 / 0 |
| prepare statements | 4848/5842 = 82.9853% | 4838/5828 = 83.0130% |
| queue statements | 2656/4136 = 64.2166% | 2656/4136 = 64.2166% |

Queue adds 17 statements at the same denominator. Disposal journal falls from
457 zero-hit block-intersected source lines / 200 missing statements to 418 / 185.
Worker is now first at 446 / 330, finalization journal third at 402 / 191.
Source-block line intersections are not executable-line coverage. The unchanged
Linux prepare package varies by one covered statement from the previous run;
this is not attributed to the new queue tests. No profile/OS union or whole-engine
coverage is inferred.

The [report](issue174-published-failure-evidence-2026-11-18.json) and
[archive](issue174-published-failure-evidence-2026-11-18.zip) retain 1121 build-input
hashes, complete logs/profiles, detailed blocks and both development runs.
Archive SHA-256: `10F3AD38B86A65CA8E117B01A76E3BCD1721A0B35AA61B91126FAEE8F0FDC420`.
Coverage remains below 95%; #174/roadmap and earlier CLI/native gates remain open.
The [NW10–NW12 proposal](issue174-publication-boundary-iteration-2026-11-18.md)
requires a new approval before implementation.
