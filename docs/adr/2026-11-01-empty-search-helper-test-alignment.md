# Empty search-option helper test alignment

- Conversation date: 2026-11-01, Asia/Novosibirsk; exact message time unavailable.
- GitHub participant: @evilguest.
- Agent: Codex / GPT-5.
- Status: explicitly approved by the user and applied.

Question: the existing `TestHandleLiquibasePathFlagAdditionalBranches` /
`host equals forms validation` still requires empty `--searchPath=` and
`--search-path=` to fail, contradicting the approved search-path contract.

Alternatives: retain those expectations and violate the approved contract;
reopen that public decision; or update only these two expectations.

Decision: update only these two search cases to require successful handling
without a generated argument or mount. Empty changelog/defaults cases still
require errors; all other tests in that file remain unchanged.

Rationale: empty CLI search input supplies no override and must remain distinct
from a missing operand. This bounded approval does not authorize broader old-test
rewrites, search-format compatibility, or changes to replay authority.
