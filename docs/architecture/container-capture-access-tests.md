# Private container capture access: test list

Status: CA01–CA16 and OT-CA01 approved by the user on 2026-10-29.
The [component design](container-capture-access-amendment.md) is approved;
test preparation precedes production implementation. No passing result is implied.
This supplements #89, not its completion or coverage report.

Update 2026-10-29: corrected private ownership and schema are approved. The
[v2 test amendment](liquibase-private-capture-tests.md) explicitly proposes which
CA requirements/old fixtures change; that test amendment is not yet approved.
Do not silently carry local-first permission fallback into new production v2.

## 1. Scope and evidence rules

H denotes deterministic runtime/prepare tests; P denotes real local subprocess
tests without Docker; D denotes actual Docker integration. Test an observable
requirement, not a new private type's existence. Host-filesystem wrappers must
remain Docker-free. Use injected permission errors for portable H cases and
prove real permission denial separately as a non-root Linux user in D cases.
Windows mode bits or running the engine as root cannot qualify that proof.

Every negative case includes an adjacent valid control, exact command/read
counts where applicable, and assertions that no partial capture is returned.
Sentinel SQL/diagnostic bytes must not reach public errors, events or engine
logs. Only owned temporary data and exact-ID/ownership-labelled test containers
may be changed; cleanup runs on failures and verifies absence. Do not loosen
permissions, use Docker logs as capture, or silently skip missing prerequisites
in a qualifying integration run. An intentionally unselected integration suite
is not evidence of passing it.

## 2. New groups

Each row is a group of individually reported subcases, not one implied pass.
Planning and session variants are both required wherever their rules differ.

| ID | Level | Cases and required observations |
|---|---|---|
| CA01 | H | Existing successful local reads, including empty and binary streams: exact bytes/hashes unchanged, zero Docker copy commands. Exported filesystem-only planning/session helpers never gain Docker authority. |
| CA02 | H | Permission denial independently on manifest/stdout/stderr, wrapped denial and partial bytes plus denial: one copy of that artifact, partial bytes discarded. Missing file, ordinary I/O failure, symlink/nonregular/oversize rejection: no fallback. Mixed successful sources still match one manifest. |
| CA03 | H | Malformed/unknown-field/trailing-JSON manifest, each identity-field mismatch, each stream's length/hash mismatch, missing completion: no success via an alternate source. Valid complete empty output and natural nonzero child exit remain distinguishable from unknown output. |
| CA04 | H | Exact planning root versus session InvocationRef root; permit only the three basenames. Reject traversal, absolute/client names, invalid or mismatched invocation, missing/inconsistent local allocation binding and wrong executor identity before copy. Never copy a directory or derive a container path from a host path. |
| CA05 | H | Planning: running/missing/replaced executor and exit mismatch deny reading; exact stopped executor admits verification. Session: pre-inspect, read/verify, idle probe, re-inspect ordering; surviving child, inconclusive probe, parent replacement/exit deny completion. No parent stop or next invocation is authorized by read success. |
| CA06 | H | Tar positive controls: one exact regular entry, zero-length and non-UTF-8 bytes, ordinary Docker padding. Reject wrong/absolute/traversing name, duplicate/additional entries, symlink/hardlink/directory/device/FIFO/sparse entries, malformed headers, truncation, missing payload and nonzero tail. Metadata records cannot hide a second file or override the allowed effective path/type/size. Actual Docker archive compatibility is independently required by CA13/14. |
| CA07 | H,P | Content at cap and cap+1 for manifest (8192) and each stream; wire bytes at content-cap+32768 and one byte beyond; stderr at 4096 and 4097. Distinguish valid padded archives from otherwise invalid archives below the wire cap. Reject oversized declared sizes without allocating them; enforce wire/diagnostic caps while receiving, not after collecting output. |
| CA08 | H,P | Binary stdout is separate from stderr, including simultaneous output; NUL/invalid UTF-8 bytes survive unchanged. A nonzero command exit rejects a complete-looking archive. Preserve configured Docker executable/context/environment; missing bounded-runner capability fails without unbounded or alternate-runner fallback. |
| CA09 | H,P | Already-cancelled and shorter caller deadlines; shared 30-second budget starts with first fallback, not local reads, and is not reset for later artifacts. H checks deadline propagation without sleeps. P uses the real runner and bounded test subprocesses for cancellation, both pipe overflows, stalled output and retained pipe handles: command reaped, pipe wait bounded by 5 seconds, no hanging readers. Killing copy never signals or removes Liquibase/DB containers. One explicit default-deadline subprocess case validates the actual 30-second limit with scheduling tolerance. |
| CA10 | H | Copy start/read failure, absent exact container, inaccessible/missing container artifact, malformed archive and failed copy exit: no partial result, no Docker logs, no chmod/chown/recreate/SQL replay or owner release. Errors retain a safe failure category without private payloads or verbatim Docker stderr. |
| CA11 | H | Prepare integration: transport failure leaves unresolved work and owners recoverable under existing rules. A later successful read of the same exact output can save the result without SQL repetition. Durable saved-plan recovery uses metadata with absent original inputs/container and performs no copy; test only fixtures whose existing metadata-only recovery preconditions are satisfied. No new retry authority is inferred. |
| CA12 | H,D | Two invocations with different markers and two independent sessions: no global permission cache, cross-invocation bytes or identity reuse. Caller cancellation remains scoped to its read. The existing session execution guard prevents a next step until completion checks finish; concurrent helper reads do not grant execution authority. |
| CA13 | D | Stopped planner, engine non-root Linux, root helper with 0600 captures: independently observe local EACCES, then read exact empty/nonempty/binary outputs and natural nonzero result through runtime. Preserve helper/child UID, modes and privacy. Remove exact container before an unresolved read: no recreation or fabricated success. |
| CA14 | D | Live reusable parent, non-root Linux: at least three stock Liquibase CLI invocations keep the same parent ID and distinct invocation captures. Real permission fallback succeeds; incomplete manifest and surviving child remain refusals. Verify no helper-protocol/digest changes merely for transport and cleanup every exact container. Windows confirms the working local route remains valid without forcing Linux permission semantics. |
| CA15 | D | Re-run the already approved native engine/recovery search-path cases. Distinguish elimination of capture EACCES from independent search-binding/admission failures: do not count a case whose target cut was not reached as qualified. Compare actual DB/journal to its independent reference; retain all original assertions. |
| CA16 | D | Long-chain measurement separates copy counts/time, total prepare time and unresolved recovery rereads; saved-result recovery has zero copies. Record immutable images/helper/JDBC, engine build, platform/user, byte volume, chain length and cold/warm conditions. Reuse the approved #89 v1/v2 repeated comparison and no-regression gate, not an invented microbenchmark pass threshold. An inconclusive or slower result leaves the gate open. |

## 3. Existing tests and bounded adjustment request

Inspected `internal/runtime/docker_capture_test.go`, `liquibase_capture_test.go`,
`liquibase_step_capture_test.go`, `liquibase_capture_docker_test.go`, and
`liquibase_step_capture_docker_test.go`. Existing local positive controls,
manifest identity/corruption checks, exact-runner and idle checks remain valid.
No blanket replacement or weaker assertion is requested.

**OT-CA01 (explicitly approved with this list on 2026-10-29):**
`TestLiquibaseCaptureHelperDocker` currently uses `docker run --rm` and directly
reads root-owned output with the filesystem-only helper. That setup cannot
exercise the approved transport as an ordinary Linux user: the executor is
already removed. In its complete-capture subcases, retain an exactly named,
labelled container until runtime verification, then explicitly remove it and
check absence. Replace only the capture-acquisition call with the exact-runtime
verifier. Preserve empty/nonempty contents, nonzero exit 7, no diagnostic leakage,
read-only source/driver/settings bytes, helper isolation and quota rejection.
The quota case must still independently prove no completion manifest. Keep
filesystem-only verifier checks with engine-owned files in the unit suite.

`TestLiquibaseStepCaptureReusableRunnerDocker` already retains its parent and
uses the runtime verifier: preserve its three-JVM, incomplete-marker and
surviving-child assertions; additional CA14 observations are new tests, not
permission to weaken existing ones. Any other contradiction requires a new
explicit decision before changing an old test.

## 4. Execution and completion

After list approval: prepare H/P tests and D fixtures first, report their actual
preimplementation results, then implement the approved shared runtime boundary.
Run focused tests followed by full affected runtime/prepare/queue/managedstore
and CLI regression suites on Windows/Linux as applicable. No schema/API change
is authorized. Record exclusions, prerequisite failures and unreachable cuts.

Measure detailed per-line coverage from successful complete runs, target 100%,
minimum 95%; a focused profile or failed run is not a full-package result. If
below target, map the largest remaining gaps to requirements and obtain approval
for the next iteration. These 16 groups are not yet passing evidence and do not
close the other #89 gates.

## 5. Initial preparation results, 2026-10-29

Production code is unchanged. New local planning controls (3), invalid-capture
refusals (18), and post-read session proofs (5) pass on Windows and Linux.
The first run used invalid fixture container-name prefixes; correcting only
those new fixtures reached the intended controls. Those initial failures were
not product findings.

Windows Docker: CA13 empty/binary/nonzero controls all pass; OT-CA01's six
existing helper subcases pass; the existing reusable-runner three subcases pass.
Focused package run: 141.788 seconds, exit 0. This is not a coverage measurement.
Linux UID 1000: CA13 independently proves 0600 files and genuine local permission
denial, then all three runtime reads fail with permission errors as expected
before implementation. OT-CA01 reaches five permission-denied reads; quota
rejection still passes. The old reusable-runner suite fails before qualification
and also reports root-owned invocation-directory cleanup failure. All test
containers are removed; the three exact remaining Linux test directories were
resolved and removed separately as root, not by broad cleanup or a product fix.

Eleven new real-binary-runner cases compile on Windows and report missing bounded
transport capability. Their individual byte-limit/process behaviors are **not
yet reached or qualified**. Linux archive cases likewise must prove entry into
transport before a negative archive can count as an archive rejection. Further
CA preparation and the full successful regression/coverage/performance gates
remain open; no CA group is declared complete merely from this partial run.

The subsequent current-source Linux build compiles the new archive and binary
tests: all 18 archive cases fail at the explicitly checked missing-transport
prerequisite, and all 11 binary cases fail at missing bounded-runner capability.
No archive-rejection, cap or cancellation behavior is credited as verified.
Rebuildable temporary test executables were removed after the runs. Container
inventories for the capture-access label and reusable-step test names are empty.
