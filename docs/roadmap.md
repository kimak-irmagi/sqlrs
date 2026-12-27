# Taidon Roadmap

This roadmap prioritises scenarios, use cases, and components to maximise early
product value while keeping a clear path to team (on-prem) and cloud/education offerings.

---

## Goals and Non-Goals

### Goals

- Deliver a fast, reproducible database instance for developers (local-first)
- Provide a single invariant core (Engine + API) across all deployment profiles
- Enable CI/CD integration for team adoption
- Preserve a clean upgrade path to public cloud sharing and education workflows

### Non-Goals (initially)

- Full multi-tenant billing and payments
- Support for many database engines at once
- Full browser-based IDE hosting (VS Code-in-browser)

---

## Roadmap Overview

```mermaid
gantt
    title Taidon Roadmap (High Level)
    dateFormat  YYYY-MM-DD
    axisFormat  %b %Y

    section Foundation
    Core API + Engine skeleton                 :done, a1, 2026-01-01, 30d
    Local runtime + instance lifecycle         :done, a2, after a1, 45d
    Filesystem snapshot backend (overlayfs)    :done, a2fs, after a2, 20d
    Filesystem snapshot backend (Btrfs)        :done, a2b, after a2fs, 30d
    Filesystem snapshot backend (ZFS)          :a2z, after a2b, 30d
    Liquibase adapter (apply migrations)       :done, a3, after a2b, 30d

    section Product MVP (Local)
    CLI UX + deterministic runs                :done, b2, after a2, 45d
    State cache v1 (reuse states)              :done, b3, after a3, 45d
    State cache guardrails (size + eviction)   :done, b3g, after b3, 30d
    Git-aware CLI (ref/diff/provenance)        :done, b4, after b3, 30d

    section Team (On-Prem)
    Shared control plane + policy baseline     :c1, after b2, 45d
    Team connectivity and workflow adoption    :c0, after c1, 45d
    Team deployment gateway baseline           :c6, after c1, 30d
    Artifact handling + audit baseline         :c2, after c1, 45d
    CI/CD integration templates                :active, c3, after c1, 30d
    Users/orgs client contract slice           :done, c4a, after c1, 20d
    Remote bootstrap + OIDC CLI auth slice     :done, c4b, after c4a, 20d
    Remote source input sync client/API slice  :done, c4c, after c4b, 15d
    Auth + tenant access baseline              :c4, after c1, 45d
    Shared capacity scaling                    :c5, after c2, 30d

    section Cloud (Sharing)
    Sharing artefacts (immutable runs)         :d1, after c2, 45d
    Public read-only pages                     :d2, after d1, 30d
    Anti-abuse limits (rate/quota)             :d3, after d1, 30d

    section Research / Optional
    Git-backed workspace integration           :o1, after d2, 45d
    PR automation and warmup workflows         :o2, after o1, 45d

    section Education
    Course/Assignment/Submission model         :e1, after d2, 45d
    Autograding runner                         :e2, after e1, 45d
```

> Dates are placeholders to visualise ordering. The roadmap is milestone-driven.

---

## #171 part B — cache handoff (2026-12-26)

Implemented and checked locally. When another job publishes the required
state, the engine pins it before cleaning up its previous working database.
A final handoff ends the chain. For remaining steps the engine records one
successor session. RF01 history survives transfer and release without
acquiring a new pin.

After cleanup the worker rechecks absence without repeating removal.
An accepted cancellation can retire a planned successor once the transfer
and absence of both containers and the clone directory are verified.
Startup upgrades [four SQLite triggers](architecture/issue171-b-handoff-review-2026-12-25.md).

All 31 packages passed on Windows and Linux. Engine coverage reached 95.63%
and 95.70% respectively. Each measured package met 95%.
See the [checks and results](architecture/issue171-b-coverage-2026-12-25.md).
[Seven filesystem checks](architecture/issue171-b-macos-prepare-2026-12-26.md) now run on macOS as well.

Keep #171 open for continuation from recorded outcomes in part C.
Unknown outcomes and RF02 remain in #170.

---

## #171 part A — state protection (2026-12-23)

Implemented and checked locally. State admission, publication, eviction and
explicit removal share a lock. Interrupted deletion leaves the snapshot
unavailable until cleanup succeeds. An active prepare keeps its published
output. Ordinary instance references still allow authorized recursive force deletion.

All 31 engine packages passed on Windows and Linux. Every measured package
met the 95% threshold. See the [coverage results](architecture/issue171-a-coverage-2026-12-22.md)
and [delivery boundary](architecture/issue171-a-boundary-2026-12-22.md).

---

## #173 search-path delivery (updated 2026-12-12)

Search-path selection, exact dependency capture, resource names, persisted
bindings and semantic cache identities are implemented. The approved coverage
programme and supplement passed separate Windows/Linux engine runs: 95.4883%
and 95.5582%, every one of 31 packages at least 95%. Fresh complete CLI
receipts after the boundary review meet 95% in every package on both OSes. No new skips were introduced.
Normal/reference native checks and all twelve full public-project variants passed.

Final review corrected missing-candidate checks across physical path aliases.
Workspace and selected-root boundaries do not depend on project-controlled
synthetic child names.

On December 12 the user approved closing #173 after PR review, required CI and
merge. K2–K4/D04–D06 remain mandatory unpassed recovery cases in #170 with #171
lifecycle authority; they no longer block this search-path delivery. A live
external source_manifest gateway is outside the public delivery scope. No new
comparative performance budget or successful recovery is claimed. Implementation
and local qualification are complete. [PR #176](https://github.com/kimak-irmagi/sqlrs/pull/176) merged into main
as `1cee541`; [CI passed all 18 jobs](https://github.com/kimak-irmagi/sqlrs/actions/runs/48944318641),
including the aggregate coverage gates: engine 95.1%, CLI 96.0%. #173 closed
on December 12, 2026.
See the [acceptance index](architecture/issue173-acceptance-checkpoint-2026-12-09.md)
and [approved boundary](architecture/issue173-closure-boundary-2026-12-12.md).

## #174 continuation after #173 (2026-12-12)

The original tree is preserved as commit `db6c233`; integration uses main after
PR #176. Most of the earlier programme already shipped in #173. The remainder
includes the SQLite driver panic boundary, additional tests and approved dead-code
removals. Separate complete Windows package checks passed for sqliteconn
(205 events, 97.30%) and the SQLite store (263 events, 95.81%), without failures
or skips. The complete Linux sqliteconn package also passed 205 events with
`-race`, without failures, skips or detected races. These are package results,
not full-engine acceptance.
[RA01–RA05](architecture/issue174-main-test-alignment-2026-12-12.md)
were approved and applied: focused checks passed 619 events without failures
or skips. Conflicting old expectations and duplicate declarations are resolved;
both settlement configurations remain.
On 2026-12-13 the complete Linux engine command passes 12072 events / 53 skips,
17966/18714 (96.0030%); all packages meet 95%. Complete Windows/Linux CLI
commands also pass, with all packages above 95%. Actual macOS CLI qualification
after [AM01–AM06](architecture/issue174-macos-init-failure-amendment-2026-12-13.md)
passes 3411 events / 42 existing skips: app 4609/4849 (95.0505%), module
12353/12913 (95.6633%). The complete Windows engine retry passes 12247 events /
57 existing skips, 17809/18563 (95.9382%); every package meets 95%. Current code
CI passes all 21 jobs. The required actual PostgreSQL root and five Liquibase
workflows pass without skips; race controls pass all 901 + 2 expected events
without races, skips or failures. Source, SDK and image inputs remain unchanged.
See the [integrated results and evidence](architecture/issue174-integrated-qualification-results-2026-12-13.md).
Final documentation CI and merge remain pending; failed earlier attempts receive no credit.
On 2026-12-13 the user approved the
[completion boundary](architecture/issue174-closure-boundary-2026-12-12.md):
RF01's two historical reads remain mandatory and unpassed in #171; RF02's closed
never-started child remains mandatory and unpassed in #170, dependent on #171.
#174 remains open until its review, full qualification, CI and merge are complete.
[Exact checkpoint](architecture/issue174-main-integration-checkpoint-2026-12-12.json).

## #89 O5–O7 delivery acceptance (2026-11-14)

The [approved overhead reduction](architecture/issue89-measured-overhead-reduction.md)
is implemented: O5 hands the live planning DB to the first working session on
exact Source equality, O6 reuses the service's verified inventory, and O7
returns a closed result through the same exec. O5 preserves DB ID, clone,
generation, path and operation; private capture is retired separately. An
uncertain COMMIT grants neither SQL, a new session nor destructive cleanup.

[PG01–PG10 and CP2](architecture/issue89-planning-db-handoff-tests.md) exercise
actual SQLite transitions, a positive published-state source, intent before
disposal, source protection before file effects and stale-reference refusal.
New O5 files cover 471/476 statements (98.95%); every file is at least 95%.
The #89/#174 aggregate-coverage exception remains unchanged.

[Native qualification](https://github.com/kimak-irmagi/sqlrs/actions/runs/43566256871)
passes on `28cfc25`, including physical DB identity/counts, full/prefix cache,
known failure, uncertain transfer and cleanup. [Combined CT13](https://github.com/kimak-irmagi/sqlrs/actions/runs/43566888408)
completes all eight members / sixteen verified passes. Ordinary current v2 means
are 51.512 s fresh / 9.113 s cached versus actual v1 48.711 / 8.451 and fixed old
v2 57.615 / 10.120: 10.59% / 9.95% faster than old v2, but still 5.75% / 7.84%
slower than v1. Original timers, data/cleanup oracles and the speed criterion are
preserved. This diagnostic result is not full P01b qualification. The user
[accepts the measured overhead and authorizes merge](adr/2026-11-14-issue89-performance-acceptance-and-merge.md),
superseding the #89 no-regression merge gate. #170–#174 remain independent
deliveries. All 15 current-source
CI test/documentation jobs pass; aggregate coverage alone remains red (engine
79.4%, CLI 94.8%) under the unchanged exception.

## #89 installation checkpoint (2026-11-07)

The normal-path Liquibase journal is installed directly from the approved final
catalog, retaining only the exact released-baseline bridge. NI01–NI08 and
IC01–IC05 pass on Windows and Linux UID 1001; complete-package block unions give
managedstore 96.41% and queue 97.22%. The complete Windows engine module and vet
pass. See [installation evidence](architecture/issue89-normal-path-storage-tests.md).

Those percentages describe the installation-only checkpoint, not the subsequently
expanded journal package. Real normal-path planning/session/publication/pruning
operations are connected to the production worker. Real Windows/Linux UID 1000
checks pass the three-step flow, actual checkpoint/cache contents and normal
cleanup; separate known-error/cancellation checks pass. WSL JDBC transfer and
validation are connected. Approved limited fixture updates are applied; complete
local runs and all cross-platform regression jobs pass. The user explicitly
granted #89 an aggregate-coverage exception, moving remediation to #174 without
changing shared CI thresholds. Performance acceptance remains open. See the
[execution checkpoint](architecture/issue89-main-path-execution.md).

The off-laptop performance pilot passes all three public workloads. Full paired
and independent-confirmation collection is complete in Actions on fixed `668d505`;
speed acceptance remains open. Ordinary Go collector helpers pass HC01–HC07 at
174/174 statements (100%), with the unchanged native scenario correctly placed
in `_test.go`. This is not aggregate product coverage or completed #89. See
[helper evidence](architecture/issue89-performance-actions-tests.md).

The completed JHipster and 12-change MobilityData comparison/confirmation
cohorts reproduce slower v2 beyond their noise controls. Speed acceptance is
therefore blocked, not merely awaiting an all-green collection. The 102-change
comparison and confirmation are also collected. The diagnostic design and
DG01–DG12 / OT-DG01–OT-DG03 are approved. DC01–DC03 are approved and pass:
Go helpers cover 98.0% (494/504), Node 100% lines; Linux vet passes.
API acquisition/fixed-source preparation TA01–TA05 also pass after separate
approval (32 Node tests, ordinary helpers 100% lines). Remote TA06/DG11 is the
next unfinished stage. See
[results](architecture/issue89-actions-performance-results-2026-11-08.md).

EU01–EU06 and the explicit uncertain-exec boundary are separately approved.
Observer-only measured decoding passes small regressions/vet (Go 527/537, 98.1%;
34 Node tests, ordinary helper lines 100%). Strict decoding/old assertions remain.
The EU04 extra-field clarification is approved and passes unchanged field-dropping
behaviour (35 Node tests, helper lines 100%). Actual eight-member EU06 remains open;
these helper checks do not establish a product cause or waive the speed blocker.
Actual EU06 run `42618850460` remains incomplete at traced member 3 (`trace_8`);
the original report is retained. The closed failure-context amendment and separate
CX01–CX05 tests are approved; small checks pass (Go 544/554, 98.2%; 37 Node tests,
ordinary helper lines 100%). Native CX05 is still open. No new trace format is accepted.
Actual CX05 `42632130376` proves context transport but remains incomplete at
traced member 3: `trace_8 / pending_entry / other`, last phase `oracle`. Original
report retained; no product cause established. The structural-prefix amendment is
separately approved (recorded 2026-11-10), with PX01–PX05 subsequently approved.
Prefix implementation passes small Go/vet (579/589, 98.3%) and 39 Node tests
(helper lines 100%). Native PX05 is open; syntax/product/performance gate unchanged.
Actual PX05 `42665130138` remains incomplete but verifies `unknown_syscall / other`
in the failed pending-entry path. Report retained. A measured raw-call grammar
with unattributed time and separate UR01–UR07 tests are approved (2026-11-10).
Full small Go/vet pass after the approved UR01 correction: 644/654 statements
(98.47%; new raw helpers 100%). All 41 Node tests pass (helper lines 100%).
Native UR06/UR07 remain open; no product cause claimed.
Subsequent native `42761268874` passes UR06 (0.08 s) and both plain members but
UR07 still rejects an unknown pending record at traced member 3. Original report
retained; fixed rejection-detail amendment is separately approved (2026-11-10),
with separate RD01–RD07 subsequently approved. Detail implementation passes full
small Go/vet (703/714, 98.46%; new helpers 100%) and 43 Node tests (helper lines
100%); native RD07 remains open, old strict rejection and assertions unchanged. All
regression jobs of CI `42761251963` pass, only aggregate coverage red.
Actual RD07 `42772724450` verifies `fallback / empty / none / arity` at traced
member 3. Original incomplete report retained; no exact product cause. A narrow
terminal-only unavailable-entry amendment, UE01–UE07 and two named old-test
amendments are approved and implemented. Small Linux Go/vet pass at 98.48%,
44 Node tests pass (helper lines 100%); native UE07 and product cause remain open.
Native UE07 `42782782114` passes trace decoding but fails summary `clock` at
member 3; original report retained. All CI `42782733993` regressions pass, only
aggregate coverage red. Closed clock context and CW01–CW07 are approved and
implemented: small Linux Go/vet 98.55% (new helpers 100%), 46 Node tests
(helper lines 100%). Native CW07 remains open; no time/product acceptance change.
Native `42789132449` identifies the observer's exact refusal: duration_mismatch,
−9 ns over 73.67 s. Original report retained; all CI `42789081930` regressions
pass except aggregate coverage. Measured-only bounded alignment and separate
MC01–MC08 are approved and implemented: small Linux Go/vet 98.58% (new helpers
100%), 49 Node tests (helper lines 100%). Native MC08 `42802379397` completes all
eight members/16 passes with all oracles/cleanup successful; the original report
and [analysis](architecture/issue89-diagnostic-results-2026-11-10.md) are retained.
Ordinary v2 regression persists. Route-dependent tracing overhead prevents
equating traced totals with acceptance; exact whole-regression cause/fix remain
open. All CI `42802317646` regressions pass, only aggregate coverage red. Strict
helpers/product timing and the speed gate are unchanged.

After discussing the complete evidence, the user selected evidenced duplicate-work
removal, source-level operation costs and a rerun rather than another strace-only
classification first. The [reviewed component proposal](architecture/issue89-cost-attribution-and-trimming.md)
defines O1–O4, default-off recording and before/after/off/on controls. Components
and the separately reviewed
[CT01–CT14 inventory](architecture/issue89-cost-attribution-and-trimming-tests.md)
are explicitly approved. O1–O4 are implemented; Actions `42945061658` passes the
native flush/reuse checks, recorded three-step/cache counts/data/cleanup and the
unchanged full normal prepare. Worker roots/private collection are connected;
new source-catalog/accounting/output helpers pass 69 Node tests with 100% lines
in those helpers. The final helper-phase/emission-cost transport refinement is
approved, as are DT01–DT08 and limited OT-CT05–OT-CT08. Helper/observer recording,
private collection and independent report qualification are implemented; ordinary
tests pass. Native `42964091822` qualifies both helper timers and complete
three-step/cache detail, reuse/data/cleanup and unchanged full normal prepare.
Approved DT-C1 raises its new detail decoder from 50/54 to 54/54 statements
(100%); ordinary tests/vet pass. The four-route comparison driver is connected,
with 100% pure-helper coverage and 82 passing Node tests. Short same-VM CT13
`42967877614` completes all eight before/after/off/on members / 16 qualified
passes. [Source-linked results](architecture/issue89-cost-results-2026-11-11.md)
show about 1 s fresh saving from O1–O4, but +18.00% fresh / +20.83% cached versus
actual v1. Full speed acceptance remains blocked. The first Windows HTTP CI
BUSY refusal is retained; its unchanged job passes on attempt 2 and the local
test passes 20 repetitions. Only aggregate coverage is red, not a claimed
contention fix. No completion or merge readiness is claimed.

The bounded combined native completion/prune observation components are now
approved, as are CPR01–CPR09 and limited OT-CPR01–OT-CPR03. Runtime/coordinator
are connected; focused native-receipt/journal tests and all 83 Node checks pass.
New runtime receipt helpers and the prepare verifier have 100% statement
coverage. Native Actions `42994708398` on `d4d9ccf` passes every CPR/prepare/cache/
known-failure/cleanup control. All source CI `42994686911` regressions pass;
only the excepted aggregate coverage gate is red. CT13 `43000348314` is incomplete
after six members, on the second old-v2 control; its original report is retained.
Unchanged whole retry `43002214752` completes all eight members / 16 passes on
the same candidate. [Retained analysis](architecture/issue89-cost-results-2026-11-11.md#completed-repeat-ct13-after-combined-observation)
shows 2.513 s / 4.31% fresh saving versus old v2 and 35 fewer Docker commands,
but +15.77% fresh / +19.78% cached versus actual v1. Speed still blocks #89;
no full-P01b success or merge readiness is claimed. Exact preview-to-working DB
reuse differs from v1; the next-scope choice is pending, with no new code authority.
All source regressions in CI `42772612811` pass, only aggregate coverage red.
All source CI `42665129132` regression jobs pass; only aggregate coverage red.

The approved [complete timeline](architecture/issue89-complete-timeline.md)
now connects real admission/worker, both DB lifetimes, steps and publication to
the independently sampled API window. Hosted probe `43058276396` on `08b3816`
passes the native Linux prepare and old regressions. Portable collector helpers
reach 100% statements; 96 Node tests pass, with new report/partition helpers at
100% lines/functions. The unchanged CT13 repeat is next; exact accounting does
not by itself classify all source-local self time or satisfy the speed gate.

This is pushed draft-PR progress, not completed #89 or a merge. Final current-head
qualification and the agreed repeated v1 performance
comparison are still pending. Deferred recovery/SQLite/search work
and broad coverage remain in #170–#174; their completion is not claimed here.

## Status (as of 2026-10-21)

- **Implemented locally; source CI/merge pending
  ([#159](https://github.com/kimak-irmagi/sqlrs/issues/159), declaration limits)**:
  unresolved fields have an independent 256 KiB allowance, under a normalized
  4 MiB whole-document preflight. Diagnostic/canonical bounds and wire shapes
  remain unchanged; composition charges steps before copying and preserves size
  error categories. Full module, static, clean-consumer and independent-vector
  checks pass. Coverage is 5121/5338 (95.93%) overall, 868/898 (96.66%) in touched
  implementation files and 72/72 (100%) in the new budget helper. The Windows
  race run has a reproduced pre-existing NTFS/USN failure on the clean base;
  it is not reported green. See [evidence](architecture/runtime-go-declaration-limits-tests.md).
  Immutable publication/public consumption is separately tracked in
  [#160](https://github.com/kimak-irmagi/sqlrs/issues/160).

- **Published in [Runtime Go v0.7.0](https://github.com/kimak-irmagi/sqlrs/releases/tag/backend/libs/runtime-go/v0.7.0)
  ([#156](https://github.com/kimak-irmagi/sqlrs/issues/156), tool-neutral transform)**:
  the atomic production `schemas/sqlrs.BuildExecutionTransform` binds the existing
  execution identity and ordered inputs without dummy SQL or another command/result.
  Full module, static analysis, independent vectors and the complete staged
  consumer with mandatory file isolation pass locally. New-code coverage is
  33/33 (100%); module coverage is 4991/5208 (95.83%). Existing Go code, vectors
  and workflows are unchanged. See [tests and evidence](architecture/runtime-v2-execution-transform-tests.md).
  The separately tracked RC/GA publication
  [#157](https://github.com/kimak-irmagi/sqlrs/issues/157) is complete, using the existing
  workflow without a version-only PR or separate publication worktree.

- **Published [Runtime Go v0.6.0](https://github.com/kimak-irmagi/sqlrs/releases/tag/backend/libs/runtime-go/v0.6.0)
  ([#151](https://github.com/kimak-irmagi/sqlrs/issues/151))**: RC/GA use reviewed
  source `bf161c7cb6bf54b1ae6f8614e452963a5ddad36f`. The existing manual workflow
  separates automation H from library source S and verifies public consumption.
  [Final publication passed](https://github.com/kimak-irmagi/sqlrs/actions/runs/38940269083);
  the release was published on 2026-10-16. This does not publish #156.

- **Merged in [PR #152](https://github.com/kimak-irmagi/sqlrs/pull/152);
  [post-merge CI successful](https://github.com/kimak-irmagi/sqlrs/actions/runs/38886272700)
  ([#150](https://github.com/kimak-irmagi/sqlrs/issues/150), production execution
  schema)**: the existing Runtime Go module now has the fixed execution schema,
  typed atomic Build/Parse and immutable canonical-tree inspection. Local full
  module, independent-vector, fuzz and clean file-proxy consumer checks passed.
  Coverage is 648/652 new statements (99.39%) and 4948/5175 overall (95.61%);
  each new implementation file exceeds 95%. The initial PR commit `fc808d0`
  passed all 15 CI jobs, including Linux race and the three-OS Runtime matrix.
  Review corrections strengthen identity-change and cache-refresh assertions;
  the reviewed changes are merged as 892a5007. This does not add an executor,
  source I/O or State-cache admission.
  Its separate immutable publication
  [#151](https://github.com/kimak-irmagi/sqlrs/issues/151) completed in v0.6.0.

- **Released in [Runtime Go v0.5.0](https://github.com/kimak-irmagi/sqlrs/releases/tag/backend/libs/runtime-go/v0.5.0)
  ([PR #148](https://github.com/kimak-irmagi/sqlrs/pull/148),
  [#146](https://github.com/kimak-irmagi/sqlrs/issues/146),
  [#147](https://github.com/kimak-irmagi/sqlrs/issues/147), canonical resolver)**:
  resolver results, the workspace-file provider, and
  directory/SQLite caches now use one schema-bound canonical extension identity
  without a parallel legacy resolver API. Old string-only cache records are
  rejected. Typed wire and cache fixtures, an isolated v0.4.0 consumer, native
  CI/fuzz gates, and release notes are in place. The runtime-go module passes
  at 4,297/4,523 covered statements (95.003%). The RC and GA tags identify
  the same reviewed commit `bde7192e`; release gates, public-proxy/checksum
  resolution, clean-consumer tests, and provenance verification passed.

- **Released in Runtime Go v0.4.0
  ([#138](https://github.com/kimak-irmagi/sqlrs/issues/138),
  [#139](https://github.com/kimak-irmagi/sqlrs/issues/139), external Runtime v2
  conformance facade)**: `runtime-go/schemas/conformancev1` now exposes a stable,
  non-production fixture surface for external contract verification. It covers
  role-specific builders and observations, declaration helpers, deterministic
  fail-closed validation, extension composition, disclosure, and exact exported
  API boundaries. The standalone consumer is source-only; CI creates a temporary
  module and stages the neutral `v0.0.0-pr.0` version. Release validation accepts
  future v0 minor/patch RC and GA versions and selects release notes dynamically,
  so routine releases do not require test-fixture edits. The immutable release
  is verified through the public module proxy and checksum database. Runtime v2
  aggregate coverage is 95.5%; schemaauthor and its immutable internal schema
  model are at 100%.

- **Implementation complete, PR pending
  ([#137](https://github.com/kimak-irmagi/sqlrs/issues/137), Runtime v2 CLI
  compatibility)**: the `runtime-go/composition` contract from closed #109 is
  published in immutable v0.3.0. The CLI now pins that public version and adds a
  bounded, atomic string-only YAML adapter plus an exclusive prepare-only
  translated/`legacy_only` boundary. Canonical workspace-relative source IDs,
  image/default provenance, typed-nil and hostile provider adapters, run-alias
  classification, and result immutability fail closed without changing current
  `plan`/`prepare`/`run` execution. L01-L13 pass at 100% package coverage; the
  full CLI suite and a `GOWORK=off` public-module test pass.

- **Implementation complete ([#110](https://github.com/kimak-irmagi/sqlrs/issues/110),
  Runtime v2 persistence)**: the local engine now installs a guarded,
  side-by-side `runtime_v2_*` SQLite namespace for immutable logical states and
  provenance, replaceable resolution cache entries, and bounded paged physical
  materializations. Recipe and relative lineage round-trip across restarts;
  strict readers recompute public Runtime v2 identities and fail closed on
  corruption. A pinned populated `v0.1.1-rc.6` fixture proves legacy rows,
  queue data and unrelated objects survive upgrade and remain usable by legacy
  CRUD. The public resolver owns one opaque, v0.2-wire-compatible `CacheRecord`
  codec targeted at runtime-go v0.3.0. The default prepare/run path remains
  legacy pending a separate cutover. Resolver, DTO and SQLite package coverage
  is 95.1%, 97.7% and 95.0%, respectively.

- **Done and published
  ([#130](https://github.com/kimak-irmagi/sqlrs/issues/130),
  [#131](https://github.com/kimak-irmagi/sqlrs/issues/131), Runtime v2 canonical
  contract)**: `sqlrs.runtime.v2.canonical.v1` now coexists with immutable
  legacy-v2 through distinct types, domains, decoders, schema-bound builders,
  typed structured values and fields, recomputing envelopes, disclosure-aware
  explanations, canonical extension composition, and derived-state identity.
  A versioned embedded conformance bundle has an independent Node verifier and
  detached digest. CI consumes a staged module zip through a file-backed proxy
  without `replace`; RC/GA publication generates a content-addressed source-SHA
  attestation and enforces same-commit promotion. Core coverage is 95.1%. The
  implementation issues #130 and #131 are closed by PR #135. Issue
  [#133](https://github.com/kimak-irmagi/sqlrs/issues/133) completed exact-commit
  validation and immutable same-commit `v0.3.0-rc.1`/`v0.3.0`
  public-proxy/checksum publication from commit `6e60578c`.

- **Done and published ([#108](https://github.com/kimak-irmagi/sqlrs/issues/108), [#124](https://github.com/kimak-irmagi/sqlrs/issues/124), Runtime v2 declarations and resolver)**: the public nested module includes strict versioned unresolved declarations, provider-qualified resolved extensions, deterministic composition, role-complete full-tuple resolver dispatch, restart-safe bounded caching, conservative workspace-file resolution, and verified content-addressed acquisition. Resolution captures digest and native continuity evidence as one checked snapshot. Approved NTFS, APFS, ext4, XFS, and Btrfs revisions can revalidate cheaply; unknown and overlay filesystems rehash. Windows store roots must already exist with the current owner and no broad write ACL, while reparse and linked objects fail closed. Killed-writer tests cover every cache/artifact publication barrier. Core and resolver package coverage meet the separate 95% minimum. The immutable `v0.1.0` is retracted; the contracts are available from published runtime-go v0.3.0.

- **Done (legacy coverage and CI hardening)**: merged cross-platform coverage is
  now 95.3% for the local engine, 95.0% for the CLI, and 95.1% combined. CI
  enforces the 95% engine and CLI floors, includes the native PostgreSQL managed
  access suite, and keeps cache diagnostics and Linux Btrfs boundaries under
  regression coverage. Workflow actions use Node 24 runtimes, monorepo Go caches
  use explicit dependency paths, and Linux jobs are pinned to Ubuntu 24.04.

- **Done ([#107](https://github.com/kimak-irmagi/sqlrs/issues/107), Runtime v2
  semantic core)**: the standalone `backend/libs/runtime-go` module now defines
  versioned resolved identities, provenance, canonical SHA-256 state derivation,
  recipe and relative lineages, strict JSON validation, and stable structured
  errors. Checked-in golden vectors are verified in-process, in a fresh process,
  and by an independent Node.js encoder. Exact boundary, factory-sensitivity,
  physical-metadata exclusion, and fuzz-seed tests are enforced in PR CI;
  Linux race/dependency gates and scheduled/release fuzz campaigns are wired.
  Module coverage is 97.1%.

- **Local implementation complete (managed database identity, 2026-09-16)**:
  guarded startup cutover, durable lineage, identity-bound planning/cache,
  protected instance credentials, native SQL/replication SCRAM, prepare/run/delete
  and exact pending-activation recovery are implemented. PostgreSQL 17 Sakila,
  Chinook and Liquibase, repeated cache use and base eviction/rebuild pass;
  affected packages meet the 95% coverage minimum. PR #106 awaits final CI and
  separate izess compatibility acceptance before merge. Missing-runtime
  replacement remains unsupported and fails closed. See the
  [test report](architecture/managed-database-identity-tests.md).
  Generic prepare/HTTP test fixtures now use in-memory SQLite to reduce coverage
  runtime; durable storage and recovery tests retain real files.
  Image-alias cache reads now compare immutable digests and use stored snapshot
  paths. Regressions and full Windows/Linux suites with native PostgreSQL pass;
  fresh combined prepare coverage is 95.26% after removing sandbox restrictions.
  Review fixes preserve cleanup after cancellation, permit retry of unpublished
  captures after owner retirement, and fence access per instance so long commands
  do not block unrelated databases. Regression and native PostgreSQL retry tests
  pass; current coverage is 95.6% for access and 95.3% for prepare.

- **Done**: local engine API surface (health, config, names, instances, runs,
  states, prepare jobs, tasks), local runtime and lifecycle, end-to-end
  init/prepare/run pipeline, job/task persistence and events, StateFS abstraction,
  state cache foundations and retention rules, CLI local surface (`sqlrs init`,
  `sqlrs config`, `sqlrs ls`, `sqlrs status`, `sqlrs plan:psql`, `sqlrs plan:lb`,
  `sqlrs prepare:psql`, `sqlrs prepare:lb`, `sqlrs run:psql`, `sqlrs run:pgbench`,
  `sqlrs rm`), WSL init flow (incl. nsenter install), instance-delete logging.
- **Deferred (names follow-up)**: deeper runtime-name workflows and any
  alias-to-name linkage remain intentionally out of M2 local DX scope; the
  current names list/get API is part of the local engine baseline, but richer
  name orchestration is postponed.
- **Done (filesystem)**: overlayfs-based copy stub and Btrfs snapshot backend.
- **Done (PR #37-#41 hardening)**: release happy-path e2e scenarios landed for
  Chinook/Sakila with matrix expansion (incl. Btrfs), `init --btrfs` behaviour
  unified across Linux/Windows, Windows WSL/docker probe moved into release
  verification, and deterministic output/workspace handling was tightened.
- **Done (release identity)**: RC bundles embed the full source tag in the CLI,
  native engine, and bundled WSL engine while non-release builds remain `dev`.
- **Done (MVP command surface)**: local MVP command set is stable around
  `init/config/ls/status/plan/prepare/run/rm`; legacy command naming is
  deprecated in docs.
- **Done (bounded cache core)**: the local engine already supports
  `cache.capacity.*` configuration, strict enforcement before/after snapshot
  phases, deterministic eviction of unreferenced leaf states, and structured
  errors when space cannot be reclaimed.
- **Done (bounded cache hardening)**: local operator-facing diagnostics now ship
  in the public CLI surface via `sqlrs status`, `sqlrs status --cache`, and
  `sqlrs ls --states --cache-details`; persisted `size_bytes` metadata and a
  dedicated release cache-pressure scenario are also in place for the local
  profile.
- **Done (M2 alias execution baseline)**: repo-tracked prepare and run aliases
  now back `sqlrs plan <ref>`, `sqlrs prepare <ref>`, and standalone
  `sqlrs run <ref> --instance ...` through `*.prep.s9s.yaml` and
  `*.run.s9s.yaml` files, with exact-file escape via trailing `.`, cwd-relative
  alias-ref resolution, alias-file-relative file-bearing paths, and mixed raw
  and alias `prepare ... run` composition with `--instance` guardrails.
- **Done ([#95](https://github.com/kimak-irmagi/sqlrs/issues/95), run instance
  prefix resolution)**: standalone raw, alias, and ref-backed `run` commands
  accept case-insensitive 8+ character hexadecimal instance ID prefixes. The
  CLI preserves exact ID/name matches, rejects missing or ambiguous prefixes,
  and sends the canonical full instance ID to the run endpoint.
- **Done (M2 alias inspection baseline)**: the CLI now ships
  `sqlrs alias ls` and `sqlrs alias check [<ref>]` with bounded scan scope,
  default `cwd + recursive`, explicit `--from` / `--depth` controls, static
  validation for both scan and single-alias modes, and invalid-entry reporting
  for malformed alias files.
- **Done (M2 alias authoring + advisory discovery baseline)**: the CLI now also
  ships `sqlrs alias create` plus `sqlrs discover --aliases`, including
  copy-paste alias creation commands, bounded workspace traversal with progress
  reporting, JSON/human rendering, and shared alias/discover heuristics over the
  current repository slice.
- **Done (M2 generic discover analyzers)**: `sqlrs discover` now runs as a
  registry-driven multi-analyzer advisory surface, with additive
  `--aliases` / `--gitignore` / `--vscode` / `--prepare-shaping` selection,
  stable default execution over all shipped analyzers, analyzer-grouped
  human/JSON output, failure isolation, and shell-aware follow-up commands for
  `.gitignore` and the sqlrs YAML schema mapping in `.vscode/settings.json`.
  Extension recommendations and deeper input-graph shaping remain tracked in
  [#90](https://github.com/kimak-irmagi/sqlrs/issues/90) and
  [#91](https://github.com/kimak-irmagi/sqlrs/issues/91).
- **Done (CLI maintainability PR4 stage pipeline)**: direct and alias-backed
  `plan` / `prepare` flows in `internal/app` now share one package-local stage
  pipeline for image resolution, kind-specific binding, terminal invocation,
  and cleanup handling, reducing duplicated orchestration without changing the
  public CLI contract.
- **Done (CLI maintainability PR5 WSL init split)**: WSL-backed local init in
  `internal/app` is now split into bootstrap, storage, and mount-finalization
  helpers, shared WSL path conversion moved out of `app.go`, and the existing
  `init local`/`resolveWSLSettings`/cleanup-spinner behavior remains covered by
  targeted regression tests.
- **Done (M2 shared inputset + diff path baseline)**: the CLI now ships
  `sqlrs diff --from-path/--to-path` for `prepare:psql` and `prepare:lb`, while
  `prepare`, `plan`, `run`, `diff`, and `alias check` now share one
  kind-specific `internal/inputset` layer for file-bearing semantics and local
  closure collection across `psql`, `liquibase`, and `pgbench`.
- **Done (M2 diff ref-mode hardening)**: ref-mode worktree resolution now keeps
  the caller cwd stable across symlinked paths, and `psql` include semantics
  stay aligned with `psql` (`\i` / `\include` from command cwd, `\ir` /
  `\include_relative` from the including file directory). The CLI also keeps
  `worktree` as the default ref mode until explicit `blob` reads match those
  filesystem semantics safely.
- **Done (M2 bounded local ref execution baseline)**: `sqlrs plan` and
  `sqlrs prepare` now support bounded local `--ref` reads across raw and
  alias-backed flows, with projected-cwd semantics aligned with `sqlrs diff`,
  shared `internal/refctx` ownership for repo/ref/worktree handling, and shared
  filesystem-aware alias-target resolution in `internal/alias`. In this first
  public slice, `worktree` remains the default ref mode and `prepare --ref`
  stays watch-only.
- **Done (M2 provenance + cache explain baseline)**: single-stage local
  `plan` / `prepare` now support `--provenance-path` JSON side artifacts across
  raw, alias-backed, and bounded `--ref` flows; the CLI also ships read-only
  `sqlrs cache explain prepare ...` with matching raw/alias/ref binding
  semantics, plus a dedicated local engine `POST /v1/cache/explain/prepare`
  endpoint and regression coverage for hit/miss, rendering, and binding parity.
  More specific cache-miss reasons and distinct accepted/canceled provenance
  outcomes remain tracked in
  [#92](https://github.com/kimak-irmagi/sqlrs/issues/92) and
  [#93](https://github.com/kimak-irmagi/sqlrs/issues/93).
- **Done (M2 standalone `run --ref` baseline)**: standalone local
  `run`, `run:psql`, and `run:pgbench` now support bounded `--ref` reads across
  raw and alias-backed flows, reusing the existing projected-cwd ref context and
  inputset semantics; the CLI also rejects ref-backed `prepare ... run`
  composites at the boundary until a dedicated composite design is accepted.
- **Done (release alias/workspace coverage)**: release/e2e scenarios now
  exercise repo-tracked prepare aliases for Chinook, Sakila, and
  Liquibase/JHipster examples, keeping alias/workspace conventions under
  verification.
- **Done (CLI alias coverage hardening)**: `internal/alias` regression tests now
  cover the remaining create, resolve, and scan edge branches, bringing the CLI
  alias package above the minimum coverage threshold in `go test --cover ./...`.
- **Done (remote users/orgs client/API contract slice)**: the CLI now has
  remote-only `sqlrs user me`, `sqlrs user register`, `sqlrs user create`,
  `sqlrs org create`, `sqlrs org ls`, and `sqlrs org get` flows backed by the
  documented users/organizations OpenAPI contract. The slice deliberately
  excludes local-engine support and server-side persistence/provider
  implementation. Actionable registration and remote-profile error guidance is
  tracked in [#94](https://github.com/kimak-irmagi/sqlrs/issues/94).
- **Done (remote bootstrap and generic OIDC CLI auth slice)**: `sqlrs init
  remote <endpoint>` now discovers installation identity, canonical control and
  request endpoints, and enabled providers without a manual client ID or token.
  `sqlrs auth login <provider>` fetches versioned public OIDC configuration,
  uses its advertised authorization/token/revocation endpoints with PKCE and
  RFC 9207 issuer binding, stores installation-scoped sessions in the OS
  credential store, and safely reconciles root/candidate profiles to a returned
  canonical organization endpoint. No confidential client secret is
  distributed. Legacy `--url`/`--token` and `oidcSession` reads remain available
  for migration. Server-side bootstrap behavior is tracked in
  [izess#122](https://github.com/kimak-irmagi/izess/issues/122).
- **Done (CLI login-provider discovery, [#162](https://github.com/kimak-irmagi/sqlrs/issues/162))**: successful token-free `sqlrs init remote` now shows the server-advertised provider IDs and login commands after config commit. `sqlrs auth providers` retrieves the current public catalogue from the selected profile or invocation-local endpoint override, including organization prefixes; human and JSON output are deterministic. The list is never cached or persisted, and discovery does not touch credentials. New provider-list, rendering, and shared public-response functions reach 100% coverage in their relevant test suites.
- **Done (remote source input sync client/API slice)**: the OpenAPI contract and
  CLI now support remote source-input synchronization for remote `prepare`,
  `plan`, and `cache explain prepare` flows. The client attaches a bounded
  `source_manifest`, handles recoverable `source_inputs_missing` responses,
  uploads requested blobs through `/v1/source-blobs/sha256/{digest}`, emits
  typed sync events rendered as verbose stderr lines or a delayed interactive
  spinner (with normal non-TTY output kept silent), honors per-profile
  `sourceSync` policy, and uses the
  selected ref filesystem for ref-backed prepare stages. Local profile behavior
  is unchanged. The production handshake now also sends absolute client
  `root_path`/`work_dir` coordinates, retains absolute public prepare arguments,
  uses a dedicated 15-minute source-transfer timeout, and interoperates with
  the gateway-owned admission projection without changing the CLI syntax.
  Remote path binding is isolated from local WSL configuration, preventing
  Windows host paths from being rewritten into `/mnt/...` coordinates.
  Upload progress reports actual streamed bytes at bounded checkpoints, stable
  unique-upload ordinals, and a final transferred-byte total, and identifies
  files only by workspace-relative path and shortened digest. The remote
  Liquibase executable trust boundary remains tracked as a defect in
  [#89](https://github.com/kimak-irmagi/sqlrs/issues/89).
- **In progress (CI templates baseline)**: GitHub Actions-based release/e2e flows
  are active; broader team templates (e.g., GitLab and on-prem deployment variants)
  are still pending.
- **Tracked unfinished implementation work**: remote Liquibase executable
  ownership (#89), richer discover analyzers (#90/#91), specific cache-miss
  explanations (#92), asynchronous provenance outcomes (#93), and actionable
  users/orgs error guidance (#94). Direct links are collected below.
- **Planned**: ZFS snapshot backend, optional VS Code integration, team on-prem
  baseline, cloud sharing, education.

---

## Tracked Unfinished Work

- [#89](https://github.com/kimak-irmagi/sqlrs/issues/89): make Liquibase runner
  selection backend-owned at the remote API trust boundary.
- [#90](https://github.com/kimak-irmagi/sqlrs/issues/90): extend
  `discover --vscode` with extension recommendations.
- [#91](https://github.com/kimak-irmagi/sqlrs/issues/91): deepen
  `discover --prepare-shaping` with input-graph and alias-layout analysis.
- [#92](https://github.com/kimak-irmagi/sqlrs/issues/92): explain concrete
  cache-miss causes beyond `no_matching_state`.
- [#93](https://github.com/kimak-irmagi/sqlrs/issues/93): distinguish accepted
  asynchronous jobs and cancellation in provenance artifacts.
- [#94](https://github.com/kimak-irmagi/sqlrs/issues/94): add actionable
  registration and remote-profile guidance to users/orgs CLI errors.

Additional unscheduled directions without dedicated issues remain composite
ref-backed `prepare ... run`, run-side provenance/cache-explain parity, and
zero-copy/cache-hit reuse. Hosted workflow expansion, Git mutation flows, and
broader team/cloud repository features remain deferred beyond the next local
slice.

---

## Milestones

### M0. Architecture Baseline

**Outcome**: stable concepts and contracts before heavy implementation.

- Freeze canonical entities: project, instance, run, artefact, share
- Freeze core API surface (create/prepare/run/remove + status/events)
- Decide runtime isolation approach for MVP (local containers vs other)

**Status**: Done (architecture captured via ADRs and the local engine OpenAPI spec).

**Completed baseline documents**:

- [`sqlrs-engine.openapi.yaml`](api-guides/sqlrs-engine.openapi.yaml)
- [`local-deployment-architecture.md`](architecture/local-deployment-architecture.md)
- [`state-cache-design.md`](architecture/state-cache-design.md)

---

### M1. Local MVP (Scenario A1)

**Primary scenario**: A1 local development with Liquibase.

**Target use cases**:

- UC-1 Provision isolated database instance
- UC-2 Apply migrations (Liquibase / SQL)
- UC-3 Run tests / queries / scripts
- UC-4 Cache and reuse database states

**Deliverables**:

- Taidon Engine + API (local mode) — **Done** (local OpenAPI spec)
- Local runtime (containers) with instance lifecycle — **Done**
- CLI surface (local): `sqlrs init`, `sqlrs config`, `sqlrs ls`, `sqlrs status`,
  `sqlrs plan:psql`, `sqlrs plan:lb`, `sqlrs prepare:psql`, `sqlrs prepare:lb`,
  `sqlrs run:psql`, `sqlrs run:pgbench`, `sqlrs rm` — **Done**
- Cache v1 (prepare jobs + state reuse + retention) — **Done (core)**
- Cache capacity guardrails (size limits + eviction) — **Done** (core
  enforcement, CLI diagnostics, persisted size metadata, release
  cache-pressure coverage for the local profile)
- Filesystem snapshot backends — **Done** (overlayfs copy stub, Btrfs),
  **Planned** (ZFS)
- Liquibase adapter (apply changelog) — **Done (MVP scope)** (local flow via
  `prepare:lb`/`plan:lb` is implemented)
- Release happy-path e2e gate — **Done** (Linux/macOS/Windows WSL coverage for
  Chinook, Sakila, and Liquibase/JHipster alias-driven scenarios, with Btrfs in
  matrix validation and a dedicated local cache-pressure scenario in release
  checks)
- Self-contained local release discovery — **Done** (native engines are found
  beside the CLI or on `PATH`; Windows archives also carry and atomically
  provision the matching Linux engine for WSL, including repeat-init repair)

**Optional (nice-to-have)**:

- VS Code extension v0:
  - list instances
  - apply migrations
  - show logs and run results

**Exit criteria**:

- A cold start produces a working instance
- A warm start reuses cached state and is significantly faster
- Migrations are deterministic and reproducible

**Status**: Done (MVP baseline). Remaining public local follow-up now sits
primarily in M2 developer experience and optional runtime extensions such as ZFS.

---

### M2. Developer Experience (Post-MVP Local)

**Purpose**: reduce local onboarding friction and improve reproducibility tooling.

**Target use cases**:

- UC-1, UC-2, UC-3 (with minimal config)

**Deliverables**:

- Project-tracked workflow aliases:
  - `*.prep.s9s.yaml` and `*.run.s9s.yaml`
  - explicit cwd-relative alias-ref resolution for `plan`, `prepare`, and `run`
  - alias-file-relative resolution for file-bearing paths stored inside alias
    files
  - normal `prepare ... run` composition across raw and alias modes
  - explicit alias inspection via `sqlrs alias ls/check`
  - explicit alias creation via `sqlrs alias create`
- Advisory discovery tooling:
  - `sqlrs discover` with `--aliases`, `--gitignore`, `--vscode`, and
    `--prepare-shaping`
  - copy-paste follow-up commands for alias creation plus `.gitignore` and
    `.vscode` remediation suggestions
- Git-aware CLI (passive):
  - `diff` path mode
  - bounded local `--ref` for `plan` / `prepare` / standalone `run` plus
    ref-aware `diff` semantics (`worktree|blob`)
  - provenance and cache explain
- VS Code extension v1 (optional):
  - one-click copy DSN
  - open SQL editor (via existing VS Code DB tooling)

**Exit criteria**:

- A developer can run common workflows using explicit repo-tracked recipes with
  low local setup friction and clear cache provenance diagnostics.

**Status**: Done (public/local baseline). Alias execution, inspection,
authoring, generic advisory discovery, shared `internal/inputset` semantics,
`sqlrs diff`, bounded local `plan` / `prepare` / standalone `run` `--ref`, and
provenance/cache explain are landed. Tracked implementation follow-ups are
[#90](https://github.com/kimak-irmagi/sqlrs/issues/90),
[#91](https://github.com/kimak-irmagi/sqlrs/issues/91),
[#92](https://github.com/kimak-irmagi/sqlrs/issues/92), and
[#93](https://github.com/kimak-irmagi/sqlrs/issues/93). Broader ref-backed
composites, run-side diagnostics, and zero-copy/cache-hit reuse remain outside
the accepted M2 baseline and do not yet have dedicated issues.

---

### M3. Team On-Prem (Scenario A2)

**Primary scenario**: shared Taidon for a team or department.

**Target use cases**:

- UC-5 Integrate with CI/CD
- UC-1..UC-4 in a shared authenticated deployment

**Deliverables**:

- Shared control-plane baseline for authenticated multi-user deployments
- Remote users/orgs API contract and CLI client surface — **Done (client/API
  contract slice)**; server-side persistence/provider implementation remains in
  the shared control-plane/auth baseline. CLI error-guidance follow-up:
  [#94](https://github.com/kimak-irmagi/sqlrs/issues/94).
- Remote bootstrap and generic OIDC CLI auth — **Done (CLI/OpenAPI slice)**;
  server route implementation and gateway auth/tenant policy remain in the
  shared control-plane/auth baseline ([izess#122](https://github.com/kimak-irmagi/izess/issues/122)).
- Remote source input sync — **Done (client/API contract slice)** for remote
  prepare/plan/cache-explain retries and source blob uploads; server-side source
  resolution and storage implementation remain part of the shared control-plane
  baseline. Remote Liquibase trust-boundary defect:
  [#89](https://github.com/kimak-irmagi/sqlrs/issues/89).
- Team deployment gateway and service entrypoint baseline
- Shared state, artifact, and audit handling with retention controls
- Basic auth, tenant access, quotas, and policy enforcement
- CI/CD integration templates and operator deployment path
- Team workflow compatibility and capacity scaling baseline

**Exit criteria**:

- Multiple developers can run isolated instances concurrently
- Quotas prevent resource exhaustion
- CI pipelines can provision and teardown instances reliably

---

### M4. Public Cloud Sharing (Scenario B3)

**Primary scenario**: quick experiments and public sharing.

**Target use cases**:

- UC-6 Share experiment results

**Deliverables**:

- Immutable run snapshots:
  - shareable artefact bundles
  - redaction of secrets
- Public read-only pages:
  - view results
  - reproduce button (clone into user workspace)
- Anti-abuse controls:
  - rate limiting
  - instance limits
  - TTL enforcement

**Exit criteria**:

- A user can share a run via link
- Another user can reproduce it in a controlled environment

---

### R1. Hosted Git Integration (Optional / Research)

**Purpose**: connect hosted or shared environments to repository revisions
without making local workflows dependent on hosted infrastructure.

**Deliverables**:

- Git-backed project integration for hosted/shared environments
- Start or refresh workloads from a selected repository revision
- Secure repository access and provenance-aware refresh flow

**Exit criteria**:

- User can attach a Git repo and start a instance from a chosen branch/commit
- Repo updates are available in the instance without manual re-import

---

### R2. PR Automation (Optional / Research)

**Purpose**: automate warmup and diff workflows around PRs without exposing
credentials or runtime connection details.

**Deliverables**:

- Hosted automation path for PR-triggered warmup and diff workflows
- Integration surface for checks, callbacks, or bot-driven review signals
- Reproducible PR summaries without exposing credentials or DSNs
- Lifecycle hooks for refreshing or retiring prepared backend state

**Exit criteria**:

- PR label or slash command triggers warmup in a controlled runner
- Check Run shows diff/warmup summary without exposing secrets

---

### M5. Education (Scenarios C4a/C4b)

**Primary scenario**: assignments, submissions, and grading.

**Target use cases**:

- UC-7 Prepare assignments
- UC-8 Submit and review results

**Deliverables**:

- Course/assignment/submission model
- Autograding runner:
  - instructor-defined checks (SQL/tests)
  - structured grading report
- Instructor dashboard:
  - list submissions
  - compare results

**Exit criteria**:

- Instructor can publish assignment template
- Students submit runs
- Instructor can evaluate consistently

---

## Prioritisation Rationale

1. Local MVP (A1) yields immediate product value and validates core performance
2. Drop-in adoption reduces friction and improves feedback velocity
3. Team on-prem (A2) unlocks the enterprise path (quotas, auth, CI)
4. Sharing (B3) becomes safe once artefacts, auth, and quotas exist
5. Education (C4) builds naturally on sharing plus role-based access

---

## Scope Controls and Decisions to Lock Early

- Database engines for MVP (start with one, expand later)
- Runtime isolation mechanism (container/k8s) and snapshot approach
- Cache semantics and invalidation rules
- Security boundaries (network egress, time limits, resource limits)
- API stability policy (versioning strategy)

---

## Risks and Mitigations

- Performance regressions due to heavy isolation
  - Mitigation: cache-first architecture and benchmark gates
- Non-deterministic migrations and flaky states
  - Mitigation: strict hashing, pinned images, reproducible seed strategy
- Cloud abuse vectors (untrusted SQL)
  - Mitigation: strong sandboxing, quotas, network policies, TTL

---

## Detailed Architecture Documents

- [Engine OpenAPI](api-guides/sqlrs-engine.openapi.yaml) (HTTP API +
  events)
- [`sql-runner-api.md`](architecture/sql-runner-api.md) (timeouts, cancel,
  streaming, cache-aware planning)
- [`local-deployment-architecture.md`](architecture/local-deployment-architecture.md)
  and [`k8s-architecture.md`](architecture/k8s-architecture.md) (local + k8s)
- [`liquibase-integration.md`](architecture/liquibase-integration.md) (modes,
  config discovery)
- [`state-cache-design.md`](architecture/state-cache-design.md) (snapshotting,
  hashing, retention)
- [`cli-contract.md`](architecture/cli-contract.md) (commands and exit codes)
- [`runtime-snapshotting.md`](architecture/runtime-snapshotting.md) (details of
  the snapshot mechanics)

Still unfinished without a dedicated GitHub issue: a consolidated security
model covering cloud hardening, redaction, and audit.

- [`git-aware-passive.md`](architecture/git-aware-passive.md) (CLI by ref,
  zero-copy, provenance)
- [`git-aware-active.md`](architecture/git-aware-active.md) (PR automation,
  warmup/diff checks)
- [`k8s-architecture.md`](architecture/k8s-architecture.md) (single entry gateway
  in k8s)
