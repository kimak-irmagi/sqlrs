# #173: exact engine source capture

Status: approved on 2026-12-06 by the user ("оба предложения приняты").
Implement the exact source capture boundary and the already approved
SP11/SP12/SP18 requirements; no coverage micro-iteration approval is needed.

## Reproduced problem

`TestLiquibaseSearchPathAdmissionSourceClosure` reaches real coordinated store,
managed identity, source publication and atomic admission. It expects five
required XML/SQL/CSV/defaults files and the selected empty view directory.
Current admission captures eight files: it additionally exposes unrelated
private SQL, XML and CSV. Original sources remain intact. Evidence:
`coverage/issue173-engine-selection-source-closure-red-v1-20261206.*`.

`projectLiquibaseMappedView` coalesces nested mounts under the already present
cwd mount. `admitContainerLiquibase` then passes that complete directory to
`inputbundle.Store.PublishRoots`. Removing only the cwd mount would still
capture unrelated files inside selected roots and would lose independent cwd
and empty-root directory requirements. A fabricated marker file or a broad
temporary host copy would not solve ownership or capture consistency.

## Proposed ownership and interfaces

Retain the concrete existing `inputbundle.Store` owner. Add one internal-module
operation and value type:

```go
type SelectedFile struct {
    File
    ExpectedDigest string // SHA-256 of bytes read by the invocation collector
}
func (s Store) PublishView(ctx context.Context, files []SelectedFile, directories []string) (BundleRef, error)
```

`directories` contains normalized logical directories needed for selected roots,
the logical cwd, and parents of selected files. These are disposable view
coordinates, never permission to enumerate a host ancestor. There is no host
directory source argument and no synthetic marker file. The store validates
directory/file collisions and duplicates through its existing manifest grammar.

`PublishView` reuses real regular-file/no-symlink capture, two reads, stable-file
checks, content-addressed blobs, atomic manifest publication and the existing
manifest directory field. Compare every captured digest with `ExpectedDigest`
before publishing the manifest. A failure may leave only unleased CAS blobs;
it must return no successful bundle ref. Existing `Publish`, `PublishMixed` and
`PublishRoots` callers retain their contracts. The approved December 8 completion programme permits provider-owned FileOps
for inputbundle/driverbundle/effectiveconfig, including PublishView. The private
collector gains no FileOps/fault callback. No published Runtime Go API, SQL schema
or public request field is added.

Keep the invocation collector private in `prepare`, in
`liquibase_source_closure*.go`. Its transient plan owns selected file coordinates,
their observed hashes, required logical directories and lookup/includeAll
witnesses. It owns no durable lease, SQL, runtime or cleanup authority. It uses
the frozen prepared resource/root binding and coherent source map; discovery
cannot add another root or turn the map's common ancestor into read permission.
Explicit defaults grant access to that file, not its containing directory.
Relative references retain the approved workspace/root containment policy;
cwd does not become an extra lookup fallback under explicit roots.
Reject symlinks and containment escapes before the collector reads source
bytes, as well as during store publication; a later CAS refusal is insufficient.

Collect the existing supported formatted SQL/XML/JSON/YAML closure, nested
include/includeAll, SQL and data-file references, preserving logical filenames,
explicit relative-to-containing-resource behavior and deterministic includeAll order.
An omitted relativeToChangelogFile uses roots like false; see the
[approved correction](issue173-relative-default-alignment-2026-12-08.md).
Keep all matching files needed by the pinned native duplicate policy; traversal
follows the already approved supported policy. A duplicate intended to fail in
native Liquibase must not be changed into an unrelated early parser failure.
Same-file aliases are deduplicated; ordered roots remain ordered. No accepted
format or reference may be replaced with a generic unsupported refusal.

Before SQL admission, recheck lookup candidate presence/identity and includeAll
directory listings against the plan. A newly appearing earlier candidate,
missing file, read error, changed selected content or changed relevant listing
rejects capture; an unrelated file outside the closure does not enter the view
or its digest. Required empty roots remain real directories in the view.

## Interaction and persistent ownership

1. Existing preparation selects resource/root semantics. The original request
   remains immutable; the coherent map is lexical and adds no source authority.
2. The private collector reads the required source closure and records witnesses.
   It never silently reselects roots from subsequently changed defaults.
3. `Sources.PublishView` verifies file content while publishing the owned CAS
   view. The collector rechecks its lookup/listing witnesses before admission.
4. Existing queue admission atomically commits the original request, revision-1
   binding/snapshot, bundle selector and source lease. Existing commit readback
   remains authoritative; no new SQL transaction protocol is introduced.
5. Existing owned materialization consumes that CAS view. Recompute the supported
   closure from captured bytes and validate its coordinates/content against the
   manifest and saved binding before image resolution or planning. Do not open
   the original host source, defaults or current cwd during restoration.
6. Existing projection handles, physical cleanup and finalization own disposal.
   This proposal grants no replay, source-lease retirement or #170 continuation.

Preserve the current two-stage consistency contract: a changed defaults file
between preparation and capture may produce the existing atomically admitted
request, but `bindContainerLiquibase` must reject its disagreement with the
frozen binding before image resolution. In particular, keep the already ready
`TestLiquibaseSearchPathCapturedSelection/defaults_changed` outcome. Capture
consistency concerns bytes changing during collection/publication; it does not
authorize weakening or moving that existing outcome.

## Tests and review

Apply the already approved SP11/SP12/SP18 families to this boundary: exact
XML/SQL/data/defaults closure, empty roots/independent cwd, no unrelated bytes,
includeAll order/listing changes, overlapping roots/same-file routes,
duplicate ERROR/WARN controls, required-file/hash/read failures, unchanged
source ownership on refusal, saved-view restoration after source removal and
owned cleanup/retry. All supported format families retain their existing
controls. Store-level cases observe real files/CAS and manifest digest, rather
than mirroring implementation calls. No ready-test modification is proposed.

Run the coupled CLI/engine conformance vectors and pinned native comparison
matrix after implementation. Native normal/recovery prerequisites and complete
Windows/Linux coverage qualification remain separate unfinished gates.

Review corrected three hazards: capture must retain expected hashes rather
than reread sources without a witness; empty selected roots need directory
metadata rather than marker files; the original prepared binding must survive
changed defaults rather than adopting a more permissive new selection. The
store keeps publication authority, prepare keeps lookup policy, and queue keeps
admission/lease authority. No known P0–P2 remains in the proposed boundary.

Alternative considered: whole selected-root copies still expose unrelated
bytes; temporary staged host trees add another unjournaled owner; moving the
parser to Runtime Go contradicts the approved deployment boundary. The narrow
store operation with a private engine collector avoids those changes.


Implementation detail: YAML file-bearing attributes use typed decoding with the
existing alias/merge-key semantics; unrelated nested change metadata is ignored.
A known duplicate under ERROR retains every matching file and stops subsequent
graph parsing, so a later unrelated invalid includeAll file cannot replace the
required native duplicate failure. WARN still traverses its selected graph. The
source witness recheck and independent captured-view verification remain in force.


Implemented and verified on 2026-12-07: see the [source-capture/E16 results](issue173-source-capture-results-2026-12-07.md). Functional evidence is passing; coverage and #170 continuation gates remain open.
