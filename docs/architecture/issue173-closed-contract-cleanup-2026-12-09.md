# Issue #173: remove unreachable branches and test-only production helpers

Status: approved by the user on 2026-12-10 (Asia/Novosibirsk; exact message
time unavailable). UC01–UC19 and the prepared exact patch are authorized.
See the [decision record](../adr/2026-12-10-issue173-closed-contract-cleanup.md).
Existing F01–F15/R/O/P work and all qualification requirements continue.

## Measured basis and purpose

Complete separate prepare-package checkpoints pass: Windows 3338 / 24 skip /
0 fail, 6377/6769 statements (94.2088934850%); Linux UID1000 3126 / 22 skip /
0 fail, 6367/6755 (94.2561065877%). These are package checkpoints, not replacement
module baselines; partial transitive package counts are not qualification.
The remaining package deficits were 54/51 statements. Later lexical-coordinate
and projection controls are separately measured feedback, not profile union.

Detailed source/caller tracing found useful live refusals in source collection;
normal F06 tests retain those guards. The items below instead have a closed-type,
control-flow, library-contract or zero-caller proof. Remove those exact items;
do not manufacture codec/entropy failures or broaden a source permission.
Proof inputs and pinned SDK SHA: [proof receipt](../../coverage/issue173-dead-code-proof-20261209.json).

## Exact list

| ID | Location / change | Proof and retained contract |
| --- | --- | --- |
| UC01 | manager.go submitForPurpose: Request Marshal error return | Request contains only strings, bool, string slices/map and *string; no custom marshaler, interface, float or recursive graph. Preserve identical encoded bytes. |
| UC02 | liquibase_container_binding.go admitContainerLiquibase: persisted request Marshal error return | Same closed Request plus closed Snapshot/Binding/Root/Resource; only strings, int, slices and *int. Preserve revision-1 bytes/admission/readback. |
| UC03 | manager.go updateTaskStatus: ErrorResponse Marshal error return | Three string fields; preserve task/event bytes and actual queue errors. |
| UC04 | manager.go succeed: Result Marshal error return | Six string fields; preserve DSN redaction, publication/event order and queue errors. |
| UC05 | manager.go failJob: ErrorResponse Marshal error return | Same closed DTO; preserve failure selection, events and queue errors. |
| UC06 | computeJobSignature: empty SHA sum check | Concrete SHA-256 construction always yields 64 hex characters; preserve exact digest inputs/output. |
| UC07 | computeJobSignatureFromPlan: empty SHA sum check | Same hasher; preserve plan order, managed key and plan-only identity. |
| UC08 | computeTaskHash psql branch: empty psqlTaskHash check | psqlTaskHashWithSchema always returns the same concrete SHA sum; retain actual input-read failures. |
| UC09 | computeTaskHash generic branch: empty SHA sum check | Same concrete hasher; preserve exact argv hashing. |
| UC10 | computeOutputStateID: empty SHA sum check | Same concrete hasher; preserve state ID bytes. |
| UC11 | projection AllocateCopy: crypto/rand.Read returned-error branch | Pinned Go 1.25.5 Read never returns an error and fills the buffer. Keep native cryptographic randomness and collision refusal; introduce no Reader override or panic boundary. |
| UC12 | ensureCacheCapacity: successful settings Enabled=false branch | loadCapacitySettings returns Enabled=true on every nil-error path; retain absent-config early return, real measurement/config/eviction errors and the existing status field. |
| UC13 | loadCapacitySettings: reserve<0 clamp after validation | Default reserve is nonnegative; negative overrides already refuse. Keep that refusal and all budget calculations. |
| UC14 | hasPGVersion: duplicate permission-error return | Both permission/non-permission subpaths return exactly false, err. Keep the one shared return, missing-file handling and all error identity. |
| UC15 | newLiquibaseViewSources: initialize the first project source directly | The first add sees a fresh empty map and cannot error; later new-volume insertions are external sources; existing-volume additions retain their source identity. Preserve all root/defaults errors, source naming/order, relative-frame refusals and pure lexical queries. |
| UC16 | remove unused projectionDirectory wrapper | Identifier search across all Go source/tests finds only its definition/comment. Keep projectionDirectoryWithOps and every native check. |
| UC17 | remove unused validateProjectionCopy wrapper | No caller or function-value reference. Keep validateProjectionCopyWithOps and complete-tree validation. |
| UC18 | remove unused prepareProjectionRemoval wrapper in both OS files | No caller/reference. Keep prepareProjectionRemovalWithOps, Windows readonly handling and non-Windows behavior. |
| UC19 | move the two standalone owner constructors unchanged to a *_test.go fixture file | The constructor cluster is referenced only by tests. Production selects owner metadata in selectLiquibaseProjectionOwnerLocked and checks directories outside projectionMu. Preserve constructor bodies, signatures, every existing test and all IO assertions. |

## Implementation and review boundary

The change retains existing component responsibilities, interfaces, wire/schema
fields, snapshot revision, source/CAS capability scope, replay policy and hashes.
Filesystem/SQL/runtime errors and meaningful source escape guards stay in place.
UC19 is an explicit test-fixture placement change, not a deletion of its scenarios.
No existing assertion is weakened or skipped. No new source-IO dependency or
provider callback is introduced.

Review: trace DTO leaves and custom methods; check SHA construction sites and
pinned standard-library Read implementation; check every settings return path;
search full identifiers including function-value references; compare the owner
constructor cluster with the actual service selection path. P0–P2 issues found
in review were resolved by limiting removal to the exact closed cases and
keeping live coordinate/refusal/IO branches. The UC prefix distinguishes cleanup items from native D01–D08. No known P0–P2 remains.

Review-only candidates and the exact unified diff are prepared in
[UC patch](../../coverage/issue173-uc-review-20261209-v1.patch). The nine-file
patch passes gofmt parsing and a read-only git apply check; constructor bodies
and signatures match byte-for-byte after newline normalization. Product/test
sources are unchanged by this preparation. This is not compile, runtime or
coverage evidence, and does not replace the required runtime qualification.

## Validation and completion

Following approval, update the ADR and audit architecture/README descriptions for
consistency, then apply only UC01–UC19. Existing tests already qualify the retained
observable contracts: complete admission/queue/worker suites, literal digest
vectors, exact full-cache identity cases, OA native-forwarding faults and the
new lexical/projection matrices. Run focused feedback, then separate complete
Windows/Linux engine and CLI qualification as required by changed inputs.
Recompute per-line coverage against the resulting source. Do not promise a
percentage from removed lines or combine profiles.

F13 public/native/performance and named #170/#171/gateway dependencies remain
under their existing requirements. Roadmap/PR readiness is recorded only after
all applicable gates are met. This approved supplement authorizes exact cleanup, not an
unbounded deletion list or a waiver of the 95% threshold.
