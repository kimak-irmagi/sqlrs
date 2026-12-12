# #173: completion baseline and SP22 finding

Status: retained ordinary baseline and public-fixture discrepancy, followed by
approved December 8 implementation checkpoints below; not issue acceptance.
The original baseline predates the subsequent product/RF01/RF02 changes.
The #174 worktree remains preserved.

## Complete measured commands

Counts are Go test events including parents. Profiles are separate commands;
there is no platform, native/default or failed/successful-profile union.

| Source campaign | Pass / skip / fail | Covered / total statements |
| --- | --- | --- |
| Engine Windows, full module, December 7 | 3937 / 57 / 0 | 14529/18129 (80.1423%) |
| Engine Linux, full module, December 8, UID 1000 | 4013 / 53 / 0 | 14704/18280 (80.4376%) |
| Retained CLI Windows, December 6 | 3091 / 21 / 0 | 12316/12912 (95.3841%) |
| Retained CLI Linux, December 6 | 3117 / 38 / 0 | 12406/13121 (94.5507%) |

Engine commands use `go test ./... -p=1 -count=1 -timeout=40m -json
-coverpkg=./... -coverprofile=<owned output>`. Windows source hashes and Linux
host/stage hashes were unchanged. Go 1.25.5 and standard caches were retained.
The first full Linux command had no failing test events but two build failures
because a child `go` was absent from PATH; only the complete corrected rerun
qualifies the ordinary baseline. No cache override or test assertion changed.

Every measured production file still matches its inventory hash. New tagged
SP22 tests/embedded fixture evidence were added after the ordinary baseline;
this report does not call that baseline a final qualification of all new tests.
CLI figures are the retained frozen campaigns, not a new whole-source rerun.

At current denominators, engine module deficits to 95% are 2694/2662 Windows/
Linux statements. CLI Linux needs 59 overall, with larger affected-package
deficits. The [finite programme](issue173-completion-program-2026-12-07.md)
contains every below-threshold package and the exact ranked file/range inventory.
The two dependency boundaries, new test families and removals are proposals,
not implementation permission inherited from #174.

## Public native preparation and confirmed reference rule

Prepared the previously approved SP22 test fixture for JHipster and both
MobilityData routes: pinned Git blobs, embedded existing full oracles, exact raw
journal comparison, cache/reuse and normal cleanup. All upstream bytes remain
unchanged. The fixtures are not all executed/qualified yet.

Corrected D07 explicit roots passes all independent native JHipster 5.0.3
schema/checksum/raw-journal/seed-data assertions, then fails engine admission:
`Liquibase resource not found in selected roots`. This selected command has
**0 pass / 3 fail / 0 skip events** including parents; its profile is diagnostic.
The current collector treats omitted relativeToChangelogFile as true; the
unchanged public CSV references need root lookup. The native assertions are
known to have completed from the failure's control-flow position, not from an
invented passing test-event count.

Forty independent pinned update-sql reference observations now anchor the
correction, across five constructs and both 5.0.3/5.0.4:

- 10 omitted-attribute observations select root marker 1701, never adjacent 1702.
- 10 explicit-false observations select root marker 1701.
- 10 explicit-true observations select adjacent marker 1702.
- 10 omitted-attribute missing-root controls return the expected refusal despite
  a valid adjacent candidate. These nonzero exits are expected reference
  controls, not failing product tests or migration success.

Input/output hashes and commands are retained separately in reference v2/v4.
Both runs prove their own exact-owned-container cleanup. A later independent
Docker inventory also found zero containers for either reference-owner label.
Earlier invalid XML/attribute/command-position preparation observations are
retained separately and receive no native/product/coverage credit.

The [ND01–ND03 / RF01–RF02 proposal](issue173-relative-default-alignment-2026-12-08.md)
preserves both existing containing-directory scenarios with explicit true.
Only those two ready-fixture edits are requested; no expectation is weakened.
Both this proposal and the finite coverage programme were reviewed without
remaining known P0–P2 proposal findings. User consent is still required by
AGENTS §§1/2/4/6 before their dependent changes.

## Evidence and remaining gates

Machine checkpoint: `coverage/issue173-completion-checkpoint-20261208.json`.
Ordinary evidence: `issue173-full-engine-windows-baseline-v1-20261207.*`,
`issue173-full-engine-linux-baseline-v2-20261207.*`; detailed zero-hit source
ranges: `*.residual-inventory.json`; finite family/range allocation:
`issue173-completion-backlog-20261208.json`. SP22 preparation receipt:
`issue173-sp22-preparation-current-20261208.json`; actual admission failure:
`issue173-public-native-windows-preparation-v3-20261208.*`. Native root-default
observations: `issue173-relative-default-reference-v2-20261208/results.json`;
explicit/negative controls: `issue173-relative-default-reference-v4-20261208/results.json`.

Next: decide the native-default contradiction; complete public product/native
qualification; execute the approved residual programme if consent is granted;
perform complete final Windows/Linux CLI/engine qualification. Native Linux
mount/UID/private-parent observations and applicable performance/delivery gates
remain explicit. K2/K3/K4 continuation still requires #170 authority; no dispatcher,
test skip or refusal-as-success is introduced. Roadmap, issue closure and final
PR acceptance are not claimed.


## Independent SP22 continuation while proposals await consent

D08 MobilityData **user, explicit roots** passed: **3 pass / 0 fail / 0 skip
events**, including parents, on the pinned PostGIS/PostgreSQL 15.13 image.
The test verifies all 12 changesets against the independent native/fixed full
oracle and raw journal, one reusable runner/DB, warm cache without new SQL,
normal deletion of all published instances and zero owned containers before
fallback. Code/JDBC/public input/image inventories remain unchanged. Evidence:
`coverage/issue173-public-native-windows-user-v1-20261208.*`; receipt:
`coverage/issue173-sp22-user-checkpoint-20261208.json`. This selected success
does not qualify empty-override, the 102-change main route, JHipster product
success or Linux. Long main-route fixture/command budgets still need validating;
the small base fixture has a 15-minute context. No approved timing gate is waived.
The two architecture/test-contradiction decisions remain pending.


## Approved programme: first implementation checkpoint, December 8

The user approved ND01–ND03/RF01–RF02 and all F01–F15, dependencies and three
named removals. The exact message timestamp is unavailable; consent is dated
2026-12-08 Asia/Novosibirsk. Approval does not waive existing completion gates.

Both new 135-case collector matrices first reproduce the omitted-default bug:
90 passing and 46 failing events each (45 failing cases plus parent). The first
engine preparation diagnostic had a digest-prefix mistake in the new fixture;
the corrected red command is v2. After fixing both defaults, the complete CLI
Liquibase package has 433 passing events; engine matrix plus source-closure
regressions has 153. No failures or skips occur in these green commands. Only
RF01/RF02 ready fixture attributes changed; their assertions remain.

F01 reused four audited disposal/selected-failure/published-failure matrices
without changing their code: 124 passing events. F04 first fails to compile
without ManagedAccess; after adding the approved immutable dependency, its eight
checks pass. Four prepare native calls now use the default-preserving adapter.
No SQLite panic infrastructure or dispatcher was imported. Evidence and limits:
[checkpoint](../../coverage/issue173-approved-program-first-checkpoint-20261208.json).
These are intermediate Windows checks, not complete module/OS qualification.


## Queue and public-native checkpoint, December 8

The complete current Windows queue command passed **5264 events, zero failures
or skips**, with Go reporting **89.9%**. The expected relative-path profile is
absent, so no exact statement numerator or per-line qualification is claimed.
The live worker command exposed PowerShell splitting `-coverprofile=` from its
relative path; subsequent commands use Python argument arrays and absolute paths.
Its production
queue sources still match the baseline: the gain comes from normal-history
requirement matrices rather than removing guards. The minimum remains 95%; this
package profile is not merged with any other command. The first preparation
command lacked an observation helper and failed to build; v2 is the complete
passing command. No constructed consumer history or driver panic was imported.

Public D07 JHipster explicit roots now passes normal admission, actual migration,
full independent native/fixed schema and checksum oracles, exact raw journal
identities and seed rows, cache reuse, normal retirement and zero owned resources
before fallback cleanup. Three passing events include the parent events, not
three independent public cases. Inputs/images remain unchanged for that command.
It includes the default-preserving ManagedAccess adapter; later provider changes
still need final current-source native qualification. D07 empty override and
the remaining D08 variants/OS gates remain open.

[Separate-command receipt](../../coverage/issue173-queue-native-checkpoint-20261208.json).
F07/F08 provider regression commands passed: FileOps 100%, inputbundle 94.8%,
driverbundle 97.9%, effectiveconfig 97.3%. These are internal checkpoints;
F01–F15 and the complete-module/platform/performance gates remain unfinished.

## Settings and provider checkpoint, December 8

Approved RD01–RD02 now pass all seven retained-defaults scenarios (eight pass
events including their parent), preserving exact properties, failed-result
emptiness and immutable-view verification. The fixture uses a real prepared
request; the digest oracle independently encodes the documented compound
identity and checks the literal binding. Altering the binding must refuse.
No product change was needed for this alignment.

The provider command `issue173-focused-providers-current-v2-20261208` passed
407 events without failures/skips, with unchanged source hashes and a real
absolute-path profile: 737/764 statements, 96.47% across its five packages.
Package results: FileOps and planningcodec 100%, driverbundle 97.89%,
effectiveconfig 97.31%, inputbundle 94.83%. Inputbundle remains below the package
minimum; subsequently added ancestor-collision checks are not included in this
measurement. These results do not qualify the whole engine or Linux.

## Full Windows CLI checkpoint, December 8

`issue173-cli-windows-current-v5-20261208` passed 3254 events, skipped 21 and
failed none, with the complete 565-file input inventory unchanged. Its own
cross-package profile covers 12344/12915 statements (95.58%). The package
minimum remains unmet for app, discover, enginebin, inputset, inputset/liquibase,
pathutil and refctx. Subsequent CI/CR/CF/CN reuse and F11/F14 tests are not part
of this measurement; their feedback and Linux measurements remain pending.

`issue173-focused-orchestration-current-v2-20261208` passed all 85 events with
no skips/failures and unchanged sources. It includes projection ownership and
native Windows sharing denials, entropy refusals, supported planning observer
roles, host conversion boundaries and selected topology. The first attempt
failed to build because a test-only capacity error helper was missing; this
diagnostic is retained separately. No new product boundary was needed.

## Full Windows engine checkpoint, December 8

`issue173-full-engine-windows-current-v2-20261208` passed 10232 events, skipped
57 and failed none. The complete input inventory remained unchanged. Its own
cross-package profile covers **17011/18169 statements (93.63%)**, versus 80.14%
at the retained Windows baseline. All packages except prepare and queue meet
95%; prepare covers 6194/6731 (92.02%), queue 3801/4135 (91.92%). The module
needs 250 additional covered statements at this denominator; package deficits
are independently 201 and 128. These are measured deficits, not predictions of
test gains, and the programme is unfinished.

The immutable per-line inventory is
`coverage/issue173-full-engine-windows-current-v2-20261208.residual-inventory.json`.
Its leading file is session disposal (113 uncovered statements), followed by
source closure (61). Unavailable #170 producer/continuation authority remains
separate from ordinary negative-observation coverage.

Subsequent F05 stopped-session checks reproduced eight retired/foreign read
failures in failure/cancellation, while the existing finish matrix stayed green.
Both callers now validate identity before replacing the local cleanup locator.
`issue173-focused-finish-session-green-v1-20261208` passes all 75 events without
failures/skips and with unchanged inputs. The prior full-module profile predates
this narrow correction; it is retained as a checkpoint, not final qualification.

## Subsequent F05/F06 feedback, December 8

Publication had the same local-locator loss at its initial and post-resume
session reads. Fourteen negative observations reproduced it (15 failed events
including the parent). Both reads now validate identity and the selected state
before assignment/credential activation. The unchanged assertion matrix passes
all 15 events, and the connected workflow/cache/prefix/failure/cancellation/
fresh-suffix regression command passes all 58 events. These are separate
commands; no profile union is used.

F06 exact closure/witness/CAS-only controls pass 21 events. The explicit-missing
defaults fixture prepares a real valid explicit request before removing the
file. Actual Windows source sharing refusals plus those controls pass 26 events.
The non-root Linux source campaign passes 27 events under UID 1000, with its
859-file host/staged inventories unchanged. It covers actual permissions for
defaults/main/leaf/includeAll/search-root inputs. No collector FileOps was added.

Five normal-writer typed metadata refusal cases pass six events; the separate
stopped-unknown consumer case remains dependent on unavailable #170 authority.
Existing shared psql manager/execution/capacity scenarios pass 23 and 15 events
in two selected commands. They are ordinary existing psql behavior, not proof
of Liquibase restart continuation.

SP22 D07 JHipster `empty_override` passed its independent native/product schema,
checksum/raw journal/data oracles, cache reuse and normal zero-owned cleanup.
Its three pass events represent one case plus parents. Source/public input/image
hashes were unchanged for that command. It predates the subsequent publication
guard correction, so final current-source native qualification remains required.

## Full Linux engine checkpoint and CLI alignment

`issue173-full-engine-linux-current-v3-20261208` completed with 10,368 pass
events, 53 skips and no failures under UID 1000. All 861 host/staged inputs
retained their hashes. Its independent cross-package profile covers
17,221/18,322 statements (93.9908306953%). Only prepare (6,228/6,719;
92.6923649353%) and queue (3,809/4,135; 92.1160822249%) remain below 95%.
The immutable residual inventory contains exact ranges and source hashes.
This checkpoint does not meet the module/package minimum and is not final
native or performance qualification.

LC01–LC03 were approved on December 8 and implemented as specified in the
paired alignment plan. F14 additionally uses real Windows sharing denial and
non-root Linux permission controls for executable/JDBC reads and bundle stat,
with intact/restored controls and unchanged owned bytes.
`issue173-focused-cli-consumers-current-v2-20261208` passes all 334 events
with no failures/skips, unchanged source inputs and an actual profile. This is
selected CLI feedback; complete platform measurements remain separate.

## Complete CLI measurements after LC01–LC03

| Independent command | Pass / skip / fail events | Covered / total statements | Module coverage | Packages below 95% |
| --- | --- | --- | --- | --- |
| `issue173-cli-windows-current-v6-20261208` | 3,429 / 21 / 0 | 12,478 / 12,915 | 96.6163375919% | pathutil 26/29 (89.6551724138%) |
| `issue173-cli-linux-current-v3-20261208` | 3,475 / 38 / 0 | 12,582 / 13,124 | 95.8701615361% | daemon 448/496 (90.3225806452%); pathutil 26/29 (89.6551724138%) |

Both 585-file inventories remained unchanged. All other CLI packages now meet
95% in each corresponding command. The source-hashed residual inventories
remain separate; no platform or native profile union is used. Linux daemon's
largest residual is the Windows-only attach/retry code guarded by runtime.GOOS;
existing injectable collaborators do not make that branch executable on Linux.
Pathutil includes a proved unreachable post-Clean empty guard and the opposite
OS equality branch. No extra dead-code removal or platform refactor is inferred
from the three approved marshal removals or these measured percentages.

The separately audited malformed-checksum fallback reuse passes all five events
in `issue173-engine-selection-checksum-fallback-current-v1-20261208`, with
unchanged inputs. This retains four malformed SQL/checksum cases and the valid
control; it does not import the adjacent obsolete argument-form expectations.

## Current-source SP22 JHipster explicit roots

`issue173-public-native-windows-jhipster-explicit-current-v2-20261208` and
`issue173-public-linux-jhipster-explicit-current-v1-20261208` each pass their
one D07 explicit-roots case (three events including parents), with no failures
or skips. Both independently compare native/product schema, checksum/raw
journal/data, reuse the cache and require normal zero-owned cleanup before
fallback. Source/public input/image inventories remain unchanged. The Linux
command runs under UID 1000 on a frozen 1,001-file ext4 copy. These commands
postdate the publication identity correction; other SP22 variants/routes and
the existing D/V suites remain separately required.

## First complete MobilityData main qualification

`issue173-public-native-windows-mobility-main-explicit-current-v1-20261208`
passes D08 main with explicit roots: one case, three pass events including
parents, no failures or skips. All 102 SQL invocations share one session runner
and one working database; native/fixed schema, checksum and raw journal oracles
match. Warm reuse executes no additional SQL. Normal retirement and zero-owned
cleanup are checked before fallback. Source/public input hashes and pinned
images remain unchanged. This is functional qualification, not a #89 latency
benchmark. Other main/user variants and Linux remain separately required.

After this command completed, seven new ordinary test files were adopted from
the reviewed F01/F02/F05/F06/F07 drafts. They add normal-writer association,
ordinary settlement, existing managed CloseObserver, native Windows/Linux
projection refusals, provider helper IO and structured source-grammar controls.
No product file changed; their execution results are recorded separately.

The seven-file feedback passes 69 events on Windows and 65 on Linux, without
failures/skips. Linux uses UID 1000 and retains all 869 host/staged input hashes.
All reused assertions remain intact; no product correction was needed. The
production-equivalence receipt checks all 322 non-test backend inputs against
the three successful native manifests. Only test files were added afterward;
per-command test inventories and profiles remain explicit and separate.
These selected profiles do not establish module coverage. Complete engine
remeasurement follows on the now expanded ordinary suite.

## Complete Windows engine after ordinary followup

`issue173-full-engine-windows-current-v3-20261208` passes 10,404 events,
skips 57 and has no failures; all source inputs remain unchanged. Its complete
independent profile covers 17,122/18,171 statements (94.2270651037%), with a
141-statement module deficit to 95%. Prepare is 6,273/6,733 (93.1679786128%;
124 more statements needed); queue is 3,833/4,135 (92.6964933495%; 96 needed).
Every other engine package meets 95%. This is a completed checkpoint, not
acceptance: the package/module minima remain unmet. The full Linux command on
the same input set is running; selected/native profiles are not added to it.

## Complete Linux engine after ordinary followup

`issue173-full-engine-linux-current-v4-20261208` passes 10,438 events,
skips 53 and has no failures under UID 1000. All 869 host/staged inputs remain
unchanged. Its separate profile covers 17,281/18,322 statements
(94.3183058618%): a 125-statement module deficit to 95%. Prepare is
6,264/6,719 (93.2281589522%; 120 more needed); queue is 3,833/4,135
(92.6964933495%; 96 needed). Every other engine package meets 95%.
The immutable range inventory is preserved before any further product changes.

Three subsequent F08 test files exercise corrupted admitted settings/declaration
metadata, eligible absolute main with inherited roots and real OS read refusal.
They use a real captured view after the test-owned original project is moved;
existing files prevent unrelated missing-file errors from masking confinement
guards. These test-only additions do not change product inputs. Their selected
feedback is separate from the complete profiles above.

F08 feedback passes all 17 events on each OS without failures/skips. Linux
runs under UID 1000 with all 872 input hashes unchanged. The real read refusals
recover the same admitted properties/digest after releasing the native handle
or restoring permission. No product correction was required. The complete
profiles above predate only these test additions and are not recomputed by
adding the focused profiles.

## Current-source JHipster empty override

`issue173-public-native-windows-jhipster-empty-current-v2-20261208` and
`issue173-public-linux-jhipster-empty-current-v1-20261208` each pass one D07
empty-override case (three events including parents), with no failures/skips.
They retain native/fixed schema, checksum/raw journal, seed data, warm cache
and normal zero-owned cleanup checks. Source/public input hashes and pinned
images remain unchanged; Linux uses UID 1000 and a frozen 1,011-file copy.
All four JHipster OS/selection combinations have now passed against unchanged
production inputs. Other public routes/variants and existing D/V suites remain
separate gates. The R/O/P amendment remains proposed pending user decision.

`issue173-public-native-windows-mobility-user-explicit-current-v2-20261208`
also passes its 12-step D08 user explicit-roots workload (three events including
parents), without failures/skips. Native/fixed schema/checksum/raw journal,
one reused session/database, warm cache without SQL replay and normal zero-owned
cleanup all pass. Source/public input hashes and pinned images remain unchanged.

The other D08 user combinations also pass (one case/three events each, no
failures/skips): `issue173-public-linux-mobility-user-explicit-current-v1-20261208`,
`issue173-public-native-windows-mobility-user-empty-current-v1-20261208`, and
`issue173-public-linux-mobility-user-empty-current-v1-20261208`. Linux runs use
UID 1000 and frozen 1,011-file copies. Source/public input hashes and images
remain unchanged. Thus all eight JHipster/user OS/selection combinations pass,
plus the Windows explicit-roots main 102-step workload described above.

Remaining native qualification: Windows main empty override, both Linux main
variants, current-source existing D01–D03/V01–V18 suites and applicable baseline/
performance gates. Final requalification should use the settled product inputs
after the proposed boundary decision. This does not close #173, waive minima
or resolve unavailable #170/#171 producer/continuation obligations.

The R/O/P approval question was submitted with the reviewed paired amendment.
No R/O/P implementation or new fixture exception has been applied. All owned
Go campaigns at this checkpoint have completed; no qualification process is
left running while the design decision is pending.


After the checkpoint above, the user approved R/O/P (2026-12-08). Implementation starts with the approved tests; earlier percentages remain historical and do not include these changes. Native gates and #170/#171 remain open.


## Approved R/O/P implementation checkpoint

R is implemented with six test files, deduplicating only previously imported
inventory/field helpers. The initial Windows build exposed one now-unused import;
removing it changed no assertion. Corrected Windows and non-root Linux commands
both pass **587 / 0 / 0** test events (pass/skip/fail). All schema guards and
independent inventories including sqlite_sequence remain active. No consumer
product change or deferred producer/dispatcher was needed.

O was test-first: the first command failed to build at the absent IO interfaces,
service capability and factory. The bounded implementation then passed **903 / 0 /
0** events on Windows and **693 / 0 / 0** on Linux UID 1000. Platform traversal and
read-only removal traces differ; neither command skips a new case. Source input
hashes remain unchanged during each run. Marker sync/lost-reply/reopen, immutable
capability lifetime, unlocked validation, complete-before-delete checks, exact
cleanup continuation and connected helper/settings/state-marker refusals pass.
Source collector, PublishView/ExpectedDigest and CAS provider code were not changed
by O. Existing protected/planned provider implementation was already identical;
only its owner-selected factory and call sites were added.

P03 tests were built before product changes. Equality and daemon attach/retry
bodies now compile in their applicable platform files. The Windows mismatch body
is preserved mechanically, with only local declaration/indentation changed;
common code outside ensureWSLStoreMount is identical. The exact post-Clean guard
is the only removal. Complete CLI and engine measurements are pending; focused
results above do not qualify module coverage or native continuation.

Evidence stems: `issue173-rop-r-{windows,linux}-current-v{2,1}-20261208`,
`issue173-rop-o-{windows,linux}-current-v1-20261208`; reuse receipts and extraction
review are retained under coverage. Earlier module percentages remain historical.


Complete Windows CLI after P: **3,429 pass / 21 skip / 0 fail**, 590 input files
unchanged. One full-module profile covers **12,483/12,918 statements (96.6326%)**;
**every package meets 95%**. Pathutil is **25/26 (96.1538%)** and daemon
**488/505 (96.6337%)**. Existing Windows WSL tests pass unchanged. The retained
skips are reported, not counted as coverage. Evidence:
`issue173-cli-windows-rop-v1-20261208.*`. Complete Linux CLI and engine campaigns
remain pending; this does not qualify native acceptance or #170/#171 continuation.


Complete Linux CLI after P, UID 1000: **3,479 pass / 38 skip / 0 fail**, 590
host/stage inputs unchanged. Coverage is **12,583/13,091 (96.1195%)**, and every
package meets 95%. New non-Windows refusals add four passing events. Evidence:
`issue173-cli-linux-rop-v1-20261208.*`.

Complete Windows engine after R/O: **11,911 pass / 57 skip / 0 fail**;
**17,309/18,215 (95.0261%)** overall. Queue is **3,934/4,135 (95.1391%)**.
Prepare remains **6,351/6,768 (93.8387%)**, requiring 79 more covered statements
for its package minimum; every other package meets 95%. The largest remaining
range files are source closure (38 statements/108 range lines), execution
(41/101), planning capture reconciliation (47/92), planning read (12/83),
manager (27/78), and Liquibase (26/73). Detailed immutable per-range evidence:
`issue173-full-engine-windows-rop-v1-20261208.residual-inventory.json`. Overall
95% is not sufficient while prepare remains below its minimum. Linux engine
qualification is still running; no current native/continuation credit is added.

Acceptance review separately found the already-approved full task/state/cache
part of SP13/SP14 still needed implementation. Unit identity/cache pairs,
captured-consumer refusals and the actual historical normal-producer native
case are drafted under existing SP13/SP14/F04/F06 authorization. They have not
been added to Go inputs while the current complete campaigns are frozen.


Complete Linux engine R/O checkpoint, UID 1000: **11,735 pass / 53 skip / 0
fail**, 885 host/stage inputs unchanged. Coverage is **17,469/18,366 (95.1160%)**.
Only prepare is below its package minimum: **6,343/6,754 (93.9147%)**, deficit
74 statements. Evidence: `issue173-full-engine-linux-rop-v1-20261208.*`.

After all frozen commands ended, the approved identity/captured-consumer tests
were added. The first Windows command passed 19 events and failed the equals
spelling leaf plus its parent: all three cached steps were accepted, but raw
normalized argv produced a different generic step execution digest, preventing
exact full-cache preview-DB disposal. The caller now supplies canonical logical
argv as JSON to ProjectLiquibaseStepBinding; stored provenance and SQL authority
checks are unchanged. The complete selected rerun passes **21 / 0 / 0** events.
Evidence: `issue173-engine-selection-full-identity-current-v{1,2}-20261208.*`.
This product fix postdates the full module checkpoints, so they remain historical
coverage witnesses rather than final-source qualification. Linux focused and
native/final full qualification remain pending.


### SP14 native legacy cache and F05 Windows filesystem controls

Windows `issue173-legacy-native-windows-current-v2-20261208` passed the one
current native consumer test with zero skips/failures. Its separately verified
historical child passed one test with zero skips/failures. The actual old
cold/warm producer, normal instance deletion and runtime absence retained three
sealed states. The current service reopened that same physical managed root,
validated the retained seals/markers/bindings, ran all three SQL steps afresh,
kept the same target/image/JDBC pins and `lb-container-v2`, left all old state and
execution history unchanged and never queried an old state cache key. Source
inventories and image pins remained unchanged. Parent/child profiles are not
combined. The published current instance is retained as the successful result;
temporary runtimes were independently absent before the owned fallback.

The retained failed v1 run had a valid producer but an invalid whole-store copy:
BaseOperation refused the changed absolute target before SQL. The v4 fixture
manifest changes only the newly added producer test to parent-owned in-place
reopen; all 689 historical source files remain unchanged. See the fixture ADR.
Linux UID1000 qualification is running independently.

Windows `issue173-engine-selection-filesystem-windows-current-v1-20261208`
passed six events without skips/failures (all three selectors and their three
enumeration cases). Real owned share-denial handles caused store/cache listing,
stale-lock deletion and base reset to fail without data loss or unauthorized
callback/InitBase; each recovered after release. Source hashes were unchanged.
This is focused F05 evidence, not a complete ordinary/native coverage profile.


Linux UID1000 `issue173-legacy-native-linux-current-v1-20261208` also passed:
one parent consumer and separately verified one historical producer, no
skip/failure. All 1720 frozen inputs and image pins remained unchanged. This
independently qualifies the same SP14 historical-cache observations on Linux;
Windows/Linux/child profiles remain separate. Full ordinary module coverage and
other native/performance/dependency gates are still open.


### Current Windows native requalification and F05 coordinator feedback

`issue173-native-windows-final-v1-20261208` completed three separate commands:
EngineNative 5 pass, NativeComparison 111 pass (V01–V18 for 5.0.3 and 5.0.4),
and Baseline 1 pass; zero skips/failures. Each kept its own profile. The complete
source inventory and image pins were unchanged across all three. This qualifies
the selected D01–D03/reference/baseline observations, not the still-open native
mount/UID/private-parent, public workload, recovery or performance gates. The
companion toolchain observation is explicitly time-labelled during the matrix;
it is not a fabricated before-command hash.

`issue173-engine-selection-coordinator-windows-current-v1-20261208` passed 25
F05 events without skips/failures and with unchanged source hashes. Covering
mounts were refused before intent; caller env ownership, exact running reuse,
ambiguous post-start readback and failed reconciliation writer/start cuts kept
the expected phases/locators and stopped later actions. The guarded real-SQLite
store-validation test retained only its public nonterminal pause, sanitized
error and exact event, preserving other job fields/authority with zero runtime
or access calls. No product correction or assertion change was needed. Linux
UID1000 selected feedback is running. These profiles are not full-package or
full-module coverage.


### Complete prepare checkpoint and remaining ordinary requirements

`issue173-prepare-windows-current-v1-20261208`: all 3338 test events passed,
24 skipped, no failures; complete input inventory unchanged. Prepare itself
covered **6377 / 6769 statements = 94.2088934850%**, needing 54 more statements
for its package threshold. This was one complete prepare-package command with
cross-package instrumentation, **not** a new complete-module baseline: partial
counts in other instrumented packages are not qualification results. No focused
or native profile is added to it. Its largest remaining prepare files are
source_closure, execution, planning_capture_reconcile (#170), manager and
liquibase; the detailed immutable inventory records exact ranges. Subsequent
F06 recursive/absolute-reference cases postdate this checkpoint.

`issue173-coordinator-linux-current-v1-20261208` independently passed the same
25 F05 events as Windows, UID1000, no skips/failures; all 892 host/stage inputs
were unchanged. No product correction or assertion change was needed.

`issue173-source-isolation-windows-current-v1-20261208` passed D01's remaining
native protection observation, zero skips/failures. All three actual Java
children had real/effective/saved/filesystem UID/GID1001; exact parent source
binds were read-only, writes were refused and logical parent cwd matched
admission. Original source bytes/permissions and private parent mode stayed
unchanged. Public deletion completed; recorded native allocations were absent
and independent complete Docker-ID inventory had no additions before fallback.
Source inventories/image pins unchanged. No ptrace capability or UID1001 observer
was introduced during capture. Linux UID1000 observation is running separately.

`issue173-engine-selection-recursive-closure-windows-current-v1-20261208` passed
four F06 events, no skips/failures, unchanged hashes: exact recursive includeAll
files/hashes/required parents and CAS-only restore after the owned source moved;
nested unsupported loader and outside absolute reference refused with sentinels
preserved. No product correction or existing-test change was needed.


Linux D01 v1 (`issue173-source-isolation-linux-current-v1-20261208`) failed
before SQL: the nested t.TempDir child was 0755, so the owner-private host-parent
prerequisite was not established. No native success/skip is credited. The fixture
now explicitly chmods only its own Linux parent to 0700 before preparation;
the unchanged assertions still require product preservation of private mode,
source bytes, actual child UID and all cleanup observations. A frozen v1/current
v2 diff receipt proves this sole setup change. No product code or assertion was
changed; Linux v2 runs independently, with failed v1 retained.


### Continuation across midnight, December 9 (Asia/Novosibirsk)

Linux UID1000 D01 v2 (`issue173-source-isolation-linux-current-v2-20261208`)
passed one native case without skips/failures after explicit owned private-parent
setup. Actual three Java UID/GID observations, read-only binds, unchanged source
and private mode, public deletion and independent zero-additional-container
inventory all passed. All 1033 input hashes and image pins remained unchanged.
The failed v1 prerequisite remains a separate failure, not merged evidence.
The sole setup correction is Linux-only; Windows v1 asserted the same protections
and passed before that setup correction. Neither run changes a product default.

Linux `issue173-recursive-closure-linux-current-v1-20261208` independently passed
four F06 events, no skips/failures, with unchanged host/stage inputs. Windows
`issue173-engine-selection-source-namespace-windows-current-v1-20261209` passed
three F06/SP19 events without skips/failures: logical source namespace and
relative parent escape could not grant a root, and all sentinels remained intact.
No product code or existing assertion changed. Linux namespace feedback is
running before the next complete prepare-package checkpoint.


### Complete Linux prepare checkpoint and model/owner feedback

`issue173-full-engine-linux-prepare-current-v1-20261209` passed 3126 events,
22 skipped, zero failures, UID1000; all 896 host/stage inputs unchanged.
Prepare covered **6367 / 6755 statements = 94.2561065877%**, with a measured
51-statement package deficit. This is a complete prepare-package checkpoint;
other transitive package percentages are partial, not a module baseline. The
immutable range inventory was generated before subsequent ordinary test files.

The F06/SP19 namespace controls separately passed Linux (three events, no
skip/failure). The nonportable-cwd case separately passed Linux (one event,
no skip/failure). No product correction was necessary.

`issue173-engine-selection-lexical-coordinates-windows-current-v1-20261209`
passed eight events, and `issue173-lexical-coordinates-linux-current-v1-20261209`
passed seven; neither skipped or failed, hashes unchanged. These are pure
metadata-model observations: stable literal logical paths after relocation,
shared ancestors/repeated roots, incomparable same-volume frames and mismatched
queries; Windows includes declared cross-volume naming/unknown-volume refusal.
No nonexistent drive was treated as a native source permission.

`issue173-engine-selection-projection-boundary-windows-current-v1-20261209`
passed 12 events, zero skips/failures, unchanged hashes. Repeated marked sync
failure/lost reply retained immutable marker bytes and retried the same locator;
actual cancellation after a native removal stopped the next checkpoint and
cleanup resumed. Native directory-to-file corruption denied deletion/absence
with sentinels intact. Real-SQLite service cases rejected relative/changed roots
and stale capabilities, and cancelled gate acquisition preserved independence
and retry without any durable mutation.

Linux `issue173-projection-boundary-linux-current-v1-20261209` passed 17 events,
zero skips/failures, with unchanged host/stage inputs: the same 12 owner/service
events and five existing Linux enumeration-refusal events selected by the pattern.
These are separate OS observations, not a combined coverage profile.

### Current Linux native requalification

The three frozen, non-root Linux campaigns independently passed with no skips
or failures: `issue173-native-linux-engine-current-v1-20261209` (five events),
`issue173-native-linux-comparison-current-v1-20261209` (111 events), and
`issue173-native-linux-baseline-current-v1-20261209` (one event). Each retained
all 1038 source hashes and image pins. These qualify their exact native suites;
public-project workloads and module coverage remain separate gates.
UC01–UC19 cleanup is proposed, not implemented or credited; all existing
functional/native/coverage requirements remain.


Linux public JHipster explicit-roots requalification
(`issue173-public-linux-jhipster-explicit-current-v1-20261209`) passed three
events without skips/failures under UID1000. All 1038 source hashes and image
pins remained unchanged. This is the exact D07 explicit-roots observation;
other variants, projects and platforms remain separately qualified.


The three F04/F06/F07 explicit-defaults and restored-manifest controls passed
Windows (`issue173-engine-selection-defaults-consumer-windows-current-v1-20261209`)
and Linux UID1000 (`issue173-defaults-consumer-linux-current-v1-20261209`),
three events each, no skips/failures and unchanged inputs. Linux runner metadata
retained a copied projection classification string; the separate scope-correction
receipt points to the exact recorded selectors/raw events without rewriting them.
No product change was needed.

The December 9 CLI input audit independently compared both complete retained
ROP manifests with the current 590-file input set. Neither OS has added, removed
or changed inputs. Retained CLI results remain applicable to those unchanged
inputs; this audit is not a new test campaign or a union of profiles.


### First Linux full MobilityData main qualification

`issue173-public-linux-mobility-main-explicit-current-v1-20261209` passed the
full D08 main explicit-roots case under UID1000: three events including parents,
zero skips/failures, 1138.40 seconds for the exact case. All 102 real steps,
independent native/product schema/checksum/raw-journal oracles, one reusable
runner/database, warm-cache zero additional SQL and normal zero-owned cleanup
before fallback passed. All 1039 input hashes and image pins remained unchanged.
This closes that previously unrun combination only; the two main empty-override
platform combinations and remaining current-source public qualification stay
separate. No source, workload, assertion or time budget was reduced.


## December 10: UC approval and continued qualification

The user approved UC01–UC19 and the exact reviewed patch on 2026-12-10
(Asia/Novosibirsk; exact message time unavailable). Both decisions are recorded
in [the ADR](../adr/2026-12-10-issue173-closed-contract-cleanup.md). All nine
applied files match the reviewed candidate hashes after gofmt normalized line
endings. The two constructor signatures and bodies are unchanged; no existing
assertion was changed or skipped. The focused Windows command
`issue173-engine-selection-uc-windows-current-v1-20261210` passed 36 events,
zero skips/failures. The complete Windows engine coverage campaign is running;
no new total is inferred from this focused result.

The previously launched Linux main empty-override campaign
`issue173-public-linux-mobility-main-empty-current-v1-20261209` completed before
UC changes: one full 102-step D08 case, three pass events including parents,
zero skips/failures, 984.06 seconds, UID1000. All 1039 inputs and pinned images
were unchanged. Independent schema/checksum/raw-journal comparison, one reused
runner/database, warm-cache zero additional SQL and normal cleanup before
fallback passed. Windows main empty override remains unrun. This receipt is
explicitly pre-UC and does not qualify later source changes.

Russian documentation received an editorial review to replace unnecessary
English prose while preserving test names, pinned hashes, evidence references
and requirements. The earlier unapproved UC status belongs to its dated
checkpoint, not the current approved decision.

## December 11: complete Windows qualification after UC01–UC19

`issue173-full-engine-windows-uc-v1-20261210` completed successfully: 11993
pass events including parents, 57 skips and no failures. The command tested
the complete engine module with cross-package instrumentation. All source
inputs remained unchanged. Its own profile covers 17353 of 18175 statements
(95.4773039890%); all 31 instrumented packages meet 95%. In particular,
`prepare` covers 6394 of 6728 statements (95.0356718193%). The retained
`.residual-inventory.json` identifies every uncovered range against the
matching source hashes. No focused, Linux or native profile was added.

The separate complete Linux campaign
`issue173-full-engine-linux-uc-v1-20261211` passed 11811 events / 53 skips,
no failures, under UID1000. All 901 source hashes and host inputs remained
unchanged. Its own profile covers 17499/18326 statements (95.4872858234%).
Thirty of 31 packages meet 95%; `prepare` remains 6372/6714 (94.9061662198%),
seven covered statements short of its minimum. Module success does not waive
that package gate. The serial qualification runner stopped at that assertion;
its later jobs did not start. No profiles were combined.

The reviewed [E01–E03/C01–C03 supplement](issue173-linux-prepare-residual-2026-12-11.md)
was approved by the user on December 11 under AGENTS §6; the decision is
recorded in [the ADR](../adr/2026-12-11-issue173-prepare-residual.md).
Independently, the previously unrun complete Windows main empty-override case
`issue173-public-native-windows-main-empty-uc-v1-20261211` passed all 102 steps,
three events including parents, zero skips/failures, 2589.63 seconds for the case.
All 900 engine/runtime/support inputs, 138 public files and image pins remained
unchanged. Independent schema/checksum/raw-journal comparison, reusable runner
and database, zero additional SQL on a warm cache and normal zero-owned cleanup
before fallback passed. This qualifies the exact post-UC case before the new
residual test files were added. It does not qualify
other current-source native/public workloads, performance or #170/#171 continuation.

The December 11 CLI audit independently rechecked both complete 590-file
inventories after UC: no added, removed or changed inputs. Retained CLI profiles
remain applicable; this is not a new test campaign. The Windows engine skip
inventory contains the same 57 test names as the complete ROP baseline, with
no additions or removals. Each actual reason is retained separately. The terminal
event inventory preserves all 12050 outcomes, including 11271 observed leaves;
parent and leaf counts are distinct and neither implies requirement coverage.

### Approved residual tests

E01–E03/C01–C03 are implemented in two new test files; production sources and
ready tests were not changed. The new Windows setup initially used a legacy
job helper against managed constraints, then selected the managed execution
route for a standalone component test. Both failed diagnostic receipts are
retained (`residual-windows-v1`/`v2`, dated 20261211). The fixture was corrected
to the existing standalone constructor without disabling a managed service's
access authority. The successful command
`issue173-engine-selection-residual-windows-v3-20261211` passed five events,
zero skips/failures, with unchanged inputs. It proves E01/E02 component
contracts, not native or managed execution success.

The first Linux build identified a mistyped field in the new StateCreate
fixture; it produced no test qualification. After matching the current
`PrepareArgsNormalized` interface,
`issue173-selected-linux-residual-v2-20261211` passed all 12 selected events
under UID1000, zero skips/failures, all 903 inputs unchanged. Native permission
denials, original error/phase, unchanged SQLite rows and state bytes, foreign
sentinels, and refusal before eviction/SQL/publication passed. No product change
was needed. The complete Linux campaign
`issue173-full-engine-linux-residual-final-v1-20261211` is now running; focused
profiles are not added to the earlier totals. A serial runner will verify its
95% gates before running complete Windows qualification and the remaining F13
cases, stopping on failure. Pinned Windows/Linux Go binary hashes were rechecked.

### Complete Linux residual qualification

`issue173-full-engine-linux-residual-final-v1-20261211` completed: 11823 pass
events including parents, 53 skips, no failures, UID1000, all 903 source hashes
and host inputs unchanged. Coverage is 17512/18326 statements (95.5582232893%);
all 31 packages meet 95%, including prepare at 6386/6714 (95.1146857313%).
The exact profile hash and uncovered line witnesses are retained in its own
`.residual-inventory.json`. This resolves the measured Linux package deficit
without a production change or profile union. Further test expansion stops.
`issue173-full-engine-windows-residual-final-v1-20261211` is now running, followed
serially by the remaining existing F13/native/public cases.

### Complete Windows residual qualification

`issue173-full-engine-windows-residual-final-v1-20261211` completed: 11998 pass
events including parents, 57 skips, no failures, all source inputs unchanged.
Coverage is 17355/18175 statements (95.4883081155%); all 31 packages meet 95%,
including prepare at 6397/6728 (95.0802615933%). The profile SHA-256 is
`f7999a86ae29bb6398b0ad82ca2abcd6ec99f6bc7444cd184661c2170440a133`.
The terminal inventory retains 12055 outcomes, including 11275 leaves. The
57 skipped names exactly match ROP, with no additions or removals. Linux's
11876 outcomes include 11094 leaves; its 53 skipped names also exactly match ROP.
All ordinary coverage gates on both OSes are satisfied. Further coverage
expansion stops; the serial native/public qualification continues separately.

The retained Windows main empty-override receipt is classified by
`issue173-public-native-windows-main-empty-uc-v1-20261211.residual-test-addition-audit-v1.json`:
no changed or removed native inputs, only the two new residual test files.
The Linux-only file is excluded on Windows; the shared file introduces no
initializers, TestMain, import dependency or modification of an existing type's
methods. Its tests are outside the native selector. Public inputs and harness
hashes are unchanged. This reuses the exact functional receipt; it is neither
a fresh native run nor a performance or coverage measurement.

### Windows native qualification after the residual tests

`issue173-native-windows-uc-v1-20261211` passed all three separate suites:
EngineNative 5 events, NativeComparison 111 events, Baseline 1 event; no skips
or failures. All source inventories, hashes and pinned images remained unchanged.
The baseline case took 284.39 seconds. Separate profiles remain diagnostic;
these observations qualify ordinary execution/reference behavior, not recovery
or performance acceptance. Linux and the remaining F13 jobs continue serially.

## Final native/public qualification, December 11

The serial runner completed every planned campaign without failure. Separate
Linux EngineNative / NativeComparison / Baseline commands passed 5 / 111 / 1
events under UID1000, no skips/failures, with all 1042 inputs and image pins
unchanged. Exact stems are `issue173-native-linux-engine-uc-v1-20261211`,
`issue173-native-linux-comparison-uc-v1-20261211` and
`issue173-native-linux-baseline-uc-v1-20261211`. Together with the separate
Windows receipts above, these qualify the normal/reference native matrix on
both platforms. The 111 comparison events include 72 leaves, not 111 vectors.

D01 source isolation and SP14 actual historical-cache checks also passed on
both OSes, one parent test event per command, no skips/failures, unchanged inputs
and images. Stems: `issue173-source-isolation-windows-uc-v1-20261211`,
`issue173-source-isolation-linux-uc-v1-20261211`,
`issue173-legacy-native-windows-uc-v1-20261211`, and
`issue173-legacy-native-linux-uc-v1-20261211`. SP14 independently checks the
pinned legacy producer's real transcript before the current consumer proceeds;
its child events/profiles are not added to the parent or ordinary coverage.
The producer and consumer use the same physical store, with no copied-store
substitution. D01 retains actual runner identity/read-only mounts/private
parent and zero owned resources after normal deletion.

All twelve public cases passed, three events including parents and one leaf
each, zero skips/failures. Exact case durations in seconds are observations,
not comparative performance acceptance:

| Full project | Steps | Windows explicit roots | Windows empty override | Linux explicit roots | Linux empty override |
| --- | ---: | ---: | ---: | ---: | ---: |
| JHipster / Liquibase 5.0.3 | 8 | 257.93 | 230.63 | 122.12 | 122.74 |
| MobilityData user / Liquibase 5.0.4 | 12 | 336.17 | 326.87 | 143.69 | 144.67 |
| MobilityData main / Liquibase 5.0.4 | 102 | 2323.15 | 2589.63 | 1322.88 | 1746.63 |

Eleven cases were rerun after the residual tests. Windows main empty override
reuses its earlier post-UC receipt with the exact two-test-file relevance audit
above; it is not counted as a rerun. Raw ordered journals, checksums, independent
native/product schema/data, source bytes, shared runner/database, zero new SQL
on warm cache and normal zero-owned cleanup before fallback passed. No upstream
workload was reduced. All 138 pinned public files and image identities remained
unchanged. Every final command now has its own complete terminal/leaf inventory.

The exact registry is `coverage/issue173-final-qualification-index-20261211-v1.json`.
It retains separate raw-event hashes and inventories for 22 campaign records
plus the two unchanged complete CLI receipts. Its final audit rechecked all
903 ordinary engine inputs and both 590-file CLI inventories with no changes.
No profile union is used. API lint passed with one existing JSONValue number/integer overlap warning;
its schema is byte-equivalent to HEAD after line-ending normalization
(`issue173-openapi-warning-audit-20261211-v1.json`). Widdershins output equals the current
API guide ignoring line endings. The official schema generator repeated with
zero changes; its initial four apparent differences were line endings only.

### Remaining acceptance boundaries

Ordinary coverage, normal/reference native checks and the public-project
matrix are complete. SP17/SP20 native interrupted-work and cancellation/restart
continuation still require #170/#171 authority. SP10's external source_manifest
gateway deployment is outside local transport qualification. These are named
unmet prerequisites, not skipped successful scenarios. The accepted #89
performance decision applies only to #89; these functional durations establish
no #173 performance budget or comparative pass. No numeric #173 performance
criterion is invented here. The proposed delivery split remains unapproved.
The index supports review of the implemented scope and does not close #173 or
claim readiness to merge the full acceptance scope.

Final evidence is retained locally as
`coverage/issue173-final-evidence-20261211-v1.zip`, with a per-file SHA-256
manifest. It contains separate receipts, raw events, profiles, complete test
inventories, input manifests, runner scripts and the acceptance documents;
no failed diagnostic profile is presented as a qualified total.

## December 12 report correction

The December 11 report incorrectly promoted external source_manifest gateway
deployment into a #173 closure prerequisite. The actual issue and approved
delivery map explicitly exclude private-code/live-deployment dependencies; SP10
is an H-level public client/HTTP requirement already qualified by the complete
receipts. No live-gateway pass is claimed. The frozen v1 archive/index preserve
the original report; this correction changes only its scope classification.
The unresolved SP17/SP20 C-level continuation disposition is in the proposed
[closure boundary](issue173-closure-boundary-2026-12-12.md), not a newly passed test.

## Approved closure disposition, December 12

The user approved [the closure boundary](issue173-closure-boundary-2026-12-12.md):
close #173 after review, CI and merge on its qualified search-path scope. Retain
K2–K4/D04–D06 as mandatory unpassed #170 cases with dependent #171 authority;
these are no longer unresolved blockers of #173. No test or technical invariant
is removed, changed or skipped. External deployments are outside public scope.
All recorded test sources and receipts remain unchanged; this is an acceptance
ownership decision, not a new successful native or comparative performance run.

## Final PR review: F12 Git object format, December 12

Review found that materializeLiquibaseRefInputs always computed a SHA-1 Git
blob OID, falsely refusing selected bytes from SHA-256 repositories. This is
inside the approved F12 Git SHA-1/SHA-256 verification family, without a new
public option or component boundary. New test
`TestIssue173GitBlobStageObjectFormats` uses real SHA-1/SHA-256 repositories,
selected immutable commits and conflicting live bytes. Each format has a
successful selected-byte control and changed-read refusal; owned stage cleanup,
original live bytes and original object ID are checked. Existing tests are
unchanged and no contradiction was found. Test review found no remaining P0–P2.

The red receipt `issue173-git-object-format-windows-red-20261212` fails exactly
the unchanged SHA-256 case. The narrow fix chooses the algorithm from the saved
OID length with the same Git blob header, without another ref lookup or source
read. The unchanged test passes all five events, zero skips/failures, in
`issue173-git-object-format-windows-green-20261212`. The GitRevFileSystem comment
now describes both OID widths. Complete Windows/Linux CLI requalification is
running serially; earlier CLI results do not qualify the new source set.
Backend/runtime/native inputs are unchanged and will be independently audited.

## Final CLI qualification after the review fix

Both complete commands passed: Windows 3434 pass / 21 skip / 0 fail,
12485/12920 statements (96.6331269350%); Linux 3484 / 38 / 0,
12586/13093 (96.1277018254%). All 23 packages meet 95% separately on each OS.
Stems are `issue173-cli-windows-git-format-v1-20261212` and
`issue173-cli-linux-git-format-v1-20261212`; each 591-file snapshot stayed
unchanged during execution, and each skip set exactly matches ROP. These
supersede only the old CLI receipts, without profile union or a new native run.
One subsequent interface-comment line was corrected; non-comment bytes and
coverage line positions are unchanged, with exact qualified/current hashes in
`issue173-comment-only-source-audit-20261212-v1.json`. Published-commit CI is
still required. Engine/native executable inputs are unchanged. Final removal of an extra EOF
blank line in one test helper is separately audited in the portable record;
its test body and statement positions are unchanged.

The committed [portable record](issue173-qualification-2026-12-12.json) contains
all four ordinary results, separate package totals, raw-event/profile hashes,
22 native command receipts including 12 public cases, qualified source hashes,
toolchain/image pins and the accepted cross-delivery ownership. Its local-archive
reference is historical; old CLI results in that archive do not replace these
new final CLI receipts. Documentation pairing and whitespace checks pass.

## CI fixture correction, December 12

The first PR run (`48929601900`, head `a302077`) found physical-path alias
mismatches in CLI fixtures on macOS and Windows and in the macOS managed-store
startup fixture. macOS `/var` and Windows short temp names differed from the
canonical cwd/source paths. Fixture temp roots and the isolated staging namespace
now use `filepath.EvalSymlinks` before source construction. Scenarios, assertions,
explicit symlink negatives and product security checks are unchanged. The portable
record lists all changed test-source hashes; the local percentages above still
belong to their exact historical source snapshots. Current-head CI is required.

The unchanged runtime module also failed its Ubuntu fuzz check with
`context deadline exceeded` after the two-second mutation budget, without a
reported failing input. No runtime test, budget or workflow is changed; the next
full run must independently verify it.

The Windows slow engine group also reported F06/F08 sharing-denial failures.
Both original tests pass unchanged locally on Go 1.25.5 and 1.25.0, including
short TEMP paths with count coverage enabled. Their CI cause is not yet proven.
The existing exclusive-handle fixture now independently checks that `os.Open`
receives `ERROR_SHARING_VIOLATION` before returning control to the product call;
all original assertions remain. No runtime, product IO or CI budget is changed.

Focused local fixture checks passed: CLI 112 events and startup 62 events,
without skips or failures. These are regression checks, not replacement module
coverage profiles. The actual published head still requires full CI.

## CI missing-candidate boundary defect, December 12

The second run (`48932654386`, head `d2dd0cb`) passed the corrected app fixtures
and all runtime jobs, but alias/inputset tests still failed on macOS and Windows.
The initial fixture-only diagnosis was incomplete: the OS-backed Liquibase
collector canonicalized an existing workspace root but left a nonexistent search
candidate in its original path spelling, falsely reporting `outside_workspace`
instead of trying subsequent roots or returning a missing resource.

The existing alias and Liquibase tests reproduce this unchanged with short TEMP:
`issue173-ci-missing-candidate-short-red-windows-20261212-v1`. The collector now
uses the existing canonical boundary rule for both root and candidate, including
the existing parent of a missing path and preservation of significant whitespace.
Virtual filesystem coordinates and outside-root/symlink refusal requirements are
unchanged. The same tests pass 596 events / 2 existing skips / 0 failures in
`issue173-ci-missing-candidate-short-green-windows-20261212-v1`. No existing test
expectation was changed. This is inside approved SP05/SP06/F11 requirements.

The native Windows sharing fixtures additionally open the physical path spelling
and independently verify read denial; their original fault assertions remain.
Unexpectedly successful probe reads report both native file identities. The
cause of the hosted-runner sharing failures is not yet established. Full CLI
Windows/Linux qualification is running serially against frozen inputs; previous
CLI metrics do not qualify the changed collector source.

Review additionally caught a security regression in the unpublished first draft:
using a project-controlled child as a boundary probe could authorize an outside
resource. The retained SP05/F11 public-pipeline regression fails the draft and
passes the correction; the full Linux Liquibase package passes 464 events,
without skips/failures. Existing paths are now resolved directly and missing tails
through their parent, preserving exact names without probing a synthetic child.
See the [final boundary review](liquibase-search-path-tests.md#final-sp05f11-boundary-review-december-12).

The first full Windows physical-boundary command is invalid for acceptance:
its owned short TEMP was mistakenly inside the repository, so Git-negative
fixtures correctly discovered the enclosing repository (seven failed events
across four ready test groups). It is retained as diagnostic evidence, not a
coverage pass. The replacement v2 TEMP is independently verified outside Git.
No test assertion was changed to accommodate this orchestration error.

## Final physical-boundary qualification

The complete v2 commands passed separately: Windows 3434 pass / 21 skip / 0 fail,
12486/12921 statements (96.6333875087%); Linux 3487 / 38 / 0,
12587/13094 (96.1279975561%). Every one of 23 packages meets 95% on each OS.
Each 592-file source set stayed unchanged; skip inventories match the preceding
Git-format qualification and ROP exactly. These results supersede only the old
CLI receipts. No selected/native/cross-platform profile is added.

The refined native Windows sharing fixture passed 13 focused events on Go
1.25.0 with short TEMP outside Git, zero failures. This is a fault-fixture check,
not a replacement full engine profile. Comparing all original engine inputs
finds only three test-setup/EOF differences; engine product bytes are unchanged.
The selected native acceptance tests do not invoke the changed fault-fixture
helper. Original engine/native receipts remain separate with this applicability
audit, and actual-head CI remains mandatory.

The portable record preserves the superseded CLI epoch, current complete CLI
metrics/hashes, exact source deltas, red/green controls and the archive addendum
`issue173-boundary-evidence-20261212-v2.zip`: 1232 files, 7638718 bytes,
SHA-256 `f50532c1c0e7d962999365c8e174cd694af641e42375e9abd1413732eb7b4e80`.
Every archived file hash and ZIP CRC was verified. The older v1 archive is
immutable historical evidence; the invalid first physical-boundary attempt is
retained only as diagnostics. No failing command is relabeled as a pass.

## Scoped Windows sharing fixture, December 12

Run `48936270042` passed macOS/Linux CLI and all collector-boundary regressions,
but the hosted Windows artifact fixture still allowed a second open with the
same volume/file ID as its held native handle. Physical spelling was therefore
not the cause. The exact hosted behavior remains unproven; it is not credited
as a product read-failure pass.

The [test-only decision](../adr/2026-12-12-windows-read-denial-fixture.md) isolates
optional privileges in a private cloned token on the pinned test thread. The
owned file must be readable in this scope before acquiring its native handle;
the independent probe must then receive the original sharing refusal. The
process/original token is retained and the original thread token is restored
before thread reuse. All existing error/data/order/cleanup assertions remain.
Local Go 1.25.0 checks passed 3 artifact and 13 engine events, no failures.

Only two Windows test files changed after the complete v2 commands. CLI product
bytes and statement positions are unchanged; Linux does not compile the changed
Windows test file. The portable record lists this exact later source delta.
The earlier complete percentages remain tied to their own snapshots, with no
new profile union or fabricated rerun. Actual-head full CI is still required.

## Windows engine CI execution layout

Run `48937956762` passed all CLI/runtime/fast engine jobs, both other OS slow
groups, and the native Windows read-denial controls. The Windows prepare and
queue package timers expired after twenty minutes while current short cases
were still executing ordinary schema/SQL work. Earlier failed Windows CI runs
also contained these global package timeouts. They remain failed, incomplete
runs and are not accepted as coverage evidence.

The [execution-layout decision](../adr/2026-12-12-windows-engine-ci-isolation.md)
retains the previously approved twenty-minute CI ceiling. Windows prepare and
queue now run on separate workers; the remaining Windows slow packages run
serially. Linux/macOS selection and order, all tests/assertions, per-test limits,
real SQLite durability and 95% gates are unchanged. Static YAML parsing, Bash
syntax and dry execution of all eight matrix rows verify that every one of 31
packages appears exactly once per OS and every profile reaches the existing
collector. Validation record: `issue173-windows-ci-partition-20261212-v1.json`.
This changes only CI execution; the exact local profiles are not relabeled.

The first isolated-matrix run (`48940994225`) exposed a shell compatibility
error before macOS engine tests started: its Bash rejects the empty optional
argument array under nounset. The corrected command array always contains
`go test`; only Windows slow rows append `-p=1`. All eight host-Bash dry runs
verify nonempty command arrays, the unchanged exact package partition, limits
and artifact collection in `issue173-windows-ci-partition-20261212-v2.json`.
The v1 validation checked the host shell, not the native macOS shell; its failed
CI result remains diagnostic. Current macOS CI must confirm compatibility.

## Expanded-suite allowance after the isolated run

Run `48941488103` passed the complete isolated Windows prepare package and every
other test job; only queue exhausted the umbrella twenty-minute timer. Its
current case had run for less than a second, without a failing assertion. The
same case starts at 542.237 seconds of the successful 1014.197-second local
queue receipt, so the partial hosted run is not a complete qualification.

The [narrow execution allowance](../adr/2026-12-12-windows-coverage-suite-allowance.md)
aligns both isolated heavy Windows jobs with the bounded forty-minute allowance
already used by the approved complete qualification. The ordinary Windows slow
row stays at twenty minutes; other rows stay at ten. Tests, their own deadlines,
SQLite durability, package partition and 95% gates are unchanged. Only the old
aggregate allowance for these expanded suites is superseded; no Go source is
changed and no partial result is relabeled. Eight-row validation is retained in
`issue173-windows-ci-partition-20261212-v3.json`. Actual-head CI must finish.
