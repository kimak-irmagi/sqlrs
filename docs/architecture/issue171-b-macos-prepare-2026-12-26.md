# macOS filesystem qualification for #171 B

The [PR #179 run](https://github.com/kimak-irmagi/sqlrs/actions/runs/51825543689)
at `b24a3a9` passed all 18 contributors and two coverage checks. On macOS
prepare reached 6751/7116 (94.8707%). The minimum is 6761. The digest of
artifact 17868986634 was verified. Line comparison against Linux (6766/7116)
found 15 additional missed statements on macOS.

The largest missed line counts are execution.go (85), liquibase_normal_worker.go
(80), liquibase_source_closure.go (79) and manager.go (73). The worker and
manager show no additional gaps relative to Linux. All differences belong
to the four areas below. Filename selection excludes the corresponding
tests even though the requirements apply to both operating systems.

## MB1–MB4

The four files in `internal/prepare` no longer use the `_linux_test.go` suffix.
They now use `//go:build linux || darwin`. Preserve
all test names, cases, assertions, positive controls and permission restoration.

- MB1. issue173_residual_filesystem checks unreadable PG_VERSION, capacity
  accounting, enumeration and lock errors. Two statements in execution.go
  and seven in capacity.go.
- MB2. issue173_source_closure checks unreadable main and nested files,
  directories and search roots. Estimated gain of four statements.
- MB3. issue173_source_coordinate checks refusal of a nonportable working
  directory name. Estimated gain of one statement.
- MB4. issue173_admitted_metadata checks a settings open error and unchanged
  data after restoring permissions. Estimated gain of one statement.

The projected margin is five statements pending remeasurement. Cross-compile
for Darwin arm64, run on Linux as an ordinary user and repeat CI across all
platforms. Compilation alone cannot qualify filesystem behavior. Root runs
do not qualify. No product, schema, timeout or threshold changes. Repeat
review found no outstanding P0–P2 findings.

## Approved and implemented on 27 December 2026

MB4 uses `issue173_admitted_metadata_permissions_test.go` because
`issue173_admitted_metadata_test.go` already exists. The bodies of all
seven tests are byte-identical. All seven passed under a non-root Linux
account and their profile covers the 15 statements identified above.
CI measures actual coverage on macOS.
