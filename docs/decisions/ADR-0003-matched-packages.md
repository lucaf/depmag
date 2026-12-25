# ADR-0003 — The target's matched packages

**Status:** Accepted
**Date:** 2026-08-28
**Revised:** 2026-08-30 (r12)
**Accepted:** 2026-09-04; **Amended:** 2026-11-26 — sentences on a member outside the analysis root (ADR-0011); 2026-12-18 — when a pattern outside the analysis root stops a run instead of being recorded, and the cache stop (ADR-0013); 2026-12-25 — what rule 8's "contributes no external surface" means (ADR-0016)

Accepted by the owner at r12, unchanged. The one genuinely semantic decision
in this document — the §16 principle 8 qualification, and the same
qualification at §4.6, which carries the claim in different words — was
ratified as written, at both sites. Rules 1–9 are ratification of measured
toolchain behaviour. The corresponding normative update to
`spec/depmag_spec.md` lands in the same change: §2.1, §2.4, §4.3.1, §4.6, §8,
§9, §9.1.1, §10.2, §10.3, §11 and §16.

Revision history, because every revision came from a measurement rather than
an argument, and because knowing where the last one broke is what made the
next review fast:

- **r1 → r2.** The seed was derived from `!DepOnly`, which is not the matched
  set, and the standard-library case was left to "no filtering", which is not a
  decision.
- **r2 → r3.** Rule 4 seeded every package recompiled for the test binary,
  including packages of *other modules*, silently promoting them to
  first-party. The falsifying data was already inside r2's own `fmt` table.
- **r3 → r4.** The `all` pattern was never put to the toolchain. Under it an
  external versioned module is *matched*, and the whole external surface
  collapses into first-party.
- **r4 → r5.** `all` was rejected as *the only* meta-pattern that reaches the
  matched set; `tool` does the same damage through a different route. Rule 6
  also asserted that `Match` is verbatim, which it is not.
- **r5 → r6.** The enumeration was wrong again: the help text r5 counted says
  *five* reserved names two lines above the four it quoted — `main` is the
  fifth — and a sixth pattern, `work`, resolves while appearing nowhere in
  that list. The rejection property was restated on what the target string
  names.
- **r6 → r7.** The first fresh-context review (the project's
  `semantic-reviewer`, with a measurement mandate). Two measured species
  defeated r6: the **unanchored wildcard** — `...` reproduces the `all`
  collapse through a spelling r6's property accepted — and **file
  arguments**, whose synthetic `command-line-arguments` package carries
  `Match` and no module, the one input where rule 8's heading and its anchor
  disagreed. Also measured: pattern normalisation is Clean-equivalent, not
  the two rules r6 declared, and mixed `std`/`cmd` targets succeed today.
  The property is re-anchored; rule 8 is restated on its anchor.
- **r7 → r8.** The second fresh-context review. Rule 1 rejected the pattern
  *as written*, and Go cleans a pattern before deciding whether it is a
  meta-pattern: measured, `all/`, `all/.`, `all///`, `x/../all` and `std/` each
  resolve as the reserved name while passing every check r7 specified. The
  same collapse, a third time, through a third spelling. Rule 1 now tests the
  **cleaned** pattern, which is the normalisation rule 6 already declared.
  Also: r7's claim that a future spelling is judged by the property rather
  than the table is false for a future reserved *name*, which no
  pre-invocation check can distinguish from a single-element import path —
  the list is normative and the property is the criterion for amending it;
  fixture 11 did not pin the `.` special case it claimed to pin; no fixture
  pinned the rejected names in mixed position except `std`/`cmd`; and two
  defects scoped out as "filed separately" were never filed anywhere.
- **r8 → r9.** The hunt r7's judge asked for, and it found the fourth
  spelling: Go rewrites `\` to `/` in every non-absolute pattern **on every
  platform** before cleaning, so `all\`, `x\..\all`, `std\` and `x\..\...`
  collapse on darwin while `path.Clean` — which r8 mirrored — leaves them
  byte-identical. Four revisions, one failure class, so the strategy changed
  rather than the enumeration: **rule 1 now rejects on the `Match` value the
  toolchain reports**, which is the normalisation's own output and cannot
  drift from it, with the cleaned-pattern check kept only as a fast path that
  is allowed to be incomplete. Also: r8's claim that the CI matrix would catch
  a new reserved name was false; `work` matches the external surface in vendor
  mode, not "exactly the main module's packages"; the zero-match failure of
  `./x/../all` is rule 5's case, not rule 8's; the ordering counterexample
  named the wrong pattern; and `./vendor/...` — an anchored spelling of the
  entire external surface — was undecided and is now accepted explicitly, on
  the ground that named ownership is reported as `decided_by: target` and is
  not the hidden collapse principle 8 forbids.
- **r9 → r10.** The third fresh review attacked r9's own claim — that `Match`
  reports the canonical form — across Clean-equivalent, backslash, hybrid,
  wildcard, absolute, file-argument, duplicate, merged, whitespace and `@`
  spellings in both module modes, and **found no fifth spelling**. The
  strategy held; the document had not caught up with it. Three sites still
  mandated pre-invocation rejection, one instructing that the rule "must not
  attempt to detect the role by resolution" — obeying it ships r8.
  r9 also misdescribed its own architecture: stage 2 is *not* what prevents
  the collapse, since stage 1 together with rule 5 already does, and stage 2
  earns its place by making the diagnostic true and by not depending on the
  mirror. Fixture 5c is restated on the diagnostic, its counterfactual having
  described today's binary rather than the specified system. Stage 2 is placed
  before the zero-match check, because whichever runs first supplies the
  diagnostic. Also corrected: the network-cost remark contradicted §9.2's
  offline default; `Match` cleans absolute patterns rather than echoing them;
  `vendor/...` is anchored, not unanchored; `decided_by: target` is not what
  distinguishes the accepted cases, since `all` produces it too; `go list`
  warns-and-exits-0 only for the wildcard form; and `Match` arrays merge, with
  the reserved value in non-first position. Finally, §16 principles 8 and 9
  contradict each other for a versioned module named by an anchored target —
  a pre-existing tension this ADR inherits rather than creates, now stated
  with its counterexample and a proposed qualification for human acceptance
  instead of being resolved silently.
- **r10 → r11.** The fourth fresh review found no fifth spelling either, and
  reproduced every measured claim including all four of r10's new ones. Its
  central finding was that **r10's architecture correction went too far, and
  r9 had been right.** r10 demoted stage 2 on a dichotomy — mirror agrees, so
  stage 1 caught it; mirror disagrees, so rule 5 caught it — that silently
  assumes a divergent mirrored form cannot coincide with a *co-typed* pattern's
  canonical form. Rule 5 is satisfied for `P1` whenever `mirror(P1)` equals
  `canonical(P2)` of another pattern that matched. Stage 2's argument needs no
  such premise, so it is restored as the guarantee, with stage 1 and rule 5 as
  defence in depth whose today-coverage is real and whose generality is not.
  The launcher had accepted r10's demotion without testing the multi-pattern
  case; the lesson is recorded here rather than in a review file, because it is
  the same lesson as the four spellings — *an argument about a toolchain
  internal is worth less than a measurement of its output.*
  Two fixture rationales were also measurably false: 5a's counterfactual
  described today's binary rather than the specified system, and 8a's
  discriminating input does not discriminate, since in `./... 'all\'` the corp
  records carry `Match=["all"]` with the reserved value *first*. The shape that
  does discriminate is `./vendor/... ./... 'all\'`, measured. Added fixture 8b,
  which pins the `./vendor/...` acceptance that nothing pinned; 5b now asserts
  the diagnostic and names its fixture context; the anchor property states that
  an absolute pattern is anchored by construction; and the proposed §16 clause
  no longer promises a report that is undefined for the case it adds.
- **r12.** The fifth review found no BLOCKER, and a third independent bypass
  hunt came back empty — three reviewers have now looked for a fifth spelling
  and none has found one. Its three findings were all document-internal.
  The stage-2 restoration had missed a site: rule 6 still said stage 2 "exists
  to fix the *diagnostic* rather than to add the protection", contradicting the
  Implementation notes outright. Rule 6 now states its comparison as defence in
  depth and names the exception it cannot exclude.
  Fixture 5b's r11 repair introduced a *new* false rationale — that `work` does
  not resolve on `versioned`, when measured it returns three packages there, as
  the Context section says. That is the third appearance of this defect class
  in this document, and the second introduced while repairing it; the row is
  now shown to discriminate on `versioned` better than the others, since under
  an `all`-only implementation `work/` collapses and exits 0.
  The proposed §16 qualification was under-scoped: §4.6 carries the same
  exclusivity claim nearly verbatim, so the amendment names both sites.
  Also: the absolute-pattern clause moved into the property rather than sitting
  beside it; fixture 8a gained the symmetric merge-order row, since measured
  merge order follows argument order and one row pins only one end; and
  `Directives` is a method on `*Runner`.

Narrow by design. What a target *is* (§2.1), what the first-party closure
*means* (§2.4), and how direct roots are derived from it (§2.5) are normative
and are not reopened.

## Decision question

1. Which package patterns are valid targets?
2. Does the canonical model represent the packages a target resolved to, and
   where does that set live?
3. Which `go list` records are seeds — in a runtime graph, and under each test
   mode?
4. What happens when a target's matched packages own no module?
5. Does the set enter canonical JSON, and at which identity?

## Context

§2.4 defines the first-party closure as *packages reachable from the target*,
and every later definition is expressed relative to it. §8 carries
`FirstPartyClosure`, the result. It does not carry the seed: the target as a
resolved package set has no representation, only `Target []string`.

Nothing downstream can be computed without it: direct roots are the frontier of
`F0` (§2.5), entry edges are defined on `F0` (§2.6), `R_X`/`L_X`/`S_X` on entry
edges (§3.4), attribution completeness on the owner sets those produce (§4.8).

## Minimal counterexample or motivating case

### `all` makes an external module first-party

Measured on `internal/collect/testdata/versioned`, whose only dependency is a
vendored, version-resolved external module:

```text
target ./...   corp.example/auth   Match=null      DepOnly=true
target all     corp.example/auth   Match=["all"]   DepOnly=false
```

Run end to end with the binary built from `main`, same directory, same graph,
configuration removed so nothing else can explain it:

```text
$ depmag ./...     ownership: 1 first-party, 1 external, 0 local
$ depmag all       ownership: 2 first-party, 0 external, 0 local
```

The entire external surface becomes first-party, with `decided_by: target`, no
assertion, and no diagnostic. That is principle 8 inverted — *only an explicit
assertion may take a versioned module out of the external surface* — and
the project rule that uncertain ownership must never silently hide code.

With the fixture's configuration in place the effect is sharper still:

```text
target ./...   corp.example/*  first-party  (1 module, 2 packages excluded)
target all     corp.example/*  first-party  (0 modules, 0 packages excluded)
```

The assertion now removes nothing, because target-matching removed it first.
The quantification §4.6 requires — precisely so that an assertion is not a
silent way to make a number smaller — reports zero.

### The unanchored wildcard reproduces the collapse

This is the counterexample that defeated r6. The bare wildcard is a *path*
spelling, so r6's property — names packages by path — accepted it. Measured on
the same fixture:

```text
$ go list -json ...    corp.example/auth      Match=["..."]   DepOnly=false
                       corp.example/auth/jwt  Match=["..."]   DepOnly=false
                       … 578 more, the standard library included
$ depmag ...           ownership: 2 first-party, 0 external, 0 local   (exit 0 today)
```

Byte-identical outcome to `all`, through a spelling no rule of r6 rejected and
no fixture of r6 caught. The leading-wildcard form scans just as blindly:

```text
$ go list -json ...auth    cmd/go/internal/auth   Match=["...auth"]   (GOROOT-internal)
                           corp.example/auth      Match=["...auth"]   DepOnly=false
```

The user typed a suffix; the scan enrolled a toolchain-internal command
package and the versioned dependency in one stroke. An unanchored wildcard
does not name packages — it filters the entire load.

### `work` enrols the workspace, including members outside the analysis root

`go help packages` on this toolchain opens its list with *"There are five
reserved names"* — `main`, `all`, `std`, `cmd`, `tool` — and a sixth pattern
resolves without appearing in it.

r7 said that "in module mode `work` matches exactly the main module's
packages". That is false in **vendor** mode — the mode the spec mandates for a
vendored repository. Measured on the `versioned` fixture with
`GOFLAGS=-mod=vendor GOWORK=off`, `go list -json work` returns *three*
packages — both `corp.example` packages and the main-module one — each
carrying `Match=["work"]`, the external pair with a version-resolved `Module`.
In vendor mode `work` is `all`-equivalent, which strengthens the rejection
rather than weakening it; only the universal claim was wrong.

The damage is worse still in workspace mode. A workspace with two members under the root and one
outside it (`use ../out-member`), run **from a member directory** — from the
pure workspace root the tool cannot run at all today (`go mod edit -json`
requires a `go.mod`; **not yet filed** — see Implementation notes):

```text
$ go list -json work    corp.example/outsider/lib   Match=["work"]
                        example.com/app/a, .../b    Match=["work"]
                        example.com/sib/s           Match=["work"]

$ depmag work           corp.example/outsider   first-party | decided_by: target
                        example.com/app         first-party | decided_by: target
                        example.com/sib         first-party | decided_by: target
```

Every member owns a matched package, so every member is first-party: matched
ownership degenerates into workspace membership, which is `Main`-equivalence —
the signal §4.3.1 exists to disqualify, with the vendored-fork sibling as its
own motivating case. The member outside the analysis root is enrolled too,
which a path pattern names only by climbing out of the analysis root (amended, ADR-0011).

Two further measurements frame the verdict rather than deciding it. First,
`./...` from a pure workspace root does not resolve on this toolchain:

```text
$ cd <workspace root> && go list ./...
pattern ./...: directory prefix . does not contain modules listed in go.work
or their selected dependencies
```

so `work` is the only single-pattern spelling of "the whole workspace", which
makes it likely to be typed. Second, the explicit spelling works:

```text
$ go list ./app/... ./sib/...    resolves all member packages

$ depmag ./... ../sib/...        example.com/app   first-party | decided_by: target
                                 example.com/sib   first-party | decided_by: target
```

so rejecting `work` forecloses nothing; it prices the intent at one pattern
per member.

### The seed cannot be guessed

*All first-party packages* puts `internal/db` in `F0` even when the target is a
sibling command that never imports it; *the target's module* makes the same
error at module granularity. §2.5: a widened `F0` moves the frontier outward,
producing roots whose `L` sets overlap and falsifying §3.4's identity.

### `!DepOnly` is not the matched set

`go list -deps -test -json ./internal/collect`: 213 packages, 3 with
`DepOnly=false`, 2 with `Match` non-empty. The extra one is the generated test
binary — a main package the user never named.

### `ForTest` alone crosses module boundaries

`ForTest` is set on **every** package recompiled for the test binary. Measured
on `fmt`: 20 carriers, 18 of them recompiled dependencies (`flag [fmt.test]`,
`encoding/json [fmt.test]`, …) with `DepOnly=true`.

The damaging case is first-party. A workspace, `./a` the target, an internal
test file in `a`, and an external test package importing `app/b` and `sib/s`,
both of which import `a`:

```text
node                            Match  DepOnly  ForTest  module
example.com/app/a               set    false             example.com/app
example.com/app/a      [a.test] set    false    app/a    example.com/app
example.com/app/b      [a.test] —      true     app/a    example.com/app
example.com/sib/s      [a.test] —      true     app/a    example.com/sib
example.com/app/a_test [a.test] —      false    app/a    example.com/app
example.com/app/a.test          —      false             example.com/app
```

r2's clause seeded four of these, including a package of **another module**.
The chain runs through code that exists: `FirstPartyModules` gains
`example.com/sib`; `classify.go`'s `case in.Matched[m.ID]: return ByTarget,
FirstParty` is the **first** branch of the default order; `F0` extends through
the sibling and the frontier moves outward. It flips two normative §11 rows
under `--tests=include`.

### The two signals are not redundant

`Match` is inherited by a variant; `DepOnly` is not. Measured under `./...`:

```text
example.com/app/b            Match=["./..."]   DepOnly=false
example.com/app/b [a.test]   Match=["./..."]   DepOnly=true
```

This is the most direct evidence that rule 3 needs both fields.

## Decision

**1. A target names packages by an anchored path. A reserved name names a
role in metadata; an unanchored wildcard names nothing. Neither is a valid
target: rejected with exit 2.**

r5 stated the property as *a route the user did not write*; that premise is
false, because the user writes the `tool` directive exactly as they write the
`require` lines `all` closes over. r6 restated it as *names packages by path*;
that accepted the bare wildcard, which is a path spelling that names nothing.
The property that decides every measured row:

> A valid target's pattern, **in the canonical form the toolchain reports for
> it**, is **anchored**: it is either an absolute path, which names a location
> by construction, or its first element is a literal — a filesystem-path
> element or an import-path element, containing no wildcard. In neither case
> is the canonical form a reserved name. A reserved name names a role in
> module or toolchain metadata and enrols whatever currently fills it. An
> unanchored wildcard enrols by scanning the entire load.

"Containing no wildcard" is load-bearing for a first element like
`corp.example...`: the property rejects it, while the slogan *a prefix
identifies* below might be read as accepting it. The property governs.

The absolute clause is in the property itself, not beside it, because an
absolute pattern's first slash-separated element is empty and a first-element
reading alone would reject the whole class. An absolute path names a location
directly; it cannot name a role. `<abs>/cmd/...` is therefore a valid target,
and rules 5 and 6 govern it as they do any path — which is what the D1 note
below already presupposes. The `Match` value is the cleaned absolute path,
measured, not the typed string.

| pattern | expands through | verdict |
|---|---|---|
| `all` | closure of the module requirement graph | rejected |
| `tool` | `tool` directives in the current `go.mod` | rejected |
| `work` | `use` directives in `go.work`; the main module otherwise | rejected |
| `std`, `cmd` | the toolchain's own source tree | rejected |
| `main` | never resolves — measured, *package main is not in std* | rejected |
| `...`, `...auth` | no literal anchor: a scan of the entire load | rejected |
| `./cmd/app`, `./...` | the file system under the pattern | accepted |
| `corp.example/...` | the import paths the pattern names | accepted |

The rejected rows are the five reserved names `go help packages` declares,
`work` — which resolves on this toolchain without being listed there — and the
unanchored wildcard forms.

The property and the list carry different weight, and r7 overstated the
property. For **wildcard forms** the property is decidable on the string: a
pattern with no literal first element is rejected whatever it is called, and a
future wildcard spelling needs no amendment here.

For a **future reserved name** it is not decidable, and the claim that one
would be "judged by what it names, not looked up in this table" is false as an
operational test. A new meta-name is a bare literal, which is exactly what a
legitimate single-element import path looks like — a main module may be
`module app` — and the implementation note forbids detection by resolution, so
no pre-invocation check can tell them apart. That is not hypothetical: it is
precisely how `work` reached r5, resolving while appearing nowhere in the
reserved list.

So the list **is** normative for reserved names, and the property is the
criterion for amending it rather than a substitute for it. A toolchain that
introduces a new meta-name requires a revision of this ADR.

r8 added that "the CI matrix below pins the known names so that such an
introduction surfaces as a failing check rather than as a silent collapse".
That was false, and reintroduced the overclaim the paragraph above retracts:
matrix items (a)–(d) check `Match` emission, exit-2 for the *known* names, the
normalisation forms, and the workspace-root behaviour. None of them can fail
because a *new* name appeared — no check names it, and stage 1 accepts it as a
bare literal.

The matrix therefore gains item (e): **diff the reserved-name list in
`go help packages` across the supported minors, and fail when it changes.**
That is a real detector, because it watches the toolchain's own declaration
rather than a spelling. It still will not catch a name that resolves without
being listed — which is precisely how `work` arrived — so the limit stands and
is stated plainly: a new unlisted meta-name collapses silently until someone
measures it. Stage 2 does not save this case either; it compares against the
list, and the list is what is out of date.

Measured on the `versioned` fixture, `depmag corp.example/...` reports
`1 first-party, 0 external` — the correct answer to an unusual question: the
user named that module, and analysing it as the target is what they asked for.
Any rule that would also refuse this pattern is wrong. The contrast with
`...auth` is the property in one line: a prefix identifies; a suffix scan
discovers. Only the first is naming.

`tool` is narrower than `all` — it enrols tool modules rather than the whole
closure — but it is the more plausible thing to type, because *what does my
tooling drag in* is a real question. Measured, with `tool tool.example/gen` in
`go.mod`:

```text
go list -json tool     tool.example/gen   Match=["tool","tool"]   DepOnly=false

$ depmag ./...    example.com/app    first-party | decided_by: target
$ depmag tool     tool.example/gen   first-party | decided_by: target
```

A module present only as a tooling dependency becomes the first-party subject
of the analysis. In that fixture the tool module is `replace`-local, so it
would otherwise be `local`; in the ordinary case —
`tool golang.org/x/tools/cmd/stringer` — it is version-resolved, so the
promotion takes a versioned module out of the external surface with no
assertion. Principle 8, by the same mechanism as `all`.

`std` and `cmd` were previously left to rule 8, which rejects them only when
they are the *whole* target. Measured, `std` resolves to 360 packages, every
one carrying `Match=["std"]`, and the mixed forms **succeed today** —
`depmag std ./internal/model` and `depmag cmd ./internal/model` both exit 0 —
flooding the future matched set with entries rule 8 refuses to filter.
Rejecting the name wherever it appears in the argument list closes the mixed
case too. Rule 8 still governs
what it always did: an anchored target whose matched packages own no module.

The rejection is on the **`Match` value the toolchain reports** for the
pattern, with a cheap pre-invocation check on the cleaned pattern retained as
an optimisation, and it applies when any rejected spelling appears among
several patterns.

r7 said *as written*, and that was the hole. Go cleans a pattern before it
decides whether the result is a meta-pattern, so a Clean-equivalent spelling
of a reserved name is accepted by every check r7 specified and is then handled
by the toolchain as the name itself. Measured on the `versioned` fixture,
where `./...` matches one package:

```text
$ go list -json all/       corp.example/auth      Match=["all"]
                           corp.example/auth/jwt  Match=["all"]
                           example.com/vend/cmd/v Match=["all"]
$ go list -json all/.      identical
$ go list -json all///     identical
$ go list -json x/../all   identical
$ go list -json std/       360 packages, every one Match=["std"]
```

The external module is matched, and the whole external surface collapses into
first-party — principle 8 inverted, through a spelling no rule of r7 rejected
and no fixture of r7 caught. This is the third instance of one failure class:
`work` defeated r5, `...` defeated r6, and Clean-equivalence defeats r7.

r8 mirrored `path.Clean` and was defeated in turn, by a fourth spelling. Go's
`CleanPatterns` rewrites `\` to `/` in every non-absolute pattern, **on every
platform**, before it cleans; `path.Clean` does not touch a backslash.
Measured on darwin, on the same fixture:

```text
$ go list -json 'all\'       3 packages, Match=["all"]
$ go list -json 'x\..\all'   3 packages, Match=["all"]
$ go list -json 'std\'       360 packages, Match=["std"]
$ go list -json 'x\..\...'   580 packages, Match=["..."]
```

Four revisions, one failure class. r5 lost to `work`, r6 to `...`, r7 to
Clean-equivalence, r8 to backslashes. The pattern in the failures is not that
each normalisation was missed; it is that **the strategy of mirroring the
toolchain's normalisation cannot be verified against the thing it mirrors.**
`CleanPatterns` is toolchain-internal, undocumented as a contract, and free to
change between minors. Enumerating one more layer would buy one more revision.

**So rule 1 stops guessing the canonical form and reads it.** The toolchain
already reports it, in the field this ADR is built on. Measured:

| typed | `Match` |
|---|---|
| `all`, `all/`, `all\`, `x/../all`, `x\..\all` | `"all"` |
| `std\` | `"std"` |
| `x\..\...` | `"..."` |
| `./...` | `"./..."` |

Every spelling that reaches a reserved name reports that reserved name in
`Match`, whatever route it took. The rejection is therefore on the **`Match`
value the toolchain reports**, compared against the reserved names and tested
for the anchor property. This is not a mirror of the normalisation; it is the
normalisation's own output, so it cannot drift from it.

The pre-invocation check on the cleaned pattern is **kept, as an
optimisation, not as the guarantee**. It rejects the common spellings without
paying for a resolution — `depmag all` on a large repository should fail fast
rather than after a full load — and its incompleteness is now harmless,
because anything it misses is caught by the `Match` comparison. An
optimisation that is allowed to be incomplete is a different kind of object
from a rule that must be exhaustive, and only the second kind has been
defeating this ADR.

r7's objection to resolution-based detection was that "resolving first would
hand the matched set the very records the rule exists to keep out of it". That
conflates resolving with consuming. The records are read, the `Match` values
are compared, and on rejection the records are discarded and the process exits
2 — nothing is handed to the matched set, which is not built at all. The
objection is answered by sequencing, not by avoiding resolution.

What resolution costs is honest and bounded: a rejected `all` on a large module
graph is a *slow* rejection. It is not a network cost — stage 2 resolves under
§9.2's execution contract like every other acquisition invocation, with
`GOPROXY=off`, so on a cold cache it fails offline with a diagnostic rather
than downloading. r9 said it "may touch the network under default `GOFLAGS`",
which contradicted §9.2 and would have been an undeclared change to the
default network behaviour.

The retained pre-check buys back the latency for every spelling anyone
actually types.

One boundary is measured and worth stating, because it shows the check is
tested on the cleaned string and not on a substring search: a `./` prefix
makes the pattern a filesystem path, and the traversal no longer reaches the
meta-name.

```text
$ go list -json ./x/../all    stat .../all: directory not found
```

So `x/../all` cleans to `all` and is rejected; `./x/../all` cleans to `./all`,
is a path, and is left to **rule 5** like any other pattern that resolves to
nothing — exit 2 with the unresolved pattern named. Not rule 8, which is the
matched-packages-own-no-module rule and carries a different diagnostic;
measured, the failure is `stat …/all: directory not found`, which is rule 5's
shape.

`work` is the one verdict in this table that could defensibly go the other
way; the case for acceptance is recorded as Alternative D so that the choice
is visible, not implied.

**`./vendor/...` is accepted, and the consequence is stated rather than
hidden.** Review raised it as undecided, and it is the one remaining
single-pattern spelling of *every dependency at once*. Measured, it matches
each vendored package with `Match=["./vendor/..."]` and a version-resolved
`Module`. The bare form `vendor/...` matches nothing — not because it is
unanchored, which it is not, its first element being the literal `vendor`, but
because Go's wildcards skip vendor trees. It is therefore rule 5's case, an
unresolved pattern, and never reaches rule 1's verdict.

It is accepted because the anchor property decides validity and it is
anchored — and because the alternative is incoherent. Rule 1 already accepts
`corp.example/...`, which names one external module and makes it the target;
`./vendor/...` differs only in how many it names. A rule refusing it would
have to refuse by *destination* rather than by spelling, which is the
`!DepOnly`-style reasoning r1 was revised away from, and would also refuse the
legitimate case of a repository auditing its own vendored tree.

What follows is not hidden: with `./vendor/...` as the target, the vendored
modules are first-party, the external surface is empty, and every affected
module reports `decided_by: target`.

That field is *not* what distinguishes this from the rejected cases — the
rejected `all` produces the identical `decided_by: target`, as the motivating
case shows. The criterion is **whether the enrolment is visible in the pattern
the user wrote.** `./vendor/...` names a directory, and everything under it is
what the user asked for. `all` names a role, and what fills that role is the
requirement graph's closure, which the user never wrote and cannot read off
the pattern. The collapse cases this ADR rejects are the ones where the
user did *not* name the dependencies and the report cannot say why they became
first-party; here the user named them and the output says so. Uncertain
ownership hides code; named ownership does not.

This differs from `all` in exactly that respect, and the difference is the
anchor: `all` enrols whatever the requirement graph currently closes over,
which the user never wrote and cannot see from the pattern.

### The spec contradicted itself here, and the owner has now resolved it

Retained as the record of why the qualification exists; the tension is closed
by the ratified clause below, at both §16 principle 8 and §4.6.

Review raised `./vendor/...` against principle 8. Following it up found a
contradiction inside §16 that predates this ADR and that the ADR must not
paper over. Quoted with emphasis added, and principle 9's second sentence
elided as it bears on `Main` rather than on this tension:

> **8.** Version resolution establishes provenance, not authorship; **only an
> explicit assertion may move a versioned module out of the external
> surface**, and the surface it removes is reported.
>
> **9.** Heuristics may suggest an ownership class; only **the target-owning
> module**, a version resolution, or an explicit user assertion may decide
> one.

*Note added on the adoption of ADR-0009 (2026-11-11).* The quotation of
principle 9 above is its text when this record was written. ADR-0009
removed its first clause, "Heuristics may suggest an ownership class", and
restated the rest as "Only the target-owning module, a version resolution,
or an explicit user assertion may decide an ownership class." The deciders
this record relies on are unchanged.

Principle 9 names the target-owning module as a legitimate decider. Principle
8 says only an assertion may move a *versioned* module out of the external
surface. A versioned module named by the target satisfies 9 and violates 8.

Smallest counterexample, and it is not hypothetical — it is a case this ADR
already accepts and requires to keep working:

```text
$ depmag corp.example/...          on testdata/versioned
  corp.example/auth   first-party | decided_by: target
```

`corp.example/auth` is version-resolved. The target named it. No assertion
exists. Under principle 9 this is correct; under principle 8's literal text it
is forbidden. `./vendor/...` is the same case with more modules, so deciding
it does not create the tension — it inherits it.

Per `GOVERNANCE.md`'s semantic-uncertainty rule, this ADR **states the ambiguity
rather than choosing silently**. The reading this ADR's decisions assume is
that principle 8 governs *inference* — provenance must not be promoted to
authorship by a version resolution or a heuristic — and that an anchored
target naming a module is not inference but instruction, already covered by
principle 9. On that reading the two are consistent and principle 8 needs one
qualifying clause.

That qualification was a **spec change requiring human acceptance**, listed in
Specification impact below. It has been accepted as written, at both sites, so
every accepted pattern that names a versioned module — `corp.example/...`
today, `./vendor/...` under this ADR — now rests on text the spec states.

This is CLI semantics, so it belongs in an ADR rather than in code. §2.1's
definition — *a Go package pattern that defines a build* — and all three of
its examples already name anchored paths; the anchor property makes the
operational test explicit.

**2. The model records the target's matched packages, on the collection
result.**

`collect.Result` already carries `Target []string`; the matched set is the
resolved form of the same fact. Not a `bool` on `Package`: in a hand-built test
graph every unmarked package would default to *matched* — the state that makes
a wrong `F0` look right, failing silently and in the permissive direction. Not
on `Graph` either, but not for the reason r2 gave: r2 called `Graph`
target-independent, which is false, since `Graph.FirstPartyClosure` is
target-scoped by §2.4. The surviving reason is placement — the seed and the
patterns it resolves are one fact.

**3. Membership is decided by `Match`, with `DepOnly` as a necessary second
signal.**

r2's headline — *decided by `Match`, not by `DepOnly`* — was wrong in its
second half. `DepOnly` is not the wrong field; it is an insufficient one.

```text
MatchedPackages = { p : p.Match is non-empty }
                ∪ { p : p.ForTest names a matched package ∧ ¬p.DepOnly }
```

`ForTest` holds a **base import path**, so clause 2 compares against base
paths, never against the bracketed display form (§10.3 forbids parsing it).

Measured, clause 2 admits exactly the wanted pair: on `fmt`, two of twenty
`ForTest` carriers; on the workspace counterexample, the two `example.com/app`
nodes and neither `example.com/app/b` nor `example.com/sib/s`.

Clause 2 is required: `fmt_test [fmt.test]` carries no `Match`, so without it
the external test package of a matched package falls outside `F0`, and anything
it imports is reported *ownerless* under §4.8 while being attributable.

**4. The generated test binary is a graph node, not a seed.**

`<pkg>.test` has neither `Match` nor `ForTest`. It is generated by the
toolchain, not authored by the project.

Measured on `internal/collect.test`, which has **no external test package**:
its imports are the internal variant plus `os`, `reflect`, `testing`,
`testing/internal/testdeps`. Measured on the counterexample, which **does** have
one: `example.com/app/a.test` additionally imports `a_test [a.test]`. Excluding
the binary removes nothing from `F0` — but only because clause 2 already seeds
the variants. The two rules stand or fall together.

**5. Every pattern must resolve to at least one package.**

A pattern that matches nothing is fatal: exit 2, with the unresolved pattern
named in the diagnostic.

This is the normative half of what r3 buried in *Compatibility*. Measured,
today's implementation fails only when *every* pattern is empty:

```text
$ depmag ./internal/collect ./docs/...
./internal/collect
./docs/...              ← contributed nothing, still printed as the target
     103 packages reachable
```

`go list`'s behaviour here splits on the pattern form, which r9 stated too
broadly. Measured:

```text
./empty       exit 1   no Go files in <dir>
./empty/...   exit 0   warning: "./empty/..." matched no packages
./nosuch      exit 1   stat <dir>: directory not found
./nosuch/...  exit 1   pattern ./nosuch/...: lstat: no such file or directory
```

Only the **wildcard** form warns and exits 0 for an existing directory holding
no package; a literal directory pattern fails. So rule 5 must supply the fatal
outcome for the wildcard case only — the literal case already fails — and an
implementation testing only literal patterns will conclude, wrongly, that the
toolchain already does rule 5's job.

**6. Per-pattern provenance is retained internally and is not emitted.**

Rule 5 is implementable only with it, and `Match` is the sole structured signal
that carries it. It lives on `collect.Result` as an unexported field beside the
matched set — unexported is already invisible to `encoding/json`, so no tag is
needed; `Result.graph` carries a redundant `json:"-"` today and should not be
copied. If an analysis package later needs the mapping, unexported implies an
accessor, as `Result.Graph()` already is.

`Match` may repeat a pattern, on accepted input too: measured,
`go list -json ./internal/model ./internal/model` reports
`Match=["./internal/model","./internal/model"]` (a tool module shows the same,
`Match=["tool","tool"]`). The provenance must tolerate duplicates rather than
assume one entry per pattern.

**`Match` is not verbatim, and its normalisation is Clean-equivalent — not the
two rules r6 declared.** r4 claimed verbatim on three patterns that happen to
be canonical; r6 declared exactly two normalisations (trailing `/`, `./` → `.`)
and named the residual risk. Measured, the risk was not residual:

```text
./a/   →  ["./a"]      .//a     →  ["./a"]
./a/.  →  ["./a"]      ./b/../a →  ["./a"]
./a/// →  ["./a"]      ./       →  ["."]
```

Go normalises patterns as `path.Clean` does, preserving the leading `./` of a
relative pattern except when the cleaned result is `.` itself. The rule 5
comparison mirrors exactly that: clean the typed pattern, restore the `./`
prefix when the typed form began with it and the cleaned form is not `.`. This
is declared as mirroring **measured** `go list` behaviour, not derived from
toolchain internals (§9's toolchain boundary). The residual risk stays
one-directional — an unmeasured normalisation produces a false *unresolved
pattern* error on a working target, never silence on a broken one — and
fixture 11 pins every form measured above, the `.` special case included.

That one-directional claim holds for rule 5's *comparison*, and it is why an
imperfect mirror is survivable here. A pattern whose mirrored form appears in
no record's `Match` is *unresolved* by rule 5's test, and rule 5 is fatal.
`all\` mirrors to `all\`; every record reports `Match=["all"]`; no record
carries `all\`; rule 5 exits 2.

So the residual risk of an imperfect mirror is a **false rejection of a
working target** rather than acceptance of a rejected one — for every
divergence measured on this toolchain, where the divergent class is backslash
spellings whose mirrored forms retain a `\` that no non-absolute canonical
form can contain.

**That is a contingent fact, not a guarantee, and rule 6 does not carry the
no-collapse property.** The exception it cannot exclude is a pattern `P1`
whose mirrored form coincides with the canonical form of some *other* pattern
in the same invocation: rule 5 then finds `mirror(P1)` present in `Match` and
raises nothing. Today no such coincidence exists. Under a normalisation this
project cannot see, that is exactly as unverifiable as the mirror itself.

Rule 1's **stage 2** is what carries the no-collapse property, by an argument
that mentions no mirror at all; see the two stages below. Rule 6's comparison
is defence in depth, and it also supplies the reason a mirror miss is a loud
failure rather than a quiet one.

**7. The three test modes, and the identity of the emitted set.**

| mode | seeds | `matched_packages` |
|---|---|---|
| `exclude` | clause 1 only | as computed |
| `include` | clauses 1 and 2 | as computed |
| `only` | clauses 1 and 2, in `G_test` | **as computed, not projected** |

`--tests=only` projects *reported sets* to `P_test_only` (§10.2). The matched
set is not a reported measurement; it is part of the result's identity, like
the build context. Projecting it would empty it in the common case and break
rule 9's invariant.

The set is emitted at **variant identity** and is exempt from §10.3's
reporting-boundary aggregation. Aggregating would erase the distinction rule 3
draws, and a reader checking the shape of `F0` needs to see which clause seeded
what. Stated because §10.3, read alone, says to merge them.

**Corrected after acceptance.** This paragraph previously read *"`p` and
`p [p.test]` are seeded by different clauses"*, which is false and was carried
into §8 verbatim. Measured: `Match` is inherited by the synthetic variant, so
`p` and `p [p.test]` are **both clause 1**; the clause-2 seed is
`p_test [p.test]`, which carries no `Match`. Rule 3 is unchanged and fixture 15
still pins what it always pinned — only the example naming was wrong.

Both negative decisions here are load-bearing and invisible to the other
fixtures, so each carries its own: fixtures 14 and 15. An implementation that
projects, or that aggregates, passes everything else in this document.

**8. A target whose matched packages own no module is rejected.**

r6 headed this rule *resolving only to standard-library packages*. Measured,
the heading and the anchor diverge on exactly one input, and the anchor is the
rule. Two species own no module:

*Standard library.* `fmt` owns no module and receives no ownership class, so
it cannot be inside a first-party closure. Verified: `depmag fmt` exits 2
today. The anchor holds even inside the Go repository: in `$GOROOT/src`, whose
`go.mod` reads `module std`, `go list -json fmt` still reports
`Standard=true, Module=null` — `go list` attaches no module to a standard
package even there.

*The synthetic file-argument package.* Measured:

```text
$ go list -json ./cmd/depmag/main.go
  ImportPath=command-line-arguments   Match=["./cmd/depmag/main.go"]   Module=null

$ depmag ./cmd/depmag/main.go
  exit 2: "target matches no package: ./cmd/depmag/main.go"     ← factually false
```

The pattern matched exactly one package; today's exit happens through the
matched-*modules* check, and the diagnostic misreports it. Under this rule the
exit code stays 2 and the diagnostic states the anchor: the target's matched
packages own no module, naming `command-line-arguments`. The species cannot
arrive beside a valid pattern, because the Go command refuses to mix file
arguments with package patterns — measured:

```text
$ go list ./cmd/depmag/main.go ./internal/model
named files must be .go files: ./internal/model
```

A no-module package **among** the matched packages of an otherwise valid
anchored target is not an error and is not filtered: it owns no module and
contributes no external surface. The block can be large — measured, `cmd/...`
resolves to 234 packages, all `Standard=true` with no module — and that is the
user's own naming, recorded as such.

**9. It enters canonical JSON as `matched_packages`, and is never empty in a
successful result.**

An assertable invariant rather than a formatting convention, so §8's *empty is
stated, not implied* rule does not apply.

## Alternatives considered

### Alternative A — `Matched bool` on `Package`

Rejected on the zero-value hazard of rule 2. r2's second reason — that `Graph`
is target-independent — is false and is withdrawn.

### Alternative B — keep every `!DepOnly` record, and call it `AnalysisSeeds`

Rejected, but it is the honest name for what r1 described, and the same test
condemns r2's rule 4: it seeded packages the target never matched.

### Alternative C — accept `all` and derive first-party modules from workspace membership instead

Rejected. It would put `Main` back at the centre of the first-party decision,
which is exactly what §4.3.1 forbids. The target is the right anchor; the
pattern that breaks it is the thing to reject.

### Alternative D — accept `work` and record the member set

The strongest case for acceptance, stated so the verdict is a choice:
`./...` from a pure workspace root does not resolve (measured above), so
`work` is the toolchain's only single-pattern spelling of the whole-workspace
intent — and §4.3.1 already blesses a spanning target whose matched owning
modules all become first-party, recorded in the result.

Rejected, on three grounds. Under `work` the matched set *is* the membership
set, so the target-anchored default collapses into the `Main`-equivalence
§4.3.1 forbids — including for a vendored-fork member, its own motivating
case. A member outside the analysis root is enrolled silently, which an
accepted pattern names only by climbing out of the analysis root (amended, ADR-0011). And the intent keeps a working spelling:
explicit member patterns, measured above. If real usage shows that spelling
is too costly, accepting `work` later is a one-row amendment, with the §4.3.1
recording rules already in place.

### Alternative E — accept the bare wildcard with the collapse stated

Rejected. `...` is `all` by another spelling — measured, the two produce the
same first-party collapse on the same fixture — and a rule that rejects the
name while accepting its synonym enforces nothing. Unlike `work` there is no
intent it uniquely expresses: every set `...` can name, an anchored pattern
names better.

### Alternative F — recompute the seed from the patterns when needed

Rejected: it would re-run pattern matching against already-canonicalised paths
(§9.4), making `F0` depend on string matching rather than on what the toolchain
resolved (§9).

### Alternative G — store `F0` and drop the seed

Rejected: `F0` is derived, the seed is evidence.

## Consequences

### Positive

- The chain from target to `REACH` is stated end to end.
- `MatchedPackages` non-empty becomes a runtime invariant, alongside
  `REACH = LOST + SHARED` (§3.4).
- The three sets `go list` conflates are separated structurally, with no
  parsing of display names.
- A pattern that silently contributed nothing becomes an error.
- A future **wildcard** spelling is judged by the anchor property, not by
  reopening this decision. A future **reserved name** is not: rule 1 retracts
  that claim, because no pre-invocation check can tell a new meta-name from a
  single-element import path, and a toolchain that introduces one requires a
  revision of this ADR.

### Negative / tradeoffs

- One more field in canonical JSON, and in result comparability.
- `all`, `tool`, `work` and the unanchored wildcard stop working as targets.
  None ever worked *correctly*, but they did run.
- Mixed `std`/`cmd` targets stop working, where today they succeed.
- In a pure workspace root — where `./...` does not resolve — the
  whole-workspace analysis must be spelled as explicit member patterns.
  Measured working: `depmag ./... ../sib/...` from a member directory.
- The set grows with the breadth of the target: measured, `./...` matches 7
  packages against a 106-package graph here — a property of this repository,
  not a bound.
- `Match` must be added to the acquisition struct, and §9's field list must
  gain both `Match` and `DepOnly`; today it names neither.

### Compatibility / migration

Additive in the model. The behaviour changes, stated rather than implied:

- rule 1 rejects `all`, `tool`, `work` and the unanchored wildcard `...`, all
  of which previously produced results (measured, each exits 0 today);
- rule 1 changes the diagnostic for sole `std`, `cmd` and `main` — previously
  exit 2 through the zero-match path — and newly rejects `std` and `cmd`
  among several patterns, which previously **succeeded** (measured, exit 0);
- rule 5 makes a partial zero-match fail where it now passes silently;
- rule 8 keeps exit 2 for `fmt` with the diagnostic restated on the anchor,
  and corrects the file-argument diagnostic, which today reports *matches no
  package* for a pattern that matched one (measured).

## Specification impact

- **§2.1** — a target names packages by an anchored path, tested on the
  cleaned pattern; the five reserved names, `work`, their Clean-equivalent
  spellings, and unanchored wildcards are not targets. The definition already
  says *defines a build*; this states the operational test.
  §2.1 also asserts *"Repository-wide analysis is not a special mode; it is the
  target `./...`"*. Measured, `./...` does not resolve from a pure workspace
  root, so that sentence is false for the workspace geometry and must be
  qualified in the same edit as the §4.3.1 respell below — otherwise the two
  sections contradict each other and only one of them was flagged.
- **§16 principle 8** — requires a qualifying clause, and this is the one
  spec change here that is a **semantic decision rather than a consequence**.
  As written, *"only an explicit assertion may move a versioned module out of
  the external surface"* contradicts principle 9's *"only the target-owning
  module, a version resolution, or an explicit user assertion may decide
  one"*, for any versioned module named by an anchored target.

  Ratified qualification, accepted 2026-09-04 and now in §16:

  > Version resolution establishes provenance, not authorship. Only an
  > explicit assertion, or an anchored target that names the module, may move
  > a versioned module out of the external surface. An assertion reports the
  > surface it removes, quantified per §4.6; a target records the decision on
  > each affected module as `decided_by: target`.

  The second sentence of the original promised *"the surface it removes is
  reported"*, and r10 carried that promise into the new case without saying
  what it meant there. §4.6's quantified exclusion report is defined for
  assertions only. Rather than promise a report that does not exist, the
  clause now states what each case actually produces.

  The asymmetry is deliberate and worth one line: an assertion is a claim
  *about* ownership, made against the analysis, so it must be auditable in
  aggregate — how much surface did this claim remove? A target is the analysis
  scope itself, and its per-module `decided_by: target` already answers the
  only question available, since there is no "surface it removed" independent
  of what the user asked to analyse.

  Whether a target should *also* carry a quantified report is a real question
  and is deliberately not decided here: it would be new output, not a
  ratification, and this ADR's scope is the matched set.

  This ratifies behaviour the tool already has for `corp.example/...`; it is
  listed because it changes §16's text, not because it changes the code.
- **§8** — the field, its derivation, order and identity.
- **§2.4** — the closure is seeded by the matched packages, named.
- **§9** — add `Match` **and `DepOnly`** to the fields `go list -deps -json`
  supplies; rule 3 makes both load-bearing, and today the list names neither.
  State the minimum toolchain whose `go list -json` emits `Match` once the CI
  matrix (below) establishes it.
- **§9.1.1** — the matched set is computed at the zero-match step and consumed
  by the two that follow. The normative order also gains rule 1's **stage 2**,
  inserted after the raw records are read and *before* the zero-match check:
  both fire for a spelling like `all\`, and whichever runs first supplies the
  diagnostic. Stage 2's diagnostic is the true one, so running it second would
  waste that diagnostic — not stage 2, whose protection does not depend on
  where in the order it sits. This is an edit to §9.1.1's sequence, not
  only to its prose.
- **§4.3.1** — the matched set becomes the single source for *which modules own
  a matched package*. The per-pattern zero-match rule also lives here: the
  sentence *"if the pattern matches no package, analysis fails with a
  diagnostic"* is in §4.3.1 under **Targets outside any workspace module**, not
  in §4.3. Reading it as a general per-pattern rule extends a sentence written
  for another case; rule 5 makes that extension explicit rather than implying
  the spec already says it. Separately, §4.3.1's spanning example is spelled
  `./...`, which does not resolve from a pure workspace root on this toolchain
  (measured); the example should be respelled — explicit member patterns, or a
  single import-path wildcard (measured: `example.com/...` from a member
  directory matches `app/a`, `app/b` and `sib/s`).
- **§4.6** — discovery derives its candidates from the same set. **And the
  same qualification principle 8 needs, this section needs too.** Its third
  rule says a configuration pattern "*is the only way a versioned module leaves
  the external surface — no heuristic may do it*", which is principle 8's claim
  in different words. Whatever reading makes principle 8 contradict principle 9
  makes this sentence contradict §4.3's `target > version` ordering, already
  accepted through ADR-0002. Qualifying principle 8 alone would leave the spec
  self-contradictory at a second site, so the same edit adds "*or an anchored
  target that names it*" here. The trailing "no heuristic may do it" is
  untouched and is the part both sentences are really defending.
- **§10.2** — seeds per mode, and that `matched_packages` is not projected
  under `only`.
- **§10.3** — emitted at variant identity, exempt from reporting-boundary
  aggregation.
- **§11** — **21** new fixture rows; none exists today, and §11 says
  fixture semantics are part of the specification.

## Required fixtures

1. **matched-vs-depended** — two packages in one module, one matched, one only
   a dependency.
2. **multi-pattern** — two patterns into different modules; union, deduplicated,
   ordered.
3. **overlapping-patterns** — intersecting resolutions appear once.
4. **test-aware seeds** — the workspace counterexample, listed exhaustively:

   | node | `Match` | `ForTest` | `DepOnly` | seed |
   |---|---|---|---|---|
   | `app/a` | set | — | false | yes, clause 1 |
   | `app/a [a.test]` | set | `app/a` | false | yes, clause 1 |
   | `app/b [a.test]` | — | `app/a` | **true** | **no** |
   | `sib/s [a.test]` | — | `app/a` | **true** | **no**, other module |
   | `app/a_test [a.test]` | — | `app/a` | false | yes, clause 2 |
   | `app/a.test` | — | — | false | **no**, rule 4 |

   With the assertion that follows: `example.com/sib` stays `local`, and its
   `decided_by` is not `target`.
5. **`all` is rejected** — on `testdata/versioned`, `depmag all` exits 2. The
   assertion that matters is not the exit code but the counterfactual: with the
   rule removed, the same fixture reports `2 first-party, 0 external`.
5a. **Clean-equivalent spellings are rejected** — on the same fixture,
   `depmag all/`, `depmag all/.`, `depmag all///` and `depmag x/../all` each
   exit 2 identically to `depmag all`, **and with the reserved-name
   diagnostic**, which is what distinguishes stage 1 from a later refusal.
   This is the fixture r7 lacked.

   Its counterfactual is rule 1 removed **entirely**, as in fixture 5: then
   all four report `2 first-party, 0 external`, measured — `go list -json
   all/` returns three packages with `Match=["all"]`. r9 stated the
   counterfactual as "with the cleaning removed", which is false for the
   specified system: without stage-1 cleaning, `all/` still reaches stage 2,
   which sees `Match=["all"]` and refuses. That version described today's
   binary, which implements neither rule 5 nor stage 2 — the same error this
   ADR corrected one fixture below, left standing here until r11.

   Paired with
   the boundary that must keep working: `depmag ./x/../all` is *not* rejected
   by rule 1, because it cleans to the path `./all`; it fails **rule 5's** way,
   on a pattern resolving to nothing, with that pattern named in the
   diagnostic.
5b. **Clean-equivalence covers every reserved name** — `std/`, `cmd/`, `tool/`
   and `work/` each exit 2. A fixture pinning only `all/` would pass against an
   implementation that special-cased one name.

   **Assert the reserved-name diagnostic, not the exit code** — most rows
   otherwise pass for the wrong reason. Measured, under an implementation that
   special-cases `all` alone: `std/` still exits 2, but via rule 8, since no
   module owns a standard-library package; `tool/` still exits 2, but via rule
   5, since with no `tool` directive it matches nothing. Both rows pass on the
   exit code while the rule they exist to pin is unimplemented.

   The `work/` row is the exception and needs no separate fixture: measured,
   `go list work` and `go list work/` each return **three** packages on
   `versioned`, the version-resolved pair included — `work` is `all`-equivalent
   in vendor mode, as the Context section shows. So under the same `all`-only
   implementation `work/` collapses and exits **0**, and even the exit code
   discriminates. r11 claimed this row required the workspace fixture of 7
   because `work` did not resolve on `versioned`; that was false, and is
   corrected here.
5c. **Backslash forms are rejected, with the reserved-name diagnostic.**
   `depmag 'all\'`, `depmag 'x\..\all'` and `depmag 'std\'` each exit 2.
   Measured on darwin, not only Windows: Go's `CleanPatterns` rewrites `\` to
   `/` in every non-absolute pattern on every platform, and `path.Clean`
   leaves all three byte-identical — so stage 1 does not catch them, and is
   not required to. (`x\..\...` *is* caught by stage 1, whose cleaned first
   element contains `...`; it belongs to 5d, not here.)

   **The assertion is the diagnostic, not the exit code.** Exit 2 alone does
   not pin stage 2: without it, rule 5 also exits 2, because no record carries
   `all\` in its `Match`. The fixture must assert that the diagnostic names
   the pattern as a **reserved name**, not as an unresolved pattern — the
   latter being factually false, the pattern having matched three packages.
   An implementation without stage 2 passes an exit-code assertion and fails
   this one.

   r9 stated the counterfactual as "with stage 2 removed, `all\` reports 2
   first-party, 0 external". That describes *today's binary*, which implements
   neither rule 5 nor rule 6, and not the specified system minus stage 2. The
   collapse counterfactual belongs to fixtures 5, 5a and 5b, where it is true.
5d. **Clean-equivalent *wildcard* spellings are rejected** — `x/../...`,
   `.../`, `.../.` and `...///` each exit 2. Measured, each resolves as bare
   `...`. Fixtures 5, 5a, 5b, 8, 8a and 9 are all satisfied by an
   implementation that compares reserved names on the cleaned form but applies
   the *anchor* test to the typed form; that implementation accepts `x/../...`
   and scans the entire load. This fixture is what distinguishes them.
6. **`tool` is rejected** — a module with a `tool` directive; `depmag tool`
   exits 2, and with the rule removed the tool module reports
   `first-party | decided_by: target`. Paired with the case that must keep
   working: `depmag corp.example/...` on `versioned` is accepted, because the
   user named the module. A fixture asserting only the rejections would pass
   against a rule that refuses every non-`./` pattern.
7. **`work` is rejected** — a workspace with a member outside the analysis
   root; `depmag work` exits 2. Counterfactual with the rule removed: every
   member, the outside one included, reports
   `first-party | decided_by: target`. Paired with the spelling that must keep
   working: explicit member patterns from a member directory
   (`depmag ./... ../sib/...`) produce exactly the named modules first-party.
8. **reserved names never valid** — `std`, `cmd` and `main` each exit 2 as
   written, the diagnostic naming the pattern as reserved rather than as
   matching nothing; `std` and `cmd` each also among several patterns, where
   today the invocation succeeds (measured), so the mixed case is pinned.
8a. **every rejected spelling is rejected in mixed position** — `all`, `tool`,
   `work`, `...`, `...auth`, one Clean-equivalent form **and one backslash
   form** each beside a valid pattern (`depmag all ./internal/model`, and so
   on) exit 2.

   **The every-entry requirement needs a specific shape, and r10's was wrong.**
   r10 used `depmag ./... 'all\'`, which does not discriminate: measured, the
   main-module record carries `["./...","all"]` but both corp records carry
   `["all"]`, reserved value **first**, so an implementation testing only the
   first entry refuses and passes. The discriminating shape requires every
   record matched by the reserved pattern to be co-matched by an *earlier*
   valid pattern:

```text
$ go list -json ./vendor/... ./... 'all\'
    corp.example/auth       Match=["./vendor/...","all"]
    corp.example/auth/jwt   Match=["./vendor/...","all"]
    example.com/vend/cmd/v  Match=["./...","all"]

$ go list -json 'all\' ./vendor/... ./...
    corp.example/auth       Match=["all","./vendor/..."]
    corp.example/auth/jwt   Match=["all","./vendor/..."]
    example.com/vend/cmd/v  Match=["all","./..."]
```

   Measured, merge order follows argument order, so **both rows are required**
   and neither alone pins "every entry": the first puts the reserved value last
   on every record and catches an implementation testing only `Match[0]`; the
   second puts it first and catches one testing only the last entry. Both
   invocations must exit 2. r7 pinned the
   mixed case for `std` and `cmd` only, so by rule 7's own standard an
   implementation rejecting the others *only* as the sole pattern passed every
   required fixture. The rejection is a property of the argument list, and the
   fixtures must cover the list, not just the singleton.
8b. **`./vendor/...` is accepted** — on `versioned`, `depmag ./vendor/...`
   exits 0 and reports the vendored modules `first-party | decided_by:
   target`, with the external surface empty. The Decision devotes a section to
   this and nothing pinned it: an implementation special-casing the vendor
   directory as "the external surface by another name" and refusing it passed
   every other fixture while contradicting a decided behaviour. Paired with
   the bare form, which must fail differently: `depmag vendor/...` exits 2 as
   **rule 5's** unresolved pattern — measured, Go's wildcards skip vendor
   trees, so it matches nothing — and not as a rule 1 rejection, since its
   first element is the literal `vendor` and it is anchored.
9. **unanchored wildcard is rejected** — `depmag ...` exits 2; counterfactual
   with the rule removed: `testdata/versioned` reports
   `2 first-party, 0 external`. The leading-wildcard form `...auth` is also
   rejected — measured, it matches a GOROOT-internal package and the versioned
   dependency in one stroke.
10. **file argument is rejected on the anchor** — `depmag ./cmd/depmag/main.go`
    exits 2 with a diagnostic naming `command-line-arguments` and the missing
    module — not *matches no package*, which is factually false today
    (measured: the pattern matched one package).
11. **pattern normalisation** — `./a/`, `.//a`, `./b/../a`, `./a/.` and
    `./a///` all resolve, and none is reported as an unresolved pattern. Pins
    the Clean-equivalence rule 6 declares; a future divergence surfaces as a
    test failure, not a user-facing false error.
    **Including the `.` special case**, which r7 claimed this fixture pinned
    and did not: measured, `./` and `.//` and `./.` each yield `Match=["."]`,
    the leading `./` dropped, while `./a/` yields `["./a"]`, the prefix kept.
    `.` is the only form exercising the exception in rule 6's mirror, so an
    implementation omitting it passes every other form here and emits a false
    unresolved-pattern error on `depmag ./`.
12. **partial zero-match** — two patterns, one resolving to an existing
    directory holding no package; analysis fails naming that pattern, rather
    than reporting both patterns as the target.
13. **stdlib-only target** — written against today's grammar, `depmag fmt`, not
    `depmag surface fmt`: there are no subcommands yet, so `surface` would parse
    as a pattern and the fixture would pass for the wrong reason. Gate the
    subcommand spelling on §6.1 landing.
14. **`only` does not project the matched set** — under `--tests=only`,
    `matched_packages` contains a runtime-matched package that projection to
    `P_test_only` would remove. Membership is asserted, not a count: an
    implementation that projects passes every other fixture here.
15. **variant identity survives emission** — canonical JSON carries `p` and
    `p [p.test]` as distinct `matched_packages` entries; an implementation that
    aggregates them per §10.3's reporting rule passes every other fixture
    here.

The reentry fixture of §2.5 is not required here: it discriminates the
*frontier*, which is the next milestone.

## Implementation notes

`Match` does not exist in `internal/gotool.RawPackage` today. Of the three
signals rule 3 makes load-bearing it carries `DepOnly` and `ForTest` only —
the struct has other fields, `ImportPath`, `Standard` and `Imports` among
them. Adding `Match` is part of this change.

The rule has **two stages**, and r9 described their division of labour wrongly.
What each actually buys, stated exactly:

*Stage 1, pre-invocation — an optimisation.* Clean the pattern, compare
against the reserved names, apply the anchor test to the cleaned form. This
rejects `all`, `all/`, `x/../all` and the ordinary wildcard spellings without
paying for a resolution. It is permitted to be incomplete: it does not see
backslash forms, and it will not see whatever the next toolchain normalises
that this one does not.

*Stage 2, post-resolution — the truthful diagnostic.* Resolve, then compare
**every entry** of every record's `Match` against the reserved names and apply
the anchor test to each. Merged arrays put the reserved value in non-first
position — measured, `depmag ./... 'all\'` yields `Match=["./...","all"]` on
the main-module record — so testing only the first entry misses it. On any
rejection, discard the records and exit 2 **without building the matched set**.

**Stage 2 is the guarantee. Stage 1 and rule 5 are defence in depth.** This
sentence has now been written three ways across r9, r10 and r11, so the
argument for it is given rather than asserted.

*Stage 2's argument is unconditional.* A collapse means the matched set was
seeded from records that a reserved or unanchored pattern matched. Those
records exist, and each carries that pattern's canonical form in `Match`,
because `Match` is what the toolchain matched them by. Stage 2 scans every
entry of every record. So a collapse implies stage 2 fires, which implies no
collapse. Nothing in this argument mentions the mirror, the cleaned form, or
any spelling — which is exactly why it survives a normalisation this project
cannot see.

*Stage 1 and rule 5 also happen to cover every case measured today,* and r10
was right that they do. If the mirror agrees with the canonical form, stage 1
tested that value; if it disagrees, no record carries the mirrored pattern and
rule 5 exits 2. Measured, the only divergent class is backslash spellings,
whose mirrored forms retain a `\` that no non-absolute canonical form can
contain, so the two always disagree in the safe direction.

*But that is a coincidence of this toolchain, not a theorem,* and r10 stated
it as one. The second branch needs a premise it never gave: rule 5 is
satisfied for a pattern `P1` whenever `mirror(P1)` equals the canonical form
of some *other* pattern in the same invocation that matched something. Today
no such coincidence exists, because canonical forms cannot contain
backslashes. Under the next toolchain's normalisation, that is precisely as
unverifiable as the mirror itself — and the dichotomy was being deployed
against exactly that case. So the belt is real and useful, and it is not the
guarantee.

Stage 2 also gives the **true diagnostic**, which the other two cannot.
Without it `depmag 'all\'` exits 2 saying *unresolved pattern*, which is false
— the pattern matched three packages. Rule 8's own standard is that a
diagnostic must not be factually false, and the file-argument fixture exists
for that reason alone.

An implementation may not skip stage 2 on the grounds that stage 1 passed. It
would rest the no-collapse property on a premise about a toolchain internal,
and it would lie about why it refused.

Within stage 1, order matters: clean, then compare, then anchor. Comparing
before cleaning admits `all/` and `x/../all`. Anchoring before cleaning admits
`x/../...`, whose typed first element is the literal `x` but whose cleaned
form is the unanchored `...` — measured, `x/../...` resolves as bare `...`,
580 packages, the full scan. (r8 gave `x/../all` as this counterexample, which
was wrong: with the comparison on the cleaned form, `x/../all` cleans to `all`
and is rejected by the comparison wherever the anchor test runs.)

**Stage 2 runs immediately after the raw records are read and before the
zero-match check of §9.1.1.** The order is not cosmetic: for `all\` both stage
2 and rule 5 fire, and whichever runs first supplies the diagnostic. Stage 2
first yields *reserved name*, which is true; rule 5 first yields *unresolved
pattern*, which is false. Running stage 2 second would waste that true
diagnostic; it would not waste stage 2's protection, which holds wherever in
the order it runs.

One boundary, measured and stated rather than left implicit. A reserved name
that matches **no** packages produces a warning, exit 0, and *zero records*
from `go list` — measured for `all` and `work` in a module with no packages,
and for `tool` with no `tool` directive. With zero records there are no `Match`
values, so stage 2 never sees such a pattern.

Those three examples never reach that boundary in the specified system: stage 1
rejects a bare reserved name pre-invocation, with the reserved-name diagnostic,
and `go list` is never run. The boundary is reached only by a spelling stage 1
misses whose canonical form also matches nothing — `all\` in an empty module,
or a future unlisted meta-name — and there rule 5 rejects it as unresolved.

Either way it is safe, because there are no records to seed a matched set with.
But the claim that stage 2 sees every rejected spelling is false and is not
made.

**Toolchain floor.** The minimum Go version whose `go list -json` emits
`Match` is not established: only go1.26.3 was available offline to this
review. The failure direction is safe — with `Match` absent every pattern is
reported unresolved and the tool exits 2, a total outage rather than a wrong
result — but the floor must be measured and stated in §9. A CI matrix over the
supported minors must check: (a) `Match` emitted for path, import-path and
file patterns; (b) `depmag work` and `depmag tool` exit 2 identically on
toolchains where those patterns do not resolve — the pre-invocation check
makes this version-independent by design, pin it anyway; (c) the fixture-11
normalisation forms; (d) that `go list ./...` from a pure workspace root still
fails, without hard-coding the current error text — if a future Go lifts that
limitation, Alternative D's pricing argument and the §4.3.1 respell both
shift; (e) that the reserved-name list in `go help packages` is unchanged
across the supported minors, failing when it changes, since that is the
toolchain's own declaration rather than a spelling we guessed; and (f) that
`Match` still reports the canonical form for the backslash and Clean-equivalent
spellings of fixtures 5a–5d, because stage 2's guarantee rests on it.

**Two pre-existing defects are scoped out of this ADR and are recorded in
`docs/implementation/DEFECTS.md` as D1 and D2.** r7 said each was "filed
separately"; review established that no such filing existed anywhere — not in
`PENDING-DECISIONS.md`, not in `docs/`, not in git notes. Scoping a defect out
on the strength of a filing that does not exist is how a defect is lost, so
the filing was made before this revision, and both were reproduced first:

1. **D1 — absolute-path pattern reaches the canonical `target` field**,
   against §9.4 and the no-machine-local-path verification criterion. Measured:
   `depmag --json <abs>/internal/model` emits the absolute pattern verbatim in
   `target`. This ADR neither creates nor widens it — `matched_packages`
   carries import paths only, and `Match` reports absolute patterns in cleaned
   form — measured, `<abs>/x/../cmd/...` yields `Match=["<abs>/cmd/..."]`, not
   the typed string, correcting r9's claim that they are echoed verbatim —
   so rule 5's comparison is unaffected.
2. **D2 — the tool cannot run from a pure workspace root**: `go mod edit
   -json` requires a `go.mod`, and `(*gotool.Runner).Directives` invokes it
   unconditionally (`internal/gotool/gotool.go`, `Directives`). This shapes Alternative
   D's pricing argument and the §4.3.1 respell, both of which assume the
   workspace root is not a usable working directory today.

Neither is in scope to fix here.

The raw records are read **once**, at the acquisition step §9.1.1 fixes —
before canonicalisation drops `Module.Dir` — and produce the matched packages,
their per-pattern provenance, and the modules owning them. r1 said the
derivation belongs in `build` "and nowhere else"; that was wrong, because
`matchedModules` already reads raw records at the earlier step.

Tests must assert against a graph `go list` actually produced. A hand-built
`Input` cannot exercise the `Match` / `ForTest` / `DepOnly` interaction, and it
is exactly where r2's error survived review.

## Acceptance

Accepted 2026-09-04 by explicit owner approval, together with the
corresponding normative update to `spec/depmag_spec.md` in the same change.

**Post-acceptance correction, 2026-09-04.** Rule 7 named the wrong pair when
illustrating the two seed clauses, and §8 carried the error. Corrected at both
sites; see the note under rule 7. Prose only — no rule, set or fixture changes,
and the semantics accepted above are unaltered.

Two pre-existing defects remain scoped out and filed: **D1** (absolute-path
pattern reaching the canonical `target` field) and **D2** (the tool cannot run
from a pure workspace root). Acceptance of this ADR does not close either.

The CI matrix items (a)–(f) in Implementation notes, and the toolchain floor
they establish for §9, are follow-on work and are not satisfied by this
acceptance.

**Annotation: D17's `TARGET`-only scope.** Two passages above state the
rejected-spelling rule over "the argument list": in the Decision, "Rejecting
the name wherever it appears in the argument list closes the mixed case
too", and under required fixture 8a, "The rejection is a property of the
argument list". They are kept as written. Read literally, the argument list
of `impact` and `who` also contains the subject. The owner's D17 decision
(`docs/implementation/DEFECTS.md`, D17) applies the rule to `TARGET` pattern
positions only, excluding the subject of `impact` or `who`, as §2.1 and §6.1
now state. This annotation does not claim that the passages always meant
that scope. No rule, set or fixture of this ADR changes.

## Amendment — a member outside the analysis root

Its sentences at lines 260–261 and 899–900 said that no path pattern can express a workspace member
outside the analysis root: "The member outside the analysis root is
enrolled too, which no path pattern can even express." and "A member
outside the analysis root is enrolled silently, which no accepted pattern
can express." Neither holds: measured with a binary built from `33c0533`,
`surface ../wsout/lib` from a workspace using `../wsout/lib` exits 0 and
records `./../wsout/lib` (`PENDING-DECISIONS.md`, O8's measurements), and
under ADR-0011 such a pattern is recorded by its label. They now say that a
path pattern names the member only by climbing out of the analysis root;
the rejections they support keep the rest of their grounds. Each was
replaced on its own lines, and the mark added to line 6, so that no line of
this record moves.

## Amended by ADR-0013

2026-12-18.

ADR-0013 amends this record. A filesystem-path pattern outside the
analysis root is recorded by its label unless the run stops as §9.4
says. An anchored `...` pattern, `./...` included, stays a valid target
by its spelling. After resolution the cache stop can end a run that
types one, on the conditions stated in §9.4 alone: such a pattern can
enrol a downloaded dependency without the enrolment being visible in
it, as `./vendor/...` makes it visible. This record's conclusion on `./vendor/...` stands: the
cache stop has an exception in vendor mode, stated in §9.4 with its
conditions. A pattern that starts at the cache, as `./modcache/...`, is
not ended by that stop and is a valid target with `./vendor/...`'s
consequence. Rule 1's list of what is refused is §2.1's list as ADR-0013
rewrites it.

## Amended by ADR-0016

Rule 8 says that a no-module package among the matched packages "contributes
no external surface". It is read of the package itself: it is not third-party
surface and is no direct root. It is a target root, so an external package
reached from it is in the target's surface, and is ownerless where no direct
root owns it. As accepted, the sentence rested on the standard library
reaching no external package, which an `-overlay` in `GOFLAGS` can make false.
The rest of rule 8 is unchanged.
