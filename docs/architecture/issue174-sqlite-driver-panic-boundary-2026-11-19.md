# #174: SQLite driver panic boundary

Status: architecture accepted on 2026-11-20 (Asia/Novosibirsk), following review
and approval of the independent first-panic record correction. This includes
the integration/compatibility scope below. BP01–BP20 were separately approved
on 2026-11-24; implementation and declared platform checks passed for the
ctx-complete snapshot. Overall coverage acceptance remains open.
The [T04 reproduction](issue174-t04-panic-boundary-2026-11-19.md) stays intact.

## Problem and delivery scope

The recorded Go 1.25.5 driver panic during a finalization PRAGMA read escapes
before database/sql releases the borrowed connection. Retirement then waits on
that same borrower. Recovering only around queue code is too late.

Put containment between database/sql and every driver object it receives.
Use it for the shared managed-file factory and an explicit connector adapter
for caller-owned factories. Keep the pinned modernc.org/sqlite v1.29.0, shared
single-connection pool, fail-fast locking and existing schema. No CLI syntax,
OpenAPI, configuration, environment mode or persistent data changes are involved.
This is one bounded #174 exception to the former #172 scope restriction;
migration, catalog caching and the rest of #172 remain separate.

The design is based on the reproduced local Go 1.25.5 source and the pinned
[database/sql source](https://github.com/golang/go/blob/go1.25.5/src/database/sql/sql.go).
The [driver contract](https://pkg.go.dev/database/sql/driver@go1.25.5#ErrBadConn)
allows retry after ErrBadConn and forbids that signal when an effect may have
occurred. Therefore an interrupted effectful call must return a distinct error.
Implementation must retain toolchain-specific evidence rather than assume that
an unversioned latest Go implementation has identical locking behavior.

## Interaction flow

1. A factory obtains one native connection. Before its configuration calls, the
   managed factory attaches close observation and panic protection. Configure
   and verify each replacement before database/sql receives it.
2. database/sql invokes a protected connection, transaction, statement, rows or
   result. The adapter calls the native operation once. Normal return values,
   ordinary errors and cancellation retain their contracts.
3. If native code panics, the adapter captures its original recovered value,
   marks the physical owner interrupted and returns an opaque interruption error.
   No driver panic crosses the active database/sql frame. That frame can finish
   its normal error path and release its locks.
4. The existing owning operation receives the error. It closes outstanding rows
   and statements, attempts its live transaction rollback once, then retires the
   exact borrower. No further business SQL or settlement read is allowed on an
   interrupted connection. Close completion never certifies transaction outcome.
5. Queue finalization rethrows a primary driver panic only after SQL cleanup and
   borrower retirement finish. Plain store/queue operations without this explicit
   panic-owner contract return the opaque error through their existing error
   path, including existing safe domain-error translation. An interrupted
   business operation receives no success or automatic replay permission.
6. A fresh independent operation may open a configured replacement. It must
   inspect committed business authority normally; replacement is not a retry of
   the interrupted statement, transaction or request.

There is no goroutine racing a stuck driver, forced unlock, unsafe database/sql
access, SQL-text exception for cleanup or retry of business work. Native calls
that never return remain a prerequisite/operational failure, not a completed
cleanup. Runtime fatal errors and runtime.Goexit are outside recover's contract.

## Internal structure and ownership

All new types stay in `internal/sqliteconn`; there is no deployment unit.

| Unit | Responsibility and owned data |
| --- | --- |
| `panic_boundary.go` | Proposed `ProtectConnector(source driver.Connector) (driver.Connector, error)`, safe interruption classification, private panic ticket and per-physical-owner interrupted state. The connector owns its source reference, not a pool or job. |
| `protected_conn.go` | Connection/transaction forwarding, configuration handoff, quarantine and safe physical close. One state is shared by its child objects. |
| `protected_rows.go` | Guard row reads/close/result-set changes; cache metadata before handing it to SQL. |
| `protected_stmt.go` | Guard prepare, execution, query and close; cache NumInput before statement handoff. |
| `protected_result.go` | Cache result metadata under the original execution boundary; later Result methods use immutable cached values/errors only. |
| Existing `connector.go`, `close_observation.go` | Production wiring, configured replacement and independent close observations. Existing raw observation behavior remains available for its current tests. |
| Existing queue `finalization_connection.go` | Recognize interruption, skip settlement on tainted ownership, finish all cleanup paths and preserve primary failure/panic precedence. Own the SQL borrower until this completes. |

Proposed error name: `ErrDriverInterrupted`; an accompanying typed error exposes
only fixed phase metadata and a safe classification through Error/formatting.
Normal operation errors contain no panic payload. An independent synchronized
first-panic record belongs to the physical connection and its protected children.
It does not unwrap or format the panic value, even when that value implements
error/Stringer. An owner-only helper consumes the record for delayed rethrow.
No ticket, raw SQL, argument, credential or panic value is
persisted, emitted as an event, or included in close diagnostics. No global
fault registry, panic hook or mutable driver registration is introduced.

### Independent first-panic record (accepted review correction)

loadFinalization and failureOwnerReadError intentionally replace driver errors
with safe domain errors. Rethrow must not depend on errors.As/Unwrap reaching a
ticket. Preserve those redaction paths and use an independent observer:

- The protected physical connection owns one synchronized fault record shared
  by its children. The first panic fixes its original value, driver phase and
  business/cleanup classification. Later panics retain only bounded safe
  classifications. Consuming the record never clears the interrupted flag.
- Proposed `ObserveFault(*sql.Conn)` obtains an opaque owner lease through Raw,
  without native I/O, alongside ObserveClose and before configuration checks or
  transaction work. Permit one lease per exclusive SQL borrower. It exposes no
  native handle, execution, close or retry authority. Snapshots are safe metadata;
  raw-value consumption belongs only to the finalization-owner helper.
- Check this record after work and before settlement/commit, even when work
  returns nil or a translated error. An interrupted record forbids continuation
  of business work. Rows/statement Close, rollback and physical Close are cleanup
  phases, including when SQL invokes them internally. The owner also marks its
  cleanup boundary before cleanup. An ordinary work error followed by a deferred
  Close panic therefore remains the primary cause.
- A business driver panic outranks its translated domain error and a subsequent
  cancellation. An earlier application panic or ordinary work error outranks a
  cleanup panic. When native Commit succeeds and SQL Commit returns nil despite
  an internal cleanup panic, preserve committed success. Native Commit panic is
  unknown. Neither the final error nor a fault flag alone determines precedence.
  The existing T02/RA05 complete authoritative readback also establishes success
  before read-transaction cleanup, provided the independent interruption record
  is clear. A callback suppressing a read panic cannot establish success. Once
  established, rollback/probe/close interruptions remain cleanup; the owner makes
  this distinction without classifying SQL text in the generic driver adapter.
- Finish cleanup stages independently, retire the borrower and drain its
  in-flight protected callbacks before consuming the record. Never wait while
  holding the record mutex, SQL locks or a lock needed by cleanup. A hung callback
  cannot be certified as finished. Then detach the lease, take the primary value
  once, clear retained payloads and rethrow outside SQL. Secondary-only records
  are cleared without rethrow; repeated consumption yields no payload.
- Without an owner lease, plain APIs return their safe driver/domain error and
  never rethrow. Unclaimed payloads are cleared when protected physical Close
  completes or returns interrupted. An active lease keeps the record through
  retirement until mandatory owner finish/fallback consumes or clears it.
  Close snapshots never contain a payload or reference to its record.
- On healthy return, drain and release the old lease before Conn.Close can
  publish the physical connection to another borrower. A deferred fallback from
  that old owner cannot consume or detach the next borrower's lease. Interrupted
  owners retain their lease through retirement before consuming the fault.
- Before a physical handle/lease exists, Connect/configuration failures need a
  narrow fallback: a private one-shot acquisition ticket in the opaque error.
  acquireFinalization consumes it directly at the factory boundary, before domain
  translation, completes available cleanup, and applies the same precedence.
  A source Connect panic does not manufacture a close target. Ordinary work on
  an acquired connection never relies on error-chain ticket transport.

The subsequent test-plan review must cover a finalization read with deliberate
domain-error translation, cancellation after its panic, deferred cleanup after
an ordinary error, and internal statement cleanup after commit. These are
qualification requirements; their finite test plan requires separate approval.

An interruption returned across a database/sql driver frame must not match
ErrBadConn or ErrSkip anywhere in its error chain, including secondary cleanup
failures. Do not join a raw cleanup ErrBadConn into that response. Keep only its
safe classification there; the owner may aggregate cleanup errors after SQL
has released its locks, outside SQL's automatic retry boundary.

The connection state records interruption atomically; the existing close owner
still serializes one physical Close attempt. A local `driver.Validator` rejects
interrupted owners when SQL returns them to the pool. This intentionally adds
that interface: it is a quarantine signal, not a native cleanliness proof.
It performs no native I/O. No SessionResetter or ErrBadConn-returning business
wrapper is introduced. Healthy behavior remains the pinned interface contract.
For generic injected connectors without context-aware Prepare/Begin, preserve
database/sql's legacy fallback: check cancellation again after successful native
acquisition, close the new statement or roll back the new transaction once, and
return the context error instead of publishing a canceled acquisition.

The existing owner may still use Raw's ErrBadConn discard signal **after**
business work and SQL lock release. This does not return that signal from a
possibly effectful driver call and does not ask SQL to retry that call.

## Complete driver-object boundary

Protect Open/Connect and all supported connection methods, Begin/BeginTx,
transaction Commit/Rollback, prepared statements, rows and results. Merely
catching connection QueryContext leaves the same problem in child objects.
The implementation inventories the pinned interface surface and forwards its
supported optional behavior; it must not silently discard metadata or use
ErrSkip as a panic fallback. An unsupported injected driver is refused before
handoff, with exact cleanup of any returned owned connection.

Methods without an error result need special treatment:

- Read rows Columns and supported column metadata before handing rows to SQL;
  metadata methods return cached values. Refresh dynamic metadata after each
  successful native Next, inside that error-returning boundary, before handing
  that row to SQL: SQLite expression types/lengths can change between rows.
  If native Next returns EOF,
  inspect next-result-set availability inside that error-returning call. Cache
  the answer; refresh metadata inside a successful NextResultSet boundary.
  Preserve unsupported optional metadata's database/sql defaults explicitly.
- Read statement NumInput during protected preparation, before SQL owns it.
- Read Result.RowsAffected/LastInsertId once inside protected execution, before
  the connection can return to the pool. Cache ordinary per-method errors and
  return them only from the corresponding Result method. A panic in either
  metadata call interrupts the execution response: its SQL effect may already
  have happened. This eager metadata work is an intentional pinned-driver
  change and must be qualified; no lazy native Result access after handoff.
- Connector.Driver uses a previously validated/cached driver reference. Factory
  setup failure is returned before pool publication. A source Open/Connect
  panic that never returns a handle cannot establish ownership or prove native
  resource absence; do not invent a close target for hidden source allocations.

On error or panic, discard partial output values. If an error accompanies an
actual returned rows/statement/connection handle, retain exact cleanup ownership
and close that handle once before returning failure. A panic before any handle
is returned cannot transfer that inaccessible handle to the adapter.

After interruption, native access is restricted to existing owned rollback and
rows/statement/connection Close; new Exec, Query, Prepare, Begin, Ping and commit
are refused without native work. A transaction whose Commit was interrupted may
already be done from SQL's perspective: never retry Commit or regain business
authority through Raw. Retire the physical connection and preserve uncertainty.

## Failure precedence and close observation

| Observation | Required result |
| --- | --- |
| Primary driver panic before established committed success | Return through SQL as interruption; finish exact cleanup; finalization rethrows the identical original recovered value. |
| Primary application panic outside a SQL driver frame | Preserve that panic; attempt rollback and retirement independently so rollback failure cannot suppress the close attempt. |
| Cleanup panic after an earlier ordinary failure or panic | Preserve the earlier cause; attach/log only safe secondary classification. Never format or rethrow a secondary value over it. |
| Commit panics, including after a real native commit | Unknown transaction response; no success, no on-connection certification or replay. Independent evidence may show the whole transaction committed. |
| Commit already returned successful, later release/close interrupts | Preserve the established committed result. Record cleanup health separately; do not convert the business effect into failure or replay permission. |
| Native Close panics | CloseSnapshot Attempted=true, Completed=false; fixed interrupted diagnostic. No fabricated successful physical close and no second native Close attempt. |

Place the SQL-facing panic guard outside close observation so the existing
observer still records an interrupted native Close rather than a normal return.
ObserveClose must extract the same independent observer through the guard; it
must not expose the driver object. Managed configuration attaches both layers
before calling native configuration methods. Bare observedConn's existing close
contract is retained; only the protected SQL-facing layer converts panic to error.
Each cleanup stage has its own containment: a secondary rollback failure must
not skip retirement. Close snapshots retain safe classifications, not panic tickets.

## Compatibility and integration limit

The shared production factory opts in automatically. Caller-owned factories opt
in by calling ProtectConnector **before** sql.OpenDB. Existing New(db) signatures
and ordinary caller-owned behavior stay supported. A pre-existing unprotected
`*sql.DB` cannot be retrofitted; no guarantee of driver-panic containment is made
for it. This limit is part of the contract, not a claim that its driver cannot panic.

The current T04 setup injects below an unprotected sql.OpenDB. Proposed integration
routes that same forwarding connector through ProtectConnector, retaining all
three cases and every assertion: original panic identity, one physical close,
zero InUse, no rollback replay, unchanged full peer inventory and a configured
new borrower for the next independent request. This narrowly described fixture
wiring is included in the accepted architecture; apply it only after test-plan
approval, with all assertions unchanged. Do not
claim that a protected factory fixes arbitrary already-created unprotected pools.
Keep the original unprotected reproduction inputs/logs as historical evidence.

Explicit production factory wiring in this proposal is:

| Factory | Proposed connection path |
| --- | --- |
| Shared managed state factory (`sqliteconn.Open`) | Configured/observed/protected connection before pool handoff; preserve one shared pool across services. |
| Standalone `store/sqlite.Open` | Use the same protected SQLite factory before existing initDB; preserve path validation, schema initialization and caller ownership. |
| Private in-memory expected Runtime v2 catalog factory (`runtime_v2_schema.go`) | Use that protected factory for its own temporary connection; preserve catalog contents and lifecycle. |
| Externally supplied connector | Explicit ProtectConnector before sql.OpenDB. |
| Already supplied `New(db)` | Remains caller-owned; cannot retrofit an existing pool. |

The factory rewiring is part of this architecture approval request. It does not
add catalog-cache optimization or migration behavior from #172. The subsequent
test plan must qualify each declared factory and their ordinary compatibility.

## Review and next approval

Design review checked acquisition ownership, SQL lock release, all child
objects, no-error metadata methods, SQL retries, unknown commit outcome, primary
vs secondary failure, close observation, private payload handling and compatibility.
The draft's queue-only recovery, ErrBadConn fallback, lazy native Result metadata,
implicit retrofit assumptions, stale per-row metadata and retryable secondary
error chains were rejected before this version. A subsequent review found a P1:
domain-error translation loses an error-carried panic ticket. The independent
record above is the correction accepted on 2026-11-20, pending qualification.
Implementation exists as of 2026-11-24; complete qualification and overall
coverage acceptance remain open.

The interaction flow, component structure, safe-error/delayed-rethrow contract,
compatibility limit and T04 fixture wiring are accepted. The
[finite test plan](issue174-sqlite-driver-panic-tests-2026-11-20.md) under
AGENTS.md §2 was approved on 2026-11-24; contradiction review is recorded there.
Architecture/README references were checked on acceptance; ADRs 0014/0015 remain
compatible. No tests or product code changed during the design step. Subsequent
implementation follows the approved test list; passing selected tests does not
yet establish full BP/programme acceptance.
