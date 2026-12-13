# #174: two repeat-test expectation corrections

- Conversation timestamp: 2026-11-25, Asia/Bangkok; exact reply time unavailable.
- GitHub participant: @evilguest (41718235); no new approval claimed.
- Agent: Codex / GPT-6.
- Status: separate approval proposal withdrawn as unnecessary; draft correction
  proceeds under the previously approved finite coverage programme.
- Question: should the two new repeat expectations follow the existing producer
  contracts, or should those producer contracts be redesigned?
- Alternatives: correct only the new expectations; retain them and separately
  design producer changes before implementation.
- Agent correction within the approved programme: complete the draft expectations as reviewed in the paired
  [bounded proposal](../architecture/issue174-repeat-expectation-review-2026-11-25.md).
  Keep request-exec repetition as a refusal with no new start permission. Treat
  retention before completion as one fresh, checked, append-only observation,
  preserving every old row and ownership boundary. Keep both test scenarios.
- Rationale: a start permission is not native replay authority; an observation
  is not the later immutable retained-ownership selection. The new blanket
  idempotence assertions incorrectly conflated these contracts. Existing tests,
  product code, schema and deferred dispatchers remain unchanged.

This does not supersede prior producer ADRs or RF fixture approval. The earlier
interpretation of AGENTS.md §4 was too broad: unfinished new draft oracles can
be completed according to approved contracts. Existing and ready test assertions
are preserved. The withdrawn question is not a new user decision.
