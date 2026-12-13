# #174: combined v15 qualification, November 30

Status: complete Windows/Linux engine retries passed. Native Liquibase's first
command failed on registry token timeouts. Remaining qualification and fresh
CLI results are in the [December 4 checkpoint](issue174-qualification-results-2026-12-04.md).
Overall #174 acceptance remains open.

## Source and successful bounded controls

The [November 29 checkpoint](issue174-approved-removals-results-2026-11-29.md)
records approved removals and byte-identical integration of the T/J/P metadata
families and SB01–SB02. All 791 Go/module inputs and 45 supporting inputs remain
at `coverage/programme-2026-11-29-combined-v15-build-sources.json`, SHA-256
`6f79900c20e42226b3475dd1974d11788ebb0469f7da3fbc7af9efce104c420b`.
The complete Linux snapshot overlay passed 88 events with one existing skip;
it is command-boundary evidence, not native Btrfs qualification.

## First combined Windows command is unqualified

The first full Windows v15 attempt recorded 2827 passing test events, eight
skips, and a prepare package failure. At
`TestIssue174NormalSessionStartup/publication`, Go reported
`Test killed: ran too long (33m0s)`; package elapsed time was 32184.861 seconds.
Windows Kernel-Power events confirm sleep/resume during the campaign. The raw
events are in `coverage/issue174-host-power-events-20261130.json`. This supports
an environmental interruption diagnosis; it does not establish a product defect
or make a partial profile a complete module/package result.

After the package failure was discovered, only the verified owned Go process
tree was stopped. Its receipt is
`coverage/issue174-v15-windows-failure-stop-20261130.json`. The original prefix
`issue174-combined-2026-11-29-windows-engine-v15` retains JSONL, stderr, exit
4294967295, partial profile and successful before/after source verification.
The serial controller stopped; no Linux/native/race command was credited.

The exact interrupted subcase then passed in 0.52 seconds on unchanged v15,
with no skips or assertion changes. The focused receipt is
`issue174-startup-reproduction-2026-11-30-windows-v15.verification.json` under
engine coverage. It is reproduction evidence, not a full-suite replacement.

## Retry execution contract

The complete Windows retry passed: 11519 successful test events, 57 skips,
zero failures, module 16784/17552 (95.6244%). Every package meets 95%.
Prepare is 5533/5823 (95.0197%), queue 3963/4167 (95.1044%), command
375/394 (95.1777%), snapshot 93/96 (96.875%). The exact independent report is
`coverage/issue174-combined-controls-20261130-windows.json`.
These are actual full-command totals, not a union with overlays or v13.

Fresh commands use `issue174-combined-2026-11-30-{windows|linux}-{mode}-v15-r1`
under engine coverage. The source snapshot, Go 1.25.5, standard caches, serial
packages, count=1, full-suite 30m package limit and cross-package instrumentation
are unchanged. Default, native and targeted race commands remain independent.
Required native roots, zero skips and stable image/JDBC inputs are checked by
the native wrappers. No old/new or cross-OS profile union is permitted.

The Windows launcher requests `ES_CONTINUOUS|ES_SYSTEM_REQUIRED` through
`SetThreadExecutionState` for its calling thread during the serial campaign.
Its `finally` restores the previous state. The request and restoration are
recorded in `coverage/issue174-combined-retry-serial-status-20261130.json`.
This is an execution control, with no product source or test-list change.

After complete commands, the report must independently assess the module and
each affected package against 95%, retain exact skips and raw hashes, and
qualify required native/race controls separately. CLI CN05.1/#173 and valid RF
transferred/released/closed positive histories remain open. Roadmap completion
and ready-PR status are not claimed.

CLI input identity was checked separately: all 556 CLI/runtime/support inputs
match the retained November 25 manifest, including the workspace file. The
receipt is `coverage/issue174-cli-input-identity-20261130.json`. This does not
re-execute CLI or turn its known CN05.1/#173 failure into a green qualification.

Fresh complete Windows/Linux CLI commands are queued after the engine/native/
race controller. Their separate source manifest is
`coverage/cli-2026-11-30-v2-build-sources.json`, 556 inputs, SHA-256
`ed897d2648f46df74acf76bebb5ae8db69a841a7730ef9a036570f6978de51e9`.
They preserve the complete approved test inventory, including CN05.1. Any
nonzero result remains a failed command, even if all failures belong to #173.
