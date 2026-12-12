# #174: persisted-state consumer checkpoint

Status: Windows default-engine and Linux queue checkpoints passed.
Overall #174 acceptance and the RF01–RF03 programme remain open.
The minimum engine coverage of 95% has not been reached.

## Scope and authority

The user approved RF01–RF03 and the explicit guarded SQL fixture exception on
2026-11-25 (reply: «да»). See the paired
[fixture contract](issue174-consumer-fixture-proposal-2026-11-24.md) and
[ADR record 5](../adr/2026-11-19-issue174-driver-panic-boundary.md).
Existing-test review found no conflicting assertion. No existing Go file,
assertion, module dependency, product interface or schema changed in this RF
continuation. Two test files were added relative to the O01 source checkpoint.

Each fixture is labelled **constructed consumer state**. It uses normal writers
for all available history, records the ordered missing-transition SQL and
schema/input digests, and checks that foreign keys, CHECK constraints and
triggers remain active. Cache selection uses an independently published real
metadata target. No deferred producer, dispatcher, native absence or replay
permission is claimed.

## Executed checks

| Command scope | Result | Statement coverage |
| --- | --- | --- |
| Complete Windows engine, default suite, cross-package `-coverpkg ./...` | 7231 pass, 0 fail, 57 skip | 16109/17567 = 91.7003% |
| Complete Linux queue package | 3024 pass, 0 fail, 0 skip | 3362/4167 = 80.6815% |

The Windows command used Go 1.25.5, `-p=1 -count=1 -timeout=30m`.
Its prefix under `backend/local-engine-go/coverage/` is
`issue174-rf-2026-11-25-windows-engine-consumers-v1`.
The `.command.json`, `.jsonl`, `.stderr`, `.exit`, `.out` and `.summary.json`
retain the actual command, raw result and per-line coverage. Source verification
passed before and after the command.

The Linux command also used Go 1.25.5 and the same source snapshot, with
`-p=1 -count=1 -timeout=15m`. Its prefix is
`issue174-rf-2026-11-25-linux-queue-consumers-v1`; source verification passed
before and after. This is standalone queue coverage, not a complete Linux engine
campaign or a rate comparable to Windows cross-package instrumentation.

The immutable build inputs contain 732 Go/module files plus supporting sources,
including the schema, workspace graph and approval documents:

- `coverage/rf-2026-11-25-consumers-v1-build-sources.json`
- `coverage/rf-2026-11-25-consumers-v1-build-inputs/`
- `coverage/issue174-rf-2026-11-25-provenance.json`

The source-manifest SHA-256 is
`3622c2f91d8a93cffc133fa27a5ed57837f7b06dc69c55bc007e6e55fd7b89c4`.
Provenance proves exactly two added tests and no changed/removed Go/module files
relative to the O01 snapshot. Earlier BP/O01 archives remain unchanged.

The RF qualification archive is
`coverage/issue174-rf-evidence-2026-11-25-consumers-v1.zip`, with its sibling
`.sha256`. It contains the frozen build inputs, both qualified command records,
this paired report and a per-file SHA-256 manifest. Development overlays remain
separate and are not part of its coverage claim.

## Covered consumer requirements

- Valid active cache selection, planned-child nonstart and original-stop
  unknown-discard controls pass through the owning failure-disposal transaction.
- Complete independent inventories include every application table and
  sqlite_sequence. Original authority, policy/evidence and unrelated owners
  survive; only exact capture-retirement intents may be added.
- Every reached authority query and stream is refused independently. Every
  reached effectful statement is checked for atomic refusal.
- Real COMMIT BUSY proves rollback. Lost responses follow actual successful
  COMMIT; each reached readback query/stream refusal preserves indeterminacy
  while the independent peer sees the exact committed result.
- Nonstart rejects started/completed children, wrong scope/checksum and malformed
  evidence envelopes. Unknown discard rejects a different effect policy,
  enforcement digest and an ambiguous stop chain.
- Actual immutable schema guards reject changes to authority, time, runner,
  selection identity, successor and release fields. These checks do not claim
  that malformed persisted tuples passed admission or that unreachable read
  branches were covered.

## Remaining work and accounting limits

The earlier complete Windows BP checkpoint covered 15993/17567 statements.
This checkpoint covers 116 additional statements with an unchanged denominator.
The intervening source set includes four O01 tests and two RF tests; there was
no complete engine campaign between them, so the overall gain is not attributed
to RF alone. In the same Windows comparison, disposal journal moved from
429/572 to 511/572 covered statements and from 293 to 149 missed lines.

At least 580 further statements are needed for 95% on this Windows command.
The current per-line priority starts with execution.go and
completion_finalization_journal.go (163 missed lines each), followed by disposal
journal (149), planning_read_journal.go (148) and invocation journal (146).
The already approved programme continues without per-row approvals.

RF01 transferred/released histories and RF02 legitimately closed nonstart child
remain open. They are not replaced with invented physical-absence facts or a
future producer. Native NW05/NW06 and CN05.1/#173 remain separately unresolved.
No command, OS, native or development-overlay coverage union is used.

The next Psql publication/state-read and consumer-cancellation drafts passed
25 cases in a separate development overlay. That command is explicitly outside
the frozen RF source set and contributes no coverage credit to the result above.
Its prefix is `issue174-next-2026-11-25-windows-development-overlay-v1`.
Early fixture-construction failures are retained as development logs; they are
not claimed as product red/green regressions.
