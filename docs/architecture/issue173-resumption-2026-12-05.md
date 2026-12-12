# Issue #173: resumption and return to #174

Status: work switched to #173 at the user's request on December 5. This is a
working checkpoint, not a new design, test approval or completion claim.

## Existing authority

The [public contract](../user-guides/sqlrs-liquibase-search-path-design.md),
[component amendment](liquibase-search-path-component-amendment.md) and
[SP01–SP24 test plan](liquibase-search-path-tests.md) already have recorded
approvals. Reuse those decisions and their bounded old-test amendments.
Their dated implementation observations describe the accumulated original
worktree, not the current extracted branch. The approved
[delivery map](liquibase-delivery-split.md) assigns #173 separately from recovery,
cache lifecycle, SQLite infrastructure and broad coverage.

## Isolated inputs and initial observation

Worktree: `taidon-issue173`, branch `codex/issue173-search-path`, base
`45e281ee987b5e591583b66cb64ec52b3d81dfc0`, the committed #89 main-flow
delivery also underlying #174. The older `main` worktree contains accumulated
uncommitted work; it is a source of auditable candidates, not an integration
base. Neither that worktree nor the #174 worktree was changed by this switch.

Imported existing approved documents/reference evidence, five CLI inputset test
files and their conformance fixture byte-for-byte. Product code and old tests
remain unchanged. Source paths and SHA-256 are retained in
`coverage/issue173-approved-baseline-import-20261205.json` and
`coverage/issue173-supporting-design-import-20261205.json`.

The first Windows command, Go 1.25.5 with standard caches:

```text
go test ./internal/inputset/liquibase -run ^TestLiquibaseSearchPath -count=1 -timeout=10m -json -coverprofile=<owned output>
```

Result: exit 1, 93 passing and 145 failing test events, zero skips; parent
events are included. Inputset Go hashes match before and after. Raw output,
command/source manifest, stderr, focused profile and failures are retained under
`coverage/issue173-inputset-baseline-20261205.*`. This is a reproducible failing
test baseline, not full CLI coverage or native qualification.

## Work order within the approved scope

1. Implement the shared CLI semantic selection: exact empty/space/trailing-part
   rules, duplicate flags, defaults precedence/byte decoding, resource eligibility,
   duplicate resources and fail-closed closure collection. Use the existing
   approved tests and bounded OT changes; do not redefine shared path semantics
   or copy unrelated accumulated changes wholesale.
2. Bring in the remaining approved consumer/alias/ref/blob/transport tests and
   independently implement their orchestration. Audit saved engine binding,
   admission/reopen and projection against the same approved contract. Reuse
   only verified prerequisites already in #89; classify actual remaining shared
   dependencies according to the delivery map.
3. Qualify the full approved matrix, independent pinned 5.0.3/5.0.4 native
   reference controls, Windows/Linux regressions and detailed coverage. Missing
   prerequisites or early refusals cannot be counted as successful migrations.
   Any additional architectural decision or unapproved old-test contradiction
   follows AGENTS.md; existing approvals do not need to be requested again.

## Implementation checkpoint, 5 December

The initial observation above is historical. The extracted branch now contains
the shared CLI invocation binding, defaults/duplicate/lookup rules and consumer
projection. The four approved inputset fixture changes are applied. Spinner T01
reuses the exact previously approved #174 test file.

Evidence is retained separately; profiles from different runs are not combined:

- Inputset after the four changes: 293 passing events, zero failures/skips,
  654/705 statements (92.77%). Later validation/model changes mean this is a
  checkpoint, not current full-package acceptance.
- Pure engine selection: 150 passing events before importing the admission
  test. Pure codec: 40 passing events, 93/97 statements (95.88%).
- First full Windows CLI diagnostic: 3070 pass / 21 skip / 13 failed events,
  exit 1. Its one-command profile covers 12187/12772 unique statements (95.42%),
  with repeated coverpkg blocks canonicalized by source position. This failing
  command does not establish passing acceptance or current-source coverage.
- Broader alias/discovery/inputset regression: 489 pass / 5 skip / 10 failed
  events. A01–A09/setup and the separate H01–H02 helper proposals remain pending;
  those old tests have not been changed.
- Latest CLI consumers plus alias fallback controls: 64 passing events, zero
  failures/skips, unchanged Go hashes (`current-binding-v7`).

The normal engine path now uses the new binding together with revisioned
admission, saved-input restoration, versioned effective identity and read-only
startup checking. Existing owned-copy/journal protocols, inventory cache and
preparecost observations remain intact. `go build ./...` passes. Existing
managedstore regressions pass: 125 events, zero failures/skips, unchanged Go
inputs (`current-admission-v1`). The new startup matrix is not yet ported.
Prepare tests remain blocked at compilation by the imported old
`InstallLiquibaseSchema` setup; its equivalent replacement awaits approval.

Remaining work includes real admission/projection/identity tests, admitted-only
blob/source projection, pinned native controls and complete Windows/Linux
coverage qualification. Neither #173 nor #174 is accepted.

## Progress, 6 December

A01–A09, H01–H02 and both constructor substitutions are now explicitly approved
and applied within scope; see the [decision record](../adr/2026-12-06-issue173-approved-regression-alignment.md).
The December 5 statements about pending approval are historical checkpoints.

The complete Windows CLI v3 command passed: 3080 pass / 21 skip, 534
Go/module/API/source inputs verified before/after, 12287/12870 unique statements
(95.47%). A separate Linux v1 frozen copy included all 558 Git-listed source/
fixture and workspace-support files: 3106 pass / 38 skip, 12375/13079 statements
(94.62%), host and staged hashes unchanged. These profiles are separate; affected
package coverage and the Linux overall result remain below acceptance.

Queue admission now shares revision validation with restore/startup. Full
Windows engine regressions: prepare 1143 pass / 24 skip / 16 failed events;
queue 57 pass / 284 failed events; managedstore 125 pass. The failed profiles
are diagnostic. Existing OT07/OT15 changes were then applied and their six
focused events passed. The [E01–E15 plan](issue173-engine-fixture-alignment-2026-12-06.md)
is pending, not applied. The remaining admission fixture fails before its named
snapshot assertions; the queue's old shared snapshot blocks later journal tests.
New identity/saved-root/captured-selection/projection/admission-reply/rollback
controls did reach their checks successfully.

Approved SP09/SP11/SP12 work continues independently. New real filesystem/Git
tests reproduced wholesale blob copying, Unicode-root loss and a live cwd for
an empty selected closure. Blob staging now consumes the shared binding, copies
only captured files/required directories and checks content identity before
writing (raw SHA-256 or Git blob ID as selected by the source). Empty input sets
receive an owned disposable cwd. Changed/missing dependencies fail with cleanup;
the 68-event consumer/asset/staging command passes. New SP23/SP04 checks also
require explicit filesystem context while preserving syntax-error precedence.
The subsequent full Windows v4 command passed: 3091 pass / 21 skip,
12316/12912 statements (95.38%). The separate Linux v2 command passed:
3117 pass / 38 skip, 12406/13121 statements (94.55%). Both froze all 560
Git-listed CLI/runtime source, fixture and workspace/module/API support files;
before/after inventories and hashes matched, including the Linux staged copy.
The platform profiles remain separate. Linux overall and affected package
coverage still need work; these passing commands do not establish acceptance.

E01–E15 were subsequently approved on December 6; see the
[decision record](../adr/2026-12-06-issue173-engine-fixture-alignment.md).
E01–E11 are applied. The complete prepare regression command passed with
1167 pass / 24 skip; queue and managedstore qualification is still running.
E12–E15 adaptation continues within the same approved inventory. The earlier
paragraph about pending E approval is a historical checkpoint.

The full-tree staging and raw-artifact helpers are now outside the normal blob
path. Their remaining helper-only tests/code require a measured requirements/
dead-code audit, rather than silent removal. Native comparisons, source-only
engine projection, remaining SP fixtures and coverage qualification stay open.

## Latest boundary checkpoint, 6 December

E01–E11's complete three-package campaign passed: prepare 1167 pass / 24 skip,
queue 398 pass, managedstore 125 pass. E12 settings passed; the subsequent full
prepare command passed 1170 events / 24 skip. E14's ten transaction cuts and
both reopens now pass using the actual component purpose reader. E13 retains
one failing setup control: deleting an admitted LB job with its source lease
is correctly refused by current ownership guards. Its revision/corruption/read
fault cases passed; no guard or ready assertion was weakened.

Pinned 5.0.3/5.0.4 native reference/projected comparisons passed all 111 events,
without skips, with unchanged source/JDBC/image inputs. Normal D01/D02 and the
independent existing normal-path control initially failed at PostgreSQL access
verification. The host supplies `PGDATA`, while `managedConnectionConfig`
explicitly refuses any PG* environment. The runner now removes PG* only from
the test child; the original failed evidence remains intact. The clean-environment
rerun reaches real D01/D02 migration, journal/checksum, warm cache and normal
deletion checks. It fails the old historical-container absence assertion for
the working DB that #89 transfers to the published instance (2 pass / 3 failed
events with parent, zero skips). The [E16 observer amendment](issue173-native-handoff-observer-alignment-2026-12-06.md)
requires exact saved handoff authority before allowing that published DB and
retains all executor absence/deletion checks. It awaits approval; the failed
profile is diagnostic. K2/K3/K4 continuation remains #170 work.

Additional approved SP02/SP03/SP15/SP17 tests exposed and fixed defaults-only
main-resource binding. Eight positive variants and four captured-authority
mutations pass (14 events including parents), preserving original declarations
and checking captured properties before image resolution after source removal.
The earlier native comparison source set predates this subsequent code change;
its passing profile is not current final-source qualification.

SP12's real admission/CAS test reproduces eight captured files instead of five,
including unrelated SQL/XML/CSV. The [exact source-capture proposal](issue173-engine-source-capture-proposal-2026-12-06.md)
requests approval for `Store.PublishView`, expected-digest selected files and a
private engine collector. Existing SP11/SP12/SP18 requirements remain approved;
the new internal owner operation is not covered by fixture-only E01–E15.
No implementation of that proposed boundary has begun. Latest complete prepare
regression: 1184 pass / 24 skip / one failed event, exactly this SP12 test.
The same completed `windows-v5-20261206` campaign has queue 409 pass and
managedstore 185 pass / 2 failed events, solely the retained `unfinished_psql`
setup and its parent. All Go inputs were unchanged. Detailed per-file/block
profiles are retained separately; failed command profiles are diagnostic.
Pure effectiveconfig/searchbinding regressions also pass (31 / 40 events).

E13 was subsequently completed using its approved independent psql-history
setup: the psql-only seed never admits an LB job or source lease; explicit
ownership counts and both physical reopens remain checked. The LB matrices keep
their real guard/lease. Complete managedstore: 187 pass, zero failures/skips,
181/189 statements (95.77%). A later focused control also passes with genuinely
old terminal LB history lacking the search revision. Prior failed profiles
remain historical diagnostics, not passing totals.

The [delivery split](issue173-delivery-split-proposal-2026-12-06.md) is a proposal
under AGENTS.md §4, not an extracted or approved stack. No completion, roadmap
acceptance or merge-ready PR is claimed.

## Return to #174 (preserved checkpoint)

#174 remains preserved in `taidon-issue174`, branch `codex/issue174-coverage`.
Its checkpoint is `docs/architecture/issue174-qualification-results-2026-12-04.RU.md`
in that worktree, with verified evidence archive SHA-256
`a21497b1346077e4c7354f0f00e1d192288ac9aed354f2cc8ec3be08f39d76f6`.
It is not marked complete. After qualifying #173, integrate its actual changes
with #174, rerun the dependent CLI requirements and measure affected coverage.
The prior Linux app result 4785/5042 (94.9028%) is not a prediction of the new
source set. RF01/RF02 prerequisites remain separate unfinished work.


## Subsequent approval: exact capture and E16

On 2026-12-06 the user accepted both the exact-source-capture boundary and E16
("оба предложения приняты"). The pending-approval statements above describe
the preceding checkpoint. Both decisions are now recorded in the corresponding
2026-12-06 ADRs. E16 is being applied and requalified against actual Docker;
PublishView and the private source collector are authorized. This approval does
not include the separate delivery-split proposal or #170 continuation.


Implemented and verified on 2026-12-07: see the [source-capture/E16 results](issue173-source-capture-results-2026-12-07.md). Functional evidence is passing; coverage and #170 continuation gates remain open.


## Completion baseline and public default discrepancy, December 8

The [complete ordinary baseline and SP22 finding](issue173-completion-baseline-results-2026-12-08.md)
records successful full engine Windows/Linux commands, about 80% module coverage,
and a newly reproduced public JHipster admission failure after successful
independent native assertions. The [native-default correction](issue173-relative-default-alignment-2026-12-08.md)
and [finite coverage programme](issue173-completion-program-2026-12-07.md) were
approved on December 8, including the bounded dependency reuse. Implementation
and current checkpoints are recorded in the results document; #174 historical
authority is not used as a substitute for this explicit consent. Earlier bounded native successes remain historical command
evidence, not proof of complete SP22 conformance. #173 remains incomplete.
