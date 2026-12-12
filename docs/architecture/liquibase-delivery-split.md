# Liquibase delivery split after #89 review

Status: delivery split approved by @evilguest on 2026-11-06; GitHub issues registered.
This document assigns delivery ownership. It does not assert implementation completion
or approve a new component, schema, test list or removal of existing checks.

## Delivery map

| Issue | Deliverable | Boundary |
|---|---|---|
| [#89](https://github.com/kimak-irmagi/sqlrs/issues/89) | Main container Liquibase workflow | Engine-owned runner; version/digest/JDBC; plan, prepare, cache explain; ordinary multi-step reuse, correct cache result and normal cleanup. |
| [#170](https://github.com/kimak-irmagi/sqlrs/issues/170) | Interrupted transformation recovery | Shared attempt semantics, Liquibase replay, restart/cancellation and private capture recovery. |
| [#171](https://github.com/kimak-irmagi/sqlrs/issues/171) | Checkpoint and cache lifecycle | Capacity recovery, protected cache handoff, interrupted deletion/finalization and races. |
| [#172](https://github.com/kimak-irmagi/sqlrs/issues/172) | SQLite infrastructure | Transaction/connection ownership, close diagnostics, migration and canonical-catalog qualification. |
| [#173](https://github.com/kimak-irmagi/sqlrs/issues/173) | Search-path conformance | Expanded native-reference, defaults, resource-name, ref/blob and saved-binding matrix. |
| [#174](https://github.com/kimak-irmagi/sqlrs/issues/174) | Broad quality program | Cross-package CLI/engine coverage and regression remediation outside the runner fix. |

The original #89 report is retained in its issue body as historical context.
Its former local-host-runner allowance is superseded by the approved container
contract. This split preserves that contract and simultaneous client/server releases.

## Main-scenario acceptance

1. CLI never supplies executable/mode/environment authority; API rejects those fields
   on both prepare-shaped endpoints. Include the Windows-path/remote-profile regression.
2. Direct plan, prepare and cache explain use the same engine-owned container selection.
   Omitted version means latest; the resolved digest and verified project-supplied JDBC
   artifact remain fixed for the job. No host fallback.
3. A real three-step prepare completes using the same Liquibase and working DB containers
   between steps. Existing snapshot-driven DB stop/start is allowed. Each prefix and the
   final database are checked, not just queue statuses.
4. Exact cache reuse and cached-prefix/uncached-suffix execution preserve database contents.
   The concrete prefix bug remains owned by #105 and is a regression prerequisite here.
5. Normal completion removes temporary owned resources while retaining the published
   result. Ordinary errors/cancellation cannot become false success or blind SQL replay;
   unresolved owned work remains visible when safe cleanup is unavailable.
6. Windows/Linux Docker evidence, relevant CLI/API regressions, container counts and the
   already agreed real-v1 normal-path performance comparison qualify this delivery.
   Applicable coverage is reported under repository rules; broad remediation has its
   own owner in #174. This split does not waive or redefine the 95% policy.

## Existing decisions and tests

Earlier documents remain technical specifications and historical evidence. Their
statements requiring the entire expanded program for “#89 completion” are superseded
**only as delivery scope** by this map. Technical safety invariants remain in force.
A previously approved test stays approved for its assigned delivery; a proposed test
does not acquire approval from this split. No test deletion/skipping is authorized.

The private output protocol is a shared implementation dependency, not an additional
delivery that must be fully qualified before the main workflow can run. For proposed
PZ01–PZ12, ordinary successful reading, authority transfer, retirement and slot reuse
belong to #89; crash/reopen/cancellation matrices belong to #170, COMMIT/Close matrices
to #172, and cache ownership races to #171. Cross-references are not blanket blockers.

Minimal fixes required for correctness of a shipped path must accompany that path or
be independently delivered prerequisites. A known false-success transaction, deletion
of unrelated data or unsafe enabled replay cannot be deferred merely by relabeling it.
Advanced recovery availability can be delivered later with an explicit supported-behavior
description. Changing the approved mechanism requires a separate concrete design review.

## Work allocation and existing issues

- #170: transformation-attempt recovery, planning recovery, reusable-session recovery,
  private capture recovery, selected-failure disposal and exact-absence restart cases.
- #171: checkpoint-capacity recovery, NS/DF/CS extensions, cache-selection retention,
  projection finalization, job-wide failure and retired-session history.
- #172: RC/FC/OC transaction and close checks; CC/CO canonical-catalog work; associated
  storage schemas/migration checks.
- #173: SP01–SP24 and the approved search-path design/amendment/reference evidence.
- #174: CLI CI/CR/CF/CN and engine coverage inventories/remediation plans.

Do not duplicate #103 (JDBC), #105 (prefix correctness), #104 (exact-hit optimization),
#97/#98 (materialization/identity), #121 (hot checkpoints/callback research), or #122
(maintenance lifecycle). Strict isolation remains a low-priority roadmap improvement.
No delivery depends on private izess code or live deployments.

## Implementation status and next step

The private-output retirement link is connected in the accumulated worktree.
Genuine Linux checks passed for three steps plus an exact cache hit and for the
suffix after two cached steps. Windows normal cleanup also passed while retaining
published data and an unrelated container. These qualify the accumulated tree,
not the extracted delivery. Later Windows and Linux UID 1001 checks overlapped
confirmed machine sleep transitions; their results are not accepted and require
repetition. Performance remains unqualified.

Branch `codex/issue89-main-flow`, in the separate `taidon-issue89` worktree, contains
the client contract, independent input/driver/configuration packages and the
verified JDBC dependency. Its production engine still uses the previous host
runner: container coordinator integration has not been transferred. A new CLI
alone is neither a complete delivery nor grounds for merging.

The extracted foundation is saved in local checkpoint commit `3abd2bd` on
`codex/issue89-main-flow`: independent packages, Docker operations, private/v2
capture and JDBC packaging. The full client module passed; native private-output
operations passed separately on Windows and Linux UID 1001. This is not a full
prepare rerun under UID 1001. OT-MP02/OT-MP03 were subsequently approved and
implemented in checkpoint `3565956`; their Windows/Linux UID 1001 checks passed.
The complete engine and client regressions then passed. Strict server admission,
resolved-input hashing and isolated session coordination have been extracted
next; production worker/storage integration is still pending. These checks do
not qualify the complete new prepare path. No commit is pushed; there is no PR
or merge.

The inventory found 231 new production Go files in the accumulated engine
(30,294 nonempty lines, excluding modified existing files and tests). This is
the entire accumulated change, **not a proven mandatory dependency size** for
#89. In particular, localLiquibaseSessionJournal includes replay/cache handoff,
and current schema installation includes the common attempt journal. These
dependencies must be separated explicitly; transferring everything would undo
the approved delivery split.

First restore and qualify the complete normal workflow. Preserve the existing worktree;
extract coherent implementation changes with their tests and documentation into reviewable
deliveries. This scope operation itself does not discard code, change a public contract,
mark roadmap work complete, commit, or publish a release.

Decision: [delivery split ADR](../adr/2026-11-06-liquibase-delivery-split.md).
