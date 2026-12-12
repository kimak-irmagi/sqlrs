# #174: unreferenced capture reconciler

- Conversation timestamp: proposal 2026-11-25; accepted 2026-11-29, Asia/Bangkok (exact approval time unavailable).
- GitHub participant: @evilguest (41718235).
- Agent: Codex / GPT-6.
- Status: accepted on 2026-11-29; see the [approval and bounded implementation decision](2026-11-29-issue174-bounded-dead-code-removals.md). The proposal below records its original rationale.
- Question: remove the unreferenced `reconcilePlanningCapture` function, retain
  it with zero coverage, or separately design a recovery caller under #170?
- Alternatives: bounded removal of this function and imports used solely by it;
  retention as dormant code; a separately approved recovery implementation.
- Proposed decision: remove only the unreferenced function after approval,
  retaining its live neighboring error/interface declarations and all tests.
- Rationale: identifier search finds no caller or function-value reference to
  the unexported package function. Current normal planning uses
  `captureNormalPlanningDB`. Exercising a dormant helper only in a new test
  would not establish a shipped workflow. The 47-statement weight is evidence
  accounting, not a reason to remove reachable behavior.

See the paired [reachability audit](../architecture/issue174-capture-reconciler-audit-2026-11-25.md).
This proposal supersedes no producer/recovery ADR and changes no schema,
externally callable journal consumer, native authority or deferred requirement.
The required root AGENTS.md §6 decision was supplied on 2026-11-29. The approved
finite coverage programme continues independently; deletion alone is not acceptance.
