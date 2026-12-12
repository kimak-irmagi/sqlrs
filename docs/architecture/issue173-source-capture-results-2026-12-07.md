# #173: exact source capture and E16 results, 2026-12-07

Both proposals approved on 2026-12-06 are implemented. The exact source view
contains required changelog/SQL/data/defaults files and real required directories,
without wholesale workspace capture. The existing CAS owner verifies expected
SHA-256 before manifest publication. Lookup/listing/content witnesses are
rechecked before ordinary atomic admission; bind independently recomputes from
CAS bytes before image resolution. No public wire field, SQL schema or runtime
API was added. Original source bytes and existing ownership/cleanup remain intact.

The private parser retains XML/JSON/YAML/SQL closure, YAML aliases/merge keys,
relative references and eligible absolute capture coordinates. A known native
ERROR duplicate retains both files and does not parse later unrelated branches;
WARN continues normal traversal. Existing defaults_changed admission-then-bind
refusal is preserved. Store cancellation also covers directory-only views.

E16 now checks the actual transferred DB receipt, exact job/session/clone/runtime,
instance/state/operation/directory, canonical success outcome, completed pin
release, retired session/runner and live access owner. Operation provenance stays
`session.start_id`; normal terminal completion has already discharged the pin.
All runners/executors and untransferred DBs still require absence. Independent
inventory equality, ordinary deletion of every instance and subsequent zero-owned
container observation are retained. The test observer changed; product handoff did not.

## Verification

Counts below are test events, including parents. Complete final prepare:
Windows 1203 pass / 24 skip;
Linux 1209 pass / 22 skip, UID 1000.
Other complete package regressions: inputbundle 26, queue 409, managedstore 187
pass on both platforms. Those packages were unchanged by subsequent prepare-private
fixes. The full Linux four-package campaign passed 1828 events / 22 skips before
the final duplicate-precedence correction; final prepare was then repeated.
The old ambient-WSL run-error fixture was isolated using the already approved
[J01](issue173-j01-reuse-2026-12-07.md), with all exact assertions retained.

Real pinned native commands: EngineNative **5 pass**, including
D01/D02/D03 and reference; NativeComparison **111 pass** across
5.0.3/5.0.4. Zero failures/skips. Source/JDBC/image inventories were unchanged and
shared final ordinary/native source hashes agree. D01/D02 include actual SQL,
checksums/data, cache/reuse, ownership inventory, normal deletion and zero-owned
checks. K2/K3/K4 continuation is still a #170 prerequisite; no recovery success is
claimed. Earlier failed native observations and environment-setup attempts remain
preserved, separate from this passing evidence.

## Coverage and open acceptance

| Package | Windows statements | Linux statements |
| --- | --- | --- |
| `prepare/inputbundle` | 254/346 (73.41%) | 259/346 (74.86%) |
| `prepare` | 5367/6721 (79.85%) | 5363/6707 (79.96%) |
| `prepare/queue` | 2346/4135 (56.74%) | 2346/4135 (56.74%) |
| `managedstore` | 181/189 (95.77%) | 181/189 (95.77%) |

These are separate measured profiles, not full-module acceptance or a union of
ordinary/native/platform hits. Current per-line/block reports are preserved in
`coverage/*.final-analysis.json`; each verifies source hashes for measured files.
Largest uncovered files remain normal worker (521 statements), manager (113),
projection owner (110), and queue disposal journal (385). The 95% acceptance gate
is unmet. No coverage micro-iteration or new seam has been silently authorized.
The roadmap/PR is not marked complete. The separate delivery-split proposal is
not approved by the acceptance of these two boundaries. #174 remains preserved.

Machine-readable checkpoint: `coverage/issue173-source-capture-current-20261207.json`.
Commands and immutable inventories: `issue173-engine-selection-capture-final-windows-v3-20261207.*`, `issue173-engine-linux-capture-final-prepare-v4-20261207.*`, `issue173-capture-regressions-windows-v1-20261207.*`, `issue173-engine-linux-capture-v3-20261207.*`, `issue173-native-capture-final-v3-20261207.*`
under `coverage/`. Setup failures are not test successes. The missing temporary
Linux Go was restored from the official 1.25.5 archive; its executable SHA-256
matches the earlier CLI Linux toolchain. Docker Desktop was started for the native
commands; unrelated containers/worktrees were not modified.


## Completion baseline and public default discrepancy, December 8

The [complete ordinary baseline and SP22 finding](issue173-completion-baseline-results-2026-12-08.md)
records successful full engine Windows/Linux commands, about 80% module coverage,
and a newly reproduced public JHipster admission failure after successful
independent native assertions. The [native-default correction](issue173-relative-default-alignment-2026-12-08.md)
and [finite coverage programme](issue173-completion-program-2026-12-07.md) were
approved on December 8, including bounded dependency reuse. Implementation and
current checkpoints are linked from the completion results; this explicit
consent is separate from historical #174 authority. Earlier bounded native successes remain historical command
evidence, not proof of complete SP22 conformance. #173 remains incomplete.
