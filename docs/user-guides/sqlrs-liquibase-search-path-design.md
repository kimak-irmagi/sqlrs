# Liquibase search-path compatibility: approved CLI contract

Status: public contract approved by the user on 2026-10-27; reference
characterization completed on the same date. Component and test approvals are
recorded in the linked amendment and test plan. Implementation and qualification
are ongoing in #173; see the [December 5 branch checkpoint](../architecture/issue173-resumption-2026-12-05.md).
The contract below is not a claim of fully qualified released behavior.

## Scope and reference

The user agreed to characterize pinned Liquibase versions and follow their
native behavior rather than preserve an arbitrary sqlrs restriction. The
reference versions are the existing official 5.0.3 and 5.0.4 distributions,
identified by core/dependency hashes in the
[reference evidence](../architecture/liquibase-search-path-reference-evidence-2026-10-27.json).
No new CLI flag, API field or version whitelist is proposed. Support for
`latest` and other user-selected tags is not withdrawn; these observations
qualify only the two measured versions, not every possible image.

Characterization ran 26 Java resource-accessor cases and 44 real CLI validations
using offline PostgreSQL URLs and owned temporary inputs. No database server,
SQL migration execution, Docker container or actual project data was involved.
The Java API probe deliberately supplied a cwd default accessor; it does not
represent the CLI's whole default classpath. The public target is native CLI
behavior, not blindly passing strings to the Java constructor.

## Public syntax

Existing `--search-path` / `--searchPath` and split / equals forms remain the
sqlrs input spellings. No new public setting is introduced. For example:

```text
sqlrs prepare:lb --liquibase-version 5.0.4 -- \
  --search-path="db,,shared" --changelog-file=master.xml update
```

Use shell quoting to preserve empty arguments and literal spaces. The reference
CLI probes used the canonical equals spelling passed as one exact process
argument; all sqlrs spellings still need their own implementation tests. Rules
apply consistently to prepare, plan, cache explain and the shared input views
used by diff and aliases; Git reference modes must not change their meaning.

## Approved effective-value rules

| Input value | Reference CLI behavior / approved sqlrs interpretation |
| --- | --- |
| Parameter absent | Does not override a lower-priority configured value; with no value configured, existing default search behavior applies. |
| Exactly empty string, `--search-path=` | Like no command-line override: lower-priority defaults-file searchPath still applies. With no such setting the CLI uses default search behavior, including its own default accessors. It is **not** equivalent to explicitly selecting only `.`. |
| One or more ASCII spaces | An explicit cwd search root, not omission; this overrides a defaults-file value. |
| `db,,shared` or `db, ,shared` | Ordered roots `db`, logical cwd, `shared`. |
| `,db` | Ordered roots logical cwd, `db`. |
| `db,` or `db,,,` | Only `db`: genuinely empty trailing parts are discarded. |
| `db, ` | Ordered roots `db`, logical cwd: the space-containing trailing part survives splitting before trimming. |
| `,` or `,,` | Explicit empty root list, not omission/default cwd. A changelog unavailable without search roots fails lookup; do not silently add cwd as a fallback. |
| `.` | Explicit logical cwd only, not the default accessor set. |

Both measured CLI versions agree on these distinctions. The classpath-only
probe distinguishes omitted/exactly-empty CLI values from spaces/`.`; a second
defaults-file probe shows that omitted/exactly-empty values retain an existing
`liquibase.searchPath=db`, while spaces/`.` override it.

This is a lookup contract, not an instruction to import an arbitrary host JVM
classpath into sqlrs. The currently supported resource schemes remain unchanged.
Default resources belong only to the approved captured inputs and trusted runner
image. Host Java installations, drivers, classpaths and custom extensions are
not new input sources.

## Logical cwd and execution projection

An empty retained list element means the same logical base as an explicitly
written `.` for that particular invocation. Existing raw/alias base rules remain
unchanged. With `--ref`, this is the corresponding base in the selected revision;
blob mode materializes that directory from the selected source, not live files.
It never means the engine process cwd, a guessed repository root, or the
Liquibase container's incidental startup directory.

Bind that root before staging/mount rewriting. Preserve root order and the
absence/explicit-list distinction through collection, cache explanation and
execution. Captured dependencies and the resolved execution identity must
reflect the same effective roots; changing lookup roots must not accidentally
reuse an incompatible cache result. Existing changeSet resource-name/path rules
remain in force.

The engine's private `/sqlrs/mnt` addressing root must not make a changelog
discoverable where the effective user search roots would not find it. Component
design must reconcile this with the existing common-mount ADR; this contract does
not remove required read-only mounts or adopt a particular internal representation.

## Normalization constraints

### Absolute changelog coordinates

Additional public-scope decision approved on 2026-10-27: an absolute changelog
coordinate must be inside an eligible logical search root. With an explicit
root list these are the selected roots; with no configured list the eligible
local root is the bound invocation directory. An explicit zero-root list
provides no eligible local root. Containment uses the existing source/workspace
boundary checks, not a lexical string prefix or an incidental server path.

The approved component design maps the absolute coordinate to a resource name relative
to the first eligible root in declared order and rechecks ambiguity across the
effective roots; these projection details are approved but not implemented.
A file outside every eligible root
is a lookup error, even if captured for some other reason. Do not add its
parent or a private common root implicitly. The user chose this restriction
over preserving the old broad-search acceptance of outside-root files.
This is an intentional compatibility change, not evidence that native
Liquibase accepts arbitrary host absolute names. Existing positive tests
affected by it need explicit review/permission in the next test amendment.

### Raw list parsing

Defaults-file alias precedence was clarified and accepted on 2026-10-27:
after last assignment within each key and native defaults-provider
normalization, choose the first nonempty `liquibase.searchPath`, then
`searchPath`; otherwise inherit. An empty prefixed key does not suppress a
nonempty unprefixed key. Defaults-provider whole-value trimming precedes list
parsing, unlike raw CLI values. These approved rules are not yet implemented;
see the [component design](../architecture/liquibase-search-path-component-amendment.md).

Do not trim the whole raw list before splitting. Handle exactly-empty CLI input
at the configuration-precedence boundary, then emulate the observed list split:
split on commas, discard truly empty trailing parts, trim each retained part
using the reference Java ASCII-control/space trim semantics, and map retained
empty parts to logical cwd. In particular, trimming first would incorrectly
make `db, ` behave like `db,`.

Do not use Unicode-wide trimming or remove blank elements indiscriminately.
Do not turn an explicit zero-root list into an absent argument. A list emptied
by splitting may still differ from a missing option. Source-specific parsing of
defaults files/environment is not characterized completely by these CLI probes;
the existing admitted-source/precedence policy must be audited before claiming
equivalence for those sources. No process-global host environment is newly
admitted by this proposal.

## Next approval stages and limits

The public contract and the revised [component/API/admission-JSON design](../architecture/liquibase-search-path-component-amendment.md)
are approved on 2026-10-27. Design and test approval stages below are complete;
implementation and complete qualification remain open:

1. Completed: architecture/README consistency review and revised component
   design approved. No remote izess implementation belongs here.
2. Completed: existing fields retained; behavioral API amendment approved,
   including preserved relative resource operands and distinct lookup modes.
   The coordinated change is recorded in izess issue #135.
3. Completed: [test amendment](../architecture/liquibase-search-path-tests.md) approved on October 28. Include CN05.1,
   public normalization/validation, old rejecting tests, helper-level rewrite
   controls, aliases, Git/blob projection, source capture and engine lookup.
   Only the enumerated OT changes and separately recorded supplements are
   authorized; additional contradictions still require explicit approval.
4. Implement only after those stages; run four full client regressions, engine
   qualifications and fresh separate coverage measurements.

This reference experiment is not a product acceptance test, performance result,
coverage increase or #89 closure. Native current-container behavior, source-only
configuration matrices, other versions and recovery remain separate checks.
