# State protection (#171)

Extract from the approved plan of 13 December 2026. This document covers parts A and B. Selected state handoff belongs to B and interrupted job continuation to C.

## 4. Interaction and invariants

### A: admission and removal

Use the approved persistent `.evict.lock` descriptor protocol (`LockFileEx` on
Windows; `flock` on supported Unix systems), with context-aware acquisition and
OS release on close/process death. Never steal by age or unlink/recreate a lock
that another process may hold. Reuse platform locking patterns/dependencies.

Under the same exclusion, an admission revalidates metadata, publication marker,
managed seal and execution provenance, and commits its real reference before
returning a hit or releasing the descriptor. Include both common cached-hit
sites, clone-source admission, Liquibase cursor/restore/selection/handoff and
state/instance reference publication. A stale prediction grants no ownership.

Protection is the union of each independently live source/cursor/restore,
selection, published-result and instance owner. Ordinary instance references
exclude automatic eviction through `StateEntry.RefCount`; they do not themselves
create unfinished prepare ownership or prohibit authorized recursive force
retirement. See the [accepted A03 correction](issue171-instance-protection-review-2026-12-13.md). A succeeded `state_execute`
output of a real unfinished prepare job is protected until its own terminal
transition; predictions and plan/explanation jobs add no output pin. Inconsistent
ownership preserves bytes and reports an error. Read failures fail closed.
Use indexed active-job traversal, not a terminal-history scan per candidate.
The current common managed materializer has an existing durable operation source,
without a generic psql attempt/session. Its assigned/running unpublished operation
retains that source until retirement. A real published instance transfers this
lifetime to ordinary state references; an exact retired access tombstone preserves
that discharge after instance-row removal. Do not invent a psql executor or treat
stale completed-instance operation metadata as unfinished work.


Deletion performs final pin, descendant and instance revalidation inside the
same fence. Before destructive backend entry, revoke the exact publication
marker, including the external Btrfs marker. A proved read-only preflight
refusal preserves the entire state; after start, partial deletion retains
unready residuals and reports failure. Never recreate readiness on error.
Delete metadata only after byte removal succeeds. All lookup/explanation,
clone and instance materialization consumers must reject the unready source.
This does not promise atomic rollback of filesystem changes or power-loss
durability. Retrying authorized deletion converges without restoring stale hits.

Lock order remains state-build -> eviction -> SQLite, and job-work -> activation
-> eviction -> SQLite on those paths. No wait for another application lock from
eviction exclusion, recursive acquisition, capacity enforcement under exclusion,
or native Docker/JVM/copy/network work inside it. Native instance retirement is
outside exclusion; final local deletion is inside. Check affected gate orders
against current normal-worker/projection code before integration.

### B: selected cache handoff

B06 includes selected failure after committed handoff but before successor
materialization. An allocated clone without a DB ID and a planned session
without a runner ID can retire only with no attempts, invocations, restores,
capture rows or managed operation. Under continuous job ownership, inspect both
planned runtime names separately and check the canonical clone directory for absence outside SQL
and eviction exclusion. Re-read all owners, then atomically save the existing
`proven_nonstart/session_uninvoked` disposal and release clone/session. Preserve
the outcome, child results and transfer history; reconcile COMMIT against the
complete inventory and exact disposal. Any present or attributed resource
refuses this route. No schema change or working attempt is introduced; this
does not satisfy #170's never-started-attempt prerequisite.

After reopening, a saved failure may use this same narrow retirement under the
job gate with no local runner, before repeating all projection-cleanup guards.
An existing clone directory or unavailable native inspection retains the exact
inventory for repair. This route reads no mutable input or capacity setting.

At startup, read the saved outcome before checking cache capacity. Under the
job's projection lock, recheck the outcome and absence of a local worker.
Only a recorded failure can take this cleanup path. When cleanup cannot be
proved safe, keep the job available for recovery. Idle startup and other
queued work retain their capacity check. The first-launch readers only
classify saved history. They cannot start a database or resume execution.
A recovery diagnostic with its own status is distinct from a terminal error
event even if both timestamps coincide.

1. Establish exact stopped-executor authority from saved facts and real required
   observations; a missing result is not proof of non-start or stop.
2. Under exclusion, validate an independently published exact target and commit
   immutable `SelectLiquibaseCacheTarget` admission. Same tuple retries preserve
   the original time; another target is rejected. An unproved commit forbids
   destructive retirement until exact readback establishes admission.
3. Retire the original DB, parent/captures and host working resources through
   current ordered private/v2 disposal, outside exclusion and SQL transactions.
   Keep durable target protection throughout partial progress or failure.
4. Reacquire exclusion and revalidate. In one transaction close the original
   attempt as discarded, publish the cached task, retire the predecessor,
   create the exact suffix clone/session if necessary and mark selection
   transferred. Final-step transfer has no invented suffix.
5. After an uncertain reply, reconcile the complete committed bundle. Reuse the
   original successor/time; do not choose another donor or allocate another
   successor. After successor progress, read immutable start/source fields,
   rather than requiring it to remain in its initial planned phase.

Failure/cancellation ordering is decided by committed transactions. Outcome
selection freezes new work but does not fabricate a child exit, remove files or
release the selected target. Authorized cleanup retires all original/successor
owners; existing terminal finalization releases an active selection together
with the exact outcome, task/job/event and retention changes. A transferred row
remains transferred. Lost replies preserve the original disposition and times.

The internal queue method `LoadLiquibaseCacheSelectionHistory` returns
a consistent read-only snapshot of selection, original attempt/session/clone,
disposal reference and recorded successor or release-outcome tuple. Validate
immutable cross-row identities. It grants no cleanup/execution capability.
Separate it from active-cleanup validation, which must continue refusing
transferred/released ownership. Historical reading must survive legitimate
successor progress and later target eviction: history does not require the
target bytes to exist or acquire a new pin. Job-history deletion may remove
the snapshot through its existing authorized retention transaction.

RF01 qualification uses real production selection, handoff and terminal writers
under intact schema guards. Check every retained field against independent
literal expectations and read again after two file reopens. Queue observation
doubles prove metadata contracts only; native authority and physical absence
must be qualified separately with real resources. The original RF refusal
matrices remain unchanged.

### C. Capacity rule shared by A and C

At `metadata_commit`, check available space before further SQL or instance creation. Protect committed states. The check reserves no space. Read each setting once per check. On a read failure stop further work and retain the published result.
