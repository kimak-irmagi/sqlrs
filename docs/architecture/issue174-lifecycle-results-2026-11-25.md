# #174: normal lifecycle coverage continuation

Status: full Windows/Linux engine and listed focused checks pass on the same
frozen source. CLI refresh is in progress; overall acceptance remains open.
This is an internal checkpoint of the approved finite programme, not a request
to approve another coverage micro-iteration and not completion of #174.

## Source and qualification boundary

The Windows full-engine command uses the frozen snapshot
`coverage/programme-2026-11-25-lifecycle-v2-build-sources.json`, SHA-256
`48557cfcfc6166405952dfacd0f32c49d282c4cd0f6c918b8f024a32125aa1cd`.
Its 743 Go/module files include exactly 11 added test files relative to RF,
with no changed or removed prior Go/module file. The provenance proof is
`coverage/issue174-programme-2026-11-25-provenance.json`; exact source bytes and
supporting inputs are retained under the matching `-build-inputs/` directory.

A development naming collision had replaced the old planning launch matrix.
The provenance preflight rejected that source set before qualification. The old
file was restored byte-for-byte from RF; the new lifecycle matrix was placed in
`issue174_planning_launch_lifecycle_matrix_test.go`. Both pass together (74 test
events). The rejected v1 capture is not qualification evidence.

The full Windows prefix is
`backend/local-engine-go/coverage/issue174-programme-2026-11-25-windows-engine-lifecycle-v2`.
It runs all engine packages with `-p=1 -count=1 -timeout=30m -coverpkg ./...`.
The command and source verification before/after passed: **8417 pass, 0 fail,
57 skip; 16266/17567 = 92.5941%**. Relative to the full RF Windows command this
adds 157 statements at the unchanged denominator. The minimum 95% needs 423
further covered statements (16689 required). There is no profile union.
The strict `.summary.json` retains per-file uncovered blocks and line coordinates.
The complete Linux command on this same snapshot also passed: **8449 pass,
0 fail, 53 skip; 16417/17718 = 92.6572%**. Linux needs 416 further statements
for its 95% threshold (16833 required). Neither platform substitutes for native
qualification, and profiles are never combined across commands or OSes.

## Focused observations

All counts below include parent/subtest events of that individual command and
must not be summed as unique cases or combined into a coverage percentage.

| Development command suffix | Pass / fail | Requirement |
| --- | ---: | --- |
| windows-development-overlay-v3 (next prefix) | 103 / 0 | Psql publication/capacity/state-read refusal, cancellation after retirement INSERT, late finalization/reference/retention |
| lifecycle-matrix-v1 | 178 / 0 | Session transfer through runner, readiness, invocation, publication, stop/restart; actual read/stream and READONLY refusal |
| planning-matrix-v1 | 260 / 0 | Plan/explanation/retained planning exit, quiescence/retention, capture/result/completion/projection/decision |
| launch-restored-v2 | 74 / 0 | Prior launch test plus image/state normal launch, managed assignment, activation and first executor boundaries |
| zero-row-matrix-v1 | 29 / 0 | Genuine SQLite READONLY for reached DML matching zero rows; complete rollback including sqlite_sequence |
| repeat-matrix-v2 | 250 / 0 | Original committed evidence/canonical results retained; repeated execution request refuses; retention appends exactly one checked observation |
| success-matrix-v2 | 163 / 0 | Working instance publication, projection confirmation and terminal commit; real BUSY/lost reply/uncertain readback |
| completed-read-v1 | 90 / 0 | Completed plan, projection and decision reads, read-only resume authority, query/stream refusal without partial proof |
| host-boundary-v2 | 20 / 0 | Explicit WSL conversion controls/refusals and current host planning/execution outcome classification |
| fresh-overlay-v1 | 45 / 0 | Fresh working DB after public deletion of the terminal cache entry; exactly one remaining child and reached startup/step/publication refusals |
| typed-overlay-v6 | 7 / 0 | Six typed metadata refusal scenarios, retaining complete inventory and native-observation ordering |
| cancel-lifecycle-overlay-v3 | 192 / 0 | Pre-finalization cancellation request/disposal/retirement/discard; actual read/stream/READONLY refusal and foreign-owner preservation |
| complete-ports-overlay-v1 | 180 / 0 | Seven connected outcomes through additional existing journal ports; exact successful prefix and nonterminal sanitized pause on refusal |

Unless marked otherwise, suffixes use `issue174-programme-2026-11-25-` in the
engine coverage directory. `fresh-overlay-v1` is a separate development overlay,
not part of the frozen 743-file command. Its exact overlay/draft hashes are in
its `.command.json`; the candidate remains outside Go source pending integration.
The typed, cancellation-lifecycle and complete-ports overlays are likewise separate
from that snapshot. These four candidate files remain outside Go source until
integration; none contributes coverage to the frozen full commands. A broad 762-pass
development Scan matrix was reduced to six nonduplicated requirements; it is
not installed as hundreds of redundant tests. Failed draft trials are not
product regression evidence or acceptance coverage.

Positive controls use normal admission, retained planning and managed publication
writers, actual SQLite/files/access owners and independent peer inventories.
READONLY is a real SQLite error with schema guards active, including for zero-row
statements; no affected-row count or successful COMMIT is fabricated. Metadata
verifiers and ManagedAccess observers do not constitute native absence/password
proof. Full source/owner checks and committed peer outcomes are separate from
uncertain API results.

The fresh workflow completes a cold publication, deletes the published instance
and only the final state through the existing deletion API, then submits another
admitted job with two retained prefixes. A complete control requires one new child,
disposal of the source-mismatched preview, three successful logical steps and
one surviving published DB. Its failure controls preserve the reached locators,
avoid repeated prefix SQL and leave a nonterminal sanitized pause.

## Remaining work

Integrate the four passing continuation candidates, refresh CLI/native evidence
where required, and continue the current per-line requirement audit under the
already approved programme. The optional unreferenced-helper removal
has its own [audit](issue174-capture-reconciler-audit-2026-11-25.md) and pending
decision, without delaying independent tests. RF01 discharged histories/RF02 closed
nonstart, native NW05/NW06, CLI CN05.1/#173 and overall 95% acceptance remain open.
No roadmap completion, ready PR or cross-command/profile/OS coverage union is claimed.
