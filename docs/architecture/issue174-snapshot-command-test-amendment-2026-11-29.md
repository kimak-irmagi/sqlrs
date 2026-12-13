# #174: default Btrfs metadata command test amendment

Status: accepted on 2026-11-29: «Утверждаю SB01–SB02».
Implemented and validated in the full Linux snapshot package: 88 pass, one
existing skip, zero failures; no product change. The exact bytes are integrated
in combined v15; complete engine qualification is in progress. See
[the results](issue174-approved-removals-results-2026-11-29.md).
The already approved T/J/P continuation proceeds independently.

The [exact S01 plan](issue174-s01-residual-plan-2026-11-18.md), row S01,
authorizes Linux `execRunner` command fixtures. It does not explicitly name the
separate default `runBtrfsShowFn` adapter in `internal/snapshot/btrfs_linux.go`.
The last complete Linux profile on v9 records snapshot 268/285 (94.0351%): three
more statements are needed for 95%. That adapter's three statements have no hit.
Its source and snapshot tests are unchanged in the v13 manifest. This is a
historical requirement trace, not a new Linux acceptance rate or a projection
made by combining commands. The final full command must measure the result.

## Requirement and bounded test list

The default metadata command must preserve the exact subvolume locator as one
argument, return complete combined output with the real process error, and
honour cancellation. The caller cannot interpret a failed command as evidence
of a subvolume or a successful snapshot.

| ID | New test and required observations |
| --- | --- |
| SB01 | Invoke the unchanged default adapter through an owned command fixture. A real child process records the exact `subvolume`, `show`, saved-path argument vector, emits known diagnostic bytes and exits 7. Require the complete bytes, a real ExitError with exit 7 and the exact recorded arguments, including spaces/metacharacters in the path. No subvolume or filesystem capability is declared successful. |
| SB02 | Cancel before calling the same default adapter. Require cancellation failure, empty output and an absent child-start marker. No subprocess, allocation, mount or cleanup of user paths is permitted. |

These are Linux unit tests of the command boundary. A temporary executable named
`btrfs` dispatches only an explicitly selected helper in the actual Go test
binary; it cannot run other tests recursively. The helper is gated by a private
test-only environment flag and exits immediately after recording its arguments.
The test is sequential and restores PATH/environment via testing cleanup. It
does not replace `runBtrfsShowFn`, add a product seam, modify existing tests or
weaken any assertion. Windows receives no Btrfs test or product change.

No installation, sudo, block device, loopback image, filesystem mount, actual
snapshot or native capability claim is part of this amendment. Native Btrfs and
overlay qualification retain their own prerequisites and results. In particular,
a successful helper launch is not native Btrfs evidence.

Alternatives: retain the honestly reported gap; require a separate real Btrfs
filesystem campaign (which does not make portable default CI cover this adapter);
or add another injectable product dependency merely to reach three statements.
Recommend the bounded existing command boundary tests, with no product change.

Review checked exact prior authorization, failure-only command semantics,
argument quoting, helper recursion prevention, pre-cancelled child observation,
environment restoration and separation from native filesystem acceptance. No
known P0–P2 issue remains. Root AGENTS.md §§2/6 and S01's explicit list require
approval of SB01–SB02 before implementation; that approval is now recorded in
[the decision record](../adr/2026-11-29-issue174-snapshot-command-tests.md).
Existing parser tests restore their temporary adapter replacements and do not
contradict these default-command requirements. Approval of T/J/P is unaffected.
