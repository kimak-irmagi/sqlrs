# #174: integrated engine checkpoint, 2026-11-25

Status: both complete default-engine commands pass on the exact 763-file v7
snapshot. Independent native Liquibase (5), native DBMS (1) and targeted race
(224) controls also pass without skips or failures. This checkpoint does not
complete the finite programme or #174; no coverage profiles are combined.

## Reproducible source

`coverage/programme-2026-11-25-continuation-v7-build-sources.json`, SHA-256
`f24268703f32e77d1baef921e2218764b5dc6d1635a1f326d1574c70e655a57c`,
contains 763 Go/module files. The matching `-build-inputs/` directory retains
exact bytes and supporting inputs. The v7 provenance file proves seven added
test files relative to v6, with no prior Go/module modification or removal.
Those additions qualify selected failure, canonical planning projection and
metadata, snapshot authority, credential loss, retained cancellation and helper
IO using existing approved capabilities.

Each full command uses `go test ./... -p=1 -count=1 -timeout=30m -coverpkg ./...`,
its own profile, and strict source verification before and after. Prefixes are
`backend/local-engine-go/coverage/issue174-programme-2026-11-25-` plus
`windows-engine-continuation-v7` or `linux-engine-continuation-v7`. Each retains
command/toolchain/environment, JSON events, stderr, exit, profile, per-line
summary and verification receipt. Counts include parent/subtest events.

| Full command | Pass | Skip | Fail | Covered / total | Coverage | More statements for 95% |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Windows | 9230 | 57 | 0 | 16466 / 17567 | 93.7326% | 223 |
| Linux | 9253 | 53 | 0 | 16612 / 17718 | 93.7578% | 221 |

| Package below minimum | Windows | Linux | More statements, Windows / Linux |
| --- | ---: | ---: | ---: |
| prepare | 5443 / 5847 (93.0905%) | 5423 / 5833 (92.9710%) | 112 / 119 |
| prepare/queue | 3744 / 4167 (89.8488%) | 3745 / 4167 (89.8728%) | 215 / 214 |
| cmd/sqlrs-engine | 374 / 394 (94.9239%) | 374 / 394 (94.9239%) | 1 / 1 |
| snapshot | At least 95% | 268 / 285 (94.0351%) | 0 / 3 |

Threshold deficits use `ceil(total * .95) - covered`. A module total does not
excuse an affected package below its approved minimum. Other package groups in
these profiles meet 95%. Skips remain explicit; native opt-in controls cannot
qualify with skips.

## Independent controls and following tests

Native Liquibase (five roots), native PostgreSQL DBMS (one root) and targeted
SQLite race controls qualified separately on this frozen snapshot. Their exact
counts and raw event hashes are in
`coverage/issue174-required-controls-2026-11-25-v7.json`. The
[native observation map](issue174-native-observation-map-2026-11-25.md) identifies
implemented NW05/NW06 assertions; neither an image preflight nor a default test
stand-in closes those observations. The required-native wrapper records exact
image/JDBC inputs before/after, expected roots and zero skipped/failed tests.

Four following test files remain outside the frozen Go source during these
commands. Windows joint overlay `current-readers-prune-overlay-v1` passes 293
events; the identical Linux joint overlay also passes 293 events. They cover current
lifecycle pool/COMMIT handling, mandatory input refusal, planning-reader
integrity and normal capture-prune transaction/settlement boundaries. All
native SQL effects are forwarded; verifier doubles qualify metadata only.
Old tests and product code are unchanged. These focused profiles are not added
to the full percentages above. Installation requires matching immutable input
bytes and records source equivalence explicitly.

## Remaining programme boundaries

The per-line reports retain the highest residuals: planning recovery readers,
projection ownership, manager/execution, disposal and finalization. Requirements
without current producers remain separate from reachable normal-path checks.
The RF constructed-consumer approval does not authorize a new recovery producer,
replay dispatcher or invented physical absence. RF transferred/released and
legitimately closed nonstart positive histories remain open prerequisites.

The [owned-artifact IO proposal](issue174-owned-artifact-io-proposal-2026-11-25.md)
and [unused reconciler audit](issue174-capture-reconciler-audit-2026-11-25.md)
remain proposed, unapproved and unimplemented. Existing FileOps approval covers
only its three specified providers. The untouched live unavailable-capture
sentinel/interfaces are not deletion candidates. Remaining cmd/snapshot
requirements must retain the same requirement/approval and native-evidence
rules; impossible filesystem inputs or invented native successes do not close
those packages.

The [complete CLI refresh](issue174-cli-refresh-results-2026-11-25.md) still has
four CN05.1 leaf failures dependent on #173; preserve both approved search-path
requirements. No green CLI acceptance, roadmap completion, ready PR or final
95% claim is made at this checkpoint.
