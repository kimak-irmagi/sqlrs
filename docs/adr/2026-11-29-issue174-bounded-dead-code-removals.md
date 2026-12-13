# #174: bounded dead code removals

## Capture reconciler decision

- Conversation timestamp: 2026-11-29, Asia/Bangkok; exact approval time unavailable. Recorded at 2026-11-29T07:56:49Z.
- GitHub participant: @evilguest (41718235).
- Agent: Codex / GPT-6.
- Status: accepted by the user's «да» approving both concrete candidates.
- Question: remove the unused private `reconcilePlanningCapture`, retain it dormant, or design a recovery caller?
- Alternatives: exact reviewed deletion; retention with honest zero coverage; separately approved recovery under #170. A test-only caller would not prove a shipped workflow.
- Decision: apply the exact 47-statement candidate in the [reachability audit](../architecture/issue174-capture-reconciler-audit-2026-11-25.md). Keep the live error, interfaces, imports and all tests.
- Rationale: current source has no caller or function-value reference. Normal planning uses `captureNormalPlanningDB`; this deletion makes no recovery claim.

This accepts the earlier [proposal](2026-11-25-issue174-unused-capture-reconciler.md); no recovery or producer ADR is superseded.

## Closed DTO and local flush decision

- Conversation timestamp: same approval on 2026-11-29, Asia/Bangkok; exact approval time unavailable. Recorded at 2026-11-29T07:56:49Z.
- GitHub participant: @evilguest (41718235).
- Agent: Codex / GPT-6.
- Status: accepted by the same explicit reply approving both candidates.
- Question: retain seven impossible error arms, add artificial failure seams, or remove the arms with a concrete type/control-flow proof?
- Alternatives: retention; injectable encoders without a product requirement; bounded deletion.
- Decision: apply only DT01–DT05 and FL01–FL02 from the [audit](../architecture/issue174-closed-dto-audit-2026-11-26.md). Preserve encoding, genuine parser validation, persistent effects and all tests.
- Rationale: these closed DTO graphs cannot return a JSON encoding error; the local flush always returned nil. This does not generalize to other encodings or error branches.

The earlier [three S01 removals](2026-11-18-issue174-closed-json-encodings.md) remain valid within their own scope. Candidate hashes remain historical evidence; application has a separate receipt. Acceptance still requires fresh coverage and qualification on the changed source. No percentage is inferred by adding earlier profiles.
