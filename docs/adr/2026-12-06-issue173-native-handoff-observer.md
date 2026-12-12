# Issue #173: Native working handoff observer

- Conversation date: 2026-12-06, Asia/Novosibirsk; exact approval timestamp unavailable in message metadata.
- GitHub participant: @evilguest, numeric id 41718235.
- Agent: Codex / GPT-6.
- Question: approve the [bounded proposal](../architecture/issue173-native-handoff-observer-alignment-2026-12-06.md)?
- Alternatives: Retain the known observer failure; whitelist published IDs; destroy the transferred live result; or require the complete actual handoff receipt for historical clone DBs.
- Decision: user accepted both proposals ("оба предложения приняты"). Approve E16: exact transfer authority is the only clone DB exception. All runners/executors must disappear; independent inventory equality, normal deletion and zero-owned checks remain.
- Rationale: The delivered #89 path intentionally reuses the working database. Complete transfer authority distinguishes that published result from a leak.

This supplements the approved search-path design and E01–E15 alignment.
Review found no conflicting ADR: the source capture decision refines the existing
owner, and E16 preserves the delivered #89 working-instance handoff. No prior ADR
is superseded. The separate delivery split proposal is not approved by this decision.
