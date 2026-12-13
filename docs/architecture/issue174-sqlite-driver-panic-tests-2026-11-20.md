# #174: SQLite driver panic boundary test plan

Status: BP01–BP20 accepted on 2026-11-24, Asia/Bangkok. The plan was drafted on
2026-11-20, Asia/Novosibirsk. The [architecture](issue174-sqlite-driver-panic-boundary-2026-11-19.md)
and independent first-panic record are accepted. Implementation and the declared
platform commands passed for the 2026-11-24 ctx-complete snapshot; overall
coverage acceptance remains open. This is one finite programme, not separate
approvals for each row or platform run.
Revision/re-review: 2026-11-23, Asia/Bangkok. Both P2 findings from the test-plan
review are corrected below. BP01–BP20, including these corrections, were approved
on 2026-11-24, Asia/Bangkok (reply: «да»). Test construction is authorized.

## Fixtures and independent oracles

Use real pinned SQLite with per-test forwarding connectors/objects that inject
one named failure before or after a native operation. Keep counters for physical
open/close, business execution, rollback, metadata access and event ordering.
Use a separate SQLite peer to inspect committed data and complete relevant
queue inventories; do not certify effects from the interrupted borrower.
Small synthetic driver objects are allowed only for optional-interface shapes,
partial-handle return contracts and metadata behavior unavailable in the pinned
driver. They do not replace real-SQLite transaction/ownership tests.

Each business-panic injection must prove: no panic escapes the active SQL frame,
the operation executes at most once, no partial result is returned, the driver
error does not match ErrBadConn/ErrSkip, and any actually acquired physical
connection is quarantined with exactly one physical Close attempt. Owner tests
additionally prove original panic identity after the applicable cleanup paths,
zero InUse, and a new configured connection for the next independent request.
Resource assertions depend on the observed ownership and completion:

- With returned handles and confirmed successful cleanup, independently verify
  that the owned transaction/rows are no longer live. A Close attempt or a normal
  return containing an error alone is not evidence of successful native cleanup.
- If physical Close panics, require Attempted=true, Completed=false, quarantine,
  no second native Close attempt and no pool reuse. Do not assert native resource
  absence or transaction cleanliness. Exercise panic both before and after the
  fixture's real native Close; both observations remain unconfirmed to product.
- If panic precedes handle return, assert that the adapter neither invents a
  close target nor claims absence of hidden allocations. Physical close/child
  release counts apply only to handles actually transferred to the adapter;
  an Open/Connect panic without a returned handle requires no invented Close.

Unknown commit outcomes are checked independently and never replayed. Neither
zero InUse nor removal from SQL's pool proves successful physical resource release.

## Final list: BP01–BP20

Each row is one requirement family; its explicitly enumerated modes are table
subtests. Counts of resulting subtests are not coverage or acceptance claims.

| ID | New tests and required observations |
| --- | --- |
| BP01 | Factory acquisition: source Driver/Connector validation failure; Open/Connect panic before handle; real handle plus ordinary error; configuration Exec/Query/row-read/close panic. Refuse publication, preserve acquisition panic identity at finalization, close only actually owned handles, and do not invent cleanup for hidden allocations. |
| BP02 | Connection forwarding: Prepare/PrepareContext, Begin/BeginTx, ExecContext, QueryContext and Ping panic before native work; effectful Exec panic after native work. Ordinary success/error/cancellation controls preserve arguments, context and transaction options. No duplicate effect or retry. |
| BP03 | Pinned interface inventory, including sqlite_go18.go: connection context methods and legacy Prepare/Begin; statement legacy and context Exec/Query; rows' five column-type interfaces. Preserve supported behavior and SQL defaults for absent optional interfaces. Unsupported injected connection is refused with exact cleanup. No added SessionResetter; Validator is only local quarantine. |
| BP04 | Statement Prepare/NumInput/Exec/ExecContext/Query/QueryContext/Close panic; cached NumInput prevents later native access. No returned statement/rows on failure; exact child cleanup and shared physical quarantine. Ordinary statement success and cancellation remain compatible. |
| BP05 | Rows Columns/Next/Close panic before output and after a partial native row. Drop the partial row, preserve Rows.Err/Scan failure, close exactly the returned object, and quarantine its parent. Exercise explicit and SQL automatic close. |
| BP06 | Each supported column metadata method panics during initial capture and post-Next refresh. Real mixed-type SQLite expressions verify fresh ScanType/type-name/length across rows; nullable/precision defaults remain compatible. Later SQL metadata reads perform no native calls. |
| BP07 | Optional result sets using a synthetic forwarding rows fixture: EOF/HasNextResultSet/NextResultSet success, no-next-set and panic; columns refresh for each new set. A pinned driver without that interface retains the normal single-set behavior. |
| BP08 | Result LastInsertId/RowsAffected success, distinct ordinary per-method errors and panic in either eager read. Metadata is captured once before pool release, later calls are immutable and perform no native work; a metadata panic after committed Exec reports interruption without replaying the effect. |
| BP09 | Returned connection/statement/rows handle together with an ordinary error: cleanup owns that exact handle once. Secondary Close panic or ErrBadConn cannot make the interruption response retryable or replace the earlier primary cause. Nil/partial values never leak as success. |
| BP10 | Quarantine across parent and existing children: after the first panic, Exec/Query/Prepare/Begin/Ping/Commit do not reach native code; existing rollback and child/physical Close remain available once. Validator does no native I/O, stays false after record consumption, and SQL never lends that owner again. |
| BP11 | Fault observer ownership: acquire before SQL, independent state without native I/O, duplicate active lease refused, safe snapshots survive retirement, first value survives domain-error replacement, secondary records cannot replace it, take-once/repeated-take and cleared payloads. Ordinary APIs without a lease return safe errors without rethrow or retained raw payload after close. |
| BP12 | Real finalization readers: panic under loadFinalization and failureOwnerReadError redaction; retain both error sanitization and identical delayed panic. Add cancellation after capture and a work callback that suppresses the returned error: neither can authorize commit/settlement or lose the primary panic. |
| BP13 | Precedence: application panic plus rollback panic; ordinary work error plus deferred rows/statement Close panic; business driver panic plus rollback/Close panic; ordinary cancellation plus cleanup panic. Preserve the earlier primary cause, attempt every remaining cleanup stage, and expose only safe secondary classification. |
| BP14 | Transactions: Begin panic, rollback panic before/after real rollback, Commit panic before/after real commit. No rollback/commit replay or settlement on tainted ownership. Independent peer distinguishes the real committed/not-committed effect without converting unknown response into automatic retry. |
| BP15 | Established successful commit followed by statement cleanup inside SQL Commit, borrower release or physical Close panic: preserve success and exactly one business effect; record cleanup health separately. Compare with native Commit panic, which must remain unknown. |
| BP16 | Physical close observation: panic before and after the fixture's real native Close, through SQL-facing guard, yields Attempted=true, Completed=false in both cases. Repeated/concurrent closes never call native Close twice; quarantine and pool exclusion do not claim native resource absence. Existing bare observedConn behavior remains unchanged. Fault and close snapshots never expose native execution authority or panic payload. |
| BP17 | Callback/observer lifetime: channel barriers order cancellation rollback, observer finish and retirement; no early payload consumption or deadlock while another callback must finish. A blocked callback is observed as incomplete until explicitly released, without sleeping to infer ordering. Healthy sequential borrowers have separate leases and no stale record. |
| BP18 | Privacy and retry signals: panic values with distinctive secrets and hostile Error/String methods; format errors/snapshots and capture diagnostics/events. No panic-value formatting, raw SQL/arguments/credentials or payload reference is exposed. Secondary diagnostic/reporting failures preserve primary cause and truthful close status. Add the exact adversarial matrix and normal-return controls below. |
| BP19 | Production integration: shared sqliteconn.Open, standalone store/sqlite.Open and private in-memory expected Runtime v2 catalog all use protected paths. Verify initial/replacement configuration, single shared pool, fail-fast locks, path/schema/manifest compatibility. New(db) remains caller-owned; separately supplied protected connector is supported and arbitrary existing pools are not claimed protected. |
| BP20 | Preserve T04 TestIssue174FinalizationPanicOwnership: acquisition/work/rollback cases with original panic identity, one physical close, zero InUse, exactly one rollback where applicable, unchanged complete peer inventory and opened=2 on the next request. Only route its existing connector through ProtectConnector; no assertion or scenario changes. Preserve the original unprotected reproduction and timeout evidence. |

### BP18: exact retry-signal matrix

Test four panic values: driver.ErrBadConn, driver.ErrSkip, and one distinct
error wrapping each sentinel. Cross these with two paths: connection ExecContext
through sql.DB and prepared-statement ExecContext through sql.Stmt. In each of
these eight cases the fixture first commits a real SQLite increment, then panics
with that exact value. Observe the result through database/sql, not just by
calling the protected driver object directly:

- A peer reads exactly one committed increment; native execution counters are
  exactly one. SQL does not retry the operation or execute a fallback statement.
- The returned interruption error satisfies neither errors.Is(err, ErrBadConn)
  nor errors.Is(err, ErrSkip), including after secondary cleanup. Panic values
  remain private. An owner-lease control consumes the identical original value
  once after cleanup, without making the physical connection eligible again.
- A following independent request may get a replacement, but cannot silently
  repeat the previous increment. Its distinct effect is checked separately.

Add normal-return controls: ErrSkip returned before native work retains SQL's
legitimate prepare fallback, with one real effect; ErrBadConn returned before
native work retains SQL's permitted reconnection/retry, with one real effect on
a configured replacement. These controls distinguish returned driver signals
from identical values captured as panic, without weakening no-replay assertions.

## Review, execution and acceptance

The draft review checked every protected object, eager metadata and dynamic
refresh, error translation, hidden SQL cleanup, acquisition before lease,
payload lifetime, callback ordering, retry eligibility and all three factories.
The final list includes the P1 review counterexample and its precedence controls.
The 2026-11-23 re-review corrected two P2 findings: unconditional native resource
absence assertions, and missing explicit panic values matching SQL retry signals.
It checked the before/after Close distinction and all eight BP18 adversarial
paths plus normal-return controls against the accepted architecture. No known
P0–P2 issue remains in the revised plan. Passing still requires execution.

After approval, review existing connector/close/finalization tests for
contradictions. Legacy bare-observer tests and caller-owned New(db) are explicit
compatibility controls, not candidates for weakening. Stop for a user decision
if an actual assertion conflict remains. BP20's sole fixture-wiring adaptation
is already described in the accepted architecture; this plan adds no other
permission to change existing test expectations.

The 2026-11-24 contradiction review retained the bare newConnector/observedConn
contracts, including their absence of Validator. Protection is an outer layer
on production Open and explicit external connectors; generic external connectors
retain SQL defaults for missing optional context methods. Unsupported injected
reset/validation/value-conversion interfaces are refused rather than silently
discarded. BP20 changed only connector wiring/imports, with all assertions intact.
Existing caller-owned constructors still accept unprotected pools. No assertion
conflict requiring a user choice was found in this review.

Build tests first and retain meaningful red evidence; then implement. Run the
new families and existing affected packages on Windows and Linux, followed by
the complete engine suite on each OS against captured matching source bytes.
Run the race detector for synchronized observer/close/callback families on a
supported host. Record toolchain, native prerequisite availability, command,
source identity, pass/fail/skip totals and detailed per-line coverage. Maintain
separate OS/command/native profiles; do not combine them into a synthetic result.
Requalify previously required native success paths after shared product changes.

Acceptance requires no regression/hang, the independent data/ownership oracles,
and the programme's minimum 95% coverage (target 100%). These families do not
claim to close the remaining queue/S01 coverage or CN05.1/#173 dependency. Keep
frozen evidence unchanged and preserve fatal/Goexit/non-returning native calls
as explicit limits; a timed-out native call is never a successful cleanup.

Implementation inventory and qualification checkpoints are recorded in the
[BP results](issue174-panic-boundary-results-2026-11-24.md). That report separates
completed commands from pending checks and overall programme acceptance.
