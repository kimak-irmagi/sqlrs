# #174 scope extension for SQLite driver panic ownership

## Decision record 1: delivery scope

- Conversation timestamp: 2026-11-19, Asia/Novosibirsk; exact reply time unavailable.
- GitHub participant: @evilguest (41718235).
- Agent: Codex / GPT-6.
- Status: accepted user direction: «Расширить #174: сначала спроектировать и согласовать общую границу обработки panic драйвера».
- Question: keep the reproduced T04 driver-panic regression dependent on #172,
  or design a shared containment boundary within #174?
- Alternatives: retain a separately qualified #172-dependent regression; expand
  #174's shared SQLite boundary with a preceding architecture approval.
- Decision: expand #174 for this boundary and first prepare/approve its design.
- Rationale: address the reproduced ownership failure in a common component
  instead of deferring it or adding unsafe queue-only cleanup.

This narrows the #172 exclusion in the coverage programme for this one problem.
It does not bring the remainder of #172, a recovery dispatcher or cache lifecycle
into #174. Existing ADRs 0014/0015 retain shared single-connection and fail-fast
requirements. No prior accepted ADR is obsolete in its entirety.

## Decision record 2: proposed technical boundary

- Conversation timestamp: proposal prepared 2026-11-19, Asia/Novosibirsk.
- GitHub participant: @evilguest (41718235).
- Agent: Codex / GPT-6.
- Status: accepted 2026-11-20, Asia/Novosibirsk, with record 3's correction;
  exact reply time unavailable. Approval reply: «ок».
- Question: where can native panic be contained without leaking SQL locks or
  permitting database/sql to replay a possibly effectful operation?
- Alternatives: recover only above queue calls; return ErrBadConn; race cleanup
  in a goroutine; protect driver objects below database/sql and delay rethrow
  until the owning finalization boundary has cleaned up.
- Proposed decision: the last alternative, as specified in the
  [architecture proposal](../architecture/issue174-sqlite-driver-panic-boundary-2026-11-19.md).
- Rationale: database/sql sees an ordinary non-retryable error and can release
  its locks; quarantine, exact close and original primary panic remain separate
  from transaction outcome. Child objects and no-error metadata are included.

The explicit ProtectConnector integration limit, three internal factory
integrations, eager metadata reads, local Validator quarantine and T04 fixture
wiring are part of the accepted design. Fixture wiring preserves all assertions
and is applied after the separate new-test-plan gate. No implementation exists yet.

## Decision record 3: proposed independent first-panic ownership

- Conversation timestamp: 2026-11-19, Asia/Novosibirsk; exact reply time unavailable.
- GitHub participant: @evilguest (41718235); requested an optimal correction after review.
- Agent: Codex / GPT-6.
- Status: accepted 2026-11-20, Asia/Novosibirsk; exact reply time unavailable.
  Approval reply: «ок» to the recommendation and architecture approval question.
- Question: how does the finalization owner retain the original panic when
  existing privacy boundaries replace driver errors with domain sentinels?
- Alternatives: propagate private tickets through every error translation;
  maintain a global registry; use an independent per-physical-connection fault
  record and an exclusive owner observer lease.
- Proposed decision: use the independent record/lease described in the paired
  architecture proposal. Returned operation errors contain safe classification
  only. Preserve the first panic, explicit business/cleanup precedence, one-shot
  consumption after callback drain/retirement, and bounded payload lifetime.
  A private error ticket remains only for acquisition before an observer exists,
  consumed directly at the factory boundary before domain translation.
- Rationale: preserves existing error redaction without auditing every domain
  wrapper for payload propagation; the physical owner already bounds quarantine
  and child-object lifetime. No global lookup or added cleanup authority is needed.

This refines record 2. ADRs 0014/0015 remain compatible: one shared connection
and fail-fast locking remain mandatory. The separate new-test list requires
approval before tests and implementation; acceptance alone claims no passing
regression or coverage improvement.

## Decision record 4: revised finite test programme

- Conversation timestamp: 2026-11-24, Asia/Bangkok; exact reply time unavailable.
- GitHub participant: @evilguest (41718235).
- Agent: Codex / GPT-6.
- Status: accepted; approval reply: «да».
- Question: approve revised BP01–BP20 after correcting both P2 test-plan findings?
- Alternatives: approve the corrected finite programme, or revise it further
  before test construction. No weaker existing assertions were proposed.
- Decision: accept BP01–BP20 including conditional resource-cleanup oracles,
  eight retry-sentinel panic paths and ordinary-return controls.
- Rationale: exercise the accepted shared boundary and its compatibility limits
  as one programme, without micro-batch approvals. Retain original T04 scenarios
  and assertions; only connector wiring changes. Existing-test contradiction
  review precedes construction. Full qualification/coverage remain separate
  evidence requirements, not consequences of approval.

## Decision record 5: accepted persisted-state consumer fixture exception

Partially obsolete as a #174 closure condition only: the
[2026-12-13 decision](2026-12-13-issue174-closure-boundary.md) retains the two
unpassed RF01 historical reads in #171 and the unpassed RF02 closed never-started
child in #170, dependent on #171. All technical and fixture requirements below
remain valid; no test, field or authority guard is removed.

- Conversation timestamp: 2026-11-24, Asia/Bangkok; exact proposal time unavailable.
- Acceptance timestamp: 2026-11-25, Asia/Bangkok; exact reply time unavailable.
- GitHub participant: @evilguest (41718235).
- Agent: Codex / GPT-6.
- Status: accepted separately from BP01–BP20; approval reply: «да».
- Question: how should #174 test existing persisted-state consumers whose
  cache/nonstart/unknown producer workflows remain in #170/#171?
- Alternatives: construct explicitly labelled schema-valid consumer fixtures
  with every guard active; wait for deferred producers; separately investigate
  removal after proving lack of a requirement. No removal is currently proposed.
- Decision: the first alternative and finite RF01–RF03, in the
  [fixture proposal](../architecture/issue174-consumer-fixture-proposal-2026-11-24.md).
- Rationale: persistent input is not proved unreachable just because its current
  producer is absent. Explicit fixture provenance permits consumer tests without
  claiming a released history, a current producer workflow or native proof.

This is a test-fixture exception to J01/T01's normal-writer approach, not another
SQLite product scope extension. Existing ADRs and test assertions remain intact.
