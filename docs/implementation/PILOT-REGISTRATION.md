# Pilot pre-registration (§14.2, §14.3)

**Development set. Not cited as evidence.** This file fixes the pilot's
repositories, classes and targets *before* any collection, which is the whole
point of §14.3: selecting targets after seeing results is the bias the
protocol exists to prevent.

**Status: shape-verified, not yet collectable.** The repository shapes the
class assignments depended on were measured on 2026-09-10 and are recorded in
[Shape verification](#shape-verification). Every class is now resolved, and
row 3's target list is corrected. No analysis has been run: nothing in this
file was produced by running `depmag` or `go list` against the pilot
repositories. The `go list` and `go env` outputs cited in pre-run facts 1 and
5 come from scratch directories built to reproduce a shape. What still stands between this
file and collection is listed in [Before collection](#before-collection).

Resolves the first half of O2 in `docs/decisions/PENDING-DECISIONS.md`. The
twenty confirmatory repositories remain unchosen.

## Registered targets

Five repositories, chosen to cover all four §14.3 classes.

| # | Repository | Class | Targets | Selection basis | Class resolution |
|---|---|---|---|---|---|
| 1 | `kubernetes/kubernetes` | D — monorepo / workspace | `./cmd/kube-apiserver`, `./cmd/kubelet`, `./cmd/kube-scheduler` | documented control-plane and node components; three of the release binaries | confirmed; targets unchanged |
| 2 | `hashicorp/consul` | A — one clear primary executable | `.` — the root package, the `consul` binary | single documented primary binary | resolved by the owner; §14.3 A evidence outstanding — see [row 2](#row-2--consul-a) |
| 3 | `prometheus/prometheus` | B — multiple binaries | `./cmd/prometheus`, `./cmd/promtool`, `./documentation/examples/custom-sd/adapter-usage`, `./promql/promqltest/cmd/migrate`; **primary:** `./cmd/prometheus`, `./cmd/promtool` | §14.3 B: every buildable `main` package, scoped by this registration to the root module; primaries where documentation designates them | confirmed; **target list corrected from 2 to 4** — see [row 3](#row-3--prometheus-b) |
| 4 | `cli/cli` | A — one clear primary executable | `./cmd/gh` | documented primary binary, the released artifact | resolved by the owner; §14.3 A evidence outstanding — see [row 4](#row-4--cli-a) |
| 5 | `grpc/grpc-go` | C — library | `./...`, labelled `library_aggregate` | no primary binary; the module is consumed as a library | confirmed — see [row 5](#row-5--grpc-go-c) |

Targets are written as the patterns given from the repository root, which is
what §14.4's `target` field records. The first registration wrote directory
names such as `cmd/gh`; as a `go list` pattern, a bare `cmd/…` names the
toolchain's own `cmd` tree. The packages are the same, and only the spelling
changed.

As first registered, the table marked rows 2–5 *provisional* (its status line
said three). Row 3 listed only `cmd/prometheus` and `cmd/promtool`. The
sentence introducing the table said the target list was *"fixed either way"*.
The shape check made that sentence false for row 3: §14.3 B requires *all*
buildable `main` packages, and the root module, to which this registration
scopes it, holds four. The correction was
made before any measurement. §14.3 says nothing about corrections; this file
treats a correction made before measuring as part of the registration, and
one made after as an amendment reported as such.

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
precedence over A and B is registered here, and §14.3 states none. Rows 1
and 5 rest on their registrations as the owner confirmed them. What
separates row 1 from row 3 on the recorded facts is stated under
[row 3](#row-3--prometheus-b). It is a fact about those two repositories, not
a rule. Classifying the confirmatory twenty will need one.

§14.3 does not spell this criterion out. It is recorded here as the reading
the pilot is registered under, so that it can be disputed before measurement
rather than after. The documentation establishing what each repository ships
is part of the selection evidence still outstanding. §14.5's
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
  clones with `git rev-parse HEAD` and `git remote get-url origin`.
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
2. **Buildable `main` package count**, with paths. Decides the target list
   of a class-B repository; see [How A and B were decided](#how-a-and-b-were-decided).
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
  `grep -rlE '^package main([[:space:]]|$)'` Consul has **13** directories, not
  14. The same stricter grep leaves the other four counts unchanged.
- a directory is counted whatever its build constraints; row 3's
  `util/fuzzing/corpus_gen` is the case that matters.

The following were established during this update by reading the same clones
— `find`, `grep` and `head` on files, no `go` or `depmag` command:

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

Resolved by the owner. The shape facts below are consistent with A; the §14.3
A evidence of what Consul ships is outstanding.

- **What it ships:** the root package `.` is the `consul` binary.
- **The other `main` directories:** twelve of the 13 are protoc plugins
  (`internal/resource/protoc-gen-*`, `internal/tools/protoc-gen-*`,
  `internal/tools/proto-gen-rpc-glue`), test helpers (`test/integration/...`)
  and internal tools (`connect/certgen`, `tools/internal-grpc-proxy`).
- **Root-module mains:** seven of the 13, none build-constrained. They are
  `.`, `connect/certgen`, `internal/resource/protoc-gen-{deepcopy,json-shim,resource-types}`,
  `internal/tools/protoc-gen-grpc-clone` and `tools/internal-grpc-proxy`.

§14.3 A is *"one clear primary executable"*, and Consul ships one; the other
six root-module mains are tooling, which does not make it B. Target `.`, from
the repository root.

#### Row 3 — Prometheus, B

Class B confirmed; **the registered two targets were wrong.** §14.3 B is
*"analyze all buildable `main` packages"*.

Of the nine `main` directories, four lie in separate modules. They are out of
scope because this registration scopes B to the analysed module, the root
module `github.com/prometheus/prometheus`. With a workspace active they are
buildable `main` packages of the repository too; see
[the criterion](#how-a-and-b-were-decided).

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
already in the shape table. The reason recorded here is the author's. The
four other workspace members are:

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
  comparing the `require` block's module paths with the `replace` list, using
  `comm`. `k8s.io/sample-cli-plugin`
  and `k8s.io/sample-controller` are replaced but not required. The owner
  asserts all 33 first-party. This is the situation §4.7 describes, and the
  one §14.3 D's *"with ownership configuration active"* exists for;
- **row 3:** the root `go.mod` requires none of its four workspace members,
  so under `GOWORK=off` none can enter the graph. With a workspace active, a
  root-module package could import a member without a `require`. No
  root-module `.go` file imports any member's import path. That was checked
  with `grep -rln --include='*.go'` for each member path, excluding the
  members' own directories. So no target reaches a member *directly*. Reach
  through a dependency that imports one is not ruled out by that check, and
  remains an analysis result.

This is a fact about these two rows, stated by the author, not a reason
that would classify other repositories. Consul (row 2) also requires and
replaces in-repo siblings, and it is class A. Row 3's
workspace members are handled under
[Ownership configuration](#rows-35-no-configuration-registered).

`./cmd/prometheus` and `./cmd/promtool` are designated primary, which is
where the project's documentation designates them. The specific document is
part of the outstanding selection evidence.

#### Row 4 — cli, A

Resolved by the owner. The shape facts below are consistent with A; the §14.3
A evidence of what cli ships is outstanding.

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
  external modules the build requires, such as `k8s.io/klog/v2` (`go.mod:104`)
  and `k8s.io/utils` (`go.mod:119`). It would remove them from the external
  surface — the §4.1 defect, which §4.6's quantification would show only after
  the fact.
- **Placement.** The file is placed at `DIR/kubernetes/.depmag.json` before
  the run. With a workspace active, it is both the analysis-root candidate and
  the root of `k8s.io/kubernetes`, the module owning every target's matched
  packages. The two resolve to one file (§4.6). The clone holds no
  `.depmag.json` at the pinned commit (`ls -a`).
- **Digest.** sha256 of the block's bytes with a single trailing newline:
  `cf00f2117ed17e4754695f75ca7b456d61b0d0bbfd57a0c520db79fa7cb20cfa`,
  computed with `shasum -a 256` on the generated file. Every row-1
  observation's recorded configuration digest must equal it.
- **Archive.** §14.4's archive clause is written for a configuration outside
  the analysis root, which this is not. Its reason still applies: an
  assertion nobody else can reproduce is inadmissible, and these bytes are
  not in the upstream repository. This block is therefore their archive.
- **Expected findings.** Each row-1 target is expected to reach only some
  staging modules — an expectation, not a measurement — so each observation
  would record the rest as `unmatched_rules`. §4.6
  makes that a non-fatal finding and §7.7 puts it in output. It is expected,
  not a misconfiguration.
- **What row 1 does not test.** Because every sibling is asserted, row 1
  does not test §4.3.1's classification rule — see
  [Recorded gaps](#recorded-gaps-and-constraints).

### Row 2 — Consul: undecided, and blocking row 2

The root `go.mod` replaces five in-repo modules (lines 6–10) that it also
requires at versions (lines 51–55):

```text
github.com/hashicorp/consul/api             => ./api
github.com/hashicorp/consul/envoyextensions => ./envoyextensions
github.com/hashicorp/consul/proto-public    => ./proto-public
github.com/hashicorp/consul/sdk             => ./sdk
github.com/hashicorp/consul/troubleshoot    => ./troubleshoot
```

Without an assertion these classify `local` by §4.3's rule that a
filesystem `replace` outranks a version. No workspace is involved, but the
effect on the direct-root denominator is row 1's. Whether to assert them has
not been decided. This file records it as undecided rather than defaulting.
**Row 2 is not collected until it is.**

### Rows 3–5: no configuration registered

No configuration is registered for rows 3, 4 and 5. None of their root
`go.mod` files carries a filesystem `replace`, and rows 4 and 5 have no
`go.work`, so no `local` module is expected there. That is an inference from
§4.3, not a measurement.

Row 3's `go.work` also `use`s four other modules (listed under
[row 3](#row-3--prometheus-b)). With a workspace active, each would classify
`local` if a registered target reached it. Under `GOWORK=off` none is a main
module, and the root `go.mod` requires none of them
(`grep -nE 'github.com/prometheus/prometheus/|^[[:space:]]*compliance[[:space:]]' go.mod`
finds nothing); one
required at a version would be `external` (§4.3). Whether a registered target reaches a member, with a
workspace active, is an analysis result, and
this file does not claim it.

**The trigger is any `local` module in an observation of rows 3–5** — the
§4.4 bucket non-empty — not `ownership_complete == false`. For rows 4 and 5
it is not expected to fire. The two differ, and the
first does not imply the second. A reached member can sit beside a direct
root that also reaches the same external packages. Attribution is then
complete while `S_X^local` is non-empty (§4.8), and §14.1 still has a
retention via a local module to separate out. Such a `local` module is
recorded as a finding, and any configuration added in response is a
post-measurement change reported as one.

## Recorded gaps and constraints

~~**No `go.work` repository is in this set.** Workspace geometry therefore
stays **fixture-only** and is not exercised by the pilot.~~

*Corrected 2026-09-10: the claim was false.* Kubernetes and Prometheus both
carry a `go.work` at the pinned commits (`test -f go.work`, owner's shape
check), and in both the repository root is itself a `use`d module. Run from
either root with `GOWORK` unset, the analysis has a workspace active: the Go
command takes the nearest `go.work`, which is the repository's own. Whether
`GOWORK` stays unset is undecided; see pre-run fact 5.

The consequence, stated narrowly and conditionally. **If the registered
context leaves `GOWORK` unset, the pilot exercises workspace-active
collection on real repositories:**

- an analysis root at a `go.work` directory;
- `vendorPresent`'s workspace branch in row 1;
- configuration discovery collapsing the workspace and module candidates to
  one file.

**It does not exercise §4.3.1's classification rule in a way that could
fail.** Row 1 asserts every sibling first-party. An admitted assertion sets
`decided_by: assertion` whatever the default class was
(`internal/ownership/classify.go:230–237`). `excluded_by_rule` is zero for a
module whose default is `local` or first-party alike (§4.6). So a
`Main`-anchored classifier — the one §4.3.1 forbids — would produce the same
row-1 records.

If fact 5 registers `GOWORK=off` instead, none of the three is exercised:
the analysis root is the main module's root (§2.2), `vendorPresent` takes its plain
file-exists branch, and discovery sees only the module candidate.

**Still fixture-only:**

- workspace-active collection itself, if fact 5 registers `GOWORK=off`;
- the `local`-sibling case, unless, with a workspace active, a row-3 target
  reaches a workspace member;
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
a missing module then fails with a diagnostic rather than downloading. For any
repository that does not vendor, the cache must be primed: a network step
performed **before** the measured run and outside it. The priming must be
recorded, because a run that silently downloaded would violate the offline
contract the observation claims to have been made under. A vendored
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

1. **Kubernetes vendors *and* has a `go.work`. Open.** With a workspace
   active, `vendorPresent` (`internal/collect/collect.go:716`) reports vendor
   mode only when `vendor/modules.txt` begins with the `## workspace` marker
   that `go work vendor` writes. With `GOWORK=off` it reports vendor mode
   whenever the file exists.
   - **If the tree carries the marker, with a workspace active:** vendor
     mode.
   - **If the tree carries the marker, with `GOWORK=off`:** the tool selects
     vendor mode, and the Go command is expected to refuse it. In a scratch
     workspace of the same shape — a root `go.mod` replacing a module that
     `go.work` also `use`s, vendored by `go work vendor` — `GOWORK=off go list
     -mod=vendor ./cmd` failed on go1.26.3 with `inconsistent vendoring …
     is replaced in go.mod, but not marked as replaced in vendor/modules.txt`.
     The same `go list` with the workspace active succeeded. Kubernetes has 33
     such replaces. That it fails the same way is an inference; it was not run
     against Kubernetes. The refusal comes from the tool's choice of mode,
     not the Go command's. In the same scratch tree, `GOWORK=off go list`
     with no `-mod` flag succeeded, resolving the replaced module from its
     directory rather than from `vendor/`. `vendorPresent`'s comment says it
     mirrors the Go command; here it does not. That is a candidate defect for
     the owner to file or dismiss, not recorded in `DEFECTS.md` by this
     change.
   - **If it is an ordinary module vendor tree, with a workspace active:**
     the tool selects `-mod=readonly` and needs a primed module cache despite
     `vendor/` existing. §9.3 warns that readonly in a vendored repository
     analyses a different graph from the one the project builds.
   - **If it is an ordinary module vendor tree, with `GOWORK=off`:**
     `vendorPresent` reports vendor mode because the file exists, and the
     tool selects `-mod=vendor`. What the Go command then does was not
     measured.

   Which graph the pilot records for row 1 is therefore part of the context
   decision in fact 5. Which tree Kubernetes has has not been checked. From
   the Kubernetes root, this settles it:

   ```sh
   head -n 1 vendor/modules.txt    # "## workspace" or not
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
   | Kubernetes | `go 1.27.0` | `go.mod`, `go.work` |
   | Consul | `go 1.26.7` | `go.mod` |
   | Prometheus | `go 1.26.0` | `go.mod`, `go.work` |
   | cli | `go 1.26.0`, `toolchain go1.26.8` | `go.mod` |
   | grpc-go | `go 1.25.0` | `go.mod` |

   `go version` on the machine that recorded this file reports `go1.26.3`.
   Under `GOTOOLCHAIN=local` the Go command refuses a module whose `go` line
   exceeds the running toolchain. That is the documented toolchain rule, not
   measured here, so rows 1 and 2 are expected not to load until a Go at
   least that new is installed first — another pre-run network step to
   record. cli's `toolchain` line only names a preferred toolchain, which
   `GOTOOLCHAIN=local` does not act on (inference), so cli is not expected to
   be blocked. Every observation's `effective_context.toolchain` states which
   Go ran it.
4. **`util/fuzzing/corpus_gen` under `tags=[]`** — confirm with `go list`
   that it is not buildable, per [row 3](#row-3--prometheus-b).
5. **The effective build context is not registered. Undecided.** §2.2 makes
   GOOS, GOARCH, CGO_ENABLED, build tags, test mode, module mode and workspace
   mode part of what a result is. §14.4 records them. Only `tags=[]` is fixed
   above.
   - **Defaults:** unregistered, GOOS and GOARCH default to the host's
     (`go env`). The host that recorded this file is darwin/arm64. The
     Kubernetes clone carries linux-only files under `pkg/kubelet`
     (`*_linux.go`), so the row-1 graph depends on this choice. That is an
     inference from file names, not measured.
   - **What to register:** GOOS, GOARCH, CGO_ENABLED, test mode and the
     toolchain, for all five rows alike, so that the observations are
     comparable (§2.2.2). If fact 3 forces different toolchains across rows,
     the difference is registered as accepted rather than discovered in the
     records.
   - **Workspace setting, rows 1 and 3:** whether `GOWORK` is unset or `off`.
     For row 1 this also decides fact 1. A `go.work` above `DIR` does not
     matter for these rows. In a scratch layout, `go env GOWORK` from a module
     with its own `go.work` beneath an outer one returned its own.
   - **Workspace setting, rows 2, 4 and 5 — the author's recommendation, for
     the owner to register or reject:** `GOWORK` must not name a file, and if
     it stays unset, no `go.work` may sit above `DIR`. With `GOWORK` unset, a
     `go.work` above `DIR` is picked up. Two scratch
     layouts, on go1.26.3:
     - an outer `go.work` that does not `use` the module: `go list .` failed
       with *"current directory is contained in a module that is not one of
       the workspace modules listed in go.work"*;
     - an outer `go.work` that `use`s the module: `go list .` succeeded, and
       the run would proceed silently with a workspace active.

     Under the first outer `go.work`, `GOWORK=off go list .` succeeded: `off`
     neutralises it. Registering `GOWORK=off` for these rows therefore
     removes the need to guarantee that no `go.work` sits above `DIR`. The
     analysis root and `vendorPresent` treat `off` like an unset `GOWORK`
     with no workspace found (`internal/collect/collect.go:694`, `:718`).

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

What now stands between this file and collection:

- **this update** landing on `main`;
- **the effective build context**, registered per pre-run fact 5;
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
