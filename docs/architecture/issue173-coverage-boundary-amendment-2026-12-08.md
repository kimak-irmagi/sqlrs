# #173: bounded coverage boundary amendment

Status: approved by the user on 2026-12-08 (Asia/Novosibirsk; exact message
time unavailable). R/O/P and the listed tests are authorized. F13 native work
continues; this amendment does not declare F01–F15 complete.

## Measured constraint

The completed independent Windows/Linux engine checkpoints pass 10,404/10,438
events with 57/53 skips and no failures. Coverage is 94.2271% / 94.3183%.
Prepare needs another 124/120 statements for its own 95%; queue needs 96 on
each OS. Every other engine package meets 95%. CLI module coverage is
96.6163% / 95.8702%, but pathutil remains 26/29 on both OSes and Linux daemon
448/496. Exact inventories and immutable source hashes are in the
[results](issue173-completion-baseline-results-2026-12-08.md).

The completed 69/65-event ordinary feedback and subsequent 17/17-event F08
feedback retain original assertions and require no product correction. Focused
profiles are not combined with complete profiles. Additional F08 test files
postdate those complete checkpoints; the product inputs are unchanged.

The largest residual file is disposal journal: 109 statements / 213 source-range
lines on each OS. Its three persisted consumer reasons are not produced by
current normal writers. Native filesystem controls already cover real Windows
sharing and Linux permissions. Distinct marker write/sync/close/publication,
settings close and state-marker failures need a capability beyond the three
providers explicitly authorized by F. Compiled Windows-only branches dominate
Linux daemon's residual. These are boundary decisions, not another small
guard-only test batch.

## Recommended changes

### R: constructed consumer fixtures, without new producers

Reuse only the guarded consumer-fixture approach and RF01–RF03 already approved
for #174 in `issue174-consumer-fixture-proposal-2026-11-24.md`:

- Start with actual current SQLite initialization and normal writers for every
  available job/binding/clone/session/invocation part.
- Explicitly construct only missing retained transitions for `cache_selected`,
  `proven_nonstart`, `unknown_discard`. Keep foreign keys, CHECK constraints and
  triggers active. Record SQL, construction order and schema/input digests.
- Label each history **constructed consumer state**. Require a passing control,
  independent peers and complete before/after inventories including sequences.
  Preserve every reused assertion and actual COMMIT/lost-reply/readback cut.
- Test only current consumers. No schema change, producer, dispatcher, replay,
  physical-absence invention or positive-authority backfill is authorized.
  A rejected construction stays an unresolved prerequisite.

RF01 covers exact cache target/selection identity, temporal/reference tuples,
safe discharge refusals and original disposal authority. RF02 covers exact
never-started attempt/anchor and started/completed/foreign refusal. RF03 covers
unknown-effect policy, stop/inspection links, pending tail evidence and
transaction settlement. Include their existing read, semantic-field,
cancellation and transaction refusal matrices as one finite family.

This changes the F programme's explicit normal-producer-only fixture limit.
The deferred producer ownership documented in #174 is #170 (recovery) and #171
(cache selection/transfer). No claim about their current remote issue status
is made here. C-level SP17/SP20 continuation and unavailable discharged/closed
histories remain open. Component tests do not satisfy their native acceptance.

### O: immutable IO for owned artifacts

Reuse the narrow design and OA01–OA07 from #174's
`issue174-owned-artifact-io-proposal-2026-11-25.md`, adapted to #173:

1. Keep fileops.Ops/Native and existing provider handles unchanged. Add one
   private immutable `ownedArtifactIO` pair to prepare: Ops plus a marker facet
   with exclusive pending-file Write/Sync/Close, platform owner publication and
   directory sync. Nil selects Native; no client/config/env selector exists.
2. Select/cache under the existing projection mutex; release it before SQLite
   or filesystem calls. Validate even cached roots outside that mutex. Owners,
   jobs, copies and cleanup closures retain their original selected pair.
3. Use Ops for owned namespace traversal, creation, marker reads and exact
   cleanup. Keep native link/reparse predicates and platform publication rules.
   Source collection, CAS provider capabilities, StateFS and PGDATA/runtime
   ownership remain separate. Do not overwrite provider-selected Ops.
4. Route existing worker helper removal and local state-build marker operations
   through that pair. Add effectiveconfig's immutable Ops-aware factory while
   retaining current functions/Native defaults and protected file formats.
5. After marker publication require directory sync. A marked reopen validates
   marker/SQLite authority and repeats directory sync before exposing a handle;
   it does not rewrite the marker or retry business SQL. Windows retains its
   existing write-through publication and directory-sync no-op contract.

The private marker interfaces are fixed to the existing platform operations:

```go
type ownedArtifactIO struct {
    ops fileops.Ops
    marker projectionMarkerIO
}
type projectionPendingFile interface {
    Write([]byte) (int, error)
    Sync() error
    Close() error
}
type projectionMarkerIO interface {
    CreatePending(path string) (projectionPendingFile, error)
    PublishOwner(pending, owner string) error
    SyncDirectory(path string) error
}
```

The effectiveconfig factory retains one Ops reference and provides the existing
CreateProtected/CreatePlannedProtected/OpenPlannedProtected signatures as
methods; returned ProtectedConfig keeps that reference through Close.

Preserve #173 PublishView/ExpectedDigest, exact closure witnesses, revision-1
binding, retained source roles and compound identity. Port only required IO
changes, not #174 files wholesale. No wire, CLI, persisted schema or new
cleanup authority changes. Dependencies/handles remain in memory.

Finite OA families: OA01 immutable/default/concurrent selection and unlocked
validation; OA02 exact pending/owner bytes, reached write/sync/close/publication
refusals/lost replies and marked reopen; OA03 confined creation/collision/partial
handle; OA04 complete validation before deletion; OA05 exact failed removal and
continuation preserving siblings/CAS; OA06 factory/protected-settings lifetime
and connected refusals; OA07 helper cleanup/state-marker connected refusals.
Use real native positive controls and forwarding faults; never fabricate native
absence, FileInfo, successful Close or dropped old checks.

### P: compile only the applicable platform behavior

- Pathutil: preserve common normalization and move normalized equality into
  Windows/non-Windows files (EqualFold/exact). Remove **only** the unreachable
  `if cleaned == "" { return cleaned }` after filepath.Clean. Go 1.25.5 Clean
  returns `.` for an empty result; its source explicitly appends `.` when
  out.w is zero. Keep the parent-fallback guard and every other validation.
- Daemon: extract Windows attach/retry bodies into Windows files. Common mount
  normalization/start/verification stays common. Use private platform helpers
  for start-failure recovery and wrong-fstype recovery; non-Windows helpers
  preserve the original no-attach result. Preserve exact commands/context,
  transient-error handling, first/read-retry diagnostics and mount logs.
  Moving only a boolean predicate would leave the unreachable body compiled
  and does not implement this plan.

Private daemon helpers have explicit outcomes: start-failure recovery returns
`(continueVerification bool, unitErr error)`; wrong-fstype recovery returns an
error. Pass the already normalized unit/store/fstype values and original context.
Windows can continue verification after an unsuccessful post-attach unit start,
preserving the unit error for combined diagnostics. Non-Windows start recovery
returns false and the original error. Keep first findmnt errors distinct from
retry findmnt errors. Helpers retain existing command collaborators; they do
not add a new injection surface.

P01 reuses existing SameLocalPath/CanonicalizeBoundaryPath controls unchanged,
including empty-to-dot versus absent-path identity. P02 reuses the full existing
Windows WSL mount/attach/retry/refusal matrix unchanged. P03 adds non-Windows
start/mismatch refusal controls through existing command collaborators: original
cause/diagnostics and zero host attach calls. No new mutable global or product
test seam is introduced.

The one additional dead-guard removal requires explicit approval; it is outside
the three marshal deletions authorized by F. Platform organization preserves
behavior rather than merging OS coverage profiles.

## Retained programme and execution

Continue existing F06/F08/F11 requirements for original #173 selection/capture:
defaults/CLI precedence and malformed operands; captured declaration/settings
coupling and confinement; supported graph grammar, witnesses and CAS-only
restore; reached provider publication/read/materialization refusals; coherent
overlapping/repeated/multiple-volume coordinates without ancestor broadening.
Use existing capabilities and real caller/consumer contracts. Do not introduce
private invalid values solely to hit defensive lines. No additional removal or
source-filesystem/panic boundary is included in this amendment.

After approval: record the decision; reconcile architecture/README descriptions;
build the approved R/O/P tests before product changes; implement only these
boundaries; run affected suites and complete independent OS measurements.
Continue F13 with pinned images/JDBC and full workloads, then F15 evidence and
requirements mapping. Previously successful native commands retain their exact
test inventories; a product change needs appropriate native requalification.
No percentage gain is promised or inferred from another branch. If the finite
programme still cannot meet 95%, report the entire measured remainder once,
with requirements/reachability, instead of requesting per-row approvals.

Alternatives: wait for actual deferred producers while retaining open coverage;
or import the entire #174 stack including panic infrastructure. The recommendation
is the narrower R/O/P amendment. Lowering minima, deleting missing-producer
consumers or substituting component fixtures for native continuation is not
proposed. Roadmap/PR readiness still requires the applicable gates and explicit
resolution of cross-delivery obligations.

Review pass 1 corrected consumer producer attribution (#170 and #171), retained
provider capability isolation and scoped out panic infrastructure. Pass 2
checked marker reopen sync, mutex/handle lifetime, platform error equivalence,
existing assertions, the exact single removal and native/deferred-history
limitations. No known P0–P2 remains in this bounded design/test amendment;
implementation feasibility and measured coverage remain to be verified.


The user approved the exact additional UC01–UC19 cleanup on 2026-12-10.
The [decision record](../adr/2026-12-10-issue173-closed-contract-cleanup.md)
supersedes only the exhaustive removal limit; all tests, scope boundaries and
qualification gates remain in force.
