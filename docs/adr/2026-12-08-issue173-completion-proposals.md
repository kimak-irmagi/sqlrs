# Issue #173: approved completion decisions

## Native omitted-attribute default

- Conversation timestamp: recommendation recorded at 2026-12-08T00:15:13+07:00
  (2026-12-07T17:15:13Z); this is not a user-approval timestamp.
- GitHub participant: @evilguest, numeric id 41718235.
- Agent: Codex / GPT-6.
- Question: how to resolve unchanged public JHipster SP22 input succeeding in
  pinned native Liquibase while current admission cannot find its CSV resources?
- Alternatives: retain the old implicit containing-directory rule; patch the
  upstream public fixture; or adopt native root lookup for omitted
  relativeToChangelogFile and make the two containing-directory test fixtures
  explicit.
- Approved decision (user consent 2026-12-08, exact message timestamp unavailable): use the native default for all five
  supported file-bearing constructs; build ND01–ND03 and apply only RF01/RF02
  from the [bounded proposal](../architecture/issue173-relative-default-alignment-2026-12-08.md).
- Rationale: independent pinned 5.0.3/5.0.4 observations must define conformance;
  original public bytes and every existing test scenario/assertion remain.

Existing native-search ADRs concern CLI/root semantics and do not establish
this omitted attribute as true. The exact-source-capture ADR retains its owner
and authority rules. The approved correction supersedes only the retained-default assumption in supporting
component documents/comment; source ownership remains unchanged. Consent to ready-test
edits is limited to RF01/RF02.

## Finite coverage programme and narrow dependency reuse

Partially obsolete as a closure condition only: the [December 12 decision](2026-12-12-issue173-closure-boundary.md)
explicitly retains K2–K4/D04–D06 in #170/#171 without blocking closure of the
qualified #173 search-path delivery. All tests, technical invariants and other
programme requirements remain in force.

Partially obsolete: only the normal-producer-only fixture limit, the exclusive
three-provider IO limit and the exhaustive removal list are superseded by the
approved [R/O/P decisions](2026-12-08-issue173-coverage-boundaries.md). All other
requirements and the exclusions of panic infrastructure/dispatcher remain valid.

- Conversation timestamp: recommendation recorded at 2026-12-08T00:15:13+07:00
  (2026-12-07T17:15:13Z); this is not a user-approval timestamp.
- GitHub participant: @evilguest, numeric id 41718235.
- Agent: Codex / GPT-6.
- Question: complete the remaining measured #173 CLI/engine quality scope
  without returning to repeated tiny guard-test approval batches?
- Alternatives: continue isolated guards; import all of #174; rely only on
  native failure matrices; or selectively reuse its already designed
  ManagedAccess/FileOps capabilities and requirement matrices against current
  #173 sources, in one finite programme.
- Approved decision (user consent 2026-12-08, exact message timestamp unavailable): F01–F15 in the
  [completion programme](../architecture/issue173-completion-program-2026-12-07.md),
  ManagedAccess for prepare, FileOps only for inputbundle/driverbundle/
  effectiveconfig including PublishView, and the three individually proved
  closed-DTO json.Marshal error-branch removals. The programme has internal
  checkpoints; another iteration is requested only after the whole programme
  remains below the required threshold or a genuine new architectural/ready-test
  contradiction is found.
- Rationale: the complete same-source baseline is about 80% in the engine;
  disposal/finalization and connected worker tests address its largest gaps.
  Selective reuse preserves the approved delivery map and the #174 worktree;
  old #174 percentages do not qualify the new source set.

The December 6 source-capture proposal explicitly excluded FileOps. The new
approved programme relaxes only that provider-owned dependency restriction, not
the collector's source authority, expected hashes, witnesses or CAS ownership.
Prior #174 approval is not presented as consent to this #173 scope change.
The proposed delivery split remains unapproved. No #170 dispatcher, broad
SQLite panic infrastructure or service/projection artifact-I/O boundary is
imported, and no existing coverage/performance/recovery gate is waived.


The exhaustive removal restriction is superseded only for UC01–UC19 by the
[December 10 cleanup decision](2026-12-10-issue173-closed-contract-cleanup.md).
All other decisions above remain valid.
