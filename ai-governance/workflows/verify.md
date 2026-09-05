Run targeted tests, then the canonical check, `make check`, which covers
formatting, vet, tests and the module-state invariant. To inspect the pieces
individually:

```bash
go test ./...
go vet ./...
git diff --check
git diff -- go.mod go.sum go.work go.work.sum
git status --short
```

Inspect the full diff for silent semantics changes, unintended dependency changes, machine-local paths, accidental repository mutation, and missing fixtures.

For semantic work, identify which accepted spec/ADR and fixture protect each invariant.

Report: targeted tests, full tests, vet, module/workspace files, semantic fixtures, canonicalization/privacy, unresolved issues.

Verification is not completion. Completion also requires the reviews
`GOVERNANCE.md` requires at completion.
