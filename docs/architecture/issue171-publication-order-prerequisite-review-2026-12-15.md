# Issue #171: eligibility at final instance publication

Status: approved by @evilguest on 2026-12-15; implementation and qualification continue. The proposal-stage discussion below is retained as provenance.

## Observed contradiction

`TestIssue171A04InstancePublicationAdmissionFirst` is a new draft for A04's
`instance-publication/admission-first` cell. Real ordinary producers finish all
three SQL steps and publish their state/task/cursor tuples. The test stops at
the final instance-reference transaction while the eviction descriptor is held,
then calls the actual deletion manager and requires an OS-descriptor wait.

The draft fails that prerequisite on Windows:
`coverage/issue171-publication-order-windows.jsonl`, line 16. The deletion
manager correctly returns `blocked/active_tasks` at its earlier read-only
`store.PrepareProtectsState` check (`internal/deletion/manager.go`). It does not
enter the later descriptor callback. A02 requires this same real unfinished-job
output pin; successful terminal completion later transfers protection to the
ordinary instance reference. There is no eligible deletion of that original
output at this final normal publication boundary.

The accepted programme explicitly distinguishes early negative refusal from a
losing **eligible positive** admission/removal that must wait. Counting this
draft as the latter would be false. Removing the earlier output pin or forcing
negative preflight to wait merely to satisfy the draft would have no justified
product requirement.

## Proposed correction

1. Preserve every existing test and all protection, readiness and descriptor
   requirements. Keep both A04 final-publication cell identifiers visible.
2. Correct only this new, never-passing draft to assert the real early refusal
   while publication is held, no destructive/native deletion, then successful
   publication of the same original DB. Label it a negative prerequisite/control,
   without credit for an eligible losing-removal wait.
3. Qualify final working-instance reference exclusion separately with
   `TestIssue171A04WorkingPublicationFence`: actual descriptor held at the SQL
   writer, native credential work outside it. The A07 unready-output control
   proves physical readiness is independently rechecked before reference commit.
4. For final-publication cells whose ordinary producer already owns a source
   pin, report eligible positive removal as structurally inapplicable at that
   boundary, with this exact producer/protection proof. Retain the actual
   positive-winner/wait requirements at the earlier source-admission boundaries
   (common hits, clone source, Liquibase cursor/restore and selection/handoff),
   where a lawful eligible-removal prerequisite can exist. Their unfinished
   tests remain open; this correction supplies no passing credit to them.
5. Before extending the same classification to another final-publication path,
   demonstrate its real producer and prior pin independently. No blanket waiver
   of A04 or of future ordinary/native/death requirements.

Alternative: keep the current positive-wait expectation open and require a
specific lawful ordinary producer whose source is eligible for removal at the
final publication boundary. No such producer has been established for the
working-instance path; do not manufacture one by bypassing guards or pin writes.

## Review

No known P0–P2 issue in the proposed correction: it preserves the safety
requirements, separates an invalid fixture premise from production behavior,
and records exactly which observations can and cannot close a cell. It changes
the accepted A04 accounting/oracle, so AGENTS.md §§2/4 require the user's explicit
decision before changing this failing draft. Independent #171 work continues.
