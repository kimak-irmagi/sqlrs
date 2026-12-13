# #174: default Btrfs command boundary tests

Status: accepted.

- Conversation date: 2026-11-29; exact approval time unavailable. Recorded at
  2026-11-29 09:30:18 UTC after the reply «Утверждаю SB01–SB02».
- GitHub participant: @evilguest, user ID 41718235.
- Agent: Codex, GPT-6.
- Question: how to qualify the separate default Btrfs metadata command while
  retaining the exact scope of the previously approved S01 execRunner tests?
- Alternatives: retain the gap; require a native Btrfs filesystem campaign;
  introduce another product dependency; exercise the existing command boundary
  using a temporary executable and the selected Go test helper.
- Decision: approve SB01–SB02 in the
  [test amendment](../architecture/issue174-snapshot-command-test-amendment-2026-11-29.md).
  The real helper exits 7, preserving exact argv and combined diagnostics. A
  pre-cancelled call must not start the helper. No product seam, old-test change,
  mount, native snapshot success or filesystem capability assertion is added.
- Rationale: these are observable existing command requirements; owned child
  failure and cancellation qualify them without claiming native Btrfs proof.

This extends S01's explicit list; it does not supersede the existing FileOps or
ManagedAccess decisions. Review of those decisions found no contradiction.
