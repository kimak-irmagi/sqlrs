# Own managed native operations through a prepare dependency

- Conversation timestamp: 2026-11-18, Asia/Novosibirsk; exact approval time unavailable.
- GitHub participant: @evilguest (41718235).
- Agent: Codex / GPT-6.
- Status: accepted: «Утверждаю программу и ManagedAccess».

## Question and alternatives

How can complete prepare workflows and deterministic boundary failures be tested
without treating early native refusals as successful execution evidence?
Alternatives were native-only tests, global native function replacement, more
early-refusal batches, and a constructor-owned managed-access capability with a
native default and independent real PostgreSQL acceptance.

## Decision

Use the last alternative from the approved
[programme](../architecture/issue174-coverage-program-2026-11-18.md).
`prepare.ManagedAccess` exposes Verify and EnsurePassword using existing dbms
value types. PrepareService retains the dependency supplied through Options;
ordinary construction selects a stateless native adapter calling the existing
dbms functions. Credentials stay ephemeral, proof bindings are rechecked and
the existing access/journal ownership order remains intact. No schema, public
CLI/API, Connector expansion, global hook or production test mode is introduced.

## Rationale and consistency

Complete consumer flows can now pass their native boundary under explicit test
observation, while the real adapter still requires separate SCRAM, password,
SQL/replication and Docker controls. Doubles do not qualify native behavior.
This implements the existing managed-identity design's separate access port.
The earlier session-locator ADR's native-success limits remain historical facts
about its measured source; their pending native cases are not declared complete
by introducing this capability. No previous security requirement is obsolete.
