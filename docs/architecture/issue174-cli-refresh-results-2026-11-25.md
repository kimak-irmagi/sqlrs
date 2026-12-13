# #174: current complete CLI regression refresh

Status: both complete commands finished with the preserved CN05.1/#173 failure.
These are failed-command coverage diagnostics, not green CLI acceptance.

| Complete default CLI command | Pass | Fail events | Skip | Covered / total |
| --- | ---: | ---: | ---: | ---: |
| Windows | 2922 | 5 | 21 | 12119/12583 = 96.3125% |
| Linux | 2966 | 5 | 38 | 12222/12792 = 95.5441% |

Each command uses `go test ./... -p=1 -count=1 -timeout=10m -coverpkg ./...`
with its own JSON, stderr, exit and coverage files. Go 1.25.5 is recorded on both
platforms. Profiles and platform denominators remain separate; no engine/CLI or
cross-command union is credited. Both exit codes are **1**.

The only failing leaf cases are the four combinations in
`TestIssue89CNLiquibaseBlobArtifacts`: `--searchPath` and `--search-path`, each
with split and equals defaults arguments. The fifth failed test event is their
parent, not another regression. Package-level failure events are not added to
the test count. All other executed tests pass. The approved search-root behavior
still conflicts with main's refusal contract; the user's prior decision retains
both requirements and makes CN05.1 dependent on #173. No assertion, test selector,
skip policy or product search-path behavior was changed to hide this result.

The matching source manifest is `coverage/cli-2026-11-25-v1-build-sources.json`,
SHA-256 `1d5f69d1e545c5a969dd1de4824e7b547fcf7cae7cfa2f84b027e892a330e8de`.
It retains 556 source/data/workspace inputs and their exact bytes under the
matching `-build-inputs/` directory. Its 525 CLI/runtime-go Go/module files match
M01 byte-for-byte: no additions, changes or removals. The current runner verifies
the complete inventory before and after each command; no Go cache path is changed.

Raw command prefixes are
`frontend/cli-go/coverage/issue174-programme-2026-11-25-{windows,linux}-cli-v1`.
Each `.summary.json` contains the single command's per-file uncovered blocks,
source coordinates and failed test names. Raw JSON retains every skipped case.
Default skipped native/init/btrfs checks receive no native acceptance credit.
The associated JSON report records those case lists and source provenance.

The numerical minimum is exceeded in these failed profiles. Green CLI acceptance
remains dependent on resolving #173 and any applicable native gates; it is not
declared complete by these percentages. Independent approved engine quality work
continues under the finite programme.
