# #173: remaining alias helper contradictions

Status: approved on 2026-12-06: “Утверждаю H01–H02”; the named changes are
applied. This is separate from A01–A09/setup (also approved on December 6) and
does not expand that authorization. Results below are historical diagnostics.

The full alias/discovery/inputset regression command retained all inputs and
reported 489 pass / 5 skip / 10 failed test events. Parent events are included.
It found two additional contradictory helper subtests that the earlier
name-filtered command did not select. The fallback diagnostic failure was a
product regression: alias missing-operand messages must retain their existing
case. Its production fix requires no test amendment.

## Exact proposed changes

| ID | Existing subtest of `TestCreateRelativizeHelpers` | Change and retained controls |
| --- | --- | --- |
| H01 | `relativizeLiquibaseCreateArgs` | Supply actual valid XML/defaults files and eligible local roots. Check each search spelling separately with one occurrence, preserved resource name, projected defaults/root coordinates and `--verbose`. Replace the positive duplicate/URI fixture with explicit duplicate and URI refusals. Change both trailing/missing-operand positives to refusal controls; retain the outside-workspace refusal. Do not remove any scenario or weaken exact successful projection checks. |
| H02 | `relativizeLiquibaseSearchPath` | Change only the expected middle blank root to the alias-relative coordinate of the original cwd, preserving its position. Keep the two raw URI helper values and the other root unchanged. Public creation continues to reject URI resources through H01/A01/A02. |

H01 now tests the approved semantic binding boundary used by alias creation,
including rejection before writing. It must not preserve a second permissive
parser that accepts malformed invocations. H02 remains a pure coordinate helper
control; it does not authorize public URI admission.

Review: no known P0–P2 in this bounded amendment. The positive fixture has real
selected inputs, every former scenario remains represented, unsafe invocations
receive explicit negative controls, and empty-list semantics remain independently
covered by SP01–SP24. AGENTS.md §§2/4 require user approval before changing these
ready tests.

Evidence: `coverage/issue173-consumers-binding-package-regressions-v6-20261205.*`.
This command is diagnostic; no complete CLI or native qualification is claimed.
