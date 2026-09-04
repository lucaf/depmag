# AI governance implementation

`GOVERNANCE.md` is the project-wide authority. This directory contains its
vendor-neutral implementation:

- `roles/` contains the only canonical definitions of agent responsibilities;
- `workflows/` contains shared procedures used by client skills and commands;
- `scripts/` contains the launcher, the boundary guard, the completion hook,
  the acceptance gate and the conformance suite, shared by supported clients;
- `enforcement/` measures that an installed client enforces what an adapter
  declares. The requirement there is vendor-neutral; the realisations are one
  per client, because the clients differ in whether they can be measured
  without a session.

Client discovery files remain in locations required by their tools:
`AGENTS.md`, `CLAUDE.md`, `.codex/config.toml`, `.claude/settings.json`,
`.claude/agents/`, `.claude/skills/`, and `.mcp.json`. They are adapters only.
They may select client-specific models, tools, permissions and invocation
syntax, but must not redefine a role or workflow.

When an adapter and a canonical file disagree, the canonical file in this
directory wins and the adapter must be repaired before governed work resumes.
