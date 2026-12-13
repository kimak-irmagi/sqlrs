# #174: preserve an authoritatively reconciled COMMIT through cleanup

Status: regression corrected under the approved BP12/BP14/BP15 and T02/RA05
requirements. Existing tests and assertions are unchanged. Full qualification
on the corrected source remains required.

## Finding and correction

After a lost ordinary COMMIT reply, complete matching readback already establishes
the committed effect. The ordinary and protected `matched-rollback` cases retained
by RA05 require success even if subsequent read-transaction cleanup fails. The
panic integration marked only directly acknowledged COMMIT as established. A
later readback rollback panic therefore returned interruption; a cleanup probe
panic could escape as a business panic, revoking an already confirmed result.

Record `committed` after complete matching readback with no read error and no
independent interruption. Later rollback/probe/close work is cleanup. The generic
driver adapter still quarantines the physical target and records the interruption;
the owning helper preserves the established result and clears the secondary
payload instead of rethrowing it. No SQL-text exception is added to the adapter.

The independent record must be checked before establishing success. A callback
that suppresses a read panic and falsely returns a match remains interrupted;
finalization rethrows the original business panic after exact retirement. Native
COMMIT panic remains unknown, including after a real native commit, and cannot
authorize settlement on the interrupted owner.

The source audit found thirteen production `f.commit` calls. Each returns after
the helper, with only one additional local result-field assignment at one site;
none performs further business SQL. The audit is static evidence, not execution.

## Existing requirement families exercised

`TestIssue174ProtectedReconciledCommitCleanupPanic` uses the real cancellation
writer, real SQLite COMMIT, ordinary lost reply and independent peer inventory:

- successful full-readback control;
- panic before and after the real readback rollback;
- panic before and after the subsequent native empty-BEGIN cleanup probe.

Every fault must reach exactly once. The result remains the exact original
cancellation tuple, with one real commit, unrelated history unchanged, zero
borrowers in use, one physical retirement and a configured replacement. The
positive control retains its healthy physical connection.

`TestIssue174FinalizationReconciliationSuppressedPanic` exercises BP12 with a
successful readback control and a deliberately suppressed, safely redacted read
panic. Independent state must prevent false success; a subsequent query observes
one real committed row without authorizing the interrupted request.

The first reproduction passed its control and failed all four cleanup cases.
The suppressed-read control then exposed a missing independent-record guard in
the initial correction. The final targeted command passed 51 events without
failures/skips, including both existing settlement configurations and the prior
panic/cleanup/precedence tests. No focused percentage qualifies the module.

Raw evidence is retained under `coverage/issue174-reconciled-cleanup-*20261213*`,
`coverage/issue174-reconciliation-record-*20261213*` and
`coverage/issue174-commit-tail-audit-20261213.json`. The earlier Linux v2 full
command was explicitly interrupted before source edits and receives no credit.
Windows/Linux full, native/race and current-head CI checks must use the final source.

Review checked confirmed versus unknown outcomes, suppressed errors, exact
retirement, no replay, unchanged field validation and the no-business-SQL tail
invariant. This correction adds no recovery authority, schema, public interface,
driver dependency or new product seam. RF ownership and the separate pending
macOS test amendment remain unchanged.
