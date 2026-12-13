# #174: approved removals, 2026-11-29

Status: both exact candidates are approved and applied. Full Windows v13 passed;
the approved T/J/P and SB continuations are integrated as combined v15. Complete
engine qualification is in progress. The first combined Windows attempt was
invalidated by a sleeping-host timeout; the exact-source retry and preserved
diagnostics are described in the [November 30 results](issue174-combined-qualification-2026-11-30.md).
Overall #174 acceptance is still open.

## Completed Windows module checkpoint and retained Linux interruption

The full Windows v13 command passed: 11425 successful test events, 57 skips,
zero failures, 16733/17552 statements (95.3339%). Prepare is 5533/5823
(95.0197%), queue 3912/4167 (93.8805%; 47 statements short), and the command
package 375/394 (95.1777%). Queue is the only Windows package below 95%.
`coverage/issue174-approved-removals-controls-20261129-windows.json` contains the
exact per-package totals. This checkpoint alone does not meet all package gates.

The intermediate Linux v13 command was deliberately stopped before duplicating
the large queue matrix on the imminent expanded test set. Its verified owned
Go process tree is recorded in
`coverage/issue174-v13-linux-interruption-20261129.json`. Raw result: 2550 pass,
4 skips, Go exit -15. It is incomplete and unqualified; its partial profile is
not a Linux module percentage or acceptance evidence. Source verification still
ran after interruption. The final source needs complete Windows/Linux commands.

The user approved the bounded [reconciler](issue174-capture-reconciler-audit-2026-11-25.md)
and [closed DTO/parser](issue174-closed-dto-audit-2026-11-26.md) candidates together.
The [ADR](../adr/2026-11-29-issue174-bounded-dead-code-removals.md) records the two
decisions separately. Only four product Go files differ from the preceding v12
snapshot; all existing tests and every other Go/module input are unchanged.
The live declarations/imports in the reconciler file remain. No CLI/API/schema,
native capability, recovery producer or disposal authority is added or removed.

`coverage/issue174-approved-removals-20261129.json` records exact original and
replacement hashes. The reconciler's historical overlay copy uses CRLF; its
canonical LF hash equals the reviewed replacement hash. The first preflight
stopped on this byte-format distinction before any product write. The applied
receipt explicitly records both hashes; historical candidates/proofs are intact.

The new snapshot is
`coverage/programme-2026-11-29-approved-removals-v13-build-sources.json`, 789
Go/module inputs and 45 supporting inputs, SHA-256
`2c8d2fa2f79dfcdd8713e5dd6f13c7292c0a1831ed4120aaf3a540bab73c8bb9`.
The frozen source bytes are retained alongside the manifest. New commands use
Go 1.25.5, standard caches, serial packages, `-count=1 -timeout=30m`,
`-coverpkg=./...` and independent Windows/Linux profiles. Exact commands,
environment, JSONL, stderr, exit status, coverage and before/after source
verification are retained under
`backend/local-engine-go/coverage/issue174-approved-removals-2026-11-29-*`.

This Windows default-suite checkpoint is not new native/race evidence. Earlier v9
native/race qualifications remain attributed to their original source. The
existing CN05.1/#173 dependency is retained; GitHub #173 was still open when
checked on 2026-11-29. RF transferred/released/legitimately closed positive
histories remain open. Roadmap completion and a ready PR require all acceptance
gates, not deletion alone or the addition of earlier coverage profiles.

## Integrated T/J/P continuation

All 94 test events in the combined new-family overlay passed on each OS, with
zero skips/failures. The integrated file is
`backend/local-engine-go/internal/prepare/queue/issue174_metadata_continuation_test.go`,
SHA-256 `d2ab72140eefc777138f694df5648a2139aaf55cf42432028930a2ba26d5b675`.
The integration receipt is `coverage/issue174-queue-metadata-integration-20261129.json`.
All previous 789 Go/module inputs and all existing tests are byte-identical.
There is no additional product seam, producer, schema or behavior change.

The approved T01/T02/J02/P02 families now cover relational owner observations
before cleanup, complete immutable execution/state binding observations, closed
pool refusal, zero-work versus recorded-work event profiles, immutable planning
decision/suffix agreement, actual rollback-reply loss preserving both errors,
and contradictory complete readbacks after real COMMIT. Published access,
original disposal authority, instance metadata/use counts, exact events and
independent complete SQLite inventories remain checked. Same-pool retries retain
the original result. No native absence or recovery producer is fabricated.

The v1 unfinished zero-work test incorrectly used a completed plan-only job;
that is recorded work and correctly refuses the error-only profile. v2 uses
normal admission before any task/allocation and retains the error-only scenario.
The failed draft and its raw receipts are preserved. No ready assertion or old
test was weakened; subsequent additions retain the passed cases.

The preceding queue-only snapshot is
`coverage/programme-2026-11-29-queue-metadata-v14-build-sources.json`, 790 inputs,
SHA-256 `1336623bdf0d762ccb2311c7850d00ed2674dc8c4fcb1e8c615b230ee0547662`.
The intermediate Windows queue command uses the prefix
`backend/local-engine-go/coverage/issue174-queue-metadata-2026-11-29-{windows|linux}-full-package-v14`.
It contains every queue test, no run selector and cross-package instrumentation.
It was stopped after SB01/SB02 validation to avoid duplicating the matrix before
complete combined engine campaigns: 1070 pass events, exit 4294967295; raw
evidence and verified source receipts are retained. It is incomplete and
unqualified. No Linux v14 queue command was run. Its scope is narrower than a
full engine command: schema requirements reached
only by other engine packages are absent. They do not constitute a new module
rate or a union with v13. The default engine/module, native/race, RF and CLI gates
remain separately qualified.

## Approved SB01–SB02 and combined qualification

The user approved the [snapshot command amendment](issue174-snapshot-command-test-amendment-2026-11-29.md).
Both command-boundary cases pass in the complete Linux snapshot overlay: 88 pass,
one existing skip (`TestNewManagerPrefersCopyWhenOverlayUnavailable`), zero failures,
270/285 statements (94.7368%). This narrower command does not cover all calls
made from other engine packages and is not a new full-engine package result.
The tests do not claim native Btrfs success. No product change was needed.

The byte-identical integrated test is
`internal/snapshot/issue174_btrfs_command_linux_test.go` (within the engine),
SHA-256 `530a77edad07708232776a45a1d20d89e16fb9d06d14683224fb14b0769af9dd`.
The integration receipt is `coverage/issue174-snapshot-command-integration-20261129.json`.
All previous 790 source inputs and existing tests remain unchanged.

Combined source manifest:
`coverage/programme-2026-11-29-combined-v15-build-sources.json`, 791 Go/module
inputs plus 45 supporting inputs, SHA-256
`6f79900c20e42226b3475dd1974d11788ebb0469f7da3fbc7af9efce104c420b`.
Complete engine commands use `issue174-combined-2026-11-29-{windows|linux}-engine-v15`
under engine coverage. Each command independently verifies source inputs before
and after; results must be measured without combining earlier profiles.
