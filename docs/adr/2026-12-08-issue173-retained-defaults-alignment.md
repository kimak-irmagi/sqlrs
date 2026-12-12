# Retained defaults fixture and compound identity

- Conversation timestamp: user consent on 2026-12-08; exact message timestamp
  unavailable. This records the actual date without inventing a time.
- GitHub participant: @evilguest, numeric id 41718235.
- Agent: Codex / GPT-6.
- Question: how to resolve the reused retained-defaults test expecting the old
  mount and properties-only digest against the approved revision-1 binding?
- Alternatives: restore the obsolete production contract; omit the conflicting
  cases; or align this fixture and its identity oracle with #173.
- Decision: the user approved RD01–RD02 in the
  [bounded alignment](../architecture/issue173-retained-defaults-reuse-alignment-2026-12-08.md).
  Prepare valid inputs first, preserve all seven captured-view scenarios and
  immutable-view assertions, independently check the compound digest and add
  a binding-sensitive refusal control.
- Rationale: this preserves the original settings requirements while testing
  the approved source mapping and versioned effective identity. It grants no
  queue, runtime or recovery authority and changes no product interface.

Earlier #173 source-capture and compound-identity decisions remain valid.
This resolves a reused test expectation, not an architectural reversal.
