# DepMag — Technical Specification

*A target-scoped Go dependency surface, ownership, and reverse-attribution analyzer.*

---

## 1. Purpose

DepMag answers three questions about the third-party code surface of a **selected build target**:

```text
surface   Which direct dependencies own the most third-party package surface?
impact    What disappears if this target stops directly importing a dependency,
          and what remains reachable through other dependencies?
who       Which direct dependencies keep an indirect module or package reachable,
          and must one or all of those paths be eliminated to remove it?
```

The unit of analysis is the **package**, not the module. The scope of analysis is a **build target**, not a repository.

### 1.1 What DepMag is not

DepMag does not implement, and must not grow into:

```text
a vulnerability scanner
a binary-size analyzer
a dependency updater
a license scanner
a package-health scoring service
a CI policy engine
a hosted service
```

Integrations may consume the output of such tools. DepMag does not reimplement them.

### 1.2 Operating constraints

```text
runs locally
requires no account or API key
performs no network access on the default path
sends no source or metadata anywhere
```

The Go toolchain is the only external process invoked.

---

## 2. Core concepts

### 2.1 Target

Every analysis is scoped to one **target**: a Go package pattern that defines a build. A result records it as §9.4 renders it, which for a filesystem-path pattern outside the analysis root is a label rather than a pattern.

```text
./cmd/server
./cmd/worker
./...
```

Repository-wide analysis is not a special mode; it is the target `./...` —
with one measured exception. From a pure `go.work` root `./...` does not
resolve at all (*directory prefix . does not contain modules listed in
go.work*), so there the whole-workspace analysis is spelled as explicit member
patterns or as a single import-path wildcard. See §4.3.1.

A module reachable only from `./cmd/migrate` must never be attributed to `./cmd/server`. Every result, in every output format, carries its target.

#### A target is anchored

*Defines a build* states the intent. This is the operational test.

A valid target's pattern, **in the canonical form the toolchain reports for it
in `Match`**, is **anchored**:

```text
either the pattern is an absolute path, which names a location by
construction, or its first path element is a literal — a filesystem-path or
import-path element containing no wildcard;
and in neither case is the canonical form a reserved name.
```

"Containing no wildcard" is load-bearing. `corp.example/...` is accepted and
`corp.example...` is rejected: a prefix identifies, a suffix scan discovers,
and only the first is naming. The absolute clause sits inside the property
rather than beside it, because an absolute pattern's first element is empty
and a first-element reading alone would reject the whole class.

A **reserved name** names a role in module or toolchain metadata and enrols
whatever currently fills that role. An **unanchored wildcard** enrols by
scanning the entire load. Neither names packages, so neither is a target.

| pattern | expands through | verdict |
|---|---|---|
| `all` | closure of the module requirement graph | rejected |
| `tool` | `tool` directives in the current `go.mod` | rejected |
| `work` | `use` directives in `go.work`; the main module otherwise | rejected |
| `std`, `cmd` | the toolchain's own source tree | rejected |
| `main` | never resolves | rejected |
| `...`, `...auth` | no literal anchor: a scan of the entire load | rejected |
| `./cmd/app`, `./...` | the file system under the pattern | accepted |
| `corp.example/...`, `./vendor/...` | the import paths the pattern names | accepted |

The list **is normative for reserved names**. A new meta-name is a bare
literal, which before resolution is indistinguishable from a legitimate
single-element import path, so no check can detect one and a toolchain that
introduces one requires an ADR revision. The anchor property is the criterion
for amending the list, not a substitute for it. For **wildcard** forms the
property decides on the string alone, so a future wildcard spelling needs no
amendment.

Rejection is fatal: exit 2, with the diagnostic naming the pattern as a
reserved name or as unanchored — never as matching nothing, which would be
factually false for a pattern that matched packages. It applies to a
rejected spelling in any `TARGET` pattern position, not only as the sole
pattern, and not to the subject of `impact` or `who` (§6.1).
DepMag itself refuses a target on the grounds listed here, each exit 2 with no result. The grounds are: a reserved name, and an unanchored pattern, by the two stages below; a pattern that matches no package, checked for each pattern (§4.3.1); a target whose matched packages all belong to no module, checked for the target as a whole (§4.3.1); the vendor-layout refusal, by which a `...` pattern into the vendor directory of a workspace member outside the analysis root, in vendor mode, is refused where a vendor directory it lies in holds, at or below it, itself included, another workspace member's root, although it is anchored and resolved (§9.4); a filesystem-path pattern outside the analysis root that matched a package the Go command places in a module whose path the package's import path is not within (§9.4); and the cache stop, for a filesystem-path pattern containing `...`, on the conditions that §9.4 states and this list does not repeat. The list covers what is refused for the target the user typed: how it is spelled, what it matched and where it starts. It does not cover the Go command's own refusals, which are reported as the Go command gives them, nor errors of the configuration or of the build; and the check of every package the Go command lists against its module, imported packages included, belongs to the checks on the collected build (§9.4). No filesystem-path pattern that resolves outside the analysis root is refused merely for lying there, however far its rendering climbs: unless a ground above ends the run, it is recorded by a label.

The test is applied in two stages, sequenced in §9.1.1. **Stage 2 — comparing
every entry of every record's reported `Match` — is the guarantee.** Stage 1
is a pre-invocation check on the cleaned pattern, an optimisation that is
permitted to be incomplete.

`./vendor/...` is a valid target, and its consequence is stated rather than
hidden: the vendored modules become first-party, the external surface is
empty, and every affected module reports `decided_by: target`. It is anchored,
and it differs from `corp.example/...` only in how many modules it names. The
criterion separating it from `all` is whether the enrolment is visible in the
pattern the user wrote: `./vendor/...` names a directory and everything under
it is what was asked for, while `all` names a role whose contents are the
requirement graph's closure, which the user never wrote and cannot read off
the pattern. The bare form `vendor/...` is anchored too, but matches nothing —
Go's wildcards skip vendor trees — so it fails as an unresolved pattern
(§4.3.1) rather than as a rejection.

A `...` pattern can also match the packages of a downloaded
dependency, where the Go module cache lies below the folder the pattern
starts in, as `./...` typed in a module that keeps its cache in a
folder of its own. The cache stop ends a run, exit 2, where its conditions
hold, whether or not the cache supplied the packages.
The conditions, and the stop's one exception, which is in vendor mode,
are stated in §9.4 alone. `./modcache/...`, which starts at the cache,
is not ended by that stop and stays a valid target with
`./vendor/...`'s consequence.

### 2.2 Build context

Reachability depends on build configuration. A result is defined by target
**and** its *effective* context — the context after merging command-line flags
with the inherited environment, not the flags alone.

Graph-affecting inputs, all of which belong to the result identity:

```text
GOOS
GOARCH
CGO_ENABLED
effective build tags
tool tags            (from the architecture level and Go experiments, §2.2.1)
GOFIPS140            (the version of Go's FIPS 140 cryptography, §2.2.1)
module mode          (readonly | vendor | mod)
modfile identity     (-modfile)
overlay identity     (-overlay)
workspace mode       (go.work in effect, and its members' module paths)
test policy
Go toolchain version
```

The **analysis root** is not in that list. It is a local base for rendering
paths, derived from inputs already recorded: the directory holding `go.work`
when a workspace is active, otherwise the main module's root. Its absolute
value is never recorded, and two checkouts of one repository at different
locations must remain comparable.

It is not derived from `go env GOMOD`. In a workspace, GOMOD reports the module
enclosing the working directory, which may be a module unrelated to the
analysis; a root taken from there computes every relative path against the
wrong directory, and does so silently.

### 2.2.1 Effective context resolution

`GOFLAGS` may carry graph-affecting settings — `-tags`, `-mod`, `-modfile`,
`-overlay` — that silently change the analyzed graph. A hidden `-overlay` can
substitute source files; a hidden `-modfile` can change module resolution
entirely. Two results can then look identical in every reported field and
describe different programs.

Rules:

- the effective context is computed by merging CLI flags with the inherited
  environment, and is recorded in full;
- when a CLI flag and an inherited `GOFLAGS` setting both affect the graph and
  disagree — `--tags` versus `-tags`, vendor detection versus `-mod` — the
  invocation is **rejected** with exit code 2, naming both sources. There is
  no silent precedence rule;
- `-modfile` and `-overlay` are recorded by identity (canonical relative path
  and content digest), never by absolute path (§9.4);
- non-graph-affecting `GOFLAGS` entries are preserved and passed through,
  except the ten entries refused below, which are refused at every value,
  one that changes no graph included;
- CGO_ENABLED is `--cgo` when it is exactly `0` or `1`, else a
  process-environment `CGO_ENABLED` of exactly `0` or `1`, else the Go
  command's own selection for the resolved GOOS and GOARCH, obtained from the
  Go command in the inherited environment with that target set. DepMag does
  not reproduce how the Go command makes that selection, which can depend on
  more than the target and the environment's values, local files among them;
- an omitted `--cgo` and an empty `--cgo=` are not given. Any other `--cgo`
  value is refused with exit code 2 before analysis, naming the value, and
  before it is compared with any process `CGO_ENABLED`: the refusal is the
  same whether the process value is `0`, `1`, another value or unset;
- only a process `CGO_ENABLED` of exactly `0` or `1` asserts the setting, so
  a `--cgo` of `0` or `1` that disagrees with one is rejected with exit code
  2, naming both sources, as §16 principle 26 requires. Any other process
  value is no setting to the Go command and so disagrees with nothing: a
  `--cgo` of `0` or `1` beside it decides, and without one it stays,
  unchanged, in the environment the selection is obtained in;
- a CGO_ENABLED, GOOS or GOARCH persisted in a GOENV file, or set in the
  toolchain's `$GOROOT/go.env`, is a default that `--cgo`, `--goos` or
  `--goarch` overrides. This is an explicit exception to §16 principle 26 for
  those three settings only; a persisted `GOFLAGS` entry still conflicts
  with a disagreeing flag as above;
- the tool tags are the build tags the Go command sets from the architecture
  level of the resolved GOARCH (`GOAMD64`, `GOARM` and the others) and from
  `GOEXPERIMENT`, the toolchain's default experiments included. They are the
  list the Go command reports (§9) for the build that is analysed, recorded
  without duplicates in ascending byte order; DepMag does not derive them from
  the settings. The settings' values are not recorded: two values that give the
  same tags select the same files;
- GOFIPS140 selects the toolchain's own FIPS 140 cryptography, as `off` and
  `latest` do, or a frozen version of it. A frozen version takes the place of
  standard-library packages and sets one build tag, which two frozen versions
  can share, so the tag does not identify the files selected.
  The value recorded is the one the Go command reports (§9), wherever it was
  set, and as reported: where a toolchain gives one frozen version two names,
  they are two values, and so are `off` and `latest`. The tag is recorded
  neither among the tool tags nor among the effective build tags, which are
  those given by `--tags` or `GOFLAGS`;
- an inherited `GOFLAGS` entry `-race`, `-msan`, `-asan`, `-compiler`,
  `-cover`, `-coverpkg`, `-covermode`, `-buildmode`, `-ldflags` or
  `-linkshared`, from the environment, a `GOENV` file or `$GOROOT/go.env`,
  with one dash or two, with or without a value, is refused with exit code 2
  at any value, `-race=false` included, before any package is loaded. Each
  selects instrumentation, a compiler, a build mode or linker flags, a build
  DepMag neither reproduces nor records. The diagnostic says `GOFLAGS` and
  names each of these entries present, once, with one dash and without its
  value. The refusal comes after `GOFLAGS` validation, which refuses an
  entry holding a quote, an entry that is not a flag, one whose flag name
  contains whitespace, a non-printing character, U+FFFD or a byte that is
  not valid UTF-8, a bare `-tags`, `-mod`, `-modfile` or `-overlay`, and two
  different values of one of those four; after the conflicts above; and
  before the `-modfile` and `-overlay` are read. DepMag reads `GOFLAGS` from
  `go env -json`, which prints a byte that is not valid UTF-8 as U+FFFD, so
  the two are refused alike. It decides these ten entries only: it does not
  refuse or record any other entry, graph-affecting or not;
- a run that exits 0 writes one warning to standard error, as far as standard
  error takes it (below), one line
  beginning `depmag: warning:`, when the inherited `GOFLAGS`, from the
  environment, a `GOENV` file or `$GOROOT/go.env`, holds an entry DepMag
  dropped or overrode. The warning reports what the program does with an
  entry; it does not decide which entries are to be passed through, which
  the rule on non-graph-affecting entries above still does. As the program
  stands, it applies `-tags`, `-mod`, `-modfile` and `-overlay` as this
  section says, passes through `-a`, `-asmflags`, `-buildvcs`,
  `-gccgoflags`, `-gcflags`, `-installsuffix`, `-modcacherw`, `-n`, `-p`,
  `-pkgdir`, `-trimpath`, `-v` and `-x`, and drops every other entry this
  section does not refuse, among them `-test`, `-e`, `-find`, `-work`,
  `-toolexec`, the `-debug-` entries and any flag it does not know. It drops
  some that change no graph, `-work` among them, against that rule. An
  inherited `-pgo` is overridden at any value, `-pgo=off` included (§16
  principle 26). The warning says `GOFLAGS` and names each dropped or
  overridden flag once, with one dash, in the order `GOFLAGS` first sets
  it, and never its value. A flag's name, without its one or two leading
  dashes, is printed only if it is one ASCII letter or digit followed by
  none or more ASCII letters, digits, `_` or `-`; the warning does not
  print any other. Where it withholds at least one name, and only there, it
  says how many distinct names it withheld; it is written also where it
  withholds every name. Where it names `-test`, it says that
  `-test` was ignored and that `--tests` chooses whether tests are
  included. Where it names `-pgo`, it says that DepMag always loads
  packages with its own `-pgo=off`, and does not suggest that the inherited
  value changed the graph. It says neither where that flag is not named. It
  does not say which entries change the graph, which DepMag does not
  determine. Standard output is the same as without those entries, as text
  and under `--json`. A run that exits 0 with no such entry writes nothing
  to standard error, and a run that exits 2 writes no warning. The warning
  is written once, after the result was written in full (§6.1), and its
  delivery is best-effort: where standard error does not take it, whole or
  in part, with a broken pipe or any other error, the run still exits 0,
  its result stands, and DepMag reports the loss nowhere;
- an `-overlay` with any entry at or below the `vendor` directory of the
  analysis root is refused with exit code 2 before any package is loaded,
  naming the entry. Outside workspace mode, a relative entry is made
  absolute against the directory the Go command runs in, each entry is
  cleaned as the Go command does and compared with `vendor` under the
  analysis root of §2.2, links not resolved and letter case kept, and
  `vendor` is matched as a whole path element. An entry replacing
  `vendor/modules.txt`, deleting `vendor` or creating it is refused, and so
  is an overlay of a vendored source file, while one below a sibling such
  as `vendor-tools` is not. DepMag selects the module mode from the
  `vendor` directory on disk, which the Go command reads through the
  overlay. The refusal of the ten entries above comes before this one.
  Where the check of the module or workspace the Go command finds also
  refuses the overlay, that refusal is reported, not this one;
- an `-overlay` under which the Go command's overlay lookup finds the
  `-modfile` in effect replaced or deleted, through an entry for that file
  or for a directory above it, is refused with exit code 2 before any
  package is loaded. The diagnostic names the entry as the overlay spells it
  and says whether it replaces or deletes the `-modfile`. DepMag records the
  `-modfile` on disk, not what the Go command would read in its place. Paths
  are matched as the Go command matches overlay paths: the entry and the
  `-modfile` as passed to the Go command are made absolute against the
  directory it runs in and cleaned, links and letter case left as spelled.
  Where that lookup leaves the original file read, the overlay is applied
  and the `-modfile` on disk recorded: for an entry below the `-modfile`;
  for an entry for the `-modfile` whose replacement, made absolute and
  cleaned, still ends in a path separator, as `/` does, which the Go command
  takes for a directory; and for a directory above it that is not the entry
  immediately before it in the Go command's order of entries. A replacement
  by any other path, one naming a directory included, is refused here.
  The refusal of the ten entries above, and a refusal of the overlay for
  another reason, come before this one. A refusal here can be reported for
  an overlay the Go command would itself reject;
- outside workspace mode, in a repository whose analysis root holds a
  `vendor` directory, vendor-mode detection (§9.3) runs before every refusal
  of this section. When `GOFLAGS` passes validation, detection reads the
  `go` directive of the `-modfile`, or of `go.mod` where none is named, and
  `vendor/modules.txt` where that directive is at least 1.14. Where an
  overlay entry names the file detection takes that directive from exactly
  and replaces it, detection reads the replacement, except a `-modfile`
  replacement that still ends in a path separator as above; for that, for a
  deletion and for an entry for a directory above the file, it reads the
  file on disk. When `GOFLAGS` fails that validation, detection ignores its
  `-modfile` and `-overlay` and reads `go.mod`, and `vendor/modules.txt` as
  above. A failure to read or parse a file detection reads is reported
  first; a missing `vendor/modules.txt` is no failure. When detection
  succeeds, the order above applies, the `GOFLAGS` validation error first.

### 2.2.2 Comparability

Two results are comparable only when every graph-affecting input above
matches.

The Go toolchain version is part of that identity. A difference is reported as
a **warning** rather than a hard incompatibility, because most minor upgrades
do not change reachability — but it is never silently ignored, since stdlib
boundaries and module resolution can change between releases. The analyzer records the toolchain in each result and compares no two results; the warning is applied by whoever holds two results, as §14.6's checker does outside the analyzer.

Tool tags match when the two lists are equal. Where both documents report them
and the toolchains differ, a difference in tags beginning `goexperiment.` is
reported as a second warning, which names them, since the default experiments
can change between releases. The warning covers an experiment that was set or
switched off as well, because the list does not tell the two apart. Every other
tool tag must match. A document without `tool_tags` does not report them
(§8.4), which is not an empty list. Where only one of two documents reports
them, the two are not comparable, whatever their toolchains. Where neither
does, they are compared on the other inputs, and nothing establishes that their
tool tags matched.

GOFIPS140 matches when the two values are equal, whatever the toolchains. Under
one toolchain, equal values name one frozen version, or none. Under two, one
name can stand for two versions. GOFIPS140 adds no warning of its own for that:
the toolchain warning is given, and the second one where the Go experiments
differ. A document without `gofips140` does not report it (§8.4), which is not
`off`, and is compared as one without `tool_tags` is.

Presence of `-overlay` or a non-default `-modfile` makes results comparable
only against another result with the identical overlay or modfile digest.
Equal overlay digests show only that the two overlays' JSON is identical.
They do not show that the two runs used equivalent overlays: that would also
need the directory each relative entry resolved against and the content of
each replacement file, neither of which the digest covers.

CGO_ENABLED's value, where no flag or process assertion sets it, is the Go
command's selection (§2.2.1), and can differ between machines analysing the
same repository. The recorded value is what comparability tests: machines
that select differently produce results that are not comparable, never
results that differ silently.

### 2.3 Ownership classes

Every module in the graph falls into exactly one class:

```text
first-party   the project's own code
external      resolves to a module path at a version
local         resolves to a directory; ownership not established
```

Only `external` contributes to third-party surface. See §4.

Version resolution is a fact about **provenance**, not about authorship: an
organization routinely consumes its own code as versioned modules through a
private proxy. `external` is therefore the *default* class for a versioned
module, not an unappealable one — an explicit ownership assertion may
reclassify it (§4.6).

### 2.4 First-party closure

Ownership analysis begins by computing the target's **first-party closure**,
written `F0`:

```text
F0 = packages reachable from the target
     following first-party -> first-party import edges only
```

`F0` is the region of the graph the project itself controls. Traversal stops
at the first edge leaving it, whichever it enters: an external package, a
`local` package whose ownership has not been established, or a
standard-library package.

The traversal is seeded by the target's **matched packages**: the packages
`go list` reports as matched by the target's own patterns (§4.3.1, §8). It is
seeded neither by "every first-party package" nor by "the target's module".
Both widen `F0`, and a widened `F0` moves the frontier outward (§2.5),
producing roots whose `LOST` sets overlap and falsifying §3.4's identity.

`F0` is computed before direct roots, and every later definition is expressed
relative to it.

### 2.5 Direct root

> A **direct root** is an external module reached by an edge that leaves the
> first-party closure.

Formally:

```text
X is a direct root  ⟺  ∃ (f -> p) with
                          f ∈ F0
                          p external
                          module(p) = X
```

```text
selected target
    ↓
first-party closure F0
    ↓ edge leaving F0
external package
    ↓
owning external module = direct root
```

Direct roots are the **first external frontier** of the target — not any
external module imported by any first-party package encountered anywhere in
the graph.

#### Why the frontier restriction is required

An external module can import first-party code. This is not exotic: a module
promoted to first-party by assertion, or a sibling module in a workspace, may
sit downstream of an external dependency. A path can therefore leave and
re-enter first-party territory:

```text
target  ->  X/x        (external)
X/x     ->  F/f        (first-party)
F/f     ->  Y/y        (external)
Y/y     ->  Z/z        (external)
```

Defining direct roots as "external modules imported by any first-party
package" would make both `X` and `Y` roots. That is wrong in two ways:

- `Z` would be lost by cutting `X`'s edges *and* by cutting `Y`'s edges, so
  per-root lost sets would overlap and the target-level ownership identity of
  §3.4 would be false;
- `who Z` would report two independent owners when in fact removing the outer
  frontier root `X` alone already makes `Z` unreachable.

Restricting roots to the frontier of `F0` removes both problems at the
definition, rather than patching them in each consumer. Here `F/f ∉ F0`
(it is not reachable through first-party edges alone), so `Y` is an ordinary
indirect module owned by `X`.

Direct roots are derived from the **package import graph**. They are never
read from `go.mod` `// indirect` markers: those are repository-wide and not
target-specific, so using them would destroy target scoping.

Consequence:

```text
./cmd/migrate imports X   →  X is a direct root for ./cmd/migrate
./cmd/server  does not    →  X is not a direct root for ./cmd/server
```

regardless of how `go.mod` marks X.

### 2.6 Entry edges

For a direct root `X`, its **entry edges** are exactly the edges leaving `F0`
into packages owned by `X`:

```text
E_X = { (f -> p) : f ∈ F0, p external, module(p) = X }
```

```go
type DirectRoot struct {
    Module     ModuleID
    EntryEdges []Edge   // F0 package -> package in X
}
```

Edges into `X` originating outside `F0` are *not* entry edges. Entry edges are
the object impact analysis operates on, and they must be stored explicitly,
not recomputed implicitly.

---

## 3. Graph semantics

### 3.1 The package graph is authoritative

The core graph is:

```text
package -> imported package
```

not:

```text
module -> required module
```

Because:

- target scoping is package-based;
- direct roots are defined by package imports;
- code surface is packages;
- a selected module may contribute zero reachable packages to a target;
- `go.mod` directness is repository-wide.

Module-level figures are aggregations over reachable packages, computed after the fact.

### 3.2 Removal semantics: edge removal

Removing a direct root means removing **only its entry edges**, then recomputing reachability.

```text
Let  G   = target package graph
     F0  = first-party closure of the target (§2.4)
     X   = direct root module

     T   = target roots = the target's matched packages (§2.4, §8)

     E_X = { (f -> p) : f ∈ F0, p external, module(p) = X }

     before = Reachable(T, G)
     G'     = G with E_X removed
     after  = Reachable(T, G')
```

`T` is the set §2.4 seeds `F0` from. The seeds `F0` actually admits are `T`'s
first-party members — that is, `F0 ∩ T`, a proper subset of `T` whenever a
matched package is not itself first-party, as a matched package owning no
module never is. Every later definition depends on
`T`: the `LOST` figures, the per-root partition of §3.4, and the identity
that partition licenses. "Target roots" are not direct roots (§2.5); the two
are unrelated senses of the word.

This answers the question the user controls:

> What happens if my target stops directly importing X?

It is **not** module deletion. Deleting every package of `X` from the graph answers a different and much stronger counterfactual — what if `X` ceased to exist anywhere — and produces wrong answers whenever `X` is also reachable through another root.

#### Worked case

```text
app -> X
app -> B
B   -> X
```

Cutting `app -> X` leaves `app -> B -> X`. `X` remains reachable and the marginal impact approaches zero. Module deletion would report `X` and its subtree as removed, which is false for the decision being made.

### 3.3 A root may survive its own removal

After edge removal, `X` may still be reachable through another root. This is a correct and informative result, not an error condition. It must be reported explicitly:

```text
Root module still reachable
  yes

Still reachable through
  k8s.io/client-go
```

### 3.4 Set definitions

The three reported package quantities form one partition, not three independent measurements.

For a direct root `X`:

```text
R_X = external packages reached from X's entry edges by a walk that does
      not expand any package in F0, before removal
L_X = (before - after) ∩ external
                         (EXTERNAL packages lost when X's entry edges are cut)
S_X = R_X ∩ after        (X's reachable surface that survives)
```

`L_X` counts external packages only. Cutting `X`'s entry edges can also
disconnect first-party and `local` packages, and those are not third-party
surface: the three quantities above partition the *external* surface `X`
reaches, which is what `R_X = L_X ∪ S_X` and `REACH = LOST + SHARED` below
already assume. That restriction is what makes `L_X ⊆ R_X` true; taken
unrestricted, the difference can contain a first-party package that no `R_X`
contains under any definition, and the row does not balance.

`R_X`'s walk begins at the heads of `X`'s entry edges. A package of `F0` that
the walk reaches is not added to `R_X` — it is first-party, not external — and
its imports are not followed: the walk has arrived back at the frontier, and
what lies beyond it belongs to whichever root crosses there. Packages outside
`F0` are expanded normally whatever their class, first-party ones included; a
first-party package outside `F0` is not part of the region the target
controls (§2.4) and stopping at it would leave genuinely attributable surface
with no owner.

Stopping at `F0` is what makes the target-level identity below true — a
separate matter from the restriction above, which is what makes
`L_X ⊆ R_X` true. Under plain reachability a package can be reached from
`A`'s entry edges by a path that re-enters `F0` and leaves again through
`B`'s, so it counts as owned by `A` while being lost with `B`, and the
identity fails with attribution reported complete.

The partition:

```text
R_X = L_X ∪ S_X
L_X ∩ S_X = ∅
```

so:

```text
REACH  = |R_X|
LOST   = |L_X|
SHARED = |S_X|

REACH = LOST + SHARED       (always, by construction)
```

Two properties the implementation relies on:

**`L_X ⊆ R_X`.** If a package is lost when `X`'s entry edges are cut, every
path to it passed through those edges, so it was reachable from them.

**Per-root `L` sets are pairwise disjoint.** This holds because direct roots
are the frontier of `F0` (§2.5), and requires that definition:

> A path may cross out of `F0` more than once. An external package can import
> first-party code, and if that package is independently in `F0` — reached by
> some first-party-only path from a matched package — then the walk re-enters
> `F0` and its next external edge is a further entry edge. What is unique is
> not the first crossing but the **last** one.
>
> Let `p ∈ L_A` and let `π` be any path from a target root to `p`. Such an
> edge exists: `p ∈ L_A` means `π` uses an edge of `E_A`, whose tail is in
> `F0` by definition. Let `(u → v)` be the last edge of `π` whose tail is in
> `F0`. After it `π` never
> returns to `F0`, since `p` is external and a later return would require a
> later edge with its tail in `F0`. Because `u ∈ F0` there is a
> first-party-only path from a matched package to `u` (§2.4), and such a path
> contains no entry edge, every edge on it having a first-party head. Splicing
> that prefix onto `(u → v) ⇝ p` gives a path to `p` whose only edge leaving
> `F0` is `(u → v)`.
>
> If `v` is not external, `(u → v)` is no entry edge and the spliced path
> survives cutting `E_A`, contradicting `p ∈ L_A`. So `v` is external and
> `(u → v) ∈ E_C` for `C = module(v)`; if `C ≠ A` the spliced path again
> survives cutting `E_A`. Hence `C = A`. If also `p ∈ L_B` with `B ≠ A`, the
> same argument gives `C = B`, and `module(v)` is a single module. Therefore
> `L_A ∩ L_B = ∅`.
>
> The argument uses only the last crossing and does not mention `R_X`, so it
> is independent of how `R_X`'s walk is defined. It does require that `F0`'s
> seeds be target roots (§3.2), which is what makes the spliced prefix a path
> in `Reachable(T, ·)`.

Under the weaker definition — *any* external module imported by *any*
first-party package — this property is false, and so is the identity below.
The frontier restriction is what makes both true.

Disjointness licenses the target-level identity:

```text
distinct external packages − Σ|L_X| = packages with ownership cardinality ≥ 2
```

The identity assumes two things, and §4.8 states both as the condition for
checking it. First, that every external package is attributable to at least
one direct root — `ownership_complete`. Second, that every package a root
retains is retained through another *root*, `S_X^local = ∅` for every `X`.
The second does not follow from the first: a package can have a single root
owner and still survive that root's removal along a path that no direct root
controls (§4.8), in which case it is lost by no root, owned by one, and the two
sides of the identity differ by exactly the packages in that position. Both
conditions are computed from the owner sets `R_Y`, whose walk stops at `F0`
(§3.4), together with the post-removal reachability `S_X` is defined on; when
either fails the identity is not asserted and the condition is reported
(§4.8).

`REACH = LOST + SHARED` must be asserted at runtime, not only in tests. A row that does not balance indicates an implementation fault.

### 3.5 Module-level impact

Two distinct module quantities must both be reported. Collapsing them loses information.

```text
affected module        at least one of its packages is in L_X
fully removed module   every one of its reachable packages is in L_X
```

Both range over `L_X`, which §3.4 restricts to external packages, so both range over 
external modules only. Cutting `X`'s entry edges can disconnect first-party and `local` 
packages too; those are not third-party surface (§3.4) and do not make their module 
affected. `packages lost from M` below is `L_X` grouped by module, which is what the 
two quantities are read off.

A module can lose packages and survive:

```text
module M reachable packages: M/a, M/b, M/c
after removing X's entry edges:
  M/a unreachable
  M/b, M/c still reachable through another root

  packages lost from M: 1
  M affected:           yes
  M fully removed:      no
```

Terminology: use `packages lost`, `affected modules`, `modules fully removed`. Do not use "unique modules" as a metric name; reserve "unique"/"sole-owned" for the distinct meaning *ownership cardinality exactly 1*.

### 3.6 Reachability is not module selection

DepMag reports what a target **reaches**. It does not predict what `go.mod` would contain after a refactor.

Go resolves module requirements by Minimal Version Selection. A requirement can persist while its packages are unreachable, and removing one dependency can lower the selected version of shared modules. These are separate concepts and must be named separately:

```text
reachable surface       what DepMag measures
selected module graph   what the Go toolchain resolves
```

No output may imply the first predicts the second.

### 3.7 Joint removal is not computed

```text
A -> D
B -> D
```

`D` is in neither `L_A` nor `L_B`, yet eliminating both paths removes it. DepMag does not search root subsets — that is `2^R` and produces an unusable product surface.

Instead it reports ownership sets, from which a human reads the joint opportunity directly:

```text
golang.org/x/net
  reachable through:
    google.golang.org/grpc
    github.com/prometheus/client_golang
    github.com/hashicorp/consul/api
```

---

## 4. Ownership classification

Third-party surface is meaningless if project code is counted as external, or — far worse — if external code is silently counted as the project's own.

### 4.1 Governing rule

> **Over-reporting third-party surface is a nuisance. Under-reporting it is a defect.**
> When ownership is uncertain, never resolve the uncertainty in the direction that hides code.

### 4.2 Go provides no ownership signal

`go.work use` states that a module on disk participates in the workspace as a main module. `replace` states that a module path resolves to a directory. Neither states who wrote the code.

The decisive counterexample:

```go
replace github.com/vendor/lib => ./third_party/lib
```

This is a fork of external code living inside the analysis root (§2.2). Treating `replace` targets inside the analysis root as first-party would erase it from the audit surface.

### 4.3 Classification rules

| Case | Default class | Basis |
|---|---|---|
| **target-owning module** | `first-party` | see §4.3.1 |
| module resolved at a version | `external` | provenance is objective; see below |
| other `go.work` workspace module | `local` | workspace membership ≠ ownership |
| `replace` → directory inside the analysis root | `local` | may be own code, may be a vendored fork |
| `replace` → directory outside the analysis root | `local` | same, plus path-leakage risk |
| module matched by explicit configuration | as configured | recorded as a user assertion |

Only the first two rows are decided by inference. Everything else is `local`
until a human says otherwise.

**Version resolution is provenance, not authorship.** A module resolved at a
version is external *by default*, because that is the safe direction under
§4.1 — but the fact it establishes is "consumed as a versioned dependency",
not "written by someone else". An organization consuming its own code through
a private proxy produces:

```text
corp.example/auth v1.7.0
```

which is versioned-external by provenance and first-party by ownership. Since
this specification measures **third-party code surface**, an explicit
assertion may reclassify such a module (§4.6). No inference may.

`replace` targets inside and outside the analysis root (§2.2) receive the same class. The two rows above differ only in which side of that root the directory lies on, so which row a replacement falls in never changes its class. That side decides whether canonical output displays a path for the replacement (§9.4). A `replace` target inside the analysis root is *more* likely to be vendored external code than one outside it, so it cannot be the more permissive case.

#### Defaults are ordered

A module can satisfy several rows above: one resolved at a version and carrying
a local `replace` satisfies two. The default is the first that applies:

```text
target > replace-local > version > workspace-member
```

`target` first, because owning a package this target matched is a fact about
the analysis rather than an inference. `replace-local` before `version`,
because the replacement is what supplies the code, so classifying by the
version would describe a module the build does not use. `workspace-member`
last, because a member owning matched packages is `target`; the value applies
only to one owning none.

#### Which transitions an assertion may make

The default is decided first. An assertion may then move a module, but may not
contradict a fact about this analysis:

| From | To | Outcome |
|---|---|---|
| `local` | `first-party` or `external` | applied |
| `external` (version-resolved) | `first-party` | applied; the private-proxy case above |
| `external` (version-resolved) | `external` | applied, changes nothing |
| `first-party` (target-owning) | `first-party` | applied, changes nothing |
| `first-party` (target-owning) | `external` | **exit 2** |

The last is a contradiction rather than a preference: the module owns packages
this target matched, and no assertion makes that untrue.

An assertion that changes nothing is still applied, and still sets the
provenance (§8): a rule inert in this target may decide in another.

### 4.3.1 First-party is defined by the target, not by Go's `Main` flag

Go's notion of a *main module* cannot be used to identify project code. In a
`go.work` workspace, **every** `use`d module is a main module, and `go list`
reports `Main: true` for all of them:

```text
$ go list -m -json all          # workspace with app + sibling
example.com/app       Main=true
example.com/sibling   Main=true
```

An implementation that classifies on `Module.Main` therefore marks every
workspace member first-party — including a sibling module that may be vendored
third-party code — which is precisely the failure §4.1 forbids.

**Rule.** The default first-party set is the set of modules that **own the
packages matched by the selected target**:

```text
FirstPartyModules = { module(p) : p ∈ MatchedPackages }
```

`MatchedPackages` (§8) is the single source for *which modules own a matched
package*. Everything else in the workspace is `local` until asserted.

**Collection.** The distinction is obtained by resolving the target pattern to
its package list and reading each package's owning module from its `go list`
record. It is never obtained from `Main`. Where the workspace file must be
consulted — for instance to enumerate `use` roots for reporting — its
directories are read and canonicalized, never emitted verbatim (§9.4).

**Targets spanning several modules.** A pattern such as `example.com/...`
inside a workspace may match packages in more than one module. (`./...` spans
this way from a member directory; from a pure workspace root it does not
resolve at all, which is why the example is spelled as an import-path
wildcard — §2.1.) All matched owning
modules are first-party; every other workspace module remains `local`. The
result records the full first-party set, because a target spanning two modules
is not comparable with one spanning a different pair:

```text
Target
  example.com/...
First-party modules
  example.com/app
  example.com/sibling
```

Explicit member patterns from a member directory — `./... ../sibling/...` —
spell the same intent and are the form available when no single wildcard does.

**Targets outside any workspace module.** If the pattern matches no package,
analysis fails with a diagnostic rather than defaulting to a first-party set.

**Every pattern must resolve.** The sentence above is **per pattern, not per
invocation**. If any pattern of a multi-pattern target matches no package,
analysis fails with exit 2 and that pattern named in the diagnostic. A pattern
that contributed nothing while still being printed as part of the target is an
error.

The toolchain does not already supply this, and an implementation testing only
literal patterns will wrongly conclude that it does. Measured, the behaviour
splits on the pattern form:

```text
./empty       exit 1   no Go files in <dir>
./empty/...   exit 0   warning: "./empty/..." matched no packages
./nosuch      exit 1   stat <dir>: directory not found
./nosuch/...  exit 1   pattern ./nosuch/...: lstat: no such file or directory
```

Only the wildcard form over an existing directory holding no package warns and
exits 0, so that is the case this rule must make fatal.

**Matched packages owning no module.** If *every* matched package of the
target owns no module, analysis fails with exit 2, and the diagnostic states
that anchor — naming the packages — rather than reporting that the pattern
matched nothing, which would be factually false. Two species reach it:

- *standard-library packages*, which `go list` attaches no module to, even
  inside `$GOROOT/src` where `go.mod` reads `module std`;
- *the synthetic file-argument package*, `command-line-arguments`, which
  carries `Match` and a null `Module`. It cannot arrive beside a valid
  pattern: the Go command refuses to mix file arguments with package patterns.

A no-module package **among** the matched packages of an otherwise valid
anchored target is neither an error nor filtered out. It owns no module, is
not itself third-party surface and is no direct root, and the block can be
large — `cmd/...` resolves to hundreds of standard packages — but that is the
user's own naming, recorded as such. It is a target root (§3.2), so an external
package reached from it is part of the target's surface. Where no direct root owns that
package, it is ownerless (§4.8).

### 4.4 The `local` bucket is always visible

`local` exists to be seen. It is rendered on the same screen as the counts it is excluded from:

```text
Third-party surface — ./cmd/server
  external packages:  528
  external modules:    78
  direct roots:         6

Unclassified local modules: 3     (not counted above)
  k8s.io/api                [go.work]
  k8s.io/apimachinery       [go.work]
  github.com/vendor/lib     [replace -> ./third_party/lib]

  Classify these in .depmag.json to include or exclude them.
```

A count that excludes an unclassified bucket must say so beside the count. Folding `local` silently into either side reintroduces the defect §4.1 exists to prevent.

### 4.5 Heuristics neither propose nor assign a class

A heuristic inference about ownership, such as one drawn from a shared path prefix, a directory inside the analysis root or a module's absence from any proxy, supplies plausibility rather than an authoritative classification.

DepMag therefore neither proposes nor assigns an ownership class on that basis.

### 4.6 Configuration

Because `local` is deliberately large, configuration is the mechanism by which a monorepo becomes analyzable.

```json
{
  "ownership": {
    "first_party": [
      "example.com/company/*",
      "k8s.io/api",
      "k8s.io/apimachinery"
    ],
    "external": [
      "github.com/vendor/lib"
    ]
  }
}
```

Rules:

- configuration is a **user assertion**, recorded as such in output and in any
  machine-readable result;
- patterns may promote `local` → `first_party` or `local` → `external`;
- patterns may also reclassify a **versioned** module to `first_party`, for
  the case in §4.3. An explicit assertion, or an anchored target that names
  the module, is the only way a versioned module leaves the external surface —
  **no heuristic may do it**. The trailing clause is what this rule defends;
  the target case is the instruction already admitted by §4.3's `target >
  version` ordering and by §16 principle 9, and is named here so that this
  sentence and principle 8 do not contradict it at two sites;
- every assertion that *removes* code from the external surface must be
  visible in output, together with how much it removed, quantified as below;
- configuration is JSON: a file in valid UTF-8 that holds exactly one JSON value, with only JSON whitespace around it. A UTF-16 surrogate escape is accepted only as part of a pair consisting of a high-surrogate escape immediately followed by a low-surrogate escape in the same JSON string. The JSON value has exactly the schema shown above: an object that may hold only the key `ownership`, whose value is an object that may hold only the keys `first_party` and `external`, each a list of strings. Keys are compared after their escapes are decoded and must match these spellings exactly, so `External` is an unknown key; each appears at most once in its object; and `null` is not accepted for an object, a list or a string. A file that differs is malformed, being invalid JSON or schema, whether it is discovered or given with `--config`. Any key may be absent and any list empty: `{}` is a configuration, and declares no rule. No YAML or TOML dependency is introduced.

An assertion is not a way to make a number smaller quietly. It is a claim the
reader can see, quantify, and dispute.

#### Pattern language

Because a broad or accidental match removes third-party surface — the defect
§4.1 exists to prevent — the matching language is deliberately minimal. Two
forms only:

```text
example.com/company/auth      exact module path
example.com/company/*         terminal prefix, one trailing /* only
```

Rules:

- a `/*` pattern matches a module path equal to the prefix, or beginning with
  the prefix followed by `/`. It never matches mid-element:
  `example.com/company/*` matches `example.com/company/auth` but not
  `example.com/company-internal/auth`;
- `*` is permitted only as the final path element. No infixes, no globs, no
  regular expressions;
- matching is on the module path as recorded, before any `replace` is applied.

#### Conflicts, dead rules and findings

Configuration problems separate by *what* decides them and *when*. Treating
them as one category made a configuration that is correct for a repository
fatal for most of its targets, because one configuration serves every target of
its module while a pattern only matches in some of them.

**Fatal at discovery — a property of the file alone:**

```text
the same pattern text twice, within a class or across both
a malformed pattern
```

**Fatal at classification — a property of the graph:**

```text
a module matched by patterns of both classes
a target-owning module asserted external
```

Both are irreconcilable, and not for the same reason.

The first is **ambiguous**: two contradictory instructions for one module, and
no precedence rule to break the tie, which §2.2.1 refuses to invent.

The second is not ambiguous but **false**. There is only one instruction, and it
denies a fact of this analysis: the module owns packages this target matched.
Nothing is being chosen between; the assertion is simply wrong.

Neither can be resolved by picking a winner, so both stop the run.

**Recorded at classification, not fatal:**

```text
distinct same-class patterns matching one module
a pattern matching no module in this target's graph
```

Neither is ambiguous. A rule inert in this target may decide in another target
of the same module; two same-class rules produce one unambiguous answer twice.
A broad `corp.example/*` beside a specific `corp.example/auth` is a reasonable
way to write a configuration, not a defect.

The worry behind rejecting a zero match is right — *a stale assertion that
silently stops matching would quietly return code to the external surface, with
no signal either way* — and it is a worry about **silence**. A recorded finding
is also a signal, and it is one that does not make a shared configuration
unusable. §7.7 requires findings to appear in output for exactly this reason.

Precedence is not defined, because contradictions are rejected rather than
resolved. There is no last-wins or most-specific-wins rule to reason about,
including between two rules of the same class: both apply (§8).

#### Provenance of each classification

Machine-readable output records the rule that classified each asserted module,
not merely that an assertion occurred:

```json
{
  "module": "corp.example/auth",
  "class": "first-party",
  "decided_by": "assertion",
  "rules": [
    { "class": "first_party", "pattern": "corp.example/*" },
    { "class": "first_party", "pattern": "corp.example/auth" }
  ]
}
```

`rules` is plural because two patterns of one class can both match a module and
both are true. Choosing between them would need a most-specific or
longest-prefix rule, which is precedence, which this section declines to invent
for assertions just as §2.2.1 declines it for graph-affecting inputs. Naming
every rule that claims a module audits a surface reduction better than naming
one chosen by a tiebreak nobody wrote down.

A boolean is not enough to audit a surface reduction.

#### What an assertion excluded

Naming the rules is half the audit. The other half is how much each removed,
and plural provenance makes that a set question rather than a counting one:
two `first_party` patterns can claim the same module, so their exclusions
overlap.

For a rule `r`:

```text
excluded_by_rule(r) =
    { p : p is a package in this target's graph,
          p belongs to a module matched by r,
          that module's default class is external,
          and its final class is first-party }
```

Three clauses, each load-bearing:

- **in this target's graph** — §2.1. A module's other packages exist, but this
  analysis did not reach them and did not count them in any surface;
- **default class external** — only a versioned module was in the external
  surface to begin with. Promoting a `local` module removes nothing from it:
  `local` is already excluded from the counts (§4.4), so the assertion moves
  code between two buckets neither of which is the external surface;
- **final class first-party** — true by construction, since a module matched
  by rules of both classes is fatal. It is stated so no implementer invents a
  third case.

The module count is the modules contributing those packages.

**The per-rule sets are inclusive, may overlap, and do not sum.** Every rule
that claims a module is credited with it; there is no tiebreak, for the reason
provenance is plural. When the "Ownership assertions" block is shown, it
displays the distinct total — the union — alongside the per-rule rows. With
two or more per-rule rows, including rows with zero exclusions, the block must
warn that the rows may overlap and must not be summed. With one row, the
warning is optional.

```text
Ownership assertions
  corp.example/*        first-party   (12 modules,  84 packages excluded)
  corp.example/auth     first-party   ( 1 module,    9 packages excluded)
  k8s.io/api            first-party   ( 1 module,   31 packages excluded)

  excluded in total     13 modules, 115 packages
                        rows may overlap; use the distinct total, never their sum
```

Here they do overlap: `corp.example/auth` is claimed by both `corp.example/*`
and `corp.example/auth`, so its 9 packages are counted in two rows. Adding the
rows gives 14 modules and 124 packages, and both are wrong. The distinct total
is the number that may be compared with a surface count; a per-rule number
never may.

The JSON document carries the rows and the total as §8 states.

**A rule may be `applied` and exclude nothing.** An assertion on a module that
is already first-party, and one promoting a `local` module, both match, both
are `applied`, and both report zero exclusions. `applied` means *it decided a
module*, not *it made the surface smaller*; conflating them would make a
correct no-op look like a broken rule.

#### Where the configuration lives

A configuration is discovered, not searched for. The candidate set is:

```text
C =  .depmag.json at the analysis root, when a workspace is active
  ∪  .depmag.json at the root of each module owning a package MATCHED by the
     target
```

"Matched by the target" is `MatchedPackages` (§8) — discovery derives its
candidate roots from the same set §4.3.1 derives the first-party modules from,
so the two cannot disagree about what the target matched.

Matched, not reachable. `go list -deps` returns both kinds of package, and
which is which is `MatchedPackages` as §8 defines it, read from `Match`,
`ForTest` and `DepOnly`. `DepOnly` alone does not separate them: under `./...` a test
variant such as `example.com/app/b [a.test]` carries its base package's
`Match` with `DepOnly=true` and is matched (§9, §11). Deriving candidates from
reachable packages would make every dependency's configuration a candidate,
including modules in the module cache that the user does not control.

Candidates are resolved and checked for containment, then deduplicated:

```text
for each candidate root:
    canonicalise the candidate root
    resolve the candidate file
    reject if the resolved file lies outside that root

then, over the surviving candidates only:
    deduplicate by resolved real path
```

Containment precedes deduplication. Reversed, a file that escapes its own root
could be merged with a legitimate candidate it happens to resolve onto, and the
rejection would never fire.

The outcome is then determined by:

| Situation | Outcome |
|---|---|
| zero candidates, no `--config` | no configuration |
| exactly one candidate, no `--config` | select it |
| more than one distinct candidate | conflict, exit 2 |
| zero candidates, `--config` given and readable | select `--config` |
| one candidate, `--config` resolving to the same real path | accepted |
| one candidate, `--config` resolving elsewhere | conflict, exit 2 |
| more than one candidate, `--config` matching one of them | conflict anyway |
| `--config` missing, unreadable or malformed | exit 2 |
| a discovered configuration that is unreadable | exit 2 |
| a discovered configuration that is a directory | exit 2 |
| a discovered configuration with invalid JSON or schema | exit 2 |
| a discovered configuration with a malformed pattern | exit 2 |
| a discovered configuration declaring one pattern twice | exit 2 |
| a discovered candidate resolving outside its own candidate root | exit 2 |
| distinct candidate paths resolving to one real path | deduplicated to one |

There is no merging and no precedence. A silently overridden ownership
assertion is the failure this rule prevents, and resolving a disagreement by
picking a winner is what §2.2.1 already refuses to do for graph-affecting
inputs.

A discovered configuration that cannot be read is an error, never "no
configuration". Continuing would report a surface computed without an assertion
the project made.

A configuration is **read once**: its digest and its parse use the same bytes,
so the file cannot change between being hashed and being parsed. Classification
consumes the representation discovery produced and never re-reads the file,
which would reopen the gap reading once closes.

#### How a configuration is identified

"Relative to the analysis root" is not defined for every candidate: a workspace
`use` directive may name a module outside it. A configuration is therefore
identified by what it is, not only by where it sits:

```text
sources        every origin the selected file was reached by, ordered
                 { kind: workspace | module | explicit, owner?: module path }
path           relative to the analysis root, only when the file is inside it
digest         full sha256 of the bytes read
declared_rules the assertions the selected configuration states
```

Deduplication collapses candidate *paths*, not provenance. One file can be
reached by several origins in cases this rule treats as normal — a `go.work`
containing `use .`, where the analysis root and a module root are one
directory, and a `--config` resolving onto the discovered candidate, which the
table above calls accepted. `sources` is a list for that reason: collapsing to
one origin would require electing a winner, which is the shape this section
rejects. Order is fixed for determinism: `workspace`, then `module` origins by
module path, then `explicit`.

Diagnostics name a configuration by locator, never by directory, though an error the operating system reports about the file may show its path (§9.4):

```text
workspace:.depmag.json
module:example.com/app:.depmag.json
--config:<relative path, or the digest when outside the analysis root>
```

The digest in the last locator is `digest` above, a hash of the bytes DepMag
read, so it names an explicit configuration outside the analysis root only
once DepMag has read it. A conflict between `--config` and a discovered
candidate is reported before either file is read, and a file that cannot be
read has no digest. In those two cases the file outside the analysis root is
named by its file name, the last element of the argument as typed, after
`--config` and a space, so that the name does not read as a file at the
analysis root. When the file cannot be read, the error follows; as above, an
error the operating system reports may show the file's path:

```text
--config c.json
--config c.json: permission denied
```

Inside or outside the analysis root is judged, and the file named, by where
the path given to `--config` resolves, as for any configuration. When that
path does not fully resolve, because the file does not exist or resolving it
fails, it is judged and named by the argument as typed and cleaned; a
relative argument is joined to the directory the analysis root resolves to.
That path is inside when it lies under the analysis root as DepMag was given
it or under the directory that root resolves to, and is named relative to the
one it lies under; a path under both spellings is named relative to the
directory the analysis root resolves to. Under neither it is outside,
whatever other spelling would reach the analysis root, and is named by its
file name. A missing file inside the analysis root is
therefore named by its relative path and one outside it by its file name; a
link inside the analysis root to a directory outside it resolves, and is
named by its file name; and a missing file beneath that link does not
resolve, and is named by its relative path:

```text
--config:sub/c.json: no such file
--config c.json: no such file
--config link is a directory, not a configuration
--config:link/c.json: no such file
```

An explicit configuration outside the analysis root is permitted, and the
analysis is valid. DepMag has no corpus mode and cannot know why it was run, so
this is not a runtime refusal; §14.4 states the admission criterion.

#### Declared is not applied

Discovery establishes which file speaks. It does not make the file mean
anything, and the record keeps the two apart:

```text
declared_rules              what the selected configuration states
applied_rules               what actually classified a module
unmatched_rules             what matched nothing in this target's graph
module.decided_by
module.rules
```

Discovery may reject a file that is not a configuration — invalid JSON, a
schema violation, a malformed pattern, one pattern declared twice — because
those are properties of the file. It may not report that a pattern matched
nothing, that two patterns overlap, or that a module was reclassified: those
are properties of the graph, which discovery has not consulted.

A configuration is *selected* or *loaded* by discovery, never *used*.

Never assume `same domain == first-party`. Organizations routinely consume their own published modules as ordinary versioned dependencies, and equally routinely vendor other people's code under their own tree.

### 4.7 Monorepos and workspaces

A large-workspace repository (for example, one using staging modules under a shared prefix) produces a large `local` bucket without configuration. That is correct behavior, not a defect: the tool has not been told the repository's ownership structure.

Such repositories are analyzed by shipping a reviewable ownership configuration alongside the analysis. Any result produced under an ownership assertion is not comparable to one produced without, and records must carry which assertions were in effect.

### 4.8 Unresolved local boundaries make attribution incomplete

An unclassified `local` module can sit between the first-party closure and
external code:

```text
F0  ->  L/l   (local, ownership unknown)
L/l ->  E/e   (external)
```

`E` is external and counted in the target's surface, but it cannot have a
direct root: its importer is not in `F0`, so no edge into it leaves the
closure. The result is external surface with **no root-level owner**:

```text
external packages: 80
direct roots:       0
```

This also breaks the target-level identity of §3.4, which assumes every
external package is attributable to at least one root.

DepMag must not present root-level ranking as complete in this state. It
reports the condition explicitly. For the target above, this is an excerpt of
`surface`'s screen, the attribution block alone:

```text
Ownership attribution
  INCOMPLETE

Unresolved local boundaries
  example.com/bar  [replace -> ./third_party/bar]
  example.com/foo  [go.work]

Ownerless external packages
  80  (every path to them leaves first-party code your target reaches
      on its own, through a local module, so no direct root owns them)

Resolve ownership in .depmag.json before relying on root-level rankings.
```

"First-party code your target reaches on its own" is `F0`, as §2.4 defines it.
The words are those of the legend that DepMag prints for a ranking's `REACH`,
where §6.2's example says "the first-party closure".

Machine-readable results carry the same fact:

```json
{
  "ownership_complete": false,
  "unresolved_local_boundaries": ["example.com/bar", "example.com/foo"],
  "ownerless_external_packages": 80,
  "ownerless_origins": [
    {"kind": "local_module", "path": "example.com/bar"},
    {"kind": "local_module", "path": "example.com/foo"}
  ]
}
```

#### The condition is computed from owner sets

Completeness is **not** "some reachable `local` module imports an external
package". That condition is both too broad and too narrow.

Too broad, because in:

```text
F0 -> X (external root) -> L (local) -> E (external)
```

`E` is perfectly attributable: every path to it begins with `X`'s entry edge.
The presence of `L` downstream of a root changes nothing.

Too narrow, because a package may be reachable *both* through a root and
through `F0 -> L -> E`. It has an owner, yet a path exists that no root
controls.

The correct definition is stated on the owner sets the tool already computes:

```text
owners(p) = { X : p ∈ R_X }

ownership_complete  ⟺  ∀ reachable external p : owners(p) ≠ ∅
```

Owner sets are defined for reachable external packages and for no others. An
external package whose owner set is empty is **ownerless**. A package that is
not external has no owner set, and is not ownerless.

Take a path in the graph from a target root to an external package, and on it
the first package after its last package in `F0`, or its first package where none
is in `F0`. Where that package is external, the edge into it is an entry edge, and the
rest of the path is that direct root's. Where it is not, no direct root controls
the path: the path is **unowned**, and that package is its **origin**. An origin
is of one of three kinds:

```text
local_module      a package of a `local` module; the module is what is named
standard_package  a standard-library package that a package of F0 imports
matched_package   a matched package that owns no module, first on the path
```

Every path to an ownerless package is unowned. A package that has an owner can
have an unowned path as well. The standard library as distributed imports no
external package; an `-overlay` in `GOFLAGS` can make it import one.

`unresolved_local_boundaries` holds the `local_module` origins of the paths to
ownerless packages, and no others. An origin is determined path by path: the
same `local` module can be the origin of one path and lie downstream of a direct
root, or of another origin, on another. One that is the origin of no path to an
ownerless package is not listed. The list repeats entries of
`ownerless_origins`, as `unowned_path_boundaries` does of `unowned_path_origins`
(§8.4). They are kept for the readers of version 1, as an exception to §8.4's
rule on views, since the document already carries what they hold, and to §16
principle 24. The producer asserts that they agree.

Under a test-aware load one package can be several variant nodes (§10.3), and
`p` above is the package path, not the node. A package path's owners are the
union of the owners of its variants. A package path is ownerless only when no
variant of it has an owner, and `ownership_complete` is judged on those merged
owner sets, one per reachable external package path. A variant reached only
along unowned paths does not make its package ownerless when another variant of
the same package has a root owner: that is the "too narrow" case above, with
the two routes arriving at different variants of one package. The origins
reported for a package are those of the unowned paths to any of its variants.

#### When `SHARED` is "shared with other roots"

`S_X` is defined as `R_X ∩ after` — X's reachable surface that survives
cutting `X`. The `surface` table labels it *packages that remain reachable
through other roots*. That label is true of a package exactly when another
direct root owns it: `p ∈ R_Y` for some `Y ≠ X`, by §3.4's walk and not by plain
reachability. Such a root supplies at least one path that survives the cut. The
label does not say that every surviving path is root-owned, since the package can
have an unowned path as well. `impact` answers what remains reachable through
other dependencies (§1), and `surface` counts the same set: the package is in
`S_X^root`. `who` answers what must be eliminated to remove it (§1): it says
that an unowned path exists and names its origin.

Where `X` is the only owner of a package that has an unowned path, the package
survives along such paths alone, as `F0 -> L -> ...` through a `local` module, and
through no other root. Reporting it as shared with other roots would be false.

`S_X` is therefore split:

```text
S_X^root  = S_X ∩ ( ⋃_{Y ≠ X} R_Y )              retained through another root
S_X^local = S_X \ S_X^root                        retained through no other
                                                   direct root
```

`S_X^local` is everything retained outside the other direct roots, whatever
retains it. Neither its name nor that of `retained_via_local`, the field that
carries it, says that a `local` module does. Each package in it has `X` as its
only owner and has an unowned path, and the origins of those paths say what
retains it.

`S_X^root` is written on the owner sets rather than on a fresh reachability
computation deliberately. `Reachable( ⋃_{Y ≠ X} E_Y )` read as plain graph
reachability — the sense §3.2 uses — is not the same set: it follows paths
that re-enter `F0` and leave again elsewhere, so a package retained only
along an unowned path can appear inside it and be labelled
*retained through another root*, which is the false label this subsection
exists to prevent. `R_Y` stops at `F0` (§3.4), and that is the traversal
meant here.

Display rules:

- when the reported `S_X^local` of every root is empty — the common case — the
  table shows a single `SHARED` column and the "through other roots" label is
  accurate;
- when any root's reported `S_X^local` is non-empty, the column is split, or
  `SHARED` is relabelled `RETAINED` with the packages of `S_X^local` reported
  separately. The "through other roots" wording is never used over them;
- a report uses words that blame a `local` module alone, such as "only across
  an unresolved local boundary", only where every origin of the paths concerned
  is a `local` module, and advises classifying one to settle ownership only
  where at least one is. The paths concerned are, for incomplete attribution,
  on whichever screen states it, the paths to every ownerless package of the
  target, before §10.2's projection; for what is retained, the unowned paths to
  every root's reported `S_X^local`; for `who`, those to the subject;
- where some origin of the paths concerned is not a `local` module, the report
  names the reported origins of its own scope (§8.4), of every kind: for
  incomplete attribution `ownerless_origins`, for what one root retains that
  root's `retained_origins`, and for `who` `unowned_path_origins`. One list on a
  screen shows its origins in §8.4's order, by `kind` and then `path`, each
  compared byte by byte: every `local_module` one, and the first ten of the
  others. Where it omits any, it says how many. The document lists every origin.
  An empty list names none;
- where every origin of the unowned paths to every root's reported `S_X^local` is
  a `local` module, a summary of what a root retains may say that packages are
  retained across an unresolved local boundary without saying which `local`
  module retains them: `retained_origins` and `who` say it.

#### `who` under incomplete attribution

When an external subject has any reachable path that is not root-owned, `who`
states it, and its removal condition is explicitly qualified:

```text
Ownership
  shared by 2 direct roots
  INCOMPLETE — 1 path to this subject passes through an unresolved
  local boundary (example.com/foo)

Removal condition
  Eliminating the listed root paths is necessary but may not be sufficient.
  Resolve ownership of example.com/foo to determine the full condition.
```

Where an origin is not a `local` module, `who` names it, within the limit of
ten above, and says that the paths from it must be eliminated too. Where no
origin is a `local` module, classifying `local` modules gives the subject no
further direct root, and `who` does not advise it. Where one is, a
classification can settle paths from other origins as well, or leave them, and
no report says which.

Reporting a removal condition as complete when an unowned path exists would
be the same class of error as under-reporting surface.

#### Rules

- `ownership_complete` is false iff some reachable external package is
  ownerless;
- when it is false, `surface` still runs, still ranks the roots it can
  attribute, and states on the same screen how much surface it could not;
- the §3.4 identity is checked only when `ownership_complete` is true **and**
  `S_X^local` is empty for every direct root `X`; when either condition fails
  the identity is not asserted, and the report states which one did;
- `S_X^local` is reported wherever it is non-empty, independently of
  `ownership_complete` — the two conditions are related but distinct;
- confirmatory corpus observations require `ownership_complete == true`
  (§14.4).

Incomplete attribution is a reportable state, not an error. Refusing to run
would be worse: the origin of the paths no direct root controls is exactly what
the user needs to be told about.

---

## 5. Category treatment

### 5.1 Standard library

Standard-library packages are excluded from all third-party metrics. They contribute to none of:

```text
packages lost
shared packages
external module counts
ownership rankings
```

A trivial `main` reaches dozens of stdlib packages; including them would dominate every output. An optional summary line may report the count:

```text
stdlib packages reachable: 119
```

### 5.2 `golang.org/x/*`

These are external modules and are counted as such. They are **grouped for interpretation**, never excluded and never silently discounted:

```text
Affected modules: 4
  golang.org/x/*: 3
  other external: 1
```

Grouping changes presentation only. It never changes a count, and it never implies a risk judgement.

The grouped counts are the standalone module counts of the third-party surface:
`surface`'s external-module and direct-root counts and `impact`'s affected and
fully-removed module counts, each split over the set that produced it. A module
is in the group when `golang.org/x/*` matches its path under §4.6's pattern
rule. The group is shown when empty. A per-root table cell, an inline count in
a sentence, a per-subject owner cardinality and the unclassified-local bucket
are not grouped. The breakdown must sum to the count it sits under, asserted at
runtime as §3.4's identity is.

---

## 6. Commands

### 6.1 CLI grammar

Subcommands only. Positional-only forms are not mixed with subcommand forms. For `impact` and `who`, at least two positional arguments are required: the last is the subject and all preceding arguments are patterns of `TARGET` (§4.3.1). These roles are assigned by position.

```bash
depmag surface TARGET
depmag impact  TARGET DIRECT_ROOT
depmag who     TARGET MODULE_OR_PACKAGE
```

Flags common to every command:

```text
--goos          GOOS for the analysis context
--goarch        GOARCH for the analysis context
--tags          build tags
--cgo           CGO_ENABLED: 0 or 1; empty is not given (§2.2.1)
--tests         exclude | include | only          (§10.2)
--config        ownership configuration file      (§4.6)
--allow-download  permit module and toolchain downloads (§9.2)
--json          machine-readable output
```

`who` additionally accepts:

```text
--module        resolve the subject as a module path
--package       resolve the subject as a package path
--packages      per-package owner detail for the subject   (§6.4)
--all-paths     every path per owner, not only one shortest   (§6.4)
```

A graph-affecting flag that disagrees with an inherited `GOFLAGS` setting is
rejected rather than resolved by precedence (§2.2.1).

Exit codes:

```text
0  analysis completed, and its result written in full
2  analysis or configuration error, or standard output could not be written in full
```

DepMag issues no verdicts, so it has no failure exit code.

A result is written in full when standard output accepted every byte of it
without reporting an error. Where it did not, what was written is not a
result, and the run exits 2, as text and with `--json`, also where part was
already written: standard error holds a message that begins `depmag: ` and
gives the error of the write, and DepMag writes nothing more to standard
output. A write to standard output that the system answers with a broken
pipe (`EPIPE`), as it does for a pipe whose reader has gone, ends the run by
SIGPIPE instead, and then there is no exit code. Failing to write to standard
error, with a broken pipe or any other error, does not change the exit code:
a run that exits 2 does so also where its error message is lost, and
§2.2.1's warning is no part of the result.

### 6.2 `surface`

Ranks direct roots by marginal package surface.

```bash
depmag surface ./cmd/server
```

```text
DepMag surface — ./cmd/server
linux/amd64, cgo=off, tests=excluded

Distinct third-party surface
  external packages: 528
  external modules:   78
  direct roots:         6

Ownership attribution
  complete

DIRECT ROOT                             REACH   LOST  SHARED   AFF  FULL
k8s.io/client-go                          342    301      41    33    32
google.golang.org/grpc                    111     71      40     4     2
github.com/aws/aws-sdk-go-v2/service/s3    66     66       0    11    11
go.opentelemetry.io/otel                   24     22       2     6     5
github.com/hashicorp/consul/api            19     18       1    17    17
github.com/prometheus/client_golang        38      7      31     5     4

  REACH   external packages this root reaches without re-entering the
          first-party closure (§3.4)  (= LOST + SHARED)
  LOST    packages lost if this target's direct-import edges to the root are cut
  SHARED  packages that remain reachable through other roots
          (label valid only while the reported S_X^local is empty for
           every root; otherwise the column splits — §4.8)
  AFF     modules losing at least one package
  FULL    modules losing every reachable package

  Every row satisfies REACH = LOST + SHARED.
  Rows overlap across roots; do not sum REACH, SHARED or AFF down the columns.
```

Default ordering:

```text
1. LOST descending
2. FULL descending
3. root path ascending
```

### 6.3 `impact`

Shows the marginal effect of ceasing direct imports of one direct root.

```bash
depmag impact ./cmd/server google.golang.org/grpc
```

```text
google.golang.org/grpc

Target
  ./cmd/server

Direct import edges
  2 first-party -> grpc package edges

After removing those direct-import edges

  Reachable packages   111
  Packages lost         71
  Retained              40
    through other roots 40
    via unresolved local 0

  Affected modules       4
  Modules fully removed  2

  Root module still reachable
    no

Retained modules
  golang.org/x/net
    also reachable through:
      github.com/prometheus/client_golang
      github.com/hashicorp/consul/api
```

The retained figure is always shown as its split (§4.8). When this root's
reported `S_X^local` is empty — the common case — a reporter may collapse the
two lines into a single `Shared packages` row using the "through other roots"
wording. It may not do so when that set is not empty. Where the two lines are
not collapsed, their labels depend on every root: where the reported
`S_X^local` of every root of the target is empty, the split has the labels of
the example above. Where some root's is not, the line of the part that another
direct root owns reads `through another direct root`, whatever the origins,
and the other line blames a local boundary only where every origin of the
unowned paths to every root's reported `S_X^local` is a `local` module (§4.8).

Under incomplete attribution `impact` runs normally and states the condition,
because the marginal effect of cutting this root's entry edges is still
exactly computable. So is which of the retained packages another direct root
owns: the split shows it. The rest are retained only along unowned paths, which
no direct root controls. With a `local` module as the only origin:

```text
Ownership attribution
  INCOMPLETE

Unresolved local boundaries
  example.com/foo  [go.work]

Ownerless external packages
  9  (every path to them leaves first-party code your target reaches
      on its own, through a local module, so no direct root owns them)

Resolve ownership in .depmag.json before relying on root-level rankings.
```

This is an excerpt of the screen for `google.golang.org/grpc`: the attribution
block, which `surface` prints for the same target too (§4.8). Below the direct
import edges, the same screen has the split:

```text
After removing those direct-import edges

  Reachable packages                  111
  Packages lost                        71
  Retained                             40
    through another direct root        28
    via an unresolved local boundary   12
```

Unless its two lines are collapsed, the split has these two labels where the
reported `S_X^local` of some root of the target is not empty and every origin
of the unowned paths to every root's reported `S_X^local` is a `local` module.
Where the reported `S_X^local` of every root is empty, it has the labels of
the example at the start of §6.3.

The 9 and the 12 are different packages. The 9 have no owner in the target, so
they are in no root's `R_X` and in no part of this split. The 12 are in this
root's `R_X`: this root was their only owner before the cut, and they survive
the cut along unowned paths. Each figure can be zero while the other is not
(§4.8). The figures are illustrative.

`LOST` remains valid in this state: it is derived from this root's entry edges
alone and does not depend on who owns the remainder.

`impact` accepts direct roots only. For a reachable module that is not a direct root:

```text
golang.org/x/net is reachable but is not a direct root for ./cmd/server.

Use:
  depmag who ./cmd/server golang.org/x/net
```

Overloading indirect subjects into `impact` would conflate two different questions.

### 6.4 `who`

Traces an indirect module or package back to the direct roots that keep it reachable.

```bash
depmag who ./cmd/server golang.org/x/net
depmag who ./cmd/server golang.org/x/net/http2
```

Subject resolution precedence:

```text
1. exact reachable package match   -> package query
2. exact reachable module match    -> module query
3. both match                      -> report ambiguity, require --package / --module
4. no match                        -> error, with near candidates if cheap to compute
```

Rules 1 and 2 match a reachable subject of any class. A first-party package or
module, a package or module of an unclassified `local` module, and a
standard-library package are all reachable matches, and asking about one is a
well-formed question, not an error. `who` answers it and exits 0 (§6.1). The
answer states that the subject is reachable, says what it is, and says that
`who` answers which third-party dependencies keep something reachable, which
is not a question about this subject. For a package or a module, what it is
means the class §4.3 gave the module. A standard-library package, which
belongs to no module §4.3 classifies, is named as a standard-library package
that belongs to no module, and a name whose package and module readings
differ in class is named with each reading's class (below). It reports no
owners, no package count and no removal condition, and no zero or empty list
in their place. `R_X` holds external packages only (§3.4), so no `R_X` can
contain such a subject: there is no root to list, and none over whose `R_X` a
removal condition is stated (below). A zero or an empty list in either place
would read as "no direct root keeps it reachable", which can be false: a
direct root that imports a `local` module keeps that module reachable
although no `R_X` contains it.

The package count is absent for a different reason. It is a figure of the
third-party code surface, which is what §1 scopes all three commands to; a
first-party or `local` module does not contribute to that surface (§2.3), and
a standard-library package is excluded from every metric over it (§5.1). The
question the user asked is well formed and is answered; what the count would
measure is not part of that answer. Reported as zero it would say instead
that none of the subject is reachable, which the answer's own first line
denies.

Under `--tests=only` the answer carries no test-only statement, since
`P_runtime` and `P_test_only` hold external packages only (§10.1).

Rule 3 is applied after the class of each reading is known. When both readings
match and neither is `external`, there is nothing to choose between: if the
two readings have one class the subject is answered as a module, as above,
and if their classes differ the answer names each reading with its class.
When exactly one reading is `external`, the ambiguity is reported and only
that reading's `--package` or `--module` form is offered. When both are
`external`, rule 3 applies as written.

Subject kind is never inferred from path shape or slash count.

Both forms are required because security findings name a module while traces name a package or symbol.

#### Shared subject

```text
Subject
  module golang.org/x/net

Reachable packages from this module
  14

Direct-root owners
  google.golang.org/grpc
    reaches 8 packages in this module
  github.com/prometheus/client_golang
    reaches 11 packages in this module
  github.com/hashicorp/consul/api
    reaches 4 packages in this module

Ownership
  shared by 3 direct roots

Removal condition
  No single root is sufficient. Under the current graph, all paths from these
  direct roots to golang.org/x/net must be eliminated before the module
  becomes unreachable from ./cmd/server.
```

Per-owner package counts overlap. The distinct total must be shown alongside them so `8 + 11 + 4` is not read as 23.

#### Sole-owned subject

```text
Subject
  module example.com/vulnerable

Reachable packages
  2

Direct-root owners
  k8s.io/client-go

Ownership
  sole owner: k8s.io/client-go   (ownership cardinality 1)

Removal condition
  Under the current graph, every path from k8s.io/client-go to this module
  must be eliminated before it becomes unreachable from the selected target.
```

#### Removal condition is mandatory

Listing owners is not sufficient. The user is asking what must stop happening for the dependency to disappear. Every `who` result for an external subject states that explicitly, including one that no `R_X` contains, whose condition is qualified (§4.8). `R_X` holds external packages only (§3.4), so an external subject is one an `R_X` can contain, whether or not any does, and its condition is stated over the roots whose `R_X` contains it. A first-party, `local` or standard-library subject is one no `R_X` can contain, so there are no such roots, and its answer states no condition (subject resolution, above).

Precision: the roots themselves need not be removed. Their *paths* to the subject must be eliminated, which may happen through an upgrade or a refactor. A complete result with exactly one owner says that every path from that owner must be eliminated, whether it has one or many, and does not say how many; for a package subject it reads "this package".

#### Paths

Default: one shortest explanatory path per owner.

```text
google.golang.org/grpc
  -> google.golang.org/grpc/internal/transport
  -> golang.org/x/net/http2
```

Exhaustive enumeration is available behind `--all-paths` and is never the
default. The flag is accepted for a package or a module subject and selects
no subject kind. It does not change subject resolution or ambiguity
handling, the owners or their order, the package counts, ownership, or
completeness, its boundaries and its origins: each is exactly as without the
flag. A
subject that is not external is answered exactly as without the flag, in
both formats. A subject that no direct root owns has the same screen as
without the flag: no path is listed for an owner that does not exist, and
none for a path no direct root controls, which the qualified removal
condition states (§4.8). On the screen the flag changes only how each
owner's paths are rendered and, in the one case below, the removal
sentence; everything else on the screen is as without the flag. In the
document every field written without the flag keeps its exact value, and
the flag adds only the fields §8.4 names for it.

Paths are defined on the analysis graph, whose nodes are packages at
variant identity (§10.2). Membership of `F0` is a property of a node, not of
a package path: a variant of a package can lie on a path while another node
of the same package is in `F0`. A path of an owner `X` is a sequence of
distinct nodes. It starts at the head of one of `X`'s entry edges and follows
import edges as `R_X`'s walk does (§3.4), so no node of it is in `F0`. Any
other node can lie on it, whatever its class: a `local` package, a
first-party package outside `F0`, or the head of another entry edge, of `X`
or of another root. Reaching a head does not of itself end a path or make it
that head's root's. A path ends at the first subject node it reaches: a node
of a package of the module, for a module subject, or a node of the package,
for a package subject.

A path is printed as the sequence of its nodes' package paths (§10.3).
Different nodes can print the same package path, so two paths of one owner
can print alike. Such paths are listed once, as one path, and an owner's
paths below are its paths as listed. Each owner's shortest path is exactly
the one reported without the flag: it is not chosen again from the listed
paths. It is one of them, and it has as many package paths as the first of
them in §8.4's order, which need not be the same path.

Every path is listed, with no cap and no truncation, and no threshold on
their number refuses the answer. On the screen and in the document each
owner's paths are in §8.4's order. Under `--tests=only` they are `G_test`'s
and are not projected (§10.2): they are the paths `--tests=include` lists,
including those through or ending at a runtime package, and an owner listed
with a count of zero keeps them.

Enumeration follows a node's imports only when the node is not a subject
node and some subject node can be reached from it without entering `F0`.
Which nodes qualify may be found once for the subject, by a walk back from
its nodes that does not enter `F0`, and shared by every owner, since all of
them use the same graph and the same `F0`. Pruning by plain reachability
does not meet this, since it counts routes through `F0`, and what lies
beyond an `F0` node belongs to whichever root crosses there (§3.4). No bound
is stated on the number of paths or on the work of listing them: both can
grow exponentially with the graph (§12). The screen is printed, and the
document written (§8.4), only once every owner's paths have been
enumerated.

On the screen, with the flag, each owner lists every path, each in the form
above, one after another, where without the flag it shows its one shortest
path:

```text
Direct-root owners
  corp.example/a
    reaches 1 package in this module
    every path:
      corp.example/a
        -> corp.example/y/p1
  corp.example/b
    reaches 2 packages in this module
    every path:
      corp.example/b
        -> corp.example/y/p1
      corp.example/b
        -> corp.example/y/p2
```

The removal condition is worded as without the flag, with one exception.
When the result is complete, it has exactly one owner, and that owner has
more than one listed path, the condition says that every listed path must be
eliminated. For a package subject it reads "this package":

```text
Removal condition
  Under the current graph, every listed path from k8s.io/client-go to this
  module must be eliminated before it becomes unreachable from the selected
  target.
```

With one listed path, the sole-owned sentence above is printed, also when
paths that print alike were merged into it. An incomplete result keeps its
qualified condition (§4.8), however many paths its owner has.

Module-level `who` summarizes at module granularity. Per-package detail is available behind `--packages`, for an external subject of either kind: one row for each package path of the subject's reported distinct packages, naming that package's `owners(p)` (§4.8), the union over its variants, and stating a package no direct root owns as ownerless rather than omitting it. A module subject has a row per such package; a package subject has one row, or none under `--tests=only` when it is not test-only. Rows are in ascending order of package path and the owners within a row in ascending order of root path, both compared byte by byte. Under `--tests=only` the rows are the projected packages and each owner set is `G_test`'s, not projected (§10.2), so an owner listed with a count of zero is named in no row. The detail adds no count of its own; the distinct total stays beside the per-owner counts. The owners' paths are as without `--packages`: one shortest path per owner, or with `--all-paths` every path (above). `--packages` selects no subject kind. A subject that is not external is answered as above, with or without the flag. `--json` writes the same document with or without `--packages`; a package's owners are read through §8.4's `distinct_packages` join.

---

## 7. Output rules

### 7.1 Never show `LOST` alone

Marginal impact is only interpretable as part of its partition.

A root whose surface is currently reachable through another root reports:

```text
LOST 0
```

That is the correct answer to *what happens if I cut the direct import today*. It is also easily misread as *this dependency is free*. It is not free; it is currently paid for by another root, and if that root disappears the same dependency jumps to its full reachable surface without changing at all.

Shown as a partition, the result is self-explanatory:

```text
REACH   71
LOST     0
SHARED  71
```

> **Rule: never display `LOST` without `REACH` and `SHARED` on the same row.**

### 7.2 Rows overlap; columns do not sum

Per-root `REACH` and `SHARED` sets overlap between roots. Summing them down a column produces a number larger than the distinct target surface. Every table that shows them states this.

`LOST` sets are pairwise disjoint (§3.4), and so are the retained-via-local
sets wherever the `SHARED` column splits (§4.8): `S_X^local` excludes every
package any other root reaches, so a package in one root's via-local column
appears in no other's. `REACH` and the retained-through-another-root column
overlap, and are what the rule above is about.

`AFF` counts modules, and it overlaps too. A module is affected under a root
when at least one of its packages is in that root's `L_X` (§3.5). `LOST` sets
are disjoint by package, not by module: two roots can each lose a different
package of one module, and that module then counts toward both roots' `AFF`.
Summing `AFF` down a column can therefore count one module more than once.
Every table that shows `AFF` states this.

### 7.3 No scores

DepMag emits no score, grade, risk rating, or efficiency percentage. Ratios may be shown as evidence:

```text
lost/reach: 71 / 111
```

but are never ranked on, and never converted into a judgement. Whether a dependency is worth its surface is a human decision.

### 7.4 The tool may reassure

A result showing that a root has small marginal impact is as valuable as one showing the opposite. Output tone must support both:

```text
"This root is the sole owner of a large surface."
"This root looks large by subtree, but most of its surface is already reachable
 through other roots."
```

DepMag is not a prosecutor. Both conclusions unlock decisions.

### 7.5 Measured or illustrative, never mixed

Every number in documentation and published material is either reproducible from a stated command, or explicitly labelled illustrative. Values derived from measured values by a stated identity — for example `SHARED = REACH − LOST` — are measured.

### 7.6 Every result carries its scope

Target and **effective** build context (§2.2.1) appear in every output format,
human and machine — including module mode, the tool tags, GOFIPS140, and the
identity of any `-modfile` or `-overlay` in effect.
Every result also reports its producer (§8.4), in both formats: the document's
`producer`, and on every screen the line directly below its title,
`  produced by DepMag VERSION`, followed by `, revision REVISION` where
`revision` is not null and by `, modified` where `modified` is true, with
VERSION the `version` or, where it is null, `(version not reported)`. The
producer is not part of a result's scope or identity.

### 7.7 Findings are reported, in both formats

A configuration problem that is recorded rather than fatal (§4.6) appears in
the human summary and in the machine-readable result.

This is not presentation. Those problems stopped being errors on the argument
that a recorded finding is also a signal; a finding nobody sees would be the
silence rejection was meant to prevent, with the rejection removed as well.

---

## 8. Data model

```go
type PackageID string
type ModuleID  string

type OwnershipClass string // "first-party" | "external" | "local"

type Package struct {
    Path    string
    Module  ModuleID
    Imports []PackageID
}

type Module struct {
    Path      string
    Version   string
    Ownership OwnershipClass

    // DecidedBy is complete: every module carries exactly one value, so none
    // is classified without a stated reason. The five cover every
    // classification basis in §4.3; the two replace rows share one value,
    // because the inside/outside distinction is a display concern (§9.4) and
    // does not split the enum.
    //
    //   target             owns at least one package matched by the target
    //   version            resolved at a version
    //   assertion          an ownership rule matched it
    //   workspace-member   a go.work member owning no matched package
    //   replace-local      resolves to a directory through replace
    //
    // The last two decide nothing about ownership: both mean the class is
    // local, and they say WHY the module stayed in the unresolved local set
    // (§4.4) rather than who owns it. Principle 9 is intact - only a
    // target-owning module, a version resolution, or a user assertion decides
    // an ownership class, and none of those is what these two record.
    DecidedBy string

    // Rules is present only when DecidedBy is "assertion", and is then
    // non-empty: every matched same-class assertion, in canonical rule order
    // (§4.6). Omitted entirely otherwise - an empty list is not a value here.
    //
    // An admitted assertion sets DecidedBy even when the resulting class
    // equals the default. Once a person has written a rule that matches a
    // module, that rule is why it is classified as it is; the default merely
    // agreed.
    Rules []OwnershipRule
}

// OwnershipRule is one assertion as the file states it.
type OwnershipRule struct {
    Class   string // "first_party" | "external"
    Pattern string
}

// ClassificationFindings are the problems §4.6 records rather than rejects.
// They are per analysis, because a rule inert in this target may decide in
// another target of the same module.
type ClassificationFindings struct {
    // UnmatchedRules matched no module in this target's graph.
    UnmatchedRules []OwnershipRule

    // Overlapping is stated on the module rather than on a rule. On a module
    // it is symmetric; on a rule it would require naming "the redundant one",
    // which is the precedence §4.6 declines to invent.
    Overlapping []OverlappingMatch
}

type OverlappingMatch struct {
    Module ModuleID
    Rules  []OwnershipRule // canonical rule order
}

type Graph struct {
    Packages map[PackageID]Package
    Reverse  map[PackageID][]PackageID

    FirstPartyClosure map[PackageID]bool   // F0, §2.4
}

// MatchedPackages is the target resolved to packages: the seed of F0 (§2.4),
// the source of the first-party modules (§4.3.1) and of the configuration
// candidate roots (§4.6). It lives on the collection result beside the
// patterns it resolves, because the seed and the patterns are one fact.
//
// It is NOT a bool on Package: in a hand-built graph every unmarked package
// would default to matched, which is the state that makes a wrong F0 look
// right — a silent failure in the permissive direction.
//
//   MatchedPackages = { p : p.Match is non-empty }
//                   ∪ { p : p.ForTest names a matched package ∧ ¬p.DepOnly }
//
// Clause 2 compares against BASE import paths; the bracketed display form is
// never parsed (§10.3). It is required: an external test package such as
// `p_test [p.test]` carries no Match, and without it everything that package
// imports is reported ownerless under §4.8 while being attributable.
//
// The generated test binary `<pkg>.test` carries neither Match nor ForTest
// and is a graph node, not a seed. That exclusion and clause 2 stand or fall
// together: excluding the binary removes nothing from F0 only because clause
// 2 already seeds the variants.
type MatchedPackages []PackageID

// Per-pattern provenance — which pattern matched which package — is retained
// internally and is NOT emitted. It is what makes the per-pattern zero-match
// rule of §4.3.1 implementable, and Match is the only structured signal
// carrying it. It must tolerate duplicates: measured, `go list -json ./m ./m`
// reports Match=["./m","./m"].

type Attribution struct {
    Complete                  bool         // no reachable external package is ownerless
    OwnerlessPackages         []PackageID
    UnresolvedLocalBoundaries []ModuleID   // the local_module entries of OwnerlessOrigins
    OwnerlessOrigins          []Origin     // of the paths to OwnerlessPackages
}

// Origin is where a path that no direct root controls comes from (§4.8). Path
// is a module path for local_module, and a package path otherwise.
type Origin struct {
    Kind string // "local_module", "matched_package" or "standard_package"
    Path string
}

type DirectRoot struct {
    Module     ModuleID
    EntryEdges []Edge
}

// ConfigRef identifies the selected ownership configuration (§4.6).
// A nil *ConfigRef means no configuration was selected, which is distinct
// from a selected file with no declared rules, which asserts nothing.
type ConfigRef struct {
    // Sources is non-empty and ordered: workspace, then module origins by
    // module path, then explicit. One file may be reached by several origins.
    Sources []ConfigSource

    // Path is relative to the analysis root, and is omitted entirely when the
    // file lies outside it. Never absolute.
    Path string

    // Digest is the full sha256 of the bytes read, lower-case hex, no prefix.
    Digest string

    // DeclaredRules are the assertions the file states, in canonical rule
    // order (below). What actually classified a module is the derived
    // applied view, which classification produces; it is not stored here.
    DeclaredRules []OwnershipRule
}

type ConfigSource struct {
    Kind  string   // "workspace" | "module" | "explicit"
    Owner ModuleID // set only when Kind is "module"
}
```

#### Canonical rule order

"File order" is ambiguous: `ownership` is a JSON object and the order of its
keys carries no meaning. The canonical order is fixed instead:

```text
every first_party rule, in the order of its array
then every external rule, in the order of its array
```

`DeclaredRules`, the derived views below, and a module's `Rules` all use it, so
they are filters of one sequence rather than three orderings that could
disagree.

#### Derived views

Each declared rule is in exactly one of two states for a given target, and the
two partition `DeclaredRules`:

```text
applied                matched at least one module in this target's graph
unmatched_for_target   matched none
```

Two, not three: a rule that matches a module applies to it, whether or not
another rule matches it too. There is no state in which a matching rule fails
to apply.

The machine-readable result presents the following; §8.4 gives the rest of the document:

```text
config.declared_rules          [ { class, pattern } ]   canonical rule order
classification.applied_rules   [ { class, pattern } ]   filter of the above
findings.unmatched_rules       [ { class, pattern } ]   the complement
findings.overlapping           [ { module, rules[] } ]  by module path
module.decided_by              one of the five values
module.rules                   [ { class, pattern } ]   only when decided_by
                                                        is assertion

classification.excluded_by_rule
      [ { rule: { class, pattern }, modules, packages } ]   applied-rule order
classification.excluded_total
      { modules, packages }                                 the distinct union
```

`excluded_by_rule` carries the figures of `excluded_by_rule(r)` as defined
above, one row per applied rule and in the same order, and `excluded_total`
carries its union. The sets themselves are not emitted. What a reader can act
on is the figure, and a per-rule package list would invite exactly the summing
the definition forbids; the union is the only figure comparable with a surface
count.

`declared_rules` sits under `config` because it is a property of the file.
Everything else is a property of *this* analysis, which is why none of it joins
the configuration there: putting a target-scoped view under `config` would blur
the distinction the section above insists on.

`classification` carries what applying the rules produced — `applied_rules`,
and the figures `excluded_by_rule` and `excluded_total`. `findings` carries
exactly the two problems §4.6 records, an unmatched rule and an overlap, so it
is what §7.7 requires in output and it mirrors `ClassificationFindings` field
for field.

`applied_rules` and `unmatched_rules` are derived from `declared_rules` and
per-module provenance, presented for the reader rather than stored twice
(§16 principle 24). Provenance lives on the module because the question is
asked module-first: *why is this module classified this way*. The other
direction — which modules a rule decided — is derived from the same data.

#### Empty is stated, not implied

Each classification-related list below is omitted only when another field of
the same result already determines that it is empty. Otherwise it is emitted,
empty as `[]`. The rule governs these six lists and no others: import and
dependency arrays elsewhere in the model keep whatever this specification
already says about them.

```text
config.declared_rules            emitted, [] when the file asserts nothing
classification.applied_rules     emitted, [] when no rule decided a module
classification.excluded_by_rule  emitted, [] when no rule was applied
findings.unmatched_rules         emitted, [] when every rule matched
findings.overlapping             emitted, [] when no module was claimed twice
module.rules                     omitted unless decided_by is assertion
```

`excluded_total` is an object rather than a list and is always present, zeroes
included. An applied rule that excluded nothing is the ordinary case for a
promotion out of `local`, and a missing total would read as an analysis that
did not compute one.

Only `module.rules` is omitted, and only because `decided_by` already carries
the fact: emitting `[]` beside a `decided_by` of `version` would encode the
same thing twice, which principle 24 forbids. Nothing plays that role for the
other four, so their emptiness has to be said. `[]` is the reassurance of
principle 22 — *checked, and there was nothing* — while an absent field is
indistinguishable from a field this version does not produce.

A `config` that is absent entirely still means no configuration was selected,
which is not the same as one that declares nothing.

#### `matched_packages`

The matched set enters canonical JSON as `matched_packages`, in canonical
package order — ascending by `PackageID` at variant identity, compared byte
by byte — and is **never empty in a successful result**. That is an
assertable runtime invariant alongside `REACH = LOST + SHARED` (§3.4), not a
formatting convention, so the *empty is stated, not implied* rule above does
not govern it: an empty `matched_packages` is a defect, not a value.

It is emitted at **variant identity** and is exempt from §10.3's
reporting-boundary aggregation — `p`, `p [p.test]` and `p_test [p.test]`
appear as distinct entries. Aggregating them would erase the distinction the
two seed clauses draw, and a reader checking the shape of `F0` needs to see
which clause seeded what.

Which clause seeds which, since the pairing is easy to state backwards:
`p` **and** `p [p.test]` are both clause 1, because `Match` is inherited by
the synthetic variant. `p_test [p.test]` carries no `Match` and is the clause-2
seed. The two clauses therefore separate the external test package from the
base package and its rebuilt variant — not `p` from `p [p.test]`.

This is stated because §10.3, read alone, says to merge them.

It is part of the result's identity, like the build context, and is therefore
**not projected** under `--tests=only` (§10.2).

### 8.1 Impact result

One source of truth per fact. Views are derived, never stored in parallel.

```go
type ImpactResult struct {
    Root              ModuleID
    EntryEdgesRemoved []Edge

    ReachablePackages []PackageID   // R_X
    LostPackages      []PackageID   // L_X
    RetainedByRoot    []PackageID   // S_X^root
    RetainedViaLocal  []PackageID   // S_X^local: retained through no other direct root
    RetainedOrigins   []Origin      // of the unowned paths to RetainedViaLocal (§4.8)

    // SharedPackages() = RetainedByRoot ∪ RetainedViaLocal = S_X

    Modules []ModuleImpact

    RootStillReachable bool
    RootOwnersAfter    []ModuleID
}

type ModuleImpact struct {
    Module         ModuleID
    PackagesBefore int
    PackagesAfter  int
    PackagesLost   int
    FullyRemoved   bool
}

func (r ImpactResult) SharedPackages() []PackageID       // RetainedByRoot ∪ RetainedViaLocal
func (r ImpactResult) AffectedModules() []ModuleID      // PackagesLost > 0
func (r ImpactResult) FullyRemovedModules() []ModuleID  // FullyRemoved
```

`len(ReachablePackages) == len(LostPackages) + len(RetainedByRoot) + len(RetainedViaLocal)`
is an invariant the type asserts, not a coincidence reporters maintain.

### 8.2 Ownership result

```go
type OwnershipResult struct {
    SubjectKind string   // "module" | "package"
    Subject     string

    DistinctPackages []PackageID
    Owners           []OwnerResult

    // len(Owners) >= 2. It does not select --all-paths, and --all-paths
    // does not change it. It is not by itself the removal condition,
    // which also depends on Complete (§4.8, §6.4).
    RequiresAllOwnershipPaths bool

    Complete            bool         // no unowned path reaches the subject
    UnresolvedBoundaries []ModuleID  // the local_module entries of UnownedPathOrigins
    UnownedPathOrigins   []Origin    // of the unowned paths to the subject (§4.8)
}

type OwnerResult struct {
    Root                   ModuleID
    SubjectPackagesReached int
    ShortestPath           []PackageID
    Paths                  [][]PackageID // only with --all-paths: every path (§6.4)
}
```

### 8.3 Reporting boundary

Analysis never depends on reporting. Result types are the interface between them, and terminal formatting never leaks into the model. JSON exposes the same semantic objects the text reporter consumes.

### 8.4 Machine-readable documents

This section completes the machine-readable result whose classification views
§8 lists under *Derived views*.

`--json` writes one document, and only when the command exits 0. A run that
exits 2 writes none, so no document holds a partial or unbalanced result.
Where the run exits 2 because standard output did not take the document in
full (§6.1), the bytes it did take are not a document, even where they parse
as JSON: the exit code tells the two apart, and the bytes need not.

A document is one envelope and exactly one payload. The envelope carries what
every result carries: `schema_version`, `producer` (below), `target`, `target_locations` (§9.4),
`effective_context` (§2.2.1,
§7.6), `config` (absent when none was selected, §8), `classification`,
`findings` (§7.7), `matched_packages`, `first_party_modules` (§4.3.1's set, the
modules owning a matched package), `modules`, and §4.8's `ownership_complete`,
`unresolved_local_boundaries`, `ownerless_external_packages` and
`ownerless_origins`. A module
record carries §4.6's `module`, `class`, `decided_by` and `rules`, its
`version`, and `replace`, which is `null` on a module that is not replaced
and otherwise has `path`, `version`, `rel_dir` and `path_withheld`. A module
replacement sets `path` and `version`. A directory replacement never sets
`path`, which the Go command reports as written and which §9.4 keeps out of
canonical output where it is absolute. It always carries `path_withheld`:
false where canonical output displays a path for it, and `rel_dir` is then
that path, relative and without a leading `./`; true where canonical output
displays none, and `rel_dir` is then `null`. Which of the two a replacement
gets is §9.4's rule and is not restated here. Every other field it does not
set is `null`, so `path_withheld` is a boolean on a directory replacement and
`null` on a module one. The payload is the command's own, under the key
`surface`, `impact` or `who`. A field §8, §8.1 or §8.2 declares is named,
where emitted, by the snake_case spelling of
its name unless this specification names it otherwise.

A result's identity is its `target`, `effective_context`, `matched_packages`,
`first_party_modules` and the configuration's `digest`. A join between
documents, below, needs their identities equal field for field.
Comparability is the weaker relation, and the sections that rule it are
§2.2.2 for `effective_context`'s graph-affecting inputs, where a toolchain
difference is a warning, never silently ignored but not a hard
incompatibility; §10.2 for its `tests` policy, one mode against another;
§4.3.1 for the first-party set; and §4.7 for the assertions.
`schema_version` is one integer for the whole document, whatever the
command. It says what shape a document has, and never that two results are
comparable.
Version 1 is the shape this section states. A version-1 document without
`producer`, or without `target_locations`, has an earlier shape of version 1 and is not
malformed, and a reader of version 1 requires neither. The same holds of one
without `ownerless_origins`, `retained_origins` or `unowned_path_origins`: it
leaves the origins (§4.8) unreported. Their absence does not say that there are
none, or that a `local` module retains anything. One whose `effective_context`
has no `tool_tags` leaves the tool tags (§2.2.1) unreported, where `[]` reports
that there are none, and one whose `effective_context` has no `gofips140` leaves
GOFIPS140 unreported.

`producer` reports the build information the Go toolchain recorded in the DepMag
program that wrote the document: `version`, the DepMag module's version as
recorded, `(devel)` included; `revision`, the commit the build recorded; and
`modified`, whether the build recorded its tree as modified. `version` and
`revision` are strings and `modified` a boolean, each `null` where the build
recorded none. Where DepMag was built as a replaced module of another module's
build, `version` is `null`: the version that build requires is not reported as
DepMag's. This metadata is not proof that the compiled source corresponds to the
named revision or release. `producer` is informational. It is not part of a
result's identity: different producer versions do not, by themselves, make two
results incomparable, and producer information does not establish comparability.
It is neither `effective_context.toolchain`, the Go toolchain that ran the
analysis, nor the version of an analysed module.

Every list is emitted, `[]` when empty, except `module.rules` (§8), an
owner's `paths`, which is present only beside `paths_reported` (below), and
the lists a `not_third_party` answer does not carry (below). A field with no
value is `null`, not omitted: an unversioned module's `version`, an
unreplaced module's `replace`, a standard-library package's `module`. The
exceptions are `config` and its `path`, omitted by §8, a source's `owner`,
which §8 sets only on a module source, and `test_only` and `paths_reported`
(below); a `not_third_party` answer carries only its own fields. Package
lists are in canonical package order (§8), module lists in module-path
order, `roots` and `owners` by root, module rows by module, edges by tail
then head, origins by `kind` and then `path`, each compared byte by byte, and
`shortest_path` and each path in `paths` in path order, from
the head of an entry edge to the subject. The paths in one `paths` list are
in ascending order: fewer package paths first, then, at the first position
where two paths differ, by the package paths there, compared byte by byte.

`modules` is in the envelope because classification is stated module-first.
`packages` is in the `surface` payload only. It is the graph: every package
record the load returned, each with `id`, `path`, `module`, `standard`,
`imports` and `for_test` (§10.3), at variant identity like
`matched_packages` and, like the graph, never projected (§10.2). Every other
package identifier in a payload is an underlying package path (§10.3), which
may stand for several variant nodes. Apart from a `not_third_party` reading's
`module`, an `impact` or `who` payload does not say which module a package
belongs to, and an `impact` payload carries no owner sets. What those screens
read beyond their payload is in the `surface` document with the same identity
(§8.3): a package's module and variants from `packages`, matched on `path`,
and, for a package in a payload's `reachable_packages`, `lost_packages`,
`retained_by_root`, `retained_via_local` or `distinct_packages`, `owners(p)`
as the roots whose `reachable_packages` contain `p` (§4.8). The join does not
reach an entry edge's ends, a `shortest_path` or a path in `paths`, which are
not projected.

The `surface` payload carries `packages`, §6.2's `external_modules` count
under §14.4's name, and under `roots` one row per direct root, in `root`
order (§6.2's ordering and §10.2's "sorted last" order the table): `root`,
`reachable_packages`, `lost_packages`, `retained_by_root`,
`retained_via_local`, `retained_origins`, `shared`, `affected_modules` and
`fully_removed_modules`, the per-root quantities of §14.4 and the origins (§4.8)
of the unowned paths to the row's `retained_via_local`. An origin is
`{ kind, path }`, and one list holds each once. The lists are per row and per
target: which package an origin leads to is not in them. The `impact`
payload is the same row for the named root, with what the table does not
show: `entry_edges_removed`, each edge `{ from, to }` with its tail in `F0`
(§2.6); §3.5's per-module accounting, §8.1's `Modules`, emitted as
`module_impact`; and §3.3's `root_still_reachable` and `root_owners_after`.

Under `--tests=only` the reported sets are projected (§10.2): the rows, the
module rows, `external_modules`, `root_still_reachable`, `root_owners_after`
and `ownerless_external_packages`. `ownerless_origins` and each row's
`retained_origins` hold the origins of the unowned paths to the projected
packages, and `unresolved_local_boundaries` the `local_module` ones of the first.
`ownership_complete` is not projected; it is judged on everything the target
reaches with its tests. Nor is `entry_edges_removed`: it names the cut, made
in `G_test`, so a root can carry edges beside an empty projected
`reachable_packages`.

`affected_modules` and `fully_removed_modules` are derived from the per-module
accounting by §3.5's two predicates, presented for the reader rather than
stored twice (§16 principle 24): a consumer recomputing them restates §3.5,
and a wrong restatement fails silently. `SharedPackages()` is not emitted. It
is the union of `retained_by_root` and `retained_via_local`, so it saves no
rule, and a third list beside them invites the addition that `excluded_by_rule`
withholds its sets to prevent. Its count, `shared`, is emitted, because §3.4
names `SHARED` a reported quantity beside `REACH` and `LOST`; each of the three
is emitted as its set or, where its set is not, as its count. Beyond those
three, a view is emitted when deriving it from the document would restate a
rule of this specification, as §3.5's predicates are, and not when it is a
union or a count of what the document already carries. So `external_modules`
is emitted, since which packages are ownerless is in no document (§4.8 emits
their count) and recovering them restates reachability, under `--tests=only`
from a `P_runtime` no document carries; and the target's external package
count is not: it is the distinct packages of the
rows' `reachable_packages` plus `ownerless_external_packages`. §5.2's grouping
is presentation and is not emitted.

`REACH = LOST + SHARED` is not restated. §3.4 requires the producer to assert
it at runtime, and a run that fails the assertion writes no document; restated,
it would ask the consumer to re-verify what the producer has enforced. §7.1 is
a display rule and does not reach a document. `shared` is a quantity §3.4
names; the equation is an assertion about the producer.

A module row's `packages_before` and `packages_after` count the target's
reported external packages of that module, its test-only ones under
`--tests=only`, before and after the cut, not the root's own reach (§3.5). No
document carries a caveat against summing them: only the `impact` payload
carries module rows, for one root, so rows of two roots never share a
document.

Module paths are the join key between documents with the same identity:
`root`, `module`, the module lists and a module `subject` are all module
paths, and a package `subject` matches `path` in `packages`. A module path
names one module within one analysis; across other documents it can name
different versions, and each document's module record gives its `version`.

The `who` payload has two shapes, told apart by `answer`, which every `who`
payload carries:

- `"owners"`: an external subject. §8.2's result as reported, with
  `subject_kind` and `subject`. Under `--tests=only`, `distinct_packages` and
  each owner's `subject_packages_reached` are projected (§10.2), so an owner
  can reach 0, and `test_only` states whether no package of the subject is in
  `P_runtime`; in other modes `test_only` is omitted, as `effective_context`
  determines. §8.2's `Complete`, `UnresolvedBoundaries` and
  `UnownedPathOrigins` are emitted as `all_paths_root_owned`,
  `unowned_path_boundaries` and `unowned_path_origins`. They are about paths
  to this subject, while §4.8's `ownership_complete`,
  `unresolved_local_boundaries` and `ownerless_origins`, in the same envelope,
  are about ownerless packages in the target. A subject with root owners can
  still be reachable
  along a path no root controls (§4.8, "Too narrow"), so `all_paths_root_owned`
  can be false where `ownership_complete` is true.
  Each owner's `shortest_path` is its one shortest path (§6.4). With
  `--all-paths` the payload also carries `paths_reported`, whose only value
  is `"all"`, and every owner carries `paths`, the list of its paths (§6.4),
  each a list of package paths. Those two are additions: for otherwise
  identical invocations every other field keeps the exact value it has
  without the flag. In particular each owner's `shortest_path` is exactly
  its value without the flag, not a path chosen again from `paths`. It is
  one of the owner's `paths` and has as many entries as the first of them,
  which need not be the same path. Without the flag neither added field is
  present. `paths_reported` is on the payload and not in
  `effective_context`, because the flag selects what is reported and does
  not change the graph. It is present whatever the number of owners, so a
  subject with none has `owners: []` beside it. Under `--tests=only`,
  `paths` is not projected (§10.2). `requires_all_ownership_paths` is the
  same with or without the flag. It is true where the subject has two owners
  or more; false does not say that eliminating one path is enough. A
  `not_third_party` answer carries neither field.
- `"not_third_party"`: a reachable subject that is not external (§6.4). It
  carries `subject` and `readings`, one per reading the answer names, package
  first: `{ "kind": "package", "module": M }`, with `M` null for a
  standard-library package, which belongs to no module, or
  `{ "kind": "module" }`. A reading's class is its module's `class` in
  `modules`, not repeated here (§16 principle 24). It carries no owners, no
  package count and no removal condition, and no zero or empty list in their
  place (§6.4).

`answer` is the discriminator, not `subject_kind`: a name whose two readings
differ in class has no single kind.

Nothing else is emitted: not `F0`, the per-pattern provenance (§8), the
analysis-level results the reported ones are built from (§10.3), Go's `Main`
flag, which decides nothing (§4.3.1), or the Go command's load errors, whose
text is not normalized (§9.4).

---

## 9. Acquisition

The Go command is the compatibility boundary. DepMag does not reimplement module resolution, build-tag evaluation, vendor selection, or workspace semantics.

```bash
go env  -json
go list -pgo=off -deps -json <target>        # -pgo=off: §16 principle 26
go list -pgo=off -deps -test -json <target>  # test surface, §10
go list -m -f '{{context.ToolTags}}'         # tool tags, §2.2.1
```

`go list -deps -json` provides, per package: `ImportPath`, `Imports`, `Deps`,
`Standard`, `Match`, `DepOnly`, `ForTest`, and a `Module` pointer carrying
path, version, and replacement state. That is sufficient for the package
graph, the stdlib/external split, package-to-module mapping, the matched set
(§8), and ownership classification.

**A failed load is not analysed.** `go list` is run without `-e`, and a
non-zero exit is the guard against a truncated graph. A `go list` that exits
non-zero can still print records, among them a package that failed to load,
with its `Imports` cut short and its dependencies absent; analysing them
would under-report third-party surface, which §4.1 calls a defect. So on a
non-zero exit DepMag reads none of the records `go list` printed on standard
output, and exits 2 with no result.
Passing `-e`, or reading the records a failed invocation printed, changes this
rule, and the change must state what guards against the truncated graph
instead.

**The tool tags.** `go list -m`, the last command above, prints the tool tags
(§2.2.1) of the Go command's build context. It names no module and loads no
package, so it takes no `-pgo`, and §9.1's rule on module queries is not about
it. It runs once for each load whose records are analysed, after that load has
succeeded and its target is accepted, in that load's folder and under its
settings. In a workspace it prints the list once for each member, and the lists
must be equal. `--tests=only` has two such loads (§10.1), whose lists must be
equal too, and the result records that one list. Where the command fails, or
prints anything but one list or equal ones, or the two loads' lists differ, the
run exits 2 with no result.

**GOFIPS140.** Its value (§2.2.1) is the one `go env -json`, the first command
above, reports in the folder of the load. No command is added for it. The two
loads of `--tests=only` must have equal values. Where `go env -json` fails or
reports no value, or the two loads' values differ, the run exits 2 with no
result.

`Match` and `DepOnly` are both load-bearing and neither substitutes for the
other: `Match` is inherited by a synthetic variant and `DepOnly` is not.
Measured under `./...`, `example.com/app/b` carries `Match=["./..."]` with
`DepOnly=false` while `example.com/app/b [a.test]` carries the same `Match`
with `DepOnly=true`.

`Match` reports the **canonical form** of the pattern that matched the record,
not the string the user typed. Every spelling that reaches a reserved name
reports that reserved name, whatever route it took, which is why §2.1's stage 2
is anchored on it rather than on a mirror of the toolchain's normalisation.

**Toolchain floor.** DepMag is built with Go 1.26.3 or later: that is the
`go` directive of DepMag's own `go.mod`, since no older toolchain can build
it. It is a floor on the toolchain that builds DepMag, not on the toolchain
DepMag invokes. The CI matrix runs the Go versions
`.github/workflows/check.yml` names, and on each asserts `Match` on real
`go list` records, so a green run confirms `Match` on those versions and no
others. Neither the first Go version to emit `Match` nor a minimum for the
invoked toolchain is established here. The failure direction is safe: with `Match` absent every
pattern is reported unresolved and the tool exits 2 — a total outage rather
than a wrong result. GOFIPS140 (§2.2.1) is the same: the first Go version whose
`go env -json` reports it is not established here, and a Go command that does
not report it makes every run that analyses a target exit 2 with no result.

### 9.1 `go list -m all` is not on the default path

`go list -m all` returns the full active module build list, including modules
contributing no packages to the selected target. That is precisely the
repository-wide view this specification avoids, and it costs latency and
cache pressure for data already present in `Package.Module`.

Module attribution comes from the target's package records. Targeted module
queries are issued only when a specific field is genuinely absent, never as a
routine collection step.

### 9.1.1 Order within acquisition

Ownership configuration discovery (§4.6) needs the module roots of matched
packages. Those exist only after `go list` has run, and rest on `Module.Dir`,
which canonicalization removes. Acquisition therefore proceeds:

```text
go list raw
  -> reserved-name and anchor check on reported Match values (§2.1, stage 2)
  -> target zero-match check, per pattern (§4.3.1), then the vendor-directory refusal, per pattern (§9.4)
  -> identify matched packages and their owning module roots
  -> the cache stop's check (§9.4), once the target is known to have
     matched a package that belongs to a module (§4.3.1)
  -> discover configuration candidates
  -> read and hash the selected configuration, once
  -> label each target pattern outside the analysis root, in typed order
     (§9.4); a pattern that matched a package placed in a module its import
     path is not within stops the run
  -> strip machine-local paths
```

Stage 2 runs **before** the zero-match check, and the order is not cosmetic.
For a spelling such as `all\` both fire, and whichever runs first supplies the
diagnostic. Stage 2 first yields *reserved name*, which is true; the zero-match
check first yields *unresolved pattern*, which is false — the pattern matched
packages. Running stage 2 second would waste that true diagnostic. It would
not weaken stage 2's protection, which holds wherever in the order it runs.

On a stage-2 rejection the records are discarded and the process exits 2
**without building the matched set**, so resolving in order to reject hands
nothing to the analysis. Stage 2 resolves under the §9.2 execution contract
like any other acquisition invocation: a rejected pattern on a cold cache
fails offline with a diagnostic rather than downloading.

One boundary, stated so it is not discovered: a reserved name matching no
packages produces a warning, exit 0 and *zero records*, so stage 2 never sees
it. In the specified system stage 1 has already rejected the bare names
pre-invocation; the boundary is reached only by a spelling stage 1 misses
whose canonical form also matches nothing, and the zero-match check rejects
that as unresolved. Either way there are no records to seed a matched set
with — but the claim that stage 2 sees every rejected spelling is false and is
not made.

No second collection is required.

Graph-dependent validation of the configuration (§4.6) runs after this, against
the target-scoped graph, and before any module is classified. Not against a
repository-wide module set: a rule's effect is a property of the analysis, and
judging it against modules this target does not reach would report on a program
nobody asked about.

After graph-dependent validation succeeds, and after every collection
the run takes, the packages the run's listings hold, those only
imported included, are checked against the module the Go command places
each in, immediately before a result is returned; §9.4 says which
packages are not compared.

Validation completes before classification begins, collects every fatal finding
rather than stopping at the first, and on any fatal finding exits 2 with no
result. A partially classified result would be worse than none: it reports a
surface computed under a configuration already judged unusable.

Fatal findings are reported in this order:

```text
1. by module path, ascending
2. within a module, by finding type:
     a. matched by patterns of both classes
     b. target-owning module asserted external
3. within a finding, rules in canonical rule order
```

One module can produce both. A target-owning module matched by a `first_party`
rule and an `external` rule satisfies (a), and the same `external` rule makes it
satisfy (b). Both are reported: suppressing the second would mean fixing one to
discover the other, two rounds where the information for one already existed.

### 9.2 Offline by default

The default path performs **no network access**. `-mod=readonly` does not
provide this: it prevents `go.mod` and `go.sum` from being written, but the Go
command may still download modules missing from the local cache, and with
`GOTOOLCHAIN=auto` it may download a newer toolchain required by `go.mod` or
`go.work`.

The default execution contract is therefore explicit:

```text
GOPROXY=off
GONOPROXY=none
GOSUMDB=off
GOTOOLCHAIN=local
```

with the repository-mutation guarantee preserved separately (§9.3).

When required source or toolchain is unavailable locally, DepMag fails with a
clear diagnostic naming what is missing. It never downloads silently.

Downloads are available only under explicit opt-in:

```bash
depmag ... --allow-download
```

which restores the user's normal Go environment for that invocation.

Where a value cannot be determined offline, an honest unknown is preferred to
a fetch:

```text
importable packages: unknown (module source unavailable)
```

### 9.3 Module mode and repository mutation

Analysis never modifies the repository. The collector writes neither `go.mod`
nor `go.sum`.

Module mode is not a fixed flag; it follows the build context, which includes
vendor mode:

```text
vendor context detected  ->  -mod=vendor
otherwise                ->  -mod=readonly
```

Forcing `-mod=readonly` in a vendored repository would analyze a different
graph from the one that project actually builds.

Where an inherited `GOFLAGS` setting disagrees with the detected mode, the
invocation is rejected per §2.2.1 rather than resolved by precedence.
Non-graph-affecting `GOFLAGS` entries are preserved, except the ten entries
§2.2.1 refuses at every value.

When a project cannot be resolved in the applicable mode, DepMag reports a
diagnostic rather than relaxing the mode.

### 9.4 Path normalization

`go list -json` emits machine-local absolute paths (`Dir`, `Root`, `GoMod`, `Replace.Dir`). These must be stripped or normalized at the collection boundary and must never reach canonical output.

Canonical output excludes:

```text
absolute package and module directories
GOROOT
module-cache paths
workspace absolute paths
hostnames
timestamps
```

A `replace` target inside the analysis root (§2.2) is displayed as a path relative to it. A `replace` target outside the analysis root is displayed without a path in canonical output, in its module's record and line, even where the same directory, typed as a target, has its relative path written beside its label (below); an error message may name it. A result is what a run that exits 0 prints on standard output, the screen or the document, suggested commands included; an error message is what a run that exits 2 writes to standard error, which is all it prints (§9), except where it exits 2 because standard output could not be written in full (§6.1). What standard output took is then the beginning of what it would have printed, is neither a result nor an error message, and shows none of the paths that a result never shows. The warning a run that exits 0 can write to standard error (§2.2.1) is neither a result nor an error message. It shows no `GOFLAGS` entry's value, and withholds a flag's name that §2.2.1 does not let it print, so it shows no path spelled with a separator. A result never shows absolutely any of these paths, whoever wrote them: a package or module directory, GOROOT, the module cache, the Go command's build or work directory, a `replace` target, the location of a configuration, `-modfile` or `-overlay` file, the analysis root, the working directory, the home directory and a repository root. Inside the analysis root one may be shown relative to it, as this section and §2.2.1 provide. Outside it, one is shown only as a target: as the path below a module's or a member's folder in the label of a `...` pattern that a folder names, as the relative path written beside the label of a target outside the analysis root, however far that path climbs, and as a suggested command's target, written relative to the directory it was typed in (all three below); the list above is read with that exception. An error message may show any of these paths, whole or rewritten, though it names a configuration as §4.6 does. A value DepMag does not treat as a path, such as a build tag, a configuration pattern, a declared toolchain or a subject, is shown with its bytes unchanged, in a result and in a suggested command, whatever it spells; the document writes it as a JSON string and a command quotes it as a shell word.

The same normalization covers `target` (§8.4). A pattern that is not a filesystem path passes through unchanged. A filesystem-path pattern, relative or absolute, is re-based to the analysis root from its canonical form, the form the toolchain reports for it in `Match` (§2.1): that form, a relative one taken with the directory it was typed in, is rendered as `./` followed by its path relative to the analysis root, cleaned as the toolchain cleans a `./`-prefixed pattern, so the analysis root itself is `.` (§11). Paths are read as spelled, not through symbolic links, except in the comparisons for which the text below names symbolic links, which are these: of a `...` pattern's starting folder with a package's folder, with a module's folder or with the standard library's source folder, to name the pattern, and of a `...` pattern's starting folder with the module cache, for the cache stop: patterns the toolchain resolves alike render alike wherever they were typed, provided the analysis root and the pattern are spelled through the same resolution of whatever path they share. An absolute pattern never reaches `target`. A rendering whose first element after `./` is not `..` lies inside the analysis root and is the `target` entry: `../sibling/...` typed from a workspace member is inside it and records `./sibling/...`. A rendering whose first element after `./` is `..` lies outside the analysis root. Its `target` entry, unless the run stops as below, is a label, because `target` is part of result identity (§8.4) and two checkouts at different locations must remain comparable (§2.2): `module:`, then the path of the module that names the pattern, then `:`, then the pattern as written within that module. For a pattern naming one directory the module is the one the Go command reports for the package it matched, and the pattern is written as an import path within that module with the module path and the `/` after it removed, which is `.` for the module's own directory; for a `...` pattern both are given below, as in `module:corp.example/dep:p`, `module:corp.example/dep:.`, `module:corp.example/dep:...` and `module:corp.example/dep:p/...`. A pattern naming one directory is written as the import path the Go command gives the package it matched; a `...` pattern, by its starting folder, the directory before its first element containing `...`, except where the vendor rule below labels it instead. A package the pattern matched itself, a copy built for a test not counting, is the starting folder's own where its folder and the starting folder are one folder, as written or once symbolic links are resolved. Its folder is the directory the Go command reports for it; for a package the Go command loads from a vendor directory it is instead the folder the Go command reports for the package's module, joined with the package's path within that module, and such a package whose module has no reported folder is not the starting folder's own. A package names the pattern only where the pattern's text after its starting folder is exactly `...`, where exactly one package is the starting folder's own, and where every other package the pattern matched itself, a copy built for a test not counting, that the Go command places in that one package's module has that one package's import path or one below it by whole path elements; for this comparison alone the standard library's packages are taken as one group, as if of one module. The module is then the one the Go command places that package in, or the label is `std:`, and the pattern is written as that package's import path, with the module path and the `/` after it removed, followed by the rest of the pattern. Every other `...` pattern is named by a folder. Among the folders the Go command reports for the modules of the packages the pattern matched, and the standard library's source folder where it matched a standard-library package, a folder holds the starting folder where the starting folder is that folder or lies below it by whole path elements, under the first that succeeds of the Go command's comparisons in the Go command's order: both as written; the starting folder resolved through symbolic links; the reported folder resolved; both resolved. A main module's folder is compared as written only. Among several, the folder with the fewest path elements between it and the starting folder names the pattern, and on a tie the module whose path sorts first in byte order, `std` counted as a path: the module is that folder's, or the label is `std:`, and the pattern is written as the path below the folder followed by the rest of the pattern. Where no such folder holds it, the workspace member whose folder holds the starting folder as written names it, the innermost where members nest, in the same form. The path below a folder is the one the comparison that succeeded gives: where it took the starting folder as written, the path as the pattern spells it, with its letter case and with any version or escape a folder's name carries; where it resolved the starting folder through symbolic links, the resolved folder's path. So spellings of one directory, or of a `...` pattern's starting folder where a package names it, that the Go command resolves to one package give one label, through symbolic links or not, while a link inside a module that gives the package a second import path gives it a second label, as it gives `matched_packages` a second entry; and a package loaded from `vendor/` that a pattern naming one directory matched is labelled as its import path names it. Where a folder names a `...` pattern, two spellings give one label where they give one path below that folder, and otherwise two, as two spellings that differ in letter case do on a file system that folds case. A `...` pattern can match packages of more than one module, in vendor mode and outside it. In vendor mode a pattern into a vendor directory can match packages of more than one module, since vendoring strips each module's `go.mod`; for the vendor rule below the module meant is then the one whose path sorts first among the modules of the packages that pattern matched, and the other packages are in `matched_packages`. The module path is the one the build uses, a replaced module's and not its replacement's, as written; no version is part of a label's module path; where a folder names a `...` pattern, the path below it carries each folder's name as it is, which in a module cache includes a version. A `...` pattern whose rendering lies outside the analysis root, into the directory spelled `vendor`, byte for byte, directly below the module root of a workspace member, in vendor mode, is labelled by where it starts against the module meant: where its path below that vendor directory, up to the element before its first element containing `...`, read lexically by whole elements and not as the import path the Go command reports for that directory, is that module's path or begins with it and `/`, the label is `module:`, that module's path, `:`, and the pattern's path below the vendor directory with that module's path and the `/` after it removed, as in `module:example.com/dep:...` and `module:example.com/dep:p/...`; otherwise it is labelled `vendor:` followed by the pattern below that vendor directory, its wildcard kept, as in `vendor:...`, `vendor:example.com/...`, `vendor:example.com/d...` and `vendor:.../p`. Whether a pattern lies in that vendor directory is read from the directory it names, its canonical form taken with the directory it was typed in and read as spelled, on whole elements, not from the elements it was typed with, so `./dep/...` typed in a member's `vendor/example.com` is labelled as the same directory typed from the analysis root; a `vendor` element anywhere else does not make a directory the member's vendor directory: inside a module it is a folder of that module, as in `module:example.com/dep:q/vendor/...`, and above the member's root it is part of the member's path, so `../vendor/olib/vendor/...` is `vendor:...`, while a directory directly below the member's root spelled otherwise, such as `VENDOR` on a file system that folds case or `vendored`, is a folder of the member, as in `module:example.com/olib:VENDOR/example.com/dep/...`. Such a `...` pattern, in vendor mode, is refused instead, exit 2 with no result, in any `go.work` order, when any vendor directory it lies in holds, at or below it, the vendor directory itself included, the root of another workspace member, whether or not the pattern reaches that member's directory: there its path below the vendor directory, which this rule reads, need not name its packages as the Go command does; a pattern naming one directory there, labelled by the import path the Go command gives its package, is not refused, and a `go.mod` that is no workspace member's does not count. Where every pattern of the invocation has passed the zero-match check (§9.1.1), the refusal has its own diagnostic, which names every refused pattern of the invocation, says why each is refused, and never says that a refused pattern matches no package. Each pattern is labelled from the packages it matched itself, or, for a `...` pattern that no package and no module folder names, from the workspace member whose folder holds its starting folder, so the same pattern below two members' vendor directories gives one label where both trees hold the same packages, and can give two where they differ. A pattern into the standard library, whose packages belong to no module (§4.3.1), is labelled `std:` followed by that import path, as in `std:errors`. A label's text after its prefix names no folder above a module's or a member's own: it is read from import paths; or, for a `...` pattern that a folder names, from the path below the module's or the member's folder, which is the pattern's or, where the starting folder was resolved through symbolic links, the resolved folder's; or, for a `...` pattern into a member's vendor directory in vendor mode, from the pattern below that directory, read lexically. A label contains `:`, which no import path the toolchain accepts contains, so no typed pattern records one. The rendering of a pattern outside the analysis root, its relative path, is written beside its label and is not part of identity, however far it climbs, to the filesystem root included, where after its `..` it spells the directory from there: in the document as `target_locations`, a list with one object per distinct pair of label and relative path, `target` the label and `relative_path` the rendering, sorted by `target` and then `relative_path`, and `[]` where no entry is a label; on the screen under `Target`, the label's line followed, indented by two more spaces, by one line per relative path in `target_locations`' order, as `at ./../rdep/x`. Where no rendering exists (on Windows, a pattern on another volume), the label is recorded, `relative_path` is `null` and sorts first, and the screen line reads `at no path relative to the analysis root`. No pattern is refused merely for lying outside the analysis root. The refusal above is for the layout it names, and a run stops, exit 2 with no result, in three more cases, here in the order in which they are checked. First, the cache stop. Its rule is stated here and in no other place, and §9.1.1 says when its check runs. It covers every filesystem-path pattern containing `...`, read in its canonical form, inside the analysis root or outside it, one the vendor rule labels included, in every command and test mode. Such a pattern starts above the module cache where its starting folder holds the module cache, at least one whole path element below it. The module cache's path is the value the Go command uses for GOMODCACHE, cleaned by text: `.` elements, repeated and trailing separators and `..` elements are removed, a `..` element taking the element before it with it whether or not that element is a symbolic link, before any symbolic link is followed and before the path is looked up. A relative value counts from the folder the Go command ran in, and the module cache's path is then the absolute path so reached. Where the Go command refuses the value, its refusal is passed on as any refusal of its is. The check is made after each listing the run takes, the two listings of `--tests=only` included, at the place §9.1.1 gives it, on what that listing reported, in the steps (a) to (c). (a) The starting folder and the cleaned path of the module cache are each resolved through symbolic links, in one way: element by element from the root, each symbolic link replaced by its target, so that a chain of links that ends in a folder resolves to that folder even where the operating system refuses to open the path for the number of its links; a resolution that itself gives up on the number of links has not resolved the path. (b) The module cache is confirmed absent where that resolution finds that its path does not exist, a symbolic link to a missing folder included, or that an element of the path is not a directory, or where what the path resolves to is not a directory; no pattern then starts above the module cache, and that listing does not stop the run. (c) Otherwise the two paths are compared by whole path elements: the resolved paths where both resolved, and the cleaned paths as written where either could not be resolved for any other reason, as where permission is denied, the links form a loop or the resolution gives up on their number. So where the paths as written and the resolved paths would give different answers, the resolved paths decide. In a listing, a package qualifies where the pattern starts above the module cache, matched the package itself, and the Go command places the package in a module that is not a main module, has a version and is not replaced by a directory. The stop is for a run that would count a downloaded dependency as first-party without the pattern naming it; it does not establish that the module cache supplied a qualifying package, and in vendor mode it also ends a run whose qualifying packages the vendor directory supplied, where they are not exempt. In vendor mode a qualifying package is exempt where all three of these hold: the pattern's text after its starting folder is exactly `...`; the starting folder is the vendor directory the Go command reads in that run, which is the one beside `go.work` in a workspace and the one at the main module's root otherwise, or lies below it; and the directory the Go command reports for the package is the starting folder or lies below it. The second and the third of these compare the paths as written only, by whole path elements, and not through symbolic links. A listing stops the run where a pattern has in it a qualifying package that is not exempt. The exception is judged for each qualifying package alone, so one qualifying package that is not exempt stops the run whatever else the pattern matched. Patterns are taken in typed order, and the first that has such a package ends the run. The diagnostic names that pattern, by its position among the typed patterns and as typed; the first of its qualifying packages that is not exempt, in byte order of import path, with its module and version, which are the path and the version the Go command reports as the package's module: where another module at a version replaces that module, they are the replaced module's path and its selected version and not the replacement's; and the module cache, by its cleaned path and not by the path its symbolic links lead to. It says that DepMag stops, and it ends with a line that gives two remedies: to move the module cache out of the folder the pattern starts in and set GOMODCACHE to its new location, or to name the intended packages individually. So these are not stopped: a pattern whose starting folder, by the same comparison, is the module cache or lies inside it; a pattern naming one directory; a pattern whose qualifying packages are all exempt, as `./vendor/...` is where it starts at the vendor directory the Go command reads and the packages it matched are reported in that directory; a run whose module cache is confirmed absent; and a run in which such a dependency is only imported. Second, at naming and before the pattern is named: the Go command places a package that a filesystem-path pattern outside the analysis root matched itself in a module whose path the package's import path is not within, by whole path elements, that is, it neither equals the module's path nor begins with it followed by `/`. The diagnostic names the pattern's position among the typed patterns, the package and the module; patterns are taken in typed order and the first that stops ends the run, and within one pattern the package named is the first in byte order of import path. This comes after configuration discovery and before graph-dependent validation of the configuration (§9.1.1). Third: the Go command places any other package it lists, one only imported included, in a module whose path its import path is not within, in any command. The diagnostic names the package and the module, the first in byte order of import path, and the check is made once, after every collection the run takes and every validation of the configuration succeed, immediately before a result is returned and so before `impact` and `who` resolve their subject. A package listed only as a copy built for a test is compared by the import path of the package it copies; a generated test program and a package of external tests are not compared; neither is a package the Go command gives no module. With `--tests=only`, an error met in the collection without tests is reported through that load's own diagnostic. No diagnostic attributes what it reports. DepMag uses the package and module information the Go command supplies and does not compare a vendor directory or a module cache with any other source: where the Go command places a package in a module whose path its import path is within, DepMag uses that module. The project and its paths are assumed not to change while DepMag runs. After rendering each pattern, sort the `target` entries in byte order and remove exact duplicate strings. Distinct entries remain distinct; typed argument order and repeats do not change `target`. The typed arguments are retained for a suggested command.

A suggested command's target — the target of a command the tool prints for the reader to run, as in §6.3's `Use:` — is written against a different base, and for a reason. A filesystem-path pattern's rendering, whether it is the `target` entry or the relative path beside a label, and a `replace` directory inside the analysis root, are written against the analysis root so that canonical output does not vary with where the caller stood (§2.2). A suggested command is the only one of these that someone executes, so its target is written from the typed arguments, never from a label, relative to the directory the target was typed in, to run where its reader stands. A suggested command carries no path DepMag found or resolved, other than its target, written as follows; its build tags are written as the effective context records them, with each tag's bytes as typed, even where a tag spells an absolute path. A typed pattern that is not an absolute filesystem path is carried unchanged; a typed absolute one is written as `./` followed by its path below that directory, `.` for the directory itself, or with a leading `..` for a path outside its subtree. Where no such form exists, no command is suggested.

---

## 10. Test-only surface

Test dependencies execute in CI and are part of the supply-chain surface, but they are not part of the runtime surface. The two are reported separately and never conflated.

### 10.1 Set definitions

```text
G_runtime     package graph from the normal target load
G_test        normalized package graph from the test-aware load

P_runtime     external packages reachable in G_runtime
P_test        external packages reachable in G_test
P_test_only   P_test − P_runtime
```

`P_test_only` is the surface that exists **only because tests are enabled** —
not merely the set of packages imported by test files. The two differ whenever
a test imports something the runtime graph already reaches, and conflating
them makes `--tests=only` ambiguous.

### 10.2 Modes

```text
--tests=exclude    analyze G_runtime                 (default)
--tests=include    analyze G_test
--tests=only       analyze G_test, project reports to P_test_only
```

The selected policy is part of the result's identity. A result computed under
one mode is not comparable to one computed under another.

#### `only` is a projection, not a graph

`P_test_only` is a package *set*. It is not closed under imports and therefore
is not a graph: a test-only package routinely imports packages already present
in `G_runtime`. Roots, reachability, and removal cannot be computed on it.

Every mode therefore computes on a real graph, and `only` differs solely in
what is *reported*:

```text
mode      analysis graph   first-party closure   reported sets
exclude   G_runtime        F0(G_runtime)         as computed
include   G_test           F0(G_test)            as computed
only      G_test           F0(G_test)            projected to P_test_only
```

The seeds of `F0` follow the mode (§8):

```text
mode      seeds                            matched_packages
exclude   clause 1 only                    as computed
include   clauses 1 and 2                  as computed
only      clauses 1 and 2, in G_test       as computed, NOT projected
```

`matched_packages` is not a reported measurement; it is part of the result's
identity, like the build context. Projecting it to `P_test_only` would empty
it in the common case and break the never-empty invariant of §8.

Command semantics under `--tests=only`:

- **`surface`** — direct roots are the frontier of `F0(G_test)`. For each root,
  `REACH`, `LOST` and the retained sets are computed in `G_test` and then
  intersected with `P_test_only`. A root whose projected surface is empty is
  still listed, sorted last, with zeroes: *this dependency adds no test-only
  surface* is a result, not an absence of one.
- **`impact`** — entry edges are removed from `G_test`. The reported package
  and module sets are projected to `P_test_only`. The partition is preserved
  under projection, since intersecting a partition with a fixed set yields a
  partition of the intersection. Whether the root module is still reachable
  after the cut, and through which other roots (§3.3), are read off the
  projected `after` as well, like the module rows. That is a choice, not a
  consequence of the rest of this section: §3.3 requires the facts to be
  reported and does not fix their basis. It is made because `only` narrows
  everything `impact` reports to what tests add; whether the module survives
  anywhere in the test-aware build is what `--tests=include` answers. The
  output says that these facts are about the test-only surface.
- **`who`** — the subject is resolved against `G_test`. "Ownership" here means
  which direct roots own the subject and what follows from that: the owners,
  one shortest path per owner or, with `--all-paths`, every path per owner
  (§6.4), the removal condition, and whether that
  condition is complete, with the origins of the paths that make it
  incomplete (§4.8). It does
  not mean the package counts. Ownership in this sense is computed in `G_test`
  and is not projected, because a test-only route may pass through runtime
  packages and truncating those paths would produce false owners. The package
  counts are projected: the subject's distinct package count and each owner's
  `SubjectPackagesReached` (§8.2) count only the subject's packages in
  `P_test_only`. The reason for keeping ownership in `G_test` protects which
  owners appear, and projecting a count cannot add or remove an owner, so an
  owner that reaches only runtime packages of the subject stays listed with a
  count of zero. Both counts are intersected with the same set, so no owner's
  count exceeds the subject's. The result for an external subject labels the
  two counts as test-only and states whether the subject is test-only or also
  present in `P_runtime`: that is a statement of membership in `P_test_only`
  or `P_runtime`, and both sets hold external packages (§10.1).

Projection is applied to reported sets only. It is never applied to the graph
before analysis.

Three reported figures are never projected, under any command, for the
reason given once below:

- the standard-library count (§5.1);
- the unclassified `local` modules (§4.4);
- what each ownership assertion excluded, per rule and in total (§4.6).

Projection intersects a reported set with `P_test_only`, and `P_test_only`
holds external packages only (§10.1). None of the three figures is about
external packages: a standard-library package belongs to no module and is
excluded from every third-party metric (§5.1); an unclassified `local` module
is in the class `local`, not `external` (§2.3); and every package an
assertion excluded has final class first-party (§4.6, the third clause of
`excluded_by_rule`). Projecting any of them would therefore yield zero, or an
empty list, on every target, and a target on which one is non-empty after
projection would falsify this. They are reported as under `--tests=include`.
The unclassified `local` modules would stay on the screen regardless: §4.4
requires them to be rendered beside the counts they are excluded from.

#### Variant identity is preserved during analysis

Synthetic test variants are **not** merged before the graph is built. A
variant and its base package can carry different import edges; merging early
either injects test imports into the runtime graph or erases test-only routes.

```text
graph construction   variants are distinct nodes, keyed by (path, variant)
reporting            counts and sets aggregate by underlying package path
```

Merging happens at the reporting boundary and nowhere earlier.

### 10.3 Synthetic variants

When tests are loaded, `go list -deps -test -json` produces synthetic package variants:

```text
example.com/probe
example.com/probe [example.com/probe.test]
example.com/probe_test [example.com/probe.test]
example.com/probe.test
```

These are distinct nodes during analysis and are aggregated by underlying
package path only when a count or set is reported (§10.2). Classification uses
the structured `ForTest` field, never parsing of bracketed display names.

Aggregation decides a path's status from its variants, and retained wins. A
path is reachable when some variant of it is reachable, and it is in `after`
when some variant of it survives the cut, since §3.2 defines `after` as a
reachability set. A path is therefore lost only when every variant of it is
lost. No path is reported both lost and retained, and the §3.4 partition and
the pairwise disjointness of `LOST` hold for paths because they hold for the
variant nodes: a path lost under two roots would put a reachable variant in
both roots' `L` sets. A path's owner set is merged the same way (§4.8).

`matched_packages` is the stated exception: it is emitted at variant identity
and is **not** aggregated here (§8). It is part of the result's identity rather
than a reported count, and aggregating it would erase the distinction between
the two seed clauses — `p` and `p [p.test]` both clause 1, `p_test [p.test]`
clause 2 (§8).

Reconciling a runtime load and a test-aware load may be possible from a single `-test` load plus `ForTest` classification. That optimization is adopted only after fixture equivalence with two separate loads is proven.

---

## 11. Fixture matrix

Fixture semantics are part of the specification. The matrix must be green before any corpus measurement.

| Fixture | Purpose | Expected invariant |
|---|---|---|
| no external deps | baseline | zero external roots and surface |
| one direct root | root detection | one root |
| direct + transitive chain | reachability | transitive package attributed to root |
| two roots share a transitive | shared ownership | shared package not lost by removing one root |
| **direct root also reachable through another root** | **edge-removal correctness** | cutting entry edges does not remove a transitively retained root; `RootStillReachable` true |
| direct root whose downstream surface overlaps another root, but which is not itself retained | retention statistic | `RootStillReachable` false; not counted as co-owned |
| direct root retained only via an unresolved local boundary | retention statistic | excluded from the co-ownership statistic |
| **external module importing first-party code, which imports a further external module** | **frontier root definition** | only the outer module is a direct root; per-root LOST sets stay disjoint |
| local module on the only path to external code | attribution completeness | package is ownerless; `ownership_complete=false`; `who --packages` on its module keeps a row for each such package, stating it ownerless rather than omitting it |
| local module downstream of a direct root | attribution completeness | package is root-owned; `ownership_complete=true`; boundary not listed |
| package reachable via a root and via a local boundary | shared split | owned, but appears in `S_X^local`; SHARED not labelled "through other roots" |
| the same external package imported by the target and by a local module the target imports | §3.4 identity guard | `ownership_complete=true` and some direct root's `S_X^local` non-empty; the §3.4 identity is not asserted, and the report states that the `S_X^local` condition failed, not `ownership_complete` |
| external `who` subject with one root path and one local path | ownership completeness | removal condition reported as necessary-but-maybe-insufficient |
| `impact` under incomplete attribution | command behaviour | runs; `LOST` valid; retained split shown; condition stated |
| local boundary resolved by config | attribution completeness | `ownership_complete=true`, roots fully attributed |
| versioned module asserted first-party | ownership assertion | leaves external surface; exclusion counted and displayed |
| missing module in cache, offline | offline contract | clear diagnostic, no download attempted |
| `go.mod` requiring a newer toolchain | offline contract | no toolchain download under `GOTOOLCHAIN=local` |
| vendored repository | module mode | analyzed with `-mod=vendor`, not `-mod=readonly` |
| `GOFLAGS=-tags=x` with `--tags=y` | effective context | rejected, both sources named |
| `GOFLAGS=-mod=mod` in a vendored repository | effective context | rejected, not silently resolved |
| `GOFLAGS=-overlay=...` present | context identity | the overlay recorded by relative path and content digest, never absolutely, in both output formats  |
| results from two toolchain versions | comparability | the toolchain version recorded in every result, in both output formats |
| test-only dependency | test set semantics | appears in `P_test_only`, absent from `P_runtime` |
| dependency imported by both tests and runtime | test set semantics | absent from `P_test_only` |
| root used by both runtime and tests | `--tests=only` projection | listed with its projected (possibly zero) test-only surface |
| test-only route passing through a runtime package | `--tests=only` `who` | ownership computed in `G_test`; no false owners; with `--packages`, the rows are exactly the subject's reported packages in `P_test_only`, each naming its `G_test` owner set, not projected, with no false owner; with `--all-paths`, each owner's paths are exactly its `G_test` paths, not projected, a path through or ending at a runtime package listed whole, and an owner at count zero keeps its paths |
| package variant with imports absent from its base | variant identity | variants distinct in the graph, merged only at reporting |
| shared dep becomes sole-owned after another root changes | ownership transition | ownership cardinality is graph-relative |
| high-package / low-module root | ranking | package ranking differs from module ranking |
| low-lost / high-shared root | reassurance case | small marginal impact despite large subtree |
| partially shrinking module | module semantics | affected ≠ fully removed |
| multiple binaries | target isolation | root set differs by target |
| `internal/scopecheck/testdata/scoping` and `ownersq`, as analyzer-produced target and aggregate `surface` documents | §14.6 target-scoping comparison | the registered checker tests run its entry point on the documents: pairs only in the target and only in the aggregate are found in both directions, the equal-root-and-package-set owner change is detected, and `changed` and `unchanged` verdicts and exit statuses match the relations |
| local replace inside the analysis root | ownership inference | classified `local`, never silently first-party |
| local replace to a vendored fork | under-reporting guard | classified `local`, listed as unclassified |
| local replace outside the analysis root | ownership inference | classified `local`; its module's record and line show no path, in either format |
| `go.work` workspace, target in one module | ownership inference | only the target-owning module is first-party; siblings are `local` despite `Main=true` |
| `go.work` workspace, target spanning two modules | first-party set and target identity | both owning modules first-party; other members `local`; set recorded in the result; reversed and repeated target patterns give one entry per distinct rendered string in byte order, with the same `matched_packages` and graph; the suggested command keeps the typed arguments |
| config promotes local → first-party | configuration | the external surface is unchanged; assertion recorded |
| config promotes local → external | configuration | promoted modules enter external surface |
| config asserts a versioned module first-party | ownership assertion | leaves external surface; exclusion count displayed |
| config pattern matches nothing in this target's graph | configuration guard | recorded as an unmatched rule; the analysis succeeds |
| config pattern matches under both `first_party` and `external` | configuration guard | rejected as conflicting |
| config pattern not aligned to a path boundary | configuration guard | rejected |
| staging-module monorepo | ownership at scale | large `local` bucket without config; correct surface with config |
| `golang.org/x/*` | grouping | counted external, grouped separately |
| a module path adjacent to the group prefix | grouping | `golang.org/xyz` counted in other external |
| reverse sole-owned module | `who` | one owner; on a complete result without `--all-paths`, a removal condition saying that every path from that owner must be eliminated; with `--all-paths`, exactly that owner's paths and no other, in §8.4's order, and on a complete result whose owner has more than one listed path, paths that print alike counted once, a removal condition saying that every listed path must be eliminated, the sole-owned sentence when it has one listed path, and the qualified condition on an incomplete result however many paths it has |
| reverse shared module | `who` | all owners shown, all paths required, which is the removal condition: every owner's paths must be eliminated before the subject becomes unreachable, and it does not say which paths are listed; with `--packages`, exactly one row per package path in the reported distinct packages under the selected test policy and no other, rows in ascending byte order of package path, each naming exactly that path's owners, the union over its variants, in ascending byte order of root path, and a package with no owner kept as an ownerless row at its own position; with `--all-paths`, each owner lists exactly its paths and no other, in §8.4's order, each from the head of one of its entry edges to the first subject node, through no node of `F0` and through another root's head where its walk passes one, each printed sequence once, `shortest_path` exactly as without the flag and among them, and `requires_all_ownership_paths` as without the flag |
| reverse package query | `who` package mode | exact package ownership; with `--packages`, one row for the package, naming exactly its owners or stating it ownerless, when it is in the reported distinct packages, and no row when `--tests=only` projects it out; never a row for another package of its module |
| ambiguous module/package subject, at least one reading external | subject resolution | explicit disambiguation demanded |
| `local` `who` subject on a direct root's path | `R_X` membership | answered outside the third-party surface, exit 0; no owners, package count or removal condition |
| `who` name whose package and module readings are both non-external and differ in class | subject resolution | answered outside the third-party surface, exit 0, without demanding a kind; each reading named with its class |
| standard-library `who` subject, under `--tests=include` or `--tests=only` | subject class | answered outside the third-party surface, exit 0; named as belonging to no module |
| build tags | build context | graph changes with tags; a file selected by an architecture level or a Go experiment changes the external packages and the recorded `tool_tags` together, and one selected by a frozen GOFIPS140 version the external packages and the recorded `gofips140` |
| cgo / GOOS-specific dependency | build context | reachability follows context |
| absolute paths in `go list` output | canonicalization | no machine-local path in canonical output, other than the path below a folder in a `...` pattern's label, a target's relative path beside its label and a suggested command's target (§9.4) |
| workspace analysed from a directory inside another module | analysis root | root is the `go.work` directory, not the module `go env GOMOD` reports |
| config at the analysis root only | discovery | selected |
| config in the target's owning module only | discovery | selected |
| config at the analysis root and in the owning module | discovery | conflict, exit 2, both named by locator |
| config only in a workspace member owning no matched package | discovery | not a candidate, no conflict |
| dependency, reachable and not matched, carrying `.depmag.json` in the module cache | matched vs reachable | never a candidate |
| `--config` equal to the single candidate by real path | discovery | accepted; `sources` records both origins |
| `--config` different from the single candidate | discovery | conflict, exit 2 |
| two candidates plus a matching `--config` | discovery | conflict anyway |
| `--config` missing / unreadable / malformed | discovery | exit 2, each distinguished |
| discovered config unreadable / a directory / invalid JSON / malformed pattern | discovery | exit 2, never "no configuration" |
| discovered candidate resolving outside its own candidate root | containment | exit 2, rejected before deduplication |
| `go.work` containing `use .`, analysis root and module root one directory | deduplication | one candidate, `sources` records both origins |
| workspace `use` naming a module outside the analysis root | locators | candidate with no `path`, identified by `sources` and digest |
| `--config` outside the analysis root | locators | no `path` and no `owner`; kind and digest alone |
| one configuration, a pattern matching in one target and not another | zero match | both analyses succeed; the second records it unmatched |
| a module matched by patterns of both classes | classification | exit 2 |
| a target-owning module asserted external | classification | exit 2 |
| a version-resolved module asserted first-party | transitions | applied |
| a version-resolved module asserted external | transitions | applied, class unchanged, `decided_by` becomes assertion |
| two distinct same-class rules matching one module | overlap | both applied and both in the module's `rules`; one `overlapping` finding naming the module and both rules |
| the same pattern text twice within a class | discovery | rejected at discovery, not a classification finding |
| a module both version-resolved and locally replaced | default order | `replace-local` |
| real graphs together exercising every `DecidedBy` value | enum completeness | all five appear, none empty, each exercised over a graph produced by `go list` rather than over a constructed Input; one graph need not carry all five |
| a module classified by default | provenance | `rules` omitted entirely |
| several fatal findings at once | atomicity | all reported in the §9.1.1 order, one exit, no result |
| an invalid configuration | atomicity | no module classified in the result at all |
| `applied_rules` against per-module provenance | derived views | equal to the declared rules present in provenance, in canonical rule order |
| two overlapping `first_party` rules on one versioned module | quantification | both per-rule counts include it; the distinct total counts it once and is below their sum |
| an assertion on an already-first-party module | quantification | `applied`, zero packages excluded |
| an assertion promoting a `local` module | quantification | `applied`, zero packages excluded; the external surface is unchanged |
| an analysis with no findings and no applied rule | emission | `applied_rules`, `unmatched_rules` and `overlapping` all present as `[]` |
| a configuration declaring nothing | emission | `config` present, `declared_rules` present as `[]` |
| matched vs depended | matched set | two packages in one module, one matched and one only a dependency; only the first seeds `F0` |
| two patterns into different modules | matched set | union, deduplicated, in canonical package order (§8) |
| overlapping patterns | matched set | an intersecting resolution appears once |
| test-aware seeds over a real `go list` graph, target `./a` | seed clauses | `app/a` and `app/a [a.test]` seed by clause 1; `app/a_test [a.test]` by clause 2; `app/b [a.test]` and `sib/s [a.test]` do not, carrying no `Match` and blocked from clause 2 by `DepOnly`; `app/a.test` does not; `example.com/sib` stays `local` and its `decided_by` is not `target` |
| the same test-aware fixture, target `./...` | clause 1 is not filtered on `DepOnly` | `app/b [a.test]` carries `Match=["./..."]`, the same value as its base package, with `DepOnly=true`, and seeds by clause 1; `sib/s [a.test]`, carrying no `Match` and `DepOnly`, still does not |
| `all` as the target | reserved name | exit 2; with the rule removed the same fixture reports `2 first-party, 0 external` |
| `all/`, `all/.`, `all///`, `x/../all` | Clean-equivalence | each exits 2 **with the reserved-name diagnostic**; paired with `./x/../all`, which cleans to a path and fails instead as an unresolved pattern, that pattern named |
| `std/`, `cmd/`, `tool/`, `work/` | Clean-equivalence, all names | each exits 2 with the reserved-name diagnostic; asserting the diagnostic and not the exit code, since under an `all`-only implementation `std/` still exits 2 via the no-module rule and `tool/` via zero-match, while `work/` collapses and exits 0 |
| `all\`, `x\..\all`, `std\` | backslash normalisation | each exits 2 with the **reserved-name** diagnostic, not *unresolved pattern*; stage 1 is permitted to miss these, so stage 2 must also refuse each as a reserved name on the `Match` the toolchain reports for it, whether or not stage 1 refused it first; this pins stage 2 |
| `x/../...`, `.../`, `.../.`, `...///` | Clean-equivalent wildcards | each exits 2; distinguishes an implementation comparing reserved names on the cleaned form while anchoring on the typed form |
| `tool` as the target | reserved name | exit 2; with the rule removed the tool module reports `first-party \| decided_by: target`; paired with `corp.example/...`, which must keep working |
| `work` in a workspace with a member outside the analysis root | reserved name | exit 2; with the rule removed every member including the outside one reports `first-party \| decided_by: target`; paired with explicit member patterns from a member directory, which must keep working |
| `std`, `cmd`, `main` alone, and `std`/`cmd` among several patterns | reserved names | exit 2, the diagnostic naming the pattern as reserved rather than as matching nothing |
| every rejected spelling in mixed position | `TARGET` pattern-position property | any rejected spelling in a `TARGET` pattern position beside a valid target pattern exits 2 — for example `all`, `tool`, `work`, `...`, `...auth`, one Clean-equivalent and one backslash form; the list illustrates the rule and does not exhaust it; **both merge orders required**, and both exit 2 — stage 1 is permitted to miss a rejected spelling, so stage 2 must also refuse, as a reserved name, the records `go list` reports for each order, whether or not stage 1 refused it first; as `go list` reports them, `./vendor/... ./... 'all\'` puts the reserved value last on every record the reserved pattern matched and `'all\' ./vendor/... ./...` puts it first, so this pins stage 2's comparison of every entry |
| `./vendor/...` as the target | anchored acceptance | exit 0; vendored modules `first-party \| decided_by: target`, external surface empty; paired with `vendor/...`, which fails as an unresolved pattern, not as a rejection |
| `...` and `...auth` | unanchored wildcard | exit 2; with the rule removed `...` reports `2 first-party, 0 external`; `...auth` matches a GOROOT-internal package and the versioned dependency in one stroke |
| a file argument | no-module anchor | `depmag surface ./cmd/depmag/main.go` exits 2 naming `command-line-arguments` and the missing module, not *matches no package*, which is false — the pattern matched one |
| `./a/`, `.//a`, `./b/../a`, `./a/.`, `./a///`, and `./` | pattern normalisation | all resolve; none reported unresolved; `./` yields `Match=["."]` with the prefix dropped while `./a/` keeps it, so the `.` exception is exercised |
| partial zero-match | per-pattern rule | two patterns, one an existing directory holding no package: analysis fails naming that pattern, rather than reporting both as the target |
| stdlib-only target | no-module anchor | `depmag surface fmt` exits 2 naming `fmt` and the missing module, not *matches no package* |
| `--tests=only` | projection exemption | `matched_packages` still contains a runtime-matched package that projection to `P_test_only` would remove; membership asserted, not a count |
| variant identity in emission | aggregation exemption | canonical JSON carries `p` and `p [p.test]` as distinct `matched_packages` entries |
| a target outside the analysis root, typed from two copies of one repository at different depths | target identity | exit 0 from both, for a target that neither the vendor-refusal row nor a stop of §9.4 ends; the same label in `target` from both, each copy's relative path in `target_locations`, and nothing else differing |
| a target outside the analysis root whose rendering climbs to the filesystem root | target identity | exit 0, not refused for its climb, for a target that neither the vendor-refusal row nor a stop of §9.4 ends; the label in `target`, and the relative path, spelling the directory from the filesystem root, in `target_locations` |
| a pattern spelled as a label, and a folder inside the analysis root named like one | label grammar | each exits 2 with no result and nothing on standard output; no typed pattern records a label |
| a `...` pattern into the vendor directory of a workspace member outside the analysis root, in vendor mode, where no vendor directory it lies in holds, at or below it, itself included, another workspace member's root | target identity | exit 0, unless a stop of §9.4 ends the run (the stops' rows); `vendor:` and the pattern below that directory where its path there, read lexically, does not lie at or below the path of the module whose path sorts first among the modules of the packages it matched, otherwise that module's `module:` label with its folder part read from the same path, a nested `vendor` directory included; one label for one directory typed from the analysis root and from inside the member |
| a `...` pattern into the vendor directory of a workspace member outside the analysis root, in vendor mode, where a vendor directory it lies in holds, at or below it, itself included, another workspace member's root | vendor refusal | exit 2 with no result, in every `go.work` order, whether or not the pattern reaches that member's directory, with the refusal's own diagnostic where every pattern of the invocation has passed the zero-match check (§9.1.1), one that names every refused pattern and says why each is refused and never says that a refused pattern matches no package; not for a `go.mod` that is no workspace member's, nor for a pattern naming one directory, which keeps §9.4's import-path rule |
| a `...` pattern outside the analysis root, outside a member's vendor directory | label by starting folder | exit 0 unless a stop of §9.4 ends the run; for a pattern whose text after its starting folder is exactly `...`, where exactly one package it matched itself, a copy built for a test not counting, is the starting folder's own, through a symbolic link or not, in vendor mode by its module's reported folder and its path within the module, and every other such package in that package's module has that package's import path or one below it, the standard library's packages taken as one group, that package's module and import path, or `std:` and its import path; otherwise, and for every other `...` pattern, `module:` and the path below the folder of the matched module that holds the starting folder, the nearest and then the first module path in byte order, or `std:` where that folder is the standard library's source folder, else below the innermost workspace member's that holds it as written; a pattern above every matched module's folder takes the member's form; letter case and versions kept as the pattern spells them, or the resolved folder's path where the starting folder was resolved through symbolic links |
| a filesystem-path pattern outside the analysis root that matched a package the Go command places in a module its import path is not within | stop | exit 2 with no result, in every command and test mode, for a pattern naming one directory and for a `...` pattern, one the vendor row labels included; before graph-dependent validation; the diagnostic names the pattern's position, the package, the first in byte order of import path, and the module; patterns in typed order |
| any other listed package the Go command places in a module its import path is not within | stop | exit 2 with no result in every command, after every validation of the configuration and before `impact` and `who` resolve their subject; a package only imported, and one listed only as a copy built for a test, included; the generated test program and external test packages not compared |
| a filesystem-path pattern containing `...` that the cache stop of §9.4 ends | stop | exit 2 with no result, in every command and test mode; which patterns it ends, its exception in vendor mode and what its diagnostic names are stated in §9.4 alone; its check runs where §9.1.1 places it |

### 11.1 Edge-removal fixture

```text
first-party app
├── imports A/pkg
└── imports B/pkg

B/pkg imports A/pkg
A/pkg imports C/pkg
```
Apply `impact(A)` — remove only `app -> A/pkg`:

```text
after: app -> B/pkg -> A/pkg -> C/pkg

lost_packages          = 0
fully_removed_modules  = 0
root_still_reachable   = true
```
The expected value is exactly zero. A nonzero result means the implementation is deleting module nodes instead of cutting entry edges. This fixture must fail loudly.

### 11.2 Frontier-root fixture

```text
target [first-party]
  -> X/x        (external, module X)
X/x
  -> F/f        (first-party, e.g. workspace module asserted first-party)
F/f
  -> Y/y        (external, module Y)
Y/y
  -> Z/z        (external, module Z)
```
Expected:

```text
F0            = { target }          (F/f is not first-party-reachable)
direct roots  = { X }               (Y is NOT a root)

impact(X):
  Y, Z lost

who Z:
  owners = { X }
  ownership cardinality 1
```
If `Y` appears as a direct root, the implementation is using the weaker
"any first-party importer" rule and per-root `LOST` disjointness is broken.

### 11.3 Partial-module fixture

```text
root A -> M/p1
root B -> M/p2
M/p1  -> H
```
Apply `impact(A)`:

```text
M/p1 lost, M/p2 retained

packages lost from M: 1
M affected:           yes
M fully removed:      no
```

### 11.4 Shared-owner fixture

```text
A -> Y/p1
B -> Y/p2
```

`who Y`:

```text
owners: A, B
removal condition: no single path elimination removes Y
Y reachable packages: 2   (A reaches 1, B reaches 1)
```

---

## 12. Complexity

```text
R = direct roots
V = reachable packages
E = import edges
```

Naive per-root recomputation is `O(R · (V + E))`. On a target with 6 roots and 528 external packages this is effectively instant. That bound is for per-root recomputation and does not cover `who --all-paths`, whose number of paths can grow exponentially with the graph (§6.4).

Do not implement dominator analysis, reference counting, or subgraph memoization before profiling demonstrates a need.

---

## 13. Implementation

### 13.1 Order

```text
 1. effective context resolution and conflict rejection
 2. package collection from go list, offline contract, module mode
 3. path canonicalization
 4. ownership configuration discovery (candidate set, containment, conflicts)
 4a. ownership classification (target-owning modules, assertions)
 5. first-party closure F0
 6. owner sets, attribution completeness, retained-by-root vs retained-via-local
 7. entry-edge direct-root derivation from the F0 frontier
 8. edge-removal impact + partition with runtime assertion
 9. affected vs fully-removed module accounting
10. surface / impact / who CLI
11. reverse ownership with subject auto-detection
12. removal-condition reporting, qualified when incomplete
13. shared-owner ownership sets
14. test modes and reporting-time variant merging
15. category grouping
16. JSON output
17. full fixture matrix green
```

Ownership classification precedes any analysis of a workspace or monorepo. Correct graph semantics over a wrongly classified graph produce precise measurements of the wrong surface.

### 13.2 Dependencies

Standard library only. Likely imports:

```text
bufio  bytes  context  encoding/json  errors  flag  fmt
io  os  os/exec  path/filepath  slices  sort  strings
```

No CLI framework, no YAML parser, no graph library. `golang.org/x/mod` is introduced only if direct parsing or mutation of module files becomes necessary.

### 13.3 Size and effort

| Area | Approx. LOC |
|---|---:|
| package collection and decoding | 150–250 |
| canonicalization | 80–150 |
| effective context resolution and conflict rejection | 60–120 |
| ownership classification, pattern language, assertions | 250–400 |
| first-party closure, owner sets, attribution completeness | 120–200 |
| entry-edge direct roots from the F0 frontier | 60–120 |
| edge-removal impact and partition | 80–150 |
| module impact accounting | 50–100 |
| reverse ownership and subject resolution | 100–200 |
| shared-owner sets | 60–120 |
| CLI and diagnostics | 100–200 |
| text and JSON reporting | 150–250 |
| **Production total** | **~1,250–2,300** |

Fixtures and tests: **~900–1,700 LOC**.

The schedule risk is not the graph algorithms. It is correctness across real Go project shapes: workspaces, replacements, vendor mode, build tags, cgo, multiple binaries, and ownership ambiguity.

---

## 14. Validation protocol

Before expanding the feature set, the reported quantities must be shown to carry information across real repositories.

### 14.1 Measuring co-ownership correctly

The rate at which a direct root is also reachable through another direct root determines how much edge-removal semantics matter in practice.

It must **not** be measured with:

```bash
go list -deps <other-root-module>/...
```

That enumerates the dependencies of every package in the other module,
including packages the target never reaches, and produces false positives.

It must also not be defined by comparison against module deletion. Module
deletion is a counterfactual this specification deliberately does not
implement, and using an unimplemented operation as a validation oracle for the
operation under test is circular.

The measurement is stated directly, on a value the analysis already produces:

```text
a direct root is retained  ⟺  after cutting its entry edges,
                              at least one package of that module
                              is still reachable
```

which is exactly `RootStillReachable` (§3.3).

Retention has two causes, and the statistic must separate them:

```text
retained through another root      the phenomenon of interest
retained through no other root     only along paths no direct root controls:
                                   an unresolved local, or another origin (§4.8)
```

Only the first counts as co-ownership. Targets with
`ownership_complete == false` are excluded from the statistic rather than
contributing ambiguous retentions.

For reference: retention is also the exact condition under which edge removal
and module deletion would diverge. If a root is not retained, its packages are
unreachable after the cut, so the two operations yield the same reachable set;
if it is retained, they differ by construction. That equivalence is a
consequence, not a definition, and is not used as a test oracle.

### 14.2 Pilot

```text
Pilot = exploratory. Development set. Not cited as evidence.
```

Protocol:

1. target selection uses the corpus protocol (§14.3) unchanged;
2. ownership configuration is settled per repository before measuring, since an unclassified `local` bucket changes the direct-root denominator;
3. co-ownership measured by the §14.1 method;
4. pilot repositories are excluded from the confirmatory corpus, or explicitly declared as development-set carry-overs and reported separately.

Reporting — a single ratio hides the shape:

```text
pooled root-level rate       Σ co-owned roots / Σ total roots
per-repository rates         the individual ratios
median per-repository rate   resistant to one large repository dominating
```

Pooled and median disagreeing is itself a finding: co-ownership concentrating in large-dependency projects.

Bands:

```text
< 10%       rare          edge-removal is a correctness invariant, not a headline
10% – 25%   inconclusive  the corpus must measure both claims; no pre-commitment
> 25%       common        co-ownership is the primary finding
```

For the corpus, the pooled figure is labelled a root-level rate, is reported
beside the median, and is not the headline. The band is read off the median
per-repository rate over admitted application repositories with a defined
rate, and that denominator is reported with the figure. A disagreement
between pooled and median rates across a band boundary is reported as a
finding, not resolved in favour of either figure.

A repository's rate is the pooled ratio over its admitted targets. A target
reaching no external package has no roots, contributes to neither side of a
pooled ratio, and has no rate of its own. A repository all of whose admitted
targets have no roots remains listed as admitted with rate `N/A`; it is
excluded from the rate median's denominator and is never scored 0%.

Sensitivity is leave-one-repository-out within each figure's eligible
stratum. Where fewer than four repositories have the quantity defined, the
check reports `N/A` with the stratum's size.

### 14.3 Corpus target selection

Target selection is pre-registered before data collection. Repositories are classified first.

| Class | Rule |
|---|---|
| A — one clear primary executable | analyze the documented primary binary; record the evidence (README, Dockerfile, release artifact, Makefile) |
| B — multiple binaries | analyze all buildable `main` packages; designate a primary only where documentation does |
| C — library | analyze `./...`, labelled `library_aggregate`; never pooled with application targets without stratification |
| D — monorepo / workspace | analyze documented application targets per component, with ownership configuration active |

Among plausible classes, prefer D, then B, then A. Class C applies only
where no `main` package in the pinned repository qualifies. A repository is
classified before its class-C module is designated, so the test runs over
the whole pinned repository rather than over one module.

A `main` package qualifies in two steps. First, it does not qualify where
the repository's own evidence establishes it as an example, a benchmark, a
test helper or internal tooling; that evidence must speak to the package's
role, and neither its path nor the absence of documentation establishes
one. Second, where no such category is established, it qualifies where the
repository presents it as an application, a tool or a component in its own
right, and does not qualify where its only documented role is subordinate
to another target's operation. Who starts it, how long it runs, and whether
it ships in an image are evidence of that role rather than tests of it.
Invocation by another process, alone, does not establish a subordinate
role: a program another target starts may still be a component in its own
right. The registration records both the evidence and the judgement.

Qualification informs classification; it does not by itself decide the
class, and it does not select targets. Each class's own rule fixes those: A
the documented primary binary, B every buildable `main` package over the
in-scope modules whether or not it qualified, C the designated module's
`./...`, and D the documented application targets per component, which may
be a subset under a recorded selection rule.

Class D is assigned by owner judgement on recorded evidence, not by a
mechanical property, and a root `go.work` is evidence for D rather than a
decision. Before any measurement the registration records the class, the
evidence it rests on named specifically, the selected targets, and — wherever
more than one class is plausible, whichever class is selected — the reason
for choosing it over each other plausible class. A mechanical test for D
established later amends this paragraph rather than being applied under it.

A candidate is not registered where the active `go.work` at its pinned
revision names a `use` module outside the pinned repository tree, including
a path that escapes the tree through a symbolic link. The candidate and the
reason are recorded, and another is selected. The analysis is not run with
the workspace disabled instead: workspace mode is part of a result's
effective context.

The registration records every module of the repository at its pinned
revision — each `go.mod` outside `vendor/`, with its module path and the
location of its `go.mod` — and fixes each as in scope or omitted before any
target is selected. An omission carries a reason drawn from the repository
or, where a rule of this protocol excludes the module, that rule. A group
stands for its members only where the group's membership is checkable from
the pinned tree: the registration states the path rule or source list
defining it, the count, and any exceptions, and the groups reconcile to the
complete inventory. Class B's buildable `main` packages are enumerated over
the in-scope set, and every target's expected owning modules are in scope.

Class C registers one designated in-scope module per repository, with the
basis for the designation, and records every other module as an omission.
Its target is `./...` run from the designated module's directory. Where the
repository's documentation does not distinguish equally documented eligible
library modules, the designated module is the root module where the root is
itself among them, and otherwise the lexicographically first of their module
paths; that tie-break is a reason of this protocol rather than one drawn
from the repository, and a peer omitted under it is recorded as excluded by
the one-module rule, beside whatever repository evidence bears on it. The
repository contributes one class-C observation, of that module and not of
the repository.

Class D may register a subset of a repository's documented application
targets. The registration then records the complete documented
application-target universe with the sources it was read from, the subset,
and a selection rule accounting for the omitted targets as well as the
chosen ones. Where the repository's own documentation distinguishes them the
rule quotes it; where it does not, the rule is a tie-break independent of
any outcome, fixed before measurement. A representative subset is not a
rule.

Corpus composition, pre-registered:

```text
3–4 services / APIs
3–4 CLI tools
3–4 controller / operator projects
2   observability projects
2   cloud / infrastructure agents
2   libraries
2   multi-binary or monorepo projects
```

Repositories are not selected for producing dramatic output.

### 14.4 Dataset unit

One observation per target.

```json
{
  "repository": "example/repo",
  "repository_kind": "multi_binary_application",
  "target": "./cmd/server",
  "target_kind": "primary_binary",
  "selection_basis": "README quick-start",
  "ownership_assertions": ["k8s.io/api -> first_party"],
  "ownership_complete": true,
  "effective_context": {
    "goos": "linux", "goarch": "amd64", "cgo": false,
    "tags": [], "module_mode": "readonly",
    "modfile": null, "overlay": null,
    "workspace": [], "tests": "exclude",
    "toolchain": "go1.26.3"
  },
  "external_packages": 528,
  "external_modules": 78,
  "direct_roots": 6
}
```

Per direct root: `REACH`, `LOST`, `SHARED`, affected modules, fully removed modules, owner sets.

No repository enters the dataset without its class and target-selection
rationale recorded, and **no confirmatory observation is admitted with
`ownership_complete == false`**. A non-empty `S_X^local` does not by itself bar an otherwise admissible target with complete ownership; §14.1's retention distinction, §3.4's identity guard and §14.6's separate comparison conditions still apply.

An observation whose ownership configuration lies outside the analysis root is
admitted only once those bytes are committed alongside the analysed repository,
or archived with the observation and verified against the recorded digest. The
analysis itself is valid either way; what is inadmissible is an assertion
nobody else can reproduce. A target whose attribution is incomplete is
either resolved by configuration or excluded, never partially counted. Corpus statistics must prevent one monorepo from dominating the sample.

The corpus method is fixed and recorded before any corpus analysis result is
computed or seen; any part bearing on admission is fixed before admission
begins. For prevalence and continuation claims, the repository is the
sampling unit: one data point per repository, whatever its target count,
and only where it retains an admitted target. Target counts are neither
quotas nor weights. Preflight-passing patterns and admitted observations are
counted separately and reported side by side.

Class C's `library_aggregate` targets are reported apart from application
targets (§14.3). Each application prevalence rate and each §14.6 criterion
states its own denominator: the admitted application repositories for which
that quantity is defined, together with the number excluded as undefined.
Groups smaller than four repositories are descriptive. The origin pool
records how the sample was drawn and is not an outcome stratum.

The registration records, for each target, the module set its pattern is
expected to match. Before any corpus analysis produces a result, every
registered target's pattern is resolved with `go list` at that target's
pinned revision and under its registered effective context, and the modules
it matches are compared with that target's expected set, their `go.mod`
locations with the recorded inventory. A mismatch halts analysis for that
target. A correction made then is a recorded pre-measurement amendment to
the registration; a mismatch not corrected before measurement is a failing
target, dropped, with its repository replaced only where it contributes no
admissible target. The expected sets freeze when the corpus-wide preflight
closes, after any amendments and whether or not any were needed.

Class B's enumeration is confirmed independently of the targets registered,
because resolving a registered target cannot discover an unregistered one.
Before any corpus analysis produces a result, every in-scope module is
scanned with `go list` under the registered effective context for buildable
`main` packages. The comparison is made on the package import paths `go
list` reports, each registered pattern resolved to its own, rather than on
the pattern strings the registration records. A registered target that is
not buildable is a failing target, dropped, with its repository replaced
only where it contributes no admissible target. A buildable `main` package
that is not registered leaves class B's required enumeration incomplete:
corrected by a recorded pre-measurement amendment, and otherwise the
repository is not measured and is replaced, since §14.3 B admits no partial
enumeration. The registration itself runs no Go command.

An observation is admissible only where its `target`, its
`effective_context` and its `first_party_modules` each equal what the
registration fixed. `matched_packages` is not registered and is not
compared. These comparisons establish which modules a target matched. They
do not establish that class C's `./...` covered every package of its
designated module, and this specification defines no check that does.

### 14.5 Target-scoping statistic

For multi-target repositories, record target-level and repository-aggregate surface, and compute:

```text
aggregate / target
```

This quantifies the error introduced by flat repository-level attribution.
The ratio compares external package surfaces; it is a surface statistic, not
the §14.6 test of changed attribution.

The repository aggregate is the packages of its registered in-scope modules
under its fixed effective context. Where only the root module is in scope,
that is the package set `./...` reports from the root. A directory the
wildcard does not report, such as `testdata` or one excluded by build
constraints, is outside that aggregate. Before an aggregate result is used,
verify its command's package coverage against the in-scope set, including
that each preflight-passing target's packages appear in the aggregate.
Knowing which modules are in scope does not establish wildcard coverage.

The aggregate is a diagnostic, not an admitted observation: §14.4's target
admission gate does not apply to it, and its status does not change the
admissibility of that repository's targets. Record its `ownership_complete`
beside its figures. If it is false, the aggregate's ratios are `N/A` and
excluded from their reported denominator, with the exclusion disclosed;
its §14.6 comparison is unscored. A target with zero external package
surface has ratio `N/A`. If the aggregate has zero external package surface,
all its ratios are `N/A` and the repository has no §14.5 ratio summary.

Compute the aggregate by one closure over the combined matched package set,
never by adding surfaces of per-module analyses. Separate analyses use
different first-party closures and frontiers: shared external surface may
be counted twice, and paths stopped at a `local` sibling may be missed.
Their sum need not reproduce one combined analysis (§2.5). Do not add a
`go.work` absent from the registered context to obtain an aggregate:
workspace mode is graph-affecting (§2.2), and that would mix a context
change with the scope change measured here.

Cert-manager is the explicit exception. Its in-scope targets occupy three
modules with no workspace in effect, so no conforming repository aggregate
is established under its registered contexts. Report its target surfaces;
its aggregate ratio and §14.6 target-scoping comparison are undefined.
Disclose its exclusion from both denominators and do not count it as
unchanged. Other repositories remain bound by the aggregate requirement;
in particular, etcd's aggregate covers its three in-scope modules under its
registered workspace context. The multi-pattern `surface` CLI path is available; its per-command package coverage passed the owner's check of 2026-10-16.

### 14.6 Continuation criteria

Continue if any of these remain common across real repositories:

```text
package ranking differs materially from module ranking
edge-removal impact differs from subtree size
a direct root is also reachable transitively
target scoping changes attribution
absolute package surface is surprising
shared ownership changes removal conclusions
reverse ownership accelerates dependency tracing
```

“Target scoping changes attribution” compares each admitted target's
per-root `reachable_packages` relation with its repository aggregate's
relation in both directions, using their `surface` documents (§8.4).
Equal root sets and equal reachable-package sets do not establish equal
relations. This reporting comparison applies to multi-target repositories
and to single-target application repositories wherever an aggregate can be
obtained under the fixed context. A target counts as changed if either
relation has a (root, package) pair the other lacks; a repository counts if
at least one of its admitted targets does.

A comparison is unscored if either document has incomplete ownership or
the aggregate has a root with non-empty `S_X^local`. The §14.5 ratio is
reported beside a scored comparison but is not its test. A ratio of `N/A`
from zero external surface can accompany a scored `changed` or `unchanged`
verdict, including where both relations are empty. Where an aggregate
cannot be obtained or the comparison cannot be scored, name the repository
and exclude it from this criterion's denominator, never counting it as
unchanged.

The executable reporting checker in `internal/scopecheck` compares the two
completed documents outside the analyzer. It refuses differing
graph-affecting context inputs (§2.2.2), while a toolchain difference
produces a warning, and a difference in Go experiments beside it a second one.
As a conservative corpus rule stricter than §4.7, it
also refuses a configuration digest mismatch or configuration present on
only one side. These refusals make no comparison; they do not produce a
negative result. The checker and its §11 fixtures must pass before any
corpus result is computed or seen.

Reconsider only if **both** are broadly true:

```text
A. edge-removal marginal impact is almost always equivalent to subtree size
AND
B. absolute target-scoped package surface adds little decision value
```

or if target scoping rarely changes conclusions, ownership classification cannot be made reliable even with configuration, or reverse ownership is redundant with existing Go commands.

Rarity of co-ownership alone is not a stopping condition. It changes which finding leads, not whether the measurements are correct.

---

## 15. Out of scope

Deferred until the analyzer is validated, and only on demonstrated demand:

```text
snapshots and snapshot diffing
CI budgets, ratchets, policy files
vulnerability scanning
binary-size attribution
hosted or SCM-integrated reporting
```

Snapshots, if added, would record target identity, external modules and packages, package edges, direct-root classification, ownership assertions, and runtime/test classification — excluding stdlib, absolute paths, and machine-local noise. Ownership transitions (`shared → sole-owned`) are the interesting diff signal, because ownership changes without module-count changes.

Vulnerability and binary-size integrations consume external tool output and annotate existing ownership results. DepMag implements neither scanner.

### 15.1 Supported host

DepMag requires a POSIX host. On Windows, run it under WSL. Native Windows is
not a supported host. This is a constraint on the host, not a feature
deferred for demand.

---

## 16. Design principles

1. Impact is edge removal, never module deletion.
2. Direct roots are the external frontier of the first-party closure, never
   "any external module a first-party package imports", and never `go.mod`
   markers.
3. Per-root `LOST` disjointness is a consequence of the frontier definition,
   not an independent assumption.
4. Packages are primary; modules are secondary aggregation.
5. Distinguish affected modules from modules fully removed.
6. `REACH = LOST + SHARED` on every row; never display `LOST` alone.
7. When ownership is uncertain, never resolve it in the direction that hides code.
8. Version resolution establishes provenance, not authorship. Only an explicit
   assertion, or an anchored target that names the module, may move a
   versioned module out of the external surface. An assertion reports the
   surface it removes, quantified per §4.6; a target records the decision on
   each affected module as `decided_by: target`.

   The asymmetry is deliberate. An assertion is a claim *about* ownership,
   made against the analysis, so it must be auditable in aggregate — how much
   surface did this claim remove? A target is the analysis scope itself, and
   its per-module `decided_by: target` answers the only question available,
   there being no "surface it removed" independent of what the user asked to
   analyse. Principle 8 governs *inference*: provenance must not be promoted
   to authorship by a version resolution or a heuristic. An anchored target
   naming a module is instruction, not inference, and is principle 9's case.
9. Only the target-owning module, a version resolution, or an explicit user
   assertion may decide an ownership class. Go's
   `Main` flag never decides one — in a workspace every member is `Main`.
10. Ownership assertions use a minimal pattern language. Contradictory and
    malformed rules are rejected, never resolved by precedence; a rule that is
    merely inert in this target is reported, not rejected.
11. An unclassified `local` bucket is reported beside the counts it is excluded from.
12. Attribution is incomplete exactly when a reachable external package has no
    frontier-root owner — not merely because a `local` module exists somewhere
    in the graph. Incompleteness is reported, never hidden and never fatal.
13. Retained surface is only called "shared with other roots" when another
    direct root owns it, and so supplies at least one surviving path. A path that
    no direct root controls can survive as well, and `who` then names its origin.
14. Target scoping is core semantics, not a filter.
15. Per-root reachable and retained sets overlap across roots; never imply additivity.
16. `who` accepts module and package subjects. For an external subject it
    always states the removal condition, and qualifies it when an unowned path
    exists.
17. Expose shared ownership rather than searching root subsets.
18. Every analysis mode computes on a real graph; `--tests=only` is a
    projection of reported sets, never a graph.
19. Test package variants stay distinct during analysis and merge only at the
    reporting boundary.
20. Standard library is excluded; `golang.org/x/*` is grouped, never excluded.
21. Reachability is not module selection; name the graph you mean.
22. The tool may reassure as well as warn.
23. No scores, grades, or value judgements.
24. One source of truth per fact; derive the views.
25. Every result carries its target and effective build context, including
    module mode, modfile, and overlay identity.
26. Graph-affecting inputs that disagree are rejected, never resolved by a
    silent precedence rule.
    Explicit exception, `-pgo` only: DepMag's package loads pass
    `-pgo=off` as a command-line argument (§9), as fixed acquisition
    policy. An inherited `-pgo` is graph-affecting to the Go command and
    is overridden. `GOFLAGS` validation runs first and may refuse the
    entry: an entry containing a quote is refused with exit 2, a `-pgo`
    entry as any other. An admitted `-pgo` entry is dropped from the
    `GOFLAGS` DepMag passes on. No profile selection is recorded: under
    this policy it cannot vary between invocations, so it tells no two
    effective contexts apart. No other inherited `GOFLAGS` entry is
    decided here.
27. A result shows a machine-local path only relatively: relative to the analysis root, inside it or beside the label of a target outside it, however far that path climbs; below a module's or a member's folder, in the label of a `...` pattern outside it that a folder names; or, as a suggested command's target, relative to the directory it was typed in; text the user wrote that DepMag does not treat as a path is carried as written (§9.4).
28. Fixture semantics are part of the specification.
29. All published numbers are measured or explicitly labelled illustrative.
30. Analysis never mutates the repository, and the default path performs no
    network access — including no module and no toolchain download.
31. Module mode follows the build context; a vendored repository is analyzed
    as vendored.
32. Validation statistics are defined on values the tool computes, never on
    counterfactual operations it does not implement.
33. Unknown is preferable to a misleading value.
34. Keep the implementation simple until profiling proves otherwise.
