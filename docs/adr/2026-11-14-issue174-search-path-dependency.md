# Preserve CN05.1 as a dependency on #173

- Conversation timestamp: 2026-11-14, Asia/Novosibirsk; exact reply timestamp
  unavailable. The user's reply is recorded in this conversation.
- GitHub participant: @evilguest (41718235).
- Agent name/version: Codex / GPT-6.
- Status: Accepted by the user's explicit selection.

## Question discussed

How should #174 handle the conflict between the inherited CN05.1 search-path
success requirement and main's existing empty-search-item rejection tests?

## Alternatives considered

1. Preserve both requirements and retain CN05.1 as dependent on #173 while
   continuing independent #174 work.
2. Change CN05.1 to match main's current rejection contract.
3. Include #173's approved search-path implementation and old-test changes in
   the current delivery.

## Chosen solution

The user chose option 1: "Сохранить оба требования; CN05.1 остаётся зависимым
от #173, продолжать независимую часть #174". Keep the CN05.1 test, its assertions
and main's existing rejection tests unchanged. Do not add `t.Skip`, change the
contract or silently implement #173 here. Full suites still execute CN05.1 and
report its failure; observations about independent cases must be clearly scoped.
No failed profile qualifies aggregate coverage or issue completion.

## Brief rationale and consistency

The separate delivery map remains intact. Preserving the known dependency does
not weaken either requirement, authorize another feature's implementation or
waive #174's target/approval rules. This resolves the pending conflict in the
[quality plan](../architecture/issue174-quality-program-2026-11-14.md), without
superseding the accepted search-path design or #89-only coverage exception.
