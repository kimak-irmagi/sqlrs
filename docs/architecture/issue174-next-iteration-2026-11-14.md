# #174: proposed next bounded iteration

Status: approved by the user's “да” on 2026-11-14; implemented and measured.
Results are in the [quality programme](issue174-quality-program-2026-11-14.md#approved-t01-and-qd01qd04-results).
This follows the completed
[fixture adaptation](issue174-quality-program-2026-11-14.md#approved-adaptation-results).
Its full suites remain red; the CN05.1 dependency, engine idle/JAVA_HOME/native
IPv6 failures and Linux app's four-statement minimum gap remain open.

## Scope and ordering

First stabilize the demonstrated existing Windows TTY test without changing
product behavior. Then address the engine's largest uncovered source file:
`internal/prepare/queue/completion_session_disposal_journal.go`, with 771
zero-hit block-intersected lines / 385 missing statements on both OSes in the
current engine baseline. Start with its reachable disposal/retirement consumers,
not the obsolete source coordinates in historical CP inventories.

The current production caller is
`disposeNormalLiquibaseSessionResources` in `liquibase_normal_worker.go`:
saved disposal -> remove exact DB -> record verified DB absence -> remove exact
runner -> retire private captures. Requirements come from
[normal-path storage extraction](issue89-normal-path-storage-extraction.md),
its [approved tests](issue89-normal-path-storage-tests.md) and the retained
[coverage programme](liquibase-coverage-remediation-2026-10-19.md).
Exercise this existing contract; do not add the deferred #171 lifecycle or
#170 recovery dispatcher, change schema, replay SQL or implement #173.

## Final proposed test list

| ID / test | Cases and observable requirements |
| --- | --- |
| T01 — existing `TestSourceSyncTTYProgressUsesDelayedSpinnerAndClears` | Replace the fixed 8ms sleep with bounded observation of the first real upload frame in its owned file, then complete and verify cleanup. Keep upload text, carriage-return and no-ANSI assertions. Retain `TestSourceSyncSpinnerCanStopBeforeDelayAndStopAgain` as the no-frame-before-delay control. Use a finite deadline as a failure bound, not a longer arbitrary sleep or production timer hook. |
| QD01 — `TestIssue174DisposalDBAbsenceAuthority` | Valid stopped-session/disposal control; separately missing intent, wrong session/runner/DB tuple, stale generation and contradictory stop/owner evidence. Verify authority before the absence verifier: invalid cases call it zero times and preserve rows/capture slots. A valid case calls it once with the exact persisted clone/DB identity. |
| QD02 — `TestIssue174DisposalDBAbsenceIdempotence` | Verifier refusal; cancellation after observation; first successful recording; repeat recording with a later timestamp. Preserve the original error/cancellation, avoid a partial absence stamp, preserve the first committed observation time and do not mark clone release or terminal job success. Verify visibility through an independent connection. |
| QD03 — `TestIssue174PrivateCaptureRetirementProtocol` | Refuse before DB absence without invoking the runner verifier; propagate runner-absence refusal; successful retirement of multiple outstanding slots; repeat retirement; preserve a pre-existing published-prune confirmation and invocation history. Observe atomic runner/capture confirmation and slot removal, with the unresolved final outcome unchanged. A stale owner/disposal fixture must refuse before verification and preserve unrelated data. |
| QD04 — `TestIssue174DisposalTransactionSettlement` | Real SQLite statement refusal/rollback; actual COMMIT followed by a lost-reply fault; refusal before durable commit; unreadable or contradictory settlement evidence. Check complete logical old/new inventories through an independent reader. Report the existing uncertainty category for unknown state; never infer commit from a partial read, return synthetic native success or retry destructive cleanup to settle SQL. |

Every listed variant is a separate subtest/observation, not a promised coverage
gain. Queue tests use owned real SQLite fixtures and the existing absence-verifier
interfaces; verifier doubles qualify queue authority/order only. They do not
replace real Docker or claim native resource absence. Faults must forward actual
SQLite operations using existing test-driver infrastructure. If an essential
case requires a new production seam or a changed protocol, stop it for a separate
design rather than silently enlarging this approval.

## Existing controls, analysis-only work and review

Retain `TestMainPathCapturePruneConfirmation`,
`TestMainPathCapturePruneFirstInvocation`, `TestMainPathCapturePruneRollback`
and the working-instance handoff tests. Their prune/handoff observations are not
new disposal/retirement coverage gains. Before writing additions, compare their
exact assertions and current fixtures; present any contradiction to the user.

No current production caller of `SaveLiquibaseSessionPublishedDisposal` was found
by repository-wide search. This is analysis evidence only: an absent caller does
not override its retained design requirements or authorize deletion. Audit the
method and dependent readers against #171 and current finalization callers;
do not call it only to color lines or budget a denominator reduction.

The largest remaining CLI file, `init.go` (Linux 165 zero-hit lines / 71 missing
statements), also retains Windows/Darwin-only and unresolved guards. Preserve
those classifications and re-audit actual callers before proposing executable
cases. Do not fabricate filesystem-root markers, serialization failures or
cross-platform predicates to force the Linux app above 95%.

Draft review found no P0–P2 specification issue: the plan preserves real SQL
durability evidence, owns fixtures, names controls, keeps uncertainty explicit
and limits native claims. T01's existing-test change requires explicit approval;
QD01–QD04 require test-list/iteration approval under root `AGENTS.md` §§2/4/6.

After approval: write tests first, implement only fixes to these existing
requirements if exposed, then remeasure full affected CLI/queue/prepare packages
on Windows/Linux with source hashes, per-line reports, skips and original
failures. Do not union focused/native/root results into acceptance. If coverage
remains below target, present the fresh ranking and obtain the next iteration's
approval. The roadmap and #174 remain open until their actual acceptance gates.
