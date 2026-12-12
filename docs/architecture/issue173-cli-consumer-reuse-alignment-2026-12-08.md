# #173: exact CLI consumer reuse alignment

Status: LC01–LC03 approved by the user on 2026-12-08. The preceding F12
feedback command passed 322 events and failed eight events (six leaves and
their two parents). The approved fixture/oracle alignment below resolves those
contradictions without product changes. Validation results are recorded separately.

The F programme permits consumer reuse but explicitly reserves changed ready
expectations for a separate decision under AGENTS §§2/4.

| ID | Exact test and contradiction | Approved bounded correction |
| --- | --- | --- |
| LC01 | `TestIssue89CNLiquibaseBlobArtifacts`, all four CN05.1 flag/defaults forms: an empty master has no edge to `search/data.csv`, yet the test demands that file in the exact captured closure. Approved #173 captures selected dependencies, never an entire root. | Give the master an actual `loadData file="data.csv"` changeset resolved through the selected search root. Retain all four cases, staged CSV/defaults/main checks, resource-name/ordered-root/workdir checks, cleanup and original/foreign sentinels. Add an unreferenced file inside the search root and assert it is absent from staging. |
| LC02 | `TestIssue89RefBlobCleanupOwnsOnlyItsStage/liquibase`: assumes the last emitted main operand is an absolute host path; #173 deliberately retains the relative resource name `master.xml` and supplies the staged workdir separately. | Assert the literal relative resource name, resolve it against the emitted workdir, then apply the same owned-namespace/content checks. Preserve the psql case, repeated cleanup, exact original source bytes and unrelated sentinel. |
| LC03 | `TestIssue89LiquibaseRebaseResourceKinds`: expects the generic rebase helper to collapse the raw space-only middle token to an empty string. The current #173 helper preserves that spelling while the higher binding layer interprets the blank root against the original cwd. | Change only the literal expected middle token from `,,` to `, ,` in split/equals expectations for both search spellings. Keep all absolute/relative/remote operand and argument-order checks. Existing public URI refusals and original-cwd blank-root controls remain. |

Alternatives: copy unrelated root contents, emit absolute main operands, or
normalize raw helper tokens to satisfy the old fixtures; those reverse approved
#173 contracts. Dropping cases/assertions would lose the required consumer
checks. The proposed fixture/oracle alignment preserves those requirements and
strengthens exact-selection observation.

Review: no API, binding encoding, schema, product seam, cleanup authority or
native-success claim changes. The CSV remains a real selected dependency;
foreign root contents stay excluded. All original cases and meaningful checks
remain. No known P0–P2 remains in this bounded proposal. Other F work continues.
