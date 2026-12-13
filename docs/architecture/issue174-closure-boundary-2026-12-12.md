# #174: approved completion boundary after #173

Status: accepted by @evilguest on 2026-12-13, Asia/Novosibirsk; proposed on
2026-12-12. This transfers the three unfinished requirements below, without
declaring them passed. Independent qualification continues; this is neither
test removal nor a coverage waiver. See the
[decision record](../adr/2026-12-13-issue174-closure-boundary.md).

## Implemented delivery

#173 closed through PR #176. Its search rules, exact resource capture and CN05.1
fixes are integrated. Approved RA01–RA05 passed 619 focused events without
failures/skips. The SQLite panic boundary, connection ownership, approved owned
artifact operations and implemented consumer matrices remain. Complete acceptance
requires fresh integrated evidence; historical percentages are not added.

## Remaining RF prerequisites

The [RF audit](issue174-rf-prerequisite-audit-2026-11-30.md) remains applicable:
liquibase-main-schema.sql is unchanged from original #174, with no new recovery
dispatcher or retained-selection history reader. loadLiquibaseCacheTarget still
has one caller: active-session cleanup authority. It must reject TransferredAt
and ReleasedAt. Lawful discharge requires a retired predecessor lifecycle;
positive historical reading cannot grant active cleanup authority.

RF02 requires a legitimately closed session-execution child with actual ordered
termination/absence evidence, replay_fresh decision, next attempt and target
clone. A planned-child control or a different planning-attempt history cannot
establish that authority. Clause 4 of the approved
[fixture contract](issue174-consumer-fixture-proposal-2026-11-24.md) forbids forcing
a positive control when prerequisites are unresolved.

## Approved mandatory ownership

| Scenario | Owner and future qualification prerequisite | Retained #174 requirements |
| --- | --- | --- |
| RF01 transferred immutable-selection historical read | #171: lawful completed transfer and a reader preserving the complete selection/successor/original-authority tuple | Active positive control and every wrong/transferred/released-owner cleanup refusal; retained fields and schema guards |
| RF01 released immutable-selection historical read | #171: lawful terminal cleanup and historical selection reading without repeated cleanup authority | Logical retirement, original outcome and nonreplayed physical cleanup checks |
| RF02 legitimately closed never-started child | #170, dependent on #171 lifecycle: genuine stop/absence facts, recovery decision and exact successor-attempt links | Planned-child positive control, contradictory/started refusals, original authority and repeated-reading checks |

All three remain mandatory and unpassed. Record explicit obligations in
#170/#171 issue bodies with RF01/RF02 and original-contract links. Do not remove
fields, branches, constraints or tests, add skips, manufacture runtime facts or
close these requirements through a percentage.

## Approved #174 closure conditions

1. Separate successful complete engine/CLI commands on Windows/Linux, exact
   stable inputs, per-line reports, at least 95% and preserved skip inventories.
   Explicit module/affected-package totals; no mixed-OS, failed/partial/native
   profile union to fill default gaps.
2. All five required actual Liquibase workflows and the PostgreSQL control pass
   without skips, preserving real data, authority, cleanup and stable image/JDBC
   identities. Native NW05/NW06 remain #174 obligations.
3. Current SQLite and owned-IO race controls pass; interrupted historical
   commands receive no acceptance credit.
4. R01 validates successful same-revision default manifests separately per OS,
   including all four Windows contributors. Native remains a separate required
   check; shared CI thresholds are unchanged.
5. Final review with no known P0–P2 issues, current docs/roadmap, successful CI
   for the reviewed revision and PR merge. Only then close #174.

No item is complete without its own evidence. This changes delivery conditions
only, adding no CLI/API rule, state producer, replay authority, DB schema or other
#172 SQLite infrastructure.

## Alternatives and review

Alternatively, leave #174 open until the needed #170/#171 work exists, then
qualify the three positive histories. Artificially weakening guards, deleting
requirements or treating refusal as positive success is unacceptable. The proposed
boundary preserves mandatory tests with the deliveries that introduce their
lifecycle while accepting the implemented quality programme.

Review checked the exact three histories, current calls/schema, preserved active
refusals, genuine authority, separate native proof and unchanged numerical gates.
No known P0–P2 issue remains in this proposed boundary. #173 closure approval is
not automatically extended to #174. The separate user decision required by
AGENTS.md §§1/2 and the RF fixture contract was received on 2026-12-13:
«Утверждаю границу завершения #174». Approval does not complete the checks above.
