# Issue #173: bounded coverage dependencies and platform organization

Each decision below was approved by the user on 2026-12-08, Asia/Novosibirsk;
exact message time is unavailable. GitHub participant: @evilguest (41718235).
Agent: Codex / GPT-6. Scope: the approved
[R/O/P amendment](../architecture/issue173-coverage-boundary-amendment-2026-12-08.md).

## R: guarded constructed consumer state

- Question: how to qualify existing consumers without their deferred producers?
- Alternatives: wait for #170/#171; import producers; construct only missing
  retained transitions under current schema guards.
- Decision: RF01–RF03 and their read/semantic/cancellation/transaction matrices
  use explicit constructed consumer state, normal builders where available,
  passing controls and full independent inventories including sequences.
- Rationale: this tests current consumers without manufacturing native absence,
  successful transfer/release histories or recovery authority. Deferred native
  continuation and unavailable discharged/closed histories remain prerequisites.

## O: immutable owned artifact IO

- Question: how to qualify owned marker/settings/helper failure boundaries?
- Alternatives: native-only failures; mutable global hooks; an immutable private
  Ops/marker pair with an Ops-aware effectiveconfig factory.
- Decision: use the pair and OA01–OA07, select under the existing mutex and do
  IO outside it; handles retain their selected pair. Marked reopen revalidates
  authority and repeats directory sync. Existing public wrappers retain Native.
- Rationale: reached forwarding faults preserve real filesystem controls and
  cleanup ownership. Source collection/CAS providers/StateFS/runtime stay separate;
  #173 PublishView, witnesses, binding and compound identity remain unchanged.

## P: platform compilation and one unreachable guard

- Question: how to measure only applicable OS behavior without profile union?
- Alternatives: retain compiled opposite-platform bodies; runtime test switches;
  platform files preserving existing commands and diagnostics.
- Decision: platform-specific normalized equality and daemon recovery helpers,
  existing P01/P02 controls plus P03 non-Windows refusals; delete only the
  empty-result guard immediately after filepath.Clean, whose result cannot be empty.
- Rationale: preserve platform behavior and real collaborators; no new mutable
  seam and no removal of remaining validation.

These decisions supersede only the normal-producer-only and three-provider
limits of the December 8 completion programme, and its exhaustive removal list
only for the single named guard. All earlier source identity, API, schema,
native acceptance and separate-delivery decisions remain in force.


The exhaustive removal restriction is superseded only for UC01–UC19 by the
[December 10 cleanup decision](2026-12-10-issue173-closed-contract-cleanup.md).
All other decisions above remain valid.
