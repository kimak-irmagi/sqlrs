# Remove impossible errors over closed JSON encoding types

- Conversation timestamp: proposal recorded 2026-11-18T15:57:47Z; approved 2026-11-19, Asia/Novosibirsk (exact approval time unavailable).
- GitHub participant: @evilguest (41718235).
- Agent: Codex / GPT-6.
- Status: accepted: «Утверждаю S01, FileOps и три удаления».

## Question and alternatives

Should three uncovered json.Marshal error branches over concrete, closed DTOs
remain, be reached through a new injectable encoder, or be removed with proof
that the admitted types cannot cause encoding failure?

## Proposed decision

Remove only the branches in planningcodec.PlanDigest,
planningcodec.CanonicalDecision and inputbundle's manifest encoder enumerated in
the [S01 proposal](../architecture/issue174-s01-residual-plan-2026-11-18.md).
The types contain strings, integers and slices of closed DTOs; they have no
interfaces, custom marshalers or cycles. Keep validation and independent exact
canonical bytes/hash vectors. No other path/clock/randomness guard or reachable
I/O error is covered by this proposal.

## Rationale and consistency

An artificial failing encoder would invent a production requirement. A bounded
removal makes the invariants explicit while preserving genuine failure paths.
Review found no prior ADR requiring these impossible branches. No earlier ADR
is obsolete. This decision is distinct from FileOps and ManagedAccess and was
explicitly approved before implementation.
