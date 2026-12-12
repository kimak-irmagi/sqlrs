# Allow the approved expanded Windows coverage suites to finish

- Conversation date: 2026-12-12, Asia/Novosibirsk; exact approval-message timestamp unavailable.
- User: @evilguest (GitHub ID 41718235).
- Agent: Codex / GPT-6.
- Authority: execution of the approved F15 full qualification and #173 closure; the complete qualified Windows command already uses a bounded forty-minute package allowance.
- Status: CI execution allowance; functional tests and their own deadlines are unchanged; current-head CI remains required.

## Evidence and question

The isolated queue job in run 48941488103 still reached the umbrella twenty-minute
package timer while a current case had run for less than a second. No individual
test assertion failed. Prepare completed successfully. The qualified local queue
command passed in 1014.197 seconds; the same interrupted case began at 542.237
seconds in that full receipt. The hosted runner therefore needs more aggregate
suite time even after package isolation. This is not a new product performance
acceptance budget and not a passed result inferred from partial coverage.

## Alternatives

1. Keep the old allowance and repeatedly retry an incomplete suite.
2. Drop cases, replace durable fixtures or change their oracles: violates the
   approved test programme and is rejected.
3. Partition individual tests: adds selection bookkeeping and loses one complete
   package invocation without addressing the actual suite allowance.
4. Retain the isolated workers and use the same bounded forty-minute package
   allowance as the successful full qualification for prepare/queue.

## Decision and rationale

Choose option 4 as an execution-resource adjustment for the approved enlarged
programme. Only the two isolated Windows heavy jobs change to forty minutes.
The ordinary Windows slow group retains twenty minutes; other groups retain ten.
Every existing test, individual cancellation/deadline assertion, real SQLite
fixture, package selection and 95% gate is unchanged. No Go source changes.

This supersedes only the twenty-minute aggregate allowance for the enlarged
prepare/queue suites in the September fixture ADR and the initial December
isolation record. Their durability, fixture and exact-partition decisions remain
accepted. The previous incomplete CI runs remain failed and cannot supply a
complete coverage result. Review found no remaining P0–P2 in this narrow
configuration change; the complete current-head run must prove completion.
