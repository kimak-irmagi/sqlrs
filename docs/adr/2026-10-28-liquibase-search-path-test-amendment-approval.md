# Liquibase search-path test amendment approval

- Conversation timestamp: 2026-10-28 per updated client environment; exact
  approval message time is unavailable.
- GitHub user id: @evilguest.
- Agent name/version: Codex / GPT-5.
- Question: approve the corrected SP01–SP24 test list and bounded OT01–OT11
  existing-test amendments after the native empty-property correction?
- Alternatives: approve; perform another critical review.
- Decision: the user answered "ок" to the combined approval question; accept
  this as approval of the enumerated tests and bounded amendments. OT12 stays
  unchanged; newly discovered contradictions need supplemental approval.
- Rationale: the critical review and native precedence discussion are complete;
  tests must now be prepared before changing production behavior.

See [the approved test amendment](../architecture/liquibase-search-path-tests.md).
This approval is not product acceptance, proof of coverage or #89 completion.

## Supplemental approval: two collector tests

- Conversation timestamp: 2026-10-28 per client environment; exact message time
  is unavailable.
- GitHub user id: @evilguest.
- Agent name/version: Codex / GPT-5.
- Question: amend two additional old tests discovered by the post-approval audit?
- Alternatives: retain their contradictory expectations; change the approved
  resource contract; amend precisely these two fixtures/expectations.
- Decision: the user explicitly approved both changes. In
  `TestNormalizeArgsRewritesAllPathFlags`, expect the relative changelog resource
  rather than its host absolute path. In
  `TestCollectResolvesRelativeFalseAgainstSearchPath`, explicitly include cwd in
  the search roots while preserving the shared-root include assertion.
- Rationale: neither amendment changes the approved product contract. The main
  file must be eligible under declared roots and its resource name must survive
  normalization. This is OT13, not permission to change other old tests.

## Supplemental approval: five current-format reopen controls

- Conversation timestamp: 2026-10-28 per client environment; exact approval
  message time is unavailable.
- GitHub user id: @evilguest.
- Agent name/version: Codex / GPT-5.
- Question: amend the five positive current-unfinished-job reopen controls,
  which admitted no request_json and contradict the approved startup preflight?
- Alternatives: keep the contradictory old fixtures; change the approved
  refusal contract; add a current search snapshot only in the five controls.
- Decision: the user explicitly approved updating only
  `TestLiquibaseFinalizationSupportedUpgrade/current_unfinished_job/`
  `{queued,running,recovery_required,accepted_cancel,selected_failure}`.
  Save a revision-1 search snapshot before recording cancellation or failure;
  retain the two physical reopens and exact schema/data/outcome assertions.
- Rationale: the positive cases must represent current admitted work, while
  unsupported older unfinished jobs remain refusal cases. OT14 does not permit
  global fixture changes, weakening SQL guards or editing other old tests.
