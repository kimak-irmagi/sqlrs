# Windows native read-denial fixture scope

- Conversation date: 2026-12-12, Asia/Novosibirsk; exact approval-message timestamp unavailable.
- User: @evilguest (GitHub ID 41718235).
- Agent: Codex / GPT-6.
- Authority: approved finite F programme and fixture adaptation with all existing scenarios/assertions retained.
- Status: chosen test-only implementation; local checks pass; hosted-runner validation remains required.

## Question

How should the existing F05/F14 Windows fixtures establish an actual native
`open` / `ERROR_SHARING_VIOLATION` refusal on a hosted runner where a read-only
exclusive handle alone did not deny a second read? CI run 48936270042 recorded
the same volume/file ID for both successful handles. Physical path spelling was
therefore insufficient. The specific cause of this hosted behavior is unproven.

## Alternatives

1. Keep only the original read handle and physical-path normalization: repeated
   hosted runs prove that this does not establish the intended prerequisite.
2. Change process/host privileges globally: affects unrelated tests and exceeds
   the required fixture lifetime.
3. Substitute a different fault or relax the expected error: changes the ready
   test contract instead of establishing its approved native condition.
4. Disable optional privileges only in a private cloned token on the pinned test
   thread, retaining native handles and independently proving the read transition.

## Decision

Use option 4 in the two Windows test packages only. Save the original thread
token when present, clone the effective token as an impersonation token, disable
its privileges and attach the clone to the pinned test thread. The process token
and original token are retained. The source must first be readable in this scope.
Then acquire the native exclusive handle and require `os.Open` to fail with the
original sharing error before invoking the product reader. All old data, error,
ordering and cleanup assertions remain.

Close the file handle, restore the original thread token, close owned token
handles and release the thread exactly once. Cleanup also covers setup failure.
If restoration fails, fail the test and keep the thread pinned until its goroutine
exits so the scheduler cannot reuse an unknown security context. No runtime test
skip, public option, product collaborator or application permission policy is added.

[DuplicateTokenEx](https://learn.microsoft.com/en-us/windows/win32/api/securitybaseapi/nf-securitybaseapi-duplicatetokenex)
creates a separate token; [AdjustTokenPrivileges](https://learn.microsoft.com/en-us/windows/win32/api/securitybaseapi/nf-securitybaseapi-adjusttokenprivileges)
can disable all privileges of that copy. The native before/after read checks
remain the acceptance proof; the API setup alone does not declare a fault passed.

## Compatibility and review

No earlier ADR is superseded: this is owned test setup, including the existing
native-provider requirements, and leaves CLI/engine authorization unchanged.
The original cases stay mandatory. This does not claim successful recovery or
new native database behavior. Prior exact module profiles retain their source
snapshots; the later test-only delta and actual-head CI are recorded separately.
Review requires restoration before thread reuse, no mutation of the original
token, exact native refusal, a positive control in the same scope and unchanged
original assertions. No remaining P0–P2 was found in the fixture design.
