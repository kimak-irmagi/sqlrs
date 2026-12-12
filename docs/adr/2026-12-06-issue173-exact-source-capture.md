# Issue #173: Exact engine source capture

- Conversation date: 2026-12-06, Asia/Novosibirsk; exact approval timestamp unavailable in message metadata.
- GitHub participant: @evilguest, numeric id 41718235.
- Agent: Codex / GPT-6.
- Question: approve the [bounded proposal](../architecture/issue173-engine-source-capture-proposal-2026-12-06.md)?
- Alternatives: Capture whole roots; stage a temporary host tree; add a shared runtime API; or extend the existing inputbundle owner with exact files and logical directories.
- Decision: user accepted both proposals ("оба предложения приняты"). Approve SelectedFile/PublishView and a private prepare closure collector with frozen selection, expected hashes, lookup/listing witnesses and captured verification. Existing SP11/SP12/SP18 approval remains valid.
- Rationale: The invocation sees only its supported source closure, while CAS and admission ownership remain with their current owners.

This supplements the approved search-path design and E01–E15 alignment.
Review found no conflicting ADR: the source capture decision refines the existing
owner, and E16 preserves the delivered #89 working-instance handoff. No prior ADR
is superseded. The separate delivery split proposal is not approved by this decision.

The provider-only no-FileOps restriction in the supporting proposal is superseded
by the [approved December 8 completion decision](2026-12-08-issue173-completion-proposals.md).
All collector source authority, expected hashes, witnesses and CAS ownership remain.
