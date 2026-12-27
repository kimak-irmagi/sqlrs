# Additional cache handoff checks for #171-B

Approved on 25 December 2026 as an amendment to the [B programme](issue171-test-program-2026-12-13.md).
One list covers the work up to the next full measurement.

## Measurements

All 31 packages passed on each platform. A separate positive B11 control
passed against the same production sources and covered 36 additional queue
statements. The totals include that separate run.

| OS | Engine | prepare | prepare/queue |
| --- | --- | --- | --- |
| Windows | 18724/19747 · 94.8195% | 6719/7092 · 94.7406% | 4448/4811 · 92.4548% |
| Linux | 18882/19898 · 94.8940% | 6709/7078 · 94.7867% | 4448/4811 · 92.4548% |

The queue needs 123 more statements per platform for 95%. The gap in
`prepare` is 19 on Windows and 16 on Linux. All other packages passed.
The queue line report starts with `liquibase_cache_handoff.go` (103 lines),
`liquibase_unmaterialized_failure.go` (100) and `planning_read_journal.go`
(83). In `prepare` start with `execution.go` (92 and 88). Within B continue
with `liquibase_cache_handoff.go` (77), `manager.go` (72 and 75) and
`liquibase_normal_worker.go` (72). The first seven queue files contain
174 missed statements, an upper bound on gains there. BQ6 also covers
shared completion and cancellation checks beyond those seven files.

Count statements once per Go block with `-coverpkg=./... -covermode=count`.
Rank files by lines intersecting missed blocks. Keep platforms separate.
Exclude Docker qualification and race detection from the percentages.

## Test list

Start each group with a positive control. Prove that each requested read
or write was reached. Compare before and after through an independent SQLite
connection. Retry after repair where legitimate. Reuse existing evidence.

| Group | Requirement and expected result |
| --- | --- |
| BQ1 | B04, final and suffix handoff. Vary original session, generation, position, source, step binding and successor individually. Refuse missing cleanup proof, read and write errors, and contradictory COMMIT observations. Retries after successor progress preserve the original choice, timestamp and single successor. |
| BQ2 | B06, session without a created database. Check an owner change between inspection and write, existing attempt, invocation, restore, operation, readiness and capture records. Interrupt reads and each retirement write. After lost reply and reopen compare disposal authority, both absence records and original time. Retry has no physical cleanup effects. |
| BQ3 | B11, first launch classification. With a released or retained preview database verify agreement of job, plan, bindings, ordered tasks and operations. Check row and stream errors, unfinished operation, working history and selected outcome. Reading changes no journal and dispatches no work. |
| BQ4 | B08–B09, transferred and released history. Read original invocation, clone, successor and outcome with missing rows, read errors, identity and time mismatches. Refuse partial proof and renewed cleanup authority. |
| BQ5 | B04–B07, selected clone disposal. Check missing stop proof, changed selection, database or cancellation, failed writes and failed readback after COMMIT. Preserve first outcome, binding and independent owner data. |
| BQ6 | B05–B07, transaction completion. Check begin, read, write and settlement failures after a lost outcome reply. Observe late executor completion after outcome selection. No SQL replay or invented child result. |
| BW1 | A04/A07 and B03, state admission in `execution.go`. Check source loss, failed read after lock wait and task write refusal. On success a reference must be saved before unlocking. |
| BW2 | B03–B05, worker handoff. Check unavailable stop, session mismatch, missing marker, task list, binding and generation errors, lost absence proof and refused transfer. Verify that no successor DB starts and the selected state survives. |
| BW3 | B05–B06, service startup. Check a live worker, changed outcome between reads, unavailable job read, separate database and runner inspection errors, present directory and failed final cleanup check. Uncertainty preserves owners and recovery eligibility. |

## Boundaries and verification

Follow [section B](issue171-delivery-plan-2026-12-13.md).
Within each package prioritize missed lines. In shared files address only
handoff and state protection. Other planning and input parsing paths are
outside B. Use existing fault injection facilities. Where SQLite constraints
prevent a fixture, vary only the test observation and label the evidence
accordingly. Keep schema, production interfaces, existing tests and thresholds
unchanged. Execution continuation after interruption belongs to C.

Repeat full measurements with line reports on both systems. Aim for 100%,
with a minimum of 95% for the module and every package. Unreachable checks
receive no credit. A further iteration below the threshold needs user approval.

## Full run on 25 December 2026

All 31 engine packages passed on each platform with identical sources.
The run includes 11 BQ and three BW top-level tests. Counts are covered
statements over total statements.

| OS | Engine | prepare | prepare/queue |
| --- | --- | --- | --- |
| Windows | 18893/19747 · 95.6753% | 6749/7092 · 95.1636% | 4587/4811 · 95.3440% |
| Linux | 19052/19898 · 95.7483% | 6739/7078 · 95.2105% | 4588/4811 · 95.3648% |

Every measured package met the 95% threshold. The lowest values were
`internal/runtime` on Windows (95.1594%) and `internal/snapshot` on Linux
(95.0877%). Remaining gaps to 100% include branches in `execution.go`
and `queue/planning_read_journal.go`.

BQ2 separately exercises the decision on an observed owner inventory.
BQ1, BQ2, BQ4 and BQ6 also simulate contradictory driver responses.
These checks verify refusal on unreliable observations. Storage constraints
remain enabled. Separate container runs passed A10 and B03 on both systems,
as well as B12 transfer after each of three steps, failure before and after
transfer, and cancellation. Physical checks do not contribute to coverage.

## Requalification after PR #179 corrections on 26 December 2026

All 31 packages passed on both systems at `40e7b9e`. After one failure in
TestRunIdleTimeoutWaitsForInflightRequest on Windows, the complete group
of four packages passed on identical sources with unchanged options and
deadlines. The aggregate uses that successful group run.

| OS | Engine | prepare | prepare/queue | managedstore |
| --- | --- | --- | --- | --- |
| Windows | 18971/19837 · 95.6344% | 6777/7130 · 95.0491% | 4634/4860 · 95.3498% | 184/192 · 95.8333% |
| Linux | 19129/19988 · 95.7024% | 6766/7116 · 95.0815% | 4635/4860 · 95.3704% | 184/192 · 95.8333% |

Every measured package reached 95%. Both minima were in prepare. The three
changed packages passed go vet and a separate Linux race run of BG1–BG3
and BC1–BC3. [BC4 container checks](issue171-b-handoff-review-2026-12-25.md)
ran separately from the coverage measurement.
