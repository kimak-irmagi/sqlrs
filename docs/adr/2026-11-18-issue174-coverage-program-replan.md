# Replace incremental refusal batches with a coverage closure plan

- Conversation timestamp: 2026-11-18, Asia/Novosibirsk; exact reply time unavailable.
- GitHub participant: @evilguest (41718235).
- Agent: Codex / GPT-6.
- Status: accepted user direction to replan; the new technical proposal is pending.

## Question and alternatives

Continue NW10–NW12 and similar small batches, or first construct a complete,
quantified plan addressing shared fixtures, reachability and measurement?
The user rejected NW10–NW12 because repeated gains of roughly 0.39 percentage
points would require an impractical number of iterations.

## Decision and rationale

Do not implement NW10–NW12 under its rejected proposal. Prepare the complete
[closure programme](../architecture/issue174-coverage-program-2026-11-18.md),
including all remaining blocks, requirement families, infrastructure bottlenecks,
numeric feasibility budgets, named scenarios, acceptance and stop conditions.
Previously passing tests and frozen evidence remain unchanged.

The proposed native managed-access dependency, expanded test families and CI
changes require approval; this decision authorizes planning only. Earlier ADRs
on fixture adaptation, native limits and exact session locators retain their
requirements. No contradictory prior technical decision is superseded.
