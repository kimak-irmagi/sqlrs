# Issue #173 closure boundary

Status: approved by @evilguest on December 12, 2026 (Asia/Novosibirsk; exact
message timestamp unavailable): close #173 in these boundaries after review,
CI and merge. Source, tests and public contract are unchanged by this decision.

## Findings

The [current issue](https://github.com/kimak-irmagi/sqlrs/issues/173) explicitly covers public sqlrs CLI/local engine only, with
no private izess dependency. The approved [delivery map](liquibase-delivery-split.md)
also says that no delivery depends on private code or live deployments.
Therefore the external source_manifest gateway was incorrectly listed as an
unmet #173 prerequisite. SP10 is an H-level client/HTTP contract requirement;
its real request/transport/schema checks are qualified by the unchanged full
CLI and engine receipts. They do not claim qualification of a deployed gateway.

All ordinary Windows/Linux modules and packages meet 95%. Normal/reference
native checks and all twelve full public-project variants passed. Exact separate
receipts are in the [acceptance index](issue173-acceptance-checkpoint-2026-12-09.md)
and `coverage/issue173-final-qualification-index-20261211-v1.json`.

The user explicitly resolved the closure disposition of C-level continuation
in SP17/SP20 on December 12. The finite programme had kept those cases open
until this cross-delivery decision. They remain open in #170, not passed in #173.

## Approved disposition

| Requirement | #173 acceptance | Retained obligation |
| --- | --- | --- |
| SP10 | Client/API coordinates, DTOs, negotiation and retry pass in complete receipts. | External deployment qualification is outside this public delivery; do not claim it. |
| SP17 | Saved-binding revision, startup validation and deterministic reconstruction from CAS pass, including source loss/tag movement and refusal controls. | K2/D04 actual interrupted-plan continuation remains mandatory in #170. |
| SP20 | Ordinary shared runner/database chains, cache prefix/hit and cleanup pass in native/public receipts. | K3/D05 between-step continuation and K4/D06 cancellation across restart remain mandatory in #170; #171 owns dependent lifecycle authority. |
| SP24 | Separate full module/package coverage and normal/reference/public native evidence pass. | The existing #89 performance decision applies to #89 only. No new #173 numeric budget or comparative pass is asserted. |

For this delivery, interrupted container work remains paused with
`recovery_required`. `PrepareService.Recover` never routes it through legacy
mutable-input execution. `TestIssue174ManagerRecoveryDoesNotReplay/queued` and
`/running` passed in each final full engine command: real managed SQLite,
unchanged private authority and original request, zero runtime launches, user-database commands or credential operations,
one pause event and idempotent subsequent recovery. Only the public pause/event
and its sequence may change in the catalog. These are safe-pause
component checks, not native continuation success.

Accept the completed search-path portion as the closure condition of #173;
retain all K2–K4/D04–D06 technical requirements in #170 with the SP17/SP20
cross-references. No ready test is removed, changed or skipped, and no new
recovery dispatcher or destructive cleanup authority is added. This explicitly
resolves the cross-delivery closure obligation; it does not mark #170/#171 done.

The alternative is to keep #173 open until #170 supplies real continuation and
then qualify K2–K4/D04–D06. Importing that mechanism into #173 would require a
separate component/schema/test design; it is not already authorized by the
coverage programme.

## Review and next steps

P0–P2 review: keep live deployment out of public acceptance; distinguish saved
binding and safe pause from successful native recovery; retain exact future
case IDs/owners; preserve immutable receipts and all safety checks. No known
P0–P2 remains in the approved disposition. The explicit user decision resolves
only the #173 closure condition; open C-level cases and safety requirements remain.

Implementation: record the decision, update both acceptance/roadmap versions
and exact case ownership, prepare the complete branch for PR review, and run
required CI on its actual published commit. Close #173 only after review/CI
and merge; the current local receipt alone is not a merged PR. The proposed
P1/P2/P3 review split remains a separate proposal, with no extraction claimed.
