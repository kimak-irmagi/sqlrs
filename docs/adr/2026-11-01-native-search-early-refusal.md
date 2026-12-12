# Native search comparison and verified early refusal

- Conversation date: 2026-11-01, Asia/Novosibirsk; exact message time unavailable.
- GitHub participant: @evilguest.
- Agent: Codex / GPT-5.
- Status: explicitly approved by the user and applied.

Question: `TestLiquibaseSearchPathNativeComparison` requires successful engine
preparation even for a main resource outside the selected roots or with no roots.
The approved contract permits rejecting such inputs before admission.

Alternatives: weaken root validation to force invalid inputs through admission;
retain a contradictory test; or recognize a narrowly verified early lookup error.

Decision: only V04 and V06–V10 may accept a typed `ValidationError` with the
existing lookup-refusal diagnostic. Require no rows in jobs, tasks, job bindings,
execution bindings or artifact leases. Each independent native reference still
runs. Other errors fail the test. Positive comparisons and V11's real native
`duplicateFileMode=ERROR` comparison remain unchanged.

Rationale: preserve the no-SQL/root restriction and native oracle without
manufacturing an executable admission or counting unrelated setup failures as
successful lookup rejection. This changes no product API or replay permission.
