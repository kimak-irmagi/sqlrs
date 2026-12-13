# Qualify default coverage per OS and source revision

- Conversation timestamp: programme approval on 2026-11-18, exact approval time
  unavailable; implementation record 2026-11-18T14:49:57Z (Asia/Novosibirsk 21:49).
- GitHub participant: @evilguest (41718235).
- Agent: Codex / GPT-6.
- Status: implementation of the approved #174 programme's CI/R01 direction;
  local tooling checks pass, remote CI qualification remains pending.

## Question and alternatives

How should the existing fast/slow engine jobs and three OSes provide coverage
without a maximum across platforms or native/default runs certifying an OS that
did not reach the required coverage?

Alternatives were retaining the global maximum, lowering or waiving the gate,
running one serial job for everything, or defining explicit same-source default
campaigns per OS while retaining separate required native jobs.

## Decision

Use the last alternative from the approved
[programme](../architecture/issue174-coverage-program-2026-11-18.md).
Keep both engine shards and all three OSes. Instrument the entire engine within
each shard. A successful command writes a manifest binding source revision,
runner, default scope, exit status and raw profile SHA-256. CLI has its own
successful default manifest. The pure maintenance module validates exactly one
fast and one slow engine shard plus one CLI profile on the same OS/revision.
It normalizes duplicate blocks with equal statement weights and combines hit
presence only within that declared campaign. Conflicting, missing, failed,
foreign-module, native or mixed-identity input is rejected.

Preserve the 95% minimum for each module and the issue's affected packages
(prepare, queue and CLI app). Report exact statement weights and missing blocks;
rounded display values never decide acceptance. Report three separate campaigns.
The same-OS combined module percentage is diagnostic only. Existing managed
native tests remain required; a separate Linux job requires all five approved
real Liquibase selectors to pass without skips and retains image/JDBC identities.
Neither native profile contributes to default percentage gates.

## Rationale and consistency

This preserves parallel test execution and makes the accepted measurement unit
explicit. SHA binding and strict scope checks prevent stale or unrelated raw
profiles from silently filling gaps. The maintenance module is independent of
runtime behavior and has no public CLI/API. Its tests cover rejection and exact
95% semantics before workflow integration.

The bounded slow-group timeout remains twenty minutes on Windows and extends
to Linux/macOS for the complete matrices; no tests or durability settings are
removed. This preserves the file-backed storage/reopen/native requirements of
[the SQLite fixture ADR](2026-09-16-memory-sqlite-test-fixtures.md). The historical
#89 coverage exception is unchanged and does not qualify #174. Prior ADRs retain
their original scopes; none is made obsolete by this reporting correction.

## Integration update, 2026-12-12

The same-OS/default-only measurement decision remains accepted. Its two-command
Windows execution detail and aggregate allowance are narrowly superseded by the
[explicit-layout integration record](2026-12-12-issue174-coverage-layout-integration.md)
and the delivered [isolated-suite allowance](2026-12-12-windows-coverage-suite-allowance.md).
Current Windows CI requires all four contributors; other OSes retain fast/slow.
