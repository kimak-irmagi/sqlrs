# Engine-internal saved search-binding codec

- Conversation date: 2026-11-01, Asia/Novosibirsk; exact message time unavailable.
- GitHub participant: @evilguest.
- Agent: Codex / GPT-5.
- Status: approved by the user on 2026-11-01; implementation in progress.

Question: where should prepare, queue admission and managed-store preflight share
the engine's already approved saved search-binding interpretation without cycles
or independent decoders?

Evidence: the completed managed-store run accepts invalid saved revisions/bindings
in SP16/F7–F10. There is no existing production validator to reconnect; current
container admission snapshots still omit the approved search representation.

Alternatives: import parent prepare from managedstore (cycle); duplicate decoders
across consumers (drift); move Liquibase parsing into generic runtime or a shared
client module (violates approved ownership); or use a pure prepare subpackage.

Decision: `internal/prepare/searchbinding` owns typed snapshots/bindings
and pure consistency validation of the approved revision-1 format. It imports no
parent service, queue, managedstore or runtime and performs no external effects.
Prepare admission/recovery, queue admission and pre-write managed-store scanning
consume it. Actual source-byte verification stays at its existing owner.

Startup rejection must land together with valid current admission serialization;
otherwise the engine could strand its own newly accepted jobs. No new public API,
SQL schema, replay/cleanup authority or undocumented rejection rule is proposed.
Existing approved SP15–SP18/F7–F10 tests remain the acceptance basis.

Rationale: retain one engine interpretation at the existing deployment boundary,
without treating JSON correctness as proof of source bytes or caching actual-store
validation. This refines the approved component structure, not the public contract.
