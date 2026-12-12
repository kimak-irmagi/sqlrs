> Restored from the local working directory for #174 on 2026-11-14. Approvals and measurements below are historical, not current-main qualification. References to absent documents/source files are retained as textual historical references; the original is preserved in the evidence archive. Current status: [#174 plan](issue174-quality-program-2026-11-14.md).

# #89: proposed next CLI application coverage iteration

> Delivery scope updated 2026-11-06: #174 broad coverage; repository coverage policy is unchanged.
> The approved delivery map (historical reference: `liquibase-delivery-split.md`) supersedes earlier
> all-in-#89 completion assignments, not technical invariants or test approvals.

Status: iteration and CI01–CI04/CR01–CR05 approved on 2026-10-27. The user
separately approved removing the two unreachable binary helpers and their
helper-only test. The approved incomplete-journal JF05 work is separate and has
passed its focused checks. Approval is not passing evidence.

## Measured starting point

The complete Windows `internal/cli` and `internal/app` tests passed on
2026-10-27 with Go 1.25.5: 97.0% and 93.3%, respectively. The app profile has
4762 statements, 319 uncovered; at least 81 additional statements must be covered
to reach the acceptable 95% minimum without deleting code. The target remains
100%; no package exclusion, artificial denominator reduction or execution solely
to color lines is allowed. Report genuine approved dead-code removal separately.

Raw block/column evidence is
`frontend/cli-go/coverage/issue89-cli-app-current-20261027` (literal filename,
without an extension). Its generated HTML has the same name plus `.html`.
Counts of lines below mean distinct source lines intersecting zero-hit blocks,
not a claim that braces/comments are executable statements.

| Priority | File | Uncovered lines | Uncovered statements |
| --- | --- | ---: | ---: |
| 1 | `internal/app/init.go` | 147 | 50 |
| 2 | `internal/app/ref_prepare.go` | 116 | 56 |
| Later | `user_org.go` | 54 | 22 |
| Later | `runner.go` | 49 | 20 |
| Later | `auth.go` | 47 | 22 |
| Later | `run.go` | 46 | 17 |
| Later | `cache.go` | 44 | 16 |
| Later | `provenance.go` | 42 | 17 |

This iteration covers the first two files, in that order. Their 106 uncovered
statements are an upper bound, not a promised gain: some branches are platform
specific or require reachability review. The remaining files are not silently
included as unrelated authentication/organization feature work.

## Requirement-based test list

Keep the existing tests and their positive controls. Inspect them for conflicts
before writing the additions; report any conflict for the user's choice.

1. **CI01 — init argument rejection:** conflicting positional endpoint/`--url`,
   extra operands, invalid mode/store size and missing endpoint. Assert documented
   exit category and no workspace/config mutation. Requirement:
   [workspace initialization](../user-guides/sqlrs-init.md).
2. **CI02 — existing workspace/update:** valid unchanged config, explicit update,
   invalid/unreadable config and failed engine resolution. Preserve prior bytes
   on failure; dry-run has no effects. Use deterministic filesystem fixtures and
   existing resolver hooks, not permission assumptions or timing races.
3. **CI03 — WSL repair:** already healthy, missing/invalid source, failed install,
   unexpected installed path and successful exact repair. No fallback to an
   unrelated executable or silent legacy conversion. Test the existing repair
   boundary with current hooks; do not provision a user's actual WSL installation.
4. **CI04 — init output and paths:** config-relative engine source, external
   source, empty path, closed supported config values and preserved user fields.
   Verify rendered config round-trip and newline, not internal helper call counts.
5. **CR01 — binding refusals:** psql/Liquibase normalization and collection errors
   in live/worktree/blob modes; preserve the original problem, remove owned
   temporary files and do not submit to an engine. Requirements:
   [ref contract](../user-guides/sqlrs-ref.md), [flow](ref-flow.md).
6. **CR02 — materialization failures:** source stat/read/directory failures and
   deterministic staging collisions; no returned partial tree, owned stage
   removed and unrelated files unchanged. Keep intact psql and Liquibase controls.
7. **CR03 — Liquibase paths:** split/equals flags, both search-path spellings,
   local/relative/remote references and empty list elements. Preserve remote
   references and argument order; rebase only owned local inputs. Requirements:
   [input collection structure](inputset-component-structure.md).
8. **CR04 — conversion refusal:** converter failures for changelog, defaults and
   search paths, including cleanup after staging. No partial binding escapes;
   retain the documented primary/cleanup error composition.
9. **CR05 — cleanup ownership:** duplicate paths, boundary/external paths and
   successful/repeated cleanup. Preserve caller workspace and unrelated data;
   retain the existing `--ref-keep-worktree` behavior.

## Reachability and verification rules

One concrete unreachable cluster was found by whole-frontend Go reference
search: `validateLinuxEngineBinaryForWSL` is called only by
`TestDetectBinaryFormatAndValidateLinuxEngineBinaryForWSLMore`;
`detectBinaryFormat` is called only by that helper and the same test. Neither is
exported or used by a production caller; live initialization/repair uses
`enginebin.Resolver` / `enginebin.Validate`. The user separately approved removal
of the two obsolete helpers and their helper-only test; they have now been
removed, retaining real resolver/initialization controls. Most of these dead
helpers already had coverage, so their removal is
not represented as a gain in covered requirements or as a shortcut to 95%.

The mode fallbacks also have a closed-call proof: `splitInitMode` returns only
`local`/`remote` on success; `parseInitFlags` copies that value and rejects errors;
`runInit` returns before using options on error/help. Later empty/unknown-mode
fallbacks therefore cannot handle a real successful parse. Preserve the earlier
public unknown-mode rejection rather than inventing input for those branches.

Inspect zero-hit defaults, YAML error/newline guards and post-normalization
defensive branches against their production callers and dependency guarantees.
A missing test is not dead-code evidence. Remove only a branch with a documented
closed-input/call-graph proof and no independent requirement; do not fabricate a
custom marshaler, impossible filesystem state or real-time race to color it green.
If testing requires a new product dependency boundary or changes behavior, stop
that part for separate design approval. No CLI/API/schema/authentication redesign
or change to the approved engine recovery policy is proposed.

Run the focused additions, then both full client packages and coverage again.
Record exact source/tests/platform and keep native backend qualification separate.
Linux/WSL-only paths need their applicable platform or an honest uncovered result;
do not label them globally unreachable from a Windows-only profile. If the app
remains below 95%, present the measured next-file plan and ask for another
iteration; this proposal does not authorize indefinite further iterations.

Implementation checkpoint: CI01–CI04 and CR01–CR05 additions passed the focused
`TestIssue89` run, along with the existing init regression selector after the
approved removal. Stage-read faults independently confirm that the actual
owned stage exists before refusing the read. Cleanup error composition is
checked at its existing error boundary, separately from the genuine stage and
pipeline controls; no fictitious callback is added to a blob ref context.
The full app runs have now passed on both platforms. These focused profiles
are not full-package coverage evidence.

## Completed iteration and proposed next iteration

The immutable `frontend/cli-go/coverage/` result manifests are:

| Run basename | Result | Covered / total statements | Coverage | Skips |
| --- | --- | ---: | ---: | ---: |
| `issue89-app-windows-20261027-approved-iteration` | PASS | 4461 / 4728 | 94.3528% | 7 |
| `issue89-app-linux-20261027-approved-iteration` | PASS | 4614 / 4954 | 93.1369% | 22 |
| `issue89-cli-windows-20261027-full-recheck` | PASS | see profile | 97.0% | 0 |

All three record production fingerprint
`d5138d6cf4ef70385e0771cb5178b75572affa4ceb49e5d76ed65d427bb27a16`
and test fingerprint
`20b609e015999fe69322192517f64029a08eac2577829a71c97f772b58914ae7`.
Each has matching `.result.json`, `.jsonl`, `.out` and build manifest. Skips
are retained explicitly, including platform, symlink and terminal limitations;
they are not newly introduced skips or native environment qualification.
The first full Windows CLI run failed `TestStatWSLFSTypeSuccess`: its existing
five-second context expired while executing stub commands. The unchanged
focused test and fresh full suite subsequently passed. The cause of the delay
is unproven; preserve the original failed manifest rather than erasing it.

The app denominator decreased by 34 after the approved dead-code removal;
uncovered statements decreased by 52. This is not a claim that all 52 were
newly exercised requirements. No Windows/Linux profile union is used.
The minimum still needs 31 additional statements on Windows and 93 on Linux
at these denominators. #89 is not complete.

The original proposal below is retained as context and superseded by the
approved revised CF matrix later in this document. Neither the target nor this
upper-bound inventory guarantees a particular gain.

| Order | File | Windows zero-hit lines / statements | Linux zero-hit lines / statements |
| --- | --- | ---: | ---: |
| 1 | `init.go` | 100 / 35 | 160 / 68 |
| 2 | `user_org.go` | 54 / 22 | 54 / 22 |
| 3, Linux only | `init_btrfs_linux.go` | not compiled | 51 / 20 |
| 4 | `runner.go` | 49 / 20 | 49 / 20 |

Line counts retain the block-intersection definition above. Reassess the
remaining ranking after each file; do not start unrelated authentication work
implicitly. Proposed requirements/tests:

- **CF01 — init failure preservation:** strict btrfs provisioning refusal,
  configuration read/type failures and rejected source resolution leave prior
  configuration intact; no fallback backend or installation at another path.
  Use existing resolver/provisioner hooks and owned temporary files only.
- **CF02 — init path/default invariants:** explicit, empty and relative engine
  sources, state-root precedence and malformed configuration maps. Trace late
  guards to actual callers first. Preserve platform constraints; never invent
  an unsupported YAML value or change user environment to reach an error.
- **CF03 — users/organizations orchestration:** existing documented help and
  invalid argument exits, HTTP refusal for each supported action, JSON writer
  failure, and failure to persist a returned canonical organization endpoint.
  Use `httptest` and owned configuration, no real account/service mutations.
  Retain token secrecy, trust checks and the remote-only policy unchanged.
  Requirement: [users/organizations](../user-guides/sqlrs-users-orgs.md).
- **CF04 — Linux btrfs fail-closed paths:** prerequisite, unmount, image,
  filesystem inspection, mount and ownership errors propagate without success
  or an unintended format. Use existing command hooks and owned fixtures;
  no actual device formatting, mounts or elevated commands. Check both refusal
  and documented successful controls. Requirement: [init](../user-guides/sqlrs-init.md).
- **CF05 — dispatch and ref failures:** effective-token refusal stops dispatch;
  alias preparation failures do not execute a run or print a DSN; malformed ref
  invocations retain the original parser error and do not leak a worktree.
  Use existing runner dependencies and real public parsing, not unreachable
  hand-built command combinations. Requirements: [aliases](../user-guides/sqlrs-aliases.md)
  and [refs](../user-guides/sqlrs-ref.md).

Existing tests must be reviewed before additions. No old test alteration is
authorized by this proposal. A newly identified boundary, legacy behavior
change or dependency-contract assumption needs separate design approval.
Retain evidence for guards that are not demonstrably reachable or dead rather
than deleting them for a percentage. Produce a fresh full per-platform result
and line report; if still below 95%, request another iteration.

## Revised CF matrix after critical review (approved 2026-10-27)

This section supersedes the five broad CF descriptions as the executable test
proposal. CF01–CF05 remain grouping IDs, not five individual test cases. Source
coordinates below refer to the recorded production fingerprint, not future line
numbers. W/L means Windows/Linux. An already covered control or stronger assertion
is useful but is not counted as a predicted gain. No production or test code is
changed by this revision.

### Reachability and exclusions before implementation

Classify every remaining zero-hit block in the four selected files as **R**
(reachable through supported inputs/existing dependency boundaries), **P**
(requires its actual platform or effective UID), **D** (closed-call proof of no
requirement), or **U** (not yet proved either way). Record block coordinates,
caller, requirement, existing control and proposed case in the implementation
worksheet before exercising/removing it. U is not permission to delete or to
construct an impossible input. D requires a separate recorded proof; removing
an old test still needs the user's explicit approval.

| Residual group | Classification / treatment |
| --- | --- |
| `init.go:128,227–268,319,635,1039,1063–1077` | P: actual Windows branches. Do not drive them under Linux by replacing only a platform predicate. |
| `init.go:626` | P: rejection on non-Linux; Linux cannot execute this rejection. |
| `init.go:629–634` | P: Darwin only; not promised by W/L qualification or removed as dead. |
| `init.go:291–304` | P/R: Linux strict-provisioner dispatch and results; CF01.1. |
| `init.go:439,801–810` | R: supported empty/absolute/relative source handling; CF02.1. |
| `init.go:67,168,216,220,273,325,390,400–417,446–487,511,674,738,747,759–764,793,872,1031,1053` | U pending caller/dependency audit, except documented platform paths. In particular, a second read failing after an earlier successful read is not a deterministic static damaged-file fixture. No timing races, unsupported marshaler or gratuitous helper-only inputs. Preserve existing checks and honest coverage gaps. |
| `user_org.go:31,148,183,214,256–340,351` | R via public parser, real command handler and local HTTP server; CF03. |
| `init_btrfs_linux.go:79,94,134,153–165,202–208,235–245,270` | R on Linux; CF04. |
| `init_btrfs_linux.go:116,339` | P: non-root prerequisite / root routing respectively. Separate UID-qualified runs, without changing the process UID inside a test. |
| `init_btrfs_linux.go:86,232,277,304,403` | U: prove actual caller/error or normalized-output reachability first. Empty `strings.Fields` after nonempty `TrimSpace` is not assumed reachable. No privileged permission assumptions for `Stat` failures. |
| `runner.go:209,357,377,398,407–425,488,561–572` | R candidates below; use real parsing and stage pipeline. Standalone helper inputs do not prove full public dispatch reachability. |
| `runner.go:223,317,426` | U: public composite-command validation and alias-kind validation may reject earlier. Do not bypass them with fabricated parsed commands. |

The union of these coordinates covers the current residual groups, not a claim
that all are testable in this iteration. Recheck both profiles for block-level
differences before implementation. Keep `auth.go`, the engine recovery protocol,
Darwin qualification and unapproved legacy policy changes outside this iteration.

### Concrete additions and preserved controls

All new case names below use `TestIssue89CF...`; the table has 19 case groups,
with each listed variant an independent subtest/observation. Variants are
enumerated, not hidden behind
“all supported actions.” Existing tests remain unchanged.

| ID / platform / source | Fixture and permitted boundary | Observable assertions / difference from existing tests |
| --- | --- | --- |
| CF01.1 / L / `init.go:291–304` | Existing valid workspace; public `init local --update --snapshot btrfs --store image <owned path>`; existing provisioner returns a sentinel error. Paired success returns a distinct owned store path. | Refusal: exit 1, prior config bytes unchanged, no fallback provisioning/engine execution. Success: persisted store path is the returned path. Existing `TestRunInitReturnsExitErrorWhenLinuxBtrfsInitFails` checks exit category; `TestRunInitUsesLocalBtrfsStoreResult` is the preserved success control. Do not promise new block hits from these stronger preservation checks. |
| CF02.1 / W,L / `init.go:439,801–810` | Existing source-path boundaries with empty, absolute, config-relative and invocation-relative paths; blank cwd uses saved process cwd. No `Chdir`. | Exact base-directory semantics and unchanged input strings; no file creation or source execution. Compare `TestInitRelativeEnginePathWithinWorkspace`, `TestInitRelativeEnginePathOutsideWorkspace` and CI04 before adding only missing variants. Helper-level evidence is labeled as such. |
| CF02.2 / W,L / state-root semantics, conditional | Existing supported state-root environment override isolated by `t.Setenv`, plus normal default resolution in an owned user-directory fixture if the existing paths API supports it. | Override wins without creating global directories. Do not inject a paths failure unless actual OS-specific resolver inputs prove it is reachable. Existing successful root controls retained; unresolved error arms remain U, not an obligation to invent a new hook. |
| CF03.1 / W,L / `user_org.go:31,148,183,214,256,289` | Public `user`/`org` handlers: Unicode-dash option for each; `org get " "`; `org create " "`. | Exit 2, correct parser category, zero HTTP requests/config writes and no token in output. Compare existing argument-validation tables; add only missing handler-level/blank-reference observations. |
| CF03.2 / W,L / `user_org.go:259–262,292–295` | `user --help`; `org --help`, through handlers, with request-counting local server. | Matching usage, nil error, zero HTTP requests and unchanged config. Existing parser-only help tests are controls, not substitutes for command-level short-circuiting. |
| CF03.3 / W,L / `user_org.go:274,281,304,335` plus controls | Local HTTP server returns a fixed structured 403 separately for `user me` (GET `/v1/users/me`), `user register` (PUT same), `user create` (PUT `/v1/users/by-identity`), `org create` (POST `/v1/organizations`), `org ls` (GET same), `org get acme` (GET `/v1/organizations/acme`). Use documented required identity flags for create. | Exactly one request of the expected method/path, original structured refusal propagated, no success output/config mutation/token disclosure. Preserve successful `TestRunUserCommandsRemoteOutput` and `TestRunOrgCommandsRemoteOutput`. The already covered me/list refusals are controls, not promised gains. |
| CF03.4 / W,L / `user_org.go:307–310,338–340` | Successful `org create acme` and `org get acme` JSON responses, separately with a sentinel failing writer and a working writer. | Exact write error propagated; one request only. Successful control is decodable JSON with the expected organization. A write failure after creation does not imply rollback; no second create, no success return, no promise of empty partial output. |
| CF03.5 / W,L / `user_org.go:317–320` | Successful organization creation, human and JSON separately; stored remote session at installation scope, trusted canonical endpoint, absent writable configuration target at the existing persistence boundary. Independently establish trust validation succeeds so a trust refusal cannot masquerade as persistence failure. | Exit 1 identifies successful creation requiring profile recovery; original config remains unchanged/absent, one create request, no retry or token disclosure. JSON may already contain the created result; do not require empty stdout. Existing `TestReconcileCreatedOrganizationFailurePolicies` covers the helper; new case must exercise handler propagation. |
| CF03.6 / W,L / `user_org.go:351–353` | Existing reconciliation boundary: stored session already scoped to an organization, and separately missing installation endpoint. | Nil result, no profile rewrite/HTTP request. Preserve existing untrusted-canonical refusal and successful switch controls; do not weaken trust validation. |
| CF04.1 / L / `init_btrfs_linux.go:79,94` | Pure store planning: image directory and non-`/dev` device spelling. | Exact documented plan; no command or filesystem mutation. Compare existing planner tests before adding missing variants. A `/dev` name may appear only as inert planner data, never as a command target. |
| CF04.2 / L / `init_btrfs_linux.go:134,235–245` | Owned file-as-parent collision; separately failing stub `truncate`. Enter both leaf and caller where needed to distinguish caller propagation. | Correct originating error, no returned usable store, zero format/mount/chown after refusal; unrelated sentinel bytes unchanged. `Stat` permission failures are not fabricated. |
| CF04.3 / L / `init_btrfs_linux.go:153–165,270` | Stub mount inspection fails; foreign mounted FS without `--reinit`; `--reinit` with deterministic unmount refusal. Separate scenarios. | Error/refusal preserved and no subsequent destructive command. Existing loopback second-pass cases and successful format/mount/reuse cases remain controls; only missing observations are additions. |
| CF04.4 / L / `init_btrfs_linux.go:202–208` | Stub device-filesystem inspection fails; separately existing foreign FS without reinit. All command targets are owned temporary paths. | Error preserved, zero format/mount/chown after refusal, original fixture unchanged. Existing device second-pass and successful format/mount tests retained. |
| CF04.5 / L non-root / `init_btrfs_linux.go:116` | Existing lookup hook reports required tools present but `sudo` missing; `os.Geteuid()` must genuinely be nonzero. | Actionable prerequisite error; no command execution. Root runs report this scenario inapplicable, not passed. Do not count a skip as qualification. |
| CF04.6 / L root / `init_btrfs_linux.go:339–341` | Existing command hook in a genuinely root-run focused test; paired non-root control uses same owned target. | Root forwards command directly, non-root forwards via stubbed `sudo`; exact args, no process executed. The general full suite remains unprivileged; this focused root test is not root qualification of the full package. |
| CF05.1 / W,L / `runner.go:209–211` | Public protected command; existing effective-token resolver returns a sentinel error. | Exact error, zero dispatched handler/stage/HTTP calls, no token disclosure. Preserve successful `TestRunnerResolvesEffectiveTokenForProtectedRemoteCommand`; no authentication-policy change. |
| CF05.2 / W,L / `runner.go:357,377,398,419` | Valid psql and lb aliases, each standalone and followed by a documented run stage; real stage binding/submission fails deterministically before success. Four variants. | Original failure, zero run calls/DSN output, owned staging/worktree cleaned, unrelated files unchanged. Use real stage dependencies; do not invent a new runner stage hook. Successful existing alias pipeline controls retained. |
| CF05.3 / W,L / `runner.go:407–425` | Valid lb prepare alias followed by run: ordinary successful preparation, and documented prepare-only/handled outcome only if genuinely reachable in this composite pipeline. | Run gets exactly the prepared result in normal case; handled case suppresses run only under the documented contract. If handled cannot occur here, classify that arm U/D with proof instead of fake stage results. |
| CF05.4 / W,L / `runner.go:488,561–572` | Real malformed `run <alias>` and `run:psql` invocations, each with and without a real ref flag; run-help after a genuinely created ref context only if public parsing permits it. | Original parse error/help semantics, no SQL, owned worktree cleanup, keep-worktree policy retained. No helper call is presented as public dispatch evidence. Unreachable post-ref help remains U/D rather than forcing late help. |

Conditional/U portions are analysis tasks, not unconditional promises of new
tests or coverage. If the supported caller cannot reach an arm, keep the gap and
record the proof; do not add a new requirement/boundary without separate approval.

### Safety harness and qualification rules

For every CF04 command-capable scenario, replace **all three** existing lookup,
ordinary-command and allow-failure-command hooks before invoking the subject;
restore them with `t.Cleanup`. Both command hooks reject every unlisted command,
phase, flag and target with an immediate test failure; no fallback to real exec.
Allow only owned temporary filesystem targets. `sudo`, `mkfs`, `mount`, `umount`,
`truncate` and `chown` are recorded stub invocations, never actual processes.
For each refusal, independently assert the forbidden later command set is empty
and unrelated bytes remain intact. No parallel tests while package hooks or
`t.Setenv` are active. Do not modify the user's WSL installation, devices or
actual home-directory files; temporary environment overrides are restored.

Each HTTP test uses only its local server; reject unexpected requests, count
mutating requests and disallow retries in the observed command. Synthetic token
values must not occur in stdout/stderr/errors. Do not add broad stderr redirection
or a production seam solely for tests; if a necessary diagnostic assertion lacks
an existing controllable boundary, report it for separate design approval.

Before each addition, the worksheet must name its existing control and distinguish
new branch evidence from a stronger already-covered invariant. Existing tests
requiring particular direct helper behavior are not silently rewritten. Re-audit
the matrix against fresh block-level reports after each file, then run complete
app and CLI packages separately on W/L, preserving skips, failures and identities.
Generate per-platform HTML/line reports. No failed/partial profile or cross-OS union
qualifies the minimum; no gain is promised for P/U/controls. If below 95%, obtain
approval for another measured iteration, not permission to expand this one.

### Repeat review

The five original findings are addressed: concrete observations now map to source
groups and requirements; duplicate controls are named; platform/UID-only and
unproved arms are separate; command safety fails closed; organization creation
and downstream failure are distinct and forbid a second mutation. A second pass
also removed assumptions that JSON output could be rolled back or that a handled
composite stage / late help is necessarily reachable. No further blocking
inconsistency was found in this documentation review. Implementation feasibility
of U arms and attaining 95% remain open, explicitly not acceptance evidence.
The user approved this revised matrix on 2026-10-27 ("принято, продолжаем").
Approval authorizes this iteration, not a passing result or further iterations.

## CF implementation and full remeasurement

The approved iteration is implemented in five new `issue89_cf_*_test.go` files.
Existing tests and production code were not changed. Source-path/default-root
checks are boundary tests, not native engine discovery evidence. The Linux
strict-provisioning update check strengthens byte preservation; user/org tests
exercise the actual handlers and local HTTP requests. The btrfs harness rejects
unlisted commands at all three existing hooks. Real parser/stage paths prove
refusal, successful prepared-instance forwarding and detached composite handling.
No ref worktree is created by the malformed argument cases; they do not claim
post-creation cleanup evidence, which remains with the earlier CR controls.

The first authoring runs exposed incorrect new fixture assumptions: a successful
organization create must return 201, and an unknown raw tool argument is not
necessarily a CLI parser error. These fixtures were corrected to 201 and an
invalid documented `--ref-mode`; the real run parser is no longer bypassed by a
dispatch double. Neither correction changes a requirement or weakens an existing
test. The first failed manifests are retained, not used for coverage acceptance.

The corrected focused Linux run passed all 73 Go pass records (including parent
records), with no skips. A separate exact-selector root run passed privilege
routing at effective UID 0; it executes no real command. The ordinary full Linux
suite runs without root; its missing-sudo check passed there. The initial direct
root launcher misparsed an unquoted PowerShell flag; the corrected argument-array
invocation is the recorded root evidence, not the failed launcher.

| Full current package | Windows | Linux |
| --- | ---: | ---: |
| `internal/app` | PASS, 4494 / 4728 = 95.0508%, 7 skips | PASS, 4660 / 4954 = 94.0654%, 22 skips |
| `internal/cli` | PASS, 2165 / 2231 = 97.0417%, no skips | PASS, 2153 / 2231 = 96.5038%, 2 skips |

Evidence, identities, retained skip names and artifact hashes:
[CF client report](issue89-cf-client-evidence-2026-10-27.json). Full app profiles
have adjacent generated HTML reports. Production source remains `d5138d6c…`;
tests are `9c685987…` (full hashes in the report). No code deletion or denominator
change occurred: +33 covered Windows app statements and +46 Linux app statements
relative to the preceding iteration. Windows minimum is met, Linux still needs
47 statements. No Windows/Linux or root/full-suite union is used. #89 is not done.

### Reachability audit outcome (no removal implemented)

Concrete closed-input candidates were found, not executed with fabricated data:

- `detectMountFSType` and `detectSourceMount`: the `len(fields)==0` returns after
  a nonempty `strings.TrimSpace` result are unreachable because `TrimSpace` and
  `Fields` use the same whitespace predicate. This was checked in local Go 1.25.5
  `strings/strings.go`; retain the real earlier empty-output handling.
- `normalizeMountTarget` and `dedupePaths`: an empty result of `filepath.Clean`
  is impossible; the standard-library contract returns `.` for an empty result.
  This is not permission to change empty-path behavior to something else.
- `runInit`'s store-type error arm receives only `resolveStoreTypeForPlatform`,
  which returns nil error on every branch; `deleteNested`'s zero-key guard has
  only four production calls, each with five literal keys. These are closed-call
  candidates, not generic public API error contracts.

These candidates remain unchanged in the qualified source; deleting them and
adjusting a helper signature/old tests are not smuggled into this iteration.
Other U arms retain the documented unresolved status. `ensureLoopImage`'s
file-as-parent fixture demonstrates a real `Stat` refusal before `MkdirAll`,
not coverage of a later mkdir failure. The loopback caller's separate image
creation error arm remains uncovered; no hit is claimed merely from the leaf test.

## Proposed next iteration after CF (not approved)

Only Linux app is below minimum. Use its full current profile above, not the
earlier profile or a focused run. After auditing the largest file, proceed in
decreasing zero-hit-line order; ties may be handled in either order:

| File | Zero-hit block-intersected lines | Uncovered statements | Treatment |
| --- | ---: | ---: | --- |
| `init.go` | 151 | 65 | First classify retained P/U and closed-input candidates; no claim they are all exercisable on Linux. |
| `auth.go` | 47 | 22 | Existing auth-manager/provider boundaries only; no browser, login service, credential store or authorization redesign. |
| `run.go` | 46 | 17 | Actual missing/empty option values and existing input/error boundaries. |
| `ref_prepare.go` | 44 | 20 | Actual collection/staging paths; prove reachability before helper-only additions. |
| `cache.go` | 44 | 16 | Public cache wrapping/parsing and cleanup on failure. |

The 75 uncovered statements in the latter four files are only an upper bound;
neither reaching 95% nor a particular gain is guaranteed. The original group
outline below is historical context; the revised CN matrix below supersedes it:

1. **CN01 — reachability worksheet, analysis first.** Carry forward P/U, record
   exact callers and standard-library proof for each proposed deletion above.
   No old test/signature alteration without a separate explicit approval.
2. **CN02 — auth provider callbacks** (`auth.go:35–41,232–238,354–359`): actual
   default loader against a local HTTP server; existing fake manager invokes
   logout and token-resolution provider callbacks. Separately successful provider
   translation and sentinel loader refusal; verify provider/endpoint and original
   error, no remote requests/token output. Do not count an uninvoked callback.
3. **CN03 — auth refusal/output preservation** (`auth.go:55,139,173,207–213,300`):
   Unicode-dash argument fails before manager; provider-discovery refusal prevents
   login; manager login refusal is preserved; successful login followed by failing
   output writer returns the write error without another login. Use existing
   manager/provider controls, not real OAuth. Reconciliation read/write failures
   must be reached with owned valid configuration and unchanged prior bytes;
   YAML-marshal guards stay U absent supported input proof. Requirements:
   [auth](../user-guides/sqlrs-auth.md), [config](../user-guides/sqlrs-config.md).
4. **CN04 — run input refusals** (`run.go:52–89,117–123,231–237,295–344`): missing
   and blank `--instance`, `--ref`, `--ref-mode` values; separately malformed
   mode and keep-worktree without ref. Preserve exit/parser category, zero engine
   requests, no new worktree. Existing psql/pgbench collectors get failing source
   reads/stdin through their existing interfaces; no returned partial steps or
   stdin and no SQL. Empty pgbench file argument and failing stdin/file reader
   are separate cases with intact controls. Requirements:
   [run](../user-guides/sqlrs-run.md), [run refs](../user-guides/sqlrs-run-ref.md).
5. **CN05 — ref artifact/cleanup refusals** (`ref_prepare.go:62,83,143,167–175,282–291,348,454–492,588–600`):
   supported defaults-file/search-path split/equals spellings, remote/empty
   elements preserved; actual collector/converter failure returns no binding.
   Staging mkdir collisions only after independent proof that an owned stage
   exists and the source tree remains coherent; assert exact owned cleanup and
   unrelated-byte preservation. If a late missing-value/empty-clean-path arm is
   precluded by normalization, retain U/D rather than inventing a new public
   requirement. Requirements: [refs](../user-guides/sqlrs-ref.md), existing
   [input collection](inputset-component-structure.md). Review CR and CF controls
   first; they are not duplicated as claimed gains.
6. **CN06 — cache explain refusals** (`cache.go:20–35,59–75,95–104,128–141`):
   missing wrapper, wrong action, Unicode dash, help at wrapper/raw/alias levels;
   alias/raw watch and provenance flags refused before engine requests; actual
   trace failure and explain refusal preserve the original problem and remove
   owned staging, with positive output controls. Use existing cache/binding hooks
   and owned configuration; no new trace hook or remote platform dependency.
   Requirement: [cache explain](../user-guides/sqlrs-cache-explain.md).

Before implementation, compare existing named controls and request the user's
choice for any contradiction. No new product boundary or behavior is implied.
End with full app/CLI W/L runs and fresh per-line reports; no new skips or
assertion weakening. Obtain permission for this iteration first and again if its
full remeasurement is still below minimum. Independent engine failures are not
resolved by client coverage and are not grounds to close #89.

## Revised CN matrix after critical review (approved 2026-10-27)

This is the implementation proposal in place of the broad CN01–CN06 outline.
It changes documentation only. Source coordinates refer to the CF report's
`d5138d6c…` source fingerprint. R = a concrete supported path or existing
dependency boundary; A = analysis only, with no promised test/gain. All proposed
new test names start `TestIssue89CN`; each enumerated variant is its own subtest.
All tests apply to W/L unless stated otherwise. Root, real devices, browser,
OAuth services, private izess and real credentials are out of scope.

### Existing controls: rerun, do not duplicate as gains

| Existing control | What is already checked / implication |
| --- | --- |
| `TestParseRunArgsMissingInstanceValue`, `...Equals`, `...Whitespace` | Missing/empty `--instance` parser refusals already exist. No new parser-only copies. |
| `TestParseRunArgsRejectsRefModeWithoutRefAndRejectsBlobKeepWorktree` | Blank ref mode, mode without ref, keep-worktree without ref and blob/keep conflicts already exist. Reuse as controls. |
| `TestRunCacheHelp`, `TestRunCacheRejectsMissingWrappedStage`, `TestRunCacheRejectsUnsupportedWrappedStage`, `TestRunCacheRejectsWatchFlags`, `TestRunCacheRejectsEmptyWrappedKind` | Top-level help, `explain` alone, wrong wrapped family, raw watch and empty kind already exist. New cache rows must target a different observation. |
| `TestRunAuthSecondPassErrorBranches` | Manager login/status/logout refusal already exists. No new manager-error-only table. |
| `TestRunAuthLoginRemoteSessionUsesDiscoveredProvider`, `TestRunAuthLoginAutoSwitchesRootProfileToSingleOrganization`, `TestRunAuthLoginNoBrowserPrintsAuthorizationURLBeforeFinalOutput` | Positive provider/login/switch/output ordering controls, not newly qualified OAuth. |
| `TestPersistSelectedProfileEndpointErrors`, `TestReconcileLoginEndpointPolicyBranches` | Missing persistence target/read failure and policy refusals have helper-level controls. They do not prove all post-login failure propagation. |
| `TestIssue89LiquibasePathConversionRefusals`, `TestIssue89LiquibaseRebaseResourceKinds`, `TestIssue89RefBindingFailureRetainsProblemsAndRemovesStage`, `TestRefPrepareFilesystemErrorBranches` | Existing converter/read/collision controls are retained; they do not prove a later mkdir arm was reached. |
| `TestCollectPrepareTraceFailsWhenPsqlInvocationInputsCannotBeCollected`, `TestCollectPrepareTraceFailsWhenLiquibaseInputsCannotBeCollected`, `TestProvenanceTraceHelperErrorAndFallbackBranches` | Trace helper failures already exist; they are not cache pipeline trace-failure evidence. |

Before each addition, inspect that control's actual assertions and the current
zero-hit block. If they already establish the proposed observation, reuse rather
than add a duplicate. Differences between helper and public-command evidence
must be stated, not hidden by a shared test name.

### CN01 — analysis before additions

| ID / status | Required evidence | Outcome / limits |
| --- | --- | --- |
| CN01.1 / A | Revisit all 65 zero-hit `init.go` statements using the existing P/U worksheet, actual callers and dependency contracts. | Classify each residual block; Windows/Darwin-only blocks remain platform gaps in Linux. A case not tied to a supported input is not an executable obligation. |
| CN01.2 / A | Record full closed-input proofs for the Fields/TrimSpace, Clean, store-type nil-error and literal-key candidates above; compare existing helper tests. | Propose exact deletions separately. This approval would not authorize helper-signature/old-test changes; no denominator gain is budgeted. Retain genuine empty-output and empty-input behavior. |

### CN02/CN03 — auth wiring and distinct failure stages

Requirements: [auth](../user-guides/sqlrs-auth.md),
[configuration](../user-guides/sqlrs-config.md). No changes to auth policy,
session persistence, refresh, revocation or transport trust are proposed.

| ID / status / source | Concrete variants and existing boundary | Required observations and forbidden effects |
| --- | --- | --- |
| CN02.1 / R / `auth.go:39–41` | Real default provider loader against `httptest`: valid advertised provider response; separately structured HTTP 403. Expected GET `/v1/auth/providers/google`; fixed loopback endpoint, bounded context. | Exactly one expected local request and original provider fields or structured refusal; no browser/token endpoint request and no external network. Client-package provider tests are supporting controls; this is app default-delegation evidence, not a real login. |
| CN02.2 / R / `auth.go:232–238` | `runAuth logout` in remoteSession mode. Existing fake manager invokes the actual supplied ProviderResolver exactly once with `google`. Existing loader boundary returns valid detail or a sentinel error, separately. | Assert callback exists, receives exact provider/selected endpoint and maps ID/issuer/client/token/revocation endpoints correctly; refusal preserves error identity and no provider configuration. Fake manager returns the observed callback outcome. Exactly one logout invocation, no real revoke. This qualifies callback wiring, not real manager revocation/error policy. |
| CN02.3 / R / `auth.go:354–359` | `resolveEffectiveAuthToken` for a remoteSession without override token. Existing fake manager invokes supplied ProviderResolver; success and sentinel loader refusal separately. | Exact callback arguments and ID/issuer/client/token-endpoint mapping; error identity and no partial provider config on refusal. No real token request/store write. Existing resolved-token tests remain controls for the outer result; this case does not qualify refresh or login. |
| CN03.1 / R / `auth.go:55,139` | Public `auth` invocation with a Unicode-dash option, once through `parseAuthArgs`, once through the handler if needed to add the short-circuit observation. | Exit 2 / documented diagnostic, zero manager/provider calls, no config writes or secrets. Add handler case only if absent; parser-only repetition is not a coverage gain. |
| CN03.2 / R / `auth.go:173–175` | RemoteSession login with existing provider-loader boundary returning a sentinel refusal before LoginGoogle. Pair with existing successful discovered-provider control. | Error wraps the original refusal, selected provider appears in the safe diagnostic, LoginGoogle/logout/token-resolution count is zero; unchanged owned config and no secret output. Do not substitute a manager login refusal for this earlier stage. |
| CN03.3 / R / `auth.go:207–209` | Successful fake LoginGoogle, no reconciliation needed (existing supported oidcSession control), JSON output writer fails with a sentinel error; paired working writer. | One completed login, write error propagated / valid sanitized JSON on control, no retry/logout or artificial session rollback. Token and AuthorizationURL excluded from output. Partial output need not be empty. Human writer failures are not included: that renderer currently returns nil and changing it would need a separate behavioral design. |
| CN03.4 / R / `auth.go:210–213` | Successful fake remoteSession login, valid owned workspace, provider discovery through existing boundary; local current-user endpoint returns a structured refusal during reconciliation. Human and JSON output separately, with working writers. | Prove login completed once before the current-user request. Exit 1 explicitly reports successful login requiring endpoint recovery; old config bytes unchanged, successful-login output may exist, tokens absent. No second login, automatic logout or synthetic rollback. Existing helper policy failures are controls, not this propagation proof. |
| CN03.5 / A / `auth.go:300,320–322` | Post-login persistence read/write refusal after trusted canonical selection. First specify an existing-boundary, deterministic fixture proving trust and persistence were reached. | Not an unconditional new test: earlier config loading may reject a static broken file; permission assumptions/races are forbidden. Reuse missing-target/read helper controls. If no existing seam supports the scenario, retain U and request separate design, not a hidden new hook. Never compare against bytes deliberately changed by the fault fixture as though product code changed them. |
| CN03.6 / A / `auth.go:35–37,254–256,320–322` | Default manager construction, default switch arm and YAML serialization guards: inspect actual caller/dependency reachability first. | No real manager login or credential-store access solely to execute a constructor; no fabricated action or custom marshaler. Keep uncertain arms U and obtain approval before any old-test/signature change. |

The manager's fake may record a completed synthetic session, but this is not
evidence of persistence to an actual credential store. Check no rollback methods
were called, not that a real session was deleted/restored. Synthetic bearer/refresh
tokens and post-login AuthorizationURL must be distinguishable from safe endpoint
identifiers, with explicit output redaction assertions. This does not forbid
documented endpoint output or the existing pre-login `--no-browser` authorization
URL diagnostic; those controls stay intact. Local HTTP is allowed; only external
network is forbidden.

### CN04 — run parser and input boundaries

Requirements: [run](../user-guides/sqlrs-run.md),
[run refs](../user-guides/sqlrs-run-ref.md). Real parsing must not be replaced
by a fake dispatch returning success (the CF authoring error must not recur).

| ID / status / source | Concrete variants | Assertions / difference from controls |
| --- | --- | --- |
| CN04.1 / R / `run.go:52–89` | Raw run: final `--ref` without value; `--ref " "`; `--ref=`; final `--ref-mode` without value; `--ref-mode=`. | Correct missing-value flag/category before ref creation, zero engine calls; no workspace changes. Existing blank split-mode and all instance cases are reused, not new cases. |
| CN04.2 / R, stronger control / `run.go:117–123` | Public raw and alias command malformed ref mode; keep-without-ref, only where an actual handler-level short-circuit is still absent. | Original parser diagnostic and no SQL/worktree creation. CF malformed-run and existing ref parser tests may already cover this; reuse when equivalent and budget zero guaranteed new hits. |
| CN04.3 / R / `run.go:231–237,295–305` | Existing psql and pgbench context collectors: each separately receives missing-source/stat refusal, source-read sentinel, and stdin-read sentinel through existing FileSystem/Reader interfaces; valid context has owned root and selected base. | Expected source/error retained, no usable partial steps/materialized stdin on error, source/unrelated bytes preserved. Label context-collector evidence, not HTTP execution evidence. `TestBuildPsqlRunStepsStdinReadError`, file-step error tests and pgbench success controls remain in place; add only absent context propagation variants. |
| CN04.4 / R, helper evidence / `run.go:327–344` | `rewritePgbenchFileArg` blank file value; `readPgbenchFileSource` failing Reader; owned nonexistent source file, separately. | Missing-file category or original I/O refusal; no returned usable content. No engine calls are claimed from helper tests; compare existing file/stdin controls first. |

### CN05 — artifacts versus unproved late filesystem failures

Requirements: [refs](../user-guides/sqlrs-ref.md),
[input collection](inputset-component-structure.md).

| ID / status / source | Concrete variants | Assertions / evidence limits |
| --- | --- | --- |
| CN05.1 / R / `ref_prepare.go:454–492` | Actual blob binding with valid owned source/virtual Git tree and `--defaults-file <path>` versus `--defaults-file=<path>`; `--searchPath <list>` versus `--search-path <list>`, each containing one valid local entry and a retained empty item. External schemes are separate refusal controls under approved SP23/OT09. | Correct local files/dirs staged, local/cwd root order and relative resource name preserved. Returned cleanup removes only owned stage; source/unrelated sentinel retained. If existing CR/resource-kind controls already establish a variant, rerun rather than duplicate. |
| CN05.2 / R, existing-control comparison / `ref_prepare.go:62,83,143,167–175` | At the same actual binder boundary, collector refusal and converter refusal separately for psql/lb, using already accepted CR fixtures. | Exact original problem, empty binding, independently observed owned-stage cleanup where stage creation actually occurred. Existing CR cases are reused unless a distinct wrapper propagation remains uncovered; no promised gain from repeats. |
| CN05.3 / A / `ref_prepare.go:282–291,348–350` | Mapped-dir mkdir, file-parent mkdir and recursive mkdir failures after actual MkdirTemp. Need a recipe proving which exact operation fails while logical sources remain coherent. | Early mapped-dir creation precedes ReadFile: a later read hook cannot inject that earlier failure. File-as-parent may fail at Stat or at another helper instead. Exclude these from unconditional implementation until an existing deterministic boundary is demonstrated; no chmod assumptions, races or new filesystem hook. Existing helper mkdir/write-collision cases remain controls only. |
| CN05.4 / A / `ref_prepare.go:588–600,670–671` | Late missing split values / empty cleaned path after normalization. Audit normalization and Clean guarantees against actual caller first. | Missing public values may be rejected earlier; impossible post-Clean emptiness is a deletion candidate, not a required failure test. Never bypass public validation and claim command evidence. No removal is implicit. |

### CN06 — cache wrapping and exact stage ordering

Requirement: [cache explain](../user-guides/sqlrs-cache-explain.md).

| ID / status / source | Concrete variants | Assertions / forbidden effects |
| --- | --- | --- |
| CN06.1 / R / `cache.go:20–35,62–65,95–98` | Empty cache arguments; unknown action; Unicode-dash option; `cache explain --help`; `cache explain prepare --help`; `cache explain prepare:psql --help`. | Specific usage/error category and no binding/engine request. Existing top-level help, explain-alone and wrong-family cases remain controls; add only missing levels/arguments. |
| CN06.2 / R / `cache.go:59–75,102–104` | Alias stage: explicit `--watch`, `--no-watch`, `--provenance-path`; raw psql/lb stage: provenance flag; raw `--no-watch` only if existing raw watch control does not establish the same public guarantee. | Exact forbidden-option diagnostic before alias loading/binding/submission; no files or engine calls. Supply a valid alias operand to avoid an earlier missing-ref refusal. Keep raw watch and invalid-kind controls; do not count them again. |
| CN06.3 / R / `cache.go:132–134` | Successful actual stage binding and trace, then existing explainPrepareCacheFn refuses with a sentinel; intact successful explain control. At least one fixture truly owns a temporary stage (valid blob context), not only a fake cleanup callback. | Prove trace input was read and stage exists before explain is invoked; explain exactly once, original refusal, owned stage absent afterwards, unrelated data unchanged. No new explain/trace hook; do not claim remote-server execution from this boundary test. |
| CN06.4 / A / `cache.go:128–130` | Failure specifically in trace after successful binding. Recipe must use an existing coherent FileSystem/ref context and, if necessary, the existing binder boundary wrapping the **real** binder to record successful completion before enabling a deterministic later read fault. | Require independent stage/binding success evidence, identify the trace-specific file/read, observe original refusal, zero explain calls and owned cleanup. A guessed “second read” or earlier collector refusal is insufficient. If recipe cannot meet these checks without a new hook/race, retain U; it is not an unconditional executable case or promised gain. |
| CN06.5 / R, control / `cache.go:139–141` | Intact cache response in human and JSON formats with corresponding existing successful raw/alias controls. | Correct displayed/decoded result and cleanup ownership; these controls support refusal rows but are not new-hit claims. Writer-error behavior is tested only where the existing renderer returns that error, never silently generalized to all human output. |

### Stage proof, safety and iteration boundary

There are 24 groups above, including analysis-only and control groups, not 24
new executable tests or qualified requirements. Before implementation, map each
R variant to an exact existing control and uncovered block; omit duplicate
additions, retaining their regression execution. After each file, re-evaluate
the measured ranking. A rows may only produce analysis/evidence or a separately
approved design; they are not permission for broader fault-injection seams.

For stage-sensitive tests record named milestones (binding completed, stage
observed, trace-specific input read, explain entered) independently of the final
error message. Assert no later forbidden action, not only a non-nil error.
Do not rely on read-call ordinal, sleeping, timing races, permission assumptions
or inconsistent filesystem descriptions. A mock provider/manager qualifies its
wiring only. All environment changes are test-scoped; no parallel shared-hook
tests, real secrets, destructive commands or global stderr replacement.

Do not delete/change old tests, alter helper signatures, authentication behavior
or error-handling contracts as part of implementing this list. New evidence may
require separate approval. Finish with all four full app/CLI W/L runs and fresh
block/line reports on frozen source/tests; keep skips/failures explicit, no
cross-OS union. The measured 47 Linux statements remain the minimum shortfall,
not an estimate of attainable new coverage. If still below 95%, ask for another
iteration. Engine acceptance and #89 closure remain independent and open.

### Repeat review of the corrected CN proposal

All five findings are addressed: named duplicates are controls, auth stages and
partial success are separate, late filesystem failures are analysis-gated,
trace ordering needs independent milestones, and concrete variants/observations
replace broad group headings. A second pass found and corrected another risk:
human auth output does not currently propagate writer failures; only JSON is
proposed for that assertion. No new blocking inconsistency was found in the
revised documentation. The feasibility of A rows and reaching 95% remain open,
not acceptance evidence. The user approved the revised matrix on 2026-10-27
("принято"). This authorizes this iteration, not further iterations or new seams.

CN01 implementation checkpoint: the existing full-profile block inventory and
P/U classification were revisited before auth work. Closed-input candidates have
the proofs recorded above, but none is removed and no helper signature/old test
is changed. OS-only branches remain OS-only. Repeated reads, serialization
guards and unproved late filesystem refusals remain U/A, not new executable
requirements. Existing controls named in the revised matrix were compared;
no contradictory expectations requiring an old-test change were found.

### CN implementation checkpoint: CN05.1 contradiction remains open

New auth/provider, run-context and cache-ordering tests have been implemented
using existing dependency boundaries. A later first execution exposed a missed
contradiction despite the initial comparison above: CN05.1 assumes successful
public blob binding with an empty search-path item. The live normalizer rejects
it before staging, as required by existing `TestNormalizeLiquibaseArgsSearchPathBadItem`
and inputset tests. The earlier CR empty-item checks exercise rewriting helpers,
not that public normalization contract. Therefore the new CN05.1 test currently
fails; no production behavior, existing test, assertion or skip was changed to
hide the conflict. The user was asked asynchronously to choose the correction.
Recommended correction: nonempty local/remote search items for successful binding,
with a separate empty-item refusal before staging; retain existing helper tests.
Until answered this is a proposal, not an approved amendment.

The other new observations passed their focused Windows execution and the
independent Linux selector in
`coverage/issue89-cn-linux-independent-20261027.result.json` (under cli-go),
without skips. That Linux selector deliberately does not include the open CN05
case; it is not full-matrix/full-package acceptance. Trace-specific refusal now
has a concrete existing-boundary recipe: wrap the real psql binder, observe its
successful staged file, then arm the named source's read refusal through the
same ref FileSystem. Source-sync is inactive in this boundary fixture, so that
later read is the trace read, not an intermediate upload. Assert no explain,
original refusal, actual stage absence and unchanged source. No read ordinal,
sleep, new hook or invented cleanup callback is used.

The first default-provider fixture lacked required display_name and used a
nested error envelope instead of the existing top-level code/message response;
the fixture was corrected. The passing refusal now verifies the structured
status/code, not merely a substring of an unparsed response. This is a correction
to new fixture data, not a change to the accepted API or existing tests. Full
remeasurement waits for resolution of CN05.1; no coverage gain is claimed yet.

### CN05.1 direction agreed: reference characterization before a contract change

The user chose to discuss changing public search-path processing and then
agreed to characterize native behavior first. The resulting
reference evidence (historical reference: `liquibase-search-path-reference-evidence-2026-10-27.json`)
contains 26 API cases and 44 offline CLI validations for 5.0.3/5.0.4, including
classpath-only and defaults-precedence controls. The detailed
public proposal (historical reference: `../user-guides/sqlrs-liquibase-search-path-design.md`) now
distinguishes absent/exactly-empty input, space-only input, retained internal
empty items, discarded empty trailing parts and an explicit zero-root list.
Exactly-empty CLI input is not blindly mapped to `.`: it retains a lower-priority
defaults-file setting, unlike space-only input. These are reference observations,
not sqlrs passing evidence. The detailed public contract, subsequent component
amendment and old-test changes still need their respective approvals. CN05.1
and complete CN qualification remain unfinished; no product/test change has
been made in response to this direction alone.

Update: the public contract was explicitly approved on 2026-10-27. The
component/API amendment (historical reference: `liquibase-search-path-component-amendment.md`) is now
proposed. Product and old-test changes remain pending their next gates.

Subsequent update: the revised component/API/admission-JSON design was approved
on 2026-10-27. The separate SP01–SP24/OT test amendment (historical reference: `liquibase-search-path-tests.md`)
is proposed. It corrects CN05.1's success-fixture assumption about classpath
resources while retaining an explicit rejection control; this correction and
the named old-test changes still need test approval before edits.

2026-10-28 update: SP01–SP24 and bounded OT amendments are approved. OT09 is
applied to CN05.1: four spelling combinations now use local/cwd roots, while
classpath and HTTP are separate rejection tests. These tests currently expose
the old empty-item behavior; they are not passing qualification or a coverage
increase. Earlier pending-status paragraphs above describe historical stages.
