# #174: remaining macOS initialization failures

Status: accepted 2026-12-13, Asia/Novosibirsk: «Утверждаю AM04–AM06».
Darwin tests and actual full macOS CLI qualification are complete; other #174 gates remain.

## Actual qualification result

The full CLI command in [CI 49110884904](https://github.com/kimak-irmagi/sqlrs/actions/runs/49110884904)
passed 3,411 events, including all 18 AM01–AM06 events, with the same 42 existing
skips. App reaches **4609/4849 (95.0505%)**, module **12353/12913 (95.6633%)**.
Both exact minimums pass. The three identified init returns were covered; no
old test or product code changed. Manifest revision
`65afc8aa4822d2e92becf7043a0684e0ffb1f448` tests head `6a4fb52` against main.
Profile SHA256: `4d47d72c5c6439657b5590634970984c8ef56b12d5bbdf338e50dc3e21a1c368`.
Raw command output, profile and successful-command manifest are retained under
`coverage/issue174-ci-49110884904/coverage-cli-macos-latest`; the exact per-block
report is `coverage/issue174-ci-49110884904/macos-am-command-report.json`.
This qualifies the macOS CLI command only. Remaining complete engine, native,
race, review and final-head CI gates still apply before #174 closes.

## Measurement

The full actual macOS CLI command in [CI 49106794441](https://github.com/kimak-irmagi/sqlrs/actions/runs/49106794441)
passed 3,408 test events, including all 15 AM01–AM03 events, with 42 pre-existing
skips. Its manifest records merge revision
`a861e6fe8724deff0e80d36c6058e0a2006cc142`, whose parents are main `1cee541`
and head `d5f1418`. Profile SHA256:
`443e955a39e898a3820bead7f97d4da88d2111b77e0de51f32ce2f7a0a9d3d0e`.
CLI coverage is 12349/12913 (95.6323%); app coverage is 4606/4849
(94.9887%). The exact app minimum needs 4607 covered statements: one remains.
The previous estimate of twelve additional statements was wrong; the actual
gain is seven, including four in init.go. No rounding or profile union is used.

The per-block inventory is retained in
`coverage/issue174-ci-49106794441/macos-am-command-report.json`. init.go still
has the largest remainder, 69 uncovered statements. Most require another OS,
native Btrfs, or more involved remote setup. Three reachable public-init error
boundaries remain uncovered at lines 274, 320 and 396. The finite list below
tests these documented requirements with positive controls, rather than adding
an arbitrary invocation to execute one statement.

## Proposed tests AM04–AM06

All tests run on Darwin with isolated HOME, user sentinels and complete
before/after file inventories. Local cases use an explicit state store and real
native engine validation through the existing resolver. The remote case uses
a loopback HTTP discovery server and the existing output-writer boundary. Existing tests and product code remain unchanged.

| ID | Requirement and independent observations |
| --- | --- |
| AM04 | An invalid user configuration prevents public copy initialization before host resolution. Use a real malformed YAML file in the isolated Darwin user-config directory, a valid-control invocation without that file, exit 64 and the host-configuration diagnostic. Preserve the malformed bytes, workspace and user sentinel; count zero host/provision calls on refusal. |
| AM05 | Updating a previously validated workspace cannot silently replace configuration that disappears before its required re-read. First prove a normal copy update preserves custom configuration. In the failure case, the existing host resolver delegates real engine validation and then removes only the fixture config. Expect exit 4 and the read-config diagnostic, no replacement config, no extra files, preserved unrelated workspace bytes. Compare against the inventory immediately after the deliberate external removal. |
| AM06 | A provider-list output failure after successful remote configuration publication returns the original writer error without losing the saved configuration. First prove successful remote init using a loopback discovery server and ordinary writer. In the failure case use an existing-style failing writer, check errors.Is identity, a valid saved remote-session profile with the discovered endpoint/installation/provider information, unchanged user sentinel and no unexpected files. Count zero host/provision calls. This distinguishes output failure from failed configuration publication; no real authentication or external network is involved. |

Requirements derive from [initialization](../user-guides/sqlrs-init.md), including
valid configuration, explicit update and atomic filesystem mutation. The tests
do not introduce CLI syntax, product interfaces or recovery behaviours. They
exercise configuration refusal, required re-read and output failure after publication
through existing boundaries. AM05 deliberately models a change by another actor; that injected removal
is the expected baseline, never falsely reported as an initialization mutation.
AM06 instead requires the successfully published configuration to survive the
subsequent output error.

## Review and verification

Review checked the public call order: configuration load precedes host resolution;
the resolver precedes the update re-read, while provider-list output follows successful publication. The ordinary
successful controls prove that each fixture reaches its intended boundary.
All source paths are test-owned and Darwin paths use physical spelling. Existing
tests do not contradict these refusal and preservation requirements. No known
P0–P2 findings remain. No old assertions, guards, thresholds or skips change.

After approval, implement all three cases and rerun the complete macOS CLI
command, retaining raw JSON, successful-command manifest and exact per-block
coverage. The three identified returns provide a measured candidate margin of
two statements above the minimum, but only actual measurement grants acceptance.
Continue the existing independent Windows/Linux, native and race programme;
do not mutate a running command's frozen inputs. If the measured result remains
below 95%, follow AGENTS.md §6 rather than weakening the gate.
