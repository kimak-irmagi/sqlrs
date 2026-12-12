# Issue #173: actual historical cache producer for SP14

- Conversation/implementation date: 2026-12-08, Asia/Novosibirsk; the exact
  message timestamp is unavailable. SP13/SP14 are already approved in the
  search-path test amendment; the December 8 programme retains normal writers.
  This records an implementation choice within that approved list, not a new
  user approval or product architecture extension.
- GitHub participant: @evilguest, numeric id 41718235.
- Agent: Codex / GPT-6.
- Question: how to seed a meaningful pre-search cache while retaining real
  state seals, snapshot bytes, native SQL controls and schema guards?
- Alternatives: use the actual pinned historical producer; manually construct
  cache/seal authority; omit the older-cache observation. The latter two do
  not satisfy the approved normal-writer and preserved-test requirements.
- Decision: archive source commit `45e281ee987b5e591583b66cb64ec52b3d81dfc0`,
  add only an export test, and run its actual native cold/warm workflow. Keep
  PostgreSQL/Liquibase/JDBC pins unchanged. Dispose instances through its public
  deletion workflow, verify physical absence, retain sealed cache states and
  close the historical service and reopen the same physical store in place.
  The parent owns that directory across child exit. The current engine must
  execute fresh SQL without
  changing old state/execution history or querying old cache keys.
- Rationale: this supplies an available real older producer without disabling
  guards or synthesizing a seal/absence result. It adds no current producer,
  dispatcher, schema, client selector or migration mechanism. The native
  OpenSecrets factory creates the original private directory on both platforms;
  the consumer reopens it without copying secrets or changing Windows ACLs.
  Source/archive/test/toolchain hashes and
  separate parent/child test counts remain part of the evidence.

The fixture and consumer are initially drafts; runtime feasibility and native
qualification must be observed before this decision receives completion credit.
Existing recovery, source-manifest gateway, delivery and coverage obligations
remain unchanged. No prior ADR is superseded.

Fixture correction after the first native observation: the historical producer
passed, but the consumer correctly refused the copied store before SQL.
`instanceaccess.BaseOperation` requires `op.Target == target`; copying the whole
managed root violates that persisted absolute-path requirement. The fixture now
uses the same pinned native setup in a parent-owned persistent root, replacing
only the helper's child-owned temporary directory. Historical production source
is unchanged. Cold/warm SQL, deletion, physical absence, retained seals/markers,
fresh current SQL and unchanged historical identities remain required. This
corrects fixture lifetime/path setup within the approved scenario; it grants no
store-relocation capability and does not relax the guard or an assertion.
The failed v1 evidence is retained; v4 source manifest supersedes only the
prepared added-test template, with fresh native qualification pending.

Observed qualification: Windows v2 and Linux UID1000 v1 both passed the native
consumer and separately checked pinned historical producer with no skips or
failures. Source inventories and image pins stayed unchanged. Results and
artifact stems are recorded in the paired December 8 completion results. This
qualifies SP14 cache separation only; it does not close recovery, public-native,
performance or full-module coverage gates.
