# #174: independent journal and S01 continuation

The approved programme continues after the frozen
[provider checkpoint](issue174-s01-provider-results-2026-11-19.md). The local
[report](issue174-s01-continuation-evidence-2026-11-19.json) retains commands,
raw artifact hashes, input manifests, test outcomes and per-block residuals.
Exact inputs remain under the named local coverage directories; this internal
report is not another self-contained milestone archive.

Seven selected T/P/J tests pass on Windows and Linux, each 161/0/0 pass/fail/skip
events. They cover immutable finalization reads and publication fences, saved
planning identity/result reads, four planning retirement phases and cancellation
admission. Real statement ABORT, COMMIT BUSY, committed lost replies, contradictory
or unreadable settlement and cancellation preserve complete independent SQLite
inventories. Their 1170 Go/module plus 45 supporting input hashes were checked
at completion before later store/runtime changes. These are focused tests, not
complete queue coverage or acceptance.

S01 runtime adds real cross-host HTTP redirect credential isolation and Docker
list/create/start/wait cancellation plus managed private-stop refusal. Q01 adds
forwarding SQLite query/row/scan failure matrices, generation rollback on actual
statement ABORT and actual committed lost replies for lineage/materialization.
All old assertions remain unchanged. Writer fixture development failures are
retained: the final oracle checks SQLite's legitimate AUTOINCREMENT advancement
on conflict and every other inventory byte; fault-trigger parsing includes digits.

Q01 reproduced a product defect: materialization listing checked `Rows.Close`
but missed an earlier `Rows.Next` failure. A truncated stream could be accepted
as a successful empty page. The added `Rows.Err` check now refuses both a first-row
failure and an interruption after a real first association, returning no page
values or continuation cursor. Independent store inventory remains unchanged.

| Complete affected-package command | Pass / fail / skip events | runtime | store/sqlite |
| --- | ---: | ---: | ---: |
| Windows | 1142 / 0 / 31 | 1610/1694 = 95.0413% | 914/954 = 95.8071% |
| Linux | 1163 / 0 / 30 | 1616/1700 = 95.0588% | 914/954 = 95.8071% |

Each command runs complete `./internal/store/sqlite ./internal/runtime` with
`-count=1 -timeout=5m -coverpkg=./internal/store/sqlite,./internal/runtime
-covermode=count`. Its 1175 Go/module plus 45 supporting input hashes were
checked after both runs. Duplicate blocks are normalized within that command;
no OS/source/profile/native union or whole-engine percentage update is claimed.
Native opt-in skips remain visible and supply no successful native proof.

The [T04 driver-panic boundary](issue174-t04-panic-boundary-2026-11-19.md) now has
an explicit scope extension: the user chose design/approval of a shared boundary
inside #174. The [technical proposal](issue174-sqlite-driver-panic-boundary-2026-11-19.md)
was accepted on 2026-11-20 with the independent first-panic record; its new test
plan BP01–BP20 was approved on 2026-11-24. Protected T04 passes focused Windows
qualification with unchanged assertions; original timeout evidence is retained.
The test remains in the default suite; no current whole-engine green result is claimed. The earlier
frozen engine/native results predate the new regression and store fix. Existing
CN05.1/#173 dependency, core coverage work, remaining S01 audit, final full-source
qualification, roadmap completion and whole-branch PR description stay open.

After the frozen inputs above, `TestIssue174PlanningLaunchMatrix` adds the
initial atomic task/binding/clone/lease/capture reservation matrix. Its Windows
development command passes 16/0/0, with exact independent inventory preservation
on reached read/statement refusal and no returned execution authority after a
real committed lost reply. Raw events are retained as
`backend/local-engine-go/coverage/issue174-planning-launch-development-1.*`.
This later file is outside the reported snapshots and receives no coverage or
Linux qualification credit here.
