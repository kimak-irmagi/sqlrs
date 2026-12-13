# Preserve #174 scenarios when integrating #173

- Conversation date: 2026-12-12, Asia/Novosibirsk. The exact user-message timestamp is unavailable.
- GitHub user: @evilguest, numeric ID 41718235.
- Agent: Codex / GPT-6.
- Status: accepted; user reply: «Утверждаю RA01–RA05».

## Question and alternatives

How should the remaining #174 tests coexist with the delivered #173 resource-name
contract and reused tests now present under other filenames? Keeping old path,
URI and blank-root expectations would contradict #173. Blindly dropping tests
or replacing ordinary settlement with protected settlement would lose coverage
of required configurations.

## Decision

Apply [RA01–RA05](../architecture/issue174-main-test-alignment-2026-12-12.md).
Align only the named argument cases with the already approved contract. Consolidate
only declarations proved to have retained copies; preserve checksum and consumer
assertions and all scenario identities. Keep all ten existing ordinary-pool
settlement cases and add the same ten protected-connector cases through one shared
test procedure. This adds no production seam or recovery authority.

## Rationale and limits

The pre-edit audit found 42 equal declaration syntax trees, the unique argument
test and one distinct connector setup. Preserve both setups and independent literal
expectations. Source syntax comparison is not execution evidence. Complete engine,
CLI, applicable native and race controls retain their original acceptance rules.
RF01/RF02 prerequisites and historical failed qualifications remain explicit.

This decision supplements the existing #174 programme and #173 alignment decisions;
no earlier functional requirement is superseded beyond the exact expectations in RA01–RA03.
