# Preserve exact normal-session locators on read refusal

- Conversation timestamp: 2026-11-17, Asia/Novosibirsk; exact reply time unavailable.
- GitHub participant: @evilguest (41718235).
- Agent name/version: Codex / GPT-6.
- Status: implementation decision within approved NW06 (user reply: “да”).

## Question and alternatives

NW06 exposed a missing session replacing the working handle with an empty
record before execution refused. Alternatives: keep the assignment and rely on
later coordinator refusal; call the coordinator reader directly; validate the
queue result before replacing the working record, using the existing immutable
identity predicate and preserving reached queue errors.

## Decision and rationale

Use the third alternative for normal step reads. Absent, retired or changed
records cannot replace the cleanup locator or authorize effects. Read errors
retain their original cause and one-call boundary, as required by existing CT08.
The direct coordinator-reader alternative returned early when its capabilities
were absent and broke CT08; the failed full run is retained in the evidence.
No schema, public interface, injectable test seam or recovery behavior changes.
Existing coordinator identity and native publication tests remain controls.

The approved startup/step plan also says to stop cases needing a new seam or
protocol for separate design. Direct native PostgreSQL verification has no
substitutable consumer capability. Fresh-start and post-verification positive
cases therefore remain explicitly unqualified; no fake successful proof was
introduced. This does not approve a new seam or declare NW05/NW06 complete.

See [approved scope](../architecture/issue174-startup-step-iteration-2026-11-15.md).
