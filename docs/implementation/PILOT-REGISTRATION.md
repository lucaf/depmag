# Pilot pre-registration (§14.2, §14.3)

**Development set. Not cited as evidence.** This file fixes the pilot's
repositories, classes and targets *before* any collection, which is the whole
point of §14.3: selecting targets after seeing results is the bias the
protocol exists to prevent.

**Status: registered, not yet collectable.** Every class is resolved.
Every target list is final unless pre-run fact 4 amends row 3 before
measuring. The questions this file left open were decided by the owner on
2026-09-10, before collection. They are recorded under
[Before collection](#before-collection) and where each applies. No owner
decision is open. What remains before collection is the steps and checks
listed there. These decisions reached this file through the coordinator of
this change, which relayed the owner's own message; the implementer did not
see that message. The update of 2026-09-10 settles five things the previous
status left open:

- the effective build context for all five rows, in
  [pre-run fact 5](#pre-run-facts-to-establish);
- the toolchain the collection machine runs, go1.27.1 with
  `GOTOOLCHAIN=local`, confirmed by the owner (pre-run fact 3);
- Kubernetes' vendor tree, which carries the workspace marker, in pre-run
  fact 1;
- Consul's ownership configuration, in
  [row 2](#row-2--consul-in-repo-modules-asserted-first-party);
- the §14.3 selection evidence per target, in
  [Selection evidence](#selection-evidence).

No analysis has been run. Nothing in this file was produced by running
`depmag`, `go list`, `go build` or `go env` against the pilot repositories.
The facts this update adds were read from the owner's clones with
`git rev-parse`, `head`, `sed`, `grep`, `find` and `test`. The `go list` and
`go env` outputs cited in pre-run facts 1 and 5 come from scratch directories
built to reproduce a shape, on go1.26.3, a toolchain collection will not use
(see pre-run fact 3). The `go version` and `go env` values in facts 3 and 5
were measured from a scratch directory outside the pilot repositories. What
still stands between this file and collection is listed in
[Before collection](#before-collection).

Resolves the first half of O2 in `docs/decisions/PENDING-DECISIONS.md`. The
twenty confirmatory repositories remain unchosen.

## Registered targets

Five repositories, chosen to cover all four §14.3 classes.

| # | Repository | Class | Targets | Selection basis | Class resolution |
|---|---|---|---|---|---|
| 1 | `kubernetes/kubernetes` | D — monorepo / workspace | `./cmd/kube-apiserver`, `./cmd/kubelet`, `./cmd/kube-scheduler` | three of the control-plane and node components; three of the release binaries — see [evidence](#evidence-for-row-1--kubernetes) | confirmed; targets unchanged |
| 2 | `hashicorp/consul` | A — one clear primary executable | `.` — the root package, the `consul` binary | single documented primary binary — see [evidence](#evidence-for-row-2--consul) | resolved by the owner; §14.3 A evidence recorded — see [row 2](#row-2--consul-a) |
| 3 | `prometheus/prometheus` | B — multiple binaries | `./cmd/prometheus`, `./cmd/promtool`, `./documentation/examples/custom-sd/adapter-usage`, `./promql/promqltest/cmd/migrate`; **primary:** `./cmd/prometheus`, `./cmd/promtool` | §14.3 B: every buildable `main` package, scoped by this registration to the root module; primaries where documentation designates them — see [evidence](#evidence-for-row-3--prometheus) | confirmed; **target list corrected from 2 to 4** — see [row 3](#row-3--prometheus-b) |
| 4 | `cli/cli` | A — one clear primary executable | `./cmd/gh` | documented primary binary, the released artifact — see [evidence](#evidence-for-row-4--cli) | resolved by the owner; §14.3 A evidence recorded — see [row 4](#row-4--cli-a) |
| 5 | `grpc/grpc-go` | C — library | `./...`, labelled `library_aggregate` | the root module ships no binary; the module is consumed as a library — see [evidence](#evidence-for-row-5--grpc-go) | confirmed — see [row 5](#row-5--grpc-go-c) |

Targets are written as the patterns given from the repository root, which is
what §14.4's `target` field records. The first registration wrote them
without the leading `./`, as in `cmd/gh`. Given to `go list`, a pattern
without `./` is read as an import path, and `cmd/gh` would name a package in
the Go toolchain's own `cmd` tree rather than cli's directory — the Go
command's pattern rule, not measured here. The packages registered are the
same; only the spelling changed.

As first registered, the table marked rows 2–5 *provisional* (its status line
said three). Row 3 listed only `cmd/prometheus` and `cmd/promtool`. The
sentence introducing the table said the target list was *"fixed either way"*.
The shape check made that sentence false for row 3: §14.3 B requires *all*
buildable `main` packages, and the root module, to which this registration
scopes it, holds four. The correction was made before any measurement. §14.3
says nothing about corrections; this file treats a correction made before
measuring as part of the registration, and one made after as an amendment
reported as such.

### How A and B were decided

~~Rows 2, 3 and 4 were therefore the same open question in three forms —
**how many buildable `main` packages does this repository have** — and the
answer decides both the class and the target list. Registering `cmd/gh` alone
as class A while a second `main` package exists would understate the target
set.~~

*Corrected 2026-09-10.* That is not the criterion the resolutions below
apply. Applied as written, it would make rows 2 and 4 class B as well.
Consul's root module holds seven `main` packages and cli's holds four, and
none of them is build-constrained. The criterion below is the author's
reconstruction from the owner's resolutions of rows 2 and 4 and the reasons
given for them. The owner did not state it as a rule. It is:

- **the class is decided by the executables the repository ships.** One clear
  primary executable is A; several are B, following §14.3's own wording of
  both rows;
- **`main` packages that are build tooling, code generators, test helpers or
  internal tools do not make a repository B;**
- **once a repository is B, its target list is every buildable `main` package
  of the analysed module**, shipped or not. §14.3 B says only *"all buildable
  `main` packages"*; the scoping to the analysed module is this
  registration's own. That is why row 3 registers `adapter-usage` and
  `migrate`, but not the four mains in its other workspace modules, while row
  4 registers no tooling.

The criterion is written for A versus B only. No rule for when C or D takes
precedence over A and B is registered here, and §14.3 states none. Rows 1 and
5 rest on their registrations as the owner confirmed them. What separates row
1 from row 3 on the recorded facts is stated under
[row 3](#row-3--prometheus-b). It is a fact about those two repositories, not
a rule. Classifying the confirmatory twenty will need one.

§14.3 does not spell this criterion out. It is recorded here as the reading
the pilot is registered under, so that it can be disputed before measurement
rather than after. The documentation establishing what each repository ships
is recorded under [Selection evidence](#selection-evidence). §14.5's
`aggregate / target` statistic is computed over the target set this criterion
produces.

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

- **What it does:** clones each repository at depth 1, fetched by SHA, into
  `DIR/<name>`, and fails unless `HEAD` is exactly the registered commit
  afterwards. Its table must match this one; nothing enforces that.
- **Provenance of this table:** the SHAs and URLs were read from the owner's
  clones with `git rev-parse HEAD` and `git remote get-url origin`. For the
  2026-09-10 update, `git rev-parse HEAD` in each clone again returned the
  five SHAs above, and `git status --porcelain` in each printed nothing. So
  every file cited in this update was read at the pinned commit, from an
  unmodified working tree.
- **Not yet exercised:** those clones were made by the owner, not by this
  script. The script was exercised only against a local repository; fetching
  a SHA from GitHub through it has not been run.

## Shape verification

Required before collection. None of these reveals an analysis result, so
performing them does not compromise the pre-registration; they are shape
facts, not measurements.

Per repository, record:

1. **Vendoring.** Does `vendor/` exist with a `vendor/modules.txt`? This
   decides module mode under §9.3 — a vendored repository is analysed with
   `-mod=vendor`, not `-mod=readonly` — and it is part of the effective
   context recorded in every §14.4 observation.
2. **Buildable `main` package count**, with paths. Decides the target list of
   a class-B repository; see
   [How A and B were decided](#how-a-and-b-were-decided).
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
than cited as a category. ~~**Still outstanding** — the selection-basis column
above names categories.~~ *Recorded 2026-09-10* under
[Selection evidence](#selection-evidence).

### Measured shape facts

Repositories cloned to a local directory at depth 1 by the owner. Every
figure in this table was produced by the owner running, per repository, from
its root:

```sh
git rev-parse HEAD
test -f vendor/modules.txt
test -f go.work
find . -name go.mod -not -path '*/vendor/*' | wc -l
grep -rh '=> \./' --include=go.mod | wc -l
grep -rl '^package main' --include='*.go' | grep -v /vendor/ | xargs -n1 dirname | sort -u | wc -l
```

| Repository | SHA | `vendor/modules.txt` | `go.work` | `go.mod` files | `=> ./` replace lines | dirs declaring `package main` |
|---|---|---|---|---|---|---|
| kubernetes | `8a1ebaa4eb27b6ba1cbfab00fd927cd7ea230606` | yes | yes | 39 | 33 | 102 |
| consul | `c115f1d08666ccd319ffda35f28adea5e162b7ab` | no | no | 15 | 6 | 14 |
| prometheus | `5a078d9d2e0b9a8342cdd56585306904a409511f` | no | yes | 5 | 0 | 9 |
| cli | `cebba8ca6c71e85a6bbac445de411690802298ac` | no | no | 2 | 0 | 4 |
| grpc-go | `d2c52f09240164947994c73e544b697a878cee3c` | no | no | 10 | 0 | 93 |

**The replace column is not a count of in-repo replaces.** It counts lines
matching `=> ./` in any `go.mod`. That misses the `=> ../` form a nested
module uses to point at its parent, so it undercounts. The claim that rows
3–5 have no filesystem replace rests on a separate grep of the root `go.mod`
only, below.

**The last column is not §14.3's "buildable" count.** It counts directories
holding a file with a line that begins `package main`, by the grep above.
Buildability needs `go list` under the effective context and a primed module
cache, neither of which a shape check may use. ~~For rows 2–4 the class
question is only "more than one?", which the grep answers.~~ *Corrected:*
under [the criterion applied](#how-a-and-b-were-decided), the grep informs
row 3's target list, not the class. Two known imprecisions of that grep:

- `^package main` also matches `package maint`. Consul's `command/maint`
  declares `package maint` (`grep -h '^package' command/maint/*.go`). With
  `grep -rlE '^package main([[:space:]]|$)'` Consul has **13** directories,
  not 14. The same stricter grep leaves the other four counts unchanged.
- a directory is counted whatever its build constraints; row 3's
  `util/fuzzing/corpus_gen` is the case that matters.

The following were established by reading the same clones — `find`, `grep`
and `head` on files, no `go` or `depmag` command:

- **Module membership of every `main` directory**, by assigning each to its
  nearest enclosing `go.mod` from the `find` above;
- **build constraints** on every non-test file declaring `package main` in
  the root modules of rows 2, 3 and 4, by `grep '^//go:build'`;
- **`go` and `toolchain` directives** of each root `go.mod` and `go.work`, by
  `grep -E '^(go|toolchain) '`;
- **filesystem `replace` directives** in each root `go.mod`, by
  `grep -nE '=>[[:space:]]*(\.|/)'`:
  - Kubernetes: 33 (lines 225–257);
  - Consul: 5 (lines 6–10). The owner's figure of 6 includes a sixth in the
    separate module `internal/tools/proto-gen-rpc-glue/e2e`;
  - Prometheus, cli and grpc-go: none.

### Class resolutions

Each checked against the §14.3 table and against
[the criterion applied](#how-a-and-b-were-decided).

#### Row 1 — Kubernetes, D

Confirmed. The root `go.mod` declares `module k8s.io/kubernetes`. The
`go.work`'s `use` list is `.` plus 33 staging modules under
`staging/src/k8s.io/`. That list is identical to the 33 in-repo `replace`
targets of the root `go.mod`; the two lists were extracted and compared with
`diff`.

The 39 `go.mod` files reconcile as:

- the root;
- the 33 staging modules;
- `hack/tools`, `hack/tools/golangci-lint` and `hack/tools/instrumentation`;
- two nested modules that are neither `use`d nor replaced:
  `staging/src/k8s.io/code-generator/examples` and
  `staging/src/k8s.io/kms/internal/plugins/_mock`.

Targets unchanged; ownership configuration active, as D requires.

#### Row 2 — Consul, A

Resolved by the owner. The shape facts below are consistent with A, and the
§14.3 A evidence under [Evidence for row 2](#evidence-for-row-2--consul)
records one binary on the release path it reads.

- **What it ships:** the root package `.` is the `consul` binary.
- **The other `main` directories:** twelve of the 13 are protoc plugins
  (`internal/resource/protoc-gen-*`, `internal/tools/protoc-gen-*`,
  `internal/tools/proto-gen-rpc-glue`), test helpers (`test/integration/...`)
  and internal tools (`connect/certgen`, `tools/internal-grpc-proxy`).
- **Root-module mains:** seven of the 13, none build-constrained. They are
  `.`, `connect/certgen`,
  `internal/resource/protoc-gen-{deepcopy,json-shim,resource-types}`,
  `internal/tools/protoc-gen-grpc-clone` and `tools/internal-grpc-proxy`.

§14.3 A is *"one clear primary executable"*, and Consul ships one; the other
six root-module mains are tooling, which does not make it B. Target `.`, from
the repository root.

#### Row 3 — Prometheus, B

Class B confirmed; **the registered two targets were wrong.** §14.3 B is
*"analyze all buildable `main` packages"*.

Of the nine `main` directories, four lie in separate modules. They are out of
scope because this registration scopes B to the analysed module, the root
module `github.com/prometheus/prometheus`. With a workspace active — which the
registered context makes it, see pre-run fact 5 — they are buildable `main`
packages of the repository too; see [the criterion](#how-a-and-b-were-decided).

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

**`util/fuzzing/corpus_gen` is excluded as not buildable under an empty tag
set.** Its only file, `main.go`, carries `//go:build fuzzing` at line 14.
Under `tags=[]` it therefore builds nothing. **This is inferred from reading
the file, not measured.** It is confirmed with `go list` at collection time,
once the module cache is primed and before any target is analysed. If it
proves buildable under `tags=[]`, adding it is a pre-registration amendment
made before measuring, and is recorded here as one — not a change made after.
None of the four registered packages carries a build constraint on a non-test
file.

**Row 3 against D.** Row 3 has a `go.work`, and §14.3's D row reads
*"monorepo / workspace"*. The owner resolved row 3 as B with the `go.work`
already in the shape table, and gave no reason for B over D; none is
registered here either. The four other workspace members are:

- a compliance suite (`compliance`);
- remote-storage examples (`documentation/examples/remote_storage`);
- internal tools (`internal/tools`);
- UI build tooling (`web/ui/mantine-ui/src/promql/tools`).

Every registered target lies in the root module. But that holds for row 1
too, whose three targets are root-module packages (no `go.mod` under `cmd/`),
so on its own it does not separate the rows. What the recorded facts do
separate them by is the root module's dependence on its siblings:

- **row 1:** the root `go.mod` requires 31 of its 33 staging modules at
  versions and replaces all 33 with in-repo directories. That was checked by
  comparing the module paths in the `require` blocks with the `replace` list,
  using `comm`. `k8s.io/sample-cli-plugin` and `k8s.io/sample-controller` are
  replaced but not required. The owner asserts all 33 first-party. This is
  the situation §4.7 describes, and the one §14.3 D's *"with ownership
  configuration active"* exists for;
- **row 3:** the root `go.mod` requires none of its four workspace members.
  That alone would keep them out of the graph only with no workspace active.
  The registered context leaves `GOWORK` unset, so the workspace is active,
  and a root-module package could import a member without a `require`. No
  root-module `.go` file imports any member's import path. That was checked
  with `grep -rln --include='*.go'` for each member path, excluding the
  members' own directories. So no target reaches a member *directly*. Reach
  through a dependency that imports one is not ruled out by that check, and
  remains an analysis result.

This is a fact about these two rows, stated by the author, not a reason that
would classify other repositories. Consul (row 2) also requires and replaces
in-repo siblings, and it is class A. Row 3's workspace members are handled
under [Ownership configuration](#rows-35-no-configuration-registered).

`./cmd/prometheus` and `./cmd/promtool` are designated primary because the
project's release configuration and README name exactly these two as its
binaries; see [Evidence for row 3](#evidence-for-row-3--prometheus).

#### Row 4 — cli, A

Resolved by the owner. The shape facts below are consistent with A, and the
§14.3 A evidence under [Evidence for row 4](#evidence-for-row-4--cli) records
one released binary, `bin/gh`, the only binary its goreleaser archives and
packages ship.

- **Modules:** both `go.mod` files were checked. The second,
  `.github/codeql/tests/unsanitized-response-to-terminal/go.mod`, holds no
  `main` package.
- **Main packages:** all four `main` directories are in the root module:
  `cmd/gh`, `cmd/gen-docs`, `script` (`script/build.go`) and
  `script/api-host-gateway/gateway`, none build-constrained.
- **Why A:** `gen-docs` and the two `script/` entries are build tooling,
  which does not make the repository B.

Target `./cmd/gh`.

#### Row 5 — grpc-go, C

Confirmed. The nine non-root `go.mod` files are `cmd/protoc-gen-go-grpc`,
`examples`, `gcp/observability`, `interop/observability`, `interop/xds`,
`security/advancedtls`, `security/advancedtls/examples`, `stats/opencensus`
and `test/tools`. `./...` does not descend into a directory holding its own
`go.mod` — the Go command's pattern rule, not measured here — so `./...` from
the root spans the root module only, which is what C asks for.

The root module still holds 16 `main` directories, by nearest enclosing
`go.mod`:

- `benchmark/{benchmain,benchresult,client,server,worker}`;
- `interop/{client,server,http2,fake_grpclb,grpclb_fallback,xds_federation}`;
- `interop/alts/{client,server}`;
- `interop/stress/{client,metrics_client}`;
- `profiling/cmd`.

They are part of the `library_aggregate` as §14.3 C defines it.

### Corrections to the shape brief

The owner's brief that carried the measurements above was itself wrong in
places. These are corrections to that brief, not to the earlier registration,
whose two-target row 3 was wrong for a different reason — it predated the
shape check.

1. **Prometheus module boundaries.** The brief held that the root module
   contained four `main` packages and that *"the other five mains are in
   separate modules"*. Only four are;
   `documentation/examples/custom-sd/adapter-usage` is in the root module,
   because only `documentation/examples/remote_storage` carries its own
   `go.mod`.
2. **`corpus_gen`.** The brief listed `util/fuzzing/corpus_gen` as a target
   without checking its build constraint.
3. **grpc-go layout.** The brief listed `interop/` and `gcp/` as carrying
   their own `go.mod`. Only `interop/observability`, `interop/xds` and
   `gcp/observability` do; the other `interop/` packages are root-module. The
   class conclusion is unaffected.
4. **The grep's Consul count** includes `package maint` — above.

## Selection evidence

§14.3 A requires the evidence for a documented primary binary to be recorded,
and §14.4 admits no repository without its *"target-selection rationale
recorded"*. Everything below was read from the clones at the pinned commits
(re-confirmed with `git rev-parse HEAD`, see
[Pinned commits](#pinned-commits)). Paths are relative to each repository's
root, and `path:line` is the line read. Where a class or target has no
specific evidence in the checkout, that is said rather than filled in.

### Evidence for row 1 — Kubernetes

At `8a1ebaa4eb27b6ba1cbfab00fd927cd7ea230606`.

- **Class D, workspace.** `go.work` at the root `use`s `.` and the 33 staging
  modules (compared with the `replace` list under
  [row 1](#row-1--kubernetes-d)). `go.work:1` reads
  `// This is a generated file. Do not edit directly.`
- **Class D, monorepo of published components.** `README.md:32` sends library
  users to *"the list of published components"*
  (`https://git.k8s.io/kubernetes/staging/README.md`), which is the staging
  tree.
- **The three targets are release binaries.** `hack/lib/golang.sh:68–81`,
  `kube::golang::server_targets`, is *"the set of server targets that we are
  only building for Linux"*. It lists `cmd/kube-apiserver` (`:72`),
  `cmd/kubelet` (`:74`) and `cmd/kube-scheduler` (`:76`).
  `kube::golang::node_targets` (`:126–133`) lists `cmd/kubelet` again
  (`:130`). `kube::golang::server_image_targets` lists `cmd/kube-apiserver`
  (`:97`) and `cmd/kube-scheduler` (`:99`) among the binaries built into
  images.
- **No README line names the three.** `grep -n` on `README.md` for
  `kube-apiserver`, `kubelet` and `kube-scheduler` finds nothing. The words
  "control-plane and node components" in the table are the registration's,
  not a quotation.
- **Three of ten.** `server_targets` lists ten targets. Nothing read for this
  update — `README.md` and the target lists in `hack/lib/golang.sh` — singles
  out these three over the other seven; the choice is the registration's.
  §14.3 D reads *"analyze documented application targets per component"*
  and does not say whether every documented target must be analysed.
- **Decided by the owner, 2026-09-10: keep the three.**
  `hack/lib/golang.sh:68–81` lists ten server targets. `kube-apiserver`,
  `kubelet` and `kube-scheduler` are three of the control-plane and node
  components, and the subset was fixed before measuring. They are not all of
  them, by the owner's reasoning: `kube-proxy` is a node component
  (`golang.sh:128`, in `node_targets`; `cmd/kube-proxy/app/server.go:106`,
  *"The Kubernetes network proxy runs on each node"*), and
  `kube-controller-manager` is listed with the apiserver and scheduler
  (`golang.sh:97–99`, `:341–343`). The decision to keep three does not rest
  on that claim. The owner's reason: §14.3
  class D asks for *"documented application targets per component"*, not
  all of them, and a declared subset is pre-registration, whereas choosing
  after seeing numbers is what the protocol forbids.

### Evidence for row 2 — Consul

At `c115f1d08666ccd319ffda35f28adea5e162b7ab`.

- **The root package is the binary.** `main.go:4` is `package main` and
  `main.go:20` is `func main()`.
- **Release artifact.** `.github/workflows/build.yml:362` names the Linux
  release archive `consul_<version>_linux_<arch>.zip`. The `official` stage
  of `Dockerfile` (`:19`) downloads that archive (`:78`) and copies one binary
  out of it, `cp /tmp/build/consul /bin/consul` (`:84`).
- **Makefile.** `dev-build` (`Makefile:171`) runs `go install` with no
  package argument (`:173`) and copies the result,
  `cp ${MAIN_GOPATH}/bin/consul ./bin/consul` (`:176`). `linux`
  (`Makefile:231`) runs `go build` with no package argument (`:233`). Both
  build the package in the directory they run from, which is the root — the
  Go command's rule for an omitted package, not measured here.
- **No other root-module main on the release path read.** None of the six
  other root-module mains appears in the release archive name, the
  Dockerfile's copy or the two Makefile build targets above.
  `grep -n -E 'go build|go install' .github/workflows/*.yml` finds `go build`
  lines that name no package (`build.yml:155`, `build-distros.yml`)
  or name `.` (`reusable-dev-build-windows.yml:42`), and `go install` lines
  for third-party tools. That each of those builds runs from the repository
  root, and so builds the root package, is an inference; the steps were not
  traced.

### Evidence for row 3 — Prometheus

At `5a078d9d2e0b9a8342cdd56585306904a409511f`.

- **The two primaries.** `.promu.yml`, the release build configuration,
  lists exactly two binaries: `prometheus` at `./cmd/prometheus` (`:9–10`)
  and `promtool` at `./cmd/promtool` (`:11–12`). `Dockerfile:17–18` copies
  those two into the image, and `Dockerfile:29` is
  `ENTRYPOINT [ "/bin/prometheus" ]`. `README.md:106`, under *Building from
  source* (`:65`), says the Makefile's `build` target builds *"the
  `prometheus` and `promtool` binaries"*.
- **The two other targets are documented in-repo, not released, and not
  primaries.** *Corrected 2026-09-10:* this bullet said they had no
  documentary evidence. Two in-repo READMEs document them:
  `documentation/examples/custom-sd/README.md:9` and `:16` describe
  `adapter-usage` as the example `Discoverer` implementation, and
  `promql/promqltest/README.md:258` gives
  `go run ./promql/promqltest/cmd/migrate/main.go` as the usage of
  `migrate`. Neither README designates a primary. That is from
  `grep -rn -e adapter-usage -e 'promqltest/cmd/migrate' --exclude-dir=.git
  --exclude='*.go' .`, which finds only those three lines. Neither target
  appears in any release configuration grepped: `.promu.yml`, `Dockerfile`,
  `Dockerfile.distroless`, the top-level `README.md`, `Makefile`,
  `Makefile.common` and `.github/`. They are registered because §14.3 B
  takes *all* buildable `main` packages and this registration scopes that
  to the root module, on the shape grep and the module assignment under
  [row 3](#row-3--prometheus-b). Primaries and targets are unchanged.

### Evidence for row 4 — cli

At `cebba8ca6c71e85a6bbac445de411690802298ac`.

- **Release artifact.** `.goreleaser.yml:3` is `project_name: gh`. Its three
  release builds, macOS, Linux and Windows, each build `main: ./cmd/gh` into
  `binary: bin/gh` (`:29–30`, `:43–44`, `:58–59`).
- **Makefile.** The `bin/gh` target (`Makefile:16–17`) runs `script/build`,
  whose `bin/gh` rule builds `./cmd/gh` (`script/build.go:62`).
- **README.** *Installation* (`README.md:35`) offers precompiled binaries for
  macOS, Linux and Windows (`:40`, `:48`, `:55`).
- **One shipped binary; `gen-docs` and `script/build` run as generators.**
  *Corrected 2026-09-10:* this bullet called `deployment.yml` the one
  workflow with a `release:` or `tags:` trigger, and said the only
  `go build` any workflow runs builds `./cmd/gh`. Both were wrong.
  - **What cli ships.** The three goreleaser builds produce only `bin/gh`,
    from `./cmd/gh` (`.goreleaser.yml:29–30`, `:43–44`, `:58–59`). The
    archives add `LICENSE` and man pages to it (`:63–86`), and the deb and
    rpm packages add man pages and shell completions (`:88–113`).
  - **The release workflow.** `deployment.yml` has one trigger,
    `workflow_dispatch` (`:13–14`). It is the release workflow because it
    runs goreleaser and `gh release create` (`:446`). The goreleaser-action
    steps at `:64`, `:149` and `:214` only install goreleaser
    (`install-only: true` at `:69`, `:154` and `:219`). goreleaser runs via
    `script/release` (`:79`, `:167`, `:265`), which calls
    `goreleaser release` (`script/release:102`). No cli workflow has a
    `release` or `tags` trigger, read from each workflow's `on:` block.
  - **Generators, not shipped.** goreleaser's `before` hooks run
    `make manpages` (`:13`) and `make completions` (`:15`). `manpages`
    depends on `script/build` (`Makefile:31`), which is built with
    `go build -o $@ $<` (`Makefile:19–21`). `script/build.go:66–67` then
    runs `go run ./cmd/gen-docs --man-page`. `completions` needs `bin/gh`,
    which `script/build` builds (`Makefile:16–17`, `:35`).
    `deployment.yml:81–82` runs `go run ./cmd/gen-docs --website`.
    `go.yml:56` and `codeql.yml:60` run `make`, whose first target,
    `bin/gh` (`Makefile:16`), builds `script/build` first. That `make` with
    no target builds `bin/gh` is make's default-goal rule, not run.
    `go.yml:35` also runs `go build -v ./cmd/gh`.
  - **The search behind this.** *Corrected 2026-09-10:* the previous text
    listed only some of this command's hits, and said the gateway appeared
    in none; `test.sh:87` below contradicts that. Run from the cli root:

    ```sh
    grep -rn -E '\bgo (build|run|install)\b|(^|[^a-z-])make( |$)' \
      .github/workflows Makefile script .goreleaser.yml
    ```

    Its output was saved in full: 52 lines. Every line is assigned below.
    - **Release path, run by goreleaser (4 lines).** `.goreleaser.yml:13`
      (`make manpages`) and `:15` (`make completions`), both `before`
      hooks. `script/licenses:17` installs the third-party `go-licenses`,
      reached through each build's `pre` hook `bash ./script/licenses`
      (`.goreleaser.yml:24`, `:41`, `:53`). `script/gen-winres.ps1:62`
      installs the third-party `goversioninfo`, reached through the `before`
      hook at `.goreleaser.yml:17`, which runs `pwsh .\script\gen-winres.ps1`
      on Windows and `echo`es it elsewhere.
    - **Generators (5 lines).** `Makefile:21` and `:23` build `script/build`.
      `Makefile:68`, in the `site-docs` target (`Makefile:65`), and
      `deployment.yml:82` run `go run ./cmd/gen-docs --website`.
      `script/build.bat:1` runs `go run script\build.go`.
    - **CI builds (3 lines).** `go.yml:35` runs `go build -v ./cmd/gh`, and
      `go.yml:56` and `codeql.yml:60` run `make`.
    - **Third-party tools in CI (3 lines).** `lint.yml:57`
      (`make licenses-check`), and `govulncheck` at `lint.yml:78` and
      `govulncheck.yml:26`.
    - **Test harness (2 lines).** `script/api-host-gateway/test.sh:86`
      builds `./cmd/gh` and `:87` builds `./script/api-host-gateway/gateway`.
      `test.sh:1–3` describe it as a black box test for `api_host` routing,
      run inside a container, and `docs/api-host-test-harness.md:1–6` call
      it the `api_host` test harness. The gateway is therefore a test
      helper, which [the criterion](#how-a-and-b-were-decided) excludes from
      deciding the class. `grep -rn -e 'test\.sh' -e 'api-host'
      .github/workflows` prints nothing and exits 1.
    - **Comments, prose and error text (8 lines, plus 27).**
      `dependabot-triage.md:36`, `deployment.yml:70`, `:155` and `:240`,
      `lint.yml:74`, `Makefile:113` (an `$(error …)` message naming
      `make macospkg`), `script/build.go:3` (a usage comment) and
      `test.sh:341`. The other 27 lines are prose in
      `.github/workflows/scripts/spam-detection/eval-prompts.yml`.

    Class, primary and target are unchanged.

### Evidence for row 5 — grpc-go

At `d2c52f09240164947994c73e544b697a878cee3c`.

- **Consumed as a library.** *Installation* (`README.md:15`) says *"Simply
  add the following import to your code"*, followed by
  `import "google.golang.org/grpc"` (`:22`). `go.mod:1` declares
  `module google.golang.org/grpc`.
- **The root module ships no binary, on the release paths read.**
  *Corrected 2026-09-10:* this bullet said the root holds no Dockerfile and
  no release configuration, by `ls`, which does not show `.github/`. Of the
  nine workflows in `.github/workflows`, `release.yml` is the only one whose
  `on:` block has a `release` trigger (`:3–5`), read from each file's `on:`
  block. It builds `cmd/protoc-gen-go-grpc`, a separate module (next
  bullet). `coverage.yml` runs on push and pull request, and its `upload`
  job (`:8`) uploads to Codecov (`:22–23`). The Makefile's `build` target
  (`Makefile:3–4`) is `go build google.golang.org/grpc/...`, which names no
  binary. The repository holds five Dockerfiles (`find -name 'Dockerfile*'`),
  all building separate modules outside `./...` (see pre-run fact 5).
- **One release binary, from a separate module.** *Corrected 2026-09-10:*
  the text from `dc42f22` said grpc-go ships no release binary. It rested on
  an `ls` of the root, which does not show `.github/`.
  `.github/workflows/release.yml` defines the job "Release
  cmd/protoc-gen-go-grpc" (`:15`). It runs when a release is published whose
  tag begins `cmd/protoc-gen-go-grpc/` (`:3–5`, `:17`). It builds for linux,
  darwin and windows (`:19–24`) with `go build -trimpath` in
  `cmd/protoc-gen-go-grpc`, passing no `-tags` (`:44–50`), and uploads the
  archive with `gh release upload` (`:59–61`).
  `cmd/protoc-gen-go-grpc/go.mod:1` declares
  `module google.golang.org/grpc/cmd/protoc-gen-go-grpc`, so the binary lies
  outside `./...` from the root (see [row 5](#row-5--grpc-go-c)). The root
  `go.mod` requires none of grpc-go's nested modules:
  `grep -n 'google.golang.org/grpc/' go.mod` finds nothing.
- **Decided by the owner, 2026-09-10: class C stands.**
  `.github/workflows/release.yml` publishes `protoc-gen-go-grpc`.
  `protoc-gen-go-grpc` lives in its own module
  (`cmd/protoc-gen-go-grpc/go.mod`), so it is outside the root module and
  outside `./...`.

## Ownership configuration

Settled per repository before measuring (§14.2 clause 2), because an
unclassified `local` bucket changes the direct-root denominator: external
packages reached only through a `local` module have no direct root (§4.8).

### Row 1 — Kubernetes: staging modules asserted first-party

**Owner decision, 2026-09-10.** The 33 staging modules reach the build as
`go.work` members and through the 33 in-repo `replace` directives. Without an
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

- **Provenance.** The list was generated from lines 225–257 of the root
  `go.mod` at the pinned commit, not typed.
- **Exact module paths, deliberately.** `k8s.io/*` would also claim versioned
  external modules the build requires, such as `k8s.io/klog/v2`
  (`go.mod:104`) and `k8s.io/utils` (`go.mod:119`). It would remove them from
  the external surface — the §4.1 defect, which §4.6's quantification would
  show only after the fact.
- **Placement.** The file is placed at `DIR/kubernetes/.depmag.json` before
  the run. The registered context leaves `GOWORK` unset (pre-run fact 5), so
  the workspace is active, and the file is both the analysis-root candidate
  and the root of `k8s.io/kubernetes`, the module owning every target's
  matched packages. The two resolve to one file (§4.6). The clone's root
  holds no `.depmag.json` at the pinned commit (`ls -a`).
- **Digest.** sha256 of the block's bytes with a single trailing newline:
  `cf00f2117ed17e4754695f75ca7b456d61b0d0bbfd57a0c520db79fa7cb20cfa`,
  computed with `shasum -a 256` on the generated file. Recomputed on
  2026-09-10 from this file's block (`sed` of the block's lines, then
  `shasum -a 256`), with the same result. Every row-1 observation's recorded
  configuration digest must equal it.
- **Archive.** §14.4's archive clause is written for a configuration outside
  the analysis root, which this is not. Its reason still applies: an
  assertion nobody else can reproduce is inadmissible, and these bytes are
  not in the upstream repository. This block is therefore their archive.
- **Expected findings.** Each row-1 target is expected to reach only some
  staging modules — an expectation, not a measurement — so each observation
  would record the rest as `unmatched_rules`. §4.6 makes that a non-fatal
  finding and §7.7 puts it in output. It is expected, not a
  misconfiguration.
- **What row 1 does not test.** Because every sibling is asserted, row 1 does
  not test §4.3.1's classification rule — see
  [Recorded gaps](#recorded-gaps-and-constraints).

### Row 2 — Consul: in-repo modules asserted first-party

~~**Undecided, and blocking row 2.**~~ *Settled 2026-09-10.*

**Decision carried by the owner's brief for this change, 2026-09-10.**
Consul's in-repo `replace` targets are asserted first-party on the same
grounds as row 1's staging modules: they are modules of the analysed
repository, the build takes their code from directories inside it, and
without an assertion they classify `local`. This file records the brief's
decision; it did not make it.

The root `go.mod` replaces five in-repo modules (lines 6–10) that it also
requires at versions (lines 51–55):

```text
github.com/hashicorp/consul/api             => ./api
github.com/hashicorp/consul/envoyextensions => ./envoyextensions
github.com/hashicorp/consul/proto-public    => ./proto-public
github.com/hashicorp/consul/sdk             => ./sdk
github.com/hashicorp/consul/troubleshoot    => ./troubleshoot
```

Each satisfies two of §4.3's rows. The default is `local`, because §4.3
orders `target > replace-local > version > workspace-member` and ADR-0002
decision 4 fixes the same order. No workspace is involved: Consul has no
`go.work`, and pre-run fact 5 requires none above `DIR`. The effect of
leaving them unasserted on the direct-root denominator would be row 1's.
This is the pre-registered configuration, in full:

```json
{
  "ownership": {
    "first_party": [
      "github.com/hashicorp/consul/api",
      "github.com/hashicorp/consul/envoyextensions",
      "github.com/hashicorp/consul/proto-public",
      "github.com/hashicorp/consul/sdk",
      "github.com/hashicorp/consul/troubleshoot"
    ]
  }
}
```

- **Provenance.** The five paths were read from `go.mod:6–10` at the pinned
  commit with `sed -n 6,10p go.mod`. The block was written to a scratch file,
  and its paths were compared with the first field of those five lines using
  `diff`, which reported no difference.
- **Schema.** The block has §4.6's shape: an `ownership` object holding a
  `first_party` array of patterns. Each pattern is an exact module path, the
  first of §4.6's two forms, with no `*`, and none is repeated. It parses as
  JSON (`python3 -m json.tool`). The parser that enforces the schema,
  `internal/ownership/config.go:322–375`, rejects unknown fields (`:337`),
  empty and malformed patterns (`:380–394`) and repeated patterns
  (`:360–369`). That code was read, not run on this block. That the tool
  accepts the block is an inference from reading it.
- **Exact module paths, deliberately, as for row 1.**
  `github.com/hashicorp/consul/*` would also claim any versioned module under
  that prefix that the build came to require, removing it from the external
  surface without anyone having asserted it (§4.1, §4.6).
- **Placement.** The file is placed at `DIR/consul/.depmag.json` at
  collection time, before the run. It is not committed to Consul and is not
  proposed upstream. With no workspace active, ADR-0001's candidate set is
  the root of each module owning a package matched by the target (§4.6,
  *Where the configuration lives*). Target `.` matches the root package,
  which `module github.com/hashicorp/consul` (`go.mod:1`) owns, so the one
  candidate is the repository root. The clone's root holds no
  `.depmag.json` at the pinned commit (`ls -a`).
- **Digest.** sha256 of the block's bytes with a single trailing newline:
  `e435818ac9f684f0d634f407f1f3fd158c99ea9c4ebd1ad680a0bf928264cf67`,
  computed with `shasum -a 256` on the scratch file above. Every row-2
  observation's recorded configuration digest must equal it.
- **Archive.** As for row 1: these bytes are not in the upstream repository,
  and this block is their archive.
- **What each rule excludes.** Each asserted module's default is `local`, not
  `external`, so each rule is expected to exclude zero packages from the
  external surface (§4.6, *What an assertion excluded*; ADR-0002 decision 8).
  The assertion moves the modules from the `local` bucket to first-party,
  which is what changes the direct-root denominator. Stated from the rules,
  not measured.
- **Expected findings.** Target `.` may not reach all five modules — an
  expectation, not a measurement. A rule matching nothing in the target's
  graph is recorded as `unmatched_rules` and is not fatal (§4.6; ADR-0002
  decision 2).
- **What row 2 does not test.** As for row 1, every in-repo sibling is
  asserted, so row 2 does not test §4.3's `replace-local` default either.

**Discrepancy with the brief.** The brief for this change named the in-repo
modules to assert as `envoyextensions`, `proto-public`, `troubleshoot`,
`testing/deployer` and `internal/tools`. The replace directives at
`go.mod:6–10` name `api`, `envoyextensions`, `proto-public`, `sdk` and
`troubleshoot`. So the brief omitted `api` and `sdk`, and named two that are
not replace targets:

- `testing/deployer` is a nested module, `module
  github.com/hashicorp/consul/testing/deployer` (`testing/deployer/go.mod:1`);
- `internal/tools` holds two nested modules,
  `github.com/hashicorp/consul/internal/tools/proto-gen-rpc-glue` and
  `github.com/hashicorp/consul/internal/tools/protoc-gen-consul-rate-limit`
  (line 1 of each `go.mod`), plus the two `e2e` modules beneath the first.

The root `go.mod` neither replaces nor requires any of these:
`grep -n 'hashicorp/consul/' go.mod` returns only lines 6–10 and 51–55. The
registered list follows the directives, not the brief.

**Confirmed by the owner, 2026-09-10: `api` and `sdk` are kept.** The owner's
list came from a directory listing. The replace directives in `go.mod` are
the right source, and the registration registers what `go.mod` names.

**Why no non-replaced nested module is listed.** Neither §4.6 nor ADR-0001 or
ADR-0002 requires a configuration to name a module outside the analysed
graph. ADR-0002 decision 1 validates against the target-scoped graph and
declines to judge rules against *"a repository-wide module set"*. With no
workspace active, a module the main module neither requires nor replaces
cannot supply a package to the build — the Go command's module rule, not
measured here. So none of Consul's nine non-replaced nested modules can
appear in a row-2 observation. They are `testing/deployer`, `test-integ`,
`internal/tools/proto-gen-rpc-glue` and the two `e2e` modules beneath it,
`internal/tools/protoc-gen-consul-rate-limit`, and three under
`test/integration/`. Listing any of them would only add an
`unmatched_rules` finding.

### Rows 3–5: no configuration registered

No configuration is registered for rows 3, 4 and 5. None of their root
`go.mod` files carries a filesystem `replace`, and rows 4 and 5 have no
`go.work`, so no `local` module is expected there. That is an inference from
§4.3, not a measurement.

Row 3's `go.work` also `use`s four other modules (listed under
[row 3](#row-3--prometheus-b)). The registered context leaves `GOWORK` unset,
so the workspace is active, and each member would classify `local` by §4.3's
`workspace-member` default if a registered target reached it. The root
`go.mod` requires none of them; this finds nothing:

```sh
grep -nE 'github.com/prometheus/prometheus/|^[[:space:]]*compliance[[:space:]]' go.mod
```

No root-module `.go` file imports one either (see
[row 3](#row-3--prometheus-b)). Whether a registered target reaches a member
through a dependency is an analysis result, and this file does not claim it.

**Decided by the owner, 2026-09-10: no configuration for row 3.** Besides
`.`, `go.work` lists four members: `./compliance`,
`./documentation/examples/remote_storage`, `./internal/tools` and
`./web/ui/mantine-ui/src/promql/tools` (`go.work:5–8`). The owner's reason:
they are examples, web tooling and compliance harnesses, none owning a
registered target, so §4.3 leaves them `local` correctly; if that makes
attribution incomplete on any target, that is a finding to report, not a
reason to assert around it. Row 3's ownership configuration is settled as
none.

**A row-3 target whose attribution is incomplete is excluded from the
statistic and reported as a finding.** The specification already settles
it. §14.1 excludes targets with `ownership_complete == false` *"from the
statistic rather than contributing ambiguous retentions"*
(`spec/depmag_spec.md:3085–3087`), and §14.4 says a target whose
attribution is incomplete is *"never partially counted"* (`:3276–3277`).
This holds for every row, not row 3 alone; see the uniform rule under
[Before collection](#before-collection). *Recorded 2026-09-10, attributed
to the owner:* the
decision above was written down incompletely, not wrongly. The
specification supplies the resolution; this is not a new owner decision.

**The trigger is any `local` module in an observation of rows 3–5** — the
§4.4 bucket non-empty — not `ownership_complete == false`. For rows 4 and 5
it is not expected to fire. The two differ, and the first does not imply the
second. A reached member can sit beside a direct root that also reaches the
same external packages. Attribution is then complete while `S_X^local` is
non-empty (§4.8), and §14.1 still has a retention via a local module to
separate out. Such a `local` module is recorded as a finding. No row adds a
configuration in response to it: only the registered configuration counts
for an observation, and a target whose attribution is incomplete is
excluded and reported (see the uniform rule under
[Before collection](#before-collection)).

## Recorded gaps and constraints

~~**No `go.work` repository is in this set.** Workspace geometry therefore
stays **fixture-only** and is not exercised by the pilot.~~

*Corrected 2026-09-10: the claim was false.* Kubernetes and Prometheus both
carry a `go.work` at the pinned commits (`test -f go.work`, owner's shape
check), and in both the repository root is itself a `use`d module. Run from
either root with `GOWORK` unset, the analysis has a workspace active: the Go
command takes the nearest `go.work`, which is the repository's own. Pre-run
fact 5 registers `GOWORK` unset.

**The pilot therefore exercises workspace-active collection on real
repositories:**

- an analysis root at a `go.work` directory, in rows 1 and 3;
- `vendorPresent`'s workspace branch in row 1
  (`internal/collect/collect.go:718–719` at `dc42f22`);
- configuration discovery collapsing the workspace and module candidates to
  one file, in row 1.

That is what the code paths are expected to be, read from the code and the
clones; it is not measured.

**It does not exercise §4.3.1's classification rule in a way that could
fail.** Row 1 asserts every sibling first-party. An admitted assertion sets
`decided_by: assertion` whatever the default class was
(`internal/ownership/classify.go:230–237` at `43ac07a`). `excluded_by_rule` is zero for a
module whose default is `local` or first-party alike (§4.6). So a
`Main`-anchored classifier — the one §4.3.1 forbids — would produce the same
row-1 records.

~~If fact 5 registers `GOWORK=off` instead, none of the three is
exercised.~~ *Superseded 2026-09-10:* fact 5 registers `GOWORK` unset.

**Still fixture-only:**

- the `local`-sibling case, unless a row-3 target reaches a workspace member;
- a pure workspace root;
- a single target spanning more than one workspace module;
- the workspace half of ADR-0003's rule 1, the rejection of `work`.

If the confirmatory corpus is meant to cover those, that is a selection
constraint on the twenty.

This also means defect **D2** — the tool cannot run from a pure workspace
root, `go mod edit -json` requiring a `go.mod` — does not block the pilot.
The original reason given, that the set had *no workspace repository*, is
void. The conclusion holds for a different reason. D2 needs a *pure*
workspace root, and both workspace repositories have a root `go.mod`, read
from the clones. D2 would still block any pure-workspace repository added
later.

**Offline execution needs a primed module cache.** §9.2 puts the default path
under `GOPROXY=off`, `GONOPROXY=none`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, and
a missing module then fails with a diagnostic rather than downloading. For
any repository that does not vendor, the cache must be primed: a network step
performed **before** the measured run and outside it. The priming must be
recorded, because a run that silently downloaded would violate the offline
contract the observation claims to have been made under. A vendored
repository needs no priming. Four of the five do not vendor — see
[Pre-run facts to establish](#pre-run-facts-to-establish).

**Pilot repositories and the confirmatory corpus.** §14.2 clause 4 requires
pilot repositories to be *excluded* from the confirmatory corpus or
*explicitly declared as development-set carry-overs and reported
separately*. The choice had to be made before measuring. It was recorded here
as undecided until:

**Owner decision, 2026-09-10: the five are development-set carry-overs.**
They are not excluded from the confirmatory twenty. Any of them selected into
the twenty is reported separately from the rest, as clause 4 requires.

*Reversed by the owner, 2026-09-25: the five are excluded from the
confirmatory corpus*, clause 4's first option. The decision above is kept as
it was made, so that the record shows both answers and their order. The
reversal and its reason are recorded in `docs/decisions/PENDING-DECISIONS.md`
under O2.

**One monorepo must not dominate.** §14.4 requires it and §14.2's
pooled-versus-median reporting is what exposes it. Kubernetes is far larger
than the other four; the per-repository and median rates are the figures that
stay honest if it dominates the pooled one, and pooled and median disagreeing
is itself a finding.

## Pre-run facts to establish

Each is settled before the measured run, not inferred from it.

1. **Kubernetes vendors *and* has a `go.work`. Settled 2026-09-10.**
   `head -n 1 vendor/modules.txt` in the clone prints `## workspace`, the
   marker `go work vendor` writes, so the tree is a workspace vendor tree.
   `go.work` is at the root (`test -f go.work`).
   - **Under the registered context** (fact 5, `GOWORK` unset) the workspace
     is active. `vendorPresent` (`internal/collect/collect.go:716` at `dc42f22`) then
     reports vendor mode because the marker is present (`:718–719` at `dc42f22`), and
     `resolveMode` (`internal/buildctx/buildctx.go:224–226` at `dc42f22`) selects
     `-mod=vendor`. Row 1 is analysed against the vendor tree the project
     ships. That is read from the code and the file, not run. That row 1
     then needs no module-cache priming is an inference: vendor mode reads
     dependencies from `vendor/`.
   - **Under `GOWORK=off`, which is not registered,** `vendorPresent` reports
     vendor mode because the file exists (`internal/collect/collect.go:721–722` at `dc42f22`), and the Go command is
     expected to refuse it. In a scratch workspace of the same shape — a root
     `go.mod` replacing a module that `go.work` also `use`s, vendored by
     `go work vendor` — `GOWORK=off go list -mod=vendor ./cmd` failed on
     go1.26.3 with `inconsistent vendoring … is replaced in go.mod, but not
     marked as replaced in vendor/modules.txt`. The same `go list` with the
     workspace active succeeded. In the same scratch tree,
     `GOWORK=off go list` with no `-mod` flag succeeded, resolving the
     replaced module from its directory rather than from `vendor/`. So the
     refusal comes from the tool's choice of mode, not the Go command's.
     Kubernetes has 33 such replaces. That it fails the same way is an
     inference; it was not run against Kubernetes. The divergence is filed
     as **D16** in `DEFECTS.md`.
   - **An ordinary module vendor tree,** with or without a workspace, does
     not arise: the tree carries the marker.
2. **Four repositories need their module caches primed.** Consul,
   Prometheus, cli and grpc-go have no `vendor/modules.txt` (owner's shape
   check). Each cache is primed by a network step before the measured run
   and recorded: what was run, when, and against which `GOPROXY`. Fact 1
   settled on vendor mode for Kubernetes, so it is not expected to join them
   (an inference; see fact 1).
3. **The toolchain. Confirmed by the owner, 2026-09-10: go1.27.1 with
   `GOTOOLCHAIN=local`.** The directives read from the clones are:

   | Repository | Declares | Where |
   |---|---|---|
   | Kubernetes | `go 1.27.0` | `go.mod`, `go.work` |
   | Consul | `go 1.26.7` | `go.mod` |
   | Prometheus | `go 1.26.0` | `go.mod`, `go.work` |
   | cli | `go 1.26.0`, `toolchain go1.26.8` | `go.mod` |
   | grpc-go | `go 1.25.0` | `go.mod` |

   Prometheus' four other workspace members each declare `go 1.26.0` and no
   `toolchain` line (`grep -E '^(go|toolchain) '` on each member's `go.mod`),
   so the active workspace adds no newer requirement for row 3.

   ~~`go version` on the machine that recorded this file reports `go1.26.3`.~~
   *Corrected 2026-09-10: no longer true.* Measured on the collection
   machine, from a scratch directory outside the pilot repositories:

   ```text
   which -a go            one go on PATH, Homebrew's
   go version             go version go1.27.1 darwin/arm64
   go env GOVERSION       go1.27.1
   go env GOTOOLCHAIN     auto
   ```

   Homebrew's Cellar directory for `go` holds only `1.27.1` (`ls`). No
   go1.26.3 was found: not on `PATH`, not in the Cellar, and not at
   `/usr/local/go`, `/usr/local/bin/go` or `~/sdk` (`test -e`). The code
   reviewer of `dc42f228` found the same and
   reports, from Homebrew's install receipt, that go1.27.1 was installed on
   request on 2026-09-10. This file has not re-read that receipt.

   - **Registered: go1.27.1 for all five rows, run with `GOTOOLCHAIN=local`.**
     It records what the collection machine has, and the owner confirmed it
     on 2026-09-10. The host's `auto` does not
     govern collection. On its default path `depmag` appends
     `GOTOOLCHAIN=local` to the environment of every Go command it runs
     (`internal/gotool/gotool.go:36–41`, applied at `:45–50` unless
     `--allow-download` is given). The only process `depmag` starts is at
     `gotool.go:145`, in `Runner.run`, which passes `r.Environ` (`:147`).
     The only `Runner` is built by `NewRunner`
     (`internal/collect/collect.go:189` at `597ada1`). Both come from grepping the
     non-test code of `cmd/` and `internal/` for `exec.Command` and for
     `Runner` construction. That is read from the code, not run.
   - **No toolchain installation remains.** Under `GOTOOLCHAIN=local` the Go
     command refuses a module whose `go` line exceeds the running toolchain.
     go1.27.1 is at least every `go` line above, the highest being
     Kubernetes' `go 1.27.0`, so no row is expected to be refused. That is
     the documented toolchain rule, not measured against the repositories.
     cli's `toolchain go1.26.8` names an older toolchain than the one
     running, and `GOTOOLCHAIN=local` does not act on it (inference).
   - **One toolchain across rows.** If any row ends up collected on a
     different toolchain — for instance because the machine's Go changes
     before collection — the difference is registered here as accepted
     before that row is collected, not discovered in the records. Every
     observation's `effective_context.toolchain` states which Go ran it, and
     reads `go1.27.1` unless such a registration exists.
   - **Scratch observations on another toolchain.** The scratch runs cited
     in fact 1, in fact 5 and in `DEFECTS.md` D16 were made on go1.26.3,
     which collection will not use. They are not re-run here. Whether
     go1.27.1 behaves the same in those shapes is not established.
4. **`util/fuzzing/corpus_gen` under the registered tag set** — `tags=[]`,
   as the owner decided on 2026-09-10 (pre-run fact 5). Confirm with
   `go list` that it is not buildable under `tags=[]`, per
   [row 3](#row-3--prometheus-b).
5. **The effective build context. Registered 2026-09-10**, by the owner's
   brief for this change, for all five rows alike, so that the observations
   are comparable (§2.2.2). §2.2 makes each of these part of what a result
   is, and §14.4 records them.

   | Input | Registered | How it is given |
   |---|---|---|
   | GOOS | `linux` | `--goos=linux` |
   | GOARCH | `amd64` | `--goarch=amd64` |
   | CGO_ENABLED | `0` | `--cgo=0` |
   | build tags | none, `tags=[]` | `--tags` not given, and no `-tags` in effective `GOFLAGS` |
   | test policy | `exclude` | `--tests=exclude` |
   | workspace | `GOWORK` unset | absent from the environment |
   | module mode | detected (§9.3) | `GOFLAGS` carries no `-mod` |
   | modfile, overlay | none | no `-modfile` or `-overlay` in effective `GOFLAGS` |
   | toolchain | `go1.27.1`, `GOTOOLCHAIN=local` | fact 3; `depmag` sets `GOTOOLCHAIN=local` |

   - **Flag spelling.** §6.1 lists `--goos`, `--goarch`, `--tags`, `--cgo`
     and `--tests` with `exclude | include | only`. `cmd/depmag/main.go:92–96`
     defines the same five, and gives `--cgo` as *"CGO_ENABLED (0 or 1)"*.
   - **Module mode.** With no `-mod` in `GOFLAGS`, `resolveMode`
     (`internal/buildctx/buildctx.go:223–229` at `dc42f22`) takes the mode from vendor
     detection. Row 1 is therefore expected in vendor mode (fact 1), and
     rows 2–5, which have no `vendor/modules.txt`, in readonly mode. That
     expectation is read from the code, not measured.
   - **Why `GOWORK` is unset and not `off`.** Kubernetes' vendor tree was
     written by `go work vendor` (fact 1). Under `GOWORK=off`,
     `vendorPresent` takes its plain file-exists branch
     (`internal/collect/collect.go:721–722` at `dc42f22`) and the tool forces
     `-mod=vendor` on a tree that module-mode Go does not read — the scratch
     refusal in fact 1, filed as D16. Left unset, the Go command finds the
     repository's own `go.work`, the workspace stays active, `vendorPresent`
     reads the marker (`:718–719`) and the vendor tree stays in use. It is
     also how Kubernetes builds itself: `hack/lib/golang.sh:623–625` reads
     *"Turn on modules and workspaces (both are default-on)"* and then
     `unset GOWORK`.
   - **Consequence for rows 1 and 3.** Both run with a workspace active, and
     §2.2 records the workspace and its module set as graph-affecting. Rows
     1 and 3 are expected to record `workspace: true`, and rows 2, 4 and 5
     `workspace: false`. The difference comes from the repositories, not
     from the registered setting. The row-3 bullet under
     [row 3](#row-3--prometheus-b) and
     [Rows 3–5](#rows-35-no-configuration-registered) are written for the
     active workspace.
   - **Condition for every row: no `go.work` above `DIR`.** With `GOWORK`
     unset, a `go.work` above `DIR` is picked up. Two scratch layouts, on
     go1.26.3:
     - an outer `go.work` that does not `use` the module: `go list .` failed
       with *"current directory is contained in a module that is not one of
       the workspace modules listed in go.work"*;
     - an outer `go.work` that `use`s the module: `go list .` succeeded, and
       the run would proceed silently with a workspace active.

     Rows 1 and 3 are not affected. In a scratch layout, `go env GOWORK` from
     a module with its own `go.work` beneath an outer one returned its own.
     Rows 2, 4 and 5 are affected. The author earlier recommended
     registering `GOWORK=off` for those three rows, since under the first
     outer `go.work` `GOWORK=off go list .` succeeded. The brief registers
     unset for all five instead, so the condition becomes a check. On
     2026-09-10, `test -e go.work` found none in the directory holding the
     owner's clones or in any of its ancestors. The check is repeated on
     whatever `DIR` collection uses, and recorded.
   - **Condition for every row: effective `GOFLAGS` carries no `-tags`,
     `-mod`, `-modfile` or `-overlay`.** §2.2.1 names all four as
     graph-affecting settings `GOFLAGS` may carry. `depmag` reads the
     effective `GOFLAGS` from `go env -json`, which includes values persisted
     with `go env -w` (`internal/gotool/gotool.go:175–179` at `c362739`), and passes it to
     the build context (`internal/collect/collect.go:210` at `c362739`). `parseGoflags`
     (`internal/buildctx/buildctx.go:267` at `c362739`) extracts those four (`:278` at `c362739`).
     With `--tags` not given, `resolveTags` (`:200–205` at `c362739`) records the tags
     `GOFLAGS` carries, so a persisted `-tags=…` would record non-empty tags
     without any flag. A `-mod` would replace vendor detection (`:156`,
     `:223–239`). A `-modfile` or `-overlay` would be recorded by identity
     (`:164–169`) and change the graph. That is read from the code, not run.
     Measured on 2026-09-10 from a scratch directory outside the pilot
     repositories:

     ```text
     go env GOFLAGS         (empty line)
     echo "${GOFLAGS-unset}"  unset in the shell
     ls "$(go env GOENV)"   No such file or directory
     ```

     So nothing is persisted with `go env -w`. The Go command takes `GOFLAGS`
     from the environment and from that file, not from the working
     directory, so the value inside the clones is expected to be the same.
     That is an inference from its documented behaviour. The check is
     repeated before collection, the same way as the `go.work` check, and
     recorded.
   - **Where the registered context differs from the projects' own release
     builds.** This is an observation, not a change to the registration.
     `CGO_ENABLED=0` agrees with them. Kubernetes lists `kube-apiserver`,
     `kube-scheduler` and `kubelet` in `KUBE_STATIC_BINARIES`
     (`hack/lib/golang.sh:326`, `:328`, `:334`) and builds those with
     `CGO_ENABLED=0` (`:851`) unless `KUBE_CGO_OVERRIDES` names them
     (`:348–352`). cli's Linux release build sets `CGO_ENABLED=0`
     (`.goreleaser.yml:38`), and so does Consul's release build
     (`.github/workflows/build.yml:142`). Row by row, the empty tag
     set agrees with cli's release build, and with Consul's as far as its
     workflow text shows. It does not agree with Kubernetes' or Prometheus'.
     grpc-go's only release-triggered workflow builds a separate module and
     passes no tags.
     - **Kubernetes.** *Corrected 2026-09-10:* this comparison, from
       `dc42f22` on, left Kubernetes out, which implied its release build
       agreed with `tags=[]`. It does not. `build/release.sh:35` runs
       `make cross`. The root `Makefile` is a symlink to
       `build/root/Makefile` (`ls -l`), whose `cross` target runs
       `hack/make-rules/cross.sh` (`:474–475`). That runs `make all` for the
       server and node targets (`cross.sh:30`, `:32`), and `all` runs
       `hack/make-rules/build.sh` (`build/root/Makefile:97`), which calls
       `kube::golang::build_binaries` (`build.sh:28`; `golang.sh:924`).
       There `hack/lib/golang.sh:954` sets
       `gotags="selinux,notest${grpcnotrace},…"`, appending any tags
       `GOFLAGS` carries. `:942` and `:949–950` set `grpcnotrace` to
       `,grpcnotrace` unless `DBG=1`. The static branch that builds the three
       registered targets passes `-tags="${gotags:-}"` (`:849`) beside the
       `CGO_ENABLED=0` cited above (`:851`). So a release build with `DBG`
       unset and no tags in `GOFLAGS` uses `selinux`, `notest` and
       `grpcnotrace`. Two inferences sit in that. One is that `DBG` is unset
       for a release build; `build/release.sh` was not traced for it. The
       other is that `gotags`, set in `build_binaries`, reaches
       `build_binaries_for_platform` (`:816`, called at `:1003` and `:1023`)
       by the shell's dynamic scoping. Every non-coverage build `golang.sh`
       makes passes `selinux` and `notest`, whatever `DBG` is (`:954`,
       through `-tags` at `:849` and `:859`). A coverage build does not. With
       `KUBE_BUILD_WITH_COVERAGE` set, an instrumented package is built with
       `go test -c … "${build_args[@]}" -tags coverage` (`:783`,
       `:792–797`), and `build_args` already holds `-tags="${gotags:-}"`
       (`:849`, `:859`). The Go command's `-tags` replaces earlier values
       rather than appending to them. `tagsFlag.Set` starts from
       `*v = []string{}` (`src/cmd/go/internal/work/build.go:379–393` in
       go1.27.1's source, read, not run). All three registered targets are
       instrumented (`KUBE_COVERAGE_INSTRUMENTED_PACKAGES`, `:340–346`), so a
       coverage build gives them the `coverage` tag only.
     - **The Kubernetes tags change the graph.** Row 1 is analysed against
       its vendor tree (fact 1).
       `vendor/google.golang.org/grpc/trace_withtrace.go:1` reads
       `//go:build !grpcnotrace` and the file imports
       `golang.org/x/net/trace` (`:26`). `trace_notrace.go:1` reads
       `//go:build grpcnotrace`. Three files under
       `staging/src/k8s.io/apimachinery` begin `//go:build !notest`:
       `pkg/apis/meta/v1/time_fuzz.go`, `pkg/apis/meta/v1/micro_time_fuzz.go`
       and `pkg/util/intstr/instr_fuzz.go`. Each imports
       `sigs.k8s.io/randfill`: `time_fuzz.go:25`, `micro_time_fuzz.go:25`
       and `instr_fuzz.go:22`. Under `tags=[]` these files are in the
       build, and under the
       release tags they are not. The effect of `selinux` was not read.
       Whether a row-1 target reaches these packages is an analysis result,
       and this file does not claim it.
     - **Consul.** *Corrected 2026-09-10:* the previous text took the
       Makefile's targets for the release build. The release archive this
       file cites as §14.3 A evidence (`build.yml:362`) is built by the
       "Go Build" step of the workflow's `build` job. Its instructions are
       `go build -ldflags="$GOLDFLAGS" -o "$BIN_PATH" -trimpath -buildvcs=false`
       (`:155`), and its environment sets `PRODUCT_VERSION`,
       `PRERELEASE_VERSION`, `CGO_ENABLED: "0"` and `GOLDFLAGS`
       (`:140–143`). `grep -n -i 'GOFLAGS\|GOTAGS\|-tags'` on `build.yml`
       finds nothing, and `.release/ci.hcl:22–26` only dispatches to a
       `build` workflow in `crt-workflows-common`. So the release binary is
       built with no tags as far as the workflow text shows. The step runs
       through `hashicorp/actions-go-build` v1.1.1 (`:144`), whose
       internals were not read. That it adds no tags rests on the workflow
       text only. The Makefile's `dev-build` and `linux` targets are
       developer builds. They use `-tags "$(GOTAGS)"` with
       `GOTAGS ?= hashicorpmetrics` (`Makefile:29`, `:173`, `:233`).
     - **The Consul tag changes the graph.** Consul requires
       `github.com/hashicorp/go-metrics v0.6.0` (`go.mod:65`) and
       `github.com/armon/go-metrics v0.4.1 // indirect` (`:157`). In
       go-metrics v0.6.0, `compat/armon.go:4` reads
       `//go:build armonmetrics || ignore || !hashicorpmetrics` and the file
       imports `github.com/armon/go-metrics` (`:14`). `compat/hashicorp.go:4`
       reads `//go:build hashicorpmetrics` and the file imports
       `github.com/hashicorp/go-metrics` (`:14`). Those were read from the
       local module cache's copy of that version, not checked against
       Consul's `go.sum`. Under `tags=[]` the compat package therefore
       imports armon's go-metrics, and under `hashicorpmetrics` it imports
       hashicorp's. Whether a row-2 target reaches the compat package is an
       analysis result, and this file does not claim it.
     - **Prometheus.** Its release build adds `netgo` and `builtinassets`
       (`.promu.yml:13–16`), so row 3 is registered against a tag set other
       than its released binaries'. Whether that changes reachability is an
       analysis result, and this file does not claim it either way.
     - **cli.** `.goreleaser.yml` sets no tags. `grep -n -i 'tags'` on it
       finds nothing. `grep -n -i 'tags\|flags\|CGO'` matches only the three
       builds' `ldflags:` lines (`:31`, `:45`, `:60`) and the Linux build's
       `CGO_ENABLED=0` (`:38`). So cli's
       release build agrees with `tags=[]`, as far as the release
       configuration's text shows.
     - **grpc-go.** *Corrected 2026-09-10:* this bullet said grpc-go has no
       release binary. Its one release build, of `cmd/protoc-gen-go-grpc`, is
       a separate module outside `./...`, and runs `go build -trimpath` with
       no `-tags` (`.github/workflows/release.yml:44–50`; see
       [Evidence for row 5](#evidence-for-row-5--grpc-go)).
       `grep -rn -e '-tags' .github scripts Makefile` finds nothing.
       *Corrected 2026-09-10:* the text of `87d2e382` concluded from that
       grep that grpc-go's build files pass no `-tags` at all. Four
       Dockerfiles do, each with `go build -tags osusergo,netgo .`:
       `interop/xds/server/Dockerfile:27`, `interop/xds/client/Dockerfile:27`,
       `examples/features/csm_observability/server/Dockerfile:27` and
       `examples/features/csm_observability/client/Dockerfile:28`
       (`grep -rn -e '-tags' --include='Dockerfile*'`). All four build
       separate modules outside `./...`: `interop/xds` (`interop/xds/go.mod:1`)
       and `examples` (`examples/go.mod:1`). The two xds images are test
       apps. `test/kokoro/psm-interop-build-go.sh` "Builds test app Docker
       images and pushes them to GCR" (`:18`) from those two Dockerfiles
       (`:31–33`). `grep -rn csm_observability` over `.github`, `test/kokoro`
       and `scripts` finds nothing. That the two example images are examples
       and not releases rests on their location under `examples/`, an
       inference. The fifth Dockerfile, `interop/observability/Dockerfile`,
       builds its own module with no tags (`:26–27`). The root
       module carries the same switch as row 1. `trace_withtrace.go:1` reads
       `//go:build !grpcnotrace`, and the file imports
       `golang.org/x/net/trace` (`:26`). `tags=[]` leaves the switch at its
       default, with trace support in the build.

     **Decided by the owner, 2026-09-10: `tags=[]` for all five rows,
     uniform.** Kubernetes' release uses `selinux,notest,grpcnotrace`,
     Prometheus' uses `netgo,builtinassets`, and Consul's release uses none
     while its CI uses `hashicorpmetrics`. The registered context
     deliberately matches none of them. The owner's reason: three different
     tag sets would make the five results incomparable under §2.2.2, making
     the pooled rate meaningless, and no tag choice matches an arbitrary
     user's build anyway.

     **Stated limitation.** Each observation describes the graph under
     `tags=[]`. For rows 1 and 3 that graph may differ from the graph of the
     project's release build, and for row 2 from the graph of its builds
     that use `hashicorpmetrics`; the tag-dependent files are named above.
     Whether it does, for a given target, is an analysis result.

## Before collection

*Replaces the section "Blocked on", removed 2026-09-10.* That section said
the pilot could not run until ADR-0003 was implemented, not merely accepted.

- **Implemented at:** `fe0e850` ("Implement the matched-package seed and the
  anchored-target rules", dated 2026-09-04). Its review findings were closed
  at `fc3909f`.
- **Checked by:** both commits are ancestors of this branch
  (`git merge-base --is-ancestor`).
- **In the code:** `matched_packages` is produced by
  `internal/collect/collect.go`.

**Settled by the update of 2026-09-10:**

- the effective build context, registered in pre-run fact 5;
- the toolchain, go1.27.1 with `GOTOOLCHAIN=local`, confirmed by the owner
  (pre-run fact 3);
- Kubernetes' vendor tree, settled in pre-run fact 1, so row 1 is expected
  to need no cache priming (an inference);
- Consul's ownership configuration, registered in
  [row 2](#row-2--consul-in-repo-modules-asserted-first-party); it no longer
  blocks row 2;
- the named selection evidence per target, recorded in
  [Selection evidence](#selection-evidence).

**What still stands between this file and collection:**

- **this update** landing on `main`;
- **cache priming** for rows 2–5, per pre-run fact 2, recorded;
- **the no-`go.work`-above-`DIR` check** on the directory collection uses,
  per pre-run fact 5, recorded;
- **the `GOFLAGS` check**, per pre-run fact 5: effective `go env GOFLAGS`
  carries no `-tags`, `-mod`, `-modfile` or `-overlay`, recorded;
- **`scripts/clone-pilot.sh`**, if it makes the collection clones, has not
  fetched a SHA from GitHub yet (see [Pinned commits](#pinned-commits));
- at collection time, before any target is analysed, **pre-run fact 4**.

**Owner decisions, 2026-09-10.** Each question this file left open was
decided by the owner on 2026-09-10, before collection. Each decision, with
the owner's reason, is recorded where it applies:

- **Toolchain:** confirmed, go1.27.1 with `GOTOOLCHAIN=local` (pre-run
  fact 3).
- **Row 1's target list:** keep the three (see
  [Evidence for row 1](#evidence-for-row-1--kubernetes)).
- **The tag set:** `tags=[]` for all five rows, uniform, with the
  divergence from the projects' own builds stated as a limitation (pre-run
  fact 5).
- **Row 3's workspace members:** no configuration (see
  [Rows 3–5](#rows-35-no-configuration-registered)).
- **Row 5's class:** class C stands (see
  [Evidence for row 5](#evidence-for-row-5--grpc-go)).
- **Consul's `api` and `sdk`:** kept (see
  [row 2](#row-2--consul-in-repo-modules-asserted-first-party)).

`ownership_complete == true` is required for confirmatory admission (§14.4)
and should be recorded for the pilot too.

**Uniform rule for all five rows. Settled by the owner, 2026-09-10.** Only
the registered configuration counts for an observation. Any target whose
attribution comes back incomplete is excluded and reported. No row may add a
configuration after measuring. This follows from what is already written
and is nothing new:

1. §14.2 clause 2 settles ownership configuration *"per repository before
   measuring"* (`spec/depmag_spec.md:3104`);
2. this file's digest rule requires every row-1 and row-2 observation's
   recorded configuration digest to equal the registered one (`:728–729`,
   `:812–813`);
3. §14.1 excludes targets with `ownership_complete == false` *"from the
   statistic rather than contributing ambiguous retentions"*
   (`spec/depmag_spec.md:3085–3087`), and §14.4 says a target whose
   attribution is incomplete is *"never partially counted"* (`:3276–3277`).

A configuration added after measuring contradicts all three, whichever row
it is added to. Rows 3, 4 and 5 have no registered configuration, so for
them the registered configuration is none.

## Per-observation record

One observation per target (§14.4), carrying at minimum: `repository`,
`repository_kind`, pinned commit, `target`, `target_kind`, `selection_basis`,
`ownership_assertions`, `ownership_complete`, the full `effective_context`
including `module_mode` and `toolchain`, `external_packages`,
`external_modules`, `direct_roots`, and per direct root `REACH`, `LOST`,
`SHARED`, affected modules, fully removed modules and owner sets.

Raw facts are recorded separately from interpretation.
