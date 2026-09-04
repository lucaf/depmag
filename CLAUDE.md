# Claude Code adapter

Read and follow `GOVERNANCE.md` before doing any work. Product authority is
`spec/depmag_spec.md` plus Accepted ADRs under `docs/decisions/`.

Normal mutating work starts through:

```text
ai-governance/scripts/launch.sh claude [name]
```

The project-scoped Claude policy is `.claude/settings.json`; project MCP servers
are declared in `.mcp.json`. Do not weaken them, modify governance files, mutate
root module/workspace state, or work directly on `main`. If policy and
implementation disagree, stop and report the mismatch.

Canonical role definitions are in `ai-governance/roles/`. Files under
`.claude/agents/` are discovery adapters only and must direct the agent to the
corresponding canonical definition. The available roles are implementer,
semantic reviewer, fixture reviewer, code reviewer, and corpus analyst.

Run `make check` before declaring completion and report the candidate branch,
full tip SHA, changed files, tests, and residual risks.
