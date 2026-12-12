# #174: approved ordinary worker admission and explanation boundaries

Status: approved on 2026-11-18 (“Утверждаю NW07–NW09”); implemented. No previous
source/test, product seam, schema or protocol changed. Full-package measurement
and its qualification are recorded below.

## Requirement audit

The final [QP report](issue174-published-evidence-2026-11-17.json) ranks worker
first on both OSes at 495 zero-hit block-intersected source lines / 367 missing
statements; disposal journal is second at 457 / 200. These intersections are not
an executable-line rate. This proposal targets the remaining ordinary consumers in
`liquibase_normal_worker.go`: safe admission refusal, point-in-time cache
explanation and exact transferred-parent absence. These are reachable contracts
from the [normal storage boundary](issue89-normal-path-storage-extraction.md)
and [working-instance handoff](issue89-working-instance-handoff-design.md), not
unused recovery scaffolding. No #170 replay or #171 lifecycle dispatcher is added.

## Final approved tests

| ID / test | Cases and required observations |
| --- | --- |
| NW07 — `TestIssue174NormalWorkerAdmissionRefusal` | Missing normal capabilities or invalid managed identity, refusal of initial running-job write, and binding/read refusal on actual admitted owned inputs. Verify the reached boundary once, honest `recovery_required` status/error event without leaked private cause, no success/result/terminal finalization, no plan/SQL/native fallback and no deletion of durable locators. Use a positive control reaching each refused boundary; observe the worker's failed cost outcome without changing its authority. Do not invent successful native planning. |
| NW08 — `TestIssue174NormalExplanationOutcome` | Point-in-time managed cache miss and exact sealed hit produce the correct decision/reason/state reference, signature, pinned image digest, then CacheExplainSuccess with the exact saved plan/decision digests. Refuse signature/cache lookup, absent/unreadable execution binding, decision save and finalization boundaries before later calls. Final cleanup/commit follow the existing approved order. Build real owned state markers/access seals through existing APIs; observing journal doubles qualify the consumer's decision/order, not real SQL finalization or native proof. No executable apply task or SQL command may be appended. |
| NW09 — `TestIssue174TransferredSessionAbsenceAuthority` | Exact session/runner/config/helper/generation/clone/DB tuple calls absence capability for the transferred Liquibase parent only. Refuse each changed identity before observation. Forward adapter refusal/cancellation faithfully; positive control performs one bound runner observation. Assert no DB stop/remove/absence call: the transferred DB remains owned by the published instance. This tests the actual adapter, not a private comparison helper or synthetic native absence. |

Reuse normal interfaces, existing worker/coordinator doubles and genuine
owned-file/access APIs. Review current admission, cache-explanation and transferred
handoff tests for contradictions before implementation. Do not modify old tests,
rewrite global hooks, disable guards, manufacture root markers or fabricate a
successful native PostgreSQL proof. Stop any essential case that needs a new
seam/protocol for separate design, rather than weakening its assertions.

Draft review: no P0–P2 specification issue found. Each boundary has a positive
control and observable refusal, and metadata/native limits are explicit. After
approval, run complete prepare/queue on Windows/Linux with frozen source hashes,
all events and per-line profiles. No profile union or whole-engine inference.
If below 95%, re-rank and request the next bounded iteration.

The unfinished native-success NW05/NW06 cases remain pending separate native
fixture review. CLI CN05.1/#173, Linux app and previous idle/native failures remain
open; this proposal does not declare them resolved.

## Implementation and qualification limits, 2026-11-18

Existing cost worker, admission, cache and transferred-handoff tests were reviewed;
no contradiction requiring changes was found. One new file adds three parents
and 34 subtests. All three focused development versions pass; later versions add
explicit zero host Liquibase/psql calls, an unchanged admitted-manifest assertion
and canonical decision bytes/digest. Earlier focused logs are preserved without
final-source or full-package coverage claims.

NW07 forwards actual SQLite queue operations, preserves immutable admission/CAS
and a durable owned locator, and checks safe nonterminal public events and cost
outcome. The planning-read refusal positively reaches completed binding without
inventing native planning. An independent connection checks that no clones,
attempts, instances or finalizations appeared; no executable task is appended.

NW08 uses actual state metadata, access assignment/attachment/seal, state binding
and owned publication marker. The existing constrained state-binding SQL insert
is used because no dedicated Go writer exists; guards/FKs remain enabled.
Cache reads remain real SQLite/access checks. Decision/finalization observers
validate canonical decision bytes, exact saved references, cleanup confirmation
and retention. Actual owned projections follow the observed cleanup authority.
These observers do not claim SQL decision/finalization durability. Existing
SQLite suites remain separate controls; native verification is not substituted.

NW09 changes each immutable tuple field independently. Only the exact transferred
runner ID reaches the absence capability with the original context; errors and
cancellation propagate. DB absence/stop/remove capabilities remain unavailable,
so an accidental DB action fails the test. This is adapter-order qualification,
not evidence of actual Docker absence.

## Measured results, 2026-11-18

| Complete prepare/queue run | Windows | Linux |
| --- | ---: | ---: |
| All parent/subtest events | 1623 pass / 0 fail / 24 skip | 1628 / 0 / 22 |
| New NW07–NW09 events | 37 / 0 / 0 | 37 / 0 / 0 |
| prepare statements | 4848 / 5842 = 82.9853% | 4839 / 5828 = 83.0302% |
| queue statements | 2639 / 4136 = 63.8056% | 2639 / 4136 = 63.8056% |

Prepare gains 60 statements on each OS at the unchanged denominators. Worker
alone gains 37 statements; its zero-hit source-block intersections fall from
495 lines / 367 statements to 446 / 330. Disposal journal is now first at
457 / 200 on both OSes, then worker and finalization journal (402 / 191).
These line intersections are not executable-line coverage. Queue is unchanged;
no old/new/OS/profile union or whole-engine inference is made.

The [JSON report](issue174-continuation-evidence-2026-11-18.json) and
[raw archive](issue174-continuation-evidence-2026-11-18.zip) freeze 1120 Go/build
hashes, complete events, per-line profiles, commands/toolchains and all three
passing development trials. All 1119 prior sources/tests and earlier evidence
remain unchanged. All ZIP entries were verified against the staged originals.
Archive SHA-256: `D819EBD0C32447798548ECD0B7D7D17F64EA35174B9B7FC23183B3CF3E7CC2DE`.

Coverage remains below 95%. The next [PF01–PF03 proposal](issue174-published-failure-iteration-2026-11-18.md)
targets the highest-ranked disposal journal's original-publication/current-failure
authority boundary and includes an explicit requirement clarification. It requires
new approval. Native-success NW05/NW06 and previous CLI/idle/native gates remain open.
