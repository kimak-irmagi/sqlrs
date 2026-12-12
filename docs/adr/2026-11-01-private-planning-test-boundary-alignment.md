# Private planning test boundary alignment

## Decision 1: historical cancellation setup (OT20)

- Conversation date: 2026-11-01, Asia/Novosibirsk; exact message time unavailable.
- GitHub participant: @evilguest.
- Agent: Codex / GPT-5.
- Status: explicitly approved and applied.

Question: historical `terminalHistory` setup calls modern admission, which now
requires revision-1 metadata absent from the original record.

Alternatives: backfill current metadata; relax production validation; or seed
the original job, binding and source lease explicitly.

Decision: use transactional SQL only for this historical setup, preserving its
column values and `request_json=NULL`. Retain the same terminal transition,
migration expectations and negative controls. Current setup retains revision 1.

Rationale: test historical behavior with historical data, without changing the
history or current production admission rules.

## Decision 2: suffix cleanup setup (OT21)

- Conversation date: 2026-11-01, Asia/Novosibirsk; exact message time unavailable.
- GitHub participant: @evilguest.
- Agent: Codex / GPT-5.
- Status: explicitly approved and applied.

Question: `planningSuffixBoundaryFixture` uses individual retirement of private
executor/output files, contradicting the approved atomic protocol.

Alternatives: weaken private guards; retain contradictory setup; or update only
the cleanup block.

Decision: save `plan_saved` with the actual saved plan digest, atomically retire
private capture, then retire protected input separately, using valid UTC times.
Keep exact IDs, transaction failures, two reopens and plan-only refusal intact.

Rationale: reach existing suffix requirements through the actual current
ownership protocol, without manufacturing absence or bypassing SQL guards.

## Decision 3: coordinator failure matrix (OT22)

- Conversation date: 2026-11-01, Asia/Novosibirsk; exact message time unavailable.
- GitHub participant: @evilguest.
- Agent: Codex / GPT-5.
- Status: explicitly approved and applied.

Question: eight executor/stdout/stderr/manifest refusal/lost-reply cases in
`TestSavedPlanningCoordinatorRecoversCompletionBoundaries` refer to writes that
private/v2 replaces with atomic retirement.

Alternatives: retain fictitious writes; weaken production; or map the tests to
actual durable boundaries.

Decision: replace these eight cases with disposal-intent refusal/committed-reply
loss and atomic-retirement refusal/committed-reply loss. Successful calls still
use real SQLite. Keep separate input and clone-release boundaries, all other
cases, two reopens, immutable results/decisions and the prohibition on new SQL.

Rationale: test crash/recovery at real commit points, not fictional per-file
operations. No public API, schema or physical/replay authority changes.
