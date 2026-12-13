# #174: owned artifact IO boundary

Status: approved on 2026-11-25, Asia/Bangkok. User decision: approve the boundary,
marked-reopen directory sync and OA01–OA07. Implementation is authorized.
This is a component-boundary extension of the approved finite programme, not a
new three-test coverage iteration. The existing S01 approval is limited to
inputbundle, driverbundle and effectiveconfig and does not authorize this extension.

## Evidence and scope

The complete Windows `continuation-v6` command passes 9116 events, skips 57 and
covers 16409/17567 statements (93.4081%). Its verified source has 756 Go/module
files. Seven further test-only groups pass 114 events on each OS; the integrated
763-file source is undergoing complete qualification. Focused profiles are not
added to that complete percentage and no coverage yield is promised here.

Existing ports now cover helper CAS publication/read/materialization, actual
credential loss, SQLite seal ABORT, StateFS refusal and native Windows sharing
denial. Remaining requirements include adjacent ownership-marker write, file
sync, close, platform publication and directory-sync failures; complete namespace
inspection; exact owned removal; protected-settings close and local state-marker
failures. FileOps currently reaches the three providers only. A whole runtime or
SQLite refusal stops too early to verify these distinct owner boundaries.

This proposal changes only local filesystem dependency selection and normal
ownership-marker reopen durability. It adds no CLI/API/configuration setting,
schema, dispatcher, native verifier or new trusted producer. CAS and database
authority, job/state gates, runtime mounts and PostgreSQL files retain their
current owners. The pending unused capture-helper deletion remains a separate
[proposal](issue174-capture-reconciler-audit-2026-11-25.md), not an assumed change.

## Internal structure and data ownership

Keep `internal/prepare/fileops.Ops` and its Native implementation unchanged.
Add a private `ownedArtifactIO` value in prepare containing an Ops reference and
the following private projection-marker facet:

```go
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

The native facet uses the existing `O_WRONLY|O_CREATE|O_EXCL`, mode 0600, and
existing OS-specific `publishProjectionOwner`/`syncProjectionDirectory` helpers.
It preserves POSIX and Windows publication behavior instead of substituting a
generic rename. It owns no namespace, metadata, secret or environment state.

A PrepareService selects and freezes the pair once, before any owned local
artifact operation. Nil dependencies select Native. There is no public mutable
setter. Tests in the owning package may provide the private pair before first
use. `liquibaseProjectionOwner`, jobs, copies and returned cleanup closures retain
the exact selected pair; another service or later configuration cannot replace
the capability of an existing handle. Select/cache under the existing projection
mutex; never hold it while performing SQLite or filesystem work.

Split `localLiquibaseProjectionOwner` accordingly: under the mutex select/freeze
the pair, validate the root string and select/cache a pure owner value; release
the mutex before any namespace inspection/creation. Every caller, including a
cached-owner caller, validates its selected root outside the mutex before a usable
handle is returned. Concurrent first selection must choose one pair. A failed
validation never exposes an allocated job/copy, and blocked IO for one job must
not retain the service-wide selection mutex. Cached metadata is not proof that
the current filesystem is still valid.

Projection traversal, directory creation, marker reads and owned deletion use
Ops. Pure path calculation, ownership predicates, platform reparse checks and
cryptographic identity generation remain outside it. The caller still validates
the complete subtree before any deletion. Platform preparation of a read-only
file delegates chmod through the same Ops after the existing native predicate.

Normal worker helper-file removal and local state-build marker writes
use the same selected Ops through private helpers. Helper creation by materialization
remains owned by inputbundle Store and its own capability, as do existing CAS
publication/read/materialization; service IO does not replace that capability. Existing helper signatures
used elsewhere retain Native wrappers. Do not route PGDATA/runtime operations or
replace StateFS through this capability. Existing inputbundle/driverbundle Store
objects keep their already selected capabilities; do not silently override them.

In effectiveconfig add an internal-package factory constructed with an Ops
reference. Its CreateProtected/CreatePlannedProtected/OpenPlannedProtected methods
delegate to the existing Ops-aware private implementations. Existing package
functions retain their signatures and Native defaults. PrepareService's owned
configuration calls select this factory; returned ProtectedConfig retains the
same Ops through Close. This exposes the already approved provider capability to
its trusted owner without changing protected file format, paths or credentials.

All selections and handles are in memory. SQLite continues to own durable
admission/cleanup authority; owner.json is only a locator guard. No capability is
serialized or obtained from a request, environment flag or client file.

## Interaction flow and durability

1. Select the immutable capability pair; acquire the existing keyed job gate.
2. Check SQLite allocation authority; inspect/create the confined namespace with
   Ops, preserving all link/reparse and complete-subtree checks.
3. For a new marker, exclusively create owner.pending; write the exact existing
   DTO, sync the file and close it. A failure returns no job/copy authority and
   retains the exact inspectable namespace for the existing retry/cleanup path.
4. Publish using the existing platform operation, then successfully synchronize
   the directory before returning a usable allocation handle.
5. For an already marked namespace, revalidate the exact marker and current
   SQLite authority, then synchronize its directory before returning the handle.
   This explicit bounded correction prevents a retry after a failed directory
   sync from accepting merely visible bytes as confirmed durable ownership.
   It rewrites no marker and repeats no SQL/native business operation.
6. Allocate payloads only after that successful ownership boundary. An allocation
   failure returns the same partial-copy handle when it actually created the copy.
7. Cleanup rechecks SQLite authority and the complete namespace before traversal.
   Failed deletion retains its exact locator; retry observes what remains and
   deletes only that owner. Existing handles retain their original Ops throughout.

There is no new generic retry/reconciliation mechanism. Unknown publication or
sync outcomes are errors on that call; a later explicit OpenJob may establish its
own complete boundary. Native Windows synchronization remains the existing
write-through publication contract, including its directory-sync no-op.

## Approved test families

Every fault fixture first runs a complete real native control. It forwards actual
operations except for one reached refusal or one explicitly recorded lost reply
after a real effect. Failed Close still closes the real handle exactly once.
No successful filesystem/native absence, invented FileInfo, disabled schema
guard, impossible path, entropy failure or changed old assertion is permitted.

| ID | Finite matrix and required observation |
| --- | --- |
| OA01 | Native defaults and explicit selection across two services/owners, concurrent first selection, job/copy handles and cleanup closures; blocked IO retains no selection mutex, failed validation exposes no allocated handle, cached owners still validate the namespace; the original capability survives later independent operations; nil selects Native and no client setting can supply a capability. |
| OA02 | Exclusive marker creation, actual write/sync/close, platform publication and directory sync: refusal before each reached effect, lost reply after actual publication/sync, exact pending/owner bytes retained, no usable handle on failure; explicit reopen revalidates and completes directory sync without rewriting the marker. |
| OA03 | Confined ancestor/job/copies/payload creation and Lstat failures at each reached operation; collision never grants ownership of an existing copy; partial allocation retains its exact newly created locator. |
| OA04 | Marker read, complete job/copy enumeration, WalkDir and per-entry inspection failures; no deletion before complete validation; old marker, payload and sibling inventories unchanged. |
| OA05 | Read-only preparation, payload/copy/job removal failures at each reached cut; exact partial locator retained, successful continuation removes only the intended owner and preserves another copy/CAS; late Close remains idempotent. |
| OA06 | Effectiveconfig factory forwards the selected Ops through creation/open/Close. Connected planning/session/publication/cleanup consumers stop at reached settings IO failures, retain the same protected locator and never expose or regenerate credentials. Reuse S01 provider controls rather than duplicate their grammar cases. |
| OA07 | Connected helper cleanup and local state-build marker refusal through existing worker/psql/StateFS histories; safe nonterminal/terminal classification as appropriate, no later publication, SQL replay or replacement DB. Native/default qualification stays separate and old assertions remain intact. |

## Review and programme boundary

Review covered dependency lifetime and mutex use, complete ownership validation,
partial handles, real Close, OS publication semantics, secrets, CAS isolation and
the missing reopen sync confirmation. The draft was corrected to retain the
original capability on every handle, preserve the platform publication helper,
and explicitly require directory sync on marked reopen. No known P0–P2 design
issue remains in this proposal. These changes are approved for implementation; this review is not an implementation result.

The second review additionally checked the currently combined cache/IO block in
`localLiquibaseProjectionOwner`. The two-phase selection above makes the required
lock ordering explicit and prevents a nested selector lock or exposure of an
unvalidated cached namespace. The prior three-provider ADR remains applicable;
the proposed expansion does not obsolete it.

After the recorded approval, reconcile architecture/README descriptions, build the approved
tests before product code, then run full affected packages and the programme's
complete qualification at its work-package boundary. Recompute per-line residuals
and all module/affected-package thresholds. This extension does not close the
independent queue backlog, RF discharged/closed native histories or CN05.1/#173.
Continue already approved independent work without asking for micro-batch approval.


Implementation and qualified checkpoint: [26 November results](issue174-owned-artifact-results-2026-11-26.md). This implements the approved boundary; the overall coverage programme remains open.
