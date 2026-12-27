# State protection tests (#171)

Extract from the approved plan of 13 December 2026. This document covers parts A and B. Selected state handoff belongs to B and interrupted job continuation to C.

### PR A: state protection and removal

| ID / exact selector | Requirements and independent outcome |
| --- | --- |
| A01 / `TestIssue171A01DescriptorOwnership` | CC09 DF08. Independent child owns OS descriptor; contender cannot enter until actual release; old timestamp never grants ownership; callback and foreign bytes preserved on refusal. |
| A02 / `TestIssue171A02PublishedOutputOwners` | CC04. Peer connection and two file reopens prove exact durable ownership and actual query plan; each independent pin survives another owner ending. |
| A03 / `TestIssue171A03IndependentProtection` | CC04 CS08. Queue and deletion-facing SQLite protection agree on the same real rows; no missing owner permits physical deletion. |
| A04 / `TestIssue171A04AdmissionRemovalOrders` | CC09 DF02. Barrier at final reference read; losing positive admission/removal actually waits; no SQL, clone or succeeded task after lost source. Selection/handoff routes are B03/B04; early negative preflight is distinct. |
| A05 / `TestIssue171A05StateDeletionFence` | DF01 DF03 DF04 LC16. Final pin/descendant/instance recheck precedes bytes; force cannot bypass it; existing blocked reasons and connection precedence remain; real managed construction is required. |
| A06 / `TestIssue171A06RemovalStartBoundary` | DF06. Five DF06 cuts retain their independent oracle: untouched pre-start, readiness revoked before backend entry, unready residuals after partial effects, peer read distinguishes metadata rollback/commit. Test statefs primitive and both actual deletion callers. |
| A07 / `TestIssue171A07UnreadySourceRefusal` | DF06 CC09. A surviving metadata/seal row never advertises damaged bytes; inspect payload/marker, no new reference, no runtime start and no manufactured ready marker. |
| A08 / `TestIssue171A08ManagedDeletionWiring` | DF07. Real engine construction injects prepare fence; two actual opens retain the same policy; a fake standalone store is not the positive control. |
| A09 / `TestIssue171A09DeletionHTTPContract` | DF07. Real deletion path preserves existing HTTP shape/reasons and sentinel bytes; test route plus real managed pin authority, not a stubbed response. |
| A10 / `TestIssue171A10DisjointDeletionNative` | DF05. Pause actual native instance retirement; another independent state admission acquires common exclusion and progresses before release. Inventory both owners before fallback cleanup. |
| A11 / `TestIssue171A11CapacityOwnership` | CC12. Real filesystem accounting and foreign eligible bytes drive capacity; protect all live outputs, allow temporary overshoot and block new suffix/instance while pressure persists. |
| A12 / `TestIssue171A12CurrentStorageContract` | CS01 CS02 LC01 LC02 JF01 JF02 UP20 UP21. Reuse unchanged current MainPathInstallation tests and complete schema guards. Historical component-only upgrades are #172 infrastructure obligations, not permission to install prototype catalogs or invent DDL on validation-only opens. |

### PR B: selection, handoff and RF01

| ID / exact selector | Requirements and independent outcome |
| --- | --- |
| B01 / `TestIssue171B01SelectionAdmission` | CS03. Every CS03 registry variant remains mandatory; production method plus eligible direct SQL guards bind exact session/clone/generation/execution/target; repeated identical call preserves first choice and time. |
| B02 / `TestIssue171B02SelectionSettlement` | CS04. No destructive callback until durable exact selection is proved; independent SQLite sees actual outcome; indexed query ignores unrelated terminal history cost. |
| B03 / `TestIssue171B03SelectionRemovalOrder` | CS05. Both winner orders reach actual shared fence. Target is durably pinned before retirement, and a disjoint job progresses while native retirement waits. Native variant is separately required on both Docker routes. |
| B04 / `TestIssue171B04CacheHandoff` | CS06 CS10. All 68 CS06 cuts and eight CS10 variants from the frozen registry apply, not a product. Reconcile complete literal selection/task/predecessor/successor tuple; one successor, no target reselection/SQL and no native work under exclusion. |
| B05 / `TestIssue171B05OutcomeOrdering` | CS07 JF03 JF04 JF06 JF07 LC13. Preserve all referenced finite observations. Transaction winner freezes new work; later observation cannot overwrite original outcome/disposition or fabricate a child result. |
| B06 / `TestIssue171B06AllOwnerRetirement` | JF05 LC10. Read complete owner set; valid current queue methods and exact outside-SQL observations retire each owner; unknown create or unverifiable absence remains recovery_required. Preserve every independent source pin. |
| B07 / `TestIssue171B07TerminalSelectionRelease` | CS07 JF09 LC17. Release and full terminal bundle are one real transaction; rollback retains pin; committed retries preserve original release/outcome/time/events/lease expiry; no circular terminal-before-release prerequisite. |
| B08 / `TestIssue171B08RF01HistoricalReads` | RF01. Production writers create legal histories under intact guards; new read-only reader returns every original/selection/disposal/successor or release field against independent literals; no new pin or cleanup authority. |
| B09 / `TestIssue171B09HistoryAuthorityRefusals` | RF01. Use reader fault/observation seams where guards correctly prevent corruption; do not disable schema constraints. Historical success and active-cleanup refusal are separate assertions with unchanged journal/file inventories. |
| B10 / `TestIssue171B10DischargedOwnership` | CS08 LC19. All eleven CS08 variants remain; history alone is not a permanent target pin; deleting one history cannot delete another owner bytes, and later worker cannot recreate projections. |
| B11 / `TestIssue171B11RetiredSessionHistory` | RH01 RH02 RH03 RH04 RH05 RH06 OT25 NS04. Publish SQL1, select independent SQL2 donor after exact stop, clean private captures and transfer to planned SQL3 successor. No fake SQL2 success, no hidden live successor; preserve SQL1 history. This does not isolate retired-row predicate alone. |
| B12 / `TestIssue171B12HandoffNative` | JF12 LN01 CS05. Real Docker/PostgreSQL data and invocation counts, exact current/historical identities and donor bytes; inspect inventory before fallback; preserve unrelated owner and remove owned temporary resources. |
