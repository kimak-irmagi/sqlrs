# Provider-owned file operations for the S01 residual programme

- Conversation timestamp: proposal recorded 2026-11-18T15:57:47Z; approved 2026-11-19, Asia/Novosibirsk (exact approval time unavailable).
- GitHub participant: @evilguest (41718235).
- Agent: Codex / GPT-6.
- Status: accepted: «Утверждаю S01, FileOps и три удаления».

## Question and alternatives

How can inputbundle, driverbundle and effectiveconfig requirements for staged
write/sync/close/publication/retirement failures be exercised deterministically?
Options are native filesystem races/sharing failures alone, global syscall
replacement, deleting genuine error handling, or a provider-owned file-operation
capability with native defaults and forwarding test observers.

## Proposed decision

Use the last alternative, with the exact interface, ownership, wiring and finite
tests in the [S01 proposal](../architecture/issue174-s01-residual-plan-2026-11-18.md).
No public CLI/API, environment mode, schema or global replacement is introduced.
Returned materialization/configuration handles retain their original capability
through cleanup. Namespace and credential authority stay in existing providers.

The separate [closed-encoding proposal](2026-11-18-issue174-closed-json-encodings.md)
records the three removal candidates. Neither proposal follows automatically from
the ManagedAccess approval.

## Rationale and consistency

Deterministic reached I/O cuts preserve genuine error requirements and allow
independent inventory/call-prefix assertions. Native provider workflows remain
mandatory after production changes. Review of previous ADRs found no conflict:
ManagedAccess covers native database operations, not provider files; the real
SQLite/file-backed fixture requirements and ownership invariants still apply.
No earlier ADR is obsolete. User approval was received before implementation.
