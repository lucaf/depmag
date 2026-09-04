# Pilot pre-registration (§14.2, §14.3)

**Development set. Not cited as evidence.** This file fixes the pilot's
repositories, classes and targets *before* any collection, which is the whole
point of §14.3: selecting targets after seeing results is the bias the
protocol exists to prevent.

**Status: registered but not yet admissible.** The choices below are fixed.
The repository *shapes* that justify three of the class assignments have not
been measured. Nothing may be collected until the checks in
[Shape verification](#shape-verification) are done and this file is updated
with their results.

Resolves the first half of O2 in `docs/decisions/PENDING-DECISIONS.md`. The
twenty confirmatory repositories remain unchosen.

## Registered targets

Five repositories, chosen to cover all four §14.3 classes. Class assignments
marked *provisional* depend on a shape fact that has not been measured; the
target list does not, and is fixed either way.

| # | Repository | Class | Targets | Selection basis | Class provisional? |
|---|---|---|---|---|---|
| 1 | `kubernetes/kubernetes` | D — monorepo / workspace | `cmd/kube-apiserver`, `cmd/kubelet`, `cmd/kube-scheduler` | documented control-plane and node components; three of the release binaries | no — monorepo shape is not in doubt |
| 2 | `hashicorp/consul` | A — one clear primary executable | `consul` | single documented primary binary | **yes** — A vs B turns on whether other `main` packages are buildable |
| 3 | `prometheus/prometheus` | B — multiple binaries | `cmd/prometheus`, `cmd/promtool` | both documented and both released | **yes** — B requires *all* buildable `main` packages, not two chosen ones |
| 4 | `cli/cli` | A — one clear primary executable | `cmd/gh` | documented primary binary, the released artifact | **yes** — the repository is known to carry at least one further `main` package |
| 5 | `grpc/grpc-go` | C — library | `./...`, labelled `library_aggregate` | no primary binary; the module is consumed as a library | **yes** — depends on whether `./...` spans the repository's submodules |

Per §14.3, a class-B repository is *"analyze all buildable `main` packages;
designate a primary only where documentation does"*. Rows 2, 3 and 4 are
therefore the same open question in three forms — **how many buildable `main`
packages does this repository have** — and the answer decides both the class
and the target list. Registering `cmd/gh` alone as class A while a second
`main` package exists would understate the target set, and §14.5's
`aggregate / target` statistic is computed over exactly that set.

Per §14.3, class D is analysed *"with ownership configuration active"*, which
row 1 requires and rows 2–5 may not.

## Shape verification

Required before collection. None of these reveals an analysis result, so
performing them does not compromise the pre-registration; they are shape
facts, not measurements.

Per repository, record:

1. **Vendoring.** Does `vendor/` exist with a `vendor/modules.txt`? This
   decides module mode under §9.3 — a vendored repository is analysed with
   `-mod=vendor`, not `-mod=readonly` — and it is part of the effective
   context recorded in every §14.4 observation.
2. **Buildable `main` package count**, with paths. Decides class A vs B for
   rows 2, 3 and 4, and the target list that follows from it.
3. **Module layout.** Number of `go.mod` files, their paths, and every
   `replace` directive pointing inside the repository. For row 1 this is what
   makes the staging modules `local` rather than first-party; for row 5 it
   decides whether `./...` from the repository root spans the submodules or
   only the root module.
4. **`go.work` presence.** Expected absent everywhere — see below.
5. **Commit pinned for the pilot**, full SHA. An observation against a moving
   branch is not reproducible.

Record the §14.3 selection evidence per target as the class rule requires:
README, Dockerfile, release artifact or Makefile, named specifically rather
than cited as a category.

## Recorded gaps and constraints

**No `go.work` repository is in this set.** Workspace geometry therefore stays
**fixture-only** and is not exercised by the pilot. This is recorded rather
than repaired: §4.3.1's whole-workspace case, the `local`-sibling case, and
the workspace half of ADR-0003's rule 1 will have no real-repository evidence
behind them after this pilot. If the confirmatory corpus is meant to cover
workspace geometry, that is a selection constraint on the twenty, and it
should be decided now rather than discovered later.

This also means defect **D2** — the tool cannot run from a pure workspace root,
`go mod edit -json` requiring a `go.mod` — does not block the pilot. It would
block any workspace repository added later.

**Offline execution needs a primed module cache.** §9.2 puts the default path
under `GOPROXY=off`, `GONOPROXY=none`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, and
a missing module then fails with a diagnostic rather than downloading. For any
repository that turns out not to vendor, the cache must be primed — a network
step performed **before** the measured run and outside it — and the priming
must be recorded, because a run that silently downloaded would violate the
offline contract the observation claims to have been made under. A vendored
repository needs no priming.

**Pilot repositories and the confirmatory corpus.** §14.2 clause 4 requires
pilot repositories to be *excluded* from the confirmatory corpus or
*explicitly declared as development-set carry-overs and reported separately*.
These five are among the most obvious large Go repositories, so excluding them
removes strong candidates from the twenty. **The choice must be made now,
before measuring, not after seeing which of them produced interesting output.**
Registered position: to be decided by the owner; this file records that it is
undecided rather than defaulting.

**Ownership configuration is settled per repository before measuring** (§14.2
clause 2), because an unclassified `local` bucket changes the direct-root
denominator. For row 1 this is not optional: Kubernetes' staging modules
(`k8s.io/api`, `k8s.io/apimachinery`, and the rest) resolve through `replace`
to directories inside the repository, so without assertions they classify
`local` — which is the exact example §14.4 gives. Those assertions are part of
the pre-registration and must be written down before collection, not tuned
afterwards.

**One monorepo must not dominate.** §14.4 requires it and §14.2's
pooled-versus-median reporting is what exposes it. Kubernetes is far larger
than the other four; the per-repository and median rates are the figures that
stay honest if it dominates the pooled one, and pooled and median disagreeing
is itself a finding.

## Blocked on

The pilot cannot run until ADR-0003 is implemented, not merely accepted. The
direct-root count is the pilot's denominator; direct roots are the frontier of
`F0`; `F0` is seeded by the target's matched packages. Until `matched_packages`
exists, every figure in §14.2 is computed on an unseeded closure.

`ownership_complete == true` is required for confirmatory admission (§14.4) and
should be recorded for the pilot too, since a target whose attribution is
incomplete is resolved by configuration or excluded, never partially counted.

## Per-observation record

One observation per target (§14.4), carrying at minimum: `repository`,
`repository_kind`, pinned commit, `target`, `target_kind`, `selection_basis`,
`ownership_assertions`, `ownership_complete`, the full `effective_context`
including `module_mode` and `toolchain`, `external_packages`,
`external_modules`, `direct_roots`, and per direct root `REACH`, `LOST`,
`SHARED`, affected modules, fully removed modules and owner sets.

Raw facts are recorded separately from interpretation.
