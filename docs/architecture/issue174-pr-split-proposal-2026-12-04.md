# #174: reviewable PR split

Status: proposed review partition; no branch, commit, PR or scope change made.
Root AGENTS.md §4 requires proposing a split when the change is too large for
comfortable review. The current tree contains 154 new Go files / 27851 lines,
100 new Markdown documents, and 34 tracked-file changes (+702/-375 at inspection).
Most new Go is tests: CLI 2072 lines, sqliteconn 2590, queue 11416, prepare
9843 and other engine packages 1930. These counts describe the whole working
tree; they are not implementation or coverage credit for an individual PR.

Keep one approved programme and its requirements, with six review units:

| Unit | Concrete boundary | Dependency and review focus |
| --- | --- | --- |
| 1. SQLite panic and transaction ownership | `internal/sqliteconn`, store integration, queue `finalization_connection.go`, associated tests and accepted panic-boundary ADR/design | Optional driver interfaces, physical lease ownership, error preservation, no database/sql lock leak; actual SQLite and race evidence |
| 2. Owned IO and native access boundaries | Immutable FileOps/providers, service/projection handles, projectionMarkerIO/effectiveconfig factory, ManagedAccess and associated OA/W tests/docs | Builds on required transaction prerequisites; directory sync/reopen and native adapter wiring retain their approved contracts |
| 3. CLI coverage | Existing-test fixture adaptations and the 11 new CLI Go files: CI/CR/CF/CN cases and their approved plans | Independently reviewable from engine internals; CN05.1 remains dependent on #173 with all assertions retained |
| 4. Queue fixture and normal-history coverage | Shared real-SQLite fault connectors/seeds, admission/readiness/bindings/normal publication controls | Builds on unit 1; put every shared test helper before its users and retain real guarded histories |
| 5. Queue failure and settlement coverage | Selected/published disposal, retirement, lost-COMMIT/readback/failure matrices, 94-event metadata continuation and RF active-consumer controls | Builds on units 1/4; whole independent inventories, authority and same-pool reconciliation; RF discharged/closed prerequisites remain open |
| 6. Worker/provider/snapshot coverage and integration results | Remaining prepare/provider/other-engine tests, SB01–SB02, the exact four-file approved removals, programme/results and final evidence index | Builds on unit 2 and required helper prerequisites; the complete stack must retain all tests and acceptance gates |

Before applying the split, resolve file-level helper dependencies and keep each
review unit buildable. Do not copy coverage from the complete tree to a smaller
partition, infer a per-PR percentage, weaken a test or lower shared CI thresholds.
The current full Windows/Linux qualifications apply only to the complete frozen
combined-v15 source set. Actual partitions need checks appropriate to their
changes, with final qualification on the integrated stack. A red intermediate
gate remains red; this proposal is not merge authorization or a new waiver.

Include each component's approved design and ADR with its implementation.
Keep historical checkpoint results explicitly attributed to their original
source. Preserve the final evidence/index and unresolved requirement ownership
in the integration unit; no smaller PR may claim that #174 is completed.

Review checked programme preservation, source/test attribution, helper ordering,
component documentation, unchanged thresholds and CN/RF dependencies. No known
P0–P2 issue remains at the proposal level. Exact file/commit allocation and its
build verification have not been performed or claimed.
