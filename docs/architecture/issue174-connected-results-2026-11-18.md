# #174: connected workflow checkpoint

The approved [programme](issue174-coverage-program-2026-11-18.md) continues. This
checkpoint qualifies D01 and the connected W workflows, not issue completion.
The [report](issue174-connected-evidence-2026-11-18.json) and
[archive](issue174-connected-evidence-2026-11-18.zip) retain commands, toolchains,
raw events/profiles, development failures and exact build input bytes.
Archive SHA-256: `D1EC4CD5CCAAB72F3E78070EA94D500D9CE0D1FCA584AC285AEE983C11AF214A`.

| Complete prepare/queue command | Pass / fail / skip events | prepare | queue |
| --- | ---: | ---: | ---: |
| Windows | 1799 / 0 / 24 | 5222/5847 = 89.3108% | 2894/4136 = 69.9710% |
| Linux | 1804 / 0 / 22 | 5214/5833 = 89.3880% | 2894/4136 = 69.9710% |

Both commands instrument both packages. Identical block declarations are
normalized within each command as described in [M01](issue174-m01-results-2026-11-18.md);
profiles from different commands or platforms are never combined. The frozen
1126-input source set predates the transaction read matrix and later W02
extensions: these runs give them no coverage credit. Each OS has 157 passing
new D01/connected test events, without failures or skips.

ManagedAccess now belongs to the service constructor; omitted options use the
unchanged native adapter. Connected controls use real SQLite, access metadata,
admitted inputs, capture parsing and copy snapshots. They qualify cold execution,
plan/explain, full and partial cache, publication, selected failure, cancellation
and uncertain completion. Their access observer proves consumer ordering and
binding checks, not native authentication.

Separate Linux Docker evidence passed the unchanged
`TestMainPathLiquibasePrepareDocker`: real three-child SQL execution, full cache
and explanation, independent prefix restores and one-child partial continuation.
Four further unchanged tests passed: known failure, cancellation, planning DB
handoff and native step-result main path. Their frozen build sources and binary
hash are retained separately. This supplies successful native workflow evidence
for the previously unqualified NW05/NW06 paths; it does not add native hits to the
default profiles or qualify every native scenario. The official postgres:17
digest and verified PostgreSQL JDBC 42.7.13 artifact hash are in the report.

The unchanged Windows `TestManagedNativePostgres17` also passed in a separate
process without inherited PG* variables. The inherited PGDATA caused the earlier
expected configuration refusal. No user environment setting or native code was
changed; the earlier failed evidence remains intact.

The largest remaining Windows file is disposal journal (418 uncovered lines,
185 statements), followed by finalization (345/140), planning result (221/90),
projection owner (219/86) and manager (209/89). Normal worker fell from 330 to 68
uncovered statements. Prepare still needs 333 Windows / 328 Linux statements for
95%; queue needs 1036 on each OS. T/J/P/O work continues against those requirements.
M01's CLI/#173 and Windows HTTP regression failures remain open. Roadmap and
acceptance are not marked complete.
