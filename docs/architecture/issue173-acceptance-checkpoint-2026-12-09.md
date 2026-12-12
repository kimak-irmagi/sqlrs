# Issue #173 acceptance checkpoint, December 9; updated December 12

Status: implementation and independent qualification complete. The user approved
[the closure boundary](issue173-closure-boundary-2026-12-12.md) on December 12:
#173 may close after PR review, CI and merge; native continuation remains a
mandatory #170/#171 obligation. The issue/PR records remain authoritative for the publication lifecycle.
The [test plan](liquibase-search-path-tests.md) defines the requirements; the
[results](issue173-completion-baseline-results-2026-12-08.md) retain exact commands,
counts, hashes, failures and limitations.

The [portable qualification record](issue173-qualification-2026-12-12.json)
retains exact separate results, package totals and source hashes for PR review.

## Evidence scope

- **C**: final complete CLI commands after the Git-format and physical-boundary
  fixes: `issue173-cli-windows-physical-boundary-v2-20261212` passed 3434 events /
  21 skips, no failures, 12486/12921 statements (96.6333875087%). Separate Linux
  `issue173-cli-linux-physical-boundary-v2-20261212` passed 3487 events / 38 skips,
  no failures, 12587/13094 (96.1279975561%). All 23 packages meet 95% independently
  on each OS. Both 592-file input sets stayed unchanged during execution; skip
  inventories exactly match the preceding qualification and ROP. The Windows
  short TEMP is independently verified outside Git. The later Windows read-denial test-helper
  refinement is recorded separately with its applicability audit; CLI product
  bytes are unchanged. Published-commit CI remains required.
- **E**: complete engine qualification after the approved residual tests:
  `issue173-full-engine-windows-residual-final-v1-20261211` passed 11998 events /
  57 skips, no failures, with unchanged inputs: 17355/18175 statements
  (95.4883081155%); all 31 packages meet 95%, including `prepare`, 6397/6728
  (95.0802615933%). The separate Linux command
  `issue173-full-engine-linux-residual-final-v1-20261211` passed 11823 events /
  53 skips, no failures, with all 903 inputs unchanged: 17512/18326 statements
  (95.5582232893%); all 31 packages meet 95%, including `prepare`, 6386/6714
  (95.1146857313%). Both skip inventories match the retained ROP baseline exactly.
  Earlier profiles remain separate; no selected or native profile is added.
- **N**: final Windows/Linux EngineNative / NativeComparison / Baseline each
  passed 5 / 111 / 1 events, no skips/failures, unchanged sources and image pins.
  D01 source isolation and SP14 actual historical-cache checks passed separately
  on both platforms. All twelve full public-project variants passed; eleven
  were rerun after the residual tests and Windows main empty override retains
  its post-UC result with the exact relevance audit. Each command has a complete
  terminal/leaf inventory. No receipt grants interrupted-work restart authority.
- **U**: later focused ordinary tests, including connected full identities,
  recursive capture, source namespaces/coordinates, projection protocols and
  explicit defaults. Exact Windows/Linux results are in the results document.
  Their profiles are diagnostic and are not added to E.

Test names below identify representative entry points, not a claim that one
selector exhausts every assertion in its SP row. Final F15 evidence must retain
the full leaf inventory and all outstanding dependencies.


Only three test-setup/formatting files differ after the original E/N commands:
the store startup fixture, shared Windows exclusive-handle fixture and an EOF
blank line in the queue helper. Engine product bytes are unchanged; exact deltas
and selected-native applicability are listed in the portable record. The current
commit must pass full CI.

## Requirement index

| Row | Implemented controls / test entry points | Qualification still required |
| --- | --- | --- |
| SP01 | C `TestLiquibaseSearchPathConformance`; E `TestLiquibaseSearchPathEngineConformance`; non-ASCII root controls | Complete engine qualification passed. |
| SP02 | C `TestLiquibaseSearchPathSelectionPrecedence`, `TestLiquibaseSearchPathPropertyAliases`; E defaults selection; U public relative defaults | Complete engine qualification passed. |
| SP03 | C properties source-decoding and invalid-input matrices; E `TestFileBearingProperties`; N V01–V18 | Complete engine qualification passed; native source-specific behavior remains separately classified. |
| SP04 | C duplicate-option/missing-operand and public command-shape matrices; E `TestLiquibaseSearchPathEngineRejectsDuplicates` | Complete engine qualification passed. |
| SP05 | C resource eligibility and `TestIssue173ProjectEntriesDoNotAuthorizeOutsideResource`; E `TestLiquibaseSearchPathMainLookup`; N relative/eligible-absolute/outside controls | Complete engine qualification passed. |
| SP06 | C duplicate policy and overlapping roots; E captured selection; N duplicate/root-order vectors | Complete engine qualification passed. |
| SP07 | C nested/structured closure and relative-default matrices; E admission source closure; U recursive includeAll; N public fixture observations | Complete engine qualification and the full public-project matrix passed. |
| SP08 | C `TestLiquibaseSearchPathCommandConsumers`, `TestLiquibaseSearchPathDiffSides`, `TestLiquibaseSearchPathAliasCheckAndCreate` | Preserve unchanged CLI qualification in final evidence. |
| SP09 | C selected revision, exact blob stage, changed-input refusal and empty view | Preserve unchanged CLI qualification in final evidence. |
| SP10 | C `TestLiquibaseSearchPathTransportRetry`, command consumers and existing HTTP/API controls | The public client/HTTP contract is qualified. A live external source_manifest gateway is outside #173 under the approved delivery map; no deployed-gateway success is claimed. |
| SP11 | E admission source closure and rollback; U captured closure/root-choice refusal and restored-manifest read refusal | Complete engine qualification passed; no live-source rediscovery credit. |
| SP12 | U recursive exact capture/CAS restore and lexical-coordinate models; N D01 real UID/read-only binds/private parent | Complete engine qualification passed; preserve separate native evidence. |
| SP13 | E bound identity; U `TestIssue173FullIdentityRelocationAndCache` and semantic invalidations | Complete engine qualification passed after the canonical step-command fix. |
| SP14 | U equivalent/changed immutable executions; N `TestIssue173LegacyBroadSearchCache` on actual pinned base producer and same physical store | Complete engine qualification passed; no metadata backfill or copied-store authority. |
| SP15 | E admission snapshot/reply-loss and queue admission transaction matrices | Complete engine qualification passed. |
| SP16 | E managedstore startup revision, binding corruption and read-failure matrices | Complete engine qualification passed; completed old history remains readable without granting replay. |
| SP17 | E saved roots and recovery consistency; U CAS-only binding after original source disappearance | Saved-binding acceptance passed. Under the approved December 12 boundary, native K2/D04 continuation remains mandatory in #170, with #171 authority; it is outside #173 closure and is not reported passed. |
| SP18 | E projection faults/protected settings; U/O owner marker/IO/cleanup/cancellation/capability matrices | Complete engine qualification passed; keep returned locators and exact cleanup assertions. |
| SP19 | U private sibling/logical-namespace escape refusals, outside absolute reference; N outside-root controls | Complete engine qualification passed; source coordinates are not extra lookup roots. |
| SP20 | E connected cold/cache/prefix/plan-only/cache-explain workflows; N ordinary reusable-session chains | Normal native reuse passed. Under the approved December 12 boundary, K3/D05 and K4/D06 remain mandatory in #170 with #171 authority, outside #173 closure; ordinary reuse is not recovery success. |
| SP21 | C unchanged URI/empty-path/version/workspace/conversion/security controls; E unchanged engine refusals | Complete engine qualification passed; helper URI preservation is not public admission. |
| SP22 | `TestLiquibaseSearchPathPublicNative`: full JHipster and MobilityData main/user inputs, both selection variants, both OSes | All twelve variants passed: full 8/12/102-step workloads, both OSes and both root variants. Eleven fresh runs plus the retained Windows main empty-override receipt with its relevance audit; exact leaves and durations are in the final registry. |
| SP23 | C `TestIssue89CNLiquibaseBlobArtifacts`: four real spelling combinations, selected CSV dependency, unrelated-file exclusion; external-resource rejection | Preserve unchanged CLI qualification and independent auth/run/cache controls. |
| SP24 | Separate C/E/N/U receipts and source inventories; all CLI packages pass 95%; post-supplement Windows/Linux engine modules and every package meet 95% | Both complete engine campaigns passed; their skip inventories are unchanged. U is not added to E. Normal/reference native and public qualification passed. The approved closure disposition retains native recovery in #170/#171. No new numeric performance gate is asserted. |

## Approved closure and remaining publication work

UC01–UC19 and E01–E03/C01–C03 are complete; every package meets 95% on both OSes.
F13 and documentation checks passed. The December 12 decision resolves the
cross-delivery closure obligation: retain K2–K4/D04–D06 in #170/#171; do not
claim native recovery success. SP10 is qualified at its public client/HTTP
level; private code and live gateway deployment are outside this delivery.

Prepare the full branch for review and required CI on the actual published
commit, then merge and close #173 under the approved boundary. Do not equate
local receipts with an already merged PR. Return to #174 after this delivery.
The proposed P1/P2/P3 extraction remains unperformed, not an accepted split.
