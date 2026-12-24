# State protection tests (#171)

Extract from the approved plan of 13 December 2026. This document covers part A. Selected state handoff belongs to B and interrupted job continuation to C.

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
