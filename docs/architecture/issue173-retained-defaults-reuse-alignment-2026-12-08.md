# #173: retained-defaults reuse alignment

Status: RD01–RD02 approved by the user on 2026-12-08; exact message timestamp unavailable.

F08 permits auditing #174 settings tests, but explicitly requires a separate
decision for changed expectations. One candidate,
`TestIssue174RetainedDefaultsConsumer`, expects `/sqlrs/mnt/path1` and an
ordinary-properties-only digest. The approved #173 contract requires the
`/sqlrs/view` source map, a saved revision-1 search binding and
`lb-effective-inputs-v2` composed with `lb-search-path-v1`. The old positive
fixture has no request/workdir/main resource/binding; current settings correctly
refuse it. Restoring that old behavior would contradict SP13/SP14.

Approved RD01: adapt only this reused fixture to a real prepared request with a
valid main resource and source map. Prepare valid settings first, then construct
the existing missing/directory/malformed captured-view controls at the same
provider boundary. Continue editing the original host only after capture, and
verify the immutable view independently. This helper fixture grants no queue,
runtime or recovery authority.

Approved RD02: replace only the obsolete ordinary-only expected digest with the
approved versioned compound identity, independently computed from the literal
encoding contract and checked binding. Keep exact ordinary properties, every
implicit/split/equals/explicit-missing/implicit-missing/directory/malformed case,
all no-partial-result assertions and VerifyMaterialized. Add a binding-sensitive
negative control rather than dropping the digest assertion.

Review: two units share the already approved identity contract; this changes no
product interface, saved representation or authority. The amendment strengthens
the reused settings oracle without weakening source-mutation checks. No known
P0–P2 remains in this bounded proposal. Other F01–F15 work continues.
