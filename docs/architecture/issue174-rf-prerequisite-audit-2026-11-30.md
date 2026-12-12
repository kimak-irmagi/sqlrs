# #174: retained RF prerequisites

Status: source audit of the unchanged combined-v15 inputs. The three positive
histories below remain unimplemented requirements. This is not a waiver,
test deletion, new coverage iteration or dead-code removal proposal.

The approved [RF fixture contract](issue174-consumer-fixture-proposal-2026-11-24.md)
§4 requires keeping an unresolved prerequisite when valid construction or
authority cannot be established. It prohibits forcing a positive control.
The current passing active controls and negative observations retain their
original scope; they do not close the following histories.

## RF01: transferred and released selection reads

In the current Go call graph, `loadLiquibaseCacheTarget` has one caller:
`failureCachePhysicalAuthorityTx`. That consumer is reached through
`failurePhysicalAuthorityTx` from the selected-failure writer/readback and
private-disposal phase validation. `selectedFailurePrivateOwnerTx` rejects a
retired session; phase validation also requires `retired_at IS NULL`.
The cache consumer then explicitly refuses `TransferredAt` or `ReleasedAt`.

The actual schema requires the opposite retained lifecycle for discharge:
`prepare_lb_cache_selection_transfer` requires a retired predecessor session,
released clone, retired invocation and abandoned cache restore, together with
the exact cached result and successor tuple (or the admitted terminal suffix).
`prepare_lb_cache_selection_terminal_release` requires retired sessions and
invocations, a released clone and completed projection removal under the exact
failure/cancellation outcome. Both transitions retain the immutable selection.

Consequently a schema-valid discharged selection is not a positive *active
cleanup* control. Reading owners through the retired logical path is also not
evidence that the complete selection tuple was read by this private loader.
There is no current public immutable-selection history reader to substitute.
This audit does not classify the retained fields as dead: the schema and
approved #171 lifecycle still require them. No field, branch or guard is removed.

## RF02: legitimately closed nonstart child

`failureNonstartPhysicalAuthorityTx` accepts a planned child or a closed
`never_started` child, but only with the original exact attempt-scoped evidence
and stop links. The schema's `prepare_session_attempt_never_started_guard`
requires the session stopped, clone quiescent, unstarted invocation, pinned
unknown-effect policy, and an ordered termination-request/acknowledgement/
inspection/DB-quiescence chain linked to a `replay_fresh` decision with the
next attempt and target clone. Its DB-absence fact must match the exact runtime.

The existing planning second-attempt helper exercises a different executor
and guard. It cannot establish this session-exec history. Existing RF fixtures
use component metadata runtime IDs; their passing planned-child control does
not supply real physical-absence authority for a new closed-child control.
Inventing that fact, disabling a guard or manufacturing verifier success would
violate the approved fixture contract. A legitimate retained recovery history
or a separately qualified physical-retirement fixture is still needed.

## Ownership and acceptance

| Requirement retained | Delivery supplying the missing lifecycle | Current evidence |
| --- | --- | --- |
| RF01 transferred selection | #171 cache handoff/retained lifecycle | Active selection and refusal matrices pass; valid discharged history remains open |
| RF01 released selection | #171 terminal cleanup/selection release | Existing logical retirement checks do not replace the full retained selection read |
| RF02 closed nonstart child | #170 recovery decision/fencing history | Planned-child and contradictory-history controls pass; closed positive control remains open |

GitHub #170 and #171 were checked open on 2026-11-30; the read-only snapshots
are retained in `coverage/issue174-remote-dependencies-20261130.json`.
This is provenance/ownership of an unmet prerequisite, not automatic scope
transfer or a claim that upstream work or a native fixture is impossible.
The full approved RF list stays in the #174 programme until these cases are
actually qualified or the user explicitly changes its ownership.

The source evidence is
[the disposal journal](../../backend/local-engine-go/internal/prepare/queue/completion_session_disposal_journal.go),
[selected-failure writer](../../backend/local-engine-go/internal/prepare/queue/normal_failure_completion.go),
[actual schema](../../backend/local-engine-go/internal/prepare/queue/assets/liquibase-main-schema.sql),
and [current RF fixtures](../../backend/local-engine-go/internal/prepare/queue/issue174_consumer_fixture_test.go).
Their exact hashes are pinned by the combined-v15 manifest. Review checked all
loader/authority callers, active/retired distinction, schema discharge predicates,
session-exec versus planning guards and absence provenance. No known P0–P2
issue remains in this audit. A 95% module/package result does not close RF or
the separate CN05.1/#173 dependency.
