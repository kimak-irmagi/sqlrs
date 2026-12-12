# #173: omitted relativeToChangelogFile and public fixtures

Status: approved by the user on 2026-12-08 (Asia/Novosibirsk; exact message timestamp unavailable). ND01–ND03 and the two exact RF01/RF02 fixture amendments are authorized.

## Reproduced discrepancy

Prepared the approved D07/D08 fixture code and embedded byte-identical existing
schema/checksum oracles plus immutable Git-blob manifests. Inputs are the pinned
JHipster and MobilityData revisions already named in SP22. Original upstream
files are not edited or executed as programs.

The corrected D07 explicit-roots command reaches all independent native
JHipster 5.0.3 assertions: actual migration, fixed schema/checksums, exact raw
DATABASECHANGELOG resource names, and literal seed users/authorities/relations.
It then fails **engine admission**, before product SQL, with
`Liquibase resource not found in selected roots`. This command is a failing
diagnostic, not passing SP22 or coverage evidence:
`coverage/issue173-public-native-windows-preparation-v3-20261208.*`.
The earlier two preparation commands stop at an invalid command-scoped flag
position and do not qualify any product behavior.

The engine `newLiquibaseSourceRef` and CLI `boolish.useChangelogDir` currently
treat an omitted attribute as true. JHipster's unchanged initial schema refers
to `config/liquibase/data/*.csv` without that attribute. Native resolves those
names from the search roots; the current collector instead searches below the
containing changelog directory.

Independent pinned update-sql experiments put different literal markers at the
root and next to `db/master.xml`. For **include, includeAll, sqlFile, loadData,
loadUpdateData**, both 5.0.3 and 5.0.4 choose root marker 1701 when the attribute
is omitted, not adjacent marker 1702: 10 successful reference observations.
`coverage/issue173-relative-default-reference-v2-20261208/results.json` retains
commands, input/output SHA-256 and exact-owned-container cleanup. Additional
explicit true/false and missing-root controls are retained separately in v3;
their final outcome is recorded in the completion supplement.
These are independent reference observations, with no product/coverage credit.
The initial experiment omitted the XML schema declaration and is retained as
invalid setup, not a native lookup result.

## Proposed contract correction

For all five supported constructs, an omitted `relativeToChangelogFile` uses
the effective ordered search roots, exactly like explicit false. Explicit true
uses the containing logical changelog directory within existing source
containment. Neither omission nor a failed root lookup grants a cwd/adjacent/
mount-root fallback. Preserve explicit true/false behavior, original bytes,
resource names, declared roots, duplicate policy and canonical ordering.

This corrects the retained default in both collectors and supersedes the
source-ref comment claiming that default was approved. It changes no CLI/API
syntax, SQL schema, public fields, saved root selection or ownership boundary.
It does not authorize migration/replay of old unfinished jobs. Restore must
still validate its saved CAS view before image resolution. Correct main-file
bytes, including whether the attribute is present, remain part of input identity.
This is not permission to normalize distinct changelog bytes to the same hash.

## New finite test list

| ID | Cases and observations |
| --- | --- |
| ND01 | CLI and engine collection: five constructs × XML/JSON/YAML × omitted/false/true. Literal different root/adjacent leaf bytes identify the selected dependency; includeAll has fixed named children/order. Omitted and false select the same dependency names/bytes; true selects the adjacent ones. Main bytes/hashes stay distinct when their attributes differ; no whole-bundle/fingerprint equality assertion across changed main bytes. Preserve existing duplicate/resource-name controls. |
| ND02 | For all five constructs, a valid adjacent candidate cannot rescue an omitted/false root miss; explicit true is the adjacent positive control. A valid root with no adjacent candidate is the inverse control. Exercise existing source containment, ordered/repeated/empty roots and denied reads without adding a fallback. Independent native missing-root and explicit-attribute controls anchor expectations; do not infer them solely from a product helper. |
| ND03 | Run the unchanged public D07/D08 scenarios through normal admission/capture/CAS restore and actual product migration, both explicit roots and empty CLI override with captured defaults. Compare independent native and fixed full oracles plus raw resource identities, literal JHipster seed rows, real cache/reuse and normal cleanup. Current positive failure becomes green; upstream changelogs are never patched to make the test pass. Re-run existing H/C/native negatives and full affected suites. This reuses approved SP22 rather than inventing a smaller fixture. |

## Two exact ready-fixture amendments requested

| ID | Named test and precise edit | Preserved assertions |
| --- | --- | --- |
| RF01 | CLI `inputset/liquibase/liquibase_test.go`, `TestCollectIncludesDefaultsFileAndYamlChangelog`: add `relativeToChangelogFile: true` to the YAML include of `child.sql`. | Three entries, defaults/main/child order and exact existing paths; the original containing-directory scenario remains. No expectation or case removal. |
| RF02 | Engine `prepare/liquibase_source_closure_requirements_test.go`, `TestLiquibaseSourceClosureSupportedFormats`: add `relativeToChangelogFile="true"` only to the shared nested child's `sqlFile path="rows.sql"`. | Every XML/JSON/YAML/SQL case, exact closure paths, exclusion of private bytes and witness recheck. The SQL leaf control remains. No expectation or case removal. |

Static audit found no other ready assertion requiring the wrong implicit
containing-directory rule. Root-level fixtures have the same location under
either rule; explicit true/false and parser-field tests remain unchanged.
If execution identifies another contradiction, preserve it and request an exact
additional disposition rather than using RF01/RF02 as blanket permission.

Review: covers both deployment units and all three structured formats; uses
independent native expectations; retains original upstream bytes and distinct
main-file hashes; explicitly bounds old-test edits; changes no persistent or
cleanup authority. This correction takes precedence over coverage work once
approved. No known P0–P2 remains in the proposed correction; final native
control results are attached before the approval request.


## Completed controls and repeat review

Reference v4 completed all 30 controls: each construct/version selects adjacent
1702 with explicit true and root 1701 with explicit false; omission with only
an adjacent candidate refuses. Together with v2 this is 40 matching reference
observations, not 40 passing Go tests. No fallback is inferred merely from a
positive hit. All exact-owned reference containers were removed, followed by
an independent zero-container inventory. The partial v3 experiment placed the
SQL-file attribute on the wrong field; it is retained as preparation diagnostic
and is not counted in these 40 observations.

Repeat review found no remaining P0–P2 in this proposal. Ready fixtures remain
unchanged. Full counts, limitations and evidence links are in the
[completion results](issue173-completion-baseline-results-2026-12-08.md).
