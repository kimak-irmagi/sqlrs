# Preserve a complete authoritative readback through cleanup interruption

- Conversation date: 2026-12-13, Asia/Novosibirsk; exact message timestamp unavailable.
- GitHub user: @evilguest, numeric ID 41718235.
- Agent: Codex / GPT-6.
- Authority: implementation of approved BP12/BP14/BP15 and T02/RA05; no new user decision is claimed.

## Question and alternatives

How should finalization retain a COMMIT already established by complete matching
readback when subsequent read-transaction cleanup panics? Treating every later
interruption as an unknown business outcome contradicts the existing matched
readback/failed-cleanup contract. Classifying cleanup by SQL text in the driver
adapter would violate its approved generic boundary.

## Decision

Reuse the owner's established-result flag for a complete authoritative match
with no read error and no independent interruption. Preserve that known result
through later rollback/probe/close failures; retain quarantine and cleanup-health
metadata. Consume secondary panic payloads without promoting them to primary
business failure. A suppressed read panic cannot establish success, and native
COMMIT panic retains its original unknown-outcome contract.

## Rationale and limits

The owner knows when its complete authority check has finished. The adapter does
not need SQL-text recognition or a new phase API. All thirteen production helper
calls return without further business SQL, except one local result assignment.
The regression reproduced four cleanup failures and the independent-record
negative control; the final focused command passes 51 events. Full qualification
is separate. See the [regression record](../architecture/issue174-reconciled-cleanup-regression-2026-12-13.md).

This corrects implementation of the earlier panic and settlement decisions. Their
functional requirements remain valid; no prior ADR is made obsolete, and no new
schema, retry permission, producer or external interface is introduced.
