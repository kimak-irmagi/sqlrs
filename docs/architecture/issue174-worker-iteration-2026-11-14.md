# #174: proposed worker coverage iteration

Status: approved on 2026-11-15 by “Утверждаю J01 и NW01–NW03”; implemented and measured.
See the [results](issue174-quality-program-2026-11-14.md#approved-j01-and-nw01nw03-results-2026-11-15). The completed T01/QD01–QD04
iteration is recorded in [the quality programme](issue174-quality-program-2026-11-14.md).
The approval covers the test list, existing J01 test change and this bounded
coverage iteration under root AGENTS.md §§2/4/6. It does not promise 95%.

## Ranking and requirement audit

The fresh affected-package profile ranks `liquibase_normal_worker.go` first:
709 source lines intersecting zero-hit blocks / 521 missing statements on
both Windows and Linux. Next is `queue/completion_session_disposal_journal.go`: 670 / 297,
down from 771 / 385. These are block-intersected source lines, not an executable
line percentage. Full profiles and exact coordinates accompany the iteration
evidence. Both platforms have the same ranking for these two files.

The worker is reachable through the current normal container coordinator.
Its uncovered absence adapters, ordinary failure/cancellation finishers and
resource disposal sequence implement the retained
[normal-path storage boundary](issue89-normal-path-storage-extraction.md),
especially points 6–8. They are requirements worth testing, not dead code.
Start there; defer broader launch/publication matrices until a later measurement.
Do not add #170 replay, #171 lifecycle dispatch, #172 driver behavior or #173
search decoding. No public interface, schema, product hook or source removal
is proposed.

The separate existing Linux prepare failure is an ambient-WSL fixture problem:
`TestExecuteLiquibaseStepRunError` expects `C:\Java`, while `mapLiquibaseEnv`
correctly maps that path for a Linux executable in WSL. Existing path tests
explicitly require both passthrough and WSL mapping. Preserve both contracts.

## Final proposed test list

| ID / tests | Cases and required observations |
| --- | --- |
| J01 — existing `TestExecuteLiquibaseStepRunError`; new `TestIssue174LiquibaseRunErrorWSLMapping` | Make the existing passthrough/error case explicitly non-WSL through the existing `setWSLForTest` fixture; retain its exact input, one invocation, unchanged JAVA_HOME and execution-error checks. Add a separate WSL/Linux-executable case using the existing path-command double: exact mapped JAVA_HOME, one runner call, same public execution-error classification. Preserve existing Windows-executable passthrough and Linux-executable mapping tests. No product change or relaxed expected value. |
| NW01 — `TestIssue174NormalAbsenceAuthority` | Valid planning and session DB tuples; wrong clone, DB, session identity and runner separately; exact DB-before-runner probe ordering; refusal at each probe. Wrong authority reaches no runtime probe; original errors remain distinguishable. Cover the real `normalLiquibaseAbsence` adapter, not a duplicate implementation. |
| NW02 — `TestIssue174NormalDisposalOrdering` | Valid owned operation and stopped-session control; separately refuse operation retirement, DB stop, DB-absence journaling, runner removal, capture retirement and fresh final absence. Exact saved IDs and order must hold. No later native/journal/file action after refusal; no replay/fallback allocation. Protected input/helper/runtime files survive until fresh DB+runner absence, then owned local cleanup completes. Preserve missing-helper idempotence and propagate actual owned cleanup errors. |
| NW03 — `TestIssue174NormalFailureCancellationFinish` | Separate known-child-failure and accepted-cancellation controls. Check intent/stop/read/saved-disposal/physical-cleanup/child-retirement/finalization order and stop at each refused boundary. A missing or unreadable stopped session grants no cleanup. Cancellation cleanup uses its bounded independent context; it does not turn an unknown launch into a known result. Preserve selected outcome and original error classification; no successful terminal handoff before prerequisites, no second SQL application or instance allocation. |

Every variant is an explicit subtest/observation. Reuse existing capability
interfaces, test driver/WSL helpers and owned filesystem/access fixtures.
Journal/runtime observing doubles qualify worker call order only; they do not
qualify SQL durability or native absence. The real SQLite QD suite remains the
separate persistence control. Never accept a synthetic journal as a substitute
for its durable results. A new product seam or protocol would need separate
design approval; stop that case rather than expand this batch.

## Review and verification

Draft review found no P0–P2 specification issue: correct source ranking,
requirement-backed cases, explicit observation limits, existing-test permission
and separate WSL contracts. Before building tests, compare existing coordinator,
planning handoff, path mapping and QD assertions; raise any actual contradiction.

Run the complete affected prepare/queue packages on Windows and Linux, plus the
full CLI if its sources change. Freeze source/test hashes first, retain failed
and skipped events and obtain per-line profiles. No focused/profile/OS union.
Re-rank remaining gaps after measurement; request another iteration if targets
remain unmet. The CLI Linux app gap, CN05.1/#173 and previous ordinary/native
engine failures stay open. Reviewable delivery should remain split between CLI
restoration/evidence and bounded engine coverage batches.
