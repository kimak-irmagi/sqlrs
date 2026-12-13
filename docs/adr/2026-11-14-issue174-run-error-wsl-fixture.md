# Accepted explicit WSL modes for the existing run-error test

- Conversation timestamp: 2026-11-14, Asia/Novosibirsk; exact reply time unavailable.
- GitHub participant: @evilguest (41718235).
- Agent name/version: Codex / GPT-6.
- Status: Accepted on 2026-11-15: “Утверждаю J01 и NW01–NW03”.

## Question and alternatives

The unchanged run-error test expects a Windows JAVA_HOME unchanged, while
running inside WSL correctly maps it for the Linux executable. Alternatives:
compute its expectation from ambient WSL state; replace its Windows input with
a POSIX path; explicitly select non-WSL and add an independent WSL mapping case.

## Decision and rationale

Use the existing `setWSLForTest` fixture to select non-WSL for the original case;
retain all of its exact input/output/error assertions. Add a separate explicit
WSL/Linux-executable case with a controlled path-command result. Preserve the
existing Windows-executable passthrough control. This makes both contracts
deterministic without reimplementing path selection in the expected value.
No product behavior or public interface changes. See
[J01](../architecture/issue174-worker-iteration-2026-11-14.md).
