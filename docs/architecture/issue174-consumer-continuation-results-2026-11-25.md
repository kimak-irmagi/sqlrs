# #174: consumer continuation checkpoint

Status: focused qualification only. This checkpoint does not replace the full
[lifecycle measurements](issue174-lifecycle-results-2026-11-25.md).

The approved finite programme added six test files to the 748-file source set:

| Group | Required observation | Windows development pass events |
| --- | --- | ---: |
| Disposal observations | Contradictory active cache-selection/nonstart/unknown-discard and failure-owner associations grant no authority; complete independent inventory stays unchanged | 23 |
| Managed host credentials | Exact private credential reaches planning/execution separately from public args and diagnostics; actual missing credential file stops execution without regeneration | 5 |
| Binding transactions | Actual admission, embedded/mounted execution binding and fresh/repeated step binding; each reached read/stream/SQLite READONLY refusal rolls back, preserving foreign rows and sequences | 44 |
| Retained defaults | Implicit and split/equals explicit files read original CAS bytes after client edits; missing explicit, directory and malformed content return no partial settings | 8 |
| Binding ports | Fresh/saved binding stops on unreadable prerequisites, resolution refusal or contradictory image/config observations, without journal changes or usable returned authority | 15 |
| Cancellation UTC | Public writer preserves admitted UTC/nanosecond/zero-offset bytes; invalid lexical/calendar values return zero authority and change no rows | 18 |

The six files were integrated byte-for-byte from successful immutable development
inputs. The integration receipt is
`coverage/issue174-programme-2026-11-25-six-consumers-integration.json`.
Source delta verification confirms six added tests, no changed or removed prior
Go/module file. Failed development drafts remain diagnostic records; they are not
qualification evidence. No existing test assertions, product capability or schema
guard was changed for this checkpoint.

Exact source snapshot:
`coverage/programme-2026-11-25-continuation-v5-build-sources.json`, 754 Go/module
files, SHA-256
`7529cce8beb08f48ac035f87cce60c553cbb466d76526cfa3472a8ab7182494a`.
Matching immutable build inputs and source-delta receipt are retained alongside it.

`coverage/run-consumer-focus-20261125.py` qualifies the six groups together and
the existing native Windows projection IO tests, using Go 1.25.5, serial package
execution and source verification before and after each command:

| OS | Pass events | Fail | Scope |
| --- | ---: | ---: | --- |
| Windows | 129 | 0 | Six groups and Windows-only sharing-denial tests |
| Linux | 113 | 0 | Six groups; the Windows file is excluded by its OS suffix |

Both commands use the two affected packages, `-count=1`, `-timeout=15m`, and a
recorded exact selector. Prefixes are
`backend/local-engine-go/coverage/issue174-programme-2026-11-25-{windows,linux}-consumer-focus-v5`.
These profiles are focused evidence, not whole-engine rates. Their hit counts are
not combined with earlier commands or across OSes.

The real Windows sharing-denial cases prove filesystem refusal and successful
cleanup after unlocking. ManagedAccess and metadata observers remain explicitly
bounded consumer fixtures: no successful native authentication, physical absence,
discharged RF history or future recovery producer is fabricated.

Overall acceptance remains open: the last complete engine commands measured
92.5941% Windows / 92.6572% Linux on the earlier 743-file source set. Native
NW05/NW06 and RF discharged/closed histories still require their own evidence.
CLI CN05.1 remains dependent on #173 with both approved requirements retained.
The separate unused capture-helper deletion proposal is still awaiting a user
decision; this checkpoint does not remove it or infer permission.
