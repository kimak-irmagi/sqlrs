# Liquibase search-path test amendment

> Closure disposition approved 2026-12-12: [SP17/SP20 native continuation](issue173-closure-boundary-2026-12-12.md)
> K2–K4/D04–D06 remains mandatory in #170 with dependent #171 lifecycle
> authority. #173 closes on qualified saved-binding and normal search-path
> behavior; no native recovery success or test removal is claimed.

Current implementation/qualification status is indexed in the
[December 9 acceptance checkpoint](issue173-acceptance-checkpoint-2026-12-09.md).
Dated failures below retain their original pre-implementation scope; they do
not override later immutable campaign results or close outstanding gates.

> Delivery scope updated 2026-11-06: #173 expanded conformance; accepted normal inputs remain correct in #89.
> The [approved delivery map](liquibase-delivery-split.md) supersedes earlier
> all-in-#89 completion assignments, not technical invariants or test approvals.

Status: test list and bounded OT01–OT11 changes approved by the user's "ок"
after the approval question; test-first implementation started on 2026-10-28
following the updated client date. Based on the approved
[component/API/admission-JSON design](liquibase-search-path-component-amendment.md).
OT12 stays unchanged. Supplemental OT13 was explicitly approved on 2026-10-28.
Additional old-test contradictions need supplemental approval.
This extends #89 and supersedes CN05.1's contradictory fixture only **after**
test approval. It does not reset or close the outstanding #89 release gates.
Sections 6–10 below are mandatory refinements, not optional examples. The
source-precedence correction was accepted on 2026-10-27; this list and its
bounded OT01–OT11 changes are approved; implementation is in progress, not qualified.

## 1. Scope, fixtures and independent oracles

- H: hermetic Go tests through existing parser, filesystem, transport, bundle,
  SQLite and runtime boundaries. The CLI and engine consume the same fixed
  conformance data but compute results independently. Expected values come
  from the contract/native observations, not from the implementation under test.
- C: actual trusted Liquibase container, pinned image digest, verified JDBC and
  owned PostgreSQL. Native reference uses the same Liquibase version and
  logical tree. Reference CLI execution is a test oracle, never a host-runner
  product fallback. Cover the characterized 5.0.3 and 5.0.4 where their runner
  artifacts are available; missing artifacts are an incomplete gate, not a
  successful skip or permission to substitute another version.
- Public, repository-owned fixtures only. No private izess input, checkout,
  endpoint, token or runtime dependency. Remote contract tests use an in-process
  server/source store. The izess issue is coordination, not test acceptance.
- Each failure case has a positive control and checks the original failure,
  exact boundary reached, SQL/container launch count where relevant, retained
  recovery ownership and actual owned-stage cleanup. No sleeps, call-number
  failure injection, invented production hooks or arbitrary helper-only success.
- These are **24 test families**, not 24 leaf cases. Name every matrix member
  in test output and the eventual evidence registry. Do not claim the previous
  registry leaf count remains unchanged; recount after the tests exist.

## 2. Required matrices

### CLI values (SP01)

For both spellings `--search-path` / `--searchPath`, and split / equals forms,
cover: omitted (once), exactly empty, ASCII spaces, `.`, `db`, `db,,shared`,
`db, ,shared`, `,db`, `db,`, `db,,,`, `db, `, `,`, `,,`, and `, `.
Assert the mode and exact ordered logical roots. `db,` differs from `db, `;
`,` differs from omission; empty CLI is not explicit cwd. Repeated roots retain
their order. NBSP at a token boundary is not ASCII-trimmed; use a real named
directory/control so the test does not confuse preservation with lookup error.
Missing split operand remains an error; an existing empty operand is valid.

### Precedence (SP02–SP03)

Cross absent/empty/nonempty CLI with absent/empty/nonempty/comma-only defaults;
add space-only CLI overriding nonempty defaults, explicit zero roots overriding
defaults, and `db, ` as CLI versus the same bytes in properties. Cover explicit
and automatically discovered defaults. For `liquibase.searchPath` / `searchPath`,
cover each alone, both declaration orders, the prefixed key empty while the
unprefixed key is nonempty, and repeated same-key assignments in both orders.
The [additional native reference](liquibase-search-path-testplan-review-evidence-2026-10-27.json)
now determines the two-key-empty outcome: the nonempty unprefixed key is used.
The corresponding correction to the previously approved prose was explicitly
accepted by the user, but is not implemented. Selected changelogFile aliases receive the
same one-time projection checks, including CLI changelog overriding defaults.

## 3. Test families and observable acceptance

| ID / level / owner | Requirement and cases | Observable acceptance |
| --- | --- | --- |
| SP01 / H / CLI inputset + engine prepare | Full CLI-value matrix above; exact operand preservation. | Both independently produce the required mode/order; no global Unicode/whole-list trim; absence never inferred from slice length. |
| SP02 / H+C / inputset + effectiveconfig | Precedence and property-alias matrix above. | Same effective roots and selected changelog in collection and execution; raw defaults bytes retained; empty CLI never replaces defaults with cwd. |
| SP03 / H+C / typed properties adapters | Java byte mapping, ASCII trimming after decode, supported `\uXXXX`, escaped space, continuation and separator/comment cases. Include non-ASCII UTF-8 bytes with an independently calculated ISO-8859-1 interpretation. Invalid UTF-8, malformed/unsupported escapes and protected keys are negative controls. | Native-supported cases agree on decoded file-bearing values; no replacement characters; unsupported inputs fail before a partial closure. Ordinary non-path properties retain their existing controls. |
| SP04 / H / public CLI + direct API | Duplicate canonical/alias/mixed split-equals search flags, including empty first/last; truly missing operand. | One deterministic refusal before collection/execution; no accidental concatenation, no requests/stages on CLI shape refusal. Source-specific native duplicate behavior recorded separately from helper conversion. |
| SP05 / H+C / binding + engine | Relative `master.xml` under db; absolute file inside selected root; inherited cwd; explicit none; absolute outside all roots; lexical-prefix sibling and existing symlink-escape controls. | Correct logical file/resource name; outside-root/none refuse without adding parent/cwd/private roots. A captured but ineligible file remains unavailable. |
| SP06 / H+C / collector + runner | Overlapping roots, repeated same root, two distinct files with the same resource name, reversed root order; default duplicate mode and previously admitted explicit mode. | Match native lookup/ambiguity behavior, not an invented first-hit rule. Absolute-coordinate root choice is saved in declared order and ambiguity is rechecked; a duplicate mode must never silently substitute a different file for a bound absolute coordinate. |
| SP07 / H+C / dependency collection | XML, YAML, JSON and formatted SQL within admitted constructs; nested include/includeAll, SQL/data files; explicit relativeToChangelogFile true/false; duplicate names in cwd and search root. | Exact dependency names/hashes/order, selected content and changeSet filename/id/author; no cwd fallback on root-based misses and no loss of explicit logicalFilePath. |
| SP08 / H / app + diff + alias | Raw nested cwd, alias-file base, diff left/right, alias check/create, prepare/plan/cache-explain. Rotate representative retained-empty/zero/empty-override cases across consumers. | Same logical selection with independently expected bases. Each consumer has a real orchestration control; avoid an unnecessary full consumer × all-values Cartesian product. |
| SP09 / H / ref/blob binding | Git worktree and blob from a selected revision; local live files contain conflicting content or are unavailable. Four defaults/search flag spelling combinations replace the valid part of CN05.1. | Retained empty entry binds selected revision base; relative resource name survives; correct defaults/assets staged; trace/manifest use revision bytes only; owned stage removed, unrelated sentinel/source unchanged. |
| SP10 / H / client + HTTP API | Prepare/plan and cache-explain request DTOs, direct API and source-manifest form; missing-source negotiation/retry, Windows native versus local WSL coordinates. | Relative resource operands unchanged; roots/defaults/work_dir in one logical coordinate system; zero sentinel survives JSON and retries. Both request schemas validate; no host-runner fields/new fields. |
| SP11 / H / authoritative admission | Missing/changed dependency, directory listing mismatch, denied/read-failing candidate, defaults mutation between collection and capture, and unsupported external schemes (`classpath:`, HTTP). | Verify admitted closure independently. Read failure is not absence; no more-permissive fallback or runner launch. After successful capture, later live-file changes do not replace the saved inputs. |
| SP12 / H+C / bundle + runtime projection | One coherent source view, shared ancestors/overlapping roots, different discovery orders and private storage roots. | Only admitted bytes and required parents, no wholesale host/workspace mount, unchanged read-only/unprivileged/private-parent protections; relative resource/include names resolve correctly without common-root expansion. |
| SP13 / H / search identity | Equal omission/empty CLI selection, split/equals and alias spellings, diagnostic origin; negative mode/order/resource/root-choice changes; field-boundary collision controls. | Equal search identity for equal semantic input, distinct identity for meaningful changes; no raw host/stage/container paths. Full execution identity need not equal when captured defaults bytes differ. |
| SP14 / H / resolved binding + cache | New search digest through EffectiveConfigDigest, inherited-mode entry too; change bundle, effective ordinary property, root order, resource, or search revision independently. Seed old broad-search cache entry. | All relevant changes invalidate step/state cache; identical immutable execution reuses it. Old entry is not adopted; original IDs/history untouched; replay PolicyRevision stays unchanged. |
| SP15 / H / admission persistence | Marker/binding/projected argv saved together, reopen twice; failure before insert, after writes before commit, before commit and committed-but-reply-lost. | Either complete verifiable admission or no partial runnable job; uncertain commit is read back by stable ID. No invented cleanup/SQL permission from a JSON marker alone. |
| SP16 / H / startup preflight | Unfinished queued/running/recovery-required LB snapshot with missing, unknown or inconsistent marker/binding; snapshot read refusal; fresh store; valid revision-1 job; finished old LB history and non-LB unfinished controls. | Unsupported unfinished LB causes refusal before worker/SQL/cache/upgrade writes; schema/data and resource ownership preserved. Valid current snapshots reopen; old completed records remain readable without becoming new cache hits. No old-job migration/resume compatibility claimed. |
| SP17 / H+C / recovery | Saved current binding resumed after original cwd/defaults disappear or change and tag moves; fresh disposable projection; same physical container reconnect where allowed. | Same mode, resource names, bundle, runner and fingerprint; no live defaults/cwd rediscovery or new tag resolution; existing executor-stop and database-quiescence rules unchanged. |
| SP18 / H / projection failure + cleanup | Failure allocating/materializing/validating logical view, creating protected config, and retiring a stage; retry after failed cleanup. | No SQL on invalid view; exact owner/ref retained when outcome/cleanup unresolved; successful cleanup removes only owned files. Generated defaults contain no conflicting file-bearing alias, selected parameters emitted once. |
| SP19 / H+C / negative fallback | Eligible root exists but only cwd/private sibling contains main/include/SQL resource; zero roots with all bytes already captured; inherited default with explicit-dot comparison. | Ineligible bytes never become discoverable through `/sqlrs/mnt`, `/sqlrs/view`, engine cwd, driver or unrelated mount; inherited mode retains only previously admitted default-accessor policy. |
| SP20 / H+C / reusable session | Multi-change chain with nested resources and a snapshot/cache boundary; representative cancellation/restart of that chain. | Normal steps reuse the approved DB/Liquibase session; lookup configuration/resources stable across CLI invocations. Recovery does not grant new replay or cleanup authority; no abandoned owned containers. |
| SP21 / H / unchanged error/security controls | Empty changelog/defaults, invalid version/URI, protected connection/classpath, workspace escape, failed path conversion and missing context. | Existing refusal/secret-redaction guarantees retained. A passing low-level URI-preservation helper is not an admission-success assertion. |
| SP22 / C / public fixture qualification | Existing public JHipster/MobilityData fixtures through approved local preparation; representative explicit roots and empty override with captured defaults. | Native reference versus container projection compares exact ordered identity/checksums, selected resource bytes and schema; no private izess fixture; no silent image/version substitution. |
| SP23 / H / CN follow-up | CN05.1 positive uses local roots and retained empty element; classpath/HTTP cases split into rejection tests. Existing CN auth/run/cache independent controls retained. | Actual blob binding, trace and cleanup observed; no dummy accepted remote resource. After approval update the old CN05.1 plan/fixture explicitly, not by skip or weakening assertion. |
| SP24 / full regressions | Four Windows/Linux app/CLI suites; affected engine input/binding/queue/managedstore tests on both platforms; actual Docker subset and existing #89 release/performance gates. | Separate immutable-source manifests, pass/fail/skip counts and line coverage. Failed/partial profiles are not accepted totals. Search-path success does not close pending native recovery/performance or ≥95% package coverage gaps. |

## 4. Existing tests: requested changes, not blanket permission

| Inventory | Exact tests/fixtures identified | Proposed bounded change; protections retained |
| --- | --- | --- |
| OT01 | app `TestNormalizeLiquibaseArgsRejectsEmptyValues`, `TestNormalizeLiquibaseArgsMissingSearchPathValue`, `TestNormalizeLiquibaseArgsSearchPathEmptyItem`, `TestNormalizeLiquibaseArgsSearchPathEmpty`, `TestNormalizeLiquibaseArgsSearchPathBadItem`; `TestRewriteLiquibasePathArg` | Empty/retained-blank search values become mode/root controls; keep empty changelog/defaults and genuinely missing operand refusals. Rename misleading names where needed, retain all other cases. |
| OT02 | inputset `TestNormalizeArgsKeepsSearchPathAliasAndRejectsEmptyEquals` | Change only search-empty and relative-changelog expectations; split its repeated search flags into valid one-flag controls plus explicit duplicate refusal. Keep empty defaults/changelog and resolver-error assertions. |
| OT03 | inputset `TestValidateArgsAccumulatesLiquibaseIssues`, empty-search branch of `TestLiquibaseHelperBranches` | Do not count accepted empties as issues. Preserve independent multi-error aggregation using genuinely invalid file/root inputs; test duplicate flags separately. |
| OT04 | app `TestRunPlanKindAdditionalBranches/liquibase-normalize-args-error` | Replace empty-equals fixture with a truly missing search operand; continue proving early refusal without transport. |
| OT05 | engine `TestPrepareLiquibaseArgsAddsContainerRootToExplicitSearchPath`, `TestPrepareLiquibaseArgsMountsChangelogParentForIncludes`, `TestHandleLiquibasePathFlagSearchPathRewriteAlias` | Replace required `/sqlrs/mnt` expansion/pathN-name assertions with restricted logical-view/resource-name assertions. Preserve read-only include access and canonical flag spelling. |
| OT06 | engine `TestPrepareLiquibaseArgsMountsSeparateWorkingDirectory` | Its outside-root positive becomes the approved lookup refusal. Add explicit eligible root to the positive separate-workdir/include case; do not lose separate-working-directory coverage. |
| OT07 | engine `TestPrepareLiquibaseArgsRejectsMissingSearchPathEntry`, `TestCollectLiquibasePathsEmptySearchValue` | Replace rejection of existing empty operand by inheritance control; add a genuinely absent operand refusal; retain unknown-root errors. |
| OT08 | app `TestBindPrepareLiquibaseInputsBlobStagesAdditionalLocalAssets` in `ref_cleanup_test.go`; `TestRunPlanAliasRefLiquibaseUsesAliasDirWorkDir` in `ref_prepare_integration_test.go` | First: find the staged asset through bound context/manifest, not the resource operand treated as an absolute path. Second: expect the unchanged relative resource name in captured HTTP args, retaining alias/revision work_dir assertions. No other tests in these files are included. |
| OT09 | `TestIssue89CNLiquibaseBlobArtifacts` and coverage-plan CN05.1 | Remove unsupported classpath from **positive** fixture, retain a distinct explicit rejection and raw helper URI-preservation controls. Keep four spelling combinations, ordered local/cwd roots and real cleanup assertions. |
| OT10 | engine `TestBindContainerLiquibaseRestoresPinnedImageAndCapturedBundle`, `TestAdmitContainerLiquibaseRestoresWithoutClientFilesystem`, `TestLiquibaseAdmissionAndPinnedBindingFailures`, `TestLiquibaseProjectionDriverAndSettingsOwnership`, `TestLiquibaseProjectionBindingReusesSavedPlannerCopy` | Update only explicit path-layout/admission-JSON fixtures to current revision; add independent unsupported-old-snapshot controls. Preserve tag pinning, dependency refusals, exact saved-copy reuse and owner retention. |
| OT11 | engine `TestBundleLiquibaseSettingsUsesAdmittedDefaults`, `TestLiquibaseContainerRealPostgreSQL` | Update only changed effective-config digest/path-view expectations. Add search-version separation in new SP14 tests. Preserve admitted bytes, JDBC/runner binding, SQL result and secret controls. `TestLiquibaseResolvedFingerprintMatrix` has no fixed hash expectation and needs no change. |
| OT12 | `TestLiquibaseBlobPathsPreserveResourceKindsAcrossHostConversion`, `TestIssue89LiquibaseRebaseResourceKinds`, `TestBuildStageRuntimeLiquibaseRefUsesProjectedWorktreePaths`, `TestLiquibaseResolvedFingerprintMatrix`, unrelated errors/recovery/session tests | Rerun unchanged: helper URI preservation is not public admission; the worktree test already expects a relative operand and the fingerprint matrix checks relationships, not a fixed hash. No broad deletions, weakened executor proof or unrelated golden changes. Any additional fixture change needs exact inventory/approval. |

This inventory is an initial named audit, not permission to edit every test
mentioning `/sqlrs/mnt`. Approval must explicitly include the bounded OT changes;
otherwise leave the tests intact and report their contradictions.

Supplemental OT13, explicitly approved on 2026-10-28: in inputset
`TestNormalizeArgsRewritesAllPathFlags`, retain `db/changelog.xml` as the
normalized resource operand; in
`TestCollectResolvesRelativeFalseAgainstSearchPath`, declare `.,shared` so that
the main file is eligible while the include still comes from shared. Both
precise changes are applied. No other old-test amendments are implied.

Supplemental OT14 was explicitly approved on 2026-10-28: five cases under
`TestLiquibaseFinalizationSupportedUpgrade/current_unfinished_job`
(`queued`, `running`, `recovery_required`, `accepted_cancel`, `selected_failure`)
in `managedstore/liquibase_finalization_guards_test.go` now save a current search
snapshot before cancellation/failure admission. They retain two physical reopens,
exact data/catalog preservation and cancellation/failure controls. Only these
five positive cases change; the shared fixture and other old tests stay intact.

Supplemental OT15, explicitly approved on 2026-11-01: in
`TestHandleLiquibasePathFlagAdditionalBranches/host equals forms validation`,
only the `--searchPath=` and `--search-path=` cases now require successful
handling with no generated override/mount. Empty changelog/defaults cases still
require errors; the rest of the file is unchanged. The exact decision is recorded
in [the ADR](../adr/2026-11-01-empty-search-helper-test-alignment.md).

Supplemental OT16, explicitly approved on 2026-11-01: native comparison V04 and
V06–V10 may accept only a typed early lookup refusal with jobs/tasks/bindings/
execution bindings/leases still empty. Independent native reference execution
is retained; positive cases and V11's native duplicate ERROR are unchanged.
See [the bounded decision](../adr/2026-11-01-native-search-early-refusal.md).

## 5. Build order, review and qualification

1. After approval, repeat the old-test contradiction scan; any additional
   changes beyond OT require supplemental approval. Encode fixed conformance data and SP01–SP07 tests first;
   run and record the expected failures against current product behavior.
2. Add SP08–SP12, the hermetic SP19–SP21 controls and SP23 through real orchestration/boundaries; make only the
   expressly approved OT changes, preserving controls.
3. Add SP13–SP18 using the real SQLite/bundle boundaries and stable job IDs.
   Use effect-before-reply and commit/readback failures, not simulated success.
4. Prepare all C-level fixtures/tests, including SP19–SP22, before production
   implementation. Record current expected failures; unavailable prerequisites
   are explicit incomplete qualification, not passing skips. Once tests are
   ready, implement production changes to pass them, run all native cases and
   SP24 full regressions/coverage. No feature-test skipping.
5. For every requirement record test/subtest, fixture/runner digest, source
   hash, outcome and limits. Native oracle disagreements reopen design. Shared
   fixtures alone do not prove independently correct parsing on both sides.

Pre-submission review checks: preserve raw/source-specific distinctions; include
negative lookup and SQL-not-started assertions; distinguish search identity
from full execution identity; keep replay policy separate; do not treat old
unfinished snapshots as migration tests; preserve private-project independence.
Preparation and focused-run evidence are recorded below; the complete approved
suite is not yet prepared or qualified. Reference experiments are not passing
product tests or a coverage increase. Continue the approved CN
measurement after implementation; any further below-target coverage iteration
requires the usual separate approval.

## 6. Frozen reference expectations and accepted correction

The [18-run reference](liquibase-search-path-testplan-review-evidence-2026-10-27.json)
uses owned files and offline validate/update-sql; it executes no SQL and creates
no containers. Both versions agree on the following results:

| Case | Concrete setup | Expected result |
| --- | --- | --- |
| P1/P2 | `liquibase.searchPath=` plus `searchPath=db`, either line order; main exists only at cwd. | Select db; cwd-only main is not found. A source-trimmed empty prefixed value does not suppress the nonempty alias. |
| P3 | Prefixed escaped space plus unprefixed db. | Same as P1. |
| P4 | Unprefixed db alone. | Same db selection. |
| U1 | a/duplicate.xml and b/duplicate.xml contain different IDs and SQL markers; duplicateFileMode=ERROR, roots a,b. | Duplicate-resource error; neither SQL marker generated. |
| U2/U3 | Same files, duplicateFileMode=WARN; roots a,b versus b,a. | First versus second marker respectively; exact selected filename/id/author recorded. |
| U4 | Roots a,a, default duplicate mode. | One logical resource, first marker once; no artificial duplicate error. |
| U5 | Native CLI receives `--search-path=db --searchPath=.`. | Native chooses db rather than issuing repeated-canonical-option error. sqlrs deliberately rejects duplicate/alias occurrences under its approved wrapper contract; do not mislabel that refusal as native parity. |

For other precedence cells, use this approved explicit rule: CLI nonempty value
wins; empty CLI supplies no override; select the first **nonempty after source
normalization** property among prefixed then unprefixed aliases; if neither
exists/nonempty, inherit. Same-key last assignment is applied before alias
selection. This corrects the approved prose's blanket prefixed-key precedence;
the clarification was explicitly accepted after discussion and is reflected in
the component design. P1–P3 have fixed native expectations; this test list and
bounded OT changes are now approved.

The complete SP02 grid uses CLI `{absent, "", db, " ", ","}` against the
selected property `{absent, "", shared, ","}` for explicit and discovered
defaults. Spellings are exhaustive in SP01; do not multiply this grid by them.
Add distinct alias cells P1–P4, both nonempty alias orders (prefixed wins), both
empty (inherit), and repeated same-key last-empty/last-nonempty controls.

## 7. Exact persistence/recovery fault matrix (SP15–SP18)

Use real SQLite transactions with a named boundary adapter and actual
effect-before-reply failures. A negative control is paired with a successful
commit/reopen of the same snapshot shape.

| ID | Boundary / corruption | Required observation |
| --- | --- | --- |
| F1 | Begin failure / before job insert. | No runnable job/source ownership partially inserted. |
| F2 | Job insert has taken effect but binding/marker transaction is not committed. | Rollback leaves no partial accepted job; no worker launch. |
| F3 | Commit refused before effect. | Same rollback control; original error preserved. |
| F4 | Commit has happened, reply lost, authoritative read succeeds. | Read back complete same job ID/binding; no second insert or executor caused by the lost reply. |
| F5 | Commit has happened, reply lost, subsequent read fails. | Caller reports unresolved persistence, not invented rollback/success. Preserve complete committed record/leases; later authoritative read may resume it. A verified independent worker read is not prohibited merely because the caller lost its reply. |
| F6 | Admission write/read fails and rollback/cleanup also fails. | Preserve primary and cleanup diagnostics, exact ownership/locator; do not delete uncertain resources or manufacture a terminal result. |
| F7 | Revision missing, null, string, boolean, zero/negative, unknown positive. | Startup refusal for unfinished LB before worker/cache/SQL/upgrade writes; each representation is a named case. |
| F8 | Binding absent; unknown mode; explicit_roots with no roots; explicit_none with roots; bad/missing source or traversal path. | Same refusal, not defaulting to inherit or current cwd. |
| F9 | Resource missing; root_index outside array; resource outside chosen root; declared resource/file or argv disagrees with saved selection; saved effective fingerprint disagrees. | Refuse reinterpretation without changing data or releasing owners. |
| F10 | Read error listing unfinished jobs or loading a snapshot. | Error is not absence; no upgrade writes/worker startup. |
| F11 | Allocate/materialize/verify view or protected settings fails. | No new mutating command; retain exact journal-derived owner until cleanup is proved. |
| F12 | Partial physical cleanup / removal reply lost / cleanup retry. | Same stable ownership and original problem retained; retry only exact owned artifacts; unrelated sentinel unchanged. |

Compare schema objects, row/lease snapshots and owned resource references
before/after refused startup, plus write/launch counters. Do not demand raw
SQLite file-byte equality: WAL/checkpoint housekeeping is not a semantic data
mutation. Controls: fresh store; current unfinished revision-1; old completed
history; non-LB unfinished job. No unsupported-old-job continuation is tested.

For recovery use the following named cuts. H covers every cut on both client
platforms; selected C cases are fixed in §9. Successful cases finish succeeded
with the exact saved selection; failed proof/cleanup stays recovery_required
with null finish time and without a fabricated successful result.

| Cut | Saved facts before restart | Expected continuation / launch counts |
| --- | --- | --- |
| K0 | Admission committed, image not yet resolved. | First resolution is allowed once from saved requested tag; do not assert an already fixed digest exists. No live-source rediscovery. |
| K1 | Image/execution bound, planner not started. | Zero new tag resolutions; first planner once using saved bytes. |
| K2 | Plan committed, no working session/apply attempt. | Zero replanning/tag resolutions; first working session only under the approved trustworthy-first-start proof. |
| K3 | First step published, next step not started. | First step not applied again; next step once. Exact reusable containers if still usable, otherwise approved recreation from saved state; no blind reuse. |
| K4 | Cancellation accepted between those steps. | Zero next-step commands; cleanup only. On proved cleanup: failed with error code cancelled; if cleanup/proof fails: recovery_required, owners retained. |

For K1–K4 remove/poison original cwd/defaults, change process cwd and make the
test resolver offer a different image on a new lookup. Assert zero such
lookups, unchanged bundle/config/execution identity and no reads outside saved
inputs. Repeat each cut with the relevant saved-input/proof read failure: no
additional mutating invocation; recovery_required preserves refs. K0 is not
misclassified as a replay or a second image resolution.

## 8. Full-identity relocation and independent native oracle

SP13/SP14 must include pairs with identical source/defaults bytes, target,
base state, runner platform/image and JDBC binding, but different source roots,
stage paths, enumeration order and disposable projection paths. Assert equality
of declaration/effective/execution digests, task hashes and output state IDs,
not only the search digest. Keep initial DB/base identities fixed; do not
compare distinct targets or runner platforms as if equal. Add local-capture
versus source-manifest acquisition of the same logical tree. An execution-spy
must observe the second equivalent input using the saved cache result without
a new apply. Separate negative pairs change exactly one semantic input or the
original defaults bytes; these do not weaken positive relocation assertions.

Native runs start on an independently authored source tree with literal
resource names, root lists and properties. They must not call the product's
NormalizeArgs, bind/collect, source-view materializer, property decoder or
fingerprint builder to derive their inputs/expectations. The product side uses
its actual pipeline. A direct-file absolute sqlrs coordinate is compared with
the explicitly specified equivalent relative native resource, not assumed to
be a valid native absolute operand. Absolute-outside-root refusal is a sqlrs
contract check, not falsely claimed native equivalence.

Give colliding files different changeSet IDs and SQL sentinel values. Positive
offline cases use update-sql and assert ordered filename/id/author comments and
generated SQL; validate alone cannot prove which positive file was selected.
Negative validate cases assert exact failure category and searched-root evidence.
Do not infer checksums from validate output. DB comparisons query exact ordered
filename/id/author/checksum from DATABASECHANGELOG and dedicated sentinel tables,
then compare canonical schema. Do not compare two empty schemas or only reread
host files. Carry explicit logicalFilePath through planning, apply and history.

## 9. Bounded consumer and native execution matrix

Every H case runs on Windows and Linux. Critical shared projection and direct
API cover all three modes; thin wrappers use the following mandatory samples:

| Consumer | Fixed cases |
| --- | --- |
| Raw prepare | Empty CLI + defaults; `db,,shared`; comma-only refusal. |
| Raw plan | `db, ` selects cwd; `db,` does not; missing split operand refusal. |
| Cache explain | Empty CLI retains defaults; comma-only refusal; same selection in trace and request. |
| Alias-backed prepare/plan | Retained empty binds alias directory despite nested process cwd; empty override + alias defaults. |
| Diff left/right | Same retained-empty expression on different side roots; zero-root lookup refusal. |
| Alias check/create | Accepted retained empty at alias base; genuine missing operand; duplicate flag refusal. |
| Worktree/blob | Both modes, selected revision against poisoned live bytes; four CN05.1 spelling combinations in blob only. |
| Direct API / source retry | Inherit, explicit roots and explicit none, preserved over JSON and missing-source retry. |

For rows marked H+C, C means the selected native cases below, **not** the full
H cross product. V01–V18 run against each of pinned 5.0.3 and 5.0.4 as direct
native versus actual projected-container offline validate/update-sql. They
require actual images but no running DB. Reuse owned containers where supported
and clean them by exact IDs; no global Docker pruning.
V04/V06–V11 use negative validate; all other V cases use update-sql so their
selected SQL markers and ordered identities are observable. Checksums are
qualified by D01/D02/D07/D08 using actual DATABASECHANGELOG, not invented from
the offline command's success message.

| Native ID | One concrete fixture / expected result |
| --- | --- |
| V01 | db/master.xml, roots db, relative master.xml: selected db marker. |
| V02 | Space-only CLI, cwd-only main: cwd marker. |
| V03 | db,,shared, main only at cwd: cwd marker. |
| V04 | db, with main only at cwd: not found. |
| V05 | db, plus literal trailing space, same tree: cwd marker. |
| V06 | Comma-only roots, captured local main: not found. |
| V07 | Empty CLI and defaults db, cwd-only main: not found. |
| V08 | Omitted CLI and defaults db, same tree: same result as V07. |
| V09 | Defaults value db, plus trailing space, cwd-only main: not found. |
| V10 | Empty prefixed + unprefixed db: not found; approved native precedence correction. |
| V11 | Two distinct duplicate.xml, ERROR: ambiguity refusal. |
| V12 | Same files, WARN a,b: first marker. |
| V13 | Same files, WARN b,a: second marker. |
| V14 | Repeated root a,a: first marker once. |
| V15 | UTF-8 literal property café: reference byte mapping selects cafÃ© directory, not café; distinguish markers. |
| V16 | Property caf\u00e9: selects café directory. |
| V17 | Supported properties continuation joining d and b: selects db marker. |
| V18 | Nested XML include/SQL with explicit true/false bases and logicalFilePath: fixed ordered identities/SQL markers. |

Additional full-engine cases use pinned 5.0.4, except public fixtures retain
their already declared qualification version (no new version cross product):
D01 multi-step nested-resource prepare plus warm cache/reuse and native DB
comparison; D02 eligible absolute coordinate with exact resource identity;
D03 outside-root absolute refusal before apply; D04 K2 saved-plan recovery;
D05 K3 between-step recovery; D06 K4 cancellation/real cleanup; D07 JHipster;
D08 MobilityData. D01 inspects actual read-only mounts, nonroot UID and private
host parents. D04–D06 assert exact journal/container identities and SQL counts.
For D07/D08 fix the existing fixture revision/content manifest and version
before execution, compare native and product on separate owned databases.

This is 36 configuration comparisons and 8 engine/project qualifications, not
a promise of a particular process count or passing leaf count. Missing image,
Git, DB or native prerequisite leaves its named gate incomplete. Full H/C
regressions and existing #89 recovery/performance gates remain required but
are not multiplied by this compatibility matrix or claimed passed here.

## 10. Repeat review disposition

The six findings are addressed by fixed reference outcomes (§6), explicit
fault/cut matrices (§7), full identity relocation and an independent oracle
(§8), bounded named OT changes and unchanged fingerprint/worktree controls
(§4), and the consumer/native matrix (§9). Review also separated K0's first
resolution from recovery of an already pinned execution, and recorded that
native mixed-alias handling differs from sqlrs's approved duplicate refusal.

The empty-prefixed precedence correction is now accepted. No unresolved
blocking finding remains from this repeat review. This list and OT01–OT11 are
approved; tests are prepared before product changes. Further old-test edits
are not implied.
The 18 reference commands completed without timeouts; this is not product
acceptance, coverage or #89 completion.

## 11. Test-first progress, 2026-10-28

The canonical [revision-1 vectors](liquibase-search-path-conformance-v1.json)
are copied byte-for-byte into CLI and engine testdata and embedded in each
test binary. All three SHA-256 hashes are
`8ceafa5c2bc0b55098d21d9f64215f875bbd901242f1eeb80e31881d83504ae4`.
The 17 literal vectors are not computed by a production normalizer.

Prepared tests exercise CLI and engine SP01/SP04 option handling, CLI SP02/SP03
source precedence/decoding, and partial CLI SP05–SP07 eligibility, duplicate
policy and XML/YAML/JSON dependency collection with formatted-SQL leaves and
SQL/CSV assets. Exact byte hashes and dependency order are checked; native
changeSet identity/checksum qualification is still separate and outstanding.

Initial focused Windows runs, Go 1.25.5, standard caches, `-count=1`:

| Directory and selector | Leaf pass / fail / skip | Result |
| --- | --- | --- |
| `frontend/cli-go`: `go test ./internal/inputset/liquibase -run '^TestLiquibaseSearchPath' -json -count=1 -timeout=2m` | 85 / 131 / 0 | Exit 1, expected pre-implementation failures; all tests compile. |
| `backend/local-engine-go`: `go test ./internal/prepare -run '^TestLiquibaseSearchPathEngine' -json -count=1 -timeout=3m` | 65 / 64 / 0 | Exit 1, expected pre-implementation failures; all tests compile. |

Leaf counts exclude parent test records. These are focused development
observations, not immutable-source release evidence, a full regression run or
accepted coverage. Positive structured-resource controls pass; missing-root
controls expose the historical workspace fallback. Other failures include
cwd substitution, outside-root admission and empty/duplicate option handling.
Production Go code was not changed during this test-preparation step. This
does not mark SP01–SP24 complete.

### Consumer, transport and saved-binding additions

Added real app dispatch/binding controls for nested raw prepare/plan/cache,
alias-backed prepare/plan, diff sides and alias check/create (SP08). Only the
existing server-execution functions are replaced in those app tests; binding,
trace collection and filesystem reads remain real. OT09 now checks the four
blob spelling combinations with ordered local/cwd roots and separate external
scheme refusals. A named filesystem fault (SP11) proves that an unreadable
first-root candidate is not absence; current code instead selects another root.

SP10's partial transport test uses actual HTTP, the real source-sync loop,
409 missing-source response, blob upload and retried request for prepare,
plan and cache-explain. It checks inherit, empty CLI override, explicit roots
and explicit none separately. All 12 controls pass on Windows and Linux. The
stub's 202 response is queued admission, not successful zero-root execution;
these tests do not replace authoritative server or OpenAPI validation.

The engine saved-binding tests use real request preparation, SQLite job/source
admission, unavailable original directories and recovery through prepareFromJob.
They check revision/mode/resource/root-choice persistence and refusal of missing,
unknown or invalid search metadata without changing the saved row/source binding
(partial SP15/SP17). Startup preflight, transaction cuts and projection/SQL
authority remain separate outstanding checks.

Previous focused observations, same source tests on both platforms:

| Subset | Windows pass / fail / skip | Linux pass / fail / skip |
| --- | --- | --- |
| inputset `^TestLiquibaseSearchPath` | 89 / 132 / 0 | 89 / 132 / 0 |
| app `^TestLiquibaseSearchPath` plus separate CN05.1 test | 13 / 21 / 0 | 13 / 21 / 0 |
| source-sync transport | 12 / 0 / 0 | 12 / 0 / 0 |
| prepare `^TestLiquibaseSearchPath` | 65 / 72 / 0 | 65 / 72 / 0 |

Linux ran actual linux/amd64 test binaries cross-compiled with Go 1.25.5 under
Ubuntu WSL, not Windows binaries. Leaf counts exclude parent records; parent
admission cases additionally check the persisted format. Commands, test hashes,
binary hashes and limitations are recorded in the
[development evidence](liquibase-search-path-test-preparation-evidence-2026-10-28.json).
No failed profiles are accepted coverage. Remaining test families, native/full
regressions and the product implementation are still incomplete.

### Selected Git revision and binding identity additions

`TestLiquibaseSearchPathSelectedRevision` adds 11 SP09 cases using actual Git
repositories and dirty live files: worktree/blob ordinary controls, retained
empty roots, empty CLI override and explicit none; four defaults/search spelling
combinations in blob mode. Ordinary controls reach real staging/trace collection
and independently check committed bytes, content SHA-256 or Git object SHA-1,
ordered dependencies, preserved live files and exact cleanup. They currently
fail only because the relative resource operand becomes an absolute temporary
path. Nine other cases fail at the old empty-search parser. All 11 compile and
fail as expected on Windows and Linux; no fixture/Git/cleanup failure was seen.

Review corrected a fixture-order assumption: explicit defaults are declared
before the changelog so expected closure order follows the invocation. This
does not introduce a universal defaults-first requirement. Early refusal also
checks source preservation and cleanup; worktree cleanup is not called twice.

`TestLiquibaseSearchPathBoundIdentity` adds seven binding-level SP13/SP14 cases
through real preparation, SQLite/source admission and saved execution binding.
Target, image, platform and JDBC fixture values stay fixed. Baseline, relocation
and ordinary-config controls pass (3); alternate spelling, root order, repeated
root and resource-name checks fail (4), identically on both platforms. Equivalent
spelling changes declaration/execution identity; semantic search changes are
missing from EffectiveConfigDigest. The latter already change execution identity
through other fields, so these findings do not establish a whole-fingerprint
cache collision. Replay authority remains `lb-container-v2`.

[Focused evidence and hashes](liquibase-search-path-revision-identity-evidence-2026-10-28.json)
record the final test sources and cross-compiled Linux binaries. Product code and
old tests were not changed in this step. These are partial-family development
observations, not complete SP09/SP13/SP14 or release acceptance: task/state IDs,
manifest/local acquisition equivalence and cache-adoption execution observations
remain outstanding, alongside the other approved test groups.

### Startup preflight and overlapping-root additions

`TestLiquibaseSearchPathStartupRevision` adds the F7 revision matrix for queued,
running and recovery_required jobs: missing, null, string, boolean, zero,
negative, unknown positive and fractional values. Each case opens a real saved
database twice and checks pre-DDL/DML refusal, no inventory call and equality of
the complete schema/row/owner snapshots. Positive controls reopen a literal
revision-1 inheritance snapshot, old terminal LB history and unfinished psql
work. The existing fresh-store test is rerun unchanged. Snapshots compare
semantic SQLite values, not raw file bytes.

`TestLiquibaseSearchPathStartupReadFailures` adds F10's request-query error and
interrupted row stream after a valid request. The same intact store must open
after the fault is disabled; errors cannot be interpreted as an empty queue.
The read fault targets the saved-request query, not a global SQL ordinal.
These are storage-initializer checks, not a claim of observed worker startup.

Review corrected the non-LB control's fixture setup: deleting an active admitted
LB fixture by direct SQL correctly hits its source-retention guard. The fixture
now completes/deletes only that test-owned job through the queue API before
capturing the expected psql-only store. No SQL guards were disabled or changed.

`TestLiquibaseSearchPathOverlappingRoots` adds four SP06 cases for absolute
coordinates inside overlapping cwd/db roots. The declared first eligible root
determines the relative resource name, and that name still undergoes duplicate
lookup. ERROR/default must reject the ambiguous inner-first case; WARN may
retain the exact bound file, never substitute another file. The three positive
controls pass and the default ambiguous case exposes the current bypass on both
Windows and Linux.

The production startup gate is not implemented yet: initial runs accept bad
revisions and issue three schema-install statements; the named request-read
fault is not reached because startup does not read this metadata. Remaining
F8/F9 corruption and combined worker-start checks are not complete. OT14 was
subsequently explicitly approved; its bounded amendment is recorded in §4.

Final focused Windows/Linux reruns agree: startup matrix plus the unchanged
fresh-store control has 4 passing, 26 failing and 0 skipped leaves; overlapping
roots has 3 passing, 1 failing and 0 skipped leaves. The psql-only control passes
after the fixture correction. Commands, source/binary hashes and precise scope
are in [the startup evidence](liquibase-search-path-startup-evidence-2026-10-28.json).
No product code or old tests changed; these expected pre-implementation failures
are neither accepted coverage nor release qualification.

### OT14 bounded positive-control amendment

Following explicit approval, only the five positive `current_unfinished_job`
cases in `TestLiquibaseFinalizationSupportedUpgrade` now save a current search
snapshot before cancellation or failure freezes the request. Their two reopen,
data/catalog preservation, accepted-cancellation and selected-failure assertions
remain unchanged; the shared fixture and other cases were not amended.

The focused selector
`^TestLiquibaseFinalizationSupportedUpgrade/current_unfinished_job/` passed all
five leaves, with no failures or skips, on Windows (78.180 s package time) and
Linux/amd64 in Ubuntu WSL (112.33 s test time), each with count 1 and timeout 4m.
The Linux test binary was cross-compiled with Go 1.25.5 and used the same sources.
SHA-256 of the amended test is
`eae188fbee8a3a3a05226521b650e9687d797be45d11aec09e3815fb730b649b`;
the search fixture helper is
`0fcd16fc9141fabd857bc55e3548bd72bc821fa0b30fc55febdc30728e04abaf`;
the Linux binary is
`14ca21d6fbc96f03457f4ae0656a64a4c76d503ac62ed378b65226ec976397bd`.
This is focused verification of OT14, not a full package run, coverage result
or closure of #89. Earlier evidence records retain their historical scope.

### Structural binding corruption (F8/F9 subset)

`TestLiquibaseSearchPathStartupBindingCorruption` adds ten named mutations for
each of queued, running and recovery_required: absent/null binding, absent or
unknown mode, explicit_roots without roots, absent/empty resource list, resource
path traversal, resource-name disagreement with the changelog operand, and
projected-argument disagreement with the saved selection. Each begins from the
same literal revision-1 inheritance request as the current-revision positive
control, not from a product normalizer's output.

Each damaged store is physically reopened twice. Assertions require refusal
before schema/data writes or inventory, and exact preservation of the complete
semantic catalog, rows and ownership. The existing current-revision positive
control is run separately on both platforms. This is not worker-start or
container-execution evidence. Source existence, chosen-root containment,
out-of-range root indices, explicit_none with roots and effective-fingerprint
agreement still need their bundle-backed controls; F8/F9 are not complete.

Focused runs completed on both Windows and Linux/WSL: 0 passing, 30 failing,
0 skipped leaves, with all 30 exposing acceptance of damaged metadata and three
schema-install write statements per reopen. No semantic row/catalog/ownership
change was reported. The separate valid current-revision control passed on
both platforms. [Commands, counts and hashes](liquibase-search-path-binding-corruption-evidence-2026-10-28.json)
record this expected pre-implementation failure; it is not accepted coverage.

### Recovery argument/execution agreement (F9/SP17 subset)

`TestLiquibaseSearchPathRecoveryConsistency` uses real managed admission,
immutable source publication, SQLite source ownership and pinned execution
binding. Its unchanged control moves the original source directory away before
restoring the saved request. Three negative cases alter only the loaded
request's projected changelog operand, projected search selection (to explicit
none), or declared changelog operand. Both changelog files exist in the captured
tree with identical contents: a missing-file/hash error cannot stand in for
selection agreement. The test changes a copy of the loaded record, not the
durable row or SQL guards. It is not a startup preflight test.

Each case checks no fresh mutable-tag resolution and exact preservation of the
admitted job, execution record, source owner and manifest. Initial development
runs stopped before the intended boundary: relative-name normalization looked
in cwd, and the mutation helper initially missed the normalized searchPath
alias. The fixture now uses an eligible absolute coordinate and recognizes
both supported spellings; only final reruns count as boundary evidence.

This checks request/execution agreement, not a separately corrupted stored
effective digest, chosen-root containment or observed worker/container replay.
The remaining F8/F9 and C-level gates remain open; no product code or old test
was changed.

Final focused Windows and Linux/WSL runs agree: unchanged control passes; all
three inconsistent-request cases fail because recovery accepts them with the
original fingerprint. No additional tag resolution or saved-owner mutation was
reported. [Commands, outcomes and hashes](liquibase-search-path-recovery-consistency-evidence-2026-10-28.json)
record these pre-implementation failures, not a qualified recovery feature.

### Admission transaction and reply loss (SP15/F1–F5 subset)

`TestLiquibaseSearchPathAdmissionTransaction` adds ten storage controls/cuts:
begin/preinsert refusal, before/after real job/bundle/lease writes, rejected
commit and actual commit followed by reply loss. Existing semantic SQLite
adapters are reused. Complete precommit snapshots and two physical reopens
check exact request bytes (including the literal marker/binding), selector,
stable source lease and absence of invented tasks/attempts. All ten pass on
Windows and Linux; the unchanged old atomic bundle-lease test also passes.
The fixture explicitly supplies the existing default snapshot mode `always`
before full-record comparison. The queue's opaque JSON preservation is not
semantic validation or proof of source publication.

`TestLiquibaseSearchPathAdmissionReplyLoss` then exercises the actual service
admission method, captured source bytes and a real managed SQLite transaction.
Control and rejected commit pass; committed reply loss exposes missing caller
reconciliation. F5's separate request/binding read refusal is armed only after
the actual committed reply loss, but is not reached because the caller never
reads back. Committed source ownership survives; no task/attempt is created.
Both platforms report 2 passing, 2 failing and 0 skipped leaves for this test.
This does not qualify F5 read-error handling or the remaining F6 compound
cleanup failures (the subsequent rollback-response subset is recorded below).
No product code or old tests changed.

[Commands, boundary observations and hashes](liquibase-search-path-admission-evidence-2026-10-28.json)
record focused test preparation, not release qualification or accepted coverage.

### Compound admission/rollback diagnostics (F6 subset)

`TestLiquibaseSearchPathAdmissionRollbackDiagnostics` adds three named primary
cuts: after a real job write, reading the lease authority, and after a real
lease write. Each has a normal rollback control and a rollback-response-loss
variant. A new test-only connector composes the existing semantic SQLite
adapter; it performs the real rollback before losing the response and observes
both boundaries. Existing helpers and product code are unchanged.

The test requires both original and rollback diagnostics, no partial job/
selector/lease/task/attempt after the observed rollback, and preservation of
the published source locator, readable manifest, verifiable exact source bytes
and an unrelated sentinel. Because rollback is independently observed here,
the test does not demand a fabricated durable job lease after rollback. It does
not prescribe a new public representation of a source locator.

Windows and Linux/WSL agree: 3 passing controls, 3 failing compound cases and
0 skipped leaves. Only the rollback-response diagnostic is lost; the original
failure survives and the data/source preservation assertions pass.
[Commands, observations and hashes](liquibase-search-path-rollback-evidence-2026-10-28.json)
record this pre-implementation defect. Rollback refused before effect, uncertain
physical rollback and independent stage-removal failure remain outside this
subset; F6 and the overall search-path/#89 gates are not closed.

### Actual native V01–V18 comparisons

`liquibase_search_path_native_comparison_test.go` prepares all 36 version/case
comparisons. Run explicitly with `go test -tags liquibase_search_path_native
./internal/prepare -run '^TestLiquibaseSearchPathNativeComparison$' -v -count=1
-timeout=30m`. There are no prerequisite skips; an ordinary untagged Go run does
not qualify this native suite. Two independent named leaves per comparison
distinguish reference failure from product failure.

Final Windows and Linux/WSL results agree: 36 reference leaves pass and 36
product leaves fail, with zero skips. V08/V09/V10 on each version reach the
actual projected container and wrongly permit lookup; the other 30 product
leaves stop earlier at missing relative-resource handling or rejected empty
search elements. All references verify the approved native expectations,
including exact positive SQL markers/ordered identities and lookup/ambiguity
failures, independently of product helpers. Offline commands do not establish
DATABASECHANGELOG checksums. Exact owned-ID/label cleanup succeeds; no labelled
comparison containers remain after both runs. Pins, commands, outcomes and
source/binary hashes are in [the native evidence](liquibase-search-path-native-comparison-evidence-2026-10-28.json).

`TestLiquibaseSearchPathSavedRoots` additionally prepares seven named actual-
admission root controls/mutations: control, missing/unknown source, traversal,
explicit_none with roots, out-of-range root_index and a resource outside its
chosen root. It derives identifiers from actual saved metadata rather than
guessing a valid source representation. Both platforms currently fail all
seven at the explicit missing-search_binding prerequisite; none of the named
root-corruption refusals is credited as reached or qualified yet.

The tagged `TestLiquibaseSearchPathEngineNative` starts the product side of
D01/D02 (nested chain, actual DATABASECHANGELOG/schema/data, warm cache and
runtime reuse) and D03 (outside-root refusal before apply). Independent native
DB/checksum comparison was subsequently added using separate owned native
PostgreSQL/Liquibase containers, fixed JDBC bytes and direct psql journal/schema
reads. Mount/UID/private-parent observations and D04–D08 still need completion
before product implementation; this is not all-C readiness. Linux also exposes
a private-capture permission failure, covered by the separate proposed
[capture access amendment](container-capture-access-amendment.md); no permission
loosening or silent recovery bypass was implemented.

`TestLiquibaseSearchPathProjectionFaults` adds six actual-admission lifecycle
cases: control, allocation blocked by an owned regular file, temporarily
unavailable CAS blob, before/after physical cleanup, and unavailable blob plus
partial cleanup. All six pass on Windows/Linux. Exact allocated handles,
source ownership and immutable bytes survive failure; retry removes only the
owned copy without rereading the moved source project.

`TestLiquibaseSearchPathProtectedSettings` adds blocked-root and alias/partial-
Close cases. Both platforms report 1 pass/1 failure: generated settings still
contain both search-path aliases. Other assertions (context once, selected
parameters once, read-only mounts and exact partial-cleanup retry) pass.
[Commands and hashes](liquibase-search-path-projection-evidence-2026-10-28.json)
also record the seven unreached SavedRoots prerequisites, not qualified faults.

### Native database and recovery preparation

The independent DB reference now directly applies the nested tree with fixed
Liquibase/JDBC and an immutable PostgreSQL image to an owned database with no
host port/network access. Direct psql reads assert fixed ordered identities,
actual checksum format, table shape and data. Final reference-only checks pass
on Windows and Linux. Product journals are compared to the actual native
checksum values. Reference and product helpers share fixture bytes only.

Development D02 on Windows confirms three steps in one reusable runner/DB,
warm cache without new SQL, but wrong `path1/master.xml` in the journal. D03
actually applies the owned outside-root fixture. Linux's independently observed
permission error instead blocks capture verification before application; that
is not credited as a search refusal. Initial inherited-PG environment failures
were fixture prerequisites, not product findings; launch-only cleanup restores
the environment and never logs its values.

`TestLiquibaseSearchPathRecoveryNative` prepares K2/K3/K4 with real saved state,
source-directory removal, closed/reopened SQLite and a replacement service;
it forbids new tag resolution and checks SQL counts, exact planning/execution
bindings, durable cancellation and native journal parity. Windows/Linux each
currently report 1 passing native reference and 3 failures before the named
cuts because relative main admission is missing. No recovery cut is qualified.
Development phases, source variations and limits are explicit in
[the DB/recovery evidence](liquibase-search-path-engine-native-evidence-2026-10-28.json).
Update 2026-10-29: the private-capture component amendment is approved; its
separate [test list](container-capture-access-tests.md) and OT-CA01 were subsequently approved that day. Public
D07/D08 and remaining H/C/regression/performance/coverage gates remain open.

### Engine selection implementation, 2026-11-01

OT17, separately approved: `finalizationStorageGuardFixture` supplies the current
revision-1 search snapshot only for `guard-job`, before its admission. The
intentionally unadmitted control and all guard/reopen assertions are unchanged.

OT18/OT19, separately approved on 2026-11-01: the seven named current queue
fixtures receive literal revision-1 admission metadata; `projectionOwnerFixture`
receives the same current format and the completed-planning setup uses the
current coherent projection. See the [bounded decisions](../adr/2026-11-01-current-search-fixture-alignment.md).
Assertions and historical/negative branches remain unchanged. The historical
cancellation branch is not covered by this permission.

The previously failing SP01/SP04 engine vectors now pass: all 65 list/spelling
variants and 64 duplicate-option cases. `liquibase_search_selection.go` applies
the measured trailing-empty/ASCII-trim order, empty-CLI inheritance and the
explicit-no-roots distinction. Main lookup keeps relative resource names,
converts only eligible absolute coordinates and no longer adds `/sqlrs/mnt` as
a fallback. The native runner, not the collector, still owns duplicate-file
policy; WARN and ERROR must not be conflated.

Added test-first boundary checks `TestLiquibaseSearchPathMainLookup` and
`TestLiquibaseSearchPathDefaultsSelection` cover SP02/SP03/SP05/SP12. The narrow
`effectiveconfig.ParseFileBearingProperties` adapter preserves generic ordinary
properties and existing source grammar/limits while applying native byte mapping
and ASCII trim to file-bearing values. An empty prefixed property falls through
to the nonempty unprefixed alias. Full ordinary effectiveconfig tests and focused
engine argument/helper tests pass on Windows and as Linux binaries under WSL;
OT05–OT07 and separately approved OT15 were changed only within their bounds.

Actual Docker comparison against pinned Liquibase 5.0.4 passed V01, then V12,
V13, V15 and V18 (each independent reference plus admitted/projected execution):
resource identity/SQL markers, configured duplicate order, native byte mapping
and nested include/sqlFile lookup agree. This is a focused subset, not full
native qualification, a JVM-reuse claim or a performance comparison.

Limits at that initial stage: physical source projections still use the previous pathN layout; current
snapshot serialization/shared-codec admission/recovery/startup integration and
canonical search identity are not complete. No startup gate was enabled alone.
Focused prepare coverage (5.1%) is not a full-package total; ordinary effectiveconfig
coverage is 81.4%, below the project minimum. Codec coverage remains separately
95.7%. Neither startup recovery nor overall #89 release gates are closed here.

### Current engine admission and startup integration, 2026-11-01

The initial-stage implementation limits above are superseded for the engine:
current admissions save revision 1, coherent `/sqlrs/view` sources and the exact
ordered binding. Admission and recovery use the shared codec; captured defaults
and the saved declaration are checked before image resolution. Effective identity
includes `lb-search-path-v1` within `lb-effective-inputs-v2`; replay policy remains
`lb-container-v2`. Commit-reply loss is reconciled by reading the exact admitted
job/binding/source-lease tuple, without deleting or replacing uncertain work.

Focused Windows engine selection/admission/identity/recovery/projection tests
passed (50.361s); admission reply-loss/rollback checks passed (21.229s), and the
queue admission transaction matrix passed (2.121s). After the approved OT17
fixture adjustment, all three startup families passed (48.987s): malformed
bindings, unsupported revisions, and query/row-stream failures refuse opening
before writes. Current work, terminal old LB history and unfinished psql controls
remain distinct. `go vet` passed for prepare, its codec/config/queue and managedstore.

The full 36-case Docker native comparison passed again with the current coherent
projection (434.288s, pinned 5.0.3/5.0.4). This executable predates the latest
captured-selection/readback changes; it is not final-source recovery, performance
or real-PostgreSQL qualification. No test-labelled containers remained afterward.
Current full codec coverage is 95.9%; effectiveconfig remains 81.4%. Focused prepare
coverage (12.3%) is not a full-package measurement. Overall #89 remains open.

The current engine selection/admission/identity/captured-selection/projection and
reply-loss/rollback families also passed as a Linux executable under WSL. That
binary predates the final pure-codec correction rejecting duplicate or missing
search operands in the saved original declaration. Both new negative codec cases
first reproduced acceptance, then passed with the complete Windows codec suite.
This remains focused evidence, not full Linux prepare or #89 qualification.

The final codec correction also passed its complete Linux suite. Both complete
finalization schema/upgrade families passed on Windows (192.003s); the four
authorized binding/settings tests not blocked by other shared fixtures passed
(120.668s). Current queue admission recheck passed (2.793s), as did `go vet`.
The two projection tests still fail during shared fixture setup, before their
assertions: `projectionOwnerFixture` lacks current request JSON and the completed
planning fixture uses the old mount layout. Separate bounded fixture amendments
were requested; production guards and their assertions were not relaxed.

### Approved current fixture alignment and cleanup follow-up, 2026-11-01

OT18/OT19 were applied within the approved boundaries. Projection allocation,
driver/settings ownership and exact saved-copy reuse all passed on Windows
(48.475s) and Linux under WSL. The 14 unaffected queue families passed together
(50.428s). The broader 17-family run failed (63.311s): one historical cancellation
setup still calls current admission without a snapshot, and two suffix cases
still use per-file retirement forbidden by private/v2. Their further bounded
amendments were requested, not silently applied. Its 31.0% focused coverage is
not a passing/full-package qualification.

The newly reachable recovery controls exposed a product integration omission:
the coordinator still retired private capture as individual host files. The
approved private protocol is now connected through `planning_private_cleanup.go`:
save exact disposal authority before parent removal, preserve an existing reason
across a later outcome selection, atomically retire private output, and clean real
host settings separately. Cancellation proves DB absence before removing the
exact stopped parent. Existing natural-exit/cancellation-without-source tests
passed on Windows (25.701s); the saved-plan coordinator control passed (6.242s).
The old coordinator per-file failure matrix needs separately approved mapping to
the atomic protocol; no old assertions were weakened. Replay-history and all
remaining private/session/native/coverage gates are not qualified by these runs.

Subsequent OT20–OT22 approval (2026-11-01) authorizes only the historical
cancellation SQL setup, suffix fixture atomic cleanup, and coordinator failure
matrix alignment described in the [separate decisions](../adr/2026-11-01-private-planning-test-boundary-alignment.md).
They are now applied; historical NULL request data and other assertions remain.

### Approved OT23: remaining current admission controls, 2026-11-01

Status: explicitly approved by the user and applied. A focused real-SQLite run reproduced
15 current test families stopping at missing search request metadata (70.414s),
before their named binding/lease/recovery/fault boundaries. Approved scope is only
the positive admission records in these tests, not general fixture backfilling:

| Queue file | Current positive test families |
|---|---|
| `common_liquibase_replay_test.go` | `TestLocalLiquibaseUnknownReplayCommitsOneWarning` |
| `common_never_started_replay_test.go` | `TestStateNeverStartedCommitsFreshCloneWithoutWarning` |
| `job_retention_transaction_requirements_test.go` | `TestUnstartedJobRetentionAndDeletionAtomicityMatrix` |
| `liquibase_attempt_test.go` | `TestLiquibaseAttemptJournalTransitions`, `TestLiquibaseAttemptRetryAfterProvedNeverStarted`, `TestLiquibaseAttemptJournalRejectsUnboundOrNonStep` |
| `liquibase_binding_test.go` | `TestBindLiquibaseExecutionLeasesMountedDriver`, `TestTerminalLiquibaseJobReleasesArtifactLeasesAtomically`, `TestCommonLiquibaseAdmissionAndTerminalLeases`, `TestReadLiquibaseBindingsForRecovery`, `TestAdmitLiquibaseJobAtomicWithBundleLease` |
| `liquibase_binding_transaction_requirements_test.go` | `TestLiquibaseJobAdmissionAtomicityMatrix`, `TestLiquibaseExecutionBindingAtomicityMatrix`, `TestLiquibasePinnedBindingReadFailureMatrix` |
| `liquibase_finalization_effect_guard_test.go` | `TestLiquibaseFinalizationFencesNewTasksAndRuntimeAssignments` |

Supply the literal current request only to otherwise valid current LB admission
controls. Preserve intentionally invalid/missing-snapshot admissions, historical
migration data, all exact-ID/lease/fault/reopen/unchanged-data assertions and
production validation. Do not use this permission for `terminalHistoryFixture`.

OT23 result: all fifteen listed families passed on Windows (46.902s; focused
queue coverage 27.7%) and as a Linux executable under WSL. All original fault,
identity, lease, invalid-tag/digest/collision and reopen checks remain. The Linux
binary was removed. This is not a complete queue run or minimum-coverage proof.


### December 8: complete SP13/SP14 identity and historical-cache observations

The existing approved section 8/SP13/SP14 list still requires actual task/state
and cache-adoption observations beyond the binding-only test. The next tests
implement those existing cases; no ready test or new product boundary changes:

- `TestIssue173FullIdentityRelocationAndCache`: relocated trees, reverse file
  creation/discovery, split/equals spelling and two empty overrides; actual CAS
  manifest restore after original source disappearance. Fixed target/image/JDBC,
  equal declaration/effective/bundle/execution digests, task hashes and state IDs,
  independent snapshot bytes and zero additional SQL on cache reuse.
- `TestIssue173SemanticIdentityInvalidatesStateCache`: root order/repetition,
  resource name, ordinary setting and bundle-only bytes. New state/task identities
  and SQL apply, unchanged old execution history and replay policy. Existing
  startup tests retain the unsupported search-revision refusal.
- `TestIssue173LegacyBroadSearchCache`: the actual normal native producer at
  commit `45e281ee987b5e591583b66cb64ec52b3d81dfc0` first qualifies cold/warm
  cache and public instance deletion. The current engine validates retained
  seals/markers, performs fresh SQL and preserves old IDs/history. See the
  [fixture decision](../adr/2026-12-08-issue173-legacy-cache-fixture.md).

These tests are drafted while complete R/O/P campaigns use frozen inputs;
execution and final qualification remain pending. The native case requires the
pinned historical source archive/export template and existing images/JDBC; an
unavailable prerequisite fails, without a successful skip. CAS manifest restore
is labelled separately from external remote `source_manifest` gateway acceptance.


The F06/SP11/SP17 consumer follow-up uses the existing journal capability, with
no source filesystem seam: `TestIssue173CapturedClosureJournalRefusal` forwards
real SQLite and changes only the returned bundle reference to a generic CAS
bundle with missing root/main/child, unsupported loader, remote child or extra
unreferenced file. `TestIssue173CapturedRootChoiceRefusal` passes a shape-valid
returned saved snapshot with a contradictory WARN first-match choice through
the actual saved-request decoder and binding consumer. Each first proves
successful CAS-only binding after original source disappearance, then checks
refusal before platform/image work, zero SQL apply, full unchanged SQLite
inventory, exact copy cleanup and preserved CAS. No bad snapshot/reference is
backfilled into persistent authority; these are negative observations of an
existing component boundary. These drafted cases implement the approved F06
and SP11/SP17 obligations; they do not prove native continuation.


The SP14 fixture reopens the **same managed store path** across historical/current
processes. Only source trees are relocatable in this contract. The first native
attempt exposed an invalid fixture copy: BaseOperation correctly rejected a
changed absolute target. The parent now owns the persistent fixture root; all
historical product files remain pinned, and every cache/history/SQL assertion is
retained. In-place native qualification is pending. The 21 full-identity and
captured-consumer test events passed independently on Windows and Linux UID1000;
those focused profiles do not establish full-module coverage.


### F05 native filesystem refusals within the approved programme

The existing capacity/base-orchestration requirement family is completed with
owned Windows share-denial fixtures using the existing native OS helper:
`TestIssue173CapacityWindowsEnumerationRefusal` (store walk, engine list and
version list), `TestIssue173CapacityWindowsStaleLockDeletionRefusal` (no callback
on failed stale-lock removal), and `TestIssue173BaseWindowsResetRefusal` (no
InitBase or initialized marker after failed old-payload removal). Each has an
independent payload/lock sentinel and a successful retry after handle release.
No ready test changes, new filesystem seam, foreign paths or native runtime
absence proof are involved. Review: the operations are existing F05 requirements;
no P0–P2 issue was found in the test design. Drafts await the current frozen
native campaign before being added to its successor source snapshot.


### F05 coordinator observations and launch ownership

The existing coordinator-only capability fixture supplies four further F05
selectors: `TestIssue173CoordinatorLaunchOwnership` (covering capture mounts are
refused before intent; caller env stays owned),
`TestIssue173CoordinatorRunningReuse` (exact running parent only; foreign,
stopped, missing and failed observations cause no repeated action),
`TestIssue173CoordinatorStartedObservationRefusal` (a start reply without exact
running readback retains start_requested), and
`TestIssue173CoordinatorReconcileCuts` (attach/start/running write refusal,
failed start reply and contradictory readback retain the precise owner and stop
later actions). Each observes phase, allocation/action counts and locators;
reconciliation checks the exact attempted writer sequence. These are unit
protocol observations using the pre-existing coordinator fixture, not constructed
SQLite authority, native replay or a #170 dispatcher. Guarded SQLite durability
and native observations remain independently required. Design review found no
P0–P2 issue; no existing assertions, product boundary or schema changes.


The F05 store gate also uses a normally admitted guarded-SQLite job:
`TestIssue173NormalWorkerStoreValidationRefusal` fails the existing ValidateStore
capability before running status/binding/planning. It requires one validation,
nonterminal recovery_required with sanitized public error, unchanged unrelated
job fields and durable authority, exactly one error event, and zero runtime/SQL/
access calls. Review found no P0–P2 issue. No new capability or assertion change
is proposed; this is the already approved F05 admission/refusal family.


### D01/F13 remaining native source-isolation observation

`TestIssue173NativeSourceIsolation` completes the already approved D01 protection
observations as a separate selector using the unchanged three-step native
fixture. Before every actual invocation it inspects the exact allocated parent:
SQLRS inputs must be read-only binds, no mount may cover private capture, and
an ordinary UID1001 write probe against each source view must fail. A mount
already observed as writable/invalid grants no probe permission. While the
**unchanged** Liquibase command runs, a forwarding runtime observer polls that
parent's /proc status for the actual Java process UID/GID; requesting a user,
image metadata or a separate `id` command is insufficient. Parent logical cwd
is checked separately through actual container inspection. A process
that vanishes during observation is retried rather than mistaken for a UID.
All three real children must be observed; missing/error observations fail.
The observer stays UID0 and reads only status: /proc cwd would require extra
ptrace permission or a UID1001 observer that could interfere with idle proofs.
No container capability or private-capture invariant is changed.

The original source tree and private parent permissions remain unchanged;
Linux must run as an ordinary non-root engine with owner-private host parents.
The existing independent schema/journal/data oracle still applies. Finally the
public deletion workflow removes the result instance and every recorded native
allocation must be physically absent **before** fallback cleanup. The observer
adds no arguments/environment, production seam, journal row, seal or absence
proof. Review resolved disappearing-proc and unsafe-probe concerns; no known
P0–P2 remains in the design. This implements the existing D01/F13 requirement,
without altering a ready test or counting recovery/public/performance gates.


D01 also compares independent complete Docker-ID inventories before setup and
after normal deletion. No additional ID may remain; an unaccounted addition
fails qualification and is never removed by the test. Only exact recorded owned
IDs are eligible for fallback. The observer remains UID0 during capture so it
cannot be mistaken for an untrusted UID1001 child by the real idle verifier.


### F06 recursive includeAll and outside absolute coordinates

`TestIssue173RecursiveIncludeAllCapture` uses normal preparation and actual
owned files for nested directories: exact four file names/hashes and five
required directories, no unrelated fixture file, stable witnesses, PublishView
and CAS-only verification after moving only the original source tree within its
checked owned parent. Its nested unsupported-loader case must yield no usable
closure and preserve all source sentinels. Both positive recursion and reached
recursive refusal propagation are explicit F06 requirements.

`TestIssue173AbsoluteIncludeOutsideSourceCoordinates` embeds an existing,
readable absolute include outside every admitted source coordinate after normal
preparation. Collection must refuse, preserving both the admitted tree and the
independent outside sentinel. No fabricated binding, callback/FileOps for source
collection, native observation or persistent authority is introduced. Design
review checked exact independent oracles, source-only move containment and no
live rediscovery; no known P0–P2 remains. These complete existing F06 cases,
without changing a ready test or adding a new coverage programme.


The F06/SP19 source-boundary follow-up adds
`TestIssue173SourceNamespaceCannotGrantRootAccess`: a normal prepared binding
with roots db/shared must refuse both an embedded `/sqlrs/view/project/private`
reference and a `../private` reference to an existing readable sibling. The cwd
source map is not an extra root. Both source and outside-root sentinels must
remain unchanged and no usable closure may escape. The test uses normal
preparation, not fabricated coordinates; review found no P0–P2 issue. This is
existing F06/SP19 containment coverage, with no ready-test or product change.


F06 additionally checks `TestIssue173NonportableCwdSourceRefusal` on Linux:
an actual colon-bearing cwd can be normally prepared alongside valid selected
roots, but cannot become a portable source-view coordinate. Collection must
return the typed invalid-binding refusal and preserve all readable sentinels.
This exercises the existing portable logical-path grammar with normal inputs,
not a mutated private DTO. Review found no P0–P2; no product rule is changed.


### F06 pure source-coordinate model

`TestIssue173LexicalSourceCoordinates` checks fixed logical names after host
relocation, shared ancestors, overlapping/repeated roots and explicit defaults
parents without looking up any host file. `TestIssue173LexicalCoordinatesRefuseIncomparableFrames`
checks four incomparable contexts within one volume (absolute/relative root,
absolute/relative defaults parent, and a relative context without a lexical
shared ancestor); it must fail without using process cwd or returning a partial
model. `TestIssue173LexicalSourceQueryRefusesDifferentFrame` rejects a query from
another coordinate frame. Windows additionally checks declared cross-volume
source naming and an unknown-volume refusal in
`TestIssue173LexicalWindowsSourceVolumes` using metadata-only coordinates.
These are the existing F06 coherent-view model contracts, not native filesystem
access, constructed journal producers or injected callback failures. Review
checked Windows drive-relative semantics and independent literal outputs;
no known P0–P2 remains. No product boundary or existing test changes.


### Remaining O/F05 projection service controls

The existing O/F05 families add six selectors without changing a ready test:
`TestIssue173MarkedReopenSyncRefusal` (repeat sync failure/lost reply on a marked
namespace, immutable bytes and later exact retry),
`TestIssue173ProjectionCleanupObservesActualCancellation` (cancel after a real
removal, observe ctx at the next checkpoint, retain marker and resume cleanup),
`TestIssue173ProjectionDirectoryKindRefusal` (copies/jobs directory replaced by
an owned foreign sentinel file; refuse deletion/absence and preserve the tree),
`TestIssue173ProjectionServiceRootRefusal` (relative initial configuration and
changed cached root; no allocation or abandoned locator),
`TestIssue173ProjectionAuthorityCapabilityLoss` (real guarded queue forwarding
and refusal after the retained owner loses today's capability), and
`TestIssue173ProjectionGateCancellation` (pre-cancel, a confirmed queued waiter,
independent admitted job, release and retry).

Service cases use normally admitted real-SQLite jobs and independent inventories;
filesystem cases reuse the approved native-forwarding owner protocol fixture,
without claiming SQLite or runtime absence authority. Gate refs are observed
only to synchronize at the real waiting point; outcomes are cancellation,
isolation and reuse. Corruption moves are checked sibling paths inside the
explicit owned root and restored before cleanup. Review found no P0–P2 issue;
there is no new capability, source seam, producer, dispatcher or schema.

### F04/F06/F07 explicit defaults and restored-manifest controls

`TestIssue173PublicRelativeDefaultsWorkflow` submits a normal request with a
relative explicit defaults file. It checks all three executed steps, preserved
raw request, exact captured file names, and a public cache explanation reusing
the same state without executing SQL. `TestIssue173RestoredManifestReadRefusal`
first binds a normally admitted job from CAS after detaching its original source,
then uses the approved immutable inputbundle FileOps capability to refuse the
manifest read following a successful native materialization rename. It proves
the restored bytes, returned cleanup locator, unchanged guarded SQLite/CAS and
absence of image/runtime work after refusal. It changes no source collector.
`TestIssue173CacheExplainMissingDefaultsRefusal` checks public rejection of a
missing explicit defaults file before any new durable job, image or SQL action.

These complete existing finite families; no ready test or new boundary changes.
Review checked normal admission, a positive CAS-only control, native forwarding
before the single read refusal, independent inventories and exact cleanup.
No known P0–P2 issue remains. Component runtime observations are not native SQL
or recovery-dispatcher evidence.

## Final SP05/F11 boundary review, December 12

Within the approved F11 outside-root/security family,
`TestIssue173ProjectEntriesDoNotAuthorizeOutsideResource` adds two Unix filesystem
cases through the public normalize/collect sequence. A real in-root resource is
the positive control. Replacing it with an outside-file symlink must return no
input set, both without special project entries and with project-controlled
`.sqlrs-search-boundary` symlinks. Original outside bytes remain unchanged.
The test uses owned directories and real symlinks, with no product hook, test
skip or native continuation claim. It does not change any ready expectation.
No contradiction with existing approved tests was found.

The first draft missing-candidate fix reused the old synthetic-child boundary
probe for workspace checking. Review reproduced an outside-resource acceptance
only in that unpublished draft; the ordinary symlink negative still refused.
The unchanged new test is retained. The corrected helper resolves an existing
path directly; for a missing tail, it canonicalizes the parent with its trailing
separator retained and joins the exact leaf. It never consults a synthetic child.
The same helper replaces the Unicode-root probe. This preserves significant
whitespace and the original workspace/selected-root authority without new APIs.
The full Linux Liquibase package passed 464 test events, zero skips/failures.
P0–P2 review of this correction found no remaining issue.

## F05/F14 hosted Windows fixture refinement

The existing native sharing tests retain every original assertion. Their owned
file must be readable before locking in the same private thread-token scope,
then fail an independent open with `ERROR_SHARING_VIOLATION`. A cloned token has
optional privileges disabled on the pinned test thread only; release restores
the original token before thread reuse. There is no process/host policy change
or conditional CI skip. See the [decision and restoration review](../adr/2026-12-12-windows-read-denial-fixture.md).
