# Pilot pre-registration (§14.2, §14.3)

**Development set. Not cited as evidence.** This file fixes the pilot's
repositories, classes and targets *before* any collection, which is the whole
point of §14.3: selecting targets after seeing results is the bias the
protocol exists to prevent.

**Status: shape-verified, not yet collectable.** The repository shapes the
class assignments depended on were measured on 2026-09-10 and are recorded in
[Shape verification](#shape-verification); every class is now resolved and
row 3's target list is corrected. No analysis has been run: nothing in this
file was produced by `depmag` or by `go list`. What still stands between this
file and collection is listed in [Before collection](#before-collection).

Resolves the first half of O2 in `docs/decisions/PENDING-DECISIONS.md`. The
twenty confirmatory repositories remain unchosen.

## Registered targets

Five repositories, chosen to cover all four §14.3 classes.

| # | Repository | Class | Targets | Selection basis | Class resolution |
|---|---|---|---|---|---|
| 1 | `kubernetes/kubernetes` | D — monorepo / workspace | `cmd/kube-apiserver`, `cmd/kubelet`, `cmd/kube-scheduler` | documented control-plane and node components; three of the release binaries | confirmed; targets unchanged |
| 2 | `hashicorp/consul` | A — one clear primary executable | `consul` — the root package, pattern `.` | single documented primary binary | confirmed — see [row 2](#row-2--consul-a) |
| 3 | `prometheus/prometheus` | B — multiple binaries | `cmd/prometheus`, `cmd/promtool`, `documentation/examples/custom-sd/adapter-usage`, `promql/promqltest/cmd/migrate`; **primary:** `cmd/prometheus`, `cmd/promtool` | §14.3 B: every buildable `main` package of the root module; primaries where documentation designates them | confirmed; **target list corrected from 2 to 4** — see [row 3](#row-3--prometheus-b) |
| 4 | `cli/cli` | A — one clear primary executable | `cmd/gh` | documented primary binary, the released artifact | confirmed — see [row 4](#row-4--cli-a) |
| 5 | `grpc/grpc-go` | C — library | `./...`, labelled `library_aggregate` | no primary binary; the module is consumed as a library | confirmed — see [row 5](#row-5--grpc-go-c) |

As first registered, rows 2–5 were marked *provisional*, row 3 listed only
`cmd/prometheus` and `cmd/promtool`, and every row stated that its target list
was *"fixed either way"*. The shape check made that last claim false for row
3: §14.3 B requires *all* buildable `main` packages, and the root module holds
four. The correction was made before any measurement, which is the condition
under which §14.3 permits it.

Per §14.3, a class-B repository is *"analyze all buildable `main` packages;
designate a primary only where documentation does"*. Rows 2, 3 and 4 were
therefore the same open question in three forms — **how many buildable `main`
packages does this repository have** — and the answer decided both the class
and the target list. §14.5's `aggregate / target` statistic is computed over
exactly that set.

Per §14.3, class D is analysed *"with ownership configuration active"*, which
row 1 requires; see [Ownership configuration](#ownership-configuration).

## Pinned commits

The corpus lives outside this repository. The SHA is what makes the pilot
reproducible, not the bytes.

| # | Clone URL | Pinned commit |
|---|---|---|
| 1 | `https://github.com/kubernetes/kubernetes.git` | `8a1ebaa4eb27b6ba1cbfab00fd927cd7ea230606` |
| 2 | `https://github.com/hashicorp/consul.git` | `c115f1d08666ccd319ffda35f28adea5e162b7ab` |
| 3 | `https://github.com/prometheus/prometheus.git` | `5a078d9d2e0b9a8342cdd56585306904a409511f` |
| 4 | `https://github.com/cli/cli.git` | `cebba8ca6c71e85a6bbac445de411690802298ac` |
| 5 | `https://github.com/grpc/grpc-go.git` | `d2c52f09240164947994c73e544b697a878cee3c` |

```text
scripts/clone-pilot.sh DIR
```

clones each at depth 1, fetched by SHA, into `DIR/<name>`, and fails unless
`HEAD` is exactly the registered commit afterwards. Its table must match this
one. The SHAs and URLs above were read from the owner's clones with
`git rev-parse HEAD` and `git remote get-url origin`.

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
4. **`go.work` presence.** ~~Expected absent everywhere.~~ *Corrected
   2026-09-10:* present in rows 1 and 3 — see
   [Recorded gaps and constraints](#recorded-gaps-and-constraints).
5. **Commit pinned for the pilot**, full SHA. An observation against a moving
   branch is not reproducible.

Record the §14.3 selection evidence per target as the class rule requires:
README, Dockerfile, release artifact or Makefile, named specifically rather
than cited as a category. **Still outstanding** — the selection-basis column
above names categories.

### Measured shape facts

Repositories cloned to a local directory at depth 1 by the owner. Every figure
in this table was produced by the owner running, per repository, from its
root:

```sh
git rev-parse HEAD
test -f vendor/modules.txt
test -f go.work
find . -name go.mod -not -path '*/vendor/*' | wc -l
grep -rh '=> \./' --include=go.mod | wc -l
grep -rl '^package main' --include='*.go' | grep -v /vendor/ | xargs -n1 dirname | sort -u | wc -l
```

| Repository | SHA | `vendor/modules.txt` | `go.work` | `go.mod` files | in-repo `replace` | dirs declaring `package main` |
|---|---|---|---|---|---|---|
| kubernetes | `8a1ebaa4eb27b6ba1cbfab00fd927cd7ea230606` | yes | yes | 39 | 33 | 102 |
| consul | `c115f1d08666ccd319ffda35f28adea5e162b7ab` | no | no | 15 | 6 | 14 |
| prometheus | `5a078d9d2e0b9a8342cdd56585306904a409511f` | no | yes | 5 | 0 | 9 |
| cli | `cebba8ca6c71e85a6bbac445de411690802298ac` | no | no | 2 | 0 | 4 |
| grpc-go | `d2c52f09240164947994c73e544b697a878cee3c` | no | no | 10 | 0 | 93 |

**The last column is not §14.3's "buildable" count.** It is a count of
directories containing a file whose line begins `package main`, by the grep
above. Buildability needs `go list` under the effective context and a primed
module cache, neither of which a shape check may use. For rows 2–4 the class
question is only "more than one?", which the grep answers. Two known
imprecisions of that grep:

- `^package main` also matches `package maint`. Consul's `command/maint`
  declares `package maint` (`grep -h '^package' command/maint/*.go`); with
  `grep -rlE '^package main([[:space:]]|$)'` Consul has **13** directories, not
  14. The same stricter grep leaves the other four counts unchanged.
- a directory is counted whatever its build constraints; row 3's
  `util/fuzzing/corpus_gen` is the case that matters.

The following were established during this update by reading the same clones
— `find`, `grep` and `head` on files, no `go` or `depmag` command:

- **Module membership of every `main` directory**, by assigning each to its
  nearest enclosing `go.mod` from the `find` above;
- **build constraints** on every file declaring `package main` in row 3's
  root module and row 4, by `grep -n '^//go:build'`;
- **`go` and `toolchain` directives** of each root `go.mod` and `go.work`, by
  `grep -E '^(go|toolchain) '`;
- **filesystem `replace` directives** in each root `go.mod`, by
  `grep -nE '=>[[:space:]]*(\.|/)'`: Kubernetes 33 (lines 225–257), Consul 5
  (lines 6–10), Prometheus, cli and grpc-go none. The owner's Consul figure of
  6 includes a sixth in the separate module
  `internal/tools/proto-gen-rpc-glue/e2e`.

### Class resolutions

Each checked against the §14.3 table.

#### Row 1 — Kubernetes, D

Confirmed. 39 `go.mod` files, a root `go.mod` (`module k8s.io/kubernetes`),
and a `go.work` whose `use` list is `.` plus 33 staging modules under
`staging/src/k8s.io/`. That list is identical to the 33 in-repo `replace`
targets of the root `go.mod` (the two lists extracted and compared with
`diff`). Targets unchanged; ownership configuration active, as D requires.

#### Row 2 — Consul, A

Confirmed. Of the 13 `main` directories, the root package `.` is the `consul`
binary; the other twelve are protoc plugins (`internal/resource/protoc-gen-*`,
`internal/tools/protoc-gen-*`, `internal/tools/proto-gen-rpc-glue`), test
helpers (`test/integration/...`), and internal tools (`connect/certgen`,
`tools/internal-grpc-proxy`). §14.3 A is *"one clear primary executable"*, and
Consul ships one. Target `consul`, spelled as the pattern `.` from the
repository root.

#### Row 3 — Prometheus, B

Class B confirmed; **the registered two targets were wrong.** §14.3 B is
*"analyze all buildable `main` packages"*.

Of the nine `main` directories, four lie in separate modules and are out of
scope, since the pilot analyses the root module
(`github.com/prometheus/prometheus`):

```text
documentation/examples/remote_storage/example_write_adapter    module documentation/examples/remote_storage
documentation/examples/remote_storage/remote_storage_adapter   module documentation/examples/remote_storage
web/ui/mantine-ui/src/promql/tools/gen_functions_docs          module web/ui/mantine-ui/src/promql/tools
web/ui/mantine-ui/src/promql/tools/gen_functions_list          module web/ui/mantine-ui/src/promql/tools
```

The root module holds the other **five**:

```text
cmd/prometheus                                  registered, primary
cmd/promtool                                    registered, primary
documentation/examples/custom-sd/adapter-usage  registered
promql/promqltest/cmd/migrate                   registered
util/fuzzing/corpus_gen                         excluded — see below
```

`documentation/examples/custom-sd/` has no `go.mod`, so `adapter-usage`
belongs to the root module; only `documentation/examples/remote_storage/`
carries its own.

**`util/fuzzing/corpus_gen` is excluded as not buildable under the pilot's
effective context.** Its only file, `main.go`, carries `//go:build fuzzing`
at line 14, so under the empty tag set every §14.4 observation records it
builds nothing. **This is inferred from reading the file, not measured.** It
is confirmed with `go list` at collection time, once the module cache is
primed and before any target is analysed. If it proves buildable under
`tags=[]`, adding it is a pre-registration amendment made before measuring,
and is recorded here as one — not a change made after.

`cmd/prometheus` and `cmd/promtool` are designated primary, which is where
the project's documentation designates them. The specific document is part
of the outstanding selection evidence above.

#### Row 4 — cli, A

Confirmed. Both `go.mod` files were checked; the second,
`.github/codeql/tests/unsanitized-response-to-terminal/go.mod`, holds no
`main` package. All four `main` directories are in the root module:
`cmd/gh`, `cmd/gen-docs`, `script` (`script/build.go`) and
`script/api-host-gateway/gateway`, none build-constrained. `gen-docs` and the
two `script/` entries are build tooling. Target `cmd/gh`.

#### Row 5 — grpc-go, C

Confirmed. The nine non-root `go.mod` files are `cmd/protoc-gen-go-grpc`,
`examples`, `gcp/observability`, `interop/observability`, `interop/xds`,
`security/advancedtls`, `security/advancedtls/examples`, `stats/opencensus`
and `test/tools`. `./...` does not descend into a directory holding its own
`go.mod` — the Go command's pattern rule, not measured here — so `./...` from
the root spans the root module only, which is what C asks for. The root module
still contains `main` packages (`benchmark/*`, `profiling/cmd`,
`interop/client`, `interop/server`, `interop/alts/*`, `interop/stress/*` and
others); they are part of the `library_aggregate` as §14.3 C defines it.

### Corrections to the shape brief

The owner's brief that carried the measurements above was itself wrong in
places. These are corrections to that brief, not to the earlier registration,
whose two-target row 3 was wrong for a different reason — it predated the
shape check.

1. **Prometheus module boundaries.** The brief held that the root module
   contained four `main` packages and that *"the other five mains are in
   separate modules"*. Only four are; `documentation/examples/custom-sd/adapter-usage`
   is in the root module, because only `documentation/examples/remote_storage`
   carries its own `go.mod`.
2. **`corpus_gen`.** The brief listed `util/fuzzing/corpus_gen` as a target
   without checking its build constraint.
3. **grpc-go layout.** The brief listed `interop/` and `gcp/` as carrying
   their own `go.mod`. Only `interop/observability`, `interop/xds` and
   `gcp/observability` do; the other `interop/` packages are root-module. The
   class conclusion is unaffected.
4. **The grep's Consul count** includes `package maint` — above.

## Ownership configuration

Settled per repository before measuring (§14.2 clause 2), because an
unclassified `local` bucket changes the direct-root denominator: external
packages reached only through a `local` module have no direct root (§4.8).

### Row 1 — Kubernetes: staging modules asserted first-party

**Owner decision, 2026-09-10.** The 33 staging modules reach the build as
workspace members and through the 33 in-repo `replace` directives. Without an
assertion they classify `local` (§4.3.1, §4.4) — the case §4.7 describes, and
the `k8s.io/api -> first_party` assertion is the example §14.4 gives. This is
the pre-registered configuration, in full:

```json
{
  "ownership": {
    "first_party": [
      "k8s.io/api",
      "k8s.io/apiextensions-apiserver",
      "k8s.io/apimachinery",
      "k8s.io/apiserver",
      "k8s.io/cli-runtime",
      "k8s.io/client-go",
      "k8s.io/cloud-provider",
      "k8s.io/cluster-bootstrap",
      "k8s.io/code-generator",
      "k8s.io/component-base",
      "k8s.io/component-helpers",
      "k8s.io/controller-manager",
      "k8s.io/cri-api",
      "k8s.io/cri-client",
      "k8s.io/cri-streaming",
      "k8s.io/csi-translation-lib",
      "k8s.io/dynamic-resource-allocation",
      "k8s.io/endpointslice",
      "k8s.io/externaljwt",
      "k8s.io/kms",
      "k8s.io/kube-aggregator",
      "k8s.io/kube-controller-manager",
      "k8s.io/kube-proxy",
      "k8s.io/kube-scheduler",
      "k8s.io/kubectl",
      "k8s.io/kubelet",
      "k8s.io/metrics",
      "k8s.io/mount-utils",
      "k8s.io/pod-security-admission",
      "k8s.io/sample-apiserver",
      "k8s.io/sample-cli-plugin",
      "k8s.io/sample-controller",
      "k8s.io/streaming"
    ]
  }
}
```

- The list was generated from lines 225–257 of the root `go.mod` at the
  pinned commit, not typed.
- Exact module paths, deliberately. `k8s.io/*` would also claim versioned
  external modules such as `k8s.io/klog` and `k8s.io/utils`, and would remove
  them from the external surface. That is the §4.1 defect, and §4.6's
  quantification would show it only after the fact.
- The file is placed at `DIR/kubernetes/.depmag.json` before the run. There
  it is the analysis-root candidate (workspace active) and the root of
  `k8s.io/kubernetes`, the module owning every target's matched packages. The
  two resolve to one file (§4.6). The clone holds no `.depmag.json` at the
  pinned commit (`ls -a`).
- sha256 of the block's bytes with a single trailing newline:
  `cf00f2117ed17e4754695f75ca7b456d61b0d0bbfd57a0c520db79fa7cb20cfa`, computed
  with `shasum -a 256` on the generated file. Every row-1 observation's
  recorded configuration digest must equal it. Those bytes are not in the
  upstream repository, so this block is the archive §14.4 requires for them.

### Row 2 — Consul: undecided, and blocking row 2

The root `go.mod` replaces five in-repo modules (lines 6–10) that it also
requires (lines 51–55):

```text
github.com/hashicorp/consul/api             => ./api
github.com/hashicorp/consul/envoyextensions => ./envoyextensions
github.com/hashicorp/consul/proto-public    => ./proto-public
github.com/hashicorp/consul/sdk             => ./sdk
github.com/hashicorp/consul/troubleshoot    => ./troubleshoot
```

Without an assertion these classify `local`, by the same mechanism as row 1.
Whether to assert them has not been decided. This file records it as
undecided rather than defaulting. **Row 2 is not collected until it is.**

### Rows 3–5: no configuration registered

No configuration is registered for rows 3, 4 and 5. None of their root
`go.mod` files carries a filesystem `replace`, and rows 4 and 5 have no
`go.work`, so no `local` module is expected there. That is an inference from
§4.3, not a measurement.

Row 3's `go.work` also `use`s four other modules: `compliance`,
`documentation/examples/remote_storage`, `internal/tools` and
`web/ui/mantine-ui/src/promql/tools`. Each would classify `local` if a
registered target reached it. Whether one does is an analysis result, and
this file does not claim it. If a row-3 observation reports
`ownership_complete == false`, that is recorded as a finding. Any
configuration added in response is a post-measurement change and is reported
as one.

## Recorded gaps and constraints

~~**No `go.work` repository is in this set.** Workspace geometry therefore
stays **fixture-only** and is not exercised by the pilot.~~

*Corrected 2026-09-10: the claim was false.* Kubernetes and Prometheus both
carry a `go.work` at the pinned commits (`test -f go.work`, owner's shape
check), and in both the repository root is itself a `use`d module. Running
from either root therefore runs with a workspace active. The consequence:
**§4.3.1's workspace handling now gets real-repository evidence.** That
covers its rule that first-party is the set of modules owning the matched
packages, never workspace membership, and its `local`-sibling case. Row 1's 33
staging modules are exactly such siblings, asserted first-party above.

What stays fixture-only is the geometry neither repository has. That is a pure
workspace root, and a single target spanning more than one workspace module:
every registered target lies in one module.

This also means defect **D2** — the tool cannot run from a pure workspace
root, `go mod edit -json` requiring a `go.mod` — does not block the pilot. The
original reason given — *no workspace repository* — is void. The conclusion
holds for a different one: D2 needs a *pure* workspace root, and both workspace
repositories have a root `go.mod`, read from the clones. D2 would still block
any pure-workspace repository added later.

**Offline execution needs a primed module cache.** §9.2 puts the default path
under `GOPROXY=off`, `GONOPROXY=none`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, and
a missing module then fails with a diagnostic rather than downloading. For any
repository that does not vendor, the cache must be primed. That is a network
step performed **before** the measured run and outside it, and the priming
must be recorded, because a run that silently downloaded would violate the
offline contract the observation claims to have been made under. A vendored
repository needs no priming. Four of the five do not vendor — see
[Pre-run facts to establish](#pre-run-facts-to-establish).

**Pilot repositories and the confirmatory corpus.** §14.2 clause 4 requires
pilot repositories to be *excluded* from the confirmatory corpus or
*explicitly declared as development-set carry-overs and reported separately*.
The choice had to be made before measuring. It was recorded here as undecided
until:

**Owner decision, 2026-09-10: the five are development-set carry-overs.**
They are not excluded from the confirmatory twenty. Any of them selected into
the twenty is reported separately from the rest, as clause 4 requires.

**One monorepo must not dominate.** §14.4 requires it and §14.2's
pooled-versus-median reporting is what exposes it. Kubernetes is far larger
than the other four; the per-repository and median rates are the figures that
stay honest if it dominates the pooled one, and pooled and median disagreeing
is itself a finding.

## Pre-run facts to establish

Each is settled before the measured run, not inferred from it.

1. **Kubernetes vendors *and* has a `go.work`. Open.** Under an active
   workspace, `vendorPresent` (`internal/collect/collect.go:716`) reports
   vendor mode only when `vendor/modules.txt` begins with the `## workspace`
   marker that `go work vendor` writes. If Kubernetes' tree is an ordinary
   module vendor tree, the tool analyses it with `-mod=readonly`. It then
   needs a primed module cache despite `vendor/` existing. Which one it is has
   not been checked. From the Kubernetes root, this settles it:

   ```sh
   head -n 1 vendor/modules.txt    # "## workspace" → vendor mode; anything else → readonly, prime the cache
   ```

2. **Four repositories need their module caches primed.** Consul, Prometheus,
   cli and grpc-go have no `vendor/modules.txt` (owner's shape check). Each
   cache is primed by a network step before the measured run and recorded:
   what was run, when, and against which `GOPROXY`. Kubernetes joins them if
   fact 1 resolves to readonly.
3. **Two repositories declare a newer Go than the local toolchain.** The
   directives read from the clones are:

   | Repository | Declares | Where |
   |---|---|---|
   | Kubernetes | `go 1.27.0` | `go.mod` and `go.work` |
   | Consul | `go 1.26.7` | `go.mod` |
   | Prometheus | `go 1.26.0` | |
   | cli | `go 1.26.0`, `toolchain go1.26.8` | |
   | grpc-go | `go 1.25.0` | |

   `go version` on the machine that recorded this file reports `go1.26.3`.
   Under `GOTOOLCHAIN=local`, rows 1 and 2 cannot load unless a Go at least
   that new is installed first. That is another pre-run network step to
   record. Every observation's `effective_context.toolchain` states which Go
   ran it.
4. **`util/fuzzing/corpus_gen` under `tags=[]`** — confirm with `go list`
   that it is not buildable, per [row 3](#row-3--prometheus-b).

## Before collection

*Replaces the section "Blocked on", removed 2026-09-10.* That section said
the pilot could not run until ADR-0003 was implemented, not merely accepted.
ADR-0003 was implemented at `fe0e850` ("Implement the matched-package seed
and the anchored-target rules", dated 2026-09-04), with its review findings
closed at `fc3909f`. Both are ancestors of this branch
(`git merge-base --is-ancestor`), and `matched_packages` is produced by
`internal/collect/collect.go`.

What now stands between this file and collection:

- **this update** landing on `main`;
- **cache priming and toolchain installation**, per pre-run facts 1–3;
- **Consul's ownership configuration**, undecided; it blocks row 2 only;
- **the named selection evidence** per target, which §14.3 requires to be
  recorded;
- at collection time, before any target is analysed, **pre-run fact 4**.

`ownership_complete == true` is required for confirmatory admission (§14.4)
and should be recorded for the pilot too. A target whose attribution is
incomplete is resolved by configuration or excluded, never partially counted.

## Per-observation record

One observation per target (§14.4), carrying at minimum: `repository`,
`repository_kind`, pinned commit, `target`, `target_kind`, `selection_basis`,
`ownership_assertions`, `ownership_complete`, the full `effective_context`
including `module_mode` and `toolchain`, `external_packages`,
`external_modules`, `direct_roots`, and per direct root `REACH`, `LOST`,
`SHARED`, affected modules, fully removed modules and owner sets.

Raw facts are recorded separately from interpretation.
