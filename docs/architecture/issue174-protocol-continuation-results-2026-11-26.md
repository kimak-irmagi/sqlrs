# #174: protocol continuation results, 2026-11-26

Status: nine approved test files integrated and qualified. Overall #174
acceptance remains open. No existing test or product file changed in this
continuation; the owned-artifact implementation remains the previously qualified
[v9 implementation](issue174-owned-artifact-results-2026-11-26.md).

## Exact source and scope

`coverage/programme-2026-11-26-protocol-v12-build-sources.json` records 789
Go/module inputs, SHA-256
`503cf3d9c90f9b09701ec84d049f78973f606efb49f8debee3de5bbc49bb3a7a`.
All 780 prior v11 inputs, including existing tests, are byte-identical. The nine
additions were copied unchanged from the jointly compiled overlays; the receipt
is `coverage/issue174-protocol-continuation-integration-20261126.json`.

| Approved family | Added observations |
| --- | --- |
| T02/J02 | Transferred working-instance retirement: every reached read, effectful statement and lost-COMMIT settlement read; published DB/access remain live. Complete finalization settlement-read matrices for failure, cancellation, plan, explanation and prepare success. |
| J02 | Existing guarded pending-restore fixture: complete failure-owner read, malformed observations and exact same-pool continuation. No new restore producer. |
| W02/O02 | Each reached entropy allocation in cold/retained and fresh-working workflows refuses through the existing randReader dependency. No later SQL, DB allocation or instance publication. |
| P02/J02 | Planning artifact repeats dispatch exact saved refs; the normal observer does not grant unsupported stdout/stderr/manifest proofs. |
| J02/T02 | Readiness cancellation before/after observation, exhausted writer pool, changed repeat observation and preserved first timestamp. |
| O03 | Existing host/container argument forms, Windows path-value validation, generic option preservation, malformed checksum metadata with complete SQL/hash fallback. CLI search-path admission is unchanged. |
| S01/M01 | Actual initialized-store factory refusal with Podman `<none>` connection metadata, no SSH key or advertised endpoint, owned DB closed. Command metadata is a unit observation, not native container absence. |
| RF01–RF03/J02 | Malformed selection/disposal/link observations refuse without changing the real guarded history; exact same-pool retry succeeds. These negative observations do not close the remaining valid discharged/closed histories. |

## Independent completed commands

All commands use Go 1.25.5, preserve normal Go cache locations and retain exact
command/environment/source hashes, raw JSONL, exit, coverage and verification
files. Source was verified before and after each command. Full campaigns ran
serially; no failed/focused/default/native/OS profiles are combined.

| Command scope | Windows | Linux |
| --- | --- | --- |
| Full prepare/queue on frozen v11, before the nine additions | 7701 pass, 24 skip, 0 fail | 7480 pass, 22 skip, 0 fail |
| Full cmd/sqlrs-engine with its exact new M01 test overlay | 101 pass, 0 skip/fail | 101 pass, 0 skip/fail |
| All new families on actual integrated v12 | 909 pass, 0 skip/fail | 909 pass, 0 skip/fail |

The full v11 package coverage is Windows prepare 5515/5882 (93.7606%), queue
3818/4167 (91.6247%); Linux prepare 5503/5868 (93.7807%), queue 3818/4167
(91.6247%). The command package reaches 375/394 (95.1777%) on both OSes.
Its compiler inputs are equivalent to v12: the new command test is identical and
the eight other additions are dependency test files which are not compiled for
the command package. `coverage/issue174-v12-command-source-equivalence-20261126.json`
records the hashes and Go-list check.

The focused v12 profile is a new-family diagnostic only (4730/10443 Windows,
4722/10429 Linux), not a full-package/module acceptance rate. No fresh full-v12
module rate is claimed. The last complete engine-module rates remain the v9
checkpoint's 94.3444% Windows and 94.4038% Linux, on its exact earlier source.

The narrower full prepare/queue command omits callers in other engine packages.
Relative to full v9, 46 previously reached schema statements and a few other
caller-reached statements are absent from that narrower scope. This is not a
new product-code regression or a reason to duplicate existing installer tests.
The independent per-block planning diagnostic finds 70 previously unreached v9
statements exercised by the new families per OS. It is not a merged profile or
projected acceptance percentage.

## Retained development evidence and decisions

The first Windows package attempt used 12m despite prior measured package times
of 1092.933s and 1186.444s. Its exact owned process tree was stopped before the
insufficient deadline. It remains an unqualified stopped attempt. The successful
repeat uses the established 30m budget and `-p=1`; its source is unchanged.

Failed development diagnostics remain separate: a missing brace/API assignment
in new unfinished fixtures; a legacy optional-owner SQLite control rejected by
normal managed admission; an incorrect draft parent-directory mount expectation
corrected to the existing single-file mount contract; and a Windows command
fixture interpreting literal `<none>` as shell syntax. The latter now uses a raw
Go child. No assertion was removed, no existing test changed, no schema guard
disabled, and no failed attempt became qualification. The unsupported legacy
positive-control draft is not integrated or credited.

The [47-statement reconciler candidate](issue174-capture-reconciler-audit-2026-11-25.md)
and [seven closed-DTO/parser error-branch candidates](issue174-closed-dto-audit-2026-11-26.md)
remain unapplied and require their own explicit decisions. Candidate overlays
pass 13 and 34 checks respectively on each OS; that is not approval or native
qualification. The earlier S01 three-removal approval is not expanded implicitly.

The open work remains package/module 95% acceptance, valid RF transferred/released
and legitimately closed histories, local CN05.1/#173 integration, and fresh final
full/native/race qualification. Earlier v9 native/race results remain separate.
Roadmap completion and a ready PR are not claimed.

Machine aggregate: `coverage/issue174-protocol-continuation-controls-20261126-v12.json`.
Detailed per-line/package reports accompany each command under
`backend/local-engine-go/coverage/issue174-continuation-2026-11-26-*`,
`issue174-podman-startup-2026-11-26-*` and
`issue174-protocol-continuation-2026-11-26-*`.
Evidence archive: `coverage/issue174-protocol-evidence-2026-11-26-v12.zip` with a
separate SHA-256 receipt and member manifest. No historical archive is rewritten.
