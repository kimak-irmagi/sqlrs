# Issue #174: current baseline and bounded continuation

> Current planning direction, 2026-11-18: the user rejected NW10–NW12 micro-iteration.
> Use the [approved complete programme](issue174-coverage-program-2026-11-18.md)
> and [current connected results](issue174-connected-results-2026-11-18.md);
> earlier results below are retained evidence, not authorization to continue small batches.

Status: the user approved fixture/mock adaptation without weakening checks on
2026-11-14 and selected CN05.1 as a retained dependency on #173. The bounded
independent fixture adaptation is implemented and measured; #174 is not
qualified or complete.

## Delivery and provenance

The starting source/test revision is
`45e281e` (the full authoritative revision is
recorded in the evidence manifest). The work branch is
`codex/issue174-coverage`, in the separate `taidon-issue174` worktree. The original
`taidon` working directory, including uncommitted and untracked work, is retained.

The [CLI programme](issue89-cli-coverage-followup-2026-10-27.md) and
[engine programme](liquibase-coverage-remediation-2026-10-19.md) were restored from
that local directory. Their approvals remain requirements, as stipulated by
[#174](https://github.com/kimak-irmagi/sqlrs/issues/174); their old percentages,
source coordinates and completion claims are historical. Missing historical
link targets are shown as text, rather than links to nonexistent files. Original
documents and byte hashes accompany the evidence.

All ten `issue89*_test.go` files were initially copied byte for byte. The only additional
test support is `issue174_search_operand_test.go`: it preserves the operand
observer previously shared with #173 tests, without importing that issue's
implementation. There are 40 inherited parent tests, with their subtests intact.
The original baseline archive preserves those bytes. The separately approved
fixture adaptation is recorded with fresh source/test hashes; it does not change
production code, existing main tests, requirement assertions or skips.

The baseline test processes loaded their package/source file lists before these
new files were added. Existing source/test files remained unchanged. Baseline
reports therefore describe main; the import build report describes the added
tests. Source manifests distinguish those sets. Neither a baseline pass nor
the previously approved status qualifies the newly imported suite.

## Current CLI measurements

Go 1.25.5, amd64; ordinary full `go test ./...`, `-count=1`, timeout 15m per
package, count coverage. Linux runs use Ubuntu WSL2; sources reside on `/mnt/c`.
This is Linux-process coverage, not qualification of every native filesystem,
WSL installation, Docker workflow or effective UID.

| Scope | Windows covered / total | Linux covered / total |
| --- | ---: | ---: |
| Entire CLI module | 11979 / 12583 = **95.1999%** | 12067 / 12792 = **94.3324%** |
| `internal/app` | 4512 / 4816 = **93.6877%** | 4664 / 5042 = **92.5030%** |
| `internal/cli` | 2165 / 2231 = **97.0417%** | 2153 / 2231 = **96.5038%** |

The Linux module needs at least 86 additional statements at its unchanged
denominator to reach 95%. This is an arithmetic bound, not a predicted gain.
The 100% target / 95% minimum and shared CI gates remain unchanged. No OS union,
focused-test percentage, unreachable-code deletion or denominator adjustment is
used to qualify these measurements.

Windows was launched with an unquoted PowerShell coverprofile argument; its
expanded command separated `.out -json` as test operands. Tests passed and the
profile is valid, at the literal extensionless path
`frontend/cli-go/coverage/issue174-windows`. Its captured output is plain text,
despite the `.jsonl` filename, and supplies no reliable per-test skip inventory.
This limitation is retained; the next full run must quote the profile argument.
The Linux JSON log retains 38 skip events, including ordinary environment and
opt-in limitations. Those skips are not native acceptance evidence.

Descending zero-hit block-intersected source-line ranking:

| File | Windows lines / statements | Linux lines / statements |
| --- | ---: | ---: |
| `internal/app/init.go` | 147 / 50 | 207 / 83 |
| `internal/app/ref_prepare.go` | 116 / 56 | 116 / 56 |
| `internal/daemon/orchestrator.go` | see inventory | 84 / 47 |
| `internal/inputset/liquibase/liquibase.go` | 74 / 27 | 74 / 27 |
| `internal/cli/commands_prepare.go` | 74 / 37 | 74 / 37 |
| `internal/alias/create.go` | 54 / 22 | 54 / 22 |
| `internal/app/user_org.go` | 54 / 22 | 54 / 22 |

These line counts describe intersections with zero-hit coverage blocks, not
executable-line coverage. JSON inventories preserve line/column ranges and
statement counts. Re-rank after each material completed iteration.

## Test import: concrete blockers and proposed adaptation

Before adaptation, the complete inherited selector failed at compilation.
The preserved compiler diagnostics identify these incompatibilities with main:

1. `issue89CNAuthManager.LoginGoogle` no longer implements `authManager`, which
   requires `LoginOIDC`.
2. The old provider `TokenEndpoint` no longer exists in either public client or
   session-provider configuration. Current discovery describes versioned OIDC
   installation exchange and refresh endpoints.
3. CI03 calls the absent `withBundledJDBCTestPayload` helper. Further inspection
   corrected the initial conclusion about the product hook: the verified JDBC
   reader and installer payload are still required; main already supplies
   `withVerifiedWSLDriverFixture` for this boundary.

Bounded adaptation, **approved by the user on 2026-11-14**:

- Retain every CN02/CN03 provider-loader, callback, refusal, output-failure and
  post-login reconciliation observation. Update only the mock method and
  supported OIDC fixture fields; assert the current public/session fields at
  each boundary. Do not restore the obsolete token exchange interface or add
  a product seam merely to satisfy old fixtures.
- Retain all six CI03 repair variants, exact configured-owner assertions and
  cleanup/config-preservation checks. Replace the old JDBC fixture name with
  `withVerifiedWSLDriverFixture`; retain the installer driver assertion and real
  verified-reader boundary. Do not introduce a no-op setup helper.
- Compile all ten files again, run the complete inherited selector and preserved
  existing controls, then run the entire CLI module on Windows and Linux with
  current per-line reports. Any further contradiction is presented for the
  user's decision before test changes.

### CN05.1 and #173

`TestIssue89CNLiquibaseBlobArtifacts` expects successful binding with a retained
empty search-path item and relative resource names. Main's current normalizer
and existing tests reject that input. This is a contract contradiction, not a
test fixture typo. Earlier SP/OT approvals belong to the separately delivered
#173 contract and do not make its missing implementation part of #174.

The user selected preserving both requirements, retaining the test as a dependency
on #173 and continuing independent #174 work. See the
[accepted decision](../adr/2026-11-14-issue174-search-path-dependency.md).
The test and existing assertions remain unchanged; full suites execute the
dependent case and retain its result. A non-green build/test result is recorded
honestly; this dependency cannot justify a passing #174 claim.

## Engine baseline and failure ownership

Per-package Windows/Linux commands collect ordinary full-package coverage and
JSON logs, each with a 15m timeout. A failed or timed-out package remains failed;
its profile is diagnostic only and is never pooled into qualifying evidence.
Native opt-in workloads are separate, not implied by the ordinary suite.

The original Windows `cmd/sqlrs-engine` run failed
`TestRunIdleTimeoutWaitsForInflightRequest`; a three-count isolated recheck also
failed. An unchanged single-count run with task-owned `TEMP`/`TMP` passed, as did
the ordinary Linux command package. Root cause is unproved; no timeout, assertion
or production behavior has been changed. Ownership: #174 for regression
diagnosis; any demonstrated runtime defect needs its own requirement-preserving
fix and verification. Neither an isolated pass nor a temporary-directory change
relabels the original full run green.

The remaining engine inventory and failures are recorded in the current evidence
manifest. Historical recovery, lifecycle, SQLite and search-path scenarios stay
assigned to #170, #171, #172 and #173 respectively. Missing old engine files are
not automatically dead code in the new implementation: trace each old requirement
to current callers and retained tests before proposing a new test or deletion.

All 29 engine packages completed on each OS. Windows failed the command package;
Linux failed `internal/prepare`: `TestExecuteLiquibaseStepRunError` expects
`JAVA_HOME=C:\Java`, whereas the WSL path conversion supplies `/mnt/c/Java`.
The assertion remains unchanged. The real Docker managed-access suite also failed
at its IPv6 SQL/replication proof, using immutable official image
`postgres@sha256:7352e0c4d62bbac8aa69d95e40220a60967c4a19f9c4f65b4d118175f7ce9e3b`.
This is a native failure, not a synthetic or skipped result; its infrastructure
versus product cause is not established.

Full engine profiles, **diagnostic only because their suites failed**, contain
13451 / 17093 = 78.6930% statements on Windows and 13620 / 17244 = 78.9840% on
Linux. There is no cross-OS or ordinary/native union. On both platforms the
largest uncovered files are:

| File under `internal/prepare` | Zero-hit lines | Uncovered statements |
| --- | ---: | ---: |
| `queue/completion_session_disposal_journal.go` | 771 | 385 |
| `liquibase_normal_worker.go` | 709 | 521 |
| `queue/completion_finalization_journal.go` | 402 | 191 |
| `liquibase_projection_owner.go` | 255 | 116 |

These supersede the old inventory's ordering. First trace the disposal journal's
uncovered requirements and current callers against the historical CP families
and #171 boundary. Do not import old implementation files, silently add a new
lifecycle feature, or remove retained reachable code to reach a percentage.
The portable JAVA_HOME fixture and IPv6/idle failure diagnoses require explicit
plans before any assertion, environment contract or product behavior is changed.

## Reproducible evidence

The [baseline JSON report](issue174-quality-evidence-2026-11-14.json) retains exact
block coordinates, per-file rankings, failed/skipped test records, source/test
hashes and separate baseline/import identities. The
[raw evidence archive](issue174-evidence-2026-11-14.zip) contains profiles, logs,
original restored tests/documents, source manifests and the acquisition/report
scripts. It includes failed setup/recheck attempts, not only successful runs.
Use the commands in `provenance.commands` and the archived scripts to reproduce
the baseline from the recorded main revision; the original import's compilation
failure is separately identified. The approved adaptation has its own evidence
below; the baseline report and archive are unchanged.

## Approved adaptation results

Only `issue89_cn_auth_requirements_test.go` and
`issue89_init_requirements_test.go` changed. Mock login uses `LoginOIDC`;
provider fixtures use discovery revision 2 and installation-owned exchange and
refresh URLs. Callback assertions compare the complete supported mapping,
including logout revocation. JSON-output tests use only a local reconciliation
server and assert one discovery/login/reconciliation plus the installation
binding. The old JDBC helper name now uses the existing verified-driver fixture;
all six CI03 variants and the installer driver assertion remain intact.

The 40 inherited parent names are unchanged. Full CLI runs executed all 24
packages on each OS; inherited cases introduced no skips:

| Run | Inherited parents passed / failed | Full result |
| --- | ---: | --- |
| Windows | 32 / 1 (33 platform-compiled parents) | FAIL: CN05.1 plus existing TTY spinner case |
| Linux, non-root | 39 / 1 | FAIL: CN05.1 only |
| Linux, UID 0 | 1 / 0, exact CF privilege-routing selector | PASS, not full-suite or coverage qualification |

CN05.1's four spelling variants remain unchanged and fail as expected from the
retained #173 dependency. Windows also failed the unchanged
`TestSourceSyncTTYProgressUsesDelayedSpinnerAndClears`: output was `"\r \r"`,
without the upload frame. Twenty isolated repetitions of that unchanged test
then passed; the full failure remains failed. Its 1ms timers and fixed 8ms sleep
make scheduling a candidate, not proof of a product regression or permission to
increase a timeout. A deterministic test correction needs separate approval.

| Diagnostic coverage | Windows | Linux |
| --- | ---: | ---: |
| Entire CLI | 12078 / 12583 = **95.9866%** | 12189 / 12792 = **95.2861%** |
| `internal/app` | 4611 / 4816 = **95.7434%** | 4786 / 5042 = **94.9226%** |

Production denominators are unchanged; covered CLI statements increased by 99
on Windows and 122 on Linux. Linux app still needs at least four more statements
at its current denominator for 95%. No such gain is promised by a proposed test.
These failed full-suite profiles are diagnostic only. Existing full-suite skip
events (21 Windows, 38 Linux) are retained; root/focused counts are not unioned.

The [adaptation JSON report](issue174-adaptation-evidence-2026-11-14.json) and
[raw archive](issue174-adaptation-evidence-2026-11-14.zip) preserve fresh build-time
hashes, all test events and zero-hit block coordinates. They verify all 1103
original main source/test files unchanged, eight inherited files byte-identical,
the two explicitly approved fixture changes, and unchanged parent-test names.
No engine code/test changed; its earlier ordinary/native failures remain open.
The [next bounded plan](issue174-next-iteration-2026-11-14.md) subsequently
received approval and was executed separately, as recorded below.

## Approved T01 and QD01–QD04 results

The user's “да” on 2026-11-14 approved the existing TTY test change and this
coverage iteration. T01 now observes a real upload frame within a finite failure
deadline, completes the operation and keeps its original upload/CR/no-ANSI
assertions. Its spinner is stopped even on an early test failure. No product
timer or implementation changed. T01 and the unchanged early-stop control each
passed 50 repetitions on Windows and Linux, then passed in both full CLI suites.

The four QD parent tests / 20 subtests pass on both OSes without new skips.
Owned real SQLite fixtures cover exact authority before verifier calls,
refusal/cancellation, first-time preservation, multi-slot retirement, immutable
published-prune history and full before/after inventories through an independent
connection. Real statement ABORT, COMMIT BUSY and committed-but-lost replies are
distinct from unreadable/contradictory settlement. No native verifier is retried
to reconcile a write reply. Verifier doubles qualify queue ordering/identity,
not actual Docker absence. No product change was needed to satisfy these tests.

| Full scope | Windows | Linux |
| --- | --- | --- |
| CLI, all 24 packages | FAIL: CN05.1 only; 2922 pass / 5 fail / 21 skip events | FAIL: CN05.1 only; 2966 / 5 / 38 |
| Complete prepare + queue packages | PASS; 1384 / 0 / 24 | FAIL: existing `TestExecuteLiquibaseStepRunError` only; 1388 / 1 / 22 |
| New QD tests within full packages | 24 / 0 / 0 | 24 / 0 / 0 |

Event counts include parents and children. Queue itself passes on both platforms.
Linux prepare still expects raw `C:\Java` in an ambient WSL fixture and receives
`/mnt/c/Java`; that existing test is unchanged. Previous idle-timeout and native
IPv6 failures remain in the baseline; neither is rerun or declared fixed here.

| Measured Go statement coverage | Windows | Linux |
| --- | ---: | ---: |
| Entire CLI, failed-suite diagnostic | 12087 / 12583 = **96.0582%** | 12189 / 12792 = **95.2861%** |
| CLI app, failed-suite diagnostic | 4620 / 4816 = **95.9302%** | 4786 / 5042 = **94.9226%** |
| Queue package | 2441 / 4136 = **59.0184%** | 2441 / 4136 = **59.0184%** |
| Prepare package | 4582 / 5838 = **78.4858%** | 4573 / 5824 = **78.5199%**, failed-suite diagnostic |

Queue's previous complete-package measurement was 2327 / 4136 = 56.2621%.
Its new run covers 114 additional statements. The targeted disposal file drops
from 385 to 297 missing statements and 771 to 670 zero-hit block-intersected
source lines. Denominators are unchanged for each platform. No module-wide
engine result is inferred from the two affected packages, and no profiles are
unioned across commands or OSes. Coverage remains below acceptance requirements;
Linux app still needs four statements for its package minimum.

The new [JSON report](issue174-disposal-evidence-2026-11-14.json) and
[raw archive](issue174-disposal-evidence-2026-11-14.zip) freeze all 1115 Go/build
input hashes, exact commands/toolchains, raw profiles/events and per-line block
coordinates. Only the approved TTY file differs among the original 1103 main
files; all inherited tests remain unchanged since adaptation. Archive SHA-256:
`4D428E8F29DCB620F8F2A6116059DB435057F142BE6A148DEA96EDB62F3D2A63`.
Baseline and adaptation evidence remain unchanged. The initial QD development
failure used the wrong draft prune-kind expectation; its log is retained and
the final test checks the schema's exact `path_absent` value and full history.

Fresh affected-package rankings put `liquibase_normal_worker.go` first on both
OSes (709 block-intersected zero-hit lines / 521 missing statements), then the
disposal journal (670 / 297). The
[next proposed worker iteration](issue174-worker-iteration-2026-11-14.md) starts
with that file and separately fixes the ambient-WSL test fixture under explicit
approval. It is not implemented by the completed T01/QD batch.

## Approved J01 and NW01–NW03 results, 2026-11-15

The user approved “Утверждаю J01 и NW01–NW03”. Review of existing mapping,
coordinator, planning-transfer and QD controls found no contradiction. J01 adds
only explicit non-WSL setup to the existing run-error test; all original inputs
and assertions remain. Its new independent WSL/Linux-executable counterpart
checks exact conversion, one runner call and the same public execution error.
The old Linux JAVA_HOME failure now passes; mapping controls remain unchanged.

NW01 checks planning/session absence authority and exact DB-before-runner probe
order. NW02 exercises every disposal refusal boundary, real owned operation
retirement, fresh final absence and actual local cleanup errors. NW03 checks
known failure and accepted cancellation through finalization, missing/unreadable
stopped session, safe stop-error categories and original journal error causes.
Cancellation begins with an already-cancelled caller context and verifies the
independent finite cleanup deadline. No production change was needed.

The real operation/protected/helper files belong to each fixture. Observing
journal/runtime doubles qualify worker identity/order and stopping on refusal;
they do not certify SQLite finalization or Docker absence. The unchanged real
SQLite QD suite is rerun separately within the full packages.

| Complete affected-package run | Windows | Linux |
| --- | ---: | ---: |
| prepare and queue | PASS: 1480 pass / 0 fail / 24 skip events | PASS: 1485 / 0 / 22 |
| J01 + NW cases, including existing run-error parent | 97 / 0 / 0 | 97 / 0 / 0 |
| prepare statements | 4690 / 5838 = **80.3357%** | 4681 / 5824 = **80.3743%** |
| queue statements | 2441 / 4136 = **59.0184%** | 2441 / 4136 = **59.0184%** |

Counts include parent/subtest events. Ninety-six events are new tests; the 97th
is the existing J01 parent. There are no new skips. Prepare covers 108 additional
statements on each OS at unchanged platform denominators. In the targeted worker,
missing statements fall from 521 to 439, and zero-hit block-intersected source
lines from 709 to 591. The next largest file is now the disposal journal (670
lines / 297 statements); the worker remains second. No whole-engine percentage
is inferred from these two packages, and no old/new/OS profiles are unioned.

The [worker JSON report](issue174-worker-evidence-2026-11-15.json) and
[raw archive](issue174-worker-evidence-2026-11-15.zip) preserve all 1116 Go/build
input hashes, commands/toolchains, complete events, profiles and per-line block
coordinates. Since QD, only the approved existing run-error fixture and one new
worker test file changed. All product sources and CLI files remain unchanged;
baseline/adaptation/disposal evidence is preserved. Archive SHA-256:
`899C4C2DE0D7826E7DF78616E86433CE157015C6A9828B61E76A90D0F7053D45`.

The CLI was not rerun because none of its inputs changed; its retained CN05.1
dependency and Linux app gap remain open. Prior idle-timeout and native IPv6
failures are not rerun or declared fixed. Coverage still fails acceptance, so
the [next selected-failure proposal](issue174-selected-failure-iteration-2026-11-15.md)
requires a new approval. J01/NW approval does not authorize that iteration.

## Approved QF01–QF04 results, 2026-11-15

The user approved “Утверждаю QF01–QF04”. Existing planning-transfer, prune and
working-handoff assertions were reviewed without finding a contradiction.
One new test file exercises the selected-failure path with actual SQLite:
effect-free complete owner reads; safe zero authority on wrong/unreadable intent
or begin/query/stream/commit refusal; exact stopped-chain disposal and first-time
preservation; physical absence before logical retirement; and the two writers'
statement/COMMIT/settlement boundaries.

The fixture completes the genuine planning journal and transfers its retained
DB into the first normal session, then records an unsuccessful child and selects
the immutable failure. Its unrelated original job and completed planning history
survive every full-inventory assertion. Refused/cancelled verifiers change no
rows. Capture retirement alone leaves the child unresolved; logical retirement
changes the exact owner/child rows and adds only the required checksummed,
owner-scoped linked evidence. A repeated completed retirement performs no new
native observation. Verifier doubles qualify metadata, not Docker absence.

| Complete affected-package run | Windows | Linux |
| --- | ---: | ---: |
| prepare and queue | PASS: 1531 pass / 0 fail / 24 skip events | PASS: 1536 / 0 / 22 |
| QF parent/subtest events | 51 / 0 / 0 | 51 / 0 / 0 |
| prepare statements | 4690 / 5838 = **80.3357%** | 4682 / 5824 = **80.3915%** |
| queue statements | 2608 / 4136 = **63.0561%** | 2608 / 4136 = **63.0561%** |

All four QF parents and 47 subtests pass without new skips. Queue covers 167
additional statements at its unchanged denominator. The unchanged Linux prepare
suite happened to cover one extra statement; this is not attributed to a new
prepare requirement or test. In the targeted disposal file, missing statements
fall from 297 to 231 and zero-hit block-intersected lines from 670 to 509.
Normal worker is now first (591 lines / 439 statements), disposal journal second.
No whole-engine percentage or old/new/OS/profile union is used for acceptance.

The [QF JSON report](issue174-failure-evidence-2026-11-15.json) and
[raw archive](issue174-failure-evidence-2026-11-15.zip) freeze all 1117 Go/build
input hashes, commands/toolchains, events, per-line profiles and three failed
development attempts. Those attempts first lacked completed planning authority,
then incorrectly assumed a single owner row / transformed unrelated rows.
Final assertions preserve the complete planning and unrelated-job inventories.
Trial logs are not claimed to have final-source provenance. All 1116 previous
Go/build files, including every existing test, remain unchanged. Archive SHA-256:
`F5FB90215B4AF727FBEE1DB5423A8F144F75CF043B835D08EB4AE2A03B03E08B`.
All preceding evidence files remain unchanged.

Coverage still misses acceptance. The next
[startup/step proposal](issue174-startup-step-iteration-2026-11-15.md) targets the
new highest-ranked source and requires separate approval. QF approval does not
authorize its execution. CLI CN05.1/#173, Linux app and prior idle/native failures
remain open; unchanged CLI and other engine/native scopes were not rerun.

## Approved NW04–NW06 results, 2026-11-17

The user approved the [startup/step scope](issue174-startup-step-iteration-2026-11-15.md)
with “да”. NW04 and reachable NW05/NW06 boundaries are implemented. A missing
session exposed loss of the cleanup locator; worker reads now validate exact
identity before assignment and preserve reached journal errors (unchanged CT08).
The new file covers owned inputs, retained startup/readiness, refusal boundaries,
invocation uncertainty and known child failure. Existing tests are unchanged.

Complete prepare/queue pass on Windows (1556 pass / 0 fail / 24 skip events) and
Linux (1561 / 0 / 22). The 25 new events pass on both without skips. Prepare is
4787/5842 = **81.9411%** on Windows, 4779/5828 = **82.0007%** on Linux; queue is
unchanged at 2608/4136 = **63.0561%**. The worker gap is 495 zero-hit intersected
source lines / 367 statements, down from 591 / 439. Disposal journal is first
at 509 / 231. No whole-engine rate or profile union is inferred.

Fresh native-success startup and post-native-proof resume/snapshot/quiescence
cases remain explicitly **unqualified**. The direct native verifier has no
substitutable consumer interface; no fake proof, seam or new skip was introduced.
Those cases need separately reviewed native fixtures, as recorded in the plan.
This is partial NW05/NW06 qualification, not completion of their native cases.

The [startup JSON report](issue174-startup-evidence-2026-11-17.json) and
[archive](issue174-startup-evidence-2026-11-17.zip) preserve 1118 build-input hashes,
complete final events/profiles, development failures and the interrupted Linux
trial. The first full run exposed CT08 and was fixed without changing that test;
the WSL toolchain was restored inside the test invocation after temporary files
disappeared between invocations. All earlier evidence remains unchanged.
Archive SHA-256: `4D7CF05D11975A8D3878D69B1A75AA54A770169F20CB5DB4645E6CFBD9F3CE31`.

Acceptance remains unmet. [QP01–QP03](issue174-published-disposal-iteration-2026-11-17.md)
is a concrete proposal for the highest-ranked remaining file, requiring separate
approval under §§2/6. CLI, other engine/native scopes and their existing failures
were not rerun or declared resolved. #174 and the roadmap remain open.

## Approved QP01–QP03 results, 2026-11-17 (recorded 2026-11-18)

The user approved “Утверждаю QP01–QP03”. The
[published-disposal plan](issue174-published-disposal-iteration-2026-11-17.md)
is implemented without changing any previous source/test. Three new parents and
27 subtests qualify final-publication authority, repeat exclusions, real SQLite
statement/COMMIT settlement and exact DB-before-capture absence ordering. Full
inventories preserve unrelated job/planning history and confirmed prune evidence.
The pending restore uses a genuinely published source and the current guarded
SQL interface; verifier doubles qualify metadata/order, not Docker absence.

Complete prepare/queue pass on Windows (1586 pass / 0 fail / 24 skip events) and
Linux (1591 / 0 / 22), with 30 new pass events and no new skips on each OS. Queue
is **2639/4136 = 63.8056%**, up 31 statements at the same denominator. Prepare is
4788/5842 = **81.9582%** Windows, 4779/5828 = **82.0007%** Linux. The unchanged
Windows prepare suite covered one extra statement; this is not a QP requirement
or coverage gain. No whole-engine percentage or profile union is inferred.

Disposal journal's gap falls from 509 lines / 231 statements to 457 / 200.
Normal worker is first again at 495 / 367; finalization journal is third at
402 / 191. Lines mean source intersections with zero-hit blocks, not an
executable-line percentage. The [next NW07–NW09 proposal](issue174-worker-continuation-2026-11-17.md)
targets the first file and requires separate approval under §§2/6.

The [QP JSON report](issue174-published-evidence-2026-11-17.json) and
[raw archive](issue174-published-evidence-2026-11-17.zip) retain 1119 build-input
hashes, complete events/profiles, toolchains and both passing development trials.
All 1118 previous inputs and previous evidence remain unchanged; ZIP entries
were verified against the staged originals. Archive SHA-256:
`B6E5B4951323373061303770795A391066A5E5ACB683CA9A7A10D3B63B8ED732`.

Coverage remains below 95%; #174 and roadmap acceptance remain open. The pending
native-success NW05/NW06, CLI CN05.1/#173, Linux app and previous idle/native
failures are neither rerun nor declared resolved by this metadata batch.

## Approved NW07–NW09 results, 2026-11-18

The user approved “Утверждаю NW07–NW09”. The
[worker continuation plan](issue174-worker-continuation-2026-11-17.md) is implemented
in one new file, without changing any previous source/test. The three parents and
34 subtests qualify honest admission pause and failed cost outcome without host
fallback, managed sealed cache hit/miss with canonical decision/outcome references,
and exact transferred-parent absence without DB disposal. Public pause events
retain safe diagnostics; real admission/CAS locators and state/access/marker checks
remain active. Decision/finalization observers qualify consumer order, not SQL
durability; native observations are not fabricated.

Full prepare/queue pass on Windows (1623 pass / 0 fail / 24 skip events) and
Linux (1628 / 0 / 22). Each has 37 new pass events without skips. Prepare is
**4848/5842 = 82.9853%** Windows and **4839/5828 = 83.0302%** Linux: 60 additional
statements per OS at unchanged denominators. Queue remains **2639/4136 = 63.8056%**.
No whole-engine rate or profile/OS union is used for acceptance.

Worker's gap falls from 495 source-block-intersected zero-hit lines / 367 missing
statements to 446 / 330. Disposal journal becomes first at 457 / 200, followed by
worker and finalization journal (402 / 191). These intersections are not an
executable-line percentage. The [PF01–PF03 proposal](issue174-published-failure-iteration-2026-11-18.md)
targets the first file and explicitly documents original publication authority
vs subsequent selected failure; it requires a new approval before implementation.

The [continuation JSON report](issue174-continuation-evidence-2026-11-18.json) and
[archive](issue174-continuation-evidence-2026-11-18.zip) retain 1120 build-input
hashes, complete events/profiles, commands/toolchains and all three passing
development runs. All 1119 prior inputs and previous evidence remain unchanged;
all ZIP entries were verified against staged originals. Archive SHA-256:
`D819EBD0C32447798548ECD0B7D7D17F64EA35174B9B7FC23183B3CF3E7CC2DE`.

Acceptance remains below 95%; #174 and the roadmap remain open. Pending native
NW05/NW06, CLI CN05.1/#173, Linux app and prior idle/native failures are neither
rerun nor declared resolved by this batch.

## Bounded delivery and approval gates

Use a CLI restoration/adaptation PR first, then separately review engine batches
ranked by current uncovered requirements. This keeps the inherited cross-package
programme from becoming one unreviewable PR. No further remediation iteration,
source removal, authentication redesign or product test seam is implicitly
authorized by this baseline.

The fixture/mock adaptation above and CN05.1 disposition are now approved.
Repository `AGENTS.md` section 4 explicitly prohibits changing tests
without the user's request; section 2 requires a user decision for contradictory
tests. Section 6 requires approval for a measured next coverage iteration.
Approvals cover the bounded adaptation, T01/QD, J01/NW, QF and the measured
startup/step iteration (with explicit pending native cases), QP01–QP03 and NW07–NW09, not
indefinite further iterations.
The roadmap is not marked complete and #174 remains open while coverage,
regressions and the retained dependency remain unresolved.

## Approved PF storage requirement (2026-11-18)

The existing publication disposal remains bound to its original state, runtime
and first timestamp when a later failure is selected. The immutable selected
failure independently remains the job outcome. Logical retirement preserves
already published child resolutions, state/execution bindings and linked evidence.
PF qualifies existing queue APIs; it adds no worker call path or recovery dispatch.
The user approved PF01–PF03 on 2026-11-18; the results below complete this batch.

## Approved PF01–PF03 results, 2026-11-18

PF01–PF03 are implemented in one new queue test file. Existing QF/QP and handoff
assertions have no contradiction; all 1120 prior Go/build inputs are unchanged.
The real three-publication fixture saves publication disposal before selecting
failure. Complete inventories preserve original authority/time/runtime, published
resolutions, immutable state/execution/evidence, current failure and unrelated
planning/job history. No new logical-disposal evidence is invented for already
published children. Existing evidence checksums and FK integrity are verified.
Metadata verifiers qualify identity/order only; no worker path or native proof
was added. Both focused development runs pass.

| Full prepare/queue | Windows | Linux |
| --- | ---: | ---: |
| Pass / fail / skip events | 1642 / 0 / 24 | 1647 / 0 / 22 |
| New PF events | 19 / 0 / 0 | 19 / 0 / 0 |
| prepare statements | 4848/5842 = 82.9853% | 4838/5828 = 83.0130% |
| queue statements | 2656/4136 = 64.2166% | 2656/4136 = 64.2166% |

Queue adds 17 statements at the same denominator. Disposal journal falls from
457 zero-hit block-intersected source lines / 200 missing statements to 418 / 185.
Worker is now first at 446 / 330, finalization journal third at 402 / 191.
Source-block line intersections are not executable-line coverage. The unchanged
Linux prepare package varies by one covered statement from the previous run;
this is not attributed to the new queue tests. No profile/OS union or whole-engine
coverage is inferred.

The [report](issue174-published-failure-evidence-2026-11-18.json) and
[archive](issue174-published-failure-evidence-2026-11-18.zip) retain 1121 build-input
hashes, complete logs/profiles, detailed blocks and both development runs.
Archive SHA-256: `10F3AD38B86A65CA8E117B01A76E3BCD1721A0B35AA61B91126FAEE8F0FDC420`.
Coverage remains below 95%; #174/roadmap and earlier CLI/native gates remain open.
The [NW10–NW12 proposal](issue174-publication-boundary-iteration-2026-11-18.md)
requires a new approval before implementation.
