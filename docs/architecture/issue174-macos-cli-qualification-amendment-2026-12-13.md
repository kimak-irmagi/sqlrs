# #174: complete the macOS CLI qualification

Status: accepted 2026-12-13, Asia/Novosibirsk: «Утверждаю AM01–AM03».
Darwin tests are implemented; subsequent AM04–AM06 qualified the full macOS CLI command.

## Actual AM01–AM03 result

Full macOS CLI command in [CI 49106794441](https://github.com/kimak-irmagi/sqlrs/actions/runs/49106794441)
passed 3,408 test events, including all 15 new AM events; the 42 existing skips
remain. App coverage is **4606/4849 (94.9887%)**, CLI module 12349/12913
(95.6323%). The gain is seven statements, below the estimate of twelve. The
app gate still fails: the exact minimum requires one additional statement.
No rounding or other-OS/native profile credit is applied. Merge revision
`a861e6fe8724deff0e80d36c6058e0a2006cc142` has parents main `1cee541` and head
`d5f1418`; successful-command manifest and profile hash are recorded in the
[proposed next amendment](issue174-macos-init-failure-amendment-2026-12-13.md).
AM04–AM06 were subsequently approved and [qualified](issue174-macos-init-failure-amendment-2026-12-13.md), bringing app above 95%. This historical result does
not complete #174 or replace the remaining engine/native/race gates.

## Measured remainder and scope

[CI 49096488280](https://github.com/kimak-irmagi/sqlrs/actions/runs/49096488280)
tested head `1e11ddc083f3ef26d02741b2a3b09c01b2b88c8d` through merge revision
`076ff731a2a0c0e05e196e8297087d5156631062`. All Go test commands and required
actual workflows passed. Windows and Linux campaign gates passed; only the
macOS CLI affected-package gate failed: `internal/app` 4599/4849 (94.8443%).
At least eight additional statements are needed. macOS module totals remain
engine 17751/18513 and CLI 12342/12913; neither substitutes for the app gate.
Raw profiles and manifests are retained under `coverage/issue174-ci-49096488280`.

M01 explicitly measured Windows/Linux. This is the first separately enforced
macOS remainder, beyond C01's named dependency refresh. Keep the 100% target,
95% minimum, exact OS/revision provenance and existing skip inventory. Do not
remove a macOS gate or borrow another OS/native profile.

The largest file is `init.go`: 73 uncovered statements; next is `ref_prepare.go`:
21. Some init branches are Windows-only or require Btrfs; their lack of macOS
execution does not authorize removal or simulated native success. Cover reachable
requirements in those two files, in that order. The finite list below has an
estimated twelve distinct currently uncovered statements, plus positive controls;
this estimate is not acceptance credit. It addresses the complete measured
macOS deficit in one amendment, without approval of each internal batch.

## Test list

| ID | Requirement and independent observations |
| --- | --- |
| AM01 | Public `runInit` on actual Darwin refuses `overlay`, explicit `btrfs`, and image/device stores with omitted or `auto` snapshot backend. Verify usage exit 64, unchanged caller workspace/config/sentinel, and no engine resolution or provisioning. Retain a successful supported `copy` initialization control using the existing host resolver boundary and an isolated home. Do not alter the old platform-specific Btrfs success tests. |
| AM02 | macOS state-store path policy: an explicit `SQLRS_STATE_STORE` wins; otherwise the isolated home supplies `Library/Application Support/sqlrs/state/store`, regardless of XDG state input. Path resolution creates no directories. With HOME absent and no explicit store, the public copy-init path refuses before engine resolution/config writes, preserving complete before/after workspace contents and the home-resolution diagnostic. No user home is touched. |
| AM03 | Both psql and Liquibase blob bindings refuse when their temporary stage parent is a real regular file (`TMPDIR` points to it). Use real valid selected inputs and a successful staged-binding control for each kind before fault cases. Require an empty returned binding, preserved primary stage-creation error, exactly one discharge of the caller-provided cleanup, unchanged source/sentinel bytes and no partial stage. Use the existing filesystem/ref-context boundaries; do not inject a new file-operations dependency. Canonicalize temporary roots for Darwin's `/var` alias without changing ownership expectations. |

AM01/AM02 derive from [workspace initialization](../user-guides/sqlrs-init.md),
the existing CI01/CI04/CF02 contracts and platform path policy. AM03 derives from
CR02/CR05 and [ref behavior](../user-guides/sqlrs-ref.md). These are consumer and
filesystem controls, with no Btrfs, WSL or successful Docker claim.

Add new Darwin test counterparts; preserve all existing tests and assertions.
No product seam, CLI/API/schema change, dead-code removal or fixture weakening is
proposed. Existing approved work and RF ownership remain unchanged.

## Review and verification

Review checked public-route reachability, actual supported/refused backend
combinations, positive controls, temp-parent failure before publication, source
and cleanup ownership, isolated environment restoration and platform aliases.
No known P0–P2 issue remains. Existing tests require Btrfs success only on their
supported platforms; retaining them alongside explicit Darwin refusal is consistent.
No existing test change is requested.

After approval, implement AM01–AM03 and execute the complete macOS CLI command
in CI with raw output, profile and successful-command manifest. Report exact
app/module weights and per-line residuals independently. Cross-compilation is
diagnostic only. Windows/Linux CLI regression commands and the remaining engine,
native and race qualifications continue under the accepted programme; do not
run competing local Go campaigns or mutate their recorded inputs. If the measured
macOS gate remains below 95%, report the actual remainder and follow AGENTS.md §6.
