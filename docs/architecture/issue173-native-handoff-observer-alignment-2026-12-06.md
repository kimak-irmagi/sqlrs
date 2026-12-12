# #173: native cleanup observer and delivered working handoff

Status: E16 approved on 2026-12-06 by the user ("оба предложения приняты").
Apply the exact observer alignment below, retaining all independent ownership
and normal deletion checks.

The clean-PG-environment native command reaches real D01/D02 migrations,
ordered journal/checksums, warm cache/reuse, ownership inventory and normal
instance deletion. Both fail exactly the same old observer assertion:
`historical working/planning container leaked before fallback cleanup`.
Evidence: `coverage/issue173-native-windows-clean-v2-20261206.*`, 2 pass /
3 failed events including the parent, zero skips; source/JDBC/image inputs
were unchanged. This failed profile is diagnostic, not native acceptance.

The ready helper `assertSuccessfulLiquibaseContainerRetirement` treats every
`prepare_clones.db_runtime_id` as a container that must be physically absent.
The delivered #89 path deliberately transfers the completed working database
to the published instance. The existing `TestMainPathLiquibasePrepareDocker`
requires the published runtime ID to equal the database that applied the suffix.
Therefore this old absence assertion contradicts the required reuse whenever
the physical ID remains in its historical clone row.

Proposed exact E16 change:

1. Validate published instances through the existing independent Docker
   inventory, access owner, managed labels, physical identity and owned root.
2. Keep unconditional absence checks for all session runners and step executors.
   A historical clone DB may remain only with the exact current transfer receipt:
   `instance_transferred` disposal linked to the same job/session/clone/runtime,
   instance/state/operation/runtime-directory tuple, selected success outcome
   digest and finalization instance pin. Require the released clone, retired
   session/runner absence and live matching instance access owner. A missing,
   ambiguous, unreadable or conflicting receipt is failure, not an exemption.
3. Keep the independent inventory equality: every test-owned surviving container
   is exactly a verified published instance. No generic instance-table, name or
   label whitelist may exempt an executor or an untransferred DB.
4. Keep normal product deletion of every published instance and the subsequent
   independent zero-owned-container check before fallback cleanup, unchanged.

No product schema, runtime behavior, disposal authority, native SQL/checksum/
cache assertion or D03 refusal changes. Repeat real D01/D02/D03 after the
observer change. Existing queue handoff authority tests remain independent
controls; no helper-only imitation test is proposed.

Review: a generic “published ID” exception would hide leaked historical DBs;
the proposal instead requires the complete actual handoff authority and retains
unconditional executor absence plus physical deletion checks. No known P0–P2
remains in this bounded amendment. The alternative is to retain the observer
failure explicitly; changing production to destroy the transferred live result
would violate delivered #89 behavior.


Implementation clarification from the delivered finalization owner: the
operation preserves `session.start_id` as provenance. After successful terminal
commit, `instance_pin` is NULL by design. At this observer checkpoint verify the
canonical selected success outcome and exact instance/state tuple, succeeded
job, confirmed projection retirement and discharged pin; requiring a still-live
pin would contradict normal completion/deletion. During transfer retirement the
existing queue authority tests continue to require the exact live pin. This
clarifies the approved actual-protocol observer; no product behavior changes.


Implemented and verified on 2026-12-07: see the [source-capture/E16 results](issue173-source-capture-results-2026-12-07.md). Functional evidence is passing; coverage and #170 continuation gates remain open.
