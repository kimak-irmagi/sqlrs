# Liquibase search-path component amendment

> Extracted branch checkpoint, 2026-12-05: the approved contract below remains
> in force. Implementation observations dated October/November describe the
> accumulated original worktree, not the current extracted branch. See
> [resumption and current results](issue173-resumption-2026-12-05.md).

Status: revised component flow/structure, API semantics and admission-JSON
format approved by the user on 2026-10-27 after repeat review. This revision
replaces the first proposal. Test-first preparation is in progress; production
implementation remains incomplete; §7 records the initial pure-codec implementation.
The narrow properties-precedence correction found by subsequent reference
validation was accepted by the user on 2026-10-27. The separate
[test amendment](liquibase-search-path-tests.md) is now approved.
The [public contract](../user-guides/sqlrs-liquibase-search-path-design.md) is
approved. The engine codec, search selection, current admission serialization,
coherent source projection and read-only startup gate are implemented and pass
focused Windows checks. Complete cross-platform release qualification remains open. Only bounded,
approved old-test changes may be applied.

## 1. Representation and ownership

Do not infer option presence from a slice length. Use an invocation-local
semantic value with three modes: `inherit`, `explicit_roots`, `explicit_none`.
It also retains the source (CLI / admitted defaults / runner default), ordered
logical roots, and the raw value until source-specific decoding is complete.
`inherit` is not a root and `explicit_none` is not an empty/unknown result.

The CLI's `internal/inputset/liquibase` owns parsing, logical binding and
collection for all CLI consumers. `internal/app` alias/ref helpers project
this model; they must not split/trim lists themselves. The engine's existing
`internal/prepare` validator independently checks received arguments and
projects admitted roots. Its `effectiveconfig` package continues to decode
properties; no generic Runtime Go schema or published module gains a
Liquibase-specific parser. These deployment boundaries share conformance
vectors, not an import from the CLI's Go `internal` package.

The semantic model separates `SearchSelection{mode, roots}` from
`SelectionOrigin{source, rawCLI, defaultsKey}`. The latter is diagnostic
provenance, not an additional effective root or hash input. An effective mode
never remains unresolved: `inherit` means **no configured search list**, not
"read defaults later". `ResourceBinding` separately retains the resource
operand, its interpretation (relative resource / absolute file coordinate),
logical file coordinate, matching roots and resource name. A filesystem path
alone cannot replace this binding. CLI selection is provisional until the
selected defaults bytes have been captured and verified.

Parsed values, resolved roots and projections are invocation memory. Existing
admitted source bundles and saved normalized argument arrays remain persistent
owners. No new table, column, public request field or mutable recovery source
is proposed. The existing internal JSON admission snapshot is extended with
`search_semantics_revision: 1` and `search_binding`: mode, ordered roots
(`source`, source-relative `path`), and resources (`operand_kind`,
`resource_name`, source-relative `path`, selected `root_index` where applicable).
Default-lookup resources without a captured local file must already be within
the existing admitted-resource policy; this does not authorize image-only
changelogs that the collector cannot validate. This is a persisted JSON-format change even though it requires no SQL
DDL; it is part of this approval, not an unmentioned implementation detail.
Recovery reconstructs meaning only from saved arguments, bound
work directory, admitted properties and pinned runner, never current host cwd.

## 2. Configuration and binding flow

1. Parse each supported spelling without trimming its value. Missing split
   operands remain errors; an existing operand that is exactly empty is valid.
   Duplicate search-path occurrences/aliases are rejected before collection,
   consistently on client and engine; do not concatenate lists accidentally.
   This is an explicit approved clarification, to be tested alongside the
   amendment rather than assumed to be an existing universal check.
2. Exactly empty CLI input supplies no override. Select the admitted defaults
   value, if any, before interpreting the list. Otherwise retain runner-default
   mode. Never substitute `.` for exactly empty CLI input at this boundary.
   A selected defaults value that is absent or exactly empty also supplies no
   configured list; a decoded nonempty value uses the explicit-list parser.
3. For a selected explicit list, split on commas, remove genuinely empty
   trailing parts, then trim each retained part using Java's U+0000–U+0020
   boundary rule. Retained empty parts become the invocation's logical `.`.
   A nonempty comma-only value becomes `explicit_none`. Preserve order; no
   extra sorting/deduplication or Unicode-wide trimming is introduced.
4. Bind local roots through the existing raw/alias/ref resolver. Blank roots
   use that same resolver's base as explicit `.`. Blob collection reads the
   selected revision, never live files. Missing context is an error, not
   permission to use the engine process directory.
5. Collect and validate dependencies using the selected mode and roots.
   In particular `explicit_none` must not fall back to defaults or cwd.
   Runtime-only resource schemes retain their existing supported/unsupported
   policy; this work does not make `classpath:` locally collectable.
6. Derive transport, trace, diff and execution views from this same selection.
   No consumer may reinterpret a zero-length slice as absence.

### Properties grammar and authority

The admitted sources remain CLI and one explicit/discovered defaults file;
host environment and user-home configuration are not added. Separate raw
properties decoding from **source-provider normalization**. For file-bearing
keys the client and engine need the same byte-level properties reader matching
the pinned CLI: Java `Properties.load(InputStream)` decoding (ISO-8859-1 byte
mapping plus supported escapes/continuations), then Java ASCII `trimToEmpty`
on the decoded value, **before** list parsing. Thus defaults `db, ` becomes
`db,` and has no cwd root, whereas a CLI argument `db, ` retains cwd. The new
[reference experiment](liquibase-search-path-review-evidence-2026-10-27.json)
and inspection of `DefaultsFileValueProvider` caught this
distinction; applying the CLI-argument rule directly to properties was wrong.

Keep the current admission restrictions (including UTF-8 validation of source
files, supported escapes and protected-key rejection); this is not acceptance
of every Java-properties input. For admitted UTF-8 bytes, the file-bearing
reader must nevertheless model the reference byte mapping rather than assume
the native provider consumes UTF-8. Unicode paths can use supported `\uXXXX`
escapes. Test byte mapping explicitly; do not replace malformed input with
replacement characters or expand supported escape grammar silently.

The CLI's current `parseDefaultsFilePaths` and the engine's extraction of
file-bearing settings use this typed source adapter. Generic ordinary-property
handling in `effectiveconfig.ParseProperties` is not redefined wholesale by
this amendment. File-bearing values (`changelogFile` and `searchPath` aliases)
must not leak back through that generic map into protected defaults: select,
bind and emit them once through the typed adapter. The original file bytes
remain provenance; claims about ordinary non-path properties remain at the
previously qualified scope.

Search-path spelling in properties is selected deterministically: apply the
existing last-assignment rule within each key, then source normalization;
choose the first nonempty value from `liquibase.searchPath`, then `searchPath`.
If both are absent/empty, inherit. Key presence alone does not suppress the
nonempty alternative. Last assignments, empty properties, comma-only properties,
and rejection of repeated canonical CLI flags were observed in both versions.
The default duplicate-resource case also failed with two different matching
files, rather than picking the first. Other spellings, byte/escape cases and
nondefault duplicate modes still need their own product/reference controls.

**Accepted correction (test-plan review, 2026-10-27):** the earlier blanket
"both keys exist" rule was false for an empty prefixed value. The
[additional reference](liquibase-search-path-testplan-review-evidence-2026-10-27.json)
shows that an empty/source-trimmed-empty `liquibase.searchPath` falls through to
nonempty `searchPath`, in both file orders and both versions. The user accepted
this native behavior after discussing the difference; the rule above replaces
the earlier statement. The rest of the approved design is unchanged.
The [izess coordination clarification](https://github.com/kimak-irmagi/izess/issues/135#issuecomment-6448187780)
records the same rule without prescribing its server implementation.

### Reusing native implementation: deployment boundary

Liquibase's own implementation remains the execution implementation and the
reference oracle. Its public Java `DefaultsFileValueProvider` can be called
inside a JVM; it is not a native Go dependency. The existing CLI binds/captures
inputs before contacting a runner, and the same CLI-only inputset layer serves
diff and alias checks. Replacing this with native Java calls would require a
client JVM/bridge or a new server dependency for those operations, contrary to
the current deployment boundary. Copying/translating the Java algorithm to Go
would still be a separately maintained port, not direct execution of Liquibase.

Keep the already approved narrow Go-side adapter with independent native
conformance checks; do not replace Liquibase during execution. Direct Java API
reuse inside the runner remains technically possible but is not implemented,
required, or prohibited by this decision. No source vendoring or license
permission is inferred from adopting measured behavior.

Read the defaults bytes through the invocation filesystem, hash/capture those
same bytes and retain their logical filename. The engine decodes the admitted
bytes afresh and independently selects the effective value. It recomputes the
required supported closure and verifies its coordinates and hashes against
the admitted manifest; no client-supplied selection digest exists on the wire
and no such digest is assumed. Mutation/capture mismatch or a missing/changed
required dependency rejects admission before planning; never choose a more permissive
root list. Remove both search-path aliases from the generated protected
defaults after selecting the value; likewise project the selected changelog
once rather than retain a conflicting file-bearing alias in defaults. Emit one canonical CLI search argument,
or none in `inherit`. Thus Liquibase cannot apply the original property a
second time. Original defaults bytes remain in the bundle and its digest.

## 3. Wire and API interpretation

Keep the original relative changelog **resource operand** in `liquibase_args`;
do not replace it with an absolute discovered file. Search roots and the
defaults filename are bound logical client coordinates; `work_dir` names the
already bound logical invocation base. An absolute changelog remains an
absolute logical coordinate and is classified as such, not misrepresented as
the user's original relative resource name. The engine resolves either form
only against the admitted source view. It never opens client coordinates on
its own filesystem when a source manifest is present.

The existing string array can therefore carry all distinctions, but its old
description requiring **every** file-bearing argument to be absolute must
change. This is a behavioral API amendment, not merely editorial text, even
though no field is added. Empty CLI input is preserved until defaults selection;
explicit zero roots are canonically `--search-path=,`, never an omitted/empty
option. Empty retained elements are bound using `work_dir` before transport;
server handling of unprojected direct API input uses that same bound base.

For logical cwd `/project`, with immutable input bytes already captured:

| Input | Request arguments (command omitted here) | Container arguments |
| --- | --- | --- |
| `--search-path=db --changelog-file=master.xml` | `--search-path=/project/db --changelog-file=master.xml` | `--search-path=/sqlrs/view/project/db --changelog-file=master.xml` |
| `--search-path=db,,shared --changelog-file=master.xml` | `--search-path=/project/db,/project,/project/shared --changelog-file=master.xml` | Same ordered roots under `/sqlrs/view/project`; unchanged resource operand. |
| `--search-path=, --changelog-file=master.xml` | Same comma sentinel and resource operand. | Same sentinel; no filesystem fallback, so an ordinary local resource is not found. |
| `--search-path= --defaults-file=config/lb.properties --changelog-file=master.xml` | Empty CLI value; defaults coordinate `/project/config/lb.properties`; resource `master.xml`. | One selected list from captured properties, or no override; never change empty CLI to `.`. |

The `/project` example denotes a portable logical source namespace, not a
literal mount of the client directory. Windows/WSL and ref/blob use the
existing source coordinate map; arbitrary source paths are never inferred
from server cwd. The map must preserve containment, names and source identity.

Approved OpenAPI refinement: values retain their significant
spaces/emptiness until interpreted by the Liquibase rules; a missing operand
differs from an existing empty operand. Both prepare-shaped endpoints use the
same rule. No schema-shape change or API field is needed. This is a server
behavior clarification, not evidence of compatibility with izess. Once this
refinement is approved, coordinate the changed interpretation in an izess
issue; implementation and remote qualification remain outside sqlrs. The
[coordination update](https://github.com/kimak-irmagi/izess/issues/135#issuecomment-6445934149)
is recorded in the existing integration issue; it is not remote acceptance.

## 4. Container projection and resource identity

Build a coherent, private, read-only view of the captured logical source tree
under `/sqlrs/view`. Its layout is derived from source-manifest logical paths,
not discovery order or temporary `pathN` allocations. Shared ancestors and
overlapping roots refer to the same bytes; do not flatten directories or mount
copies that disagree. Physical content-addressed storage may remain where it
is; this view and Docker mount locators are disposable. Never mount host `/`
or a workspace wholesale: materialize only admitted bytes and required parent
directories in the private view. No writable source mounts or symlink escape
is introduced. Replace unconditional `addContainerSearchRoot` lookup expansion:

- Explicit roots: project only selected roots, in order. A retained cwd entry
  projects the captured logical cwd, not the image's incidental directory.
- Explicit none: pass the comma sentinel. Do not inject a private common root,
  cwd or image classpath as a fallback.
- Inherit without a configured list: omit the search-path override and use
  the captured logical invocation directory as container work directory.
  Keep the trusted image's default accessors, not host JVM accessors.

### Lookup and names

For a relative resource operand, ask each selected root using the **unchanged
resource name**. `db + master.xml` means `/project/db/master.xml`, not
`/project/master.xml` and not `db/db/master.xml`. Missing candidates are not
errors until lookup is exhausted; permission/read errors are not absence.
Distinct matching files must follow the pinned Liquibase duplicate-resource
policy, including an ambiguity error when configured; do not silently choose
the first just because collection found it first. Multiple routes to the same
logical file are not different captured content.

For the absolute file-coordinate form already accepted by sqlrs, bind the
coordinate to the source namespace, then compute its resource name relative
to the eligible logical search root. In inherited mode the eligible local
root is the invocation base. For overlapping eligible roots use their declared
order for this absolute-coordinate conversion, retain that choice in the
binding, and recheck duplicate lookup of the resulting name. This is sqlrs
coordinate projection, not a claim that native Liquibase accepts a host
absolute pathname as a resource name. Explicit `logicalFilePath` remains
unchanged and authoritative. Runtime mount names must never enter the identity.

**Approved support boundary (2026-10-27):** an absolute coordinate outside all
eligible roots must produce a lookup error; it cannot smuggle in its parent
directory as an extra root. The previous broad common-root path could accept
such inputs. This is a deliberate consequence of restricted lookup, not an
arbitrary `unsupported_resource` escape hatch. The user explicitly selected
this restriction instead of preserving outside-root direct-file access.
See the [public scope](../user-guides/sqlrs-liquibase-search-path-design.md#absolute-changelog-coordinates).
Do not describe it as unchanged compatibility or silently update its old
acceptance tests; the test amendment must enumerate the changed controls.

`relativeToChangelogFile=true` resolves from the containing resource's logical
directory. Omitted relativeToChangelogFile uses roots like explicit false for
include/includeAll/sqlFile/loadData/loadUpdateData; see the
[approved native correction](issue173-relative-default-alignment-2026-12-08.md).
Other include/SQL-file references use the same effective search
view, without unconditional cwd fallback. Preserve directory structure for
includeAll ordering and existing dependency closure. An explicit logical file
path in the changelog is not a filesystem permission or a new search root.

Required support includes split/equals flags, relative resources under explicit
or inherited roots, absolute coordinates **within** eligible roots, nested
includes/SQL/data files, overlapping roots, alias bases and revision/blob
views, within the previously admitted changelog formats/resource schemes.
These cannot become generic unsupported errors for implementation convenience.
Outside-root absolute coordinates are the explicitly approved behavior change
above. Unsupported external schemes/escapes remain existing errors.

## 5. Fingerprints, recovery and scope

Canonical search identity is a versioned object containing mode, ordered
source-relative logical roots (including repeats), and resource bindings
(resource names, source-relative files and the absolute-coordinate root choice).
Serialize a fixed ordered structure with unambiguous length-delimited fields;
do not hash a space-joined argv. Its domain is `lb-search-path-v1`. No raw CLI
spelling, ignored empty override, diagnostic source label, host drive/root,
stage directory or container mount prefix enters this object. The same
selection reached by omission/empty CLI has equal search identity; `inherit`,
explicit cwd and explicit none remain distinct. Root order remains significant.
Different defaults bytes can still change the existing bundle/config digest;
equal **search** identity does not promise equal complete execution identity.

Include this digest in a domain-separated `lb-effective-inputs-v2` digest with
the existing effective properties digest, and bind that through the existing
`EffectiveConfigDigest`. Audit the declaration digest to use canonical logical
arguments/resource bindings, not host/stage/container coordinates. The original
user declaration remains intact as provenance. No cache lookup precedes this
binding. The new digest must be present even for inherited lookup, so old
broad-search cache entries do not match. Do not mutate old IDs.

Keep the existing `lb-container-v2` replay-policy revision unchanged: this
amendment grants no replay authority. The independent admission JSON marker
`search_semantics_revision=1` identifies the saved interpretation. A missing,
unknown or inconsistent marker on an unfinished LB job prevents new planning,
SQL, cache adoption and reinterpretation under the new rules. Preflight scans
existing unfinished LB admission snapshots before worker startup and before
upgrade mutations; a read failure is not absence. Use an incompatible-store
startup refusal, preserving its journal, source leases and resource references.
Do not manufacture a
cleanup proof, terminal result or migration. Old finished history is readable
but not eligible for new cache hits. Upgrade/resume compatibility for old
unfinished jobs remains out of scope.
The declaration still describes user characteristics, not fixed execution IDs.

Persist the canonical logical binding and projected arguments, with the marker,
atomically in the existing admission snapshot
before planning. Reopening a saved attempt must reproduce those arguments and
the same admitted bundle; no rediscovery of defaults or tag resolution occurs.
This amendment grants no new SQL replay, deletion or cleanup authority and does
not change container reuse, cancellation or recovery policy.

## 6. Review and next gate

The revision supplies lookup/wire examples, properties ownership, a concrete
fingerprint input and independent recovery-version handling. One public-scope
decision was resolved explicitly by the user: absolute coordinates outside
eligible roots are rejected. Native properties/duplicate-resource cases remain qualification gates,
not evidence already obtained or permission to rewrite expectations.
The published Runtime Go library is deliberately not expanded just to share a
small tool-specific parser. Read-only mount/security decisions remain intact.

### Repeat review after the public-scope decision

The previous six findings were dispositioned as follows: (1) a coherent logical
tree and explicit lookup/name algorithm replace independent mount rewriting;
(2) the wire table retains relative resource operands and amends the old
all-absolute API interpretation; (3) typed source decoding, provider trimming
and server-side closure verification replace assumed client/server agreement;
(4) an independent persisted marker and pre-worker refusal avoid changing
replay policy; (5) required support is enumerated and the outside-root absolute
restriction is now explicitly approved; (6) canonical search inputs,
equivalence limits and their effective-config digest boundary are explicit.

The second review caught and corrected the properties whole-value trimming
mistake and the absence of a wire selection digest (the engine must verify
the admitted closure, not compare a nonexistent client field). Reference
evidence covers 22 additional CLI runs, not container behavior or product
coverage. After the scope decision, no unresolved blocking design finding
remains in this review. This does **not** qualify the
unimplemented tree projection, byte-decoding edge cases or recovery gate.

Approval here covers interaction flow, component responsibilities, behavioral
API amendment and persisted admission-JSON format, not just descriptions.
The user has approved the scope restriction and revised component/API/storage
design. The separate [test amendment](liquibase-search-path-tests.md) has also
been approved; it covers:
all spellings, precedence, properties decoding, resource identity, logical
raw/alias/ref/blob contexts, negative private-root lookup, cache separation and
saved-input recovery. Explicit permission to amend contradictory old tests is
still required. No passing reference probe counts as product qualification.

## 7. Approved engine-internal saved-binding codec, 2026-11-01

Status: module-boundary clarification approved by the user; implementation is
in progress, not yet qualified. The completed managed-store
run exposed the approved SP16/F7–F10 tests as failing: current startup accepts
missing/unknown search revisions and corrupt bindings. Repository inspection
found no production saved-search validator to reconnect; the existing admission
snapshot still contains only arguments, work directory and mounts.

Place the engine-owned pure snapshot representation/validation in
`internal/prepare/searchbinding`. It owns `Snapshot`, `Binding`, `Root` and
`Resource` values for the **already approved** JSON format, its revision, and
argument/resource/root consistency checks. It imports neither `prepare`, `queue`,
`managedstore` nor runtime code. No filesystem, source publication, image resolution,
container inspection or SQL effect occurs in the codec. This is not a new shared
published module or an import from the CLI; client/engine conformance remains
vector-based as §1 requires. Do not introduce rejection rules beyond the approved
format/selection contract through this implementation clarification.

The prepare admission/recovery path and queue admission checks use this same
engine codec. Managed-store startup scans unfinished LB `request_json` through
the codec before any upgrade write, inventory or worker startup. Missing tables
are distinguished from read errors; failed query/row iteration is refusal, never
an empty queue. Preserve exact status, leases and owner references on refusal.
Terminal historical LB and psql retain §5 treatment. Return generic store errors,
not saved JSON, paths, arguments or secrets. Actual source-bundle verification
remains at its already approved owner; JSON validity alone does not prove bytes.

Enable this gate together with current-format admission serialization and its
validation; enabling only a startup refusal would strand newly admitted jobs.
No public API field, SQL schema or replay/cleanup permission is added. Existing
approved SP15–SP18 and F7–F10 checks remain the acceptance basis; no old test is
changed without its separate bounded authorization.

Alternatives reviewed: importing the parent `prepare` from managedstore creates
a dependency cycle; independently decoding in all three consumers invites drift;
moving Liquibase parsing into generic runtime/shared client code contradicts §1.
The pure prepare subpackage preserves ownership and one engine interpretation.

### Initial codec evidence, 2026-11-01

`internal/prepare/searchbinding` now defines the revision-1 DTOs and pure
`DecodeRequest`/`Snapshot.Validate` checks. Literal-vector tests cover the approved
saved-revision, binding, source/root containment, resource/argument and duplicate
flag boundaries, including a Windows absolute-coordinate positive control.
They first failed because `DecodeRequest` did not exist, then passed on Windows
and as a cross-compiled Linux test binary executed under Ubuntu WSL. `go vet`
passes. Windows package coverage is 95.7% (`coverage/searchbinding-initial.out`);
this is not whole-engine coverage or proof of all SP15–SP18 acceptance cases.

The codec is not yet connected to production consumers. In particular startup
refusal remains disabled until current admission serialization and projection
are ready together. No old tests were changed in this increment. Source bytes,
effective identity agreement, admission/recovery and pre-write startup tests
still require their real integration checks; the prior failing startup results
are not superseded by these isolated unit tests.


## Exact source capture amendment approved 2026-12-06 (#173)

The [approved exact-capture boundary](issue173-engine-source-capture-proposal-2026-12-06.md)
refines source ownership for the #173 adapter over the delivered #89 path.
A private `prepare/liquibase_source_closure*.go` collector uses the frozen root
and resource binding to select the supported changelog/SQL/data/defaults closure,
required logical directories and lookup/includeAll witnesses. It grants no
permission to enumerate a common host ancestor or an explicit defaults parent.

The existing `inputbundle.Store` adds `SelectedFile{File, ExpectedDigest}` and
`PublishView(ctx, files, directories)`: exact stable regular-file capture,
expected-hash verification before manifest publication and existing directory
metadata for empty roots/cwd. Existing publication methods retain their contracts.
The collector rechecks witnesses before ordinary atomic queue admission. On
owned materialization, recompute the closure from CAS bytes and compare it with
the saved manifest/binding before image resolution. No public wire field, SQL
schema, runtime API, durable owner, cleanup or #170 replay authority is added.

## Completion programme requirements, 2026-12-08

The approved [F05/F06/F11 requirements](issue173-completion-program-2026-12-07.md)
also apply at these existing boundaries. XML, JSON and YAML includeAll custom
comparators/filters are unsupported and must refuse before lookup or directory
enumeration; ignoring such fields cannot establish the selected closure.

Normal worker session reads must retain the last exact cleanup locator on a
missing, unreadable, retired or differently identified session. Validate the
returned generation/clone/runner identity before replacing the local session,
including reads after resume and publication. A failed observation grants no
permission to invoke SQL, restart a runtime or dispose a different owner.


2026-12-08 amendment: the user approved [R/O/P](issue173-coverage-boundary-amendment-2026-12-08.md). Only that amendment extends the former normal-producer fixture and three-provider FileOps limits: guarded consumer fixtures RF01–RF03, immutable owned-artifact IO/OA01–OA07 and daemon/pathutil platform organization with one exact removal. Source/CAS capabilities remain separate. Panic infrastructure, producers/dispatcher and native continuation are neither authorized nor proved by this decision.


December 8 execution-identity correction: the generic step command receives
JSON serialization of the same canonical logical argv used by declaration
identity. It must not receive the provenance spelling from argsNormalized:
otherwise equal task/state/adapter identities produce different generic
execution digests and fail exact full-cache planning-DB disposal authority.
Argument boundaries remain explicit; original job/request argv is unchanged.
The existing exact state-binding join and lb-container-v2 policy stay intact.
