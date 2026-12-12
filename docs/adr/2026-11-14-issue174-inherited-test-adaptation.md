# Preserve inherited #174 requirements across current interfaces

- Conversation timestamp: 2026-11-14, Asia/Novosibirsk; proposal recorded during
  this session. Exact user-request timestamp is unavailable.
- GitHub participant: @evilguest (41718235).
- Agent name/version: Codex / GPT-6.
- Status: Accepted on 2026-11-14. The user explicitly approved adapting fixtures
  and mocks to current interfaces without weakening checks.

## Question discussed

How should previously approved CI/CR/CF/CN tests, retained locally when #89 was
split, accompany #174 after main's authentication and installation interfaces
have changed?

## Alternatives considered

1. Reintroduce obsolete production interfaces so unchanged fixtures compile.
2. Adapt fixture/mock wiring to current supported interfaces while preserving
   every applicable requirement and assertion; explicitly resolve contract
   conflicts before editing those tests.
3. Remove, skip or weaken the incompatible tests.

## Chosen solution

Use option 2. The user answered: "Разрешаю адаптацию фикстур и моков без
ослабления проверок". This satisfies the explicit test-change approval gate for
this bounded adaptation; it does not authorize arbitrary further iterations.
Restore the inherited files byte for byte first, record the actual compiler
failures, and preserve their originals in the evidence archive. The
[bounded proposal](../architecture/issue174-quality-program-2026-11-14.md)
identifies OIDC mock/fixture adaptation independently from CN05.1's #173 contract
dependency. CI03 switches the old JDBC helper name to the existing
`withVerifiedWSLDriverFixture`; the verified-reader hook and installer driver
assertion remain required. The earlier proposal incorrectly inferred that the
production hook was absent; inspection confirms it is still used by
`installWSLEngine`. No no-op replacement or payload-check removal is authorized.
The separate [CN05.1 decision](2026-11-14-issue174-search-path-dependency.md)
preserves that test's dependency on #173. No failed suite is represented as passing.

## Brief rationale and consistency check

Restoring legacy provider-token exchange would contradict the accepted
[installation-owned token exchange](2026-10-28-installation-token-exchange.md)
and [matched minor release](2026-10-29-auth-api-cli-minor-release.md).
Those decisions remain in force; no earlier ADR is superseded by this proposal.
Deleting or weakening tests would violate #174's delivery boundary. The
[#89-only coverage exception](2026-11-07-issue89-coverage-exception.md) does not
waive #174's 100% target, 95% minimum or bounded iteration approvals.
