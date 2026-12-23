# Issue 171 part A residual coverage

22 December 2026. All 31 Linux packages passed with 18,241 of 19,049 statements covered (95.7583%). Two packages fell below 95%. The Windows rerun passed all 31 packages with 18,084 of 18,898 statements covered (95.6927%). Both platforms had the same gaps in the two packages below. See the engine's `coverage/issue171-audit-linux-lines.tsv` and `coverage/issue171-audit-linux-blocks.tsv`.

## Deletion (253 of 269, 3 more needed)

Start with `state_fence.go` (22 lines with missed blocks) and then `manager.go` (18). A05 and A06 require deletion authority until file mutation.

- DA01. Cancel before the standalone check and after the descendant check. Propagate state and descendant read errors. Preserve bytes and metadata.
- DA02. A missing row on final recheck leaves managed files untouched. An unavailable filesystem preserves the existing row. Delete a free state in the positive control.
- DA03. An owner read error on the root or a descendant stops deletion even under force. Exercise both paths without the error as controls.

## Store (47 of 52, 3 more needed)

`prepare_protection.go` has 13 lines with missed blocks. A03 requires an unreadable owner to prevent deletion.

- SA01. On SQLite without the clone table, distinguish an error inspecting the remaining namespace from a genuinely empty database.
- SA02. Reject an unreadable ownership result and inconsistent psql image identity. Use the existing query interface with real SQLite rows for negative cases. Check identical plain image names and equal and unequal digests across repository aliases. Keep a positive control with an actual owner.

## Review

Target at least six additional deletion statements and four store statements. Synthetic failure rows cannot prove successful ownership. Preserve existing tests, interfaces, thresholds and defensive branches. Do not simulate SQLite row closure. Remeasure both platforms. Re-review found no conflicts with A03/A05/A06.

## Results on 2026-12-23

DA01–DA03 and SA01–SA02 were approved and implemented. DA01 and DA02 share
a table of removal cases. SA02 reads an actual unfinished psql output in
`prepare` and changes only the SQLite query projection for the fault cases.
No production code or existing test changed in this coverage iteration.

All 31 engine packages passed on each platform with the same source digest.
Combined statement coverage across packages used `-coverpkg=./...` and
`-covermode=count`. The table shows covered statements over total statements.

| Scope | Windows | Linux |
| --- | --- | --- |
| Engine | 18,096 / 18,898 (95.76%) | 18,256 / 19,049 (95.84%) |
| Deletion | 261 / 269 (97.03%) | 261 / 269 (97.03%) |
| Store | 51 / 52 (98.08%) | 51 / 52 (98.08%) |

Every measured package exceeded 95%. The lowest was `runtime` on Windows
(95.16%) and `snapshot` on Linux (95.09%).
