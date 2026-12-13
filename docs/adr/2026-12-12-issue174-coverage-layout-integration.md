# Preserve per-OS qualification with isolated Windows suites

- Conversation date: 2026-12-12, Asia/Novosibirsk; exact message timestamp unavailable.
- GitHub participant: @evilguest (41718235).
- Agent: Codex / GPT-6.
- Status: implementation detail of the approved #174 R01 programme; preserves the delivered #173 execution layout and existing assertions.

## Question and alternatives

#174 already requires same-source, same-OS default campaigns and separate native
proof. Delivered #173 isolates Windows prepare/queue in addition to fast/slow
jobs. Restoring the old workflow wholesale would undo that resource isolation;
keeping main wholesale would lose the approved R01 manifests, per-OS gates and
required native workflows. Combining three commands behind a forged single-command
manifest would obscure provenance.

## Decision

Restore R01 qualification and native jobs, preserving all eight current engine
matrix rows, the nonempty Bash command array, Windows serial execution and the
40-minute allowance for the two isolated suites. Other slow groups retain the
approved 20-minute allowance; fast groups retain ten minutes. Individual test
deadlines, assertions and durability requirements are unchanged.

The reporter accepts an explicit fast-slow layout (legacy/default, all OSes) or
windows-isolated layout (Windows only, exactly fast/slow/prepare/queue). CI always
selects the current layout explicitly; missing files cannot select the legacy
layout implicitly. Every contributor must bind the same revision/OS, a successful
exit and its raw SHA-256. Native profiles remain outside default gates. Existing
reporter cases/assertions remain; their approved complete/missing/foreign/failed
provenance families also cover the current four-contributor execution layout.

The required five native Liquibase workflows use the existing selectors and
verified JDBC bytes. Record PostgreSQL/Liquibase image identities before and
after execution and require equality. Native success is not a default coverage
substitute.

## Rationale and limits

This completes the already approved R01 scope after integration. It adds no
production boundary, recovery authority, test exclusion or coverage exception.
Remote CI qualification remains required. The reporter's current 33 cases pass
with 100% line coverage; the valid four-contributor control fails against the old
two-only reporter. Full engine/CLI evidence remains independently qualified.

The original [per-OS ADR](2026-11-18-issue174-per-os-coverage-campaigns.md) retains
its measurement decision; only its two-command Windows execution detail is
superseded by this integration record. The [Windows suite allowance](2026-12-12-windows-coverage-suite-allowance.md)
remains in force.
