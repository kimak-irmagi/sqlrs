# Issue 171 first delivery boundary

PA01–PA04 approved on 2026-12-22. Two scenarios on 8731d8c require later mechanisms.
The original combined tree remains intact.

## PA01. A03 restore history

Keep `clone-source/retained-history` in A in
`issue171TestRetainedSourceOwners`. Deliver the entire
`restore-source/retained-history` case in B with normal cache handoff,
preserving every assertion. A has no producer for this history. Do not
manufacture it. The active selection owner test in A requires the queue
method `SelectLiquibaseCacheTarget`. Keep transfer and worker invocation
in B. Include B01/B02 selection checks with the method.

## PA02. A07 instance refusal

Keep both real submissions and prohibit a new DB, repeated SQL or instance
delivery. Only on A assert the existing `failed` and `internal_error`
for unavailable input in `instance-materialization`. Restore the exact
`recovery_required` expectation with the psql journal in C. Never accept
both outcomes simultaneously or alter production behaviour to pass the test.

Review excludes credit for B or C in A. The alternative requires simultaneous
delivery of all three mechanisms and prevents independent qualification of A.

## PA03. Distinct job IDs in A04

Give the two psql submissions in TestIssue171A04ReferencePublication distinct job IDs. Keep one SQL execution, one state and two successful instance publications.

## PA04. A final read after activation

TestIssue174PsqlColdStateReadAuthority injects failures at every real read. Section 4A requires final validation immediately before publishing the reference, with native activation outside the lock. The new final read therefore happens after activation. Keep zero activations for every earlier failure. For this final read alone require exactly one activation and one SQL execution. Identify it by the positive control's trace, preserving every failure point. Check failure, no instance, no returned result and no surviving runtime in all cases. Holding the lock across native work violates the approved lock order. Omitting the final read would leave the publication check incomplete.
