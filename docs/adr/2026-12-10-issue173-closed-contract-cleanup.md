# Issue #173: closed-contract cleanup and test-only constructors

Conversation date: 2026-12-10, Asia/Novosibirsk, as supplied by the client;
exact message time unavailable. GitHub participant: @evilguest (41718235).
Agent: Codex / GPT-6. The user accepted the
[UC01–UC19 proposal](../architecture/issue173-closed-contract-cleanup-2026-12-09.md)
and requested plain Russian wording in the Russian documents.

## UC01–UC18: exact closed-contract cleanup

- Question: how to address branches with closed-type, library-contract,
  control-flow or zero-caller proofs without manufacturing failure scenarios?
- Alternatives: keep the branches; invent serializer/entropy failures; remove
  only the individually proved branches and unused wrappers.
- Decision: apply exactly UC01–UC18 from the reviewed nine-file patch. Preserve
  meaningful filesystem, SQL, runtime and source-containment failures, encoded
  bytes, digest domains, schema, public interfaces and replay policy.
- Rationale: these paths have no observable requirement under the pinned
  contracts. Removal avoids artificial tests and does not waive coverage gates.

## UC19: retain standalone constructors as test fixtures

- Question: where should constructors used exclusively by tests reside?
- Alternatives: keep them in production; replace or remove their tests; move
  the two constructors unchanged into a shared test fixture file.
- Decision: move their signatures and bodies unchanged into a `_test.go` file.
  Preserve every caller and assertion. Production continues selecting metadata
  under the service mutex and validating directories outside it.
- Rationale: test setup stays available without introducing unused production
  entry points or weakening ownership checks.

These decisions supplement the December 8 programme and R/O/P amendment. Only
their exhaustive-removal limit is superseded; prior decisions remain valid.
Focused feedback and separate complete coverage/native qualification are still
required. The prepared patch's parse/applicability checks are not runtime proof.
