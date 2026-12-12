# Isolate heavy Windows engine coverage packages

- Conversation date: 2026-12-12, Asia/Novosibirsk; exact approval-message timestamp unavailable.
- User: @evilguest (GitHub ID 41718235).
- Agent: Codex / GPT-6.
- Authority: approved finite coverage programme and completion of issue #173 CI; backend instructions recommend per-package coverage execution.
- Status: execution-layout decision, validation pending in published-commit CI.

The aggregate allowance for the enlarged prepare/queue suites is superseded by
[the December suite allowance](2026-12-12-windows-coverage-suite-allowance.md).
All fixture, durability and package-partition decisions remain accepted.

## Question and evidence

How can the full Windows SQLite suites finish under the accepted CI ceiling?
Runs 48929601900, 48932654386 and 48937956762 hit the package-wide twenty-minute
timer. In the last run, prepare's current case had run for two seconds and
queue's for less than a second when the package alarm fired. Stacks showed
ordinary schema/SQL work; the repaired native sharing-denial cases passed.
The independent qualified Windows command ran packages serially: prepare took
729.316 seconds and queue 1014.197 seconds. These are execution diagnostics,
not a new product performance acceptance budget.

## Alternatives

1. Retry the same concurrent layout: leaves the observed contention unchanged.
2. Raise the CI package limit to forty minutes, matching the local command:
   conflicts with the accepted [twenty-minute CI ceiling](2026-09-16-memory-sqlite-test-fixtures.md).
3. Partition individual tests: introduces additional selection bookkeeping.
4. Run prepare and queue on separate Windows runners and execute the remaining
   Windows slow packages serially, retaining every test and the accepted ceiling.

## Decision and rationale

Choose option 4. Add Windows-only prepare/queue matrix rows. Remove exactly
those packages from the existing Windows slow row; retain the other OS package
lists and order. The fast row remains their complement. All Windows slow rows
use serial package execution and a twenty-minute package limit; other rows keep
ten minutes. No test selector, assertion, per-test deadline, durability setting,
fixture type or coverage threshold changes.

Each package appears exactly once per OS. Unique profile names retain the
existing coverage-engine prefix, and the merge job still waits for the entire
engine matrix and collects every matching profile. Validate YAML, all eight
shell rows, package partition completeness, limits and artifact collection.
The prior fixture/durability ADR remains accepted and is not superseded.
Review found no remaining P0–P2 in this execution layout; current-head CI is
still the completion condition.

## Shell compatibility correction

Run 48940994225 exposed the older macOS Bash behavior for an empty optional
argument array under nounset, before any Go test ran in those rows. Use a command
array that always contains `go test`, appending the Windows-only `-p=1` flag.
The package partition, limits and coverage arguments are identical. All eight
rows are syntax/dry-run checked with the host Bash and their command arrays are
asserted nonempty; actual macOS CI remains the compatibility proof. No Go source
or test assertion changes as part of this correction.
