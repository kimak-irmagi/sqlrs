# Split Liquibase #89 into bounded deliveries

- Conversation date: 2026-11-06, Asia/Novosibirsk; exact user-message timestamp unavailable.
- GitHub participant: @evilguest.
- Agent: Codex / GPT-6.
- Status: Accepted delivery split; implementation and release acceptance remain open.

## Question

How should the expanded Liquibase work be delivered after the original runner-ownership
bug accumulated recovery, storage, conformance and cross-project coverage programs?

## Alternatives

1. Keep the entire accumulated program as the closure condition of #89.
2. Reduce #89 to transport rejection only, abandoning the accepted container direction.
3. Keep the main container workflow in #89 and assign the expanded work to separately
   tracked deliveries, retaining the existing technical decisions and safety requirements.

## Decision

Use option 3, following the user's instruction to register separate GitHub issues and
keep only the main scenario in #89. The [delivery map](../architecture/liquibase-delivery-split.md)
defines #89 and follow-ups #170–#174. Preserve version/digest/JDBC selection, reuse,
correct normal cache operation and cleanup in the main scenario. Keep basic error and
cancellation safety; advanced automatic recovery is a separate availability deliverable.

Minimal shared correctness fixes accompany the path that needs them. Do not reintroduce
the full matrices as blanket prerequisites, waive repository coverage rules, weaken
tests, discard worktree changes, or mark partial work complete.

## Supersession

Earlier documents/ADRs that attach the entire expanded recovery/storage/coverage program
to completion of #89 are obsolete **only for delivery assignment**. Their technical
choices and individual test approvals remain in force. This includes the completion
scope surrounding the container execution, common attempt recovery, session/private
capture, checkpoint recovery, SQLite finalization and coverage decisions.
The proposed PZ test list remains proposed; scope allocation does not approve it.

## Rationale

The issue must have a finite observable outcome. The normal multi-step path is currently
failing despite extensive component-level work. Separate deliveries make progress and
review tractable while preserving real correctness constraints and accepted future work.
