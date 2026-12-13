# #174: ownership and public lifecycle checkpoint

The approved [programme](issue174-coverage-program-2026-11-18.md) continues.
[Report](issue174-ownership-evidence-2026-11-18.json) and
[archive](issue174-ownership-evidence-2026-11-18.zip) retain the exact 1139
Go/module inputs, 42 unchanged supporting module/workspace files, raw profiles/events,
development attempts, commands and per-block inventory. Archive SHA-256:
`6FCBB749FC93FB595E0FD64C8FBA918FA2D6E2CBBA3C5F6BD97F3D54359B41C4`.

| Full prepare/queue command | Pass / fail / skip events | prepare | queue |
| --- | ---: | ---: | ---: |
| Windows | 3478 / 0 / 24 | 5265/5847 = 90.0462% | 3070/4136 = 74.2263% |
| Linux | 3483 / 0 / 22 | 5256/5833 = 90.1080% | 3070/4136 = 74.2263% |

Each OS has 241 additional passing case events since the transaction checkpoint.
Repeated blocks are normalized within each complete command only. Profiles from
different commands/platforms/native/default/source sets are not combined.
All frozen Go/module hashes were checked unchanged after both packages began
executing on both OSes. The supporting SQL/catalog/test fixture files remain
unchanged from the recorded base; exact used bytes are retained separately.

The added cases qualify public Submit/Get/events/wait/dry-run/delete, actual
asynchronous cancellation, public plan/explanation views, and managed psql
publication/cache reuse. SQL/access observers qualify consumers; native evidence
remains separate. Cancellation waits on an actual child boundary, accepts two
requests with one persisted record, and waits for worker cleanup without sleeps.
Public events and status hydrate the same access; durable managed result/event
DSNs remain empty and deleting the job preserves its published instance.

Planning transaction cases cover exact capture/quiescence, canonical plan save,
ordinary completion and evidence lookup. Real statement ABORT and unreadable
query/stream observations preserve the complete inventory. Published and
cancelled finalization histories additionally cover projection confirmation and
terminal commit. Publication pin/access ownership survives until the proper
commit. Malformed/foreign owner observations and scan errors return zero failure
cleanup authority while underlying real SQLite history remains intact.

Largest remaining Windows files are disposal journal 293 lines/143 statements,
projection owner 219/86, finalization 189/72, manager 184/71, planning read 184/56,
execution 164/72, common attempt 163/68 and installer 147/49. Prepare needs
290 more Windows / 286 Linux statements for 95%; queue needs 860 on each OS.
Installer controls in `internal/managedstore/main_path_installation_test.go`
already cover genuine released history and two reopens under J03. They are
reused in the next whole-engine measurement, not duplicated or generated from
current schema; their caller coverage is absent from this narrower command.

Later T03 filesystem-owner tests and R01 CI tooling are retained as separate
development sources/logs and receive no Go coverage credit here. T03 passed
46 common cases and seven native Windows sharing-denial cases. Reporter tests
have 100% line/function and 97.33% branch coverage; workflow YAML and embedded
shell/Node syntax pass. The changed remote CI has not run. Neither those checks
nor this sub-95% checkpoint qualify #174 or mark the roadmap complete.
