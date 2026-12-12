# #173 review and delivery split proposal

Status: proposed review structure, not an approved split or a merge-ready stack.
Implementation continues in the existing isolated branch until a split is
chosen. This does not change the approved behavior, test inventory or gates.

The December 6 branch contains 37 modified tracked files (919 added / 654 removed
lines), plus 46 new Go files (7055 lines), 31 new Markdown files (4929 lines) and
14 new JSON files (1884 lines). These are working-tree counts, including tests
and historical design evidence, not a production-code size estimate. Under
AGENTS.md §4, propose three review units:

| Unit | Contents | Boundary and validation |
| --- | --- | --- |
| P1: pure foundations | Engine saved-binding codec and typed file-bearing properties adapter; CLI pure search selection/defaults parsing; their independent vectors and pure tests. | No caller activation, startup behavior, wire change or Runtime Go expansion. Must build against the current #89 base. Extract only genuinely independent definitions; do not introduce dummy callers to make the split compile. |
| P2: behavioral cutover | CLI collection, alias/ref/blob/discovery consumers together with engine resource binding, source projection, admission/effective identity and the startup revision gate; API/user documentation and every corresponding hermetic requirement/regression test. | Keep current admission and startup interpretation together. Do not merge a CLI that emits the new resource semantics against an engine that assumes the old all-absolute contract. No recovery dispatcher or historical-job metadata migration. |
| P3: qualification evidence | Pinned independent native comparisons, normal engine/reuse checks, reproducible Windows/Linux input manifests, detailed coverage and final acceptance/roadmap documentation. | Review separately, but require the applicable native and coverage gates on the combined stack before merging P2. Under the approved December 12 closure boundary, K2–K4/D04–D06 remain mandatory in #170/#171, outside #173 closure; no successful native continuation is claimed. |

P1 is preparatory and may be independently useful; P2/P3 form one acceptance
boundary. The split must not turn tests written before the implementation into
optional follow-up work. Each executable change carries its hermetic tests;
native qualification on the final stack remains mandatory. This is a review
proposal, not permission to delete historical evidence or change ready tests.

Review: the principal risk is accidentally separating behavior from admission
version enforcement, or treating a top-of-stack qualification failure as an
acceptable follow-up. The table prevents both. No known P0–P2 remains in this
proposed review structure. Actual extraction, compilation and qualification of
the proposed individual units have not yet been performed.

## December 11 scope checkpoint

The content-based branch inventory now contains 53 Go production files,
249 Go test files, 93 documentation files, one module/workspace file and ten
other files. These counts include modified and new files, fixtures and historical
approvals, not 406 new implementation files. Exact paths/hashes are retained in
`coverage/issue173-branch-scope-20261211-v2.json`. The P1/P2/P3 review proposal
above remains proposed; no extraction or independent qualification of its parts
has been performed. Combined ordinary coverage, normal/reference native and
public-project qualification passed; named cross-delivery prerequisites remain
open in the acceptance index. A branch-wide draft description is not approval
to merge or an assertion that the proposed parts already build independently.

December 12: the user approved the [closure boundary](issue173-closure-boundary-2026-12-12.md)
for the complete qualified branch. The P1/P2/P3 extraction above remains an
unimplemented review proposal, not a requirement to publish separate partial
deliveries. Its former cross-delivery #173 blocker is superseded only by the
approved ownership disposition; no technical case is deleted.
