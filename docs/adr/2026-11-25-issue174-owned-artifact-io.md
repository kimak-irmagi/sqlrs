# #174: owned artifact IO boundary

- Conversation timestamp: 2026-11-25, Asia/Bangkok; approval recorded 2026-11-25T16:13:37Z.
- GitHub participant: @evilguest (41718235).
- Agent: Codex / GPT-6.
- Status: accepted. User explicitly approved the boundary, sync and OA01–OA07.
- Question: how to qualify adjacent local ownership/protected-artifact IO failures
  while preserving actual filesystem semantics and per-owner capabilities?
- Alternatives: native OS denial alone; mutable global OS replacements or timing
  races; extend the existing provider Ops to owned local artifacts plus a narrow
  projection-marker facet preserving platform publication behavior.
- Decision: select immutable per-service Ops/marker capabilities,
  retain them on owner/job/copy/config handles and cleanup closures, preserve
  Native defaults and existing Ops, and expose effectiveconfig's existing private
  Ops support through a trusted factory. Explicitly synchronize a validated marked
  directory on reopen before returning allocation authority.
- Rationale: real Windows sharing-denial and existing provider ports already
  verify reachable failures, but cannot deterministically isolate adjacent marker
  write/sync/close/publication and owner cleanup boundaries on both OSes. Global
  mutation obscures ownership. A visible marker after failed directory sync is
  insufficient confirmation for a later in-process retry.

See the reviewed [component flow, structure and OA01–OA07 test proposal](../architecture/issue174-owned-artifact-io-proposal-2026-11-25.md).
The prior S01 three-provider decision remains valid in its original scope; this
proposal supersedes no accepted ADR. It changes no request/configuration format,
schema, native verifier, CAS owner or deferred recovery producer. Root AGENTS.md
§§1–2 approval is recorded above; implementation and the listed tests may proceed.
The unused reconciler deletion is not approved by this decision.
