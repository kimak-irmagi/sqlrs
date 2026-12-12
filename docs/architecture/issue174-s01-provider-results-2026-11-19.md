# #174: S01 provider checkpoint

The approved [programme](issue174-coverage-program-2026-11-18.md) and
[S01 list](issue174-s01-residual-plan-2026-11-18.md) continue. The
[report](issue174-s01-provider-evidence-2026-11-19.json) and
[archive](issue174-s01-provider-evidence-2026-11-19.zip) retain exact bytes of
1164 Go/module and 45 supporting inputs, raw commands/events/profiles, failed
development attempts and the current per-block/per-line residual inventory.
Archive SHA-256:
`7477D37E74D5405EA7520EF507EA3A7660DA6D3CB5F0034CEF8A699833553A96`.

| Complete ordinary engine command | Pass / fail / skip events | Module | prepare | queue |
| --- | ---: | ---: | ---: | ---: |
| Windows | 6283 / 0 / 57 | 15470/17132 = 90.2989% | 5315/5847 = 90.9013% | 3285/4136 = 79.4246% |
| Linux | 6315 / 0 / 53 | 15624/17283 = 90.4010% | 5304/5833 = 90.9309% | 3286/4136 = 79.4487% |

Both commands use `./... -count=1 -timeout=20m -coverpkg=./... -covermode=count`.
Identical blocks are normalized within each command, requiring equal statement
weights. OSes, commands, source sets and ordinary/native profiles are never
combined. All 1209 captured input hashes were rechecked after the runs.

Provider-owned FileOps now defaults to stateless native operations and follows
nested bundle/driver/configuration cleanup handles. Tests use reached I/O
failures with real filesystem effects. Red-before-fix cases found two owned
configuration cleanup defects: a partially written credentials file and an
interrupted temporary-directory retirement. Both are fixed. The three approved
closed-DTO JSON encoding branches are removed; independent canonical vectors
preserve their bytes and hashes. Existing test assertions remain unchanged.

Inputbundle, driverbundle, effectiveconfig, fileops, planningcodec, dbms,
preparecost and runtime now exceed 95% in these ordinary commands. The loopback
PostgreSQL actor uses real pgconn/SCRAM, but does not replace native proof.
After the provider changes, unchanged native PostgreSQL acceptance passes on
Windows (1/0/0), and all five required native Liquibase scenarios pass on Linux
(5/0/0). Their logs, build inputs, toolchain/image provenance and separate
instrumented binary hash are retained. JDBC 42.7.13 SHA-256 is
`6e0e4cc2d8cae902084f8a2b18728b073a6fd9d1f87c9d8bff8f298c18185b93`.

S01 is not complete: Q01 remains open; runtime authentication/stop boundaries
and persistent cleanup refusal still need their approved requirement audit.
The named startup and Linux subprocess controls pass, while cmd remains
374/394 = 94.9239% and Linux snapshot 268/285 = 94.0351%. Passing a named test
does not prove the entire family or package complete.

The largest residual files by zero-hit block-intersected lines are disposal
journal (293 lines / 143 statements), finalization (189/72), manager (179/69
Windows; 182/70 Linux), execution (160/70 Windows; 151/62 Linux), planning read
(160/46) and invocation journal (146/60). This line count prioritizes work; it
is not a line-coverage percentage. Core T/P/J/O work remains approved. Queue
needs 645 Windows / 644 Linux more covered statements for 95%, prepare 240/238,
and the engine module 806/795 at these denominators.

CLI inputs are unchanged; retained CN05.1 failures remain dependent on #173.
No fresh CLI success or remote CI result is claimed. Roadmap completion, final
qualification and the whole-branch PR description remain pending.
