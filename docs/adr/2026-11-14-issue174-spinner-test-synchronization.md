# Accepted synchronization for the existing TTY spinner test

- Conversation timestamp: 2026-11-14, Asia/Novosibirsk; proposal during this
  session, exact user-reply timestamp unavailable.
- GitHub participant: @evilguest (41718235).
- Agent name/version: Codex / GPT-6.
- Status: Accepted by the user's “да” on 2026-11-14, approving T01 and QD01–QD04.

## Question and alternatives

The full Windows CLI suite observed only `"\r \r"` in the existing delayed
spinner test; twenty unchanged isolated repetitions passed. Should the test
increase its fixed sleep, introduce a product clock hook, or wait for the
observable real frame with a finite failure deadline?

## Decision and rationale

Use bounded observation of the first real upload frame, then complete the
operation and retain the upload/CR/no-ANSI assertions. Keep the existing
early-stop-before-delay control. This avoids assuming the scheduler runs both
1ms timers within an 8ms sleep, without weakening the assertions or changing
the product. A passing isolated repeat does not erase the full-suite failure.

The [T01 plan](../architecture/issue174-next-iteration-2026-11-14.md) received
explicit existing-test-change and coverage-iteration approval. The earlier
fixture adaptation covered only the inherited auth/JDBC mocks.
No prior ADR is superseded; coverage targets and the #173 dependency remain.
