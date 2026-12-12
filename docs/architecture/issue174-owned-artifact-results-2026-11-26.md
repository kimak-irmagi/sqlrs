# #174: owned-artifact IO and the 25–26 November checkpoint

Status: the approved IO boundary and OA01–OA07 are implemented. The coverage
programme continues; its 95% minimum has not been reached.

## Implementation and review

The service freezes one private FileOps/marker capability pair. Projection owners,
job/copy handles and cleanup retain it. Root validation, including cached-owner
validation, runs outside projectionMu. Effectiveconfig factories retain the
selected capability through creation, reopening and Close. CAS materialization
continues to use its own Store capability; runtime/StateFS ownership is separate.
The existing FileOps interface and Native implementation are unchanged.

A new ownership marker completes write, file sync, real close, platform publication
and directory sync before returning a usable handle. Marked reopen revalidates
SQLite authority and marker bytes, then completes directory sync without rewriting
the marker or replaying business SQL. Windows retains write-through publication
and its existing directory-sync no-op.

Review found no remaining P0–P2 implementation issue. Additional approved OA02/OA04
checks cover exact retained pending/owner bytes and unchanged complete inventories
when late inspection fails. Existing test files and assertions were preserved.
See the [approved design](issue174-owned-artifact-io-proposal-2026-11-25.md).

## Frozen full and native checkpoint: v9

All commands below use the same 772-file Go/module inventory, snapshot
`programme-2026-11-25-owned-artifact-v9`, SHA-256
`966a441368e02f1e1925aca5dac8cd48a72d68d0b38e3c35eaac75c508ba4e98`.
Go is 1.25.5 on both platforms. Commands, environments, per-line profiles, complete
skip inventories and source verification receipts are retained independently.

| Command | Pass events | Skip | Fail | Module coverage |
| --- | ---: | ---: | ---: | ---: |
| Windows full engine | 10405 | 57 | 0 | 16615/17611 = 94.3444% |
| Linux full engine | 10218 | 53 | 0 | 16768/17762 = 94.4038% |
| Linux required Liquibase Docker roots | 5 | 0 | 0 | separate native profile |
| Windows PostgreSQL 17 native root | 1 | 0 | 0 | separate native command |
| Linux IO-selection race | 2 | 0 | 0 | separate race command |
| Linux previous targeted race, 12m limit | 224 | 0 | 0 | separate race command |

The filesystem matrix enumerates each OS's actual native call trace, including
Windows read-only preparation and different ancestor depth; counts differ by OS.
Native commands require every named root and zero skips. JDBC bytes and Docker
image IDs/digests were verified before and after. The five Liquibase roots retain
the [existing native observation requirements](issue174-native-observation-map-2026-11-25.md);
these fresh v9 receipts, rather than the older run, supply this checkpoint's evidence.

The first targeted-race attempt hit its 6m package deadline during
`published-failure/commit` and exited 1. It remains a failed diagnostic. The same
selection and sources passed with only the command timeout changed to 12m; queue
took 347.267 seconds. There was no reported data race. Profiles are never combined
across these attempts, native/default commands or platforms.

| Package below 95% | Windows | Linux |
| --- | ---: | ---: |
| prepare | 5502/5882 = 93.5396%; 86 statements short | 5489/5868 = 93.5412%; 86 short |
| queue | 3826/4167 = 91.8167%; 133 short | 3827/4167 = 91.8407%; 132 short |
| cmd/sqlrs-engine | 374/394 = 94.9239%; 1 short | 374/394 = 94.9239%; 1 short |
| snapshot | at least 95% | 268/285 = 94.0351%; 3 short |

Shortfalls use integer statement weights and ceiling, without rounded gate checks.
Module shortfalls are 116 Windows statements and 106 Linux statements. Detailed
blocks remain in each command's `.summary.json` and `.out` files.

## Qualified test-only continuation: v10

Four canonical test files were installed byte-for-byte after two joint overlays
passed: **52 pass, zero fail/skip on each OS**, seven required roots. The resulting
776-file inventory is `programme-2026-11-26-owned-readers-v10`; all 772 previous
Go/module files are unchanged. The source-equivalence receipt identifies every
added file and both commands. No new full v10 coverage percentage is claimed.

The additions cover OA02/OA04 retention; J02/P02 historical discard versus
cancellation proof, incomplete second-preview admission, missing current bindings;
and O01/O03 cached and persisted-plan psql workflows. The latter establish actual
SQLite/copy-filesystem publication before cancellation or queue/store refusal.
Unchanged inputs reuse the state without repeating SQL; changed files replan before
execution. Refusals preserve published state/instance ownership and cause no later
SQL, replacement runtime or credential activation. Metadata controls do not claim
native PostgreSQL or physical absence evidence.

One development overlay failed because its new task-observation fixture injected
the same corruption twice, including a subsequent status read. The corrected
fixture injects once; every assertion is preserved. The failed inputs/log and
corrected inputs remain reproducible. The final additions reach 40 previously
uncovered statements on each OS (23 planning reader, 13 manager, 2 binding,
1 first-session reader, 1 session reader). This is a diagnostic block comparison,
not a union profile or an acceptance rate.

## Evidence and remaining work

The [source-equivalence receipt](../../coverage/issue174-owned-readers-source-equivalence-20261126.json)
and [archive](../../coverage/issue174-owned-artifact-evidence-2026-11-26-v10.zip)
contain frozen v9/v10 inputs, separate full/native/race commands, final overlays,
failed diagnostics and SHA-256 manifests. The archive has a separate `.sha256` receipt.

Continue the approved programme against the remaining genuine requirements.
The unused reconciler's 47 statements still require separate deletion approval;
live reader/error contracts remain. RF01 transferred/released histories and RF02
legitimately closed nonstart remain open. Four CN05.1 cases retain their approved
#173 dependency; the last CLI refresh remains a failed diagnostic. Roadmap completion
and final PR readiness follow successful programme acceptance.
