# Issue 171 first delivery

See [PA01–PA04](../architecture/issue171-a-boundary-2026-12-22.md).

## Delivery order

- Conversation timestamp: 2026-12-22, Asia/Novosibirsk. Exact message time unavailable.
- GitHub user: @evilguest (41718235)
- Agent: Codex (GPT-6)
- Question: How can the state protection change be verified independently?
- Alternatives: Ship all of #171 in one PR, or qualify A, B and C in order.
- Decision: Deliver protection and removal first. Carry the retained restore history case into B and require the precise pre-journal refusal in A07 until C supplies the journal. Keep the queue selection checks alongside its first consumer.
- Rationale: The earlier part cannot produce the later history or journal status. Each part should exercise only states it can actually reach.

## Publication ordering

- Conversation timestamp: 2026-12-22, Asia/Novosibirsk. Exact message time unavailable.
- GitHub user: @evilguest (41718235)
- Agent: Codex (GPT-6)
- Question: When may a refusal follow activation?
- Alternatives: Hold exclusion during activation, omit the last read, or verify the source after activation while publishing the reference.
- Decision: Activate outside exclusion. Revalidate under exclusion before publishing. Require exactly one activation only at that last read failure and none at earlier read failures.
- Rationale: This keeps native calls outside the shared lock and refuses a stale reference. Every failure must still leave no delivered instance.
