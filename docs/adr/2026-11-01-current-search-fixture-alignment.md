# Current search admission fixture alignment

## Decision 1: queue positive fixtures (OT18)

- Conversation date: 2026-11-01, Asia/Novosibirsk; exact message time unavailable.
- GitHub participant: @evilguest.
- Agent: Codex / GPT-5.
- Status: explicitly approved and applied to current positive branches only.

Question: seven current queue fixtures omit the now-required search snapshot,
so their tests stop before cancellation, finalization, session or planning checks.

Alternatives: weaken the admission gate; retain contradictory setup; or supply
literal current metadata only in the approved positive setup.

Decision: add revision-1 request metadata in `cancellationJournalFixture`,
`insertFinalizationLoadFixture`, `liquibaseSessionJobFixture`,
`planningIntentTestStoreForPurpose`, `newPlanningLaunchFixtureBeforeAdmission`,
`prebindingCompletionFixture` and `planningSuffixBoundaryFixture`. Retain every
failure/identity/cleanup/unchanged-data assertion. Historical branches,
intentionally unadmitted jobs and negative missing-snapshot cases are excluded.

Rationale: current work must satisfy the current admission contract without
retrofitting historical data or bypassing production guards. The historical
cancellation setup needs a separate decision and is not changed here.

## Decision 2: shared projection fixtures (OT19)

- Conversation date: 2026-11-01, Asia/Novosibirsk; exact message time unavailable.
- GitHub participant: @evilguest.
- Agent: Codex / GPT-5.
- Status: explicitly approved and applied.

Question: two approved OT10 projection tests stop in shared setup before their
own assertions, due to missing JSON or obsolete `/sqlrs/mnt/path1` projection.

Alternatives: weaken current validation; change test assertions; or update only
the two shared current-format setups.

Decision: supply revision-1 metadata to `projectionOwnerFixture` and obtain the
current `/sqlrs/view` projection in the completed-planning fixture. Keep later
journal facts, error injection, exact-copy reuse, cleanup and non-substitution
assertions unchanged. No historical records or production guards are modified.

Rationale: let existing requirements reach their intended boundaries while
preserving their independent observations and failure conditions.
