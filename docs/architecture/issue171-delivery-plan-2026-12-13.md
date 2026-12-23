# State protection (#171)

Extract from the approved plan of 13 December 2026. This document covers part A. Selected state handoff belongs to B and interrupted job continuation to C.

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

### C. Capacity rule shared by A and C

At `metadata_commit`, check available space before further SQL or instance creation. Protect committed states. The check reserves no space. Read each setting once per check. On a read failure stop further work and retain the published result.
