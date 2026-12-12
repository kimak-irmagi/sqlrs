# Private container capture access amendment

Status: component design approved on 2026-10-29. The bounded binary-command
implementation and private capture transport consumers were added on 2026-10-30;
the helper/storage cutover remains pending. Public API and storage schema are unchanged. Applies to local-engine planning and reusable-session
capture verification, not to the separate izess platform.

Update 2026-10-29: the corrected [ownership design](liquibase-private-capture-ownership.md)
is now approved and supersedes local-first/permission-only selection for new
planners and sessions. Bounded transport and validation below remain applicable;
do not implement the superseded placement as the new production path. Its schema
and amended tests remain separate approval stages.

## 1. Evidence and unchanged contract

The native search-path D02 check on Ubuntu WSL (engine UID 1000) reaches a real
planner exit 0 with manifest/stdout/stderr files present, mode 0600. The existing
Docker verifier returns an error for which `errors.Is(err, os.ErrPermission)` is
true. The trusted capture helper runs as UID 0 and uses umask 077; the Liquibase
child remains UID 1001. Windows reaches actual application with the same input.
The independent native database reference succeeds. This is a local access
failure, not evidence of failed SQL or missing capture bytes.

Retain the approved requirements: private capture bytes stay inaccessible to
untrusted Liquibase children/other host users; exact executor/invocation,
completion identity, helper digest, byte quotas and hashes must all verify.
Unreadable data is not absence, success, permission to repeat SQL, or permission
to release owners. Known saved planning results keep their metadata-only
recovery route; no container is recreated merely to reread an already saved plan.

## 2. Approved interaction

1. Retain the caller's existing ownership/label checks and the runtime's exact
   name/ID/state checks; do not claim that the file reader verifies all labels.
   Planning requires the exact executor's stopped state and expected exit before
   reading. A reusable session requires the exact live parent before reading,
   then manifest/stream verification, the existing child-idle probe, and another
   exact-live-parent inspection, in that order. Acquired bytes alone are not a
   known result; publication and the next command remain forbidden until all
   checks succeed. This amendment does not require stopping the reusable parent.
2. Attempt the current bounded local regular-file read. Successful reads keep
   their existing semantics; malformed data/hash mismatch is not retried using
   a second source to search for a convenient success.
3. On a genuine permission denial only, read that same engine-defined capture
   artifact through the existing Docker connection using a bounded
   `docker cp <exact-container-id>:<fixed-capture-path> -` archive stream.
   Missing data, wrong identity, symlinks, invalid metadata and other errors
   remain errors, not reasons to broaden lookup or use this fallback.
   Make this decision inside each artifact read, before verifier error wrapping:
   the current session verifier intentionally hides underlying filesystem errors.
   Only a filesystem operation's error satisfying `errors.Is(err, os.ErrPermission)`
   qualifies; a validation rejection or Docker error never does. Discard any
   partial local bytes before the single Docker attempt. Never retry failed
   manifest parsing or hash verification using another source. Successful local
   and fallback reads may coexist, but every stream must match the one validated
   manifest; no unverified partial result escapes the reader.
4. Accept only the one expected regular-file entry. Never extract an archive
   into the host filesystem. Reject links, special/sparse files, unexpected or
   duplicate entries, path traversal, malformed/truncated data and oversize
   content. Validate content against the original completion manifest as before.
5. If the exact container is unavailable or the bounded transport cannot verify
   the artifact, keep recovery_required and existing owners. Do not recreate an
   executor, change capture ownership/permissions, or authorize another command.

Only saved engine-controlled artifact names under the fixed capture root may
be requested. No recipe/client path or arbitrary Docker copy command is exposed.
Read the manifest first; read only its two expected streams, not a whole capture
directory containing unrelated private artifacts. Ordinary Docker contexts,
including their existing local/remote transports, remain supported through the
same configured CLI runner rather than a new direct-daemon connection.

### 2.1 Exact artifact addressing

The allowed basenames are exactly `manifest.complete`, `stdout.complete`, and
`stderr.complete`; they are not arbitrary opaque paths. Planning addresses
`/sqlrs/capture/<basename>`. Session addressing is
`/sqlrs/capture/<InvocationRef>/<basename>`, where InvocationRef passes the
existing step-token validation and equals the saved invocation identity.
The reader is constructed from the verified executor or session/invocation
binding and its engine-controlled capture allocation. The local directory and
container root must refer to that same allocation in the existing launch/mount
description; do not infer a container path by translating a host path or accept
an unrelated local directory. Missing or inconsistent bindings fail closed.
No new general mount-discovery or arbitrary file-reading API is introduced.
Manifest job/attempt/execution/helper identity, and session/task/generation/
runner/invocation identity where applicable, remain mandatory checks.

## 3. Components, limits and ownership

All new infrastructure belongs to `internal/runtime`, shared by planning and
session capture verification, not duplicated in prepare/Liquibase adapters.

- A private capture-file reader separates byte acquisition from existing
  manifest/stream validation. The exported filesystem verification helper
  remains a wrapper using the filesystem reader, without Docker authority.
  Internal types: `captureArtifact` (validated engine filename and content cap),
  `captureFileReader` (context-aware bounded artifact read), and
  `boundedBinaryRunner` (configured Docker command, stdout/stderr caps and
  cancellation). These do not become plugin/client-provided dependencies.
- DockerRuntime constructs the permission-fallback reader after the applicable
  pre-read checks in section 2, not after claiming step completion prematurely.
  The reader carries the exact container ID and the binding in section 2.1;
  post-read session checks remain outside the byte transport.
- The command-runner boundary gains bounded binary stdout acquisition with
  cancellation. The real implementation must terminate/close the producer when
  the cap is exceeded; buffering unbounded output and checking afterward is
  unacceptable. Error/diagnostic text must not include private stream bodies or
  unrestricted Docker stderr output.
  Binary stdout and diagnostic stderr remain separate; the existing text runner's
  `CombinedOutput` is not an admissible implementation. Lack of bounded-runner
  support is an unavailable-transport error, never a reason to use unbounded
  capture or bypass the configured Docker executable/context.
- All fallback commands within one complete-capture read share a 30-second
  deadline, further shortened by the caller's deadline/cancellation. It starts
  at the first fallback command and is not reset per file. Timeout, either pipe's
  overflow, cancellation, or invalid archive terminates the locally launched
  Docker command and closes its pipes; the runner must reap that process and
  bound pipe-drain waiting to at most 5 additional seconds. This does not stop
  the Liquibase runner, signal its child, or prove anything about SQL completion.
  A nonzero command exit invalidates even a seemingly complete archive.
- Archive wire bytes have a finite cap in addition to the content cap (existing
  content quota plus 32768 bytes of archive-header/padding allowance). Manifest
  remains limited to 8192 bytes; stdout/stderr retain their existing per-stream
  limits. Docker stderr is capped at 4096 bytes and never attached verbatim to
  public diagnostics. A truncated/oversize archive or nonzero trailing data is
  rejected. Constants and tar grammar are tested at their exact boundaries.
- Temporary archive and decoded bytes are invocation memory only. No new table,
  field, cache fingerprint, capture protocol revision, public CLI/API option,
  persistent credential or artifact owner is introduced. No host copy directory
  is created. The helper's UID, umask and file modes remain unchanged.

## 4. Alternatives and approval boundary

- World/group-readable captures or chown to the engine UID: rejected proposal;
  this can expose captures, especially when the engine UID equals child UID 1001.
- Require a root engine: rejected proposal; changes deployment privileges and
  avoids rather than implements unprivileged local operation.
- Always use Docker archives: feasible but unnecessary for existing successful
  local reads and risks weakening recovery where the container is gone but
  trusted local bytes and recorded stop evidence remain.
- **Approved:** permission-only bounded transport fallback in the common runtime,
  retaining the existing verifier and local-read behavior.

This component/internal-interface amendment was approved on 2026-10-29.
Separately present its new test matrix and any
contradicting old tests. Broader retries, isolation and remote-platform work are
not authorized by this amendment. Full #89 performance gates still apply; no
speed claim is made for additional Docker reads.

## 5. Performance and re-review boundary

For an unprivileged Linux engine with root-owned 0600 captures, fallback is the
expected normal path, not a rare exception: one verification performs up to
three extra Docker commands. Do not remember a filesystem permission failure
globally or cache verified bytes across invocations. Saved results retain their
metadata-only recovery route; rereading is reserved for still-unresolved output.

The separately approved test plan must include actual Docker reads of both
stopped planners and live session parents as an ordinary Linux user, plus a
long-chain measurement separating capture-read time, command count, total prepare
time, and recovery rereads. Preserve the existing #89 repeated v1/v2 comparison
and no-regression requirement; record platform, chain length, byte volume and
cold/warm conditions. If this transport violates that requirement, do not declare
the feature complete or silently loosen the gate: propose a revised transport.
No speed result is established by this design review.

Re-review on 2026-10-29 addressed artifact addressing, permission-error routing,
session proof ordering, bounded command lifetime, and normal-path cost. This is
approved by the user's subsequent “утверждаем” on 2026-10-29. The separate
[test list](container-capture-access-tests.md), including OT-CA01, was subsequently
approved on the same date. Prepare tests before production implementation.
Approval is not execution evidence.

## 6. Newly observed cleanup boundary (not approved by the read amendment)

On 2026-10-29, ordinary-user Linux execution of the existing reusable-runner
Docker test exposed a separate issue: the step helper creates InvocationRef
directories as root with mode 0700. Docker reading can recover their bytes but
does not make their contents removable by the engine user. The test removed its
runner successfully and then failed TempDir cleanup. This is not resolved by
the approved read transport and must not be hidden by test chmod/chown.

Production `liquibaseSessionRetirementVerifier.VerifyReleasedLiquibaseSession`
requires both containers absent before calling `statefs.RemovePath` on the
session root. The copy backend's destroy path also uses `os.RemoveAll`; it does
not supply privileged removal for these directories. Thus this is relevant to
unprivileged copy-backend retirement, not merely Docker test housekeeping.
Btrfs/other backends have separate destruction behavior; no failure on all
backends is claimed from the current run.

Before changing that behavior, choose and approve a separate design: an exactly
scoped, tracked Docker cleanup helper after executor/database quiescence, versus
a revision of invocation-directory ownership/helper publication. The latter
cannot merely transfer ownership to a UID that might equal untrusted UID 1001.
Neither option is authorized by CA01–CA16/OT-CA01. No SQL replay, broader deletion
or root requirement for the engine is inferred. Additional old-test changes and
cleanup tests require separate approval after component design.

Update 2026-10-29: the user selected revising ownership/helper protocol, not a
separate cleanup executor. The [detailed component proposal](liquibase-private-capture-ownership.md)
was corrected and separately approved later that day. The explicit approval
includes new planner/session placement; protocol schema and old-test amendments
still need their own approvals.
