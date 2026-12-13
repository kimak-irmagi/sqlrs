# #174: explicit persisted-state consumer fixtures

Status: test-fixture exception and RF01–RF03 approved on 2026-11-25,
Asia/Bangkok; user reply: «да». Originally proposed on 2026-11-24.
The already accepted coverage programme continues; this is not approval to
implement deferred producers, remove code or relax the 95% minimum.

Delivery update, approved 2026-12-13: the
[completion boundary](issue174-closure-boundary-2026-12-12.md) retains the two
unpassed RF01 historical reads in #171 and the unpassed RF02 legitimately closed
never-started child in #170, dependent on #171. Their technical requirements and
the fixture contract below remain in force. This supersedes their ownership as
#174 closure conditions only; existing tests, guards and fields remain intact.

## Measured reason for the proposal

The complete Linux default-engine checkpoint for the final BP source snapshot
passed 6711 cases with 53 skips: 16147/17718 statements, 91.1333%.
It used the approved cross-package instrumentation. Its exact source snapshot
and per-line report are retained under
`coverage/bp-2026-11-24-ctx-complete-build-sources.json` and
`backend/local-engine-go/coverage/issue174-bp-2026-11-24-linux-engine-ctx-complete.summary.json`.
It is a completed default-suite checkpoint; race/native checks remain separate.
No union with BP, native or another OS is used here.

The largest remaining file by uncovered lines is
`completion_session_disposal_journal.go`: 293 lines / 143 statements. Its
`cache_selected`, `proven_nonstart` and `unknown_discard` consumers validate
retained state, but current normal producers do not create those reason values.
The schema explicitly admits them and validates their references; absence of
a current writer is not proof that a persistent-state consumer is dead code.

The caller audit covers all current calls of writePrivateSessionDisposalTx:
published disposal supplies final_published, cancellation supplies accepted_cancel,
working-instance handoff supplies instance_transferred, and first selected failure
supplies selected_failure. The selected-failure preservation path can retain an
already existing reason but does not originate the three reasons above. No Go
producer inserts prepare_liquibase_cache_selections in this source set. The
reason vocabulary and reason-specific guards remain in assets/liquibase-main-schema.sql.

[Issue #170](https://github.com/kimak-irmagi/sqlrs/issues/170) retains nonstart/
unknown recovery producers; [#171](https://github.com/kimak-irmagi/sqlrs/issues/171)
retains cache selection/transfer producers. Both were checked open on 2026-11-24.
Their missing local design documents and missing producers cannot be replaced
by a claim that a successful current normal workflow generated these states.

## Approved fixture contract

The accepted J01/T01 approach uses real normal-history writers. The user approved
a narrow exception for the three existing persisted-state consumer families below:

1. Start from a real current SQLite database and use existing normal builders
   for every available part of the job, binding, clone, session and invocation.
2. Construct the missing retained-state transitions with explicit SQL under the
   actual current schema. Keep all triggers, CHECK constraints and foreign keys
   enabled; commit only accepted transitions. Do not disable guards, bypass
   validation, manufacture verifier success or modify product code for fixture access.
3. Label every such fixture **constructed consumer state**. Record its SQL,
   schema/input digests and construction order. It is not a released historical
   database, a completed current producer workflow, or native Docker evidence.
   Existing released-installation controls stay independent and unchanged.
4. Use independent peers and complete before/after inventories for the actual
   consumer operations. A valid control must pass before its refusal matrix.
   If the schema rejects construction or authority cannot be established, keep
   that as a real unresolved prerequisite; do not force the positive control.
5. Exercise only the currently implemented consumers and their current safe
   refusal rules. No recovery dispatcher, new producer API, schema change,
   replay policy or deletion authority is added to the product.

## Finite added list: RF01–RF03

| ID | Requirement-backed consumer cases |
| --- | --- |
| RF01 | Cache selection: valid active, transferred and released immutable selection reads; exact invocation/session/clone/generation/execution/target identity; missing or unreadable selection, malformed temporal/digest/reference tuples and discharged predecessor refusal. Validate failureCachePhysicalAuthorityTx through its owning transaction, preserve complete target provenance and independent inventory, and apply existing T02 statement/lost-COMMIT/readback controls where the public writer already has that contract. |
| RF02 | Proven nonstart: valid attempt-scoped never_started anchor with planned or legitimately closed child, exact scope/facts/time and stop links; reject started/completed children, wrong anchor/session/generation and unsupported nonstart basis. Verify original disposal authority is retained through existing selected-failure cleanup and repeat, without inventing invocation completion or native absence. |
| RF03 | Unknown discard: valid original executor-inspection/stop anchor and pinned unknown-effect policy; wrong anchor, stop links, execution/policy, pending tail evidence and unreadable reads refuse. Preserve the whole policy/evidence snapshot and uncertainty across existing transaction settlement; no fresh-clone replay, allocation or future producer invocation. |

These are all additions requested by this proposal. Their statement contributions
are not guaranteed or claimed in advance; the next complete same-OS campaign
must measure them. The rest of the accepted M/D/W/T/P/J/O/S/C/R work remains
authorized, including reachable current normal-path requirements in the same
largest file and subsequent files. This does not request per-row approvals or
declare the whole programme complete. CN05.1/#173 remains separately dependent.

## Review and decision

Review checked caller reachability, persistence as an independent input,
active-schema guards, positive-control provenance, separation from released and
native evidence, safe failure/uncertainty and scope ownership. No known P0–P2
issue remains in this proposed fixture contract; feasibility still requires tests.

Decision: the user approved the explicit fixture contract and RF01–RF03 as a single
addition to the existing programme on 2026-11-25. Alternatives were waiting for the deferred
producers, or separately investigating removal with proof and a new approval.
No removal is proposed here: lack of a producer alone does not justify it.

Existing-test contradiction review (2026-11-25): current queue tests do not
require rejection merely because one of these three guarded reason values is
present. Existing normal-history fixture assertions remain unchanged. The new
constructed states are explicitly separate from those histories. No conflict
requiring a choice between old and new assertions was found.

Construction checkpoint: all three active positive controls pass with foreign
keys, CHECK constraints and triggers active. Tests cover independent complete
inventories (including sqlite_sequence), preserved original authority, repeat,
reached read/stream and statement refusals, real COMMIT BUSY, lost-response
settlement and every reached readback refusal. Nonstart started/completed and
malformed evidence, and unknown-effect policy refusals have positive controls.
These are metadata checks, without native-absence credit. RF01 discharged
transferred/released histories and RF02 legitimately closed child remain open;
they must not be manufactured by inventing physical absence or a future producer.
This checkpoint does not declare RF01–RF03 or the overall programme complete.
