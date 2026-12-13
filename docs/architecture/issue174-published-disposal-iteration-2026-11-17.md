# #174: approved final-publication disposal qualification

Status: approved on 2026-11-17 (“Утверждаю QP01–QP03”); implemented. No previous
source/test, schema, native protocol or product test seam changed. Full-package
measurement and its qualification are recorded below.

## Requirement audit

The final [startup report](issue174-startup-evidence-2026-11-17.json) ranks disposal
journal first on both OSes: 509 zero-hit block-intersected source lines / 231
missing statements; worker is second at 495 / 367. These line intersections are
not an executable-line rate. The disposal journal's remaining final-publication
path is ordinary reachable behavior, not dead code: a completed published cursor
must authorize exact private cleanup without granting terminal success or replay.
Requirements are documented in the [normal storage boundary](issue89-normal-path-storage-extraction.md)
and the existing private-capture storage/ownership designs. Cancellation and
selected failure are already covered by QD/QF; their authority cannot substitute
for final publication. This batch starts with that highest-ranked file.

## Final approved tests

| ID / test | Cases and required observations |
| --- | --- |
| QP01 — `TestIssue174PublishedDisposalAuthority` | Complete a genuine normal SQLite invocation/publication and stopped runner through current writers. Save exact `final_published` authority; validate every stored owner/runtime/state column, first timestamp, retirement locator and complete inventory from an independent connection. An identical repeat preserves the row. Refuse changed session/generation/runner, unfinished task/invocation/restore, accepted cancellation and failure finalization; recheck exclusion on repeats. No native effect or terminal publication is implied. |
| QP02 — `TestIssue174PublishedDisposalSettlement` | The same actual save writer under statement ABORT, COMMIT BUSY, committed-but-lost reply, unreadable settlement and contradictory readback. Forward actual SQLite effects and compare complete before/after inventories; preserve exact owner/authority and no duplicate history. Positive controls prove every injected boundary is reached; report indeterminate results faithfully. |
| QP03 — `TestIssue174PublishedDisposalPhysicalBoundary` | Saved final-publication authority allows only the bound DB-absence observation, then exact private-capture absence/retirement in that order. Refuse stale owner and verifier refusal/cancellation before row changes; repeat completed physical steps without inventing job success or retiring unrelated owners. Capture logical state and all native-observation identities/counters independently. Reuse QD's real SQLite inventory assertions; verifier doubles qualify metadata/order only. |

Use current store initializers, normal queue/access APIs and real owned SQLite
fixtures with constraints enabled. No fabricated successful native proof, direct
private-helper tests or root-marker corruption. If an essential reachable case
needs a new seam/protocol, stop that case for separate design. Compare existing
published-disposal and finalization assertions for contradictions before coding.

Draft review: no P0–P2 specification issue found; positive controls, full-state
settlement, exclusion on repeats and native observation limits are explicit.
Run full prepare/queue on Windows/Linux with frozen build-input hashes, per-case
events and per-line profiles. Do not union profiles or infer a whole-engine rate.
Re-rank remaining gaps and seek another approval if below 95%.

Unfinished native-success NW05/NW06 cases remain explicitly pending a separately
reviewed native fixture design. This proposal does not silently mark them done.
CLI CN05.1/#173, Linux app, and prior idle/native failures remain open.

## Implementation and observation limits

Existing publication, handoff, cancellation and finalization tests were reviewed;
no contradiction requiring a test change was found. The new file adds three
parents and 27 subtests, all passing in the focused Windows development run.
Normal publication uses the existing three-step handoff fixture, including real
planning completion, state markers, managed-access seals and two confirmed
published-prune records. Its unrelated original job remains in full inventories.

QP01 validates every new disposal/retirement column, preserves old rows, checks
original timestamps on repeats, and refuses stale owners and incomplete or
cancelled/failed histories. The pending restore uses a checkpoint genuinely
published by an unrelated session and the existing constrained restore SQL
interface (there is no Go restore-request writer). No guard is disabled.
Pending child/restore cases prove combined refusal of incomplete histories;
they do not claim independent isolation of each predicate in the target query.

QP02 forwards real SQLite effects under statement ABORT/COMMIT BUSY and lost
replies, and checks both contradictory target and contradictory capture inventory.
QP03 checks exact DB absence before capture absence, positive controls after
refusal/cancellation, first timestamps, immutable prune history and repeated
observations. Verifier doubles qualify metadata/order, not actual Docker absence.
No product code or existing test was modified; no new skip was added.

## Measured results (runs on 2026-11-17; documented 2026-11-18)

| Complete prepare/queue run | Windows | Linux |
| --- | ---: | ---: |
| All parent/subtest events | 1586 pass / 0 fail / 24 skip | 1591 / 0 / 22 |
| QP01–QP03 events | 30 / 0 / 0 | 30 / 0 / 0 |
| prepare statements | 4788 / 5842 = 81.9582% | 4779 / 5828 = 82.0007% |
| queue statements | 2639 / 4136 = 63.8056% | 2639 / 4136 = 63.8056% |

Queue gains 31 covered statements at its unchanged denominator. The unchanged
Windows prepare suite covers one additional statement relative to the startup
run; this variation is not attributed to QP. The disposal journal gap falls from
509 zero-hit block-intersected source lines / 231 missing statements to 457 / 200.
The worker is now first on both OSes at 495 / 367, followed by disposal journal
and finalization journal (402 / 191). Line intersections are not executable-line
coverage; no whole-engine rate or profile/OS union is inferred.

The [JSON report](issue174-published-evidence-2026-11-17.json) and
[raw archive](issue174-published-evidence-2026-11-17.zip) freeze 1119 source/build
hashes, commands/toolchains, complete events, detailed profiles and both passing
development runs. All 1118 previous sources/tests and all previous evidence
remain unchanged. ZIP entries were checked against their original files.
Archive SHA-256: `B6E5B4951323373061303770795A391066A5E5ACB683CA9A7A10D3B63B8ED732`.

Coverage remains below 95%. The [NW07–NW09 proposal](issue174-worker-continuation-2026-11-17.md)
targets remaining ordinary consumers in the highest-ranked file and requires a
new approval. Native-success NW05/NW06 and prior unrelated gates remain open.
