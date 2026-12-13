# #174: approved normal startup/step boundaries

Current qualification (2026-11-18): the separately passing native PostgreSQL and
five real Liquibase controls are recorded in the
[connected checkpoint](issue174-connected-results-2026-11-18.md). The pending
native-success wording below describes this earlier bounded iteration; its
historical evidence is unchanged. Native profiles are not ordinary coverage.

Status: approved on 2026-11-17 (reply: “да”). NW04 implemented; reachable NW05/NW06
boundaries implemented, with native-success cases explicitly pending separate
fixture design. No existing test, public interface or schema changed. The missing
session regression is fixed within the approved NW06 contract, preserving CT08.

## Requirement audit and scope

The fresh [QF profiles](issue174-failure-evidence-2026-11-15.json) rank normal
worker first on both OSes: 591 zero-hit block-intersected lines / 439 missing
statements. Disposal journal is second at 509 / 231. These line intersections
are not an executable-line rate. This batch targets the
current ordinary `liquibase_normal_worker.go` startup, readiness adapter and
pre-publication execution boundaries. They are consumed by the normal container
coordinator and implement the retained [storage boundary](issue89-normal-path-storage-extraction.md)
and [working-session design](issue89-working-instance-handoff-design.md).
They are not dead code or a reason to import #170 recovery/#171 dispatch.

## Final approved tests

| ID / test | Cases and required observations |
| --- | --- |
| NW04 — `TestIssue174NormalReadinessBoundary` | Forward the exact planned runner name, session/runner/config/helper/generation tuple and bounded child context to the real readiness capability. Immediate readiness; transient refusal then readiness; cancellation during refusal. Return the capability's digest/size only after success, propagate cancellation with no partial proof. Exercise the actual adapter; payload authentication remains the existing runtime reader's responsibility. Use call observations/context cancellation, not arbitrary sleeps or product timer hooks. |
| NW05 — `TestIssue174NormalSessionStartup` | Fresh DB and retained-planning-DB controls through normal session admission and readiness. Helper publication and exact journal intent precede allocation/start; retained transfer preserves the complete clone/DB tuple and allocates no replacement. Refuse generation/plan/transfer, actual owned helper publication/materialization, connection/configuration, runner launch and readiness boundaries separately. Failure keeps durable locators and owned files available for cleanup, with no alternate DB/session or SQL invocation. Keep existing refused/indeterminate transfer controls. Build owned projection/settings through existing APIs; do not fabricate trusted root markers. |
| NW06 — `TestIssue174NormalStepOutcomeBoundary` | Missing/unreadable exact session; stopped DB resume request, adapter resume, managed verification and DB-ready acknowledgement before invoking the child; refusal at each boundary. Preserve one exact reservation on an invocation/capture error; no replay, terminal handoff or invented child result. A complete nonzero capture yields the known-child failure category. A successful child reaches managed verification, snapshot preparation and exact DB-quiescence journaling before seal/publication; refusals stop later actions. Retain the invocation locator for ordinary failure/cancellation cleanup. Full seal/state publication and live handoff remain separate existing controls. |

Every variant has an explicit observation and a positive control reaching its
boundary. Reuse current interfaces, normal queue/access/projection/file APIs
and existing boundary doubles. Real owned file/access effects and observing
runtime/journal doubles qualify startup/step ordering, not actual SQL durability
or native readiness/absence. Existing QD/QF SQLite and native opt-in suites remain
separate controls; no synthetic happy path replaces their evidence. Do not
inject entropy failure, rewrite globals or corrupt root markers to color guards.
If a required case needs a new seam/protocol, stop it for separate design.

Draft review found no P0–P2 specification issue: exact observation limits,
ordinary reachable consumers, no recovery activation and bounded scope. After
approval, compare current coordinator, planning-transfer, readiness and worker
tests for contradictions before writing additions. Run full prepare/queue on
both OSes with frozen hashes, complete events and per-line profiles. No profile
or OS union; re-rank and request another iteration if the target remains unmet.
CLI CN05.1/#173, the Linux app gap and prior native failures remain open.

## Implementation boundary, 2026-11-17

Existing tests were reviewed for contradictions; none requires changing. NW04
qualifies all three adapter outcomes. NW05 qualifies retained-clone startup
through real owned helper/config files and observed runner readiness, plus
generation/plan/transfer, publication/materialization, connection/configuration,
runner and readiness refusals. Fresh DB startup reaches the actual native
verification refusal after exact saved-name allocation. NW06 qualifies missing
and unreadable exact sessions, restart/resume/managed-verification refusal,
uncertain invocation and known nonzero capture. Locators remain available.

Native verification calls `dbms.VerifyManagedAccess` directly. The planned
observing doubles cannot supply successful native proof through an existing
consumer interface. Under the explicit stop clause above, fresh startup through
activation/readiness, post-verification DB-ready refusal/positive resume, and
successful child through snapshot preparation/quiescence remain **unqualified**.
They require separately reviewed native fixtures; no new seam or fake proof was
introduced. These are pending cases, not skipped tests or completed requirements.

The new missing-session test exposed replacement of the cleanup locator with a
zero record. Normal step reads now validate found/retired/immutable identity
before assignment. A first full run exposed CT08 error preservation; the final
implementation retains the original journal error and its one-call boundary.
Existing tests remain unchanged. See the [decision](../adr/2026-11-17-issue174-session-locator-preservation.md).

## Measured evidence

| Complete prepare/queue run | Windows | Linux |
| --- | ---: | ---: |
| All parent/subtest events | 1556 pass / 0 fail / 24 skip | 1561 / 0 / 22 |
| New NW04–NW06 events | 25 / 0 / 0 | 25 / 0 / 0 |
| prepare statements | 4787 / 5842 = 81.9411% | 4779 / 5828 = 82.0007% |
| queue statements | 2608 / 4136 = 63.0561% | 2608 / 4136 = 63.0561% |

The [JSON report](issue174-startup-evidence-2026-11-17.json) and
[raw archive](issue174-startup-evidence-2026-11-17.zip) freeze 1118 Go/build-input
hashes, all events, failed/interrupted development logs, toolchains, profiles
and per-line block coordinates. All previous tests are unchanged; only the worker
product source and one added test file differ from QF. Archive SHA-256:
`4D7CF05D11975A8D3878D69B1A75AA54A770169F20CB5DB4645E6CFBD9F3CE31`.

The worker gap falls from 591 block-intersected zero-hit source lines / 439
statements to 495 / 367 on both OSes. The highest remaining file is disposal
journal, 509 / 231. These source-line intersections are not executable-line
percentages. No whole-engine rate or cross-profile/OS union is claimed.
Coverage remains below 95%; the [QP01–QP03 proposal](issue174-published-disposal-iteration-2026-11-17.md)
requires separate approval. Unqualified native cases above remain pending.
