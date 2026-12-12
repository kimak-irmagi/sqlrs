# CLI consumer fixtures and exact captured resources

- Conversation timestamp: user consent on 2026-12-08; exact message time unavailable.
- GitHub participant: @evilguest, numeric id 41718235.
- Agent: Codex / GPT-6.
- Question: how to resolve three reused CLI test expectations contradicting
  the approved exact capture, relative resource and raw-token contracts?
- Alternatives: reverse those production contracts; remove conflicting checks;
  or align the fixtures and literal expectations while preserving all cases.
- Decision: the user approved LC01–LC03 in the
  [bounded alignment](../architecture/issue173-cli-consumer-reuse-alignment-2026-12-08.md).
  Make the CSV an actual master dependency and check exclusion of an unrelated
  root file; resolve the relative main through the staged workdir; preserve
  the raw space-only token in both search-flag forms.
- Rationale: all data, ordering, ownership and cleanup checks remain meaningful
  under the approved #173 contract. No public API, schema, product seam or
  recovery authority changes. Native success is not implied by these unit tests.

Earlier search-path decisions remain valid, including the October 27 native
characterization and subsequent public/component approvals. This decision
resolves reused fixture expectations and supersedes no architectural decision.
