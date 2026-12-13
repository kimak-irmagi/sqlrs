# Qualify the remaining macOS CLI requirements

- Conversation date: 2026-12-13, Asia/Novosibirsk; exact message timestamp unavailable.
- GitHub user: @evilguest, numeric ID 41718235.
- Agent: Codex / GPT-6.
- Status: accepted: «Утверждаю AM01–AM03».

## Question and alternatives

The first full per-OS CI qualification found macOS app coverage at 4599/4849
(94.8443%). Options were to add tests for reachable requirements, change the
coverage gate, remove platform branches, or claim coverage from another OS.
Only requirement-based tests preserve the accepted programme.

## Decision

Implement AM01–AM03 in the [approved amendment](../architecture/issue174-macos-cli-qualification-amendment-2026-12-13.md):
public unsupported-backend refusals with a supported copy control; Darwin
home/store paths and missing-home refusal; real temporary-stage creation failures
for both blob consumers, including successful controls and caller cleanup.

Retain existing tests, product boundaries and exact per-OS minimums. Use an
existing real worktree context for cleanup observation; no new product hook is
needed. Actual full macOS CLI output and coverage determine acceptance, rather
than the estimated statement gain. Independent engine qualification continues
with frozen inputs.

## Rationale and compatibility

These are reachable documented behaviours in the files with the largest measured
remainder. The finite amendment covers the measured deficit without changing
old expectations or manufacturing native success. Existing ADRs retaining
per-OS provenance and the #174 completion boundary remain in force.
