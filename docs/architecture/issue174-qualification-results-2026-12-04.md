# #174: combined-v15 qualification checkpoint

Status: complete engine and CLI campaigns retained; native PostgreSQL, all five
Liquibase roots, owned IO race and the complete expanded SQLite race passed.
Report consolidated on December 5; campaign filenames retain December 4.
Overall #174, C01/R01 and the RF prerequisites remain open.

## Complete default commands

| Scope | Successful test events / skips / failed test events | Covered / total | Percent | Qualification |
| --- | --- | --- | --- | --- |
| Windows engine | 11519 / 57 / 0 | 16784 / 17552 | 95.6244% | Passed; every package at least 95% |
| Linux engine | 11336 / 53 / 0 | 16940 / 17703 | 95.6900% | Passed; every package at least 95% |
| Windows CLI | 2922 / 21 / 5 | 12118 / 12583 | 96.3045% | Failed command: CN05.1 |
| Linux CLI | 2966 / 38 / 5 | 12222 / 12792 | 95.5441% | Failed command: CN05.1; affected app below 95% |

These are independent complete commands, not unions with focused, native,
cross-OS or older profiles. Parent test events are included in counts. CLI has
four failed leaf cases and their parent, plus the failed package event.

Engine prepare: Windows 5533/5823 (95.0197%), Linux 5521/5809 (95.0422%).
Queue: 3963/4167 (95.1044%) on each OS. Snapshot: Windows 93/96 (96.875%),
Linux 271/285 (95.0877%). The complete Linux run includes SB01–SB02 through the
unchanged default command; a failing helper command is not native Btrfs proof.

Windows CLI app is 4620/4816 (95.9302%); Linux app is 4785/5042 (94.9028%),
five more statements needed for 95%. This is an open affected-package gate,
not hidden by the CLI module percentage. Six unmodified Windows CLI leaf
packages are also below 95%; complete per-line/package reports retain them.
Only `internal/app` has changed CLI Go/test inputs in this branch.

The engine report is `coverage/issue174-combined-controls-20261130-both.json`.
Default engine artifacts use `issue174-combined-2026-11-30-{windows|linux}-engine-v15-r1`
under engine coverage. CLI artifacts use
`issue174-programme-2026-11-30-{windows|linux}-cli-v2` under CLI coverage; their
metadata records the actual December 4 execution, independent of capture naming.

## Inputs and execution evidence

Engine: 791 Go/module inputs plus 45 supporting inputs,
`coverage/programme-2026-11-29-combined-v15-build-sources.json`, SHA-256
`6f79900c20e42226b3475dd1974d11788ebb0469f7da3fbc7af9efce104c420b`.
CLI: 556 inputs, `coverage/cli-2026-11-30-v2-build-sources.json`, SHA-256
`ed897d2648f46df74acf76bebb5ae8db69a841a7730ef9a036570f6978de51e9`.
Both runners enforce source inventory/hash checks. No assertion, shared CI
threshold, production dependency or product source changed during qualification.

Required native PostgreSQL passed on the same v15 inputs, one required root,
zero skips. The first Liquibase native command passed two roots and failed
three after real Docker Hub token-request timeouts; it remains unqualified.
The endpoint returned HTTP 200 on December 4, so all five required roots are
retried together, without combining them with the earlier two passes.

The first December 4 Linux launch found the temporary Go installation missing
after restart. Native/race tests did not start in that attempt. The exact
retained Go 1.25.5 archive was restored to its original path; archive and binary
hashes match the previously qualified prerequisite record. Receipt:
`coverage/issue174-toolchain-restoration-20261204.json`. No Go cache override.
Restored R3 controls use `issue174-combined-2026-12-04-linux-{mode}-v15-r3`.
Owned IO race passed two events with zero skips. Native R3 failed all five roots
on real registry DNS timeouts/EOF; no substitute success is credited. SQLite
race R3 passed 387 events before its 12m timeout, with no passing qualification.
The selector now reaches 881 events in the complete default inventory versus
224 in the earlier qualified race source. It is retried unchanged with a 45m
budget; no test, selector, assertion or coverage threshold is altered. The
budget analysis is retained separately from acceptance evidence.

A fresh Go network probe reached the actual token endpoint (200) and unauthenticated
registry endpoint (expected 401). All five native roots are retried together
under `issue174-combined-2026-12-04-linux-native-liquibase-v15-r4`; the unchanged
race selector uses `issue174-combined-2026-12-04-linux-race-v15-r4-45m`.
Native R4 qualified: all five exact roots passed, zero skips/failures, image
inputs stable and JDBC verified after execution. This is independent current
workflow evidence; no union with R1/R3 is used. Together with the separately
qualified PostgreSQL root, all required native roots have passed on v15.
Completed R4 failure-phase timings were 218.38/289.89/228.26 seconds versus
5.76/5.53/6.83 seconds in the full default command. The 45m budget was therefore
disproved before completion. Only its exact owned process tree was stopped;
347 passing events and exit -15 remain an unqualified diagnostic. No passing
case from that interrupted command is carried into acceptance.
The identical complete 881-event selector passed with a measured 120m
watchdog under `issue174-combined-2026-12-04-linux-race-v15-r5-120m`.
All 881 expected events passed, zero skips/failures, exit 0; exact inventory
matched, no data race was detected, and source hashes matched before and after.
Only the watchdog changed. No partial-command passes or coverage were added.
The Windows launchers scope automatic-sleep requests to their own threads and
record restoration in their respective status receipts.

The [November 30 checkpoint](issue174-combined-qualification-2026-11-30.md)
retains the earlier sleeping-host interruption and exact-source reproduction.
No failed, interrupted or launch-failed command receives acceptance credit.

Consolidated machine-readable report:
`coverage/issue174-current-qualification-20261204.json`. All required native/race
controls qualified and all module rates exceed 95%. Overall acceptance remains
false: CLI failures, its affected Linux app gate and RF prerequisites remain.
The archive `coverage/issue174-qualification-evidence-2026-12-04-v15.zip`
retains frozen inputs, raw results, failed attempts and documentation; its
`.sha256` sidecar and `coverage/issue174-qualification-archive-20261204.json`
record the digest and verification of every member.

## Open requirements and review size

The four CLI leaf failures remain exactly
`TestIssue89CNLiquibaseBlobArtifacts/{--searchPath,--search-path}/{split-defaults,equals-defaults}`.
The user explicitly retained old and new requirements and kept CN05.1 dependent
on #173. C01 requires that actual dependency in the qualification source set;
its Linux app gate remains open. No search-path behavior is silently implemented
or assertions changed here. Current GitHub states were rechecked December 4:
#170, #171, #173 and #174 are open (read-only receipt in coverage).

RF01 valid transferred/released reads and RF02 legitimately closed nonstart
child remain unimplemented under the approved fixture contract's prerequisite
rule. See the [source audit](issue174-rf-prerequisite-audit-2026-11-30.md).
Passing active-consumer refusals and a 95% module rate do not close them.

The tree is too large for one comfortable review. The
[six-part PR proposal](issue174-pr-split-proposal-2026-12-04.md) preserves the
whole programme and its gates; no split has been applied. Roadmap completion
and a final/ready PR description wait for actual acceptance.
