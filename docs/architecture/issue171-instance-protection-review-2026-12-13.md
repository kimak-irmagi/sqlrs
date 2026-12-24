# #171: distinguish instance usage from unfinished prepare authority

Status: accepted by the user on 2026-12-13: correct A03 and preserve existing force semantics.
Architecture requires unchanged force semantics. This is not a coverage
iteration, a schema change or permission to weaken unfinished-work protection.

## Finding

The first A03 `published-instance` implementation incorrectly requires both
`PrepareProtectsState` and queue's prepare-pin reader to return true for an
ordinary instance whose prepare job has already completed. That expectation
was my incorrect implementation of the approved independent-owner scenario.
The green code added ordinary instance references to that boolean predicate.

This changes explicit deletion behavior: `deletion.Manager.DeleteState` consults
the prepare predicate before handling the requested tree. Consequently ordinary
instance usage becomes `active_tasks`, blocking even lawful recursive force
retirement. Existing `TestDeleteStateRecurseForceDeletes` requires that ordinary
instances can be retired and removed by that operation. The approved #171 design
also preserves force/blocked-reason semantics. Its safety rule forbids force
from bypassing unfinished prepare/finalization ownership, not authorized
retirement of every ordinary user instance.

Capacity eviction already independently excludes `StateEntry.RefCount > 0`.
That is the right consumer for demonstrating ordinary-instance protection from
automatic eviction. A completed instance's physical lifetime does not itself
make its old prepare job unfinished.

## Accepted bounded correction

1. Change only the new A03 `published-instance` expectations: verify the actual
   normal instance and terminal job; verify no unfinished prepare ownership;
   require both prepare readers to agree that ordinary instance usage alone is
   not a prepare pin; require the real eviction candidate query to exclude the
   state through its real instance reference. Preserve independent journal/
   file inventories and the published-instance identity assertions.
2. Remove ordinary `instances` from the shared prepare-pin SQL. Keep the new
   durable unfinished-output ownership and the existing clone protection.
3. Keep the old forced-recursive deletion test unchanged and run it alongside
   the corrected A03 and publication-pin refusal regressions. Real unfinished
   prepare/finalization protection remains mandatory in A05/A08 and current
   #174 controls.

Alternative: keep the new expectation and prohibit force retirement of an
ordinary published instance. This changes the approved public contract and is
not recommended. A richer multi-reason policy object is unnecessary for this
correction; callers already distinguish instance usage and prepare ownership.

## Review and decision boundary

Review checked the actual eviction/refcount filter, initial prepare checks in
explicit deletion, existing force control, original A03 requirement and retained
unfinished finalization protection. The correction has no known P0–P2 finding.
AGENTS.md §§2/4 require a decision when new and existing tests conflict; do not
silently alter the ready A03 expectation. Other approved work continues.

User disposition: “Утверждаю исправление A03 с сохранением прежнего force”.
This authorizes the listed new-test correction and shared predicate change;
existing tests remain unchanged.

## Focused implementation result

The corrected A03 expectation first failed against the ordinary-instance SQL
clause, then passed after that clause was removed. Windows joint regression:
28 passing test events (including parents), no failures/skips, across prepare,
queue, deletion and SQLite store. It includes the unchanged recursive force
control and unfinished published-output/source-ownership controls. Linux A03
passed as uid 1000 from an ext4 temporary directory. Raw logs are in the engine
`coverage/issue171-a03-correction-{red,green}-windows.jsonl` and
`coverage/issue171-a03-linux.log`; the latter exit record is zero.

This completes the approved correction only. Other A03 owner families, A05
managed deletion fencing, complete module coverage, race and native-resource
qualification remain open. No full A03 or PR A completion is claimed.
