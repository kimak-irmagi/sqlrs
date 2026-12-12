# Liquibase search-path reference characterization

- Conversation timestamp: 2026-10-27, Asia/Novosibirsk; no precise approval time
  is exposed by the message.
- GitHub user id: @evilguest.
- Agent name/version: Codex / GPT-5.
- Status: characterization and compatibility direction approved; detailed public
  contract and implementation design remain proposed.

## Question

CN05.1 expected successful blob binding with an empty search-path item, while
the current normalizer and existing tests reject it. Should this be resolved by
preserving the restriction or following native Liquibase behavior?

## Alternatives

1. Correct only CN05.1 to retain sqlrs's empty-item restriction.
2. Ignore all empty items as cosmetic separators.
3. Characterize pinned native Liquibase CLI behavior, then design matching
   logical-path normalization without exposing incidental host/container paths.

## Decision and rationale

The user chose to discuss a public behavior change and agreed to alternative 3.
This authorizes reference experiments and preparation of a detailed proposal,
not modifying product code or contradicting existing tests without approval.
The 5.0.3/5.0.4 probes found meaningful distinctions between omitted, exactly
empty, spaces, internal blank elements, trailing commas and explicit zero roots.
They also demonstrated a Java API / CLI empty-value distinction and the effect
of a nonempty defaults-file search path. Ignoring all blanks would change lookup;
treating every empty string as `.` would change default accessor/precedence rules.

See the [proposed public contract](../user-guides/sqlrs-liquibase-search-path-design.md)
and [reference observations](../architecture/liquibase-search-path-reference-evidence-2026-10-27.json).
No source/test change or release acceptance is implied by these observations.

## Prior-decision consistency

The logical-coordinate rule in the 2026-07-20 portable-source ADR remains intact.
The 2026-10-06 container common-resource-root ADR currently appends `/sqlrs/mnt`.
The component amendment must ensure that private addressing does not broaden
effective user lookup, particularly for zero roots. That design is not yet
approved; the existing ADR is not silently obsoleted by this characterization.
Read-only mounts, trusted image/driver rules and no host execution remain intact.

## Decision 2: approve the public lookup contract

- Conversation timestamp: 2026-10-27, Asia/Novosibirsk; precise message time unavailable.
- GitHub user id: @evilguest.
- Agent name/version: Codex / GPT-5.
- Status: approved by the user's explicit public-contract approval.
- Question: adopt the measured CLI distinctions, or retain blanket rejection / collapse blanks?
- Alternatives: reject empty items; discard all blanks; preserve native CLI precedence and splitting.
- Decision: preserve native CLI precedence and splitting as specified in the
  [approved contract](../user-guides/sqlrs-liquibase-search-path-design.md).
  Exactly empty CLI input does not override defaults; retained empty elements
  bind logical cwd; comma-only lists explicitly select no roots.
- Rationale: capture and container lookup must agree with the user's actual
  Liquibase invocation rather than an incidental sqlrs restriction.

This supersedes only the unconditional lookup-broadening part of the
2026-10-06 common-root decision. Physical mount layout, read-only access and
private host parents remain valid. Component/API refinements and tests still
require their separate approvals; this is not implementation acceptance.

## Proposal 3: component and API refinement

Superseded as a proposal by revision 4 below; it was not approved.

- Conversation timestamp: 2026-10-27, Asia/Novosibirsk; approval pending.
- GitHub user id involved in the discussion: @evilguest.
- Agent name/version: Codex / GPT-5.
- Question: where to represent lookup presence, precedence and projection?
- Alternatives: infer presence from a root slice; publish a new shared parser
  module / extend generic Runtime Go; retain existing deployment boundaries
  with an explicit semantic mode and common conformance vectors.
- Proposed decision: use the third alternative, documented in the
  [component amendment](../architecture/liquibase-search-path-component-amendment.md).
  Existing argument arrays express every mode; refine API descriptions rather
  than add fields. Do not broaden lookup through private mount roots, and
  separate the changed semantics in the execution fingerprint domain.
- Rationale: avoid loss of explicit zero roots, a new library release dependency,
  and coupling the engine to CLI-internal packages. Authoritative server
  validation remains necessary even when the CLI normalizes inputs.

This proposal is not an accepted component decision or permission to change
old tests. A separate asynchronous approval question has been submitted.

## Proposal 4: revised flow, resource binding and saved format

Historical proposal status below; accepted subsequently by decision 6.

- Conversation timestamp: 2026-10-27, Asia/Novosibirsk; exact message time unavailable.
- GitHub user id: @evilguest.
- Agent name/version: Codex / GPT-5.
- Status: revised in response to the user's request to fix findings and repeat
  review; component/API/storage-format approval **not granted**.
- Question: how to correct lost resource names, source precedence, fingerprint
  inputs and recovery-version ambiguity without concealing support changes?
- Alternatives: keep independent physical-root rewrites; preserve relative
  resource operands and materialize one coherent logical tree. Change replay
  policy revision for lookup changes; instead retain replay policy and version
  the admission JSON/search identity independently.
- Proposed decision: coherent logical tree, explicit resource bindings,
  relative operands on the existing wire, a typed native file-bearing
  properties adapter, independent admission marker and search identity.
  Effective search identity excludes diagnostic origin, while original file
  bytes can still affect the complete bundle/config fingerprint.
- Rationale: preserve lookup meaning and distinguish absence from zero roots
  without coupling lookup changes to replay authorization. Recognize that
  existing JSON format and API semantics do change even without SQL columns
  or new public fields.

The [revised amendment](../architecture/liquibase-search-path-component-amendment.md)
and [additional reference evidence](../architecture/liquibase-search-path-review-evidence-2026-10-27.json)
record the repeat review. The properties probe disproved a first-draft
assumption: defaults values are trimmed as a whole before list parsing, unlike
raw CLI argument values. The source adapters must remain distinct.

Previously unresolved alternative: preserve direct absolute-file acceptance outside
selected roots through a separately designed constrained binding, or narrow
that acceptance explicitly. No public-scope decision is inferred, and neither
old positive tests nor product behavior may be changed on this proposal alone.
The public-scope alternative was resolved by decision 5 below; the revised
component/API/storage-format proposal itself remains unapproved.

## Decision 5: absolute changelog must belong to an eligible search root

- Conversation timestamp: 2026-10-27, Asia/Novosibirsk; exact message time unavailable.
- GitHub user id: @evilguest.
- Agent name/version: Codex / GPT-5.
- Status: explicitly approved in the asynchronous answer selecting this restriction.
- Question: retain outside-root absolute-file acceptance through a separately
  designed constrained address binding, or require containment in eligible roots?
- Alternatives: preserve acceptance and design the extra binding; restrict
  absolute changelog coordinates to eligible logical search roots.
- Decision: require containment. In inherited local lookup the root is the
  bound invocation base; an explicit zero-root list admits no local file.
  Outside-root coordinates fail lookup, without adding a private root or parent.
- Rationale: follow the user's chosen explicit lookup boundary instead of
  retaining accidental broad common-root access. This knowingly narrows old
  acceptance and must be reflected in the separately approved test amendment.

The [public contract](../user-guides/sqlrs-liquibase-search-path-design.md#absolute-changelog-coordinates)
and EN/RU component proposals reflect the decision. No component, API-storage
format or old-test amendment approval is inferred from this scope answer.

## Decision 6: approve revised component/API/admission-JSON design

- Conversation timestamp: 2026-10-27, Asia/Novosibirsk; exact message time unavailable.
- GitHub user id: @evilguest.
- Agent name/version: Codex / GPT-5.
- Status: explicitly approved by the user's answer to the revised-design question.
- Question: approve the corrected resource-name flow, logical tree, typed
  properties source adapter, search identity and independent saved version?
- Alternatives: return to the first proposal; revise again; accept the corrected
  component/API/admission-JSON design with the already approved root restriction.
- Decision: accept the revised design linked above. This includes behavioral
  API changes and persisted admission JSON, without new request fields or SQL
  tables, and without changing replay authority.
- Rationale: preserve resource names and lookup boundaries while making source
  precedence, cache separation and restart interpretation explicit.

The next gate is the separately proposed [test amendment](../architecture/liquibase-search-path-tests.md).
Approval does not authorize rewriting old tests by inference or declare product
implementation, coverage, remote compatibility or #89 acceptance complete.

## Proposal 7: empty prefixed properties fall through to the nonempty alias

Historical proposal status below; the correction was accepted in decision 8.

- Conversation timestamp: 2026-10-27, Asia/Novosibirsk; exact message time unavailable.
- GitHub user id: @evilguest.
- Agent name/version: Codex / GPT-5.
- Status: proposed after reference validation during the requested test-plan
  correction; separate asynchronous design answer pending.
- Question: retain the approved blanket prefixed-key precedence, or correct
  its empty-value edge case to the measured native behavior?
- Alternatives: keep the clause and intentionally diverge; select the first
  nonempty source-normalized prefixed/unprefixed value, else inherit.
- Proposed decision: follow native behavior with the second rule; same-key
  last assignment occurs before alias selection. No other approved policy changes.
- Rationale: both 5.0.3 and 5.0.4 selected db for an empty prefixed value plus
  unprefixed db in either file order. The previous statement was too broad.

The [18-command reference evidence](../architecture/liquibase-search-path-testplan-review-evidence-2026-10-27.json)
also pins ERROR/WARN duplicate results and distinguishes native mixed-alias
selection from the already approved stricter sqlrs duplicate refusal. No test
expectation or approved component rule is silently replaced on this proposal.

## Decision 8: use the native empty-alias behavior

- Conversation timestamp: 2026-10-27, Asia/Novosibirsk; exact message time unavailable.
- GitHub user id: @evilguest.
- Agent name/version: Codex / GPT-5.
- Status: accepted after discussing the measured difference; the user also
  asked whether Liquibase's own implementation could be reused directly.
- Question: which rule governs empty prefixed properties, and does following
  it require assuming that native Liquibase code cannot be used?
- Alternatives: retain blanket prefixed-key precedence; follow measured native
  fallback. For implementation, retain the approved Go-side input boundary or
  introduce a client JVM/bridge/server dependency to call Java before capture.
- Decision: adopt native behavior: same-key last assignment, source normalization,
  then first nonempty prefixed/unprefixed property; if neither, inherit.
- Rationale: both pinned versions agree. Their public Java provider is callable
  in a JVM, but cannot be imported as a normal Go package; the CLI needs early
  input binding and CLI-only diff/alias views without a Java deployment change.

This is not a blanket ban on native API reuse, a licensing conclusion, or
approval to vendor/port source. Execution and reference tests already use real
Liquibase. The existing Go-side component boundary remains the approved design;
new JVM/remote-only discovery architecture is not inferred. The revised test
list and bounded existing-test modifications still need their own approval.
