# #174: integrated reader and retirement controls

Status: four approved J01/J02/P02/T02 test files are installed. Their exact
compiled Go/module input set is qualified by the passing Windows/Linux joint
overlays. This is focused qualification, not a new full-engine coverage rate.

The 767-file snapshot is
`coverage/programme-2026-11-25-continuation-v8-build-sources.json`, SHA-256
`c8cb646c97402314655122be12b1315e310b6f52c690c6a83ad5108cd1c04c35`.
The provenance file proves exactly four added tests relative to v7, no changed
or removed prior Go/module file. The integration receipt is
`coverage/issue174-programme-2026-11-25-readers-prune-integration.json`.
Its immutable inputs are byte-identical to the installed files. The source
closure proof checks every v7 Go/module hash and every one of the four overlay
replacements against v8; supporting differences are measurement documents only.
The qualification commands compiled the same Go/module set before installation,
so installation does not require repeating identical focused checks.

| File | Approved requirement |
| --- | --- |
| `issue174_lifecycle_pool_commit_test.go` | Current normal session/planning/binding/launch/cancellation writers: actual closed pool and lost real COMMIT reply, exact durable history, no replay. Error-returned completion/stopped evidence IDs remain informational locators, not authority. Fresh clock observations keep immutable old evidence and bounded new timestamps. |
| `issue174_lifecycle_input_refusal_test.go` | Missing required owners, invalid generation/runtime/time/exit/proof fail without consuming otherwise complete normal history or returning authority. No uninitialized-store fixtures. |
| `issue174_planning_reader_integrity_test.go` | Actual returned planning/result/projection/decision metadata corruption refuses with zero result, unchanged independent inventory and reuse of the same single-connection reader pool. No invented replay or cancellation history. |
| `issue174_capture_prune_matrix_test.go` | Normal publication A/reservation B, read/stream/real READONLY refusal, exact verifier ordering, lost COMMIT and unreadable settlement, prior receipt integrity and owner change after observation. Only the two owned prune tables may change. |

Prefixes under `backend/local-engine-go/coverage/issue174-programme-2026-11-25-`:
`current-readers-prune-overlay-v1` (Windows) and
`linux-current-readers-prune-overlay-v2` (Linux). Each passed **293 events,
zero failures and zero skips**, with exact immutable draft/runner/overlay hashes.
Counts include root/subtest events. The profile is selected-test evidence;
its percentage is not package or module acceptance. Verifier doubles prove SQL
metadata ordering only, never native filesystem/container absence.

Go formatting has canonical content on all four files; the prune file retains
its qualified Windows CRLF bytes, with an explicit CRLF/LF-only verification.
Old test assertions and product code remain unchanged. Initial unfinished draft
oracle corrections and a removed unused import do not qualify failed commands.
The final passing immutable inputs are the installed versions.

The [complete v7 engine/native/race checkpoint](issue174-engine-checkpoint-results-2026-11-25.md)
remains separate. No full v8 rate, profile union, completed RF prerequisite,
CN05.1/#173 resolution, roadmap completion or ready PR is claimed. The finite
programme remains unfinished; the two architecture/deletion proposals still
require their pending decisions.
