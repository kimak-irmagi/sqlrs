# #174: closed DTO and infallible parser audit

Status as of 2026-11-29: DT01–DT05 and FL01–FL02 are approved and applied; see the
[decision record](../adr/2026-11-29-issue174-bounded-dead-code-removals.md).
The candidate manifest and overlay receipts below are historical pre-approval
evidence. This scope is separate from the 47-statement reconciler and the three
earlier S01 deletions. Fresh qualification uses the actual changed source.

The coverage programme requires a requirement trace for uncovered statements.
The following seven error branches have no possible returned-error input in
their current concrete types or local control flow. Zero coverage is not the
proof; the complete type and caller audit below is.

| Candidate | Existing operation | Proof and bounded change |
| --- | --- | --- |
| DT01 | `submitObservedForPurpose`: Marshal `Request` | Strings, bool, slices of strings, map of string to string and a pointer to string only. Remove the impossible returned-error arm; retain encoding and admission. |
| DT02 | `updateTaskStatus`: Marshal `*ErrorResponse` | Three string fields only. Keep exact task error bytes and the real queue error paths. |
| DT03 | `succeed`: Marshal `Result` | Six string fields only. Preserve managed DSN clearing, encoding and all persistent/event operations. |
| DT04 | `failJob`: Marshal `*ErrorResponse` | Same closed DTO as DT02. Keep failed status, first terminal data and event operations. |
| DT05 | `admitContainerLiquibase`: Marshal `persistedContainerRequest` | Embedded Request and a pointer to containerAdmissionSnapshot, whose fields are string slices and one string. Keep the snapshot and admission/confirmation protocol. |
| FL01–FL02 | `parseLiquibaseUpdateSQL`: two calls to local `flush` | Every return is nil. Make the closure return no value and call it directly; preserve changeset order, SQL bytes/hashes and the outer parser's actual validation error. |

These graphs contain no interface, floating point, function/channel, recursive
reference, unsupported map key or custom JSON/Text marshaler. The package audit
found no MarshalJSON/MarshalText methods for these DTOs. Nil pointers and invalid
UTF-8 do not introduce a returned Marshal error for these types. Resource panics
are not returned errors and are not reclassified. A future DTO type change must
revisit this contract; the candidate comments point here.

Do not generalize this proof to maps of `any`, caller-supplied RawMessage,
finalizationcodec validation, arbitrary error types, filesystem/driver errors or
other branches. `capacityError`, appendEvent's existing success guards and every
other condition stay unchanged. The parser still returns its genuine missing
changeset error. Existing tests are not changed or removed.

The exact candidate is
`coverage/issue174-closed-dto-removal-candidate.patch`; original/replacement hashes
and the three replacement paths are in
`coverage/issue174-closed-dto-removal-candidate.json`. It changes only manager.go,
liquibase_container_binding.go and liquibase.go. All signatures visible outside
the local flush closure, native capabilities, schemas, CLI and API remain intact.

Alternatives are retaining honest zero coverage, or adding artificial serializer
failures for DTOs which cannot produce them. The latter creates a testing seam
without a product requirement. The proposed bounded deletion follows the earlier
S01 approach, but that prior approval covers only its named three branches.

The candidate was compiled through overlays with the public connected workflow,
owned-marker failure/capacity cases, cold/fresh entropy matrix and complete
argument/checksum tests: 34 pass on each OS, zero failures/skips. Receipts:
`backend/local-engine-go/coverage/issue174-closed-dto-candidate-2026-11-26-{windows|linux}-qualified-overlay-v1.*`.
These are candidate checks, not a new full/native qualification or an acceptance
percentage. No profile is merged into another command. Review found no known
P0–P2 issue in this exact bounded proposal.

Root AGENTS.md §6 requires approval of the resulting removal plan. This audit is
prepared for that decision; neither the owned-artifact approval nor a reply about
the separate 47-statement reconciler authorizes these seven removals.
