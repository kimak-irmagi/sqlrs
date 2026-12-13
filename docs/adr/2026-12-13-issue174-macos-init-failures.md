# Qualify the remaining macOS initialization error boundaries

- Conversation date: 2026-12-13, Asia/Novosibirsk; exact message timestamp unavailable.
- GitHub user: @evilguest, numeric ID 41718235.
- Agent: Codex / GPT-6.
- Status: accepted: «Утверждаю AM04–AM06».

## Question and alternatives

AM01–AM03 passed on actual macOS, but the complete command measured app at
4606/4849 (94.9887%), one covered statement short of the exact 95% minimum.
The estimated gain was too large. Options were to add requirement-based tests,
round the result, weaken the gate, or credit another command/OS. Only the first
preserves the approved acceptance rules.

## Decision

Implement all three cases from the [accepted amendment](../architecture/issue174-macos-init-failure-amendment-2026-12-13.md):
AM04 malformed isolated user configuration before discovery; AM05 required
configuration re-read after external removal during an update; AM06 provider
output failure after successful remote configuration publication. Keep positive
controls, exact error identity/category and file preservation assertions.

AM06 is the provider-output case at init.go line 396. The discarded draft
atomic-write obstruction case is not approved by this decision and is not
implemented. No old tests, product code, interfaces, skips or thresholds change.

## Rationale and compatibility

The three reachable returns belong to the file with the largest measured
remainder. Test existing public requirements rather than arbitrary internal
statements. Qualification still requires an actual full macOS command and exact
profile provenance. The earlier AM decision and #174 completion boundary remain
in force; this decision approves their additional measured test iteration.
