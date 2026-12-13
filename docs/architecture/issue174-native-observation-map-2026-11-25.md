# #174: native observations for NW05/NW06

Status: all five required Linux native controls pass on the exact 763-file
`continuation-v7` source, with zero skipped/failed tests. The implemented
NW05/NW06 observations below have fresh native evidence at this checkpoint.
This is not overall R01 acceptance; later source changes require fresh final
qualification. No unit observer substitutes for this Docker evidence.

The approved coverage programme W04 reuses five real Docker controls. Existing
tests and their assertions remain unchanged. Their native fixture constructs the
production PrepareService with native ManagedAccess, real SQLite/access ownership,
copy StateFS, PostgreSQL and stock Liquibase; the explicit native opt-in must not
turn a missing prerequisite into a successful skip.

| Approved observation | Existing native evidence | Complementary default checks |
| --- | --- | --- |
| NW05 retained-planning DB admission/readiness and exact clone/DB tuple, no replacement | `TestPlanningDBHandoffDocker`: before first SQL, one actual DB allocation, generation/runtime/source/path/physical identity, readiness row and retired private planner capture; every child and final published instance use that same DB | Connected workflow, complete worker-port matrix and original startup refusals |
| NW05 fresh working DB after cached prefix | `TestPlanningDBHandoffDocker` and `TestMainPathLiquibasePrepareDocker`: public final-state/instance deletion retains real prefixes; the same recipe runs only SQL3. Handoff control counts two actual allocations (preview plus fresh working DB), rejects reuse of the empty preview, checks disposed preview ownership and real rows | FreshWorkflowReachedRefusals and helper/credential/session journal refusal matrices |
| NW06 stopped DB resume, successful child, managed proof, snapshot/quiescence and continued SQL | Production native path applies all three changes through one runner/DB; each retained prefix is restored and queried independently; real final rows and migration counts are checked. Native ManagedAccess verifies fresh connections and identities in the actual path | NormalStepOutcomeBoundary, connected access/DBMS/journal cuts and SnapshotPublicationAuthority |
| NW06 known nonzero result, ordinary failure and accepted cancellation retain exact ownership and clean before fallback | `TestMainPathLiquibaseKnownFailureDocker`, `TestMainPathLiquibaseCancellationDocker` and `TestStepResultMainPathNativeDocker`; real child/SQL/capture outcomes, exact journal transitions and actual container/file disposal | Alternate worker-port matrix, selected failure/cancellation lifecycle and retained-planning cancellation |
| Full successful publication and cleanup | Main-path and handoff controls check actual result DB identity, SQL contents, independent exact absence of temporary allocations before fixture fallback, capture-slot release and public deletion | Existing working-instance handoff and finalization inventories; no Native/default profile mixing |

Read-only prerequisites are saved in
`coverage/issue174-native-prerequisites-20261125-v1.json`. The JDBC artifact is
42.7.13 with SHA-256
`6e0e4cc2d8cae902084f8a2b18728b073a6fd9d1f87c9d8bff8f298c18185b93`.
The local PostgreSQL and Liquibase image IDs, repository digests, OS and
architecture are retained; they are not evidence that tests passed.

`coverage/run-required-native-qualification-20261125.py` wraps the exact-source
qualification command and requires all five native roots, no skipped or failed
test, verified source before/after, and unchanged JDBC bytes. It preserves the
raw Go command exit separately from qualification. Native profiles remain
separate from portable coverage. The receipt
`backend/local-engine-go/coverage/issue174-programme-2026-11-25-linux-native-liquibase-continuation-v7.native-qualification.json`
is qualified: all five roots passed, source was verified before/after, JDBC
bytes and image inputs remained unchanged. The matching `.prerequisites.json`,
`.command.json`, `.jsonl`, `.exit` and `.verification.json` retain provenance.
RF discharged/closed histories are separate observations and are not closed by
these five normal-path controls. See the
[full checkpoint](issue174-engine-checkpoint-results-2026-11-25.md) for remaining
module/package and CLI gates.
