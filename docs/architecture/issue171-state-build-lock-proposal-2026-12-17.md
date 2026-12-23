# #171: process-owned state build exclusion

Status: SL01–SL05 and the internal lock change were accepted on 2026-12-17;
implementation and qualification remain required.
This is a demonstrated source-level prerequisite of the already required killed
worker scenarios, not a passing native-process result.

## Problem and boundary

`withStateBuildLock` in `internal/prepare/execution.go` creates an `O_EXCL`
token, closes its descriptor, and removes the token only in a deferred function.
Killing the worker after saved quiescence leaves the token without a marker;
the recovery path waits for it until cancellation. A second issue is the busy
path's marker shortcut: it may unlink a live producer's token and return without
executing the callback that rechecks actual committed state. A marker does not
prove metadata publication. Copy mode also puts its lock inside snapshot data,
so replacing a partial snapshot must not erase the lock it is relying on.

A01 corrected the eviction descriptor only. Its approval does not explicitly
cover this separate state-build mechanism. The affected normal managed psql,
Liquibase and known-result recovery consumers must share the same exclusion.
Using a new lock for recovery alone would leave live producers unprotected.

## Selected proposal

Reuse A01's existing Windows `LockFileEx` / Unix `flock` implementation through
a small private `withPersistentFileLock` helper in `internal/prepare`. Eviction
and state build supply distinct persistent files. There is no global build lock:
each image/state retains independent progress. Keep lock order state build,
then eviction, then SQLite. Native work remains outside eviction and SQL.

Use the existing external Btrfs build-lock layout for copy mode too:
`<states>/<stateBuildLockDirName>/<state-id>.lock`. The lock is outside state
bytes, is never copied into a snapshot, and survives state eviction. Opening
does not truncate or rewrite it. Require a regular file, reject a link or a
descriptor/path identity mismatch, and release ownership by closing the handle
or process death. Never steal by age, marker, PID or unlink/recreate.

Always execute the callback after real acquisition; its existing committed
state/readiness checks decide between reuse and capture. A marker grants no
early return. Context-aware contention preserves the holder and file. Ordinary
errors and panic unwind close the descriptor. Empty persistent files remain
one per previously built state; they are not removed during ordinary eviction.
This avoids unsafe file recycling and a global lock that would block A10.

Retain the public/private function signatures used by the current callers.
Keep `withInitLock` and its retry helpers unchanged: they still serve base
initialization and are not dead code. No ready tests need deletion or weakened
expectations. No CLI, API, database schema, native runtime interface or new
deployment unit is introduced.

Existing legacy copy tokens are not permission to erase unknown partial data.
Current-version known checkpoints still require their exact saved owner and
ready-state rules. Concurrent engines using incompatible lock protocols are
not admitted; this is not a rolling mixed-version protocol. Recognizing an old
token does not authorize replay or recovery of unknown work (#170).

## Exact additional tests

| ID | Checks and required platforms |
| --- | --- |
| SL01 | Actual independent process holds the state descriptor; live old holder excludes a contender; orderly close and killed holder release it; original inode/bytes remain. Windows and unprivileged Linux. |
| SL02 | A marker written while the actual descriptor is held grants no entry or unlink. After release the callback runs and checks actual state; marker-only/missing metadata remains unusable. Both platforms. |
| SL03 | Copy and Btrfs lock paths stay outside state data. Actual copy/eviction preserves the persistent descriptor file, and another state proceeds independently. Path checks do not claim native Btrfs success. |
| SL04 | Pre-cancellation, cancelled contention, directory/link/permission refusal, callback error and panic; no stolen ownership or changed foreign bytes. Real platform permission fixtures with independent positive controls. |
| SL05 | Real native psql worker death after saved quiescence before capture, and after actual state publication before terminal settlement. Fresh service uses the same original DB/data and first times, without repeated SQL, a new DB or repeated password application. The ordinary first instance activation may apply its credential once. Two terminal reopens are unchanged. Windows and Linux, reusing the approved native process harness. |

Run the unchanged existing state build, marker, contention, permission, native
and A01/A10 tests too. These additional cases do not replace the rest of the
accepted C/PC families or the coverage minimum.

## Review

Rejected deleting stale tokens by age/PID, using a marker as lock ownership,
locking only recovery, a global lock across native work, putting the persistent
copy lock inside removable snapshot data, and deleting ready tests to fit a new
implementation. Keeping the separate base initializer avoids an unrelated
protocol expansion. No known P0–P2 remains in this bounded design/test proposal.
The user approved the boundary and SL01–SL05 on 2026-12-17 under root AGENTS
§§1–2. SL01–SL04 and unchanged lock regressions passed on both platforms. Both
actual killed-worker SL05 cuts then passed in
`issue171-sl05-and-known-history-windows.jsonl` (173.510 s combined campaign)
and the matching Linux log (92.823 s), including live data after two terminal
reopens. These selected proofs do not close the remaining C08/C11 matrix or
replace final combined-source/race/coverage qualification.
