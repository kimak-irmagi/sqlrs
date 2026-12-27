# Cache handoff when a terminal outcome intervenes

## Reusing a completed disposal

- Conversation date 2026-12-25, Asia/Novosibirsk. Exact message time unavailable.
- GitHub user @evilguest (41718235)
- Agent Codex (GPT-6)

A failure or cancellation can arrive between physical cleanup and transfer.
Repeating removal fails when the container has already gone. Treating every
missing container as success would also accept partial cleanup.

The worker retains a witness only after every cleanup step succeeds. Under
continuous ownership it checks both exact container identities again and
uses the original journal authority for logical retirement. Restart and
partial cleanup cannot reconstruct this witness.

## Cancellation after transfer

- Conversation date 2026-12-25, Asia/Novosibirsk. Exact message time unavailable.
- GitHub user @evilguest (41718235)
- Agent Codex (GPT-6)

The predecessor has a completed child and a committed transfer. Targeting it
again would contradict that history. Creating a successor solely to stop it
would introduce effects after cancellation.

Read the accepted request before starting the database. For a planned
successor require the original transfer, matching request, unchanged owners
and independent absence of the executor, database and directory. Keep the
transfer and the first retirement times. Finish through ordinary cancellation.
A final transfer has no successor to retire. The SQLite prerequisite is
tracked in the [handoff review](../architecture/issue171-b-handoff-review-2026-12-25.md).

## Upgrade the four session guards together

- Conversation date 2026-12-25, Asia/Novosibirsk. Exact message time unavailable.
- GitHub user @evilguest (41718235)
- Agent Codex (GPT-6)

SQLite refused retirement of an unstarted transferred session under cancellation.
Changing the frozen extraction would lose an independent reference for existing
installations. Recording a failure would contradict the accepted outcome.

Keep the original extraction and apply a single embedded SQL predicate to
the four planned retirement guards in one startup transaction. Verify the
complete old and new catalogs, versions and foreign keys. This keeps the
existing storage format, rejects mixed definitions and preserves original
rows. The existing installation boundary and ADR 0003 remain in force.
