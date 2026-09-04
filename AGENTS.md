# Codex adapter

Read and follow `GOVERNANCE.md` before doing any work. Product authority is
`spec/depmag_spec.md` plus Accepted ADRs under `docs/decisions/`.

Normal mutating work starts through:

```text
ai-governance/scripts/launch.sh codex [name]
```

The project-scoped Codex policy is `.codex/config.toml`. Do not weaken it,
modify governance files, mutate root module/workspace state, or work directly
on `main`. If policy and implementation disagree, stop and report the mismatch.

Canonical role definitions are in `ai-governance/roles/`. When a role is
assigned or delegated, read the corresponding file completely and use it as
the role contract. Do not reproduce or redefine roles in this adapter. The
available roles are implementer, semantic reviewer, fixture reviewer, code
reviewer, and corpus analyst.

Shared procedures are in `ai-governance/workflows/`: `implementation-plan`,
`new-adr`, `semantic-check` and `verify`. Read the corresponding file and
follow it when the task calls for one.

Run `make check` before declaring completion and report the candidate branch,
full tip SHA, changed files, tests, and residual risks.
