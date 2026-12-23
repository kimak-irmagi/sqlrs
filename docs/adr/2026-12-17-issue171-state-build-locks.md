# Persistent state build descriptors

- Conversation timestamp: 2026-12-17, Asia/Novosibirsk. Exact message time unavailable.
- GitHub user: @evilguest (41718235)
- Agent: Codex (GPT-6)
- Question: How can a new builder proceed after process exit while preserving exclusion for a live builder?
- Alternatives: use file existence and marker cleanup as in [ADR 0020](0020-state-build-locks.md), or apply the eviction descriptor protocol to a separate file for each state.
- Decision: lock `states/.build/<state_id>.lock` for every backend. Leave the file in place, recheck readiness after acquisition and keep markers separate.
- Rationale: process exit releases the kernel lock. A marker cannot authorize removing another builder's lock, and snapshot operations cannot replace the lock file.
