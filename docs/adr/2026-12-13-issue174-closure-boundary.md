# Preserve unfinished RF histories in their lifecycle deliveries

- Conversation date: 2026-12-13, Asia/Novosibirsk; exact message timestamp unavailable.
- GitHub user: @evilguest, numeric ID 41718235.
- Agent: Codex / GPT-6.
- Status: accepted: «Утверждаю границу завершения #174».

## Question and alternatives

Should #174 remain open until recovery and historical lifecycle producers exist,
or deliver its implemented quality programme while retaining the three unfinished
RF histories as mandatory requirements of the deliveries providing those producers?
Deleting tests, weakening authority guards or inventing lifecycle facts is unacceptable.

## Decision

Accept the [completion boundary](../architecture/issue174-closure-boundary-2026-12-12.md).
Assign RF01 historical reads after transfer and release to #171. Assign RF02's
legitimately closed never-started session-execution child to #170, dependent on
#171. Record all three as mandatory and unpassed in the issue bodies. Retain all
existing tests, fields, guards and active-owner refusal requirements.

Close #174 only after fresh full Windows/Linux engine and CLI qualification,
required actual PostgreSQL/Liquibase and race controls, unchanged coverage gates,
final review, successful CI and PR merge. Native NW05/NW06 remain in #174.

## Rationale and relationship to earlier decisions

The immutable historical reader and genuine recovery lifecycle are prerequisites
owned by #170/#171. Active cleanup refusal is not successful historical reading.
This supplements the approved RF fixture contract and quality programme; it
changes only the delivery owner of these three unpassed histories. It does not
supersede their technical requirements, authorize skips or extend #173's separate
closure decision. No previous functional ADR is made obsolete.
