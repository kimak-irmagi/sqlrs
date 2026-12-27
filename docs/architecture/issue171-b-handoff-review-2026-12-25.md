# Cache handoff review for PR #179

25 December 2026, commit `79bec96`. Proposed amendment to
[section B](issue171-delivery-plan-2026-12-13.md).

## Two P1 findings

1. In `liquibase_cache_handoff.go`, physical cleanup has completed when
   `disposeNormalLiquibaseSessionResources` returns successfully. A failure
   or cancellation accepted before transfer commit leads the handlers in
   `liquibase_normal_worker.go` to repeat cleanup. The second container
   removal fails and leaves the selection active.
2. An accepted cancellation after transfer commit and before successor DB
   creation is stored separately from `LoadFinalization`. If startup fails,
   the cancellation handler targets the closed predecessor attempt. The
   successor remains planned.

All three cases reproduced on Windows and Linux with separate B05 checks using the
normal worker, two jobs, SQLite and simulated external effects. Each left
`recovery_required`. The checks are outside the PR commit. Hold merge.

## Approved change

- Under continuous job ownership distinguish completed cleanup from
  committed transfer. After complete cleanup but before transfer, recheck
  outcome, active selection and absence. Finish logical failure or
  cancellation without further removal. Partial cleanup and ambiguous
  commit require exact reconciliation before proceeding.
- After transfer, read accepted cancellation separately with a bounded
  cleanup context before DB creation. Keep existing final-step completion.
  For a planned successor add a narrow queue operation under the persisted
  cancellation. Verify the same request, no other outcome, exact transferred
  successor and B06 conditions. Inspect both containers and the directory
  outside SQL. Recheck all owners. Atomically record absence, release the
  clone and retire the session. Reconcile all records and first timestamps
  on lost reply. Then use ordinary cancellation completion. Preserve the
  transferred disposition.
- Never substitute a failure for cancellation. Missing proof, a present
  resource or a started operation preserves the owners for recovery.
  API, CLI and part C restart rules stay unchanged.

## Tests

- BC1. Failure and cancellation after physical cleanup before transfer.
  Each resource is removed once. No successor exists. Terminal completion
  releases the selection and preserves independent donor data.
- BC2. Cancellation after transfer before startup for final and suffix
  cases. No new DB or SQL. Preserve the child result and historical
  disposition across two reopens.
- BC3. Unavailable inspection, present resource, owner change, stale request,
  refused writes and lost COMMIT response. Incomplete proof prevents release.
  Successful retry preserves time and performs no repeated physical cleanup.
- BC4. Exercise all three reproductions with PostgreSQL and Liquibase on
  Windows and Linux. Check data and containers before fallback cleanup.

## Schema amendment for BC2 and BC3

BC1–BC4 were approved. The initial compatibility assessment was incorrect.
BC3 and the suffix case of BC2 hit SQLite error 1811 on planned to retired.
Four prepare_liquibase_sessions triggers require a recorded failure even
after proven absence. The amendment was approved on 25 December 2026.

Add a separate basis only for this transition in the cursor, db_phase,
retirement and runner_phase guards. Preserve shared conditions and the
failure path. Require a persisted cancellation of the running ordinary job,
matching binding, no selected outcome, transfer to this exact successor in
the same job, a released clone without DB identity and proven_nonstart with
session_uninvoked, both absence times and the retirement time. Reject starts,
attempts, restores, operations and incomplete proof. The queue checks original
facts and request time before and after inspection, during writes and on lost
reply. Ordinary cancellation completion follows retirement. Never record a
synthetic failure.

Keep the frozen #89 catalog, checksums and extraction test. Apply a separate
four-definition delta in the startup transaction to the exact prior catalog,
including fresh and released installations. Verify full catalog and markers
before and after. Preserve all rows, tables and foreign keys. Refuse mixed or
altered catalogs before writes. Reopening the new catalog verifies only.
Update only niExpected in managedstore/main_path_installation_test.go with
four independent digest overrides on the original expectations.

- BG1. Fresh install, upgrade with saved jobs, two reopens, unchanged rows
  and unrelated definitions.
- BG2. Mixed catalog, altered trigger, read/write faults, rollback and
  reopen after an uncertain COMMIT response.
- BG3. Direct SQLite refusals for missing cancellation, wrong session,
  incomplete proof and started work. Positive BC2/BC3 and existing B06 failure.

Repeat review covered existing installations and independent expectations.
No known outstanding P0–P2 findings in the plan.

## Verification before the schema update

Before the fix, five out of six combinations of step and intervention
left the job in recovery_required. After the BC1 fix both pre-transfer
cases passed on Windows and Linux with PostgreSQL 17 and Liquibase.
The tests checked donor data and temporary container absence before
fallback cleanup. Post-transfer cancellation at the last step passed
with simulated external effects. For a suffix, the schema still blocks
BC2 and BC3. The corresponding native BC4 run remains outstanding.

## Verification after the update

BG1–BG3 and BC1–BC3 passed on Windows. The upgrade preserved all rows
and changed exactly four definitions. Tests covered two reopens, rollback,
lost COMMIT response and refusal on incomplete absence evidence. All six
combinations of step and intervention reached the intended outcome.

## Final verification on 26 December

All three BC4 cases passed with PostgreSQL 17 and Liquibase on both platforms.
Pre-transfer cancellation on Windows required a retry after a Docker
registry timeout. The checks verified the original SQL result, no replay,
donor data and container inventory before fallback cleanup. Repeat review
found no outstanding violation in either P1 scenario.

[Full measurements](issue171-b-coverage-2026-12-25.md) cover commit
`40e7b9e`. Continuation after restart remains in part C.
