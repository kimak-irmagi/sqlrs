# #174: integrated qualification on 2026-12-13

Status: code qualification complete at `6a4fb52450a944ec026f541785f35317f1fc993e`. Final documentation
revision CI and PR merge remain separate gates; this record does not itself close #174.

The SQLite panic boundary retains first-panic ownership, exact connection
retirement and confirmed COMMIT results through cleanup interruption. Complete
authoritative readback establishes success only while the independent driver-panic
record is clear. Two new regressions first reproduced the defects; the final
targeted command passes 51 events. See the [regression record](issue174-reconciled-cleanup-regression-2026-12-13.md).
AM01–AM06 add Darwin initialization and staging error cases with real files,
positive controls and preserved caller-owned data. Existing assertions and
thresholds remain. See the [accepted AM plan/results](issue174-macos-init-failure-amendment-2026-12-13.md).

## Independent complete local commands

| Scope | Pass / skip / fail events | Coverage |
| --- | --- | --- |
| linux engine | 12072 / 53 / 0 | 17966/18714 (96.0030%) |
| windows cli | 3434 / 21 / 0 | 12487/12921 (96.6411%) |
| linux cli | 3487 / 38 / 0 | 12587/13094 (96.1280%) |
| windows engine | 12247 / 57 / 0 | 17809/18563 (95.9382%) |

Every package in each local command meets 95%. Event counts include parents.
Skips are retained platform/native-environment cases; they do not prove native
success. Each command has its own complete profile, frozen source inventory,
command, SDK identity, raw JSON and before/after verification. Local Go is
1.25.5; Windows/Linux SDK binary hashes are retained. The final extra CLI test
file is Darwin-only and excluded by filename on Windows/Linux. Current-head CI
independently reruns complete CLI on all three OSes. No old/new, focused, failed,
cross-OS or native/default profiles are merged into these local percentages.

## Per-OS CI campaigns

[CI 49110884904](https://github.com/kimak-irmagi/sqlrs/actions/runs/49110884904)
passes all 21 jobs, testing merge revision `65afc8aa4822d2e92becf7043a0684e0ffb1f448`
with parents main `1cee541` and head `6a4fb52`. Default/native jobs record Go
1.25.0 in their raw setup logs; the separate performance job uses 1.25.5.

| Runner | Engine | CLI | CLI app |
| --- | --- | --- | --- |
| ubuntu-24.04 | 17967/18714 (96.0083%) | 12587/13094 (96.1280%) | 4823/5075 (95.0345%) |
| windows-latest | 17813/18563 (95.9597%) | 12481/12921 (96.5947%) | 4652/4849 (95.9373%) |
| macos-latest | 17753/18515 (95.8844%) | 12353/12913 (95.6633%) | 4609/4849 (95.0505%) |

All exact module and affected-package gates from the [R01 decision](../adr/2026-11-18-issue174-per-os-coverage-campaigns.md)
pass. Linux/macOS require both default contributors; Windows requires four.
Successful-command manifests bind OS, revision, scope and raw profile digest.
The complete inventory also records unchanged macOS baseline packages outside
those affected-package gates: engine runtime 1608/1693 and CLI authsession
483/559. Both directories are unchanged from integrated main; these measurements
are retained without claiming every macOS package reaches 95% or introducing a waiver.

## Separate mandatory controls

| Command | Pass / skip / fail events |
| --- | --- |
| native-dbms | 1 / 0 / 0 |
| native-liquibase | 5 / 0 / 0 |
| race | 901 / 0 / 0 |
| oa-race | 2 / 0 / 0 |

All required roots/inventories match exactly. PostgreSQL and all five Liquibase
workflows run actual processes. Image identities, the locked JDBC artifact,
source hashes and SDK remain unchanged. Both race commands exit zero, with
no detected race, skipped case or failed case. Their inventories are derived
from the fresh complete default run. No native profile fills a default gap.

## Preserved diagnostics and delivery boundary

The first Windows command failed during fixture initialization; its unchanged
scenario later passes in the complete Windows retry. Linux v1 exited on a
missing child `go` on PATH despite passing test events; SDK-bin PATH was fixed
in the runner. Linux v2 was explicitly stopped before the reviewed source fix.
All three remain unqualified; their passes/profiles receive no acceptance credit.

The [approved completion boundary](issue174-closure-boundary-2026-12-12.md)
keeps RF01 transferred/released historical reads mandatory and unpassed in #171,
and RF02's legitimately closed never-started child mandatory and unpassed in
#170, dependent on #171. Existing tests, fields and guards remain. Native
NW05/NW06 remain #174 obligations and are covered by the required actual workflows.

Final review checks result precedence, absence of business SQL replay,
owner/borrower lifetime, cleanup authority, error identity, exact provenance and
paired documentation. No known P0–P2 findings remain. The final documentation
commit must still pass CI before the reviewed PR is merged and #174 closes.

Detailed per-block/package reports, skips, commands, hashes, source snapshots,
31 CI artifacts and raw logs are retained in [evidence JSON](issue174-integrated-qualification-evidence-2026-12-13.json) and [archive](issue174-integrated-qualification-evidence-2026-12-13.zip) (SHA256 `57113d3995a5ec9652da8ee4f3d379b6a9b3e83aea42faec7f7353082b577270`, 53585382 bytes).
The archive manifest verifies every entry. Historical archives remain intact.
