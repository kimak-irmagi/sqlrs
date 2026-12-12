# Issue #173 bounded regression alignment approvals

## Decision 1: A01–A09 and two fixture constructors

- Conversation date: 2026-12-06, Asia/Novosibirsk; exact approval timestamp is
  unavailable in the message metadata.
- GitHub participant: @evilguest, numeric id 41718235.
- Agent: Codex / GPT-6.
- Question: approve [A01–A09/setup](../architecture/issue173-cli-regression-alignment-2026-12-05.md)?
- Alternatives: retain contradictory fixtures; weaken the new contract; or
  correct only named fixtures/expectations and equivalent setup constructors.
- Decision: “Утверждаю A01–A09 и два конструктора”. Apply precisely the named
  amendments. Use InstallLiquibaseMainPathSchema and Initialize in the approved
  SP fixtures while preserving real transactions, ownership, faults and reopens.
- Rationale: retain every observable requirement against the isolated #89 base.
  Missing recovery/lifecycle authority is still an unmet prerequisite, never a
  reason to invent metadata, change guards or weaken the expected outcome.

## Decision 2: H01–H02

- Conversation date: 2026-12-06, Asia/Novosibirsk; exact approval timestamp is
  unavailable in the message metadata.
- GitHub participant: @evilguest, numeric id 41718235.
- Agent: Codex / GPT-6.
- Question: approve [H01–H02](../architecture/issue173-alias-helper-alignment-2026-12-05.md)?
- Alternatives: retain permissive malformed helper fixtures; add a second parser;
  or use real valid positives plus explicit duplicate/URI/missing-operand refusals.
- Decision: “Утверждаю H01–H02”. Preserve exact successful projection controls
  and every prior scenario. Bind the retained blank root to the original cwd.
- Rationale: helper tests must reflect approved selection and alias semantics;
  raw URI projection controls do not authorize public URI admission.

These decisions supplement the earlier OT and December 5 inputset alignment.
Review found no contradiction with existing search-path ADR decisions. They
grant no native qualification, broad fixture edits or product architecture change.
