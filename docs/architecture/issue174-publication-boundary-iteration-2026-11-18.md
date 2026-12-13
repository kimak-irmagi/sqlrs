# #174: proposed publication refusal and planning absence boundaries

> Rejected by the user on 2026-11-18; do not implement as a separate iteration.
> Superseded for planning by the [complete coverage programme](issue174-coverage-program-2026-11-18.md).

Status: rejected; not implemented. Root AGENTS.md §§2/6 require
approval of the next test list and coverage iteration. No existing test change,
product seam, schema, protocol or recovery dispatcher is proposed.

## Requirement audit

Use the final [PF report](issue174-published-failure-evidence-2026-11-18.json) to
rank uncovered source lines before approving this proposal. Target the normal
worker's existing publication consumers and planning artifact absence adapter.
The [working handoff design](issue89-working-instance-handoff-design.md) requires
exact runtime ownership through publication and private cleanup. The
[normal storage boundary](issue89-normal-path-storage-extraction.md) retains the
normal planner, cache-result publication and failure consumers. These branches
have active requirements; they are not proposed for removal as dead code.

The existing API requires exact executor/name and protected-input references
before absence observation. A present protected file cannot be declared absent.
Working publication must stop on task/runner/session/restart/refused native proof
before activation, replacement DB allocation, SQL, transfer or cleanup. Cache
result publication must similarly stop on task/start refusal. These requirements
are already documented; no new product behavior is proposed.

## Final proposed tests

| ID / test | Cases and required observations |
| --- | --- |
| NW10 — `TestIssue174PlanningArtifactAbsenceAuthority` | Through the existing normal absence adapter, accept only the saved executor ID/name or exact protected-input reference. Forward executor absence error/cancellation and original context once. Use actual owned temporary files: present input refuses, removed input accepts; wrong ID/reference/kind refuses before runtime observation and retains unrelated files. This qualifies metadata/order and filesystem absence, not native executor proof. |
| NW11 — `TestIssue174WorkingPublicationRefusalBoundary` | Invoke the existing working-publication consumer using current owned session/access fixtures and observing queue/runtime adapters. Refuse prepare-instance status, runner-stop, session read/missing/wrong cursor, DB restart intent, resume and actual managed-verification boundaries. Each refusal has a control reaching that boundary and stops all later calls. Preserve durable job/session/clone/publication locators, owned helper/config files and published state; no replacement DB, SQL invocation, instance activation, transfer, disposal or terminal success. Do not invent successful native verification or activation. |
| NW12 — `TestIssue174CachePublicationRefusalBoundary` | Invoke existing cache-result publication with a real owned published state/access marker. Refuse prepare-instance status before allocation; reach actual runtime start/managed verification refusal with the exact state and planned operation. Assert safe returned error, retained durable locators and no host SQL fallback, instance activation, finalization or cleanup. Observe the existing result selector choosing cache vs working consumer before their reachable refusals. Successful native start/password/publication remains outside this batch. |

Review existing normal-worker, managed-publication, planning and handoff tests
for contradictions before implementing. Reuse current interfaces and actual
owned inputs; observing doubles qualify only reached consumer boundaries.
No fabricated trusted markers, native proofs, terminal intents or successful
activation. Native-success NW05/NW06 remain explicitly pending. If an essential
case requires a new seam/protocol/native fixture, stop that case for separate
design instead of manufacturing a successful proof.

Draft review found no P0–P2 issue: exact observation limits, positive controls,
bounded existing consumers and native stop clause are explicit. After approval,
run complete prepare/queue suites on both OSes with frozen hashes, raw events
and per-line profiles. Re-rank independently; below 95% request another approved
iteration. No OS/profile union or whole-engine inference. Earlier CLI/#173,
Linux app and idle/native gates remain open.

Final PF ranking on both OSes confirms worker first: **446 zero-hit block-intersected source lines / 330 missing statements**; disposal is second at **418 / 185**, finalization third at **402 / 191**. Each new group targets reached requirements in that first file.
