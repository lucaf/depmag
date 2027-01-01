# ADR-0016 — Owner sets, and where a path that no direct root controls comes from

**Status:** Accepted
**Date:** 2026-12-24

This record proposes specification text and appended amendments to ADR-0003,
ADR-0004, ADR-0005 and ADR-0007 to ADR-0010. It applies none of them. Every
line cited is at `0a62086` (`0a62086097004f1cbf4febcc220de3fda7797dad`) unless
it says otherwise. It decides `docs/implementation/DEFECTS.md` D74, its case 3
included, and O7 in `docs/decisions/PENDING-DECISIONS.md`.

## Decision question

1. **O7.** For which packages is `owners(p)` defined, and what makes a package
   ownerless?
2. **D74.** What do `surface`, `impact` and `who` say, and what does the
   document carry, about a path that no direct root controls, when it leaves
   first-party code through something other than a `local` module, or never
   enters it?
3. **D74, case 3.** Is external code that is reached from a matched package
   owning no module part of the target's surface?

## Context

§4.8 says that a package without an owner is one of which "every path to it
leaves `F0` through an unresolved `local` module"
(`spec/depmag_spec.md:1397-1398`). D74 measures graphs on which that is false:
an `-overlay` in `GOFLAGS` makes the standard library's `testing` import an
external package. DepMag then blames a `local` module where the target reaches
none, and advises classifying it.

`DEFECTS.md` D74 names the two assumptions underneath: **A**, that a path no
direct root owns leaves `F0` through a `local` module; and **B**, that the
standard library reaches no external code. It lists the places that state or
depend on each.

**Facts and policy.** The graphs, the outputs and the counts below are
measured. What `owners(p)` ranges over, what a report says about these paths
and what rule 8 of ADR-0003 means are policy, and the owner's.

### Measured

A binary built from `0a62086`, go1.27.1, darwin/arm64, with `GOENV=off`,
`GOWORK=off` and `GOPROXY=off`. *testmodes* is a copy of
`internal/collect/testdata/testmodes` with D74's package `lone` added: it
imports nothing, and its test file imports only `testing`. *mixed* is a scratch
module, `example.com/mx`, whose layout is under *Required fixtures*. Each
overlay adds one file to `testing`, importing the package named.

- **D74's cases reproduce.** Case 1 (`surface --tests=include ./lone`), case 2
  (`impact` and `surface --tests=include ./app`) and case 3
  (`surface testing ./lone`) give D74's counts and sentences.
- **Advice can fail where a `local` module is there.** In *mixed*, `./mixed`
  imports the `local` module `example.com/mx/tools`, which imports
  `corp.example/e`, and `testing`, which imports `corp.example/e/sub`. DepMag
  reports two ownerless packages, blames `tools` for both, and says "Resolve
  ownership in .depmag.json". With `tools` classified first-party, one package
  is still ownerless and attribution is still `INCOMPLETE`.
- **A `local` module can be on the path and not be where it leaves.** Where
  `testing` imports `tools`, the package behind it is ownerless whether `tools`
  is unclassified or classified first-party.
- **An owner does not exclude these paths.** For `surface testing ./app` in
  *testmodes*, `corp.example/aaa` has one owner, itself, and `LOST` 0: the path
  from the matched `testing` survives the cut. Without the overlay it has
  `LOST` 1.
- **The Go command accepts the graph.** `go test ./lone`, and `go build` of
  *mixed*'s `./mixed`, exit 0 with an overlay.
- **An overlay cannot be combined with a workspace.** DepMag refuses one while
  a `go.work` is active, so no fixture that is a workspace can carry one.
- **The rules below agree with today's results.** A script written apart from
  DepMag computed `F0`, the owner sets and the origins from the packages and
  imports of `surface` documents, by the definitions of this record. Over the
  modules under `internal/collect/testdata`, in `--tests=exclude` and
  `--tests=include`, 542 runs gave a document and 63 of those had an unowned
  path to report. In every one the owner sets, `ownership_complete`, the
  ownerless count and each `retained_via_local` agreed, the `local` origins of
  the ownerless packages were `unresolved_local_boundaries`, and no origin was
  of another kind. On the overlay graphs of *Required fixtures* it gives the
  origins listed there.

D74 looked for no other way to reach such a graph, and neither did this record.

## Minimal counterexample or motivating case

```text
app                first-party, matched            F0 = {app}
app      -> tools                                  tools is `local`
app      -> testing                                testing is standard library
tools    -> e                                      e, e/sub external, one module
testing  -> e/sub                                  (by an overlay)
```

No edge from `F0` enters external code, so there is no direct root, and `e` and
`e/sub` are ownerless. §4.8's sentence is true of `e` and false of `e/sub`.
Classifying `tools` first-party puts it in `F0`, makes `tools -> e` an entry
edge and gives `e` an owner. It does nothing for `e/sub`.

## Decision

The choices of items 1 to 3 are the owner's directions of 2026-12-24 for this
draft, with the owner's answers of the same day on eight points the directions had
left open, and the corrections, answers and directions of 2026-12-25 (*The owner's
answers*, below). What none of these decides is this record's proposal, and that
section lists it. None of this is the acceptance of the text. The ground is §1's:
DepMag answers which direct dependencies own a target's third-party surface, what
survives when one import is cut, and what must stop for a dependency to disappear.
An answer that names the wrong cause, or hides code the target reaches, fails that
question.

1. **Owner sets (O7).** `owners(p)` is defined for reachable external packages
   and for no others. An **ownerless** package is a reachable external package
   whose owner set is empty. The definition gives no cause. That is a different
   condition from having a path that no direct root controls: a package with an
   owner can have one too. Test variants merge as they do now: a package path's
   owners are the union of its variants' owners.
2. **Origins (D74).** Such a path is **unowned**, and its **origin** is the
   first package on it after its last package in `F0`, or its first package
   where none is in `F0`. An origin is a `local` module, a standard-library
   package that `F0` imports, or a matched package that owns no module. Documents
   name the origins. Reports name them too, except that each block of a screen
   for which every origin concerned is a `local` module stays as it is today. That
   has one exception, whatever the origins: `who`'s two sentences about a
   subject without an owner, and the row of `who --packages` for a package
   without one, say that no direct root *owns* it (*Reports*, below).
   The origins are given:
   - in the target, of the paths to its ownerless packages;
   - for each direct root, of the unowned paths to what the root retains
     through no other direct root. A package that another direct root also owns
     is retained through that root, and counted so, even where it has an unowned
     path too; `who` then names that path's origin;
   - for a `who` subject, of its unowned paths, whether or not it has an owner.

   `retained_via_local` keeps its exact set, `S_X \ S_X^root`, and its name.
   The specification says that it holds what is retained outside the other
   direct roots, and that the name is no evidence of a `local` module.
   `schema_version` stays 1. A report advises classifying a module to settle
   ownership only where a `local` module is an origin, and does not promise how
   much that settles (*What classification can settle*, below).
3. **A matched package that owns no module (case 3).** What is reached from it
   counts. The package itself is not third-party surface and is no direct root.
   An external package that no direct root owns is ownerless. That is an empty
   owner set under §3.4's `R_X`, and not the absence of plain reachability:
   where every path from a root to a package re-enters `F0`, the root reaches
   the package and does not own it.

**Unchanged.** The definitions of `F0`, direct roots and entry edges; `R_X`,
`L_X`, `S_X` and every count; `ownership_complete`; the guard on §3.4's
identity; §14.4's admission rule and §14.6's scoring; the refusals of overlays,
that of an overlay in a workspace included; and the offline and read-only
contract.

### Why the three kinds are all there are

Let `p` be a reachable external package and `π` a path from a target root to it.
`p` is not in `F0`, so where `π` has a package in `F0`, one follows the last of
them. Call it `o`; where `π` has none in `F0`, let `o` be its first package.

- **After a package of `F0`.** `o` is not first-party: a first-party package
  that a package of `F0` imports is in `F0` (§2.4). If `o` is external, the edge
  into it is an entry edge (§2.6) and the path is that direct root's. Otherwise
  `o` is `local` or owns no module. A package that is imported and owns no module
  is a standard-library package.
- **First on the path.** `o` is a target root outside `F0`. A matched package
  that owns a module is first-party (§4.3.1), so it is in `F0`. So `o` owns no
  module. File arguments also make such a package, but cannot be combined with
  patterns (§4.3.1), so `o` is a standard-library package or, in a test-aware
  load, that package's external test package, as `testing_test` is of `testing`.

An implementation that meets an origin of no kind has a fault, and stops with
an internal error rather than emit it.

### Why the origins are the cause of `S_X^local`

For a direct root `X` and a package `p` in `R_X`, `p ∈ S_X^local` exactly when
`X` is `p`'s only owner and `p` has an unowned path.

- **If it has one,** let `o` be its origin. Where the path enters `F0`, replace
  the part before `o` by a path inside `F0` from a matched package
  (ADR-0004, Lemma 2). Nothing on the result is an entry edge: the part inside
  `F0` has none, `o` is not external, and after `o` no package is in `F0`. Where
  the path never enters `F0` it has no entry edge either. So `p` survives the
  cut, and with no other owner it is in `S_X^local`.
- **If it is in `S_X^local`,** some path to `p` survives the cut. Were its
  origin external, the edge into it would be an entry edge of a root `C`. `C` is
  not `X`, since the edge survived. The rest of the path never enters `F0`, so it
  is a walk of `C`'s, and `C` owns `p`, which has no owner but `X`. So the path is
  unowned.

The same holds of packages reported by package path, whose variants are several
nodes. If `X` alone owns the package and some variant is in `after`, the argument
applies to that variant, whose owners are among the package's. So a package's
origins are the union over its variants, and `retained_origins` is empty exactly
where `retained_via_local` is.

**A package that another direct root owns is retained through that root.** Let
`Y`, not `X`, own `p`. A path inside `F0` to the tail of an entry edge of `Y`,
then that edge, then `Y`'s walk to `p`, has no other entry edge. So it survives
the cut of `X`. `p` can have an unowned path as well, which survives too. So
"through other roots" is true of `S_X^root`, and does not say that every
surviving path is root-owned.

An ownerless package has only unowned paths: were the origin of one external,
that root would own it. So each external package that survives a cut is retained
by another root, or is in `retained_via_local`, with its origins in the root's
row, or was never in `R_X`. In the last case another root owns it, or it is
ownerless and its origins are the target's.

### What classification can settle

**Where no unowned path to `p` has a `local` origin, classifying `local` modules
gives `p` no further direct root.** Suppose it did. Then a first-party chain now leads
from a package of the old `F0` to a package that reaches `p`. The first package
of the chain outside the old `F0`, after its last package in it, was `local` and
imported from `F0`; from there the chain reaches `p` without entering the old
`F0`. So it was a `local` origin of `p`. Classifying a module external adds a direct
root of `p` only by an edge from `F0` into that module, after which a path reaches
`p` without entering `F0`: the module was, again, a `local` origin of `p`. Advice to
classify would be empty here, and none is given.

**Where one has, no limit is stated.** Classifying a module first-party puts more
packages in `F0`, and so changes paths of which the module is not an origin.
*Measured*, on *mixed* with an overlay that makes `testing` import `tools`:
`./mixed` reaches `e` by `tools` and by `testing -> tools`, with the origins
`tools` and `testing`. With `tools` first-party, `e` has an owner and no unowned
path is left. On the counterexample above the same classification leaves
`e/sub` ownerless. So a report says that paths from the other origins *may*
remain, and never that they do or do not.

### ADR-0004's Lemma 3 and its propositions

Lemma 3 says that a path from a target root to an external package "always has
at least one edge whose tail is in `F0`"
(`docs/decisions/ADR-0004-frontier-stopping-traversal.md:225`), because a
matched package owning no module "reaches no external package" (`:231`). Case 3
refutes both: `testing -> corp.example/aaa` starts at a matched package and
never enters `F0`. In cases 1 and 2 the first claim holds, since the path enters
`F0`, and the crossing's head is a standard-library package, which the lemma's
second case, "`v` not external", covers.

| Conclusion | Uses the first claim | Still holds, and why |
|---|---|---|
| Lemma 3, on a path that has such an edge | it is the premise | yes: the argument about the last such edge is unchanged |
| Proposition 1, disjoint `L` sets | yes, "Apply Lemma 3" (`:248`) | yes. `p ∈ L_A` means that every path to `p` uses an edge of `E_A`, or it would survive the cut. That edge's tail is in `F0`, so the crossing exists. §3.4 already argues it so |
| Proposition 2, `L_X ⊆ R_X` | through Proposition 1's argument (`:259`) | yes, for the same reason |
| Proposition 3, two owners are never lost | no: it uses Lemma 2 | yes |
| Proposition 4, the guard is sufficient | no: it uses Propositions 1 to 3 | yes, as long as `S_X^local` is everything retained outside the other roots |
| `unresolvedBoundaries`' "Sound and complete" (`internal/reach/owners.go:430`) | yes | only of `local` origins, as D74 says |
| "no owner implies incomplete" (`internal/model/model.go:793`) | its comment does | yes: `frontierExits` also starts from matched packages outside `F0` (`internal/reach/owners.go:540-542`) |

Proposition 4's condition is why `retained_via_local` keeps its set. *Measured*
on case 2, with the second clause of the guard removed from the analysis and, in
a second build, from the reported sets: each run exits 2 with "internal
invariant violated", 6 external packages less 4 lost against 1 with two owners.

## Reports

The specification would fix what a report says. The owner's answer on point 4
accepted the wording of the screens as it stood on 2026-12-24. On 2026-12-25 the
owner decided more:

- the corrections: where some origin is not a `local` module, `who`'s screen for a
  subject without an owner says "owns", not "reaches"; and which origins one list
  shows, and in what order;
- the answers on "reaches": "owns" replaces "reaches" also in today's "none: no
  direct root reaches this subject." and in the row of `who --packages`, where
  every origin is a `local` module as elsewhere; and the removal sentence says
  there that cutting the direct-root entry edges alone cannot remove the subject;
- the answer on the heading: the attribution block's heading says "Non-local
  origins", where the wording of 2026-12-24 had "Other origins".

That this new removal sentence of `who` also serves where some origin is not a
`local` module is this record's proposal.

**A block for which every origin concerned is a `local` module keeps today's
bytes**, and so does one that concerns no origin. The one exception is what `who`
says of a subject, and `who --packages` of a package, without an owner, below. In
the summaries of what a root retains, which are `surface`'s rows and cross-check
and `impact`'s split and retained modules, "an unresolved local boundary" and "via
unresolved local" are then true. They do not say which `local` module retains a
root's packages; the document's `retained_origins` and `who` do. The attribution
block names the local boundaries of ownerless packages, and keeps its wording.
What follows is for the other blocks.

*Concerned* means, by what is printed and not by the command:

- for the attribution block, which `surface` and `impact` both print
  (`internal/report/impact.go:94`), and for the empty ranking: the origins of the
  paths to every ownerless package of the target, before the projection of
  `--tests=only`;
- for `surface`'s table and cross-check, and for `impact`'s split and retained
  modules: the origins in every row's `retained_origins`, of the whole target and
  as reported. Where no row has any, those parts keep today's bytes;
- for `who`: the subject's origins.

These choose the *words* of each block, by one rule applied block by block. What a
block *names* is narrower: the origins its own field reports. The attribution
block names those of `ownerless_origins`, `surface` names under each root that
row's `retained_origins`, and `impact` names those of the root it was asked about.
So `impact` on a root that retains nothing outside the other roots says "through
no direct root" with 0, and names no origin.

**The attribution block**, for the counterexample above:

```text
Unresolved local boundaries
  example.com/mx/tools  [replace -> ./tools]

Non-local origins of paths no direct root controls
  standard-library package testing

Ownerless external packages
  2  (no direct root controls any path to them)

Resolve ownership in .depmag.json before relying on root-level rankings.
Paths from the other origins may still have no direct root.
```

A matched package reads `matched package testing, which belongs to no module`.
"Unresolved local boundaries" with its list, and the last paragraph, are printed
only where a `local` module is concerned. Without one, "Non-local origins of paths
no direct root controls" is the first heading under `INCOMPLETE`, and the
attribution block ends at the count. Under `--tests=only`, each of the two
headings that is printed and has no origin on the test-only surface has "none on
the test-only surface" under it, as "Unresolved local boundaries" has today, and
the sentence that today says "The boundaries and the count below are for the
test-only surface." says "The origins and the count".

**The empty ranking**, where it says that external surface is reachable, ends: "no
direct root controls any path to it. The origins of those paths are named above."

**The table** calls its column for `S_X^local` `NO-ROOT`, "packages that remain
reachable through no direct root", and the sums below name it so. After the
table each root with such packages is listed with its origins. The cross-check
line reads "these roots have surface that survives only on paths no direct root
controls:".

**`impact`** labels the split `through another direct root` and `through no direct
root`, names this root's origins below the split, and says of a retained module
"also reachable on a path no direct root controls".

**`who`**, for a subject with an owner:

```text
Ownership
  sole owner: corp.example/e   (ownership cardinality 1)
  INCOMPLETE — at least one path to this subject is controlled by no direct root:
    through local module example.com/mx/tools
    through standard-library package testing

Removal condition
  Eliminating the listed root paths is necessary but not sufficient: every path
  through the origins above must be eliminated as well.
  Resolve ownership of example.com/mx/tools first; paths from the other origins
  may remain.
```

A matched package reads `from matched package testing, which belongs to no
module`. The last sentence appears only where a `local` module is an origin.

**`who`, for a subject without an owner**, changes two sentences whatever the
origins are, and `who --packages` changes the row of a package without an owner.
Each of the three says today that no direct root "reaches" it, and one can, by
re-entering `F0` (F26, F27). Where every origin is a `local` module, the rest of
the screen is today's:

```text
Direct-root owners
  none: no direct root owns this subject. Every path to it leaves
  first-party code your target reaches on its own through a local module.

Removal condition
  No direct root owns this subject, so cutting the direct-root entry edges alone
  cannot remove it.
  Resolve ownership of example.com/ol/tools to determine the removal condition.
```

Where some origin is not one, "Every path to it leaves ..." is left out,
*Ownership* names the origins as above, and the condition goes on "Every path
through the origins above must be eliminated." Where a `local` module is among
them, the advice closes it, in the words it has for a subject with an owner.
Several `local` modules are joined with ", ", as today's advice joins them
(`internal/report/who.go:439-445`). So for the module `corp.example/e` of the
counterexample above:

```text
Direct-root owners
  none: no direct root owns this subject.

Ownership
  no direct-root owner
  INCOMPLETE — at least one path to this subject is controlled by no direct root:
    through local module example.com/mx/tools
    through standard-library package testing

Removal condition
  No direct root owns this subject, so cutting the direct-root entry edges alone
  cannot remove it. Every path through the origins above must be eliminated.
  Resolve ownership of example.com/mx/tools first; paths from the other origins
  may remain.
```

Where no origin is a `local` module, the condition ends at "must be eliminated."
The row reads "ownerless: no direct root owns it" on every screen that has one,
also where the subject is a module with an owner and only that package has none.

`surface`, `impact` and `who` print the origins of one list in the document's
order: every `local` module, and the first ten of the others, then "... and N
more", as `impact` does for import edges (`internal/report/impact.go:103-104`). A
target that names `cmd/...` beside a package of a module can have many. The
document lists them all.

## The document

Three fields, each a list of `{ "kind", "path" }`:

| Field | Where | Origins of |
|---|---|---|
| `ownerless_origins` | the envelope, after `ownerless_external_packages` | paths to the ownerless packages that are reported |
| `retained_origins` | each `surface` row and the `impact` payload, after `retained_via_local` | unowned paths to that row's `retained_via_local` |
| `unowned_path_origins` | `who`'s `"owners"` answer, after `unowned_path_boundaries` | unowned paths to the subject |

`kind` is `local_module`, `standard_package` or `matched_package`; `path` is the
module path, or the package path. One standard-library package can appear twice,
as a package `F0` imports and as a matched one: the user ends the two differently.
Lists are ordered by `kind`, then `path`, compared byte by byte.

Case 2's `impact` would carry:

```json
"retained_via_local": ["corp.example/aaa"],
"retained_origins": [{"kind": "standard_package", "path": "testing"}]
```

`local` origins are listed here as well as in `unresolved_local_boundaries` and
`unowned_path_boundaries`. Those two keep their values and are the `local`
entries of the new lists, so a reader needs one field for the whole answer. The
producer asserts that they agree. This bends §8.4's rule that a view is not
emitted "when it is a union or a count of what the document already carries"
(`spec/depmag_spec.md:2488-2490`) and principle 24, and S5 states it as an
exception. The older fields cannot go while the version is 1. Leaving `local`
origins out of the new lists would avoid the repetition, but a reader who took a
new list for the whole answer would then be wrong wherever a `local` module is
one of several origins.

Each field is emitted because deriving it restates a rule: a consumer would need
`F0`, which no document emits (`spec/depmag_spec.md:2560`) and an `impact` or
`who` document does not let it derive, and §3.4's walk. None
is in `effective_context`, whose keys `internal/corpusownership` requires
exactly (`internal/corpusownership/document.go:141-148`), or part of a result's
identity.

**What the lists do not say.** They are per scope, not per package: a row whose
packages are kept by two origins does not say which keeps which. `who` on the
package does. `retained_origins` covers `retained_via_local` only. A package
that another root also owns is in `retained_by_root`, since that root retains it,
and where it has an unowned path too, `who` reports it.

## Alternatives considered

The owner's directions, and the answer on point 2, exclude each of these.

### O7: an owner set for every package, empty outside external code
Every count and document would be the same. "Ownerless" would then need its own
restriction to external packages, or `fmt` would be ownerless, and `who`'s
sentence "has no owner set, which is not the same as having no owner"
(`internal/report/who.go:299`) would be false. The definition chosen says in one
place what `R_X` already implies.

### D74: neutral words, and no cause in the document
The screens would say "a path no direct root controls" and stop. That is true,
but it leaves "what must be eliminated" unanswered, and case 2's `impact`
document would still differ from `localboundary`'s only in `modules`.

### D74: move these packages out of `retained_via_local`
The name would become exact. But a consumer that tests this list for emptiness
would read "nothing is retained outside the roots" where something is.
*Measured*: with the list emptied in case 2's document, used as the aggregate,
`scopecheck` prints `unchanged` and exits 0 where it prints `unscored` and exits
3 today. The guard on §3.4's identity would need a second clause in two places.
A document of an earlier build would mean something else under the same name, so
the version would have to change, and the three readers refuse any other version.

### D74 and case 3: refuse the graph
A run that exits 2 would make both assumptions true. §4.8 says of incomplete
attribution that "Refusing to run would be worse"
(`spec/depmag_spec.md:1480-1481`), the Go command accepts these graphs, and
ADR-0015's fixtures require case 2's `who` to give a result
(`docs/decisions/ADR-0015-output-that-cannot-be-written.md:419`).

### Case 3: do not count what only such a package reaches
This reads rule 8 as a statement about reachability. §3.2's target roots are the
matched packages (`spec/depmag_spec.md:511`), so it would need another set of
roots. In `surface testing ./app` it would report `corp.example/aaa` as lost
(*inferred*), although the target the user named still reaches it.

### Name the standard-library package that imports external code
For `app -> net/http/httptest -> testing -> aaa` that is `testing`, not the
origin `net/http/httptest`. It is closer to the overlay. But it does not say
where the target's own code can stop the path, and it is one of possibly many
such edges on it. The `surface` document's `packages` holds every import.

## Consequences

### Positive
- No report names a `local` module that is not where a path leaves, and none
  advises a classification that cannot help.
- One set of words serves every block that concerns another origin than `local`
  modules, and the two readings of `retained_via_local` no longer compete.
- The guard, the counts and the scoring do not change, so no archived result
  has to be read again.

### Negative / tradeoffs
- `retained_via_local` and `S_X^local` keep names that do not say what they hold.
- Every document grows by at least one list, `[]` on ordinary targets, and every
  recorded document is compared through one more insertion.
- Lines of two recorded screens, cases 09 and 15 of the `who` baseline, are edited,
  and so is the "about" text of its `cases.json`.
- One more table shape exists, with `NO-ROOT`, for graphs that are rare.
- `surface` and `impact` do not say that a package another root owns has an
  unowned path as well. Only `who` on it does.
- An origin is not the overlay. DepMag names the standard-library package; that
  an overlay is in effect is on the screen already, under *Build context*.
- The corpus reports' own labels, such as "Retained only via local"
  (`internal/corpusreport/blocks.go:577`), would be loose for such a target. They
  stay: changing them changes committed reports that hold no such target.

### Compatibility / migration
- A version-1 document without the new fields is valid. It leaves the origins
  unreported, and their absence is no evidence that a `local` module retains
  anything.
- **The three readers accept the fields and keep their outcomes.** *Measured* by
  adding `ownerless_origins` and `retained_origins` to cases 1 and 2's
  documents. `scopecheck` prints `unscored` and exits 3 with case 2 as the
  aggregate, with and without them. `internal/corpusownership`'s
  `parseDocument` and `internal/corpusreport`'s `parseDoc` accept both, with the
  same roots, counts and, in `corpusreport`, retention classes.
- **The corpus.** The registered collection context has `GOFLAGS=""` and no
  overlay (`docs/implementation/CORPUS-REGISTRATION.md:1126`). *Inferred*: the
  archived documents hold no such path. The archive was not opened.
- §14.4 has an incomplete target "either resolved by configuration or excluded",
  and both stay possible. Where no origin is a `local` module, classifying `local`
  modules does not complete it. Another assertion can: with `corp.example/aaa`
  asserted first-party, case 1 is complete (*measured*). Whether such an assertion
  is admissible is §14.4's question, and unchanged.
- Programs outside this repository that read these fields cannot be searched.

## Specification impact

Each *Current* block is the text at `0a62086`, copied by script. Section and line
numbers are of that file. The proposals do not overlap and apply together.

**S1. §2.4** (`spec/depmag_spec.md:372-374`).

*Current*

> `F0` is the region of the graph the project itself controls. Traversal stops
> at the first edge leaving it, in either direction: an external package, or a
> `local` package whose ownership has not been established.

*Proposed*

> `F0` is the region of the graph the project itself controls. Traversal stops
> at the first edge leaving it, whichever it enters: an external package, a
> `local` package whose ownership has not been established, or a
> standard-library package.

**S2. §3.4** (`spec/depmag_spec.md:662-665`).

*Current*

> The second does not follow from the first: a package can have a root owner and
> still survive that root's removal along a path through an unresolved `local`
> module, in which case it is lost by no root, owned by one, and the two sides
> of the identity differ by exactly the packages in that position. Both

*Proposed*

> The second does not follow from the first: a package can have a single root
> owner and still survive that root's removal along a path that no direct root
> controls (§4.8), in which case it is lost by no root, owned by one, and the two
> sides of the identity differ by exactly the packages in that position. Both

**S3. §4.3.1** (`spec/depmag_spec.md:909-913`).

*Current*

> A no-module package **among** the matched packages of an otherwise valid
> anchored target is neither an error nor filtered out. It owns no module and
> contributes no external surface, and the block can be large — `cmd/...`
> resolves to hundreds of standard packages — but that is the user's own naming,
> recorded as such.

*Proposed*

> A no-module package **among** the matched packages of an otherwise valid
> anchored target is neither an error nor filtered out. It owns no module, is
> not itself third-party surface and is no direct root, and the block can be
> large — `cmd/...` resolves to hundreds of standard packages — but that is the
> user's own naming, recorded as such. It is a target root (§3.2), so an external
> package reached from it is part of the target's surface. Where no direct root owns that
> package, it is ownerless (§4.8).

**S4. §4.8, the screen and document examples** (`spec/depmag_spec.md:1339-1369`).

The opening example above it has 80 external packages and no direct root, so all
80 are ownerless, and both examples say 80. The screen example is an excerpt, the
block that `attribution` prints (`internal/report/surface.go:155-188`). The title
and the two counts that stood above it are not lines of the build's screen, and
the build puts two spaces before each bracket (`internal/report/surface.go:177`,
`:251`).

The screen (`internal/report/surface.go:176`) and the document
(`internal/report/document.go:570`) list the same boundaries, and both in sorted
order (`internal/reach/owners.go:476-478`), so both examples list
`example.com/bar` first.

The count sentence takes the words and the line break of today's build
(`internal/report/surface.go:184-186`), which stay where every origin is a `local`
module, as here. Commit `d492fe4` replaced "the first-party closure" by
"first-party code your target reaches on its own", the words of the legend of
`REACH` (`internal/report/surface.go:361-364`). That legend is printed with a
ranking (`internal/report/surface.go:490`) and with `impact`'s split
(`internal/report/impact.go:161`). A target without a direct root has neither.
Commit `a94066f` added the comma after "on its own" and put the line break before
these words. Their messages call the two changes repairs of review findings that
"the owner accepted" and "the owner selected".

The ADRs, `docs/decisions/PENDING-DECISIONS.md` and `docs/implementation/` were
searched for the sentence and for both commits, with line breaks ignored. None
records a decision on its words, so the two messages are the only record of one.
`docs/implementation/DEFECTS.md:2636-2637` (D74) quotes the sentence as printed
output, and `docs/implementation/MILESTONE-0009.md:528-531` records the legend's
words.

*Current*

> DepMag must not present root-level ranking as complete in this state. It
> reports the condition explicitly:
>
> ```text
> Third-party surface — ./cmd/server
>   external packages:  80
>   external modules:   12
>
> Ownership attribution
>   INCOMPLETE
>
> Unresolved local boundaries
>   example.com/foo      [go.work]
>   example.com/bar      [replace -> ./third_party/bar]
>
> Ownerless external packages
>   27  (every path to them leaves the first-party closure through a
>        local module, so no direct root owns them)
>
> Resolve ownership in .depmag.json before relying on root-level rankings.
> ```
>
> Machine-readable results carry the same fact:
>
> ```json
> {
>   "ownership_complete": false,
>   "unresolved_local_boundaries": ["example.com/foo", "example.com/bar"],
>   "ownerless_external_packages": 27
> }
> ```

*Proposed*

> DepMag must not present root-level ranking as complete in this state. It
> reports the condition explicitly. For the target above, this is an excerpt of
> `surface`'s screen, the attribution block alone:
>
> ```text
> Ownership attribution
>   INCOMPLETE
>
> Unresolved local boundaries
>   example.com/bar  [replace -> ./third_party/bar]
>   example.com/foo  [go.work]
>
> Ownerless external packages
>   80  (every path to them leaves first-party code your target reaches
>       on its own, through a local module, so no direct root owns them)
>
> Resolve ownership in .depmag.json before relying on root-level rankings.
> ```
>
> "First-party code your target reaches on its own" is `F0`, as §2.4 defines it.
> The words are those of the legend that DepMag prints for a ranking's `REACH`,
> where §6.2's example says "the first-party closure".
>
> Machine-readable results carry the same fact:
>
> ```json
> {
>   "ownership_complete": false,
>   "unresolved_local_boundaries": ["example.com/bar", "example.com/foo"],
>   "ownerless_external_packages": 80,
>   "ownerless_origins": [
>     {"kind": "local_module", "path": "example.com/bar"},
>     {"kind": "local_module", "path": "example.com/foo"}
>   ]
> }
> ```

**S5. §4.8, ownerless packages and origins** (`spec/depmag_spec.md:1397-1400`).

*Current*

> A package with no frontier-root owner is **ownerless**: every path to it
> leaves `F0` through an unresolved `local` module. Only the local boundaries
> lying on ownerless paths are reported as unresolved; a `local` module sitting
> downstream of a root is not a boundary and is not listed.

*Proposed*

> Owner sets are defined for reachable external packages and for no others. An
> external package whose owner set is empty is **ownerless**. A package that is
> not external has no owner set, and is not ownerless.
>
> Take a path in the graph from a target root to an external package, and on it
> the first package after its last package in `F0`, or its first package where none
> is in `F0`. Where that package is external, the edge into it is an entry edge, and the
> rest of the path is that direct root's. Where it is not, no direct root controls
> the path: the path is **unowned**, and that package is its **origin**. An origin
> is of one of three kinds:
>
> ```text
> local_module      a package of a `local` module; the module is what is named
> standard_package  a standard-library package that a package of F0 imports
> matched_package   a matched package that owns no module, first on the path
> ```
>
> Every path to an ownerless package is unowned. A package that has an owner can
> have an unowned path as well. The standard library as distributed imports no
> external package; an `-overlay` in `GOFLAGS` can make it import one.
>
> `unresolved_local_boundaries` holds the `local_module` origins of the paths to
> ownerless packages, and no others. An origin is determined path by path: the
> same `local` module can be the origin of one path and lie downstream of a direct
> root, or of another origin, on another. One that is the origin of no path to an
> ownerless package is not listed. The list repeats entries of
> `ownerless_origins`, as `unowned_path_boundaries` does of `unowned_path_origins`
> (§8.4). They are kept for the readers of version 1, as an exception to §8.4's
> rule on views, since the document already carries what they hold, and to §16
> principle 24. The producer asserts that they agree.

**S6. §4.8, variants** (`spec/depmag_spec.md:1403-1409`).

*Current*

> `p` above is the package path, not the node. A path's owners are the union of
> the owners of its variants. A path is ownerless only when no variant of it has
> an owner, and `ownership_complete` is judged on those merged owner sets, one
> per reachable external package path. A variant reached only through a `local`
> module does not make its package ownerless when another variant of the same
> package has a root owner: that is the "too narrow" case above, with the two
> routes arriving at different variants of one package.

*Proposed*

> `p` above is the package path, not the node. A package path's owners are the
> union of the owners of its variants. A package path is ownerless only when no
> variant of it has an owner, and `ownership_complete` is judged on those merged
> owner sets, one per reachable external package path. A variant reached only
> along unowned paths does not make its package ownerless when another variant of
> the same package has a root owner: that is the "too narrow" case above, with
> the two routes arriving at different variants of one package. The origins
> reported for a package are those of the unowned paths to any of its variants.

**S7. §4.8, the split** (`spec/depmag_spec.md:1411-1437`).

*Current*

> #### `SHARED` is not "shared with other roots" when boundaries exist
>
> `S_X` is defined as `R_X ∩ after` — X's reachable surface that survives
> cutting `X`. The `surface` table labels it *packages that remain reachable
> through other roots*. That label is only true when every surviving path is
> itself root-owned.
>
> With an unresolved local boundary, a package can survive through
> `F0 -> L -> ...` rather than through another root. Reporting it as shared
> with other roots would be false.
>
> `S_X` is therefore split:
>
> ```text
> S_X^root  = S_X ∩ ( ⋃_{Y ≠ X} R_Y )              retained through another root
> S_X^local = S_X \ S_X^root                        retained only via an
>                                                    unresolved local boundary
> ```
>
> `S_X^root` is written on the owner sets rather than on a fresh reachability
> computation deliberately. `Reachable( ⋃_{Y ≠ X} E_Y )` read as plain graph
> reachability — the sense §3.2 uses — is not the same set: it follows paths
> that re-enter `F0` and leave again elsewhere, so a package retained only
> through an unresolved `local` boundary can appear inside it and be labelled
> *retained through another root*, which is the false label this subsection
> exists to prevent. `R_Y` stops at `F0` (§3.4), and that is the traversal
> meant here.

*Proposed*

> #### When `SHARED` is "shared with other roots"
>
> `S_X` is defined as `R_X ∩ after` — X's reachable surface that survives
> cutting `X`. The `surface` table labels it *packages that remain reachable
> through other roots*. That label is true of a package exactly when another
> direct root owns it: `p ∈ R_Y` for some `Y ≠ X`, by §3.4's walk and not by plain
> reachability. Such a root supplies at least one path that survives the cut. The
> label does not say that every surviving path is root-owned, since the package can
> have an unowned path as well. `impact` answers what remains reachable through
> other dependencies (§1), and `surface` counts the same set: the package is in
> `S_X^root`. `who` answers what must be eliminated to remove it (§1): it says
> that an unowned path exists and names its origin.
>
> Where `X` is the only owner of a package that has an unowned path, the package
> survives along such paths alone, as `F0 -> L -> ...` through a `local` module, and
> through no other root. Reporting it as shared with other roots would be false.
>
> `S_X` is therefore split:
>
> ```text
> S_X^root  = S_X ∩ ( ⋃_{Y ≠ X} R_Y )              retained through another root
> S_X^local = S_X \ S_X^root                        retained through no other
>                                                    direct root
> ```
>
> `S_X^local` is everything retained outside the other direct roots, whatever
> retains it. Neither its name nor that of `retained_via_local`, the field that
> carries it, says that a `local` module does. Each package in it has `X` as its
> only owner and has an unowned path, and the origins of those paths say what
> retains it.
>
> `S_X^root` is written on the owner sets rather than on a fresh reachability
> computation deliberately. `Reachable( ⋃_{Y ≠ X} E_Y )` read as plain graph
> reachability — the sense §3.2 uses — is not the same set: it follows paths
> that re-enter `F0` and leave again elsewhere, so a package retained only
> along an unowned path can appear inside it and be labelled
> *retained through another root*, which is the false label this subsection
> exists to prevent. `R_Y` stops at `F0` (§3.4), and that is the traversal
> meant here.

**S8. §4.8, display rules** (`spec/depmag_spec.md:1441-1445`).

The first two rules now say which sets they are judged on: the reported ones, as
the later rules do for what is retained. `surface` chooses its columns so today
(`internal/report/surface.go:421`). *Measured* on
`internal/collect/testdata/localboundary/app` in its own workspace, `surface
./cmd/app`: the split columns under `--tests=exclude`, and the one column `SHARED`
under `--tests=only`, where the reported `S_X^local` of `corp.example/e` is empty
and that of the analysis is not.

*Current*

> - when `S_X^local` is empty for every root — the common case — the table shows
>   a single `SHARED` column and the "through other roots" label is accurate;
> - when any `S_X^local` is non-empty, the column is split, or `SHARED` is
>   relabelled `RETAINED` with the local portion reported separately. The
>   "through other roots" wording is never used over an unresolved boundary.

*Proposed*

> - when the reported `S_X^local` of every root is empty — the common case — the
>   table shows a single `SHARED` column and the "through other roots" label is
>   accurate;
> - when any root's reported `S_X^local` is non-empty, the column is split, or
>   `SHARED` is relabelled `RETAINED` with the packages of `S_X^local` reported
>   separately. The "through other roots" wording is never used over them;
> - a report uses words that blame a `local` module alone, such as "only across
>   an unresolved local boundary", only where every origin of the paths concerned
>   is a `local` module, and advises classifying one to settle ownership only
>   where at least one is. The paths concerned are, for incomplete attribution,
>   on whichever screen states it, the paths to every ownerless package of the
>   target, before §10.2's projection; for what is retained, the unowned paths to
>   every root's reported `S_X^local`; for `who`, those to the subject;
> - where some origin of the paths concerned is not a `local` module, the report
>   names the reported origins of its own scope (§8.4), of every kind: for
>   incomplete attribution `ownerless_origins`, for what one root retains that
>   root's `retained_origins`, and for `who` `unowned_path_origins`. One list on a
>   screen shows its origins in §8.4's order, by `kind` and then `path`, each
>   compared byte by byte: every `local_module` one, and the first ten of the
>   others. Where it omits any, it says how many. The document lists every origin.
>   An empty list names none;
> - where every origin of the unowned paths to every root's reported `S_X^local` is
>   a `local` module, a summary of what a root retains may say that packages are
>   retained across an unresolved local boundary without saying which `local`
>   module retains them: `retained_origins` and `who` say it.

**S9. §4.8, `who`** (`spec/depmag_spec.md:1447-1464`).

*Current*

> #### `who` under incomplete attribution
>
> When an external subject has any reachable path that is not root-owned, `who`
> states it, and its removal condition is explicitly qualified:
>
> ```text
> Ownership
>   shared by 2 direct roots
>   INCOMPLETE — 1 path to this subject passes through an unresolved
>   local boundary (example.com/foo)
>
> Removal condition
>   Eliminating the listed root paths is necessary but may not be sufficient.
>   Resolve ownership of example.com/foo to determine the full condition.
> ```
>
> Reporting a removal condition as complete when an unresolved path exists would
> be the same class of error as under-reporting surface.

*Proposed*

> #### `who` under incomplete attribution
>
> When an external subject has any reachable path that is not root-owned, `who`
> states it, and its removal condition is explicitly qualified:
>
> ```text
> Ownership
>   shared by 2 direct roots
>   INCOMPLETE — 1 path to this subject passes through an unresolved
>   local boundary (example.com/foo)
>
> Removal condition
>   Eliminating the listed root paths is necessary but may not be sufficient.
>   Resolve ownership of example.com/foo to determine the full condition.
> ```
>
> Where an origin is not a `local` module, `who` names it, within the limit of
> ten above, and says that the paths from it must be eliminated too. Where no
> origin is a `local` module, classifying `local` modules gives the subject no
> further direct root, and `who` does not advise it. Where one is, a
> classification can settle paths from other origins as well, or leave them, and
> no report says which.
>
> Reporting a removal condition as complete when an unowned path exists would
> be the same class of error as under-reporting surface.

**S10. §4.8, rules** (`spec/depmag_spec.md:1480-1482`).

*Current*

> Incomplete attribution is a reportable state, not an error. Refusing to run
> would be worse: the unresolved boundary is exactly what the user needs to be
> told about.

*Proposed*

> Incomplete attribution is a reportable state, not an error. Refusing to run
> would be worse: the origin of the paths no direct root controls is exactly what
> the user needs to be told about.

**S11. §6.2** (`spec/depmag_spec.md:1618-1619`).

*Current*

>           (label valid only while attribution is complete and no root has
>            retained-via-local surface; otherwise the column splits — §4.8)

*Proposed*

>           (label valid only while the reported S_X^local is empty for
>            every root; otherwise the column splits — §4.8)

**S12. §6.3** (`spec/depmag_spec.md:1673-1681`).

*Current*

> The retained figure is always shown as its split (§4.8). When
> `via unresolved local` is zero — the common case — a reporter may collapse the
> two lines into a single `Shared packages` row using the "through other roots"
> wording. It may not do so when the local portion is non-zero.
>
> Under incomplete attribution `impact` runs normally and states the condition,
> because the marginal effect of cutting this root's entry edges is still
> exactly computable; what is not computable is whether the retained surface is
> owned by anything:

*Proposed*

> The retained figure is always shown as its split (§4.8). When this root's
> reported `S_X^local` is empty — the common case — a reporter may collapse the
> two lines into a single `Shared packages` row using the "through other roots"
> wording. It may not do so when that set is not empty. Where the two lines are
> not collapsed, their labels depend on every root: where the reported
> `S_X^local` of every root of the target is empty, the split has the labels of
> the example above. Where some root's is not, the line of the part that another
> direct root owns reads `through another direct root`, whatever the origins,
> and the other line blames a local boundary only where every origin of the
> unowned paths to every root's reported `S_X^local` is a `local` module (§4.8).
>
> Under incomplete attribution `impact` runs normally and states the condition,
> because the marginal effect of cutting this root's entry edges is still
> exactly computable. So is which of the retained packages another direct root
> owns: the split shows it. The rest are retained only along unowned paths, which
> no direct root controls. With a `local` module as the only origin:

**S13. §8, `Attribution`** (`spec/depmag_spec.md:2130-2134`).

*Current*

> type Attribution struct {
>     Complete                  bool         // no reachable external package is ownerless
>     OwnerlessPackages         []PackageID
>     UnresolvedLocalBoundaries []ModuleID   // only boundaries on ownerless paths
> }

*Proposed*

> type Attribution struct {
>     Complete                  bool         // no reachable external package is ownerless
>     OwnerlessPackages         []PackageID
>     UnresolvedLocalBoundaries []ModuleID   // the local_module entries of OwnerlessOrigins
>     OwnerlessOrigins          []Origin     // of the paths to OwnerlessPackages
> }
>
> // Origin is where a path that no direct root controls comes from (§4.8). Path
> // is a module path for local_module, and a package path otherwise.
> type Origin struct {
>     Kind string // "local_module", "matched_package" or "standard_package"
>     Path string
> }

**S14. §8.1** (`spec/depmag_spec.md:2307`).

*Current*

>     RetainedViaLocal  []PackageID   // S_X^local

*Proposed*

>     RetainedViaLocal  []PackageID   // S_X^local: retained through no other direct root
>     RetainedOrigins   []Origin      // of the unowned paths to RetainedViaLocal (§4.8)

**S15. §8.2** (`spec/depmag_spec.md:2349`).

*Current*

>     UnresolvedBoundaries []ModuleID  // local boundaries on unowned paths

*Proposed*

>     UnresolvedBoundaries []ModuleID  // the local_module entries of UnownedPathOrigins
>     UnownedPathOrigins   []Origin    // of the unowned paths to the subject (§4.8)

**S16. §8.4, the envelope** (`spec/depmag_spec.md:2380-2381`).

*Current*

> modules owning a matched package), `modules`, and §4.8's `ownership_complete`,
> `unresolved_local_boundaries` and `ownerless_external_packages`. A module

*Proposed*

> modules owning a matched package), `modules`, and §4.8's `ownership_complete`,
> `unresolved_local_boundaries`, `ownerless_external_packages` and
> `ownerless_origins`. A module

**S17. §8.4, version 1** (`spec/depmag_spec.md:2409-2411`).

*Current*

> Version 1 is the shape this section states. A version-1 document without
> `producer`, or without `target_locations`, has an earlier shape of version 1 and is not
> malformed, and a reader of version 1 requires neither.

*Proposed*

> Version 1 is the shape this section states. A version-1 document without
> `producer`, or without `target_locations`, has an earlier shape of version 1 and is not
> malformed, and a reader of version 1 requires neither. The same holds of one
> without `ownerless_origins`, `retained_origins` or `unowned_path_origins`: it
> leaves the origins (§4.8) unreported. Their absence does not say that there are
> none, or that a `local` module retains anything.

**S18. §8.4, order** (`spec/depmag_spec.md:2436-2438`).

*Current*

> order, `roots` and `owners` by root, module rows by module, edges by tail
> then head, and `shortest_path` and each path in `paths` in path order, from
> the head of an entry edge to the subject. The paths in one `paths` list are

*Proposed*

> order, `roots` and `owners` by root, module rows by module, edges by tail
> then head, origins by `kind` and then `path`, each compared byte by byte, and
> `shortest_path` and each path in `paths` in path order, from
> the head of an entry edge to the subject. The paths in one `paths` list are

**S19. §8.4, the `surface` row** (`spec/depmag_spec.md:2463-2464`).

*Current*

> `retained_via_local`, `shared`, `affected_modules` and
> `fully_removed_modules`, the per-root quantities of §14.4. The `impact`

*Proposed*

> `retained_via_local`, `retained_origins`, `shared`, `affected_modules` and
> `fully_removed_modules`, the per-root quantities of §14.4 and the origins (§4.8)
> of the unowned paths to the row's `retained_via_local`. An origin is
> `{ kind, path }`, and one list holds each once. The lists are per row and per
> target: which package an origin leads to is not in them. The `impact`

**S20. §8.4, projection** (`spec/depmag_spec.md:2472-2473`).

*Current*

> and `ownerless_external_packages`, and `unresolved_local_boundaries` holds
> the boundaries on paths to the projected ownerless packages.

*Proposed*

> and `ownerless_external_packages`. `ownerless_origins` and each row's
> `retained_origins` hold the origins of the unowned paths to the projected
> packages, and `unresolved_local_boundaries` the `local_module` ones of the first.

**S21. §8.4, `who`** (`spec/depmag_spec.md:2525-2529`).

*Current*

>   determines. §8.2's `Complete` and `UnresolvedBoundaries` are emitted as
>   `all_paths_root_owned` and `unowned_path_boundaries`. They are about paths
>   to this subject, while §4.8's `ownership_complete` and
>   `unresolved_local_boundaries`, in the same envelope, are about ownerless
>   packages in the target. A subject with root owners can still be reachable

*Proposed*

>   determines. §8.2's `Complete`, `UnresolvedBoundaries` and
>   `UnownedPathOrigins` are emitted as `all_paths_root_owned`,
>   `unowned_path_boundaries` and `unowned_path_origins`. They are about paths
>   to this subject, while §4.8's `ownership_complete`,
>   `unresolved_local_boundaries` and `ownerless_origins`, in the same envelope,
>   are about ownerless packages in the target. A subject with root owners can
>   still be reachable

**S22. §10.2, `who`** (`spec/depmag_spec.md:2869-2870`).

*Current*

>   (§6.4), the removal condition, and whether that
>   condition is complete, with the boundaries that make it incomplete. It does

*Proposed*

>   (§6.4), the removal condition, and whether that
>   condition is complete, with the origins of the paths that make it
>   incomplete (§4.8). It does

**S23. §14.1** (`spec/depmag_spec.md:3274-3281`).

*Current*

> Retention has two causes, and the statistic must separate them:
>
> ```text
> retained through another root      the phenomenon of interest
> retained via an unresolved local   an artefact of incomplete ownership
> ```
>
> Only the first counts as co-ownership. Targets with

*Proposed*

> Retention has two causes, and the statistic must separate them:
>
> ```text
> retained through another root      the phenomenon of interest
> retained through no other root     only along paths no direct root controls:
>                                    an unresolved local, or another origin (§4.8)
> ```
>
> Only the first counts as co-ownership. Targets with

**S24. §6.4, `--all-paths`** (`spec/depmag_spec.md:1840`).

*Current*

> completeness and its boundaries: each is exactly as without the flag. A

*Proposed*

> completeness, its boundaries and its origins: each is exactly as without the
> flag. A

**S25. §16, principle 13** (`spec/depmag_spec.md:3687-3688`).

*Current*

> 13. Retained surface is only called "shared with other roots" when every
>     surviving path is root-owned.

*Proposed*

> 13. Retained surface is only called "shared with other roots" when another
>     direct root owns it, and so supplies at least one surviving path. A path that
>     no direct root controls can survive as well, and `who` then names its origin.

**S26. §6.3, the example under incomplete attribution** (`spec/depmag_spec.md:1683-1698`).

`impact` prints the attribution block that `surface` prints
(`internal/report/impact.go:94`), then the direct import edges, then the split.
The split's labels are those of `internal/report/impact.go:133-139` where the
reported `S_X^local` of some root of the target is not empty, here with `local`
origins alone. *Measured* on `internal/collect/testdata/impactlocal/app` in its
own workspace, so without `GOWORK=off`, `impact ./cmd/app corp.example/x`: the
same lines in the same layout, with the counts 1 ownerless, and 3, 1, 2, 1 and 1
in the split. The example's title line, and its statement of the condition in one
sentence, are not the build's.

*Current*

> ```text
> google.golang.org/grpc
>
> Ownership attribution
>   INCOMPLETE — 12 retained packages are reachable only through
>   an unresolved local boundary (example.com/foo)
>
>   Reachable packages   111
>   Packages lost         71
>   Retained              40
>     through other roots 28
>     via unresolved local 12
> ```
>
> `LOST` remains valid in this state: it is derived from this root's entry edges
> alone and does not depend on who owns the remainder.

*Proposed*

> ```text
> Ownership attribution
>   INCOMPLETE
>
> Unresolved local boundaries
>   example.com/foo  [go.work]
>
> Ownerless external packages
>   9  (every path to them leaves first-party code your target reaches
>       on its own, through a local module, so no direct root owns them)
>
> Resolve ownership in .depmag.json before relying on root-level rankings.
> ```
>
> This is an excerpt of the screen for `google.golang.org/grpc`: the attribution
> block, which `surface` prints for the same target too (§4.8). Below the direct
> import edges, the same screen has the split:
>
> ```text
> After removing those direct-import edges
>
>   Reachable packages                  111
>   Packages lost                        71
>   Retained                             40
>     through another direct root        28
>     via an unresolved local boundary   12
> ```
>
> Unless its two lines are collapsed, the split has these two labels where the
> reported `S_X^local` of some root of the target is not empty and every origin
> of the unowned paths to every root's reported `S_X^local` is a `local` module.
> Where the reported `S_X^local` of every root is empty, it has the labels of
> the example at the start of §6.3.
>
> The 9 and the 12 are different packages. The 9 have no owner in the target, so
> they are in no root's `R_X` and in no part of this split. The 12 are in this
> root's `R_X`: this root was their only owner before the cut, and they survive
> the cut along unowned paths. Each figure can be zero while the other is not
> (§4.8). The figures are illustrative.
>
> `LOST` remains valid in this state: it is derived from this root's entry edges
> alone and does not depend on who owns the remainder.

### Read and found to hold

| Place | Why it needs no change |
|---|---|
| §1's three questions; §2.6; §3.2 | direct roots, entry edges and target roots are what this record builds on |
| §3.4's disjointness argument | it takes the crossing from `p ∈ L_A`, not from Lemma 3's first claim |
| §4.8's opening example (`:1319-1337`) | it shows a target whose origins are `local` modules, and says "can". Its 80 packages without a root are ownerless. The screen and document examples after it are amended, by S4 |
| §4.8's heading (`:1317`) | it stays true, of `local` boundaries, and the text under it gives the other causes |
| §4.8's completeness rule and guard rule (`:1468-1474`) | they are stated on owner sets and on `S_X^local`, not on a cause |
| §6.3's first example (`:1652-1658`) | the part retained through no other root is zero, and its two labels are the build's where the reported `S_X^local` of every root is empty. The example under incomplete attribution is amended, by S26 |
| §6.4, but for S24's sentence | its forms are chosen by whether every path is root-owned |
| §7.2 (`:1958-1961`) | disjointness of the `S_X^local` sets needs no cause. "Any other root reaches" is `R_Y` there |
| §8.4's join (`:2454`) and `SharedPackages()` (`:2482-2483`) | the field keeps its set |
| §11's rows on retention, completeness, the split, the identity, `who` and configuration (`:2966-2974`) | each describes a graph with a `local` module, and stays true of it. The row on the split (`:2970`) is about a package reachable via one root |
| §16 principle 16 (`:3691-3693`) | it already has `who` qualify the condition "when an unowned path exists", whatever the owners |
| §10.3 (`:2931-2942`) | "path" is a package path there, since it begins with "aggregated by underlying package path". Its last sentence, "A path's owner set is merged the same way (§4.8)", is the rule S6 states |
| §14.4 (`:3466`, `:3472-3473`) | "either resolved by configuration or excluded": both stay possible, whatever the origin (*Compatibility*) |
| §14.6 (`:3595-3596`) | "the aggregate has a root with non-empty `S_X^local`" is the set, whatever its cause |

**§11.** No new row: the owner's answer on point 5, as for ADR-0014's warning
(`docs/decisions/ADR-0014-unapplied-goflags-warning.md:495`). A row needs its tests
registered in the same change (`internal/docs/matrix_test.go`, where the allowed
number of rows without a test is 0), so it could not enter with the specification
text alone. An implementation candidate cannot add one, since `spec` is among the
paths the gate refuses from a candidate (`ai-governance/scripts/accept.sh:41`). The
only alternative is a row that the owner adds directly, after the implementation.

## Amendments to Accepted ADRs

Each is a section appended to its record, so no line of it moves, with the
status mark given where the amendment changes what the record says. None is
applied here.

**A1. ADR-0003.** Line 6 gains "; DATE — what rule 8's "contributes no external
surface" means (ADR-0016)". Appended:

> ## Amended by ADR-0016
>
> Rule 8 says that a no-module package among the matched packages "contributes
> no external surface". It is read of the package itself: it is not third-party
> surface and is no direct root. It is a target root, so an external package
> reached from it is in the target's surface, and is ownerless where no direct
> root owns it. As accepted, the sentence rested on the standard library
> reaching no external package, which an `-overlay` in `GOFLAGS` can make false.
> The rest of rule 8 is unchanged.

**A2. ADR-0004.** The status line becomes "**Status:** Accepted; **Amended:**
DATE by ADR-0016 (the section "Amended by ADR-0016")". Appended:

> ## Amended by ADR-0016
>
> **Lemma 3's first claim is withdrawn.** It said that a path `π` from a target
> root to an external package always has an edge whose tail is in `F0`, because a
> matched package owning no module reaches no external package. A path can start
> at such a package and never enter `F0`. The lemma now has that edge as a
> premise: *let `p` be external and `π` a path from a target root to `p` with at
> least one edge whose tail is in `F0`.* From "Let `(u → v)` be the **last** such
> edge" on, it reads as before.
>
> **Proposition 1.** In place of "Then `p ∈ before`, so some path `π` from a
> target root reaches it, and `π`'s first vertex is a matched package. Apply
> Lemma 3.", read: *Then `p ∈ before`; let `π` be any path from a target root to
> `p`. Since `p ∉ after_A`, `π` uses an edge of `E_A`, or it would survive the
> cut. That edge's tail is in `F0` (§2.6), so Lemma 3 applies to `π`.* The rest
> is unchanged.
>
> **Proposition 2.** `p ∈ L_A` gives the same premise for every path to `p`, so
> its argument stands with Proposition 1's.
>
> **Propositions 3 and 4** do not use the claim. Proposition 4 needs `S_X^local`
> to be all of `S_X \ S_X^root`, and it is.
>
> **A package with an unowned path** (§4.8) is in no `L_X`: such a path has no
> entry edge once its part before the origin is replaced by Lemma 2's, or has
> none to begin with, so it survives every cut.
>
> Where this record, its appendix included, says that `S_X^local` is retained
> only via an unresolved `local` boundary, or that a package survives a root's
> removal through an unresolved `local` module, the cause is one of those §4.8
> names. Where it says that "a package can have a root owner and" still survive that
> root's removal, and is then owned by one, it speaks of a package with a single
> root owner. The sets and the guard are as accepted.
>
> Where this record says that a report would print §4.8's ownerless gloss, "every
> path to them leaves the first-party closure through a local module, so no direct
> root owns them", it quotes §4.8 as it stood before ADR-0016.

**A3. ADR-0005.** Appended, as a note:

> ## Note — ownerless packages and `retained_via_local` since ADR-0016
>
> The sentence of §4.8 quoted above, "every path to it leaves `F0` through an
> unresolved `local` module", is replaced: an ownerless package is an external
> one with an empty owner set, whatever its paths. `retained_via_local` keeps
> its set, so what the checker reads, counts and calls `unscored` is unchanged.
> An empty relation can likewise be the trace of another origin that §4.8 names.
> The checker ignores the three fields ADR-0016 adds. §2.4's sentence on where
> traversal stops, and §4.8's on a `local` module downstream of a root, are quoted
> above as they stood before ADR-0016.

**A4. ADR-0007.** Appended, as an exception:

> ## Exception — origins of paths no direct root controls (ADR-0016)
>
> C6 is excepted for this and nothing else, beside the exceptions above. The
> implementation of ADR-0016 makes the changes. Every document carries
> `ownerless_origins`, and `who`'s `"owners"` answer carries
> `unowned_path_origins`. `surface` rows and the `impact` payload carry
> `retained_origins`. A screen changes only where some origin of the paths §4.8
> calls concerned is not a `local` module, and, whatever the origins, in the row
> of `--packages` named below and in two sentences of `who` about a subject
> without an owner:
>
> - "none: no direct root reaches this subject." reads "none: no direct root owns
>   this subject.";
> - "No direct root's path reaches this subject, so eliminating root paths cannot
>   remove it." reads "No direct root owns this subject, so cutting the
>   direct-root entry edges alone cannot remove it."
>
> A root can reach such a subject by re-entering `F0`, and does not own it. For
> the same reason the row of `--packages`, in the layout above, reads "ownerless:
> no direct root owns it" in place of "ownerless: no direct root reaches it".
>
> Condition D's baseline holds the two sentences in cases 09 and 15: lines 18, 27
> and 28 of `09.text.stdout`, and lines 28, 37 and 38 of `15.text.stdout`. The
> implementation of ADR-0016 edits them, on the owner's decision, and records the
> edit in `cmd/depmag/testdata/whobaseline/README.md`. From then on the statements
> above that the other expected files are as captured do not hold of these two. No
> other line of an expected file is edited for this record: the comparison then
> inserts `ownerless_origins` and `unowned_path_origins`, as it inserts
> `target_locations`.
>
> Step 3 of A3's derivation quotes §4.8's former definition. It now reads: by
> §4.8 every path to an ownerless package is unowned. Its conclusion, and A3,
> are unchanged. The other passages of §4.8, §8.2, §8.4 and §10.2 quoted in this
> record are quoted as they stood before ADR-0016.

**A5. ADR-0008.** The status line gains "; DATE by ADR-0016 (the section
"Amended by ADR-0016")". Appended:

> ## Amended by ADR-0016
>
> **D1.** A route that no direct root controls leaves `F0` through a `local`
> module or through a standard-library package, or starts at a matched package
> outside `F0` and never enters it. `who` names its origin (§4.8). It is still
> listed under no owner.
>
> **S10 and S12**, with their restatements, are excepted for everything that
> ADR-0007's exception for ADR-0016 changes, with `--packages` as without it, and
> no further: the added fields, the screens where some origin is not a `local`
> module, `who`'s two sentences on a subject without an owner, and the row of
> `--packages`. The origins are the same with and without `--all-paths`.
>
> **S3** says that a subject with no owner "keeps its screen". That is said of the
> flag, and holds: the screen is the same with `--all-paths` as without it. The
> screen itself changes as S12's exception says.
>
> The passages of §6.4, §8.2, §8.4 and §10.2 quoted in this record are quoted as
> they stood before ADR-0016.
>
> **AC7** says `TestWhoDefaultOutputMatchesTheBaseline` passes with its expected
> files untouched. Once ADR-0016 is implemented, that does not hold of
> `09.text.stdout`, whose lines 18, 27 and 28 are edited on the owner's decision,
> or of `15.text.stdout`, whose lines 28, 37 and 38 are. So the statement above
> that it holds of the other 33 expected files does not then hold of these two; it
> holds of the other 31.

**A6. ADR-0009.** Appended, as a note:

> ## Note — the recorded documents' comparisons since ADR-0016
>
> Once ADR-0016 is implemented, every document carries `ownerless_origins`, and
> each `surface` row `retained_origins`. The comparisons of the recorded documents
> then insert both, as they insert `target_locations`. No recording of
> `heuristiccues` is edited, and no screen there changes. Of the `who` baseline,
> the implementation of ADR-0016 edits lines of cases 09 and 15, as ADR-0007's
> exception for ADR-0016 says.
>
> The annotation made at ADR-0010's adoption to *Other first-release workstreams*
> says that the `who` baseline's files are kept as captured. Beside those lines and
> the ones the notes above except, the implementation of ADR-0016 corrects the
> "about" text of the baseline's `cases.json`, on the owner's decision, and no other
> member of that file.

**A7. ADR-0010.** Appended, as a note:

> ## Note — inserted fields since ADR-0016
>
> Once ADR-0016 is implemented, the comparisons this record describes insert the
> fields ADR-0016 adds beside `producer`. Nothing about the producer changes.
>
> *The who-baseline captures and their provenance* says the 36 files and
> `cases.json` are not edited or regenerated. On the owner's decision, the
> implementation of ADR-0016 edits lines 18, 27 and 28 of
> `whobaseline/09.text.stdout` and lines 28, 37 and 38 of
> `whobaseline/15.text.stdout`. The baseline's README then records the edit in a
> dated section, which is from then on the provenance of those lines. The notes
> above give the provenance of the lines they name, and the capture remains the
> provenance of every other line. No `heuristiccues` recording is edited for it.
>
> In `cases.json` that implementation corrects one member, also on the owner's
> decision: the "about" text, which says that the output is "as the baseline build
> printed it" and is untrue of the edited lines. Every other member stays as it is,
> and nothing is regenerated. The README's dated section records this edit too.

ADR-0015 needs none: its fixture of case 2's `who` requires the run to have a
result, which it still has.

## Reach

D74's two lists were made at `90556a1`. The specification and the ADRs are the
same files at `0a62086`. *Measured*: 163 of the lists' citations, those whose
quoted words stand directly before them, were matched by script at `0a62086`.
Those in `internal/report/impact.go` are one line later there, since a line was
added above them, and the others are at their lines. Together with S1 to S26, A1
to A7 and *Read and found to hold*, this table disposes of the lists.

| Place | What happens to it |
|---|---|
| `internal/report/surface.go`: `attribution` (`:149-187`), `identityStatement` (`:296`), `table` and its comment (`:392-395`, `:476`, `:494-495`), `emptyTable` (`:564-565`, `:588-589`) | changed as *Reports* says; today's text stays for `local` origins alone |
| `internal/report/impact.go`: the split (`:135`, `:138`), `anyRetainedViaLocal` (`:179`), `retainedModules` (`:292-293`, `:344`), and the attribution block it shares with `surface` (`:94`) | the same |
| `internal/report/who.go`: no owner (`:73-74`), `removalCondition` (`:146-157`), and the `INCOMPLETE` line | the same, but for the sentences at `:73` and `:152-153`, which change whatever the origins are. "has no owner set, which is not the same as having no owner" (`:299`) stays: item 1 makes it the rule |
| `internal/report/document.go` (`:59`, `:203`, `:304`) | the three fields are added beside these |
| `internal/reach/owners.go`: `unresolvedBoundaries`' comment (`:424-462`), `LocalBoundariesReaching` (`:476-478`), `frontierExits` (`:505-507`) | `other` is split by kind; the comments' claims about the standard library go |
| `internal/reach/owners.go:103-104`, `:271-272` | hold: the first is true of its graph, the second builds the set |
| `internal/reach/impact.go:273`, `internal/collect/reported.go:103-104`, `:382-383`, `:421` | messages and comments that name a local boundary as the only cause |
| `internal/reach/impact.go:267-268`, `internal/collect/reported.go:454` | **unchanged**: the guard, on the analysis and on the reported sets |
| `internal/reach/who.go:105`, `:117-121` | the comments, and the origins of the subject's unowned paths |
| `internal/model/model.go` (`internal/model/model.go:124-125`, `:135-137`, `:144-145`, `:230-231`, `:237-238`, `:328-329`, `:584-586`, `:616`, `:726-727`, `:765-767`, `:793-797`) | comments; the three new fields; the assertions below |
| `internal/collect/target.go:981-983` | the comment, as rule 8 is now read |
| `internal/scopecheck/compare.go` (`:38`, `:56-57`, `:130-131`, `:278-280`, `:327`) | code and output unchanged; the comment at `:278-280` corrected |
| `internal/corpusownership/document.go` (`:97`, `:104`, `:134-135`, `:170-171`), `internal/corpusownership/admit.go` (`:68`, `:151-155`), `internal/corpusownership/review.go` (`:20-21`) | code and output unchanged. A target incomplete through another origin is refused with an empty list of boundaries, and its document's `ownerless_origins` says why |
| `internal/corpusreport` (`retention.go`, `evidence.go`, `blocks.go`, `tables.go`, `reconcile.go`, at D74's lines) | code, labels and committed reports unchanged; comments that define the class by its cause corrected |
| `docs/USER-MANUAL.md` (`:337-376`, `:438`, `:481-486`, `:560-573`, `:637`) | rewritten for the origins and the fields. By its own statement the manual does not define; the specification does |

**Outside D74's lists**, found by a search of what it left out:

- §4.8's sentence on when the label "through other roots" is true
  (`spec/depmag_spec.md:1415-1416`) and §16 principle 13 (`:3687-3688`) say that
  every surviving path must be root-owned. S7 and S25 replace them. A search of
  the specification, the ADRs, `docs/`, the code and its comments, with line
  breaks ignored, found no other statement of that rule. The reports and
  `retained_by_root` already follow the one that replaces it;
- `who` says "no direct root reaches this subject" (`internal/report/who.go:73`)
  and "No direct root's path reaches this subject, so eliminating root paths
  cannot remove it." (`:152-153`), and `who --packages` says "ownerless: no direct
  root reaches it" (`internal/report/packages.go:73`; the layout is at
  `docs/decisions/ADR-0007-who-packages.md:774`). *Measured* on F26's and F27's
  graphs, all three are printed of a package that a direct root does reach, by
  re-entering `F0`. All three are corrected, whatever the origins (*Reports*, A4).
  With them go the comment at `internal/report/who.go:143-144`, "no root path
  reaches the subject, so no root path's elimination can remove it", and the
  tests' expected words at `internal/report/who_test.go:31` and
  `internal/report/packages_test.go:150`;
- the comment at `cmd/depmag/whobaseline_test.go:17-19` lists the recorded cases
  that have edited lines: "but for the lines of cases 10, 11 and 14 edited on D71
  and D19". It gains cases 09 and 15, and this record as the ground of their edit;
- `cmd/depmag/testdata/whobaseline/README.md` says that the files its sections do
  not name are as captured, last at
  `cmd/depmag/testdata/whobaseline/README.md:155-158`. The dated section that
  records the edit of cases 09 and 15 says that this no longer holds of these two,
  or of the "about" text of `cases.json`, below;
- `cmd/depmag/testdata/whobaseline/cases.json:2`, the "about" text, says that the
  files hold the output "as the baseline build printed it". That is untrue of the
  edited lines of cases 10, 11 and 14, and will be of those of 09 and 15. The
  implementation corrects this text to except the lines that the README records as
  edited, and changes nothing else in the file. No test reads it
  (`cmd/depmag/whobaseline_test.go:38-65`). The records that keep the file as it
  is were searched for by its name, by the directory's and by "files" with "as
  captured", "edited" or "regenerated", with line breaks ignored, in `spec/`, the
  ADRs, the rest of `docs/`, `ai-governance/`, the code and the READMEs of the
  test data. ADR-0010 names it (A7), ADR-0009 covers it by "the `who` baseline's
  files" (A6), and the baseline's README names it
  (`cmd/depmag/testdata/whobaseline/README.md:81`, `:108`, `:138` and `:158`).
  ADR-0007 and ADR-0008 keep the expected files, and not this one.
  `docs/implementation/FIRST-RELEASE-SCOPE.md:431-432` and `:943-945` keep the
  "historical baseline captures and their provenance", and name the directory.
  They stay: this text is no capture, and the file's other members and the README
  record the provenance. `:1066` stays too: it is a dated observation, that "the
  whobaseline captures keep their bytes";
- comments that say which fields the comparisons insert, at
  `cmd/depmag/whobaseline_test.go:24-29`,
  `cmd/depmag/heuristiccues_test.go:98-103` and `:301-305`, and
  `cmd/depmag/allpaths_test.go:477-482`, gain the fields inserted there. So does
  the reading at `internal/docs/matrix_test.go:201`, which says how a document is
  compared with `whobaseline/12.json.stdout`. Its revision also names ADR-0011's
  `target_locations`, which it omits today;
- the comments that count the removal conditions, "Four shapes" at
  `internal/report/who.go:135` and "The four removal-condition sentences the
  reporter can print" at `internal/report/who_test.go:26`, gain the one that says
  "necessary but not sufficient". So does the list of them at
  `cmd/depmag/main_test.go:766-768`, by which a test checks that a subject that is
  not external gets none;
- comments that say O7 is open, or leave a sentence unpinned for it, at
  `internal/report/who.go:275-277`, `internal/report/who_test.go:162-163` and
  `cmd/depmag/main_test.go:774-777` and `:783-785`, are corrected, since item 1
  answers O7. The sentence that the comments at `who_test.go:162-163` and
  `main_test.go:783-785` leave unpinned is the one at
  `internal/report/who.go:298-299`. It stays, and two recorded outputs hold it,
  `whobaseline/16.text.stdout` and `heuristiccues/B4.stdout`;
- the comment at `internal/report/surface.go:205-206` cites §6.3's example, which
  "names the module", as "(example.com/foo)". Under S26 the example names it in
  the attribution block, for the ownerless packages, and the comment is corrected.
  A test's comment (`internal/report/attribution_test.go:145`) and a reading in
  the table of §11's tests (`internal/docs/matrix_test.go:146`) quote the sentence
  S12 rewords, and follow it;
- comments and test messages that quote or paraphrase the display rules S8 amends,
  or §6.3's rule that S12 rewords, are checked against the new words and follow
  them where they differ: `internal/report/surface.go:29` and `:390-391`,
  `internal/report/impact.go:121-129`, `:179-180` and `:196-199`,
  `internal/report/render_test.go:818-820`, `:842-846` and `:863-865`,
  `internal/report/attribution_test.go:68-72` and `:210-214`,
  `internal/reach/impact.go:194-196`, and `internal/reach/impact_test.go:444-446`.
  Records quote or paraphrase them too, and stay, listed here or not: among them
  `docs/implementation/MILESTONE-0007.md:82-83`,
  `docs/implementation/MILESTONE-0009.md:324-333`,
  `docs/implementation/MATRIX-READINGS.md:364-369`, and
  `docs/implementation/DEFECTS.md:1375-1380`, `:2782-2783` and `:2788-2789`. A
  comment that the searches missed may remain;
- the comment at `internal/collect/ownersets_test.go:402-404` quotes the count
  sentence of §4.8's screen example in the words S4 replaces, and follows S4;
- the comment at `internal/model/model.go:203-207` gives the field names of §4.8's
  document example, and says that no command writes them yet. S4 adds
  `ownerless_origins` to that example, and the comment is corrected;
- three records under `docs/implementation/` quote lines or figures of the two
  examples that S4 and S26 replace: `docs/implementation/DEFECTS.md:2773-2776` and
  `:2787-2790` (D74's lists), `docs/implementation/MILESTONE-0009.md:583-584`,
  "(example.com/foo)", and `docs/implementation/MATRIX-READINGS.md:369-370`, "via
  unresolved local 12". They stay, as records of what the examples said. The
  reading in the last one holds: S12 still requires the split there, and S26 shows
  it. The specification, the ADRs, `docs/` and the code's comments were searched,
  with line breaks ignored, for the lines and the figures of the two examples that
  S4 and S26 replace, and hold no other quotation of those but ADR-0004's (A2) and
  the comments named above;
- `docs/ARCHITECTURE.md:220` lists the envelope's fields and gains one;
- the root `README.md:361`, "Retention through an unresolved `local` boundary
  would not count.", stays true. Its `who` example has a `local` origin;
- comments in `internal/reach/owners_test.go:686-688`, and others in tests, state
  that the standard library reaches no external package. The tests that build a
  matched package outside `F0` by hand can now say that `Collect` reaches it;
- tests that pin a sentence or a document's exact keys, in `internal/report`,
  `internal/collect`, `internal/reach` and `cmd/depmag`, gain cases or an
  insertion, or have the expected words named above replaced. None loses an
  assertion;
- records under `docs/implementation/`, `DEFECTS.md` D9 among them, describe what
  was so when they were written. They stay. The accepting change closes O7. D74
  is closed by the implementation, and its case 3 with it;
- a fixture directory added under `internal/collect/testdata` must be registered
  where `TestEveryFixtureRootIsCoveredOrExcluded`
  (`internal/collect/impact_test.go:479`) and
  `TestPrintedCommandsCoverEveryFixture` (`cmd/depmag/printed_test.go:525`) look.

**Not searchable.** Programs outside this repository that read
`retained_via_local`, `unresolved_local_boundaries` or
`unowned_path_boundaries`, and a place here that relies on either assumption in
words no search used.

**Citations.** S1 to S26 lengthen the specification by 132 lines, so line
citations of it move. *Measured*: with them applied in a scratch clone, the
citation check is the only test of `internal/docs` that fails. The accepting
change updates the citations it reports.

## Required fixtures

The fixtures are designed here and written by the implementation candidate. Each
states sets before counts. An expected value was *measured* where today's build
can give it; the origins come from the separate script named above, and the
wording from *Reports*.

**Layouts.** *testmodes* is a temporary copy, made by the test, of the existing
fixture, with one package added there: `lone`, which has no import outside its
test file, and whose test imports only `testing`. The committed fixture is not
changed, since recorded documents of `testmodes ./...` list every matched
package. *mixed* is new and is not a workspace:

```text
module example.com/mx; `tools` is a module of its own, by `replace => ./tools`
tools     -> e
mixed     -> tools, testing          no direct root
both      -> tools, testing, e
twopk     -> tools, testing, e, e/sub
tworoots  -> tools, testing, e, g
direct    -> testing, e
stdlocal  -> testing
viaslog   -> testing/slogtest        which imports testing
fpdown    -> e/sub
shared    -> testing, g, h           h imports g
single    -> testing, g
twice     -> tools, k                k imports tools
behind    -> k
inner     -> testing
reenter   -> m, inner                m imports inner
outer     -> m
innerl    -> tools
reloc     -> n, innerl               n imports innerl
outerl    -> n
projret   -> tools, e; its test -> testing, e/sub
projmir   -> testing, e/sub; its test -> testing, tools, e
projown   -> tools; its test -> testing
projrev   -> testing; its test -> testing, tools
noext     imports nothing
corp.example/e: packages e and e/sub, neither importing the other
corp.example/g: package g
corp.example/h: package h, importing g
corp.example/k: package k, importing tools
corp.example/m: package m, importing example.com/mx/inner
corp.example/n: package n, importing example.com/mx/innerl
```

`tools` and the six `corp.example` modules are vendored, those six required at a
version. By a directory `replace` they would be `local`, and nothing would be
external.

An overlay adds one file to `testing` in a temporary directory, as
`testingImportsAaa` does (`cmd/depmag/unwritten_test.go:158`), and *testing → X*
below names what it imports. The runs need `GOWORK=off`. `std:X` stands for the
`standard_package` origin X, `matched:X` for the `matched_package` one, and
`tools` for the `local_module` one. "No advice" means that no sentence that begins
"Resolve ownership" is printed. The list of unclassified `local` modules, with its
own "Classify these in .depmag.json to include or exclude them.", is about the
counts, and stays wherever such a module is reached.

| # | Run | Expected | A wrong implementation it catches | Nearest counterexample |
|---|---|---|---|---|
| F1 | case 1: `testing → aaa`, `surface --tests=include ./lone` | ownerless `{aaa}`; boundaries `[]`; `ownerless_origins` `[std:testing]`; no root; the block names `testing`; no advice; exit 0. `who --tests=include --module ./lone corp.example/aaa`: no owner, `[std:testing]`. The words are under the table | one that keeps the fixed sentence, on `surface` or on `who` without an owner | without the overlay: no external package, complete |
| F2 | case 2: `testing → aaa`, `impact` and `surface --tests=include ./app`, root `aaa` | `R = {aaa}`, `L = ∅`, `S^root = ∅`, `S^local = {aaa}`; `retained_origins` `[std:testing]`; complete; `ownerless_origins` `[]`; exit 0. The words are under the table | a guard that tests completeness alone (F9); a cause read from the field's name; the fields added and the screens left | without the overlay: `L = {aaa}`, origins `[]`, the one column `SHARED` |
| F3 | F2's graph, `who --tests=include --module ./app corp.example/aaa` | owner `aaa`; `all_paths_root_owned` false; `unowned_path_boundaries` `[]`; `unowned_path_origins` `[std:testing]`; *Ownership* names `testing`, and *Removal condition* says that every path through the origins above must be eliminated as well; no "through an unresolved"; no advice | origins reported only for ownerless subjects | `corp.example/tdep` in the same mode: root-owned, `[]` |
| F4 | case 3: `testing → aaa`, `surface testing ./lone`, `who --module` on `aaa` | ownerless `{aaa}`; `[matched:testing]` in both; no direct root; `testing` in no external count; `who` exits 0 with no owner. The words are under the table | seeding only from `F0`; skipping matched packages without a module | without the overlay: nothing external, and `who` exits 2 |
| F5 | case 3: `testing → aaa`, `surface testing ./app`, `impact` on `aaa` | `L = ∅`, `S^local = {aaa}`; `[matched:testing]`; complete; `aaa` still reachable, by no root. The words are under the table | cutting the import and calling `aaa` lost; new words for one kind of origin only | without the overlay: `L = {aaa}` |
| F6 | F4's `surface` with `--tests=include` | `[matched:testing, matched:testing_test, std:testing]`, in that order; F4's words, with the three named; no advice | one entry per path for two kinds; a kind decided by the `standard` flag, which `testing_test` lacks; order by path; advice given for want of an owner alone | F4 |
| F7 | `testing → e/sub`, `surface ./mixed`, and `who` as given | ownerless `{e, e/sub}`; boundaries `[tools]`; origins `[tools, std:testing]`; `who --package` on `e` gives `[tools]`, on `e/sub` `[std:testing]`; `who --module` on `corp.example/e` gives both, and with `--all-paths` the same screen and the same origins. The words are under the table | "some `local` module exists" used as the cause of all; today's block with a sentence added; origins dropped or changed under `--all-paths`, or a path listed for an owner that does not exist | with `tools` first-party: `e` owned, `{e/sub}` ownerless, `[std:testing]`, no advice |
| F8 | `testing → e`, `./both`, `surface`, `impact`, and `who --package` on `e` | `S^local = {e}`; `retained_origins` and `who`'s origins `[tools, std:testing]`; boundaries of `who` `[tools]` | stopping at the first origin found | with `tools` first-party: `[std:testing]`, `S^local` still `{e}` |
| F9 | F2, with the guard's second clause removed: once in `internal/reach/impact.go`, once in `internal/collect/reported.go` | each mutant exits 2 on the identity; the unchanged build exits 0 | the guard on one set only | `localboundary`, where the same mutants fail through a `local` module |
| F10 | `testing → e/sub`, `surface ./twopk`, `impact` on `e`, and `who` as given | row `e`: `S^local = {e, e/sub}`, `[tools, std:testing]`; `who --package` on `e/sub` gives `[std:testing]` | origins by module where `who` asks by package | without the overlay: `L = {e/sub}`, `S^local = {e}`, `[tools]` |
| F11 | `testing → tools`, `surface ./stdlocal` | ownerless `{e}`; boundaries `[]`; `[std:testing]`; neither "Unresolved local boundaries" nor "through a local module"; no advice, though `tools` is `local` | naming a `local` module anywhere on the path | with `tools` first-party: the same result. `./mixed` without an overlay: `[tools]` |
| F12 | `testing → fpdown`, `surface testing ./fpdown`, and `who --package` on `e/sub` | complete; `L = {e/sub}`; `who`: owner `e`, `all_paths_root_owned` true, `unowned_path_origins` `[]` | a walk that does not stop at `F0`, so that `testing` is an origin; only `who` shows it | `testing ./noext`: `fpdown` is not in `F0`, `{e/sub}` is ownerless, `[matched:testing]`, and `who` has no owner and F4's words |
| F13 | `testing → e/sub`, `surface` and `impact ./direct`, root `e` | row `e`: `R = L = {e}`, `retained_origins` `[]`; `e/sub` ownerless, `[std:testing]`; the module is still reachable after the cut, by no root. `impact`'s attribution block is `surface`'s: it names `testing`, blames no `local` module and gives no advice. The table has the one column `SHARED`, and `impact` "through other roots" with 0, though attribution is incomplete | taking the row's origins from the module; choosing `impact`'s attribution words by the rows; splitting the column because attribution is incomplete | `testing → e`: `S^local = {e}`, and no such block. `testing → e/sub`, `./shared`: incomplete too, one column, and `SHARED` 1 in both rows |
| F14 | F4's `surface` with `--tests=only` | projected ownerless `0`; `ownerless_origins` `[]`; `ownership_complete` false; the block says that there is nothing on the test-only surface, and names no origin; "The origins and the count below are for the test-only surface.", and no "The boundaries and the count below"; the empty ranking says "This target reaches no test-only external package", as today; neither "Unresolved local boundaries" nor "through a local module"; no advice. `who --tests=only --module testing ./lone corp.example/aaa`: 0 packages on the test-only surface, no owner, `unowned_path_origins` `[matched:testing, matched:testing_test, std:testing]`, and no "through a local module"; its words are under the table | the unprojected origins listed beside a count of 0; words chosen by the projected list; `who`'s origins projected; advice given whenever attribution is incomplete | `ownerless`, `./cmd/app`, in the same mode: `surface` has projected ownerless `0` and boundaries `[]` too, and prints today's screen, its advice included. It catches advice judged on the projected origins. `who --tests=only --module ./cmd/app corp.example/e` gives 0 packages on the test-only surface too, no owner, and `unowned_path_origins` `[example.com/ol/tools]`. Its screen is today's but for F27's two sentences, and its advice on `example.com/ol/tools` stays |
| F15 | F2's `surface` document as §14.6's aggregate, against itself as the target | `unscored`, exit 3, with the new fields and with them removed; `corpusownership` and `corpusreport` read both the same | a reader that takes the new list's kinds for a reason to score | the same pair with the aggregate's `retained_via_local` emptied: `unchanged`, exit 0 |
| F16 | the controls under the table, without an overlay | every screen byte for byte as at the base, but for `who`'s two sentences on a subject without an owner and the ownerless row of `who --packages`, which read as *Reports* says; every origin `local_module`; the values under the table | any other new words, where the old ones are true; today's two sentences or row kept; the row reworded only where the whole subject has no owner | F7, F8 |
| F17 | a unit test of the renderer, once each for the attribution block, a root's origins after `surface`'s table and below `impact`'s split, and `who`, given 13 origins in shuffled order: 2 `local`, 6 `matched_package` and 5 `standard_package`. The last standard one by bytes is not the last given of the 11 that are not `local`. One matched path sorts after every standard one. One standard path has an upper-case letter that puts it first by bytes and last when case is ignored | exactly this sequence: both `local` modules; the 6 matched packages; the first 4 of the 5 standard ones, each kind by path byte by byte; then "... and 1 more". The one omitted is the last standard one by bytes. The document lists 13, in S18's order. The attribution block closes with F7's two sentences, which name no module. `who` closes with "Resolve ownership of A, B first; paths from the other origins may remain.", A and B being the two `local` modules in that order; it names no other origin there | a silent cut; the first ten as given, sorted afterwards or not; ten chosen by path alone, or with case ignored; `local` origins counted toward the ten, or cut at ten themselves; the limit on one screen only; one limit shared by all the lists of a screen | without the fifth standard one: all 12, and no such line. 11 `local` and one other: all 12, and no such line. `surface` with two roots of six origins each that are not `local`: all twelve, since each root has its own list |
| F18 | `testing → e/sub`, `surface ./viaslog` | ownerless `{e/sub}`; `[std:testing/slogtest]`, and `testing` nowhere in it | naming the standard-library package next to the external code, or every one on the path | `./stdlocal`: `[std:testing]` |
| F19 | `testing → e/sub`, `surface --tests=only ./projret` | row `e`: `S^local = {e/sub}`, `retained_origins` `[std:testing]` | origins of the unprojected row | `--tests=include`: `S^local = {e, e/sub}`, `[tools, std:testing]`. And `./projmir` under `only`: `S^local = {e}`, `[tools]`, so the table keeps today's words; it catches words chosen by the unprojected rows |
| F20 | `testing → e/sub`, `surface ./mixed ./fpdown` | `ownerless_origins` `[tools]`; row `e`: `S^local = {e/sub}`, `[std:testing]`. The attribution block has today's words, and the table the new ones | one choice of words for the whole screen | `./mixed` alone (F7). And the reverse, `surface ./both`: `ownerless_origins` `[std:testing]`; row `e`: `S^local = {e}`, `[tools]`. The attribution block has the new words, no "Unresolved local boundaries" and no advice, and the table keeps `VIA-LOCAL` |
| F21 | `testing → g`, `surface ./tworoots`, and `impact` on each root | row `e`: `S^local = {e}`, `[tools]`; row `g`: `S^local = {g}`, `[std:testing]`. `surface` lists `tools` alone under `e` and `testing` alone under `g`. `impact` on `e` has the new words and names `tools`, not `testing`, below the split; on `g` it names `testing` there, not `tools` | one list of origins for all rows, in the document or on a screen; `impact` naming the whole target's | without the overlay: row `g`: `L = {g}`, `[]` |
| F22 | F2's graph, `impact` on `corp.example/both` | its own part outside the roots is 0; the split reads "through no direct root" with 0, as `aaa`'s reads with 1, and no origin is named | words chosen by the one row; an origin named beside 0 | without the overlay: "via unresolved local 0" |
| F23 | `testing → tools`, `surface ./mixed`, and `who --package` on `e` | ownerless `{e}`; boundaries `[tools]`; origins `[tools, std:testing]`, in `who` too, which has no owner; no sentence says that classification settles only some paths. The words are under the table | a stated limit on what classification settles | with `tools` first-party: complete, and `who` on `e` root-owned, `[]`. In F7 the same step leaves `e/sub` |
| F24 | `testing → g`, `./shared`, `surface`, `impact` on `g`, and `who --package` on `g` | rows `g`: `R = {g}`, `L = ∅`, and `h`: `R = {g, h}`, `L = {h}`; in both `S^root = {g}`, `S^local = ∅`, `retained_origins` `[]`. `surface` has the one column `SHARED`, `impact` "through other roots" with 1, and neither names an origin. `who`: owners `g` and `h`, `all_paths_root_owned` false, `[std:testing]`; it names `testing`, its condition is "necessary but not sufficient", with no advice and no "through an unresolved"; with `--all-paths` the same origins and the same condition | moving `g` to `S^local`, or refusing the label, because an unowned path survives too; an origin in a row that `who` alone should show; `who` complete because there are two owners; the origins or the qualified condition lost under `--all-paths` | `./single`, without `h`'s route: `g` still survives; row `g`: `S^root = ∅`, `S^local = {g}`, `[std:testing]`, with the new words. `who`: owner `g`, and `[std:testing]` still. Without the overlay: `./single` has `L = {g}`, and in `./shared` `who` is root-owned, `[]`. Owner sets and plain reachability agree here; `mixedreading`, in F16's controls, tells them apart |
| F25 | no overlay: `surface ./twice`, and `who --package` on `e` | row `k`: `R = {e, k}`, `L = {k}`, `S^root = ∅`, `S^local = {e}`, `retained_origins` `[tools]`; complete. `who`: owner `k`, `all_paths_root_owned` false, `[tools]`. `tools` is the origin of one path and downstream of the root `k` on another. Today's words | dropping from the origins a module that a direct root also reaches | `./behind`, without the import of `tools`: `L = {e, k}`, `[]`, and `who` root-owned, `[]` |
| F26 | `testing → g`, `surface ./reenter`, and `who --packages --package` on `g` | row `m`: `R = L = {m}`; `g` ownerless, though `m` reaches it through `inner`, which is in `F0`; `[std:testing]`; incomplete. `who`: no owner, `[std:testing]`, with F1's words, and the row "ownerless: no direct root owns it" | an owner set by plain reachability, which calls `m` the owner and attribution complete; a screen that says no root reaches `g` | `./outer`, without the import of `inner`: `inner` is not in `F0`, `m` owns `g`, `L = {g, m}`; complete, and `who` root-owned, `[]` |
| F27 | no overlay: `surface ./reloc`, and `who --packages --package` on `e` | row `n`: `R = L = {n}`; `e` ownerless, though `n` reaches it through `innerl`, which is in `F0`; `[tools]`; incomplete. `who`: no owner, `[tools]`; the words are under the table | today's sentences kept where every origin is a `local` module; a condition that says "eliminating root paths"; the advice on `tools` lost with them; an owner set by plain reachability, as in F26 | `./outerl`, without the import of `innerl`: `n` owns `e`, `L = {e, n}`; complete, and `who` root-owned, `[]` |
| F28 | `testing → e/sub`, `surface --tests=only ./projown` | projected ownerless `1`, `{e/sub}`; boundaries `[]`; `ownerless_origins` `[std:testing]`; `ownership_complete` false. Both kinds are concerned, so both headings are printed: "none on the test-only surface" under "Unresolved local boundaries", and `testing` under the other. "The origins and the count below are for the test-only surface.", and both of F7's closing sentences. The count and the empty ranking, "Test-only external surface is reachable", have F1's words, "no direct root controls any path to", and neither has "through a local module" | "Unresolved local boundaries", or the advice, dropped because no boundary is on the test-only surface; that heading printed with nothing under it; today's words kept in the count or the empty ranking under `only` | `--tests=include`: ownerless `{e, e/sub}`, `[tools, std:testing]`, each under its heading, and no "none on the test-only surface". And `./mixed` under `only`: projected ownerless `0`, both lists `[]`, "none on the test-only surface" under each heading, both closing sentences, and "This target reaches no test-only external package" as today, as in F14. And the mirror, `./projrev` under `only`: projected ownerless `1`, `{e}`; boundaries and `ownerless_origins` `[tools]`; `tools` under the first heading, "none on the test-only surface" under the second, both closing sentences, and the count and the empty ranking in the words of the run, though every origin on the test-only surface is a `local` module. It catches that line printed only where `ownerless_origins` is empty, and words chosen by the projected origins |

**F2's words.** `surface` prints the column `NO-ROOT`; "these roots have surface
that survives only on paths no direct root controls:" with `corp.example/aaa`;
and, after the table, `corp.example/aaa` with `standard-library package testing`.
`impact` prints "through another direct root" with 0 and "through no direct root"
with 1, names `testing` below the split, and says "also reachable on a path no
direct root controls". Neither prints `VIA-LOCAL`, "unresolved local" or "local
boundary". F8's and F10's screens have the same words, F10's with 2 in place of 1,
and name `tools` as well, under the root after the table and below the split. A
test looks for each phrase in its block: "Still reachable through" and "no direct
root" already stand on two lines of today's `impact`.

**The heading.** Where an origin that is not a `local` module is concerned, the
attribution block prints "Non-local origins of paths no direct root controls"
above those origins. Where a `local` module is concerned as well, it is the second
heading under `INCOMPLETE`, after "Unresolved local boundaries": so in the runs of
F7, F17, F23 and F28, in F28's counterexamples and in F17's first two. Where none
is, it is the first, and no heading or list of `local` boundaries stands before
it: so in the runs of F1, F4, F6, F11, F13, F14, F18 and F26, and in these
counterexamples: F7's and F11's with `tools` first-party, F12's `testing ./noext`,
F13's `./shared`, F18's `./stdlocal` and F20's `./both`. In F14 "none on the
test-only surface" stands under it. Where every origin is a `local` module, as in
F16's controls, F20's first run, F27 and F11's `./mixed` without an overlay, it is
not printed. No screen prints "Other origins".

**The other words.** On the screens listed below, "through a local module" and
"through an unresolved" are not printed. This does not hold of the screens whose
origins are all `local` modules: F7's `who --package` on `e`, F27's `who`, and
`whobaseline` cases 09 and 15, which print both.

- *F1 and F4, `surface`:* no "Unresolved local boundaries", no "Resolve
  ownership". The attribution block and the empty ranking print "no direct root
  controls any path to". F1 names `standard-library package testing`, and F4
  `matched package testing, which belongs to no module`.
- *F1 and F4, `who`:* "none: no direct root owns this subject." and "No direct
  root owns this subject, so cutting the direct-root entry edges alone cannot
  remove it.", and nowhere that no root "reaches" it; "through standard-library
  package testing" in F1, and "from matched package testing, which belongs to no
  module" in F4; a condition that every path through those origins must be
  eliminated; no "Resolve ownership".
- *F5:* as F2's, with `matched package testing, which belongs to no module`.
- *F7, `surface`:* both headings, the first with `tools` alone and the second with
  `testing`; the count 2 with "no direct root controls any path to them";
  "Resolve ownership in .depmag.json before relying on root-level rankings." and
  "Paths from the other origins may still have no direct root." close it.
- *F23, `surface`:* as F7's, both headings and both closing sentences, with the
  count 1.
- *F7, `who --module`, and F23, `who`:* the screen under *Reports* for a subject
  without an owner whose origins are a `local` module and one of another kind:
  "none: no direct root owns this subject." and nothing after it; both origins
  under *Ownership*; "No direct root owns this subject, so cutting the direct-root
  entry edges alone cannot remove it. Every path through the origins above must be
  eliminated."; and, closing it, "Resolve ownership of example.com/mx/tools first;
  paths from the other origins may remain."
- *F7, `who --package`:* `--package` on `e/sub` names `testing` under *Ownership*,
  has F1's words, names `tools` in neither *Ownership* nor *Removal condition*,
  and advises nothing. `--package` on `e` has only a `local` origin, so its screen
  is today's but for F27's words, and its advice is F27's.
- *F14, `who`:* F4's words, with its three origins: `from matched package testing`
  and `from matched package testing_test`, "which belongs to no module" after each,
  and `through standard-library package testing`; no "Resolve ownership".
- *F27, `who`, and the edited lines of `whobaseline` cases 09 and 15:* the first
  screen under *Reports* for a subject without an owner, the one whose origins are
  all `local` modules, with the fixture's own module in the last sentence, and in
  F27 the row as in F26. Every other line is today's.
- *F8, `who`:* both origins, "necessary but not sufficient", and "Resolve
  ownership of example.com/mx/tools first; paths from the other origins may
  remain."

**F16's controls**, with the origins that are not empty:

| Target | Mode | Origins |
|---|---|---|
| `ownerless`, `./cmd/app` | exclude, only | `ownerless_origins` `[example.com/ol/tools]`; under `only`, `[]` |
| `localboundary`, `./cmd/app` | exclude | row `corp.example/e`: `[example.com/lb/tools]`, which tells this document from F2's |
| `mixedreading`, `./cmd/app` | exclude | row `corp.example/a`: `[example.com/mr/tools]`. Plain reachability from the other root would put `corp.example/p` in `S^root` |
| `localvariant`, `./...` | exclude | row `corp.example/x`: `[example.com/lv/l]`; under `include`, `[]` |
| `whoincomplete`, `./cmd/app`, `who --module corp.example/y` | exclude | `unowned_path_origins` `[example.com/wi/tools]`. In `surface` the rows `corp.example/a` and `corp.example/b` keep `corp.example/y/p1` in `retained_by_root`, with `[]`: F24's case through a `local` module |
| `impactlocal`, `./cmd/app`, `surface` and `impact` on `corp.example/x` | exclude | ownerless `{corp.example/o}`; row `corp.example/x`: `L = {x/xa}`, `S^root = {x/xc}`, `S^local = {x/xb}`; `ownerless_origins` and the row's `[example.com/il/tools]`. These are the two kinds of package that S26 tells apart; their counts agree here, and F13 has the one without the other |
| `localdownstream`, `./cmd/app` | exclude | none: the `local` module is downstream of a root |
| `onlyownerless`, `./...` and `./lib2` | only | `ownerless_origins` `[example.com/oo/tt]`, and `[]` |

`surface` runs on every control, and `impact` and `who` where the table names
them. `who --packages` also runs on the subjects of the next table, from the
fixture's `app`. Every origin is a `local` module, and only the words for want of
an owner change:

| Target | Mode | Subject | What changes | `unowned_path_origins` |
|---|---|---|---|---|
| `ownerless`, `./cmd/app` | exclude | `--module corp.example/e`; `--package corp.example/e/sub` | both sentences and every row | `[example.com/ol/tools]` |
| the same | only | the same | both sentences; no row is printed | `[example.com/ol/tools]` |
| `impactlocal`, `./cmd/app` | exclude | `--module corp.example/o` | both sentences and the row | `[example.com/il/tools]` |
| `onlyownerless`, `./...` | only | `--module corp.example/t` | both sentences and the row | `[example.com/oo/tt]` |
| `onlyownerless`, `./...` | include | `--module corp.example/e` | the row of the package `corp.example/e` alone: the module's sole owner is `corp.example/e`, through its package `corp.example/e/et` | `[example.com/oo/tools]` |

`ownerless_origins` of `onlyownerless`, `./...`, under include is
`[example.com/oo/tools, example.com/oo/tt]`. Today's build prints today's
two sentences and today's row where the fourth column says that they change, and
nowhere else on these screens (*measured*).

F2 also compares its counts with the build at the base: nothing but the added
fields and the words changes in cases 1 to 3.

**Protected outputs.** Two expected files are edited, on the owner's answer of
2026-12-25, and in these lines alone: `whobaseline/09.text.stdout`, lines 18, 27
and 28, and `whobaseline/15.text.stdout`, lines 28, 37 and 38. In both they read:

```text
  none: no direct root owns this subject. Every path to it leaves
  No direct root owns this subject, so cutting the direct-root entry edges alone
  cannot remove it.
```

No other recorded output holds either sentence as it is today, and none holds the
row of `who --packages` (*measured*). The baseline's README records the edit in a
dated section, as it does those of cases 10, 11 and 14, and that section says
which of the README's earlier statements no longer hold (*Reach*). In `cases.json`
the "about" text alone is corrected (A6, A7). The comparisons of the `who` baseline
and of `heuristiccues`, and ADR-0008's AC3, insert the fields into each expected
document, as `insertTargetLocations` does, with these values, *measured* from the
recorded documents' existing lists:

- `ownerless_origins`: `local_module` `example.com/or/tools` in cases 02, 03 and
  04, `example.com/ol/tools` in 09 and `example.com/oo/tt` in 15; `[]` elsewhere;
- `unowned_path_origins`, in `"owners"` answers only: `example.com/or/tools` in 02
  and 03, `example.com/wi/tools` in 05, `example.com/ol/tools` in 09,
  `example.com/lv/l` in 13 and `example.com/oo/tt` in 15; `[]` elsewhere;
- `heuristiccues`: `[]` throughout, `retained_origins` in A2 and B2's rows
  included.

The expected values are written in the tests, not computed from the document
under test. Each baseline's README records the insertion.

## Implementation notes

Non-binding, except the acceptance criteria.

- `frontierExits` already finds these packages. Its `other` holds the
  standard-library packages `F0` imports and the matched packages outside `F0`
  (`internal/reach/owners.go:530-542`). It needs to keep the two apart, since one
  package can be both.
- One backward walk from the packages concerned, not entering `F0`, finds every
  origin in one pass. A forward walk for each standard-library package `F0`
  imports would repeat much of the graph, for each row.
- `who`'s origins are computed in the test-aware graph and are not projected, as
  its boundaries are.
- The choice between today's words and the new ones is one rule, applied to
  each block with the paths *Reports* calls concerned for it, for `surface` and
  `impact` alike. It does not choose `who`'s two sentences on a subject without an
  owner, or the ownerless row of `who --packages`: these change whatever the
  origins are.
- The lines of the screens under *Reports* are printed as they stand there. Some
  are wider than the 78 columns at which `para` (`internal/report/scope.go:154`)
  wraps, up to the 81 of `who`'s `INCOMPLETE` line. Where a module's path, or the
  number of modules, makes the closing advice longer, a test compares its words
  and not where its lines break.

**Acceptance criteria for the implementation candidate.**

1. F1 to F28 pass, each with its nearest counterexample; F9's mutants are shown to
   fail and are not committed.
2. On every target tested today without an overlay, every screen is byte-identical
   to the base's, but for `who`'s two sentences on a subject without an owner and
   the ownerless row of `who --packages`, which read as *Reports* says, and every
   document differs by the three fields alone. The candidate compares the two
   builds once and reports it. The producer line and the document's `producer`,
   which name the build, are left out of both comparisons. Committed expected
   screens keep the check after that, captured from the base: `surface` on
   `ownerless` and on `localboundary`, `impact` on `localboundary`, and `impact
   --tests=include ./lib2 corp.example/e` on `onlyownerless`, which prints the
   attribution block. (`ownerless` has no direct root to ask `impact` about.) They
   pin `--goos`, `--goarch` and `--cgo`, substitute the Go version and the
   producer as the two existing baselines do, and leave out the count of
   standard-library packages, which follows the platform and the toolchain.
3. The run asserts, and stops with an internal error otherwise: the
   `local_module` entries of `ownerless_origins` and of `unowned_path_origins`
   equal `unresolved_local_boundaries` and `unowned_path_boundaries`;
   `retained_origins` is empty exactly where `retained_via_local` is;
   `ownerless_origins` exactly where `ownerless_external_packages` is 0;
   `unowned_path_origins` exactly where `all_paths_root_owned` is true; and every
   origin is of a known kind. The last is asserted after `OwnerSets`, which
   `TestOwnerSetsUnclassifiedModuleIsNeverExternalSurface`
   (`internal/reach/owners_test.go:794`) gives such an origin and expects a result
   from; a unit test shows that the assertion fails on one. The kind is decided
   by whether a package owns a module, not by its `standard` flag. The assertions
   run after §3.4's identity check, so that
   `TestImpactIdentityAssertionFiresUnderTheMixedReading`, which empties
   `RetainedViaLocal` and expects the identity's error, still gets it.
4. The guard's two expressions are unchanged, and case 2 exits 0 with the
   cross-check reported as not run.
5. The three readers' code is unchanged and F15 holds.
6. The analysis writes nothing in the target and uses no network, and the refusals
   of overlays are unchanged.
7. The manual, `docs/ARCHITECTURE.md`, the README of each baseline, the "about"
   text of `cases.json`, and the comments, the readings and the expected words in
   *Reach* are updated in the same candidate, and `make check` passes on its tip.

## The owner's answers

Given on 2026-12-24, on the eight points the directions of that day had left open,
corrected on 2026-12-25, and added to by later answers and directions of that day.
They direct the revision of the Proposed text and do not accept it.

1. **Accepted:** the names `ownerless_origins`, `retained_origins`,
   `unowned_path_origins` and the three kinds.
2. **Accepted:** an origin is where the path leaves the project's own code, and
   not the standard-library package next to the external code.
3. **Accepted:** `local` origins are repeated in the new lists beside the existing
   ones.
4. **Accepted, with the number stated in the specification:** the wording of the
   screens as it stood on 2026-12-24 (*Reports* says what was decided later), the
   column `NO-ROOT`, and at most ten origins that are not `local` modules in one
   screen list, with the count of those omitted and the complete list in the
   document (S8, S9). The list shows every `local` origin and the first ten of the
   others, in S18's order (F17).
5. **Accepted, with the alternative corrected:** no new §11 row. The only
   alternative is a row the owner adds directly after the implementation.
6. **Accepted:** the corpus reports' labels stay.
7. **No further list.** A package that another direct root also owns, by §3.4's
   owner sets and not by plain reachability, is counted under `retained_by_root`,
   and `who` shows its unowned path. The ground is §1: `impact` asks what remains
   reachable through other dependencies, and `who` what must be eliminated to
   remove it. §4.8's sentence on the label, §16 principle 13 and this record's
   own first draft of S7 said otherwise, and are revised (S7, S25). F24 is the
   case. **Accepted** with it: that `who` names the path's origin and does not list
   the path, which stays "listed under no owner"
   (`docs/decisions/ADR-0008-who-all-paths.md:355`); and three changes that follow,
   §4.8's heading over the split (S7), §6.2's label without the condition that
   attribution be complete (S11), and "a single root owner" in §3.4 (S2).
8. **Kept as written, for the summaries of what a root retains:** where every
   origin concerned is a `local` module, `surface`'s rows and `impact`'s split print
   true summary words and do not say which `local` module retains a root's
   packages. The document's `retained_origins` and `who` do. The attribution block,
   which names the local boundaries of ownerless packages, keeps its wording.

**Also corrected:** ownerless is an empty owner set under §3.4's `R_X`, not the
absence of plain reachability, which is broader (`spec/depmag_spec.md:1430-1431`).
So S3, item 3 of the Decision and the proposed `who` screen say "owns".

**Answered later on 2026-12-25, on this record's question about today's "reaches":**
`who --packages` says that no direct root owns the package. `who`'s two sentences
about a subject without an owner are corrected here too, and not in a separate
change, where every origin is a `local` module as elsewhere: the first says
"owns", and the second that cutting the direct-root entry edges alone cannot
remove the subject. Point 8 concerns the retention summaries of `surface` and
`impact`, and not these. A4 states the exception for the recorded cases 09 and
15.

**Answered next on 2026-12-25:** the attribution block's heading reads "Non-local
origins of paths no direct root controls", since it can open the block, where
"Other" would refer to nothing above it. S6 also makes §4.8's sentences on
variants say "package path", without changing the owner-set rule, since S5 uses
"path" for a route in the graph. The implementation corrects the "about" text of
the baseline's `cases.json`, which A6 and A7 allow, and names `target_locations`
in the reading at `internal/docs/matrix_test.go:201`.

**Directed after that, on 2026-12-25:** §4.8's screen example lists the boundaries
in the order of its document example, and its count sentence has the words and the
line break that the build prints today. S4 proposes both. Then: both examples of
§4.8 show 80 ownerless packages, as its opening example implies; the screens of S4
and S26 are excerpts in the build's lines, labels and spacing; and S4 says what
"first-party code your target reaches on its own" means.

**This record's proposals**, which the owner has not decided:

- the wording of S1 to S26 and of A1 to A7, but for the content the directions and
  the answers give them;
- the correction of §6.3's example (S26), which the owner directed this record to
  propose, but for the content that the directions above give it. Today's example
  ties `INCOMPLETE` to retained packages, and each of those has an owner;
- the same removal sentence of `who` where some origin is not a `local` module,
  so that the screens share one;
- leaving "reaches" in §7.2, where it is read as `R_Y`;
- which paths a block's words are chosen by, before or after the projection of
  `--tests=only` (S8, S12);
- where the three fields stand, the order of their entries in the document, and
  the statement of their repetition as an exception to §8.4's rule and principle
  24 (S5);
- what the corrected "about" text of `cases.json` says (*Reach*);
- the internal errors and assertions, the fixtures, the acceptance criteria and
  the implementation notes.

## Acceptance

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md`: S1 to S26, A1 to A7 with their
status lines, the citations the check reports, O7's closing, and the index
row's status, in one change. The implementation and F1 to F28 follow it.

## Owner acceptance

The owner accepted this record as proposed on 2026-12-25 at
`539f6a3b3eabd321e72a3004f1229f0ef2e7ba6f`, including the proposals in *The owner's
answers*. The commit that sets this status applies S1 to S26 and A1 to A7,
updates the affected specification citations, closes O7 and sets the index
row to Accepted. The earlier passages describe the record while it was
Proposed. The implementation and F1 to F28 follow in a candidate.

## Amended by ADR-0018

Once ADR-0018 is implemented, every document carries `tool_tags` and `gofips140`
and every screen a line for each, and nothing else changes: the comparisons
insert them, and no recorded file is edited.
