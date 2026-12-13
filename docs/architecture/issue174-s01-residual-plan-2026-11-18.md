# #174: exact S01 residual programme and provider file operations

Status: approved on 2026-11-19: «Утверждаю S01, FileOps и три удаления».
The user approved M/D/W/T/P/J/O/C/R and ManagedAccess earlier, reserving
S01's exact post-measurement list until this approval.
This document supplies that list and the approved additional internal boundary,
FileOps, for three artifact/configuration providers. Core prepare/queue work
continues under the existing approval. No per-three-tests approvals are proposed.

## Measured scope

The complete [engine refresh](issue174-engine-refresh-evidence-2026-11-18.json)
passes on both OSes on 1141 Go/module plus 45 supporting/tooling inputs.
Module coverage is 15022/17102 Windows (87.8377%) and 15193/17253 Linux
(88.0600%). Each complete command remains separate. The
[residual inventory](issue174-s01-residual-inventory-2026-11-18.json) retains every
non-core zero-hit block, coordinates, statement weight, source hash and family
per OS, including audited packages already above 95%.

| Package | Windows covered/total; more for 95% | Linux covered/total; more for 95% |
| --- | ---: | ---: |
| inputbundle | 231/317; 71 | 236/317; 66 |
| dbms | 119/183; 55 | 119/183; 55 |
| runtime | 1579/1694; 31 | 1585/1700; 30 |
| effectiveconfig | 173/210; 27 | 173/210; 27 |
| driverbundle | 108/134; 20 | 110/134; 18 |
| planningcodec | 28/40; 10 | 28/40; 10 |
| preparecost | 487/519; 7 | already above 95% |
| snapshot | already above 95% | 266/285; 5 |
| cmd/sqlrs-engine | 374/394; 1 | 374/394; 1 |

The core backlog remains 241/238 prepare and 814/813 queue statements for 95% at
this frozen source. It is not reclassified as S01. Later first-session-proof
development has no credit in these figures. Closing every listed low package to
95% would add at least 222 Windows / 212 Linux statements outside the core;
this is arithmetic, not a forecast of individual tests. Recompute denominators
after the proposed boundary/removals. Keep the target 100%, minimum 95%, without
library exclusions or native/default/platform profile mixing.

## Additional internal design: FileOps

Many remaining provider requirements concern failure after a staged file has
been created: write, sync, close, publication, reopen and retirement. Native
Windows sharing-denial cases already demonstrate real failures. Syscall-level
failures between adjacent synchronous operations cannot all be reached
deterministically with ordinary fixtures. Global replacement and filesystem
races would obscure ownership; deleting these real failure paths would remove
requirements. Propose a per-provider capability with a stateless native default.

Add `internal/prepare/fileops`, standard library only. It owns no paths, secrets,
journals or environment. Its narrow operations are exactly those used by
inputbundle, driverbundle and effectiveconfig:

```go
type StagedFile interface {
    io.WriteCloser
    Name() string
    Chmod(fs.FileMode) error
    Sync() error
}
type Ops interface {
    Chmod(string, fs.FileMode) error
    CreateTemp(string, string) (StagedFile, error)
    Link(string, string) error
    Lstat(string) (fs.FileInfo, error)
    Mkdir(string, fs.FileMode) error
    MkdirAll(string, fs.FileMode) error
    MkdirTemp(string, string) (string, error)
    Open(string) (io.ReadCloser, error)
    ReadDir(string) ([]fs.DirEntry, error)
    ReadFile(string) ([]byte, error)
    Remove(string) error
    RemoveAll(string) error
    Rename(string, string) error
    WriteFile(string, []byte, fs.FileMode) error
    WalkDir(string, fs.WalkDirFunc) error
}
```

`Native` delegates to the existing os/filepath operations. Existing Store literals
retain their Root semantics and select Native when the private dependency is
unset. All repository literals are keyed. An internal
`inputbundle.NewWithFileOps(root, ops)` constructor propagates the same capability
from driverbundle to nested bundle operations; it is not an HTTP/CLI option.
Driver Store retains a private capability; returned Materialized handles retain
the same reference through Close. Effectiveconfig public functions keep their
signatures and delegate to private helpers accepting Ops; returned ProtectedConfig
retains the capability for cleanup. Native defaults remain the production path.

The capability is trusted, process-local and selected once for an operation/owner.
It is never serialized, globally replaced, or supplied through a client flag or
environment mode. Native adapters and forwarding fixtures must not include file
contents in errors. Provider validation, canonical hashes, immutable CAS paths,
exclusive publication, credential protection and locator ownership remain in
their current components. No schema or public CLI/API change is proposed.
Pure path calculations remain outside the capability; impossible inputs are not
fabricated just to reach defensive guards.

## Exact new test list

Rows below are finite scenario matrices. Reuse existing equivalent controls;
do not replace or weaken their assertions. Every operation refusal first records
the same complete native control, then forwards real operations with one reached
failure/cancellation. Test-owned files, independent inventory and exact call
prefixes determine the result, not just an injected return value.

| ID | New scenarios and required observations |
| --- | --- |
| F01 | Native default and explicit provider capability: exact path/data/mode passed once; Store copies do not mutate another owner; nested driver/bundle calls keep the same capability; returned handles retain it for cleanup. Existing real provider/native workflows verify default wiring. |
| B01 | Manifest refusal: missing/unreadable bytes, wrong content digest, invalid/empty JSON, invalid or case-colliding directory/file paths, directory/file collision, malformed entry digest and negative size. Preserve old CAS bytes and return no usable binding. |
| B02 | Complete mounted roots: nested/empty directories and multiple roots; invalid/duplicate logical roots, non-directory root, symlink/reparse ancestor or leaf, nonregular entry, context cancellation; actual source replacement/list change at a recorded boundary refuses the changed capture. No old artifact is overwritten. |
| B03 | Blob read/materialize: invalid root/digest/bound, missing/nonregular/oversize blob, same-size corruption, cancellation before/after actual read, existing identical/different destination and nonregular destination. Exact bounded bytes or refusal; no overwrite/repair. |
| B04 | Materialized view: preserve declared empty directories; missing/extra file/directory, same-size changed bytes and substituted link refuse read-only verification. Empty/existing/inaccessible destination and corrupt/missing CAS refuse publication; cleanup retains its original locator. |
| B05 | Reached I/O matrix across publish/capture/materialize/blob/verify: mkdir/read/write/chmod/staged write/sync/close/link/rename/walk failures and late cancellation. Check complete old CAS inventory, returned authority and owned staging disposal. A real successful link with a lost reply succeeds only after exact content readback; conflicting existing content is preserved and rejected. |
| D01 | Driver admission/reopen failure matrix after the existing verified release-JAR control: invalid mode/digest/reference, malformed/surplus/wrong-name manifest, unavailable or same-size corrupt blob/view, substituted parent and disjointness in both directions. No fallback to the current release JAR on reopen. |
| D02 | Driver publication/materialization/close I/O cuts: actual file read failure, partial provider error retains handle, failed chmod/remove/read-dir/parent inspection keeps the exact locator; repeat cleanup removes only its own known file/directory and preserves foreign material/CAS. |
| E01 | Properties grammar: continuation/leading whitespace/comments, escaped separator/backslash/space, Unicode and formfeed; trailing/short/invalid/surrogate escapes, unsupported key/value and reader failure. Preserve ordinary/file-bearing adaptation and reject protected connection aliases. |
| E02 | Planned settings create/open/retire: exact saved reference, wrong/relative/missing/substituted directory/file, existing destination, foreign material and already-absent cleanup. No recreation, credential replacement or unrelated deletion. |
| E03 | Protected/planned settings I/O cuts after each reached creation/write/protection/rename/retirement step: original error and safe credential handling, complete temporary cleanup or retained exact locator, successful continuation after a one-time refusal. |
| P01 | Independent fixed canonical plan/decision vectors, ordered changeset sensitivity, empty plan, valid hit/miss; wrong revision/digests/SQL hash and invalid UTF-8 in each admitted metadata field. No partial evidence. |
| P02 | Decision decode rejects invalid JSON, missing/contradictory hit/miss fields, noncanonical bytes and wrong digest; exact canonical bytes round-trip without raw SQL or credentials. |
| N01 | Actual loopback PostgreSQL wire fixture drives the real pgconn adapter: exact startup identity, SCRAM exchange, role evidence, IDENTIFY_SYSTEM and all four wrong/absent-password route probes. Count fresh connections and close them; this is protocol-consumer evidence, not PostgreSQL native acceptance. |
| N02 | Native adapter refuses trust/unsupported auth, wrong/missing role privileges, malformed/absent role rows, replication failure, transport failure and non-28P01/non-FATAL negative replies. Mask private server diagnostics; no false proof or later probe. |
| N03 | Password already applied performs no ALTER; old-password activation orders role check, quiet maintenance settings, one ALTER and fresh new-password proof. Retry does not repeat ALTER. |
| N04 | Activation failures at old proof, fresh configuration/connection, role recheck, quiet settings, ALTER and final proof; accepted cancellation at actual wire barriers. Unknown mutation outcome stays an error; a subsequent exact new-password check can settle without another ALTER. Test-scoped PG defaults are restored. |
| R01 | Official image resolution with existing HTTP fixture: fresh index and selected platform binding; malformed auth challenge/token/media/digest/JSON, oversized/unreadable body, refused status/transport and cancellation. Close bodies, do not reuse a prior tag result, and do not send credentials to an unrelated endpoint. |
| R02 | Existing Docker command capability: exact-name list refusal, malformed listed ID and inspect refusal; create missing image/name, unsupported entrypoint, transport refusal and invalid returned ID; invalid ID and command refusal for start/wait/remove; wait malformed/negative/over-255 exit code; managed Stop private-command refusal. Cancellation at list/create/start/wait commands stops later calls. Retain the existing logs-failure/known-exit control unchanged rather than adding a duplicate. Every refusal returns no new absence/exit/replay authority. |
| S01 | Linux execRunner success, failure with/without output and cancelled child, using owned command fixtures; exact propagation and no false overlay success. Real overlay/native capability remains separately reported. |
| Q01 | Existing SQLite store read/write/refused-row contracts at residual store/runtime-v2-state boundaries, using real SQLite and a forwarding driver: unreadable query/row/commit and conflicting immutable state refuse without partial rows or cross-owner changes. No #172 infrastructure feature. |
| C01 | Windows unsupported/nil common timeline clock invalidates diagnostic evidence without changing observed work or emitting a false Linux clock; emission short/error and exact frame ownership use existing recorder contracts. Linux clock/native syscall limits stay explicit. |
| M01 | Engine startup state-store factory refusal after real initialization: preserve exact diagnostic, close owned resources and leave no published engine state. Reuse existing startup hooks, with no production hook addition. |

The loopback actor follows the official PostgreSQL 17
[SASL flow](https://www.postgresql.org/docs/17/sasl-authentication.html) and
[message formats](https://www.postgresql.org/docs/17/protocol-message-formats.html),
using pgproto3 already present in pgx plus standard cryptography. It is a test
fixture, not a server implementation or new product dependency. Existing real
PostgreSQL IPv4/IPv6/replication/password controls remain mandatory and separate.

## Three precisely bounded dead-code removals

Subject to this approval, remove only the impossible json.Marshal error branches
in planningcodec.PlanDigest, planningcodec.CanonicalDecision and inputbundle's
manifest encoder. Their concrete DTOs contain only strings, integers and slices
of those closed DTOs, no interfaces, custom marshalers or cycles. Invalid metadata
is validated before encoding. Keep independent canonical byte/hash tests and
ordinary errors. Do not remove a library, authority guard or reachable I/O error.
Other candidates (including path/clock/randomness guards) require their own
caller/invariant proof and are not authorized by this removal list.

## Execution, review and acceptance

After approval, review retained tests for contradictions before implementation;
preserve both CN05.1/#173 requirements. Build new tests first, then the approved
FileOps wiring/three removals. Work from the largest residual files within these
families. Diagnostic checkpoints are internal to this finite S01 programme.
Run full affected packages and then whole engine/CLI per OS; remeasure exact
denominators, native controls and existing thresholds. Existing native workflows
must rerun after provider production changes. No failed or focused profile is
acceptance evidence, and no cross-profile union is used for local milestones.

Review found no remaining P0вЂ“P2 issue after checking capability ownership,
native/protocol separation, partial publication/cleanup semantics, exact integer
thresholds, fixture prerequisites and the no-removal boundaries. FileOps cannot
grant namespace authority or introduce client configuration. New fixtures report
unavailable required prerequisites as failures, not successful skips. If these
named capabilities cannot meet the budget, report the whole residual constraint
and revise the programme rather than adding another micro-batch.
