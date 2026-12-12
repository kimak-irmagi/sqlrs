# #173: bounded inputset fixture alignment

Status: all four changes approved by the user on December 5 and applied.
This supplements OT02/OT03/OT13 without changing the search-path design.
See the [approval record](../adr/2026-12-05-issue173-inputset-test-alignment.md).

The first implementation run passes 231 of 238 search-path test events. Five
leaf failures (plus two parents) are blocked by fixture ambiguity: the shared
fixture creates both `db/master.xml` and `shared/master.xml`, while the test
invocation selects both roots with the default duplicate ERROR policy. The
approved contract must reject that main resource before reading the injected
failure or reaching the positive include lookup. SP06 explicitly requires this
refusal, including for absolute coordinates. Silencing duplicate checks would
contradict that requirement.

Proposed exact supplement:

1. In `TestLiquibaseSearchPathLookupFailuresRemainFailures`, explicitly set
   `liquibase.duplicateFileMode=WARN` in this test's defaults fixture. Keep all
   five cases, both candidate files, cwd/workspace poison files, named injected
   failures, nonzero fault-hit assertion, original-error and empty-closure
   assertions. The selected db file remains first. The setting allows main and
   child read errors to reach their named boundary; permission errors still
   cannot trigger fallback.
2. In `TestLiquibaseSearchPathNestedResourceBases/relative_false` only, set the
   same explicit WARN policy. Preserve the selected shared child, exact ordered
   dependency/hash checks and both forbidden-fallback poison files. Other cases
   and all SP06 default/ERROR/WARN controls remain unchanged.
3. In `TestRewriteHelpersAndCollectDeclaredBranches`, change only the three
   empty-item/space-search rejection checks into exact ordered-root controls.
   Preserve the absolute provisional main-coordinate check, missing search
   operand, empty defaults error, and all tracker/collection assertions.
4. In `TestLiquibaseSecondPassSearchAndTrackerBranches`, replace only its
   initial rejection loop over empty and `one,,two` values with inheritance
   and ordered cwd-element controls. Resolver-error and all later tracker
   controls remain unchanged.

Items 3–4 are additional old-test contradictions outside the previously named
OT02/OT03/OT13 boundaries. Items 1–2 repair already-ready tests without relaxing
the product contract or their assertions. AGENTS.md §§2/4 require user approval.
The existing authorized amendments remain authorized and need no new approval.

Review: the explicit WARN policy is already admitted and separately tested in
SP06. It resolves fixture ambiguity without turning ERROR into first-match
lookup, deleting fault cases or manufacturing a passing failure boundary.
No known P0–P2 issue in this proposed bounded supplement.

Evidence: `coverage/issue173-inputset-selection-v1-20261205.*` and
`coverage/issue173-inputset-selection-v1-all-20261205.*`. These are failed
diagnostic commands, not qualification or full-module coverage.
