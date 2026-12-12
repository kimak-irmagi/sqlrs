# #174: review of two new repeat expectations

Status: unnecessary approval request withdrawn. These unfinished draft tests
are being completed under the already approved coverage programme. No new
producer contract or change to existing or ready test assertions is approved
or required by this review.

## Findings

The development command
`issue174-programme-2026-11-25-repeat-matrix-v1` found two incorrect generalizations
in the new `issue174_lifecycle_repeat_matrix_test.go`. The original lifecycle
controls and refusal matrices passed. This is not evidence of two product bugs.

1. **RequestLiquibaseSessionExec:** the new test expects successful idempotent
   authorization. The current writer accepts only `planned`, then atomically
   changes invocation and attempt to `exec_requested`. A repeated request is
   rejected. This preserves the separation between a persisted start permission
   and authority to repeat native SQL. The new assertion must require refusal,
   zero result and an unchanged complete independent inventory; the scenario
   stays in the test list. No native retry or second attempt is added.
2. **RecordPlanningDBRetention:** the new test expects the same evidence ID and
   no row changes. The existing API records a freshly verified, append-only,
   attempt-scoped observation before ownership completion. It does not select
   the retained ownership row. Repeating it before completion produces another
   observation. The exact retained evidence is subsequently pinned by
   CompleteRetainedPlanning; existing pinned authority must remain immutable.
   The new assertion must require one fresh observation with a larger evidence
   ID, exact scope/facts/checksum/generation/time, one trusted observation call,
   unchanged original rows and no ownership/task/clone transition. Refused reads
   and DML must still leave the full inventory unchanged.

Evidence: `liquibase_invocation_journal.go` RequestLiquibaseSessionExec;
`planning_db_handoff_journal.go` RecordPlanningDBRetention; approved
[handoff schema §§2–3](issue89-planning-db-handoff-schema.md); normal-path
separation of execution permission from SQL replay. Existing test assertions
remain unchanged. The contradiction is in the new expectations, not an approved
change of either producer contract.

## Recommended bounded correction

- Keep both scenarios. Correct only the new repeat expectations described above.
- Preserve all existing assertions and all other new refusal/atomicity checks.
- Treat request-exec repetition as a negative permission control, not a successful
  repeated-writer control; its eligible first-write matrix remains unchanged.
- Treat retention repetition as a fresh observation and retain its read/statement
  refusal matrix, requiring rollback of that new fact on refusal.
- Change no product implementation, schema, dispatcher, replay or cleanup policy.

Alternative: preserve the two new expectations and separately design producer
changes before implementation. That would extend the current task and could
weaken the separation between request persistence and native execution permission.

Review checked API input/state boundaries, documented fact versus ownership
semantics, append-only evidence, native-retry limits, original rows and independent
inventories. No known P0–P2 finding remains in the bounded correction. The
earlier claim that AGENTS.md §4 required another decision was an overbroad
interpretation: it protects ready tests from alteration during implementation;
these were unfinished new draft oracles implementing already approved contracts.
The separate approval question is withdrawn, not treated as user approval.
