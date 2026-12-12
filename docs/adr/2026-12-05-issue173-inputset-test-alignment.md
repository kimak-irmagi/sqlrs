# Issue #173 inputset fixture and helper-test alignment

- Conversation date: 2026-12-05, Asia/Novosibirsk; exact approval timestamp is
  unavailable in the message metadata.
- GitHub participant: @evilguest, numeric id 41718235.
- Agent: Codex / GPT-6.
- Question: approve the four bounded changes in the
  [alignment plan](../architecture/issue173-inputset-test-alignment-2026-12-05.md)?
- Alternatives: keep contradictory fixtures; weaken required ambiguity checks;
  or correct only the named fixtures and helper expectations.
- Decision: the user answered “Утверждаю четыре изменения”. Apply precisely
  items 1–4: explicit WARN in the fault fixture and the one relative-false
  graph case, and exact new empty/space expectations in the two named helpers.
- Rationale: default duplicate-resource rejection must remain intact while
  fault cases reach their actual boundary. All cases, fault-hit/error/closure,
  order/hash assertions, poison inputs and independent ERROR controls remain.

This supplements OT02/OT03/OT13; it does not supersede their remaining controls,
authorize further old-test changes or grant product/native qualification.
Review of existing search-path ADRs found no design contradiction: the earlier
native semantics and bounded test-approval decisions remain valid.
