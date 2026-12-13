# #174: complete engine refresh and residual scope

The approved [programme](issue174-coverage-program-2026-11-18.md) continues.
The [report](issue174-engine-refresh-evidence-2026-11-18.json) and
[archive](issue174-engine-refresh-evidence-2026-11-18.zip) retain exact bytes of
1141 Go/module inputs and 45 supporting/tooling inputs, commands, raw events,
profiles, per-block inventory and development failures. Archive SHA-256:
`198CA0D652DBCC01681F21740B5BFB045AC68B2C01BD0A0D608EDB9878C1E087`.

| Complete ordinary engine command | Pass / fail / skip events | Module | prepare | queue |
| --- | ---: | ---: | ---: | ---: |
| Windows | 5745 / 0 / 57 | 15022/17102 = 87.8377% | 5314/5847 = 90.8842% | 3116/4136 = 75.3385% |
| Linux | 5813 / 0 / 53 | 15193/17253 = 88.0600% | 5304/5833 = 90.9309% | 3117/4136 = 75.3627% |

These are whole-engine `./...` commands with `-count=1 -timeout=20m
-coverpkg=./... -covermode=count`. Repeated identical blocks are normalized
within each command, requiring equal statement weights. Commands, source sets,
OSes and native/default profiles are not combined. All 1186 frozen input hashes
were checked after execution began and after both commands finished. Later
first-session-proof tests are absent from these binaries and receive no credit.

The projection-owner cases now include real owned namespace cleanup, preflight
inventory protection and native Windows sharing-denial checks. Whole-engine
callers also exercise journal ownership; their coverage belongs to this complete
command, rather than being added to the earlier narrower checkpoint.
`TestPrepareJobsDeleteBlockedWithoutForce` passes unchanged on both OSes. The M01
failure remains historical evidence; no product fix is inferred from this rerun.

Prepare still needs 241 Windows / 238 Linux covered statements for 95%; queue
needs 814 / 813. Largest Windows residuals include disposal journal 293 zero-hit
block-intersected lines / 143 statements, finalization 189/72, planning read
184/56, manager 179/69, input bundle 179/63, execution 163/71 and common attempt
163/68. Block-intersected lines are a prioritization measure, not line coverage.
The [S01 proposal](issue174-s01-residual-plan-2026-11-18.md) supplies the reserved
exact non-core list and a separately proposed FileOps dependency. It is not yet
approved. Core families continue under the existing programme approval.

All 204 engine production Go inputs match the separately passing connected
native controls. Test/tooling inputs differ. Native PostgreSQL/Liquibase evidence
stays in the [connected checkpoint](issue174-connected-results-2026-11-18.md);
no native profile is merged or relabeled as ordinary acceptance.

The complete Linux CLI rerun retains all 399 CLI source/module inputs unchanged
from M01. Writing output to a native Linux temporary directory and then copying
it verbatim produces 2966 pass / 5 fail / 38 skip events, with no WaitDelay
symptom. Only the four CN05.1 variants and their parent fail, preserving the
agreed #173 dependency. Its 12224/12792 = 95.5597% is diagnostic, not acceptance.
The separate three-package I/O check passes 795/0/2. Output/load conditions
differ, so this neither proves the sole earlier cause nor establishes a CLI fix.

R01 reporting unit tests and extracted workflow syntax checks pass locally.
CI now declares separate per-OS/source campaigns, integer 95% gates and separate
required native evidence. No remote workflow run has been performed. Coverage
acceptance, roadmap completion and the final PR description remain pending.

## Later local journal development

After this frozen milestone, J01/J02 added first-session no-history proof,
admission readback and ordered attempt observations. The complete queue-only
commands on a separately retained 1144 Go/module-input snapshot pass 2271/0/0
on each OS. Their 3107/4136 = 75.1209% is queue-only diagnostic coverage;
whole-engine callers are absent, so it does not replace or combine with the
whole-engine figures above. All 1144 plus 45 supporting input hashes remained
unchanged through execution.

Two files added after those binaries compiled cover immutable suffix repeats
and published-session retirement. The combined focused set, including these
later files, passes 168/0/0 on each OS. It supplies no whole-package coverage
credit. No production change accompanied this journal development; no new
milestone archive or completed coverage claim is made for it.
