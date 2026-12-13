# #174: remaining test alignment after #173

Status: RA01–RA05 accepted by the user: «Утверждаю RA01–RA05».
Decision date: 2026-12-12, Asia/Novosibirsk; proposal dated the same day.
Implementation and validation are in progress. The approved programme, S01, BP01–BP20 and OA01–OA07 remain in force.
This resolves integration contradictions without a new production boundary,
weaker assertions or excluded scenarios.

## Basis

#173 closed through PR #176; main is `1cee541ac253948fb680d5dbe3f28e1ef1a5f029`.
The original #174 tree is preserved as commit
`db6c233f880598094d3205270288bf8ffd9ab6b8` and the verified archive
`coverage/issue174-before-main-20261212-v1.zip`, SHA-256
`b2388e27d94370314d7bbf091054371ebd99d2797d32bb11dcc74db55029dd92`.

Reuse under different filenames produced duplicate declarations. The
[44-declaration audit](issue174-main-integration-declaration-audit-2026-12-12.json)
found 42 matching syntax trees, the unique old argument test, and one settlement
test with different connector wiring. Variadic-call/type-alias presence is
retained. Syntax comparison is not execution or coverage evidence. The engine
compile probe failed on duplicate prepare/queue declarations. Separately, the
complete sqliteconn package passed 205 test events without skips/failures on
unchanged package inputs.

## Exact changes

| ID | Existing test/declarations | Change and retained assertions |
| --- | --- | --- |
| RA01 | `TestIssue174LiquibaseArgumentForms/rewrite_{false,true}` | Retain both modes, spaced filename, exact log-level ordering, lock paths and update-count rewrite. Container mode requires relative `change log.sql`, one read-only parent mount at `/sqlrs/view/project`, that workdir and the exact resource binding. Host mode retains the absolute path and no mounts. These are approved #173 semantics. |
| RA02 | Same test, `remote-reference` | Replace successful classpath pass-through with `ValidationError`/`unsupported_resource` and a zero partial result, as required by #173. No remote resource becomes a local source. |
| RA03 | Same test: `rewritten-empty-search-item`, `windows-split-empty-search-item`, `windows-equals-empty-search-item`, `windows-alias-empty-search-item` | Retain all four cases and literal `.,,.`; require three original-cwd roots in order. Container mode checks logical roots, exact search argument and a single read-only mount. Windows mode checks original operand bytes, canonical flag spelling and no container mounts. This qualifies normalization, not native execution. The other four negative cases (missing root and three empty file operands) retain typed refusal and no partial result. |
| RA04 | `TestIssue174LiquibaseMalformedChecksumMetadata`, `searchConsumerOperand` and the six queue files below | Remove duplicate declarations only, using the existing identical names/cases/assertions in main. Full SQL/hash, errors, authority, cancellation and unchanged SQLite checks remain. Check every declaration/import mapping before removal; retain any unique declaration. |
| RA05 | `TestIssue174FinalizationReachedSettlementRefusals` | Preserve all ten ordinary caller-owned-pool cases under their current names. Extract a shared test procedure and add `TestIssue174ProtectedFinalizationReachedSettlementRefusals` with the same ten cases through existing ProtectConnector. All outcomes, operation counts, released borrower and SQLite inventory assertions are identical. Preserve both original configurations. |

## Duplicate file mapping

Queue paths are relative to `backend/local-engine-go/internal/prepare/queue`.

| Original #174 file | Retained declarations in main |
| --- | --- |
| `issue174_consumer_cancellation_test.go` | `issue173_constructed_consumer_cancellation_test.go` |
| `issue174_consumer_fixture_test.go` | `issue173_constructed_consumer_fixture_test.go`, `issue173_independent_inventory_helpers_test.go` |
| `issue174_consumer_observation_test.go` | `issue173_constructed_consumer_observation_test.go` |
| `issue174_consumer_transaction_test.go` | `issue173_constructed_consumer_transaction_test.go` |
| `issue174_disposal_observation_matrix_test.go` | `issue173_constructed_consumer_fields_test.go`, `issue173_field_observation_helpers_test.go`, `issue173_owner_association_test.go` |
| `issue174_finalization_settlement_matrix_test.go` | `issue173_reached_settlement_test.go`, plus protected configuration RA05 |

`prepare/issue174_liquibase_input_forms_test.go` retains the unique argument test
RA01–RA03. Its checksum test exactly matches
`prepare/issue173_checksum_fallback_test.go`. The sole function in
`frontend/cli-go/internal/app/issue174_search_operand_test.go` exactly matches
`liquibase_search_path_consumers_requirements_test.go`; existing CLI scenarios
are unchanged.

## Validation and review

After approval, build the revised tests, check existing-test contradictions,
then run focused and separate complete Windows/Linux engine and CLI commands
on frozen inputs. Do not combine independent command/OS profiles for acceptance.
Historical rates and failed commands retain their original scope. Native
PostgreSQL/Liquibase and race requirements remain; normalization is not a native
workflow proof.

Review checked the finite list, 42 identical declarations, four positive/four
negative table cases, logical names versus physical mounts, both settlement
configurations and independent literal expectations. Review correction: RA05
adds the protected configuration and preserves the ordinary one. RA03 does not
claim successful native execution. No known P0–P2 issue remains in this boundary.
AGENTS.md §§2/4 require the user's decision before changing existing expectations
or consolidating duplicate declarations.

## Application after approval

RA01–RA05 are applied. The focused Windows command passed 619 events without
failures or skips, with 1363 unchanged input files. All ten ordinary and ten
protected settlement cases passed; consumer positive/refusal assertions remain.
The contradiction recheck found no new conflict. This is not complete module
coverage; full Windows/Linux, native and race controls remain separate. Receipt:
`coverage/issue174-alignment-windows-20261212-v1.*`.
