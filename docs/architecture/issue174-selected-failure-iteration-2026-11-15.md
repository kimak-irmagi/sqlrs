# #174: proposed selected-failure journal tests

Status: approved on 2026-11-15 by “Утверждаю QF01–QF04”; implemented and measured.
See the [QF results](issue174-quality-program-2026-11-14.md#approved-qf01qf04-results-2026-11-15).
This is the separately approved bounded iteration after J01/NW01–NW03 under root AGENTS.md §§2/6.
No existing test change, public interface, schema, product seam or source
removal is proposed. It does not promise 95% in one batch.

## Source and requirements

Use the fresh profiles in [worker evidence](issue174-worker-evidence-2026-11-15.json)
to rank files: on both platforms the disposal journal is first with 670 zero-hit
block-intersected source lines / 297 missing statements; worker is now second
with 591 / 439. These are block-intersected lines, not an executable-line rate.
The target is `queue/completion_session_disposal_journal.go`, specifically the
selected-failure owner/authority branches consumed by
`finishNormalLiquibaseFailure` through `SaveLiquibaseSessionFailureDisposal` and
`DiscardSelectedLiquibaseFailureSession`. Requirements come from the retained
[normal-path storage boundary](issue89-normal-path-storage-extraction.md),
points 6–8, and the existing immutable-intent/stop-chain contracts. These are
current ordinary failure consumers, not a recovery dispatcher.

## Final proposed test list

| ID / test | Cases and observable requirements |
| --- | --- |
| QF01 — `TestIssue174SelectedFailureOwnerAuthority` | Real admitted session with a recorded unsuccessful child and selected immutable job failure. Complete consistent owner read is effect-free. Wrong job/digest/canonical intent and unavailable begin/query/row-stream/commit return zero owner authority; cancellation remains distinguishable. Preserve all rows; do not disclose private row bytes in safe error categories. Positive controls must reach each observed read. |
| QF02 — `TestIssue174SelectedFailureDisposalAuthority` | Save exact disposal and capture intents only after the valid stopped-owner chain; refuse missing/contradictory stop evidence, stale generation and foreign runner/clone/intent without writes. A valid save and later repeat preserve original authority, targets, timestamps, child outcome and protection. Use the ordinary `selected_failure` family; do not manufacture historical cache/nonstart/unknown-discard histories to color lines. |
| QF03 — `TestIssue174SelectedFailureRetirement` | Execute the ordinary saved-intent -> verified DB absence -> verified runner/capture absence -> selected-failure logical retirement sequence. Test refusal/cancellation at verifier boundaries and stale owner rechecks before verification. Capture retirement alone leaves SQL unresolved; subsequent logical retirement changes only the exact session/clone/children and required checksummed evidence, preserving the chosen failure, task/lease/source history and replay budget. Repeat completed logical retirement preserves rows and performs no new native probe. No fake absence proof or SQL repetition. |
| QF04 — `TestIssue174SelectedFailureSettlement` | Save-disposal and logical-retirement writers: real SQLite statement ABORT/rollback, COMMIT BUSY, actual COMMIT followed by lost response, unreadable and contradictory full settlement. An independent connection checks the entire required old/new inventory and exact immutable owner/stop/evidence bindings. Partial reads never prove success; unknown state retains the existing uncertainty category and original commit cause. No repeated destructive verifier to settle a failed SQL reply. |

Each variant is a separate subtest/observation. Build fixtures through the
current initializer and exported normal writers. Reuse the actual SQLite
forwarding test drivers and owned independent reader; keep guards/FKs active.
Verifier doubles qualify metadata authority/order, not Docker absence. Retain
the QD, planning-transfer failure, prune and working-handoff controls unchanged.
Do not import #170 recovery, #171 dispatch, #172 driver matrices or #173 decoding.

Draft review found no P0–P2 issue: ordinary reachable consumers, full readback,
independent durability evidence and bounded scope. After approval, compare
existing assertions for contradictions before building tests. If a required
case needs a new product protocol/seam, stop that case for separate design.
Run full prepare/queue on both OSes with frozen source hashes, per-line profiles,
failures and skips; do not union scopes. Re-rank and request another iteration
if the target remains unmet. CLI CN05.1/#173 and prior native failures stay open.
