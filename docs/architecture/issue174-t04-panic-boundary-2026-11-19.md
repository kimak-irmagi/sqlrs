# #174 T04: driver panic ownership boundary

Status: on 2026-11-19 the user selected disposition 2: expand #174 and first
design/approve the shared boundary. The [architecture proposal](issue174-sqlite-driver-panic-boundary-2026-11-19.md)
was accepted with the independent first-panic record on 2026-11-20.
BP01–BP20 were approved on 2026-11-24. Implementation and qualification are in
progress; the protected T04 passes the focused Windows run with its assertions
unchanged. No test exclusion applied. Original unprotected timeout evidence is
retained; complete engine/native qualification is still required.

The approved [programme](issue174-coverage-program-2026-11-18.md), T04, requires
exceptional connection ownership while explicitly retaining the #172 boundary.
[Issue #172](https://github.com/kimak-irmagi/sqlrs/issues/172) remains open and
owns expanded SQLite infrastructure qualification. The older connection design
documents named by that issue are absent from this checkout.

The new `TestIssue174FinalizationPanicOwnership` uses actual current planning
history and a forwarding caller-owned driver. Its first case panics while
`acquireFinalization` reads `PRAGMA foreign_keys`. Go's `database/sql.queryDC`
unlocks the driver mutex but does not release the borrowed `sql.Conn` read lock
on this exceptional exit. The queue's `cleanupPanic -> retire -> Conn.Raw`
attempts to discard the borrower; `Conn.close` waits for the unreleased lock.
The test hits its one-minute timeout before the work/rollback cases execute.
Those later cases are therefore unqualified, not additional proven defects.

Reproduction, from `backend/local-engine-go`:

```powershell
go test ./internal/prepare/queue -run '^TestIssue174FinalizationPanicOwnership$' -count=1 -timeout=1m -json
```

Raw evidence is retained in
`backend/local-engine-go/coverage/issue174-finalization-panic-red.{jsonl,stderr,exit}`.
The panic is deliberately injected into the driver; this does not demonstrate
that the pinned native SQLite driver panics during ordinary PRAGMA reads.
Earlier frozen green campaigns predate this test and remain historical results.
Current full-suite acceptance cannot be claimed with this unresolved regression.

Two concrete dispositions:

1. Keep the driver-panic regression as an explicit #172-dependent requirement,
   retaining its failing reproduction. Continue #174's independent work and
   qualify T04's application callback panics separately. A separately invoked
   dependency suite would keep the driver regression visible without claiming
   it passed. Moving it out of the default suite requires explicit user approval;
   no such move has been made.
2. Expand #174 to design a driver panic containment boundary, preserving original
   panic identity after database/sql releases its locks, and defining physical
   retirement for query/transaction/cleanup failures. This changes shared SQLite
   infrastructure and needs architecture/test review under AGENTS.md §§1–2;
   do not implement a queue-only unsafe unlock, timeout goroutine or replay.

The original recommendation was disposition 1; the user explicitly chose 2.
Neither choice permits dropping assertions, marking the regression successful,
or concealing it in the final quality report. Independent P/J/S01 work continues.
