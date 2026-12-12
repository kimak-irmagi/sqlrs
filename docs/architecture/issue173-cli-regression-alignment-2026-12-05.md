# #173: remaining CLI regressions and engine fixture constructors

Status: approved on 2026-12-06: “Утверждаю A01–A09 и два конструктора”.
The named CLI adjustments and the admission constructor replacement are applied;
the Initialize replacement also applies when importing the remaining approved
fixtures. Earlier OT approvals and the four December 5 adjustments remain valid.
This supplement preserves the approved search-path contract. Results below are
the historical diagnostic evidence motivating the proposal, not acceptance.

The first complete Windows CLI command retained 3070 pass / 21 skip / 13 failed
test events, exit 1, with all 533 frozen CLI/runtime/support inputs verified
before and after. Two failed events are parents. Its profile is diagnostic,
not passing acceptance. Nine leaf failures are old expectations/fixtures below;
one is a genuine discovery bug (root repeated in the generated resource name),
and one is the previously approved T01 spinner synchronization. Fix the product
bug and reuse the exact authorized T01; neither needs new test permission.

## Exact old-test supplement

| ID | Existing test | Bounded change; requirements retained |
| --- | --- | --- |
| A01 | alias `TestValidateLiquibasePathsAndRemoteRefs` | Split the positive repeated-search/remote-root fixture into valid one-option local-root controls. Use a valid changelog and an eligible cwd root. Keep both flag spellings, defaults resolution and missing-file checks; test classpath/HTTP and duplicate flags as refusals. Preserve independent multi-error aggregation with missing defaults plus two missing local roots. Raw URI helper-preservation controls stay unchanged. |
| A02 | alias `TestCreateEndToEndCoverage/prepare_liquibase_alias` | Give each spelling its own valid one-search-option creation. Declare a root containing main and preserve the resource name, image/type/path/rendered YAML checks and local root projection. Keep classpath/HTTP and duplicates as explicit no-file-created negatives. Other psql/run cases remain unchanged. |
| A03 | app `TestRebaseLiquibasePathArgs` | Change only relative changelog expectations to unchanged resource names. Preserve defaults/search rebasing, spelling and missing-operand helper controls. This pure projection helper does not authorize duplicate public options. |
| A04 | app `TestRebaseLiquibaseSearchPath` | Expect the retained blank element to bind the alias base in its original position; retain exact order of the other roots. |
| A05 | app `TestRunPrepareAliasLiquibaseResolvesChangelogRelativeToAliasFile` | Expect the unchanged relative resource operand; preserve actual HTTP request and exact alias-directory work_dir assertions. |
| A06 | app `TestRunPrepareAliasLiquibaseUsesSearchPathAsWorkDirForNestedAlias` | Correct the input's doubled root prefix to a root-relative resource. Expect cwd at the alias file directory, independent of the selected root. Keep the actual request, root coordinate and selected main checks; rename the misleading test if appropriate. |
| A07 | app `TestNormalizeLiquibaseArgsAdditionalBranchesCoverage` | Change only the space-only search-equals refusal into exact cwd-root acceptance. Preserve empty changelog/defaults, workspace escape, rewrite and conversion-error controls. |
| A08 | app `TestNormalizeLiquibaseArgsRewritesPaths` | Expect the original relative changelog resource; retain exact bound search roots. |
| A09 | inputset `TestLiquibaseCollectAndValidateAdditionalBranches/validate_long_and_equals_forms` | Exercise long/equals missing-path forms in valid separate invocations instead of one ambiguous stream containing repeated search aliases and an option used as a filename. Preserve each missing-path check, genuine missing operands and independent multi-error aggregation. Other subtests remain unchanged. |

These are not permission to change every path assertion. Additional semantic
contradictions still require review; no case is skipped or weakened merely to
obtain a green command.

## Mechanical setup adaptation for the approved engine SP tests

The extracted #89 base no longer exports the old accumulated-worktree setup
constructors. The unchanged admission test currently fails to compile at
`queue.InstallLiquibaseSchema`; no scenario assertion has run in that command.
Permit only equivalent fixture construction in the already approved SP01–SP24
tests and their setup helpers:

- Replace `queue.InstallLiquibaseSchema` with the current
  `queue.InstallLiquibaseMainPathSchema`, retaining the same owned transaction,
  error handling and actual final schema checks.
- Replace `managedstore.InitializeCommon(ctx, db, inventory, nil)` with the
  current `managedstore.Initialize(ctx, db, inventory)` on the owned test store.
  Preserve inventory, fresh/reopen, unchanged-data, owner and fault assertions.

This does not authorize new schema migrations, fabricated owner/absence proofs,
generic positive metadata backfilling, changed production guards or rewriting
expected outcomes. A case requiring lifecycle/recovery authority absent from
the extracted base remains an explicit unmet prerequisite; changing its
requirement is outside this permission. Other constructor/interface changes
need a concrete follow-up audit rather than an inferred blanket grant.

## Review and evidence

Review found no known P0–P2 issue in this bounded supplement: valid positive
inputs remain positive; unsafe roots/duplicate options become explicit negative
controls; logical cwd and resource identity are independently asserted.
The supplement changes fixtures/expectations, not the approved architecture.
AGENTS.md §§2/4 require approval before editing these ready tests.

Receipts: `coverage/issue173-cli-windows-v2-20261205.*` and
`coverage/issue173-engine-selection-admission-test-first-v2-20261205.*`.
The independent 150-event engine selection and 40-event codec commands passed;
they do not qualify current admission/startup or full module coverage. The
latest shared-CLI consumer command passed all 60 events with unchanged inputs.
