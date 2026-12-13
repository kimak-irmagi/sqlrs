# #174: transaction matrix checkpoint

The approved [programme](issue174-coverage-program-2026-11-18.md) continues.
[Report](issue174-transactions-evidence-2026-11-18.json) and
[archive](issue174-transactions-evidence-2026-11-18.zip) preserve the exact 1130
build inputs, commands, raw events/profiles, development attempts and per-block
inventory. Archive SHA-256:
`B14685CC594F7512A68F915D248765A6500607E129B17F62EB713908683BDDB0`.

| Full prepare/queue run | Pass / fail / skip events | prepare | queue |
| --- | ---: | ---: | ---: |
| Windows | 3237 / 0 / 24 | 5231/5847 = 89.4647% | 3015/4136 = 72.8965% |
| Linux | 3242 / 0 / 22 | 5223/5833 = 89.5423% | 3015/4136 = 72.8965% |

Each command instruments both packages. Duplicate blocks are normalized inside
that one command only; no platform/command/native/old-new profiles are combined.
All build-input hashes were checked unchanged after both packages began running
on both platforms. Later public API, published/cancelled finalization and P02
test files are absent from these binaries and receive no coverage credit here.

T01/T02/J02 reuse real writer-built failure, publication-then-failure, plan and
explanation histories. Every reached authority query and row stream is refused
on an independent consistent SQLite copy. The exact boundary and verifier count
must match the successful control, with no partial authority and no inventory
change. Connection-local triggers produce genuine statement ABORT at reached
effectful statements. Peer locks produce real COMMIT BUSY. Lost responses occur
after actual Commit; clean readback reconciles, while unavailable/contradictory
readback retains indeterminacy and the original commit error. No native observer
is retried during settlement. These are metadata proofs, not native SQL evidence.

W02 additionally covers binding reads, suffix append, step binding, task updates
and planning DB disposal. Normal worker now has 59 uncovered statements, within
its proposed residual budget of 60 (330 at the initial baseline). Finalization
fell from 140 to 80 missing statements since the connected checkpoint; disposal
fell from 185 to 158. Remaining leading files on Windows:

| File | Uncovered lines / statements |
| --- | ---: |
| completion_session_disposal_journal.go | 338 / 158 |
| liquibase_projection_owner.go | 219 / 86 |
| planning_result_journal.go | 214 / 87 |
| completion_finalization_journal.go | 213 / 80 |
| manager.go | 209 / 89 |
| planning_read_journal.go | 184 / 56 |
| execution.go | 174 / 78 |

Prepare needs another 324 Windows / 319 Linux statements for 95%; queue needs
915 on each OS. Native evidence remains the separate passing controls in the
[connected checkpoint](issue174-connected-results-2026-11-18.md). Whole-engine,
CLI/#173, S01's precise residual list and final CI qualification remain open.
No roadmap completion or acceptance is claimed. Later focused development
passes continue the same approved programme without another micro-approval.
