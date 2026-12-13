# Record complete native image inputs before qualification

- Conversation date: 2026-12-13, Asia/Novosibirsk; exact message timestamp unavailable.
- GitHub user: @evilguest, numeric ID 41718235.
- Agent: Codex / GPT-6.
- Status: implementation decision within the approved R01 programme and completion boundary; no new product boundary or test change.

## Question and alternatives

How should CI preserve the required exact image-identity check when Docker adds
the platform manifest reference on its first immutable-digest pull? In the first
#174 CI attempt, all five actual Liquibase workflows passed, but the after-check
found an additional RepoDigest with an unchanged image ID. Ignoring digest changes
would weaken the agreed check; using a mutable tag for execution would contradict
the existing immutable runner contract.

## Decision

Resolve the unique Linux amd64 platform manifest from the selected Liquibase
index and pull both the tag and that immutable reference before the initial
identity snapshot. Require their local image IDs to match. Retain the index and
both before/after snapshots; keep exact ID/digest/platform comparison unchanged.
The first failed CI attempt remains diagnostic and receives no qualification credit.

## Rationale and limits

Input preparation must finish before measuring stability. This preserves actual
native execution and the original identity requirement without treating tag/index
and platform manifests as interchangeable. It changes no engine or test source,
image-selection policy, JDBC hash, default coverage profile or coverage threshold.
Earlier runner-image and R01 decisions remain in force.

The same integration retains the existing Go-tool engine profile/floor check
after the exact per-OS statement gates. Its rounded result cannot override an
earlier exact failure. Existing release-workflow assertions remain unchanged.
