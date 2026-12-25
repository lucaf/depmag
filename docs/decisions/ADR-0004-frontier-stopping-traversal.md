# ADR-0004 — Frontier-stopping traversal, and the guard the §3.4 identity actually needs

**Status:** Accepted; **Amended:** 2026-12-25 by ADR-0016 (the section "Amended by ADR-0016")
**Date:** 2026-09-06

Drafted by an agent. `Proposed` is the only status an agent may assign; only
the owner accepts (`GOVERNANCE.md`, *Authority*). Nothing below is normative
until it is accepted and `spec/depmag_spec.md` is updated in the same change.

Carries **D7**, **D8** and **D9** from `docs/implementation/DEFECTS.md`.

## Decision question

Five questions that cannot be answered separately, because each one's answer
changes whether the others are sound:

- **(a)** When the walk that computes `R_X` re-enters `F0`, what does it do?
- **(b)** Does §4.8's `Reachable( ⋃_{Y ≠ X} E_Y )` use that same rule, or plain
  graph reachability as §3.2 uses the word?
- **(c)** What must be true before the §3.4 target-level identity is checked?
- **(d)** What is §3.2's "target roots", and what is its relation to `F0`'s
  seeds?
- **(e)** What replaces §3.4's first-crossing proof, which is false?

They are one decision because (c)'s guard is sufficient only under (a)+(b)
together — each weaker combination has a counterexample, given below — and
because (c)'s proof needs (d) and is the proof (e) installs. Deciding (a) alone
leaves the identity broken through (b); deciding (a) and (b) without (c) leaves
it broken through an unresolved `local` boundary; and (e)'s replacement proof
does not close unless (d) is stated.

## Context

`F0`, the first-party closure, is implemented (§13.1 step 5, MILESTONE-0004).
Steps 6 (owner sets, completeness, retained-by-root vs retained-via-local),
7 (entry-edge direct roots) and 8 (edge-removal impact and the partition
assertion) are not. Step 7 is unaffected by everything here — entry edges are
a closed formula over `F0` (§2.6) — but **steps 6 and 8 are blocked**, because
both are defined on `R_X` and §3.4 does not say what `R_X`'s walk does when it
re-enters `F0`.

§3.4 also supports its disjointness theorem with a proof whose premise is false
on a legal graph (D7), states an identity that fails while §4.8 says it should
be checked (D8), and rests on a term §3.2 uses and never defines (D9).

The theorem itself survives. The proof, the identity's guard, and one
definition do not.

### Facts versus policy

| | |
|---|---|
| **Fact, measured** | the `testdata/reentry` graph, from the `go list` command below |
| **Fact, derived** | every `R_X`, `L_X`, `S_X` and identity figure in this document, computed by hand from §2.4, §2.6, §3.2, §3.4 and §4.8 |
| **Fact, provable** | Propositions 1–4 below |
| **Policy** | which of the three readings of `R_X` the product adopts, and therefore what `REACH` means to a user |

Only the last row is a decision. The rest constrains it.

## Minimal counterexample or motivating case

### The measured graph

Reproducible from a clean checkout:

```text
$ cd internal/collect/testdata/reentry
$ go list -deps -f '{{if not .Standard}}{{.ImportPath}} -> {{join .Imports " "}}{{end}}' ./cmd/direct
corp.example/z ->
corp.example/y -> corp.example/z
example.com/re/f -> corp.example/y
corp.example/x -> example.com/re/f
example.com/re/cmd/direct -> corp.example/x example.com/re/f

$ go list -deps -f '{{if not .Standard}}{{.ImportPath}} -> {{join .Imports " "}}{{end}}' ./cmd/reentry
corp.example/z ->
corp.example/y -> corp.example/z
example.com/re/f -> corp.example/y
corp.example/x -> example.com/re/f
example.com/re/cmd/reentry -> corp.example/x
```

`example.com/re/{cmd/direct, cmd/reentry, f}` are first-party;
`corp.example/{x,y,z}` are external, one module each. The two targets share
the chain `x → f → y → z` and differ by one edge, and that one edge changes
`F0`:

| target | `F0` | entry edges (§2.6) | direct roots (§2.5) |
|---|---|---|---|
| `./cmd/direct` | `{cmd/direct, f}` | `cmd/direct → x`, `f → y` | `corp.example/x`, `corp.example/y` |
| `./cmd/reentry` | `{cmd/reentry}` | `cmd/reentry → x` | `corp.example/x` |

The `F0` column of both rows is pinned by
`TestFirstPartyClosureStopsAtExternalEvenWhenItReenters` in
`internal/collect/firstparty_test.go`. The entry-edge and direct-root columns
are derived here by hand from §2.6 and §2.5: step 7 is unbuilt, so no test
pins them.

### Why the current text is wrong here

Under `./cmd/direct` the path `cmd/direct → x → f → y` leaves `F0` at `x`,
**re-enters at `f`** — which is in `F0` because of the wholly separate edge
`cmd/direct → f`, not because of this path — and leaves again at `y`. Two
crossings. §3.4's sentence *"Later re-entries into first-party code do not
produce further entry edges, because the re-entered packages are not in `F0`"*
is false on this graph: `f ∈ F0`, so by §2.6's formula `f → y` **is** an entry
edge and `corp.example/y` **is** a direct root.

That sentence is false supporting prose inside a proof, not a rule in conflict
with §2.6. §2.6's definition is closed and nothing downstream consumes the
sentence, so an implementer following the authority order already gets the
right answer; the repair is to delete the sentence and fix the proof, not to
touch §2.6. This ADR does not reopen §2.5 or §2.6.

### The three readings, and where they separate

| walk from an entry edge's head | on reaching a package in `F0` | on reaching a first-party package outside `F0` |
|---|---|---|
| **plain reachability** | continues | continues |
| **frontier-stopping** (this ADR) | stops | continues |
| **stop at any first-party package** | stops | stops |

`./cmd/direct` separates the first from the other two. `./cmd/reentry`
separates the third from the first two: there `f` is first-party and outside
`F0`, so the frontier-stopping walk continues through it to `y` and `z`, while
the third reading halts at `f`.

## Decision

### Rule 1 — `R_X` stops on re-entry into `F0`

`R_X` is computed by a walk that begins at the heads of `X`'s entry edges and
**does not expand any package in `F0`**. A package of `F0` reached by the walk
is not added to `R_X` — it is not external — and its imports are not followed.
Packages outside `F0` are expanded normally, whatever their ownership class.

`R_X` remains the set of **external** packages that walk reaches.

The rule is about `F0` membership, not about first-party-ness: a first-party
package outside `F0` is walked through, exactly as a `local` one is. Rule 1
answers (a).

### Rule 2 — §4.8's `Reachable( ⋃_{Y ≠ X} E_Y )` is the same walk

`S_X^root` is computed with the walk of rule 1, not with plain graph
reachability, so that

```text
S_X^root = S_X ∩ ( ⋃_{Y ≠ X} R_Y )
```

holds by construction. This is stated as its own rule rather than left to
follow from rule 1, because §3.2 uses the word `Reachable` for plain graph
reachability and a reader is entitled to carry that meaning into §4.8. The
mixed reading — rule 1 without rule 2 — is the natural one and it is wrong;
Alternative B shows the graph on which it fails. Rule 2 answers (b).

### Rule 3 — the §3.4 identity is guarded on completeness **and** on every `S_X^local` being empty

```text
The identity is checked only when
     ownership_complete is true
 AND S_X^local = ∅ for every direct root X
```

Both conditions are evaluated under rules 1 and 2. When either fails, the
identity is not asserted and `surface` reports the condition, exactly as §4.8
already requires it to report incomplete attribution.

`ownership_complete` alone is **not** sufficient: D8's graph satisfies it and
fails the identity. The two conditions stay distinct facts with distinct
reports — §4.8's existing rule that `S_X^local` is reported wherever it is
non-empty, independently of `ownership_complete`, is unchanged. Rule 3
answers (c).

Rule 3 deliberately does **not** change §14.4's corpus-admission condition,
which stays `ownership_complete == true`. A D8-shaped target is therefore
admitted to the corpus with its §3.4 identity unchecked. That is consistent
rather than contradictory — §14.1 already treats local retention as its own
statistic — but it is a consequence worth stating: admission and the identity
now have different conditions, where before they had the same one. Whether
§14.4 should adopt rule 3's second clause is a corpus-protocol question, not
a graph-semantics one, and is left open here.

### Rule 4 — "target roots" is the target's matched packages

§3.2's `Reachable(target roots, G)` takes the target's **matched packages**
(§2.4, §8, ADR-0003) — the same set that seeds `F0`. Consequently `F0`'s seeds
are a subset of the target roots, which the disjointness argument needs and no
section currently states.

The two sets are in fact equal as sets of patterns-matched packages, but the
normative statement is the **subset** relation, because §2.4 admits a seed to
`F0` only if it is itself first-party (ADR-0003 rule 8: a moduleless matched
package such as `fmt` is a target root and is not in `F0`). Stating equality
would be false for exactly that case. Rule 4 answers (d).

### Rule 5 — the first-crossing proof is deleted and replaced

§3.4's blockquote is replaced by the last-crossing argument (Proposition 1),
and the sentence *"Later re-entries into first-party code do not produce
further entry edges…"* is deleted rather than reworded. Its content is false
and nothing depends on it. Rule 5 answers (e).

## Why rules 1–4 are sufficient

Notation: `T` = target roots (rule 4); `F0` per §2.4; `E_X` per §2.6;
`before = Reachable(T, G)`; `after_X = Reachable(T, G − E_X)`;
`L_X = (before − after_X)` restricted to external packages;
`R_X` per rule 1; `owners(p) = { X : p ∈ R_X }`; `S_X = R_X ∩ after_X`;
`S_X^root`, `S_X^local` per rule 2 and §4.8.

**Lemma 1.** No edge with both endpoints in `F0` is an entry edge. Both
endpoints of such an edge are first-party, so its head is not external, so it
fails §2.6's condition. Hence a walk that stays inside `F0` traverses no entry
edge.

**Lemma 2 (splice).** For any `u ∈ F0` there is a path from a matched package
to `u` using first-party → first-party edges only (§2.4's definition of `F0`).
By Lemma 1 that path contains no entry edge, so it survives the removal of any
`E_X`; by rule 4 its first vertex is a target root, so it is a path in
`Reachable(T, ·)`.

**Lemma 3 (last crossing).** Let `p` be external and `π` a path from a target
root to `p`. Such a `π` always has at least one edge whose tail is in `F0`:
its first vertex is a target root, and a target root that reaches an external
package at all is a matched package owning a module, hence owning a
*first-party* one — §4.3 defaults a target-owning module to first-party, and
its own transition table rejects asserting one external (exit 2), a rule
ADR-0002 decided and §4.3 now carries — hence a member of `F0` (§2.4). A matched package owning no module is stdlib or
`command-line-arguments` (ADR-0003 rule 8) and reaches no external package.
Let `(u → v)` be the **last** such edge. After it, `π` never visits `F0` again: `π` ends at an
external package, so a later visit to `F0` would require a later edge with its
tail in `F0`, contradicting the choice of `(u → v)`. So the suffix `v ⇝ p`
contains no entry edge and never enters `F0`. Two cases:

- `v` external. Then `(u → v) ∈ E_C` for `C = module(v)`, and splicing
  Lemma 2's prefix onto `(u → v) ⇝ p` gives a path from a matched package to
  `p` whose **only** entry edge is `(u → v)` and whose portion after `v` never
  enters `F0` — so that portion is exactly a walk of rule 1, and `p ∈ R_C`.
- `v` not external. Then `(u → v)` is not an entry edge, and the spliced path
  contains **no** entry edge at all.

**Proposition 1 (disjointness — replaces §3.4's proof).** For direct roots
`A ≠ B`, `L_A ∩ L_B = ∅`.

Suppose `p ∈ L_A ∩ L_B`. Then `p ∈ before`, so some path `π` from a target root
reaches it, and `π`'s first vertex is a matched package. Apply Lemma 3. If the
last crossing's head `v` is not external, the spliced path uses no entry edge
and survives cutting `E_A`, contradicting `p ∈ L_A`. Otherwise the spliced
path's only entry edge lies in `E_C`; if `C ≠ A` it survives cutting `E_A`,
again a contradiction, so `C = A`. The identical argument gives `C = B`. Since
`module(p)` is a function, the entry-edge sets of distinct roots are disjoint,
so `A = B`. ∎

This argument never mentions `R_X`, so it holds under all three readings.
Disjointness was never the thing at risk; only §3.4's stated proof of it was.

**Proposition 2 (`L_X ⊆ R_X`).** If `p ∈ L_A` then by Proposition 1's argument
`p`'s last crossing on every path is an edge of `E_A` with an external head, so
by Lemma 3's first case `p ∈ R_A`. ∎ — §3.4 asserts this property today, but
it holds only for `L_X` restricted to external packages, which the current
text leaves implicit and A2's restatement makes explicit. The restriction is
the whole of what it needs: given it, the property holds under rule 1 and
under plain reachability alike, and fails only under Alternative C. Rule 1 is
needed for the identity, not for this.

**Proposition 3 (two owners ⇒ never lost).** If `A ≠ B` are both in
`owners(p)` then `p ∉ L_A`.

`p ∈ R_B` means rule 1's walk from a head of `E_B` reaches `p` without
expanding any package of `F0`, so that walk's path never enters `F0` and
therefore contains no entry edge beyond `E_B`'s own. Prefix Lemma 2's
first-party-only path to `E_B`'s tail: the result is a path from a matched
package to `p` whose only entry edge lies in `E_B`, so it survives cutting
`E_A`. ∎

**This is the step that fails under plain reachability.** There, the walk from
`E_B`'s head may re-enter `F0` and leave it again through `E_A`, so the witness
path is not `E_A`-free and `p` can be in `R_B` *and* in `L_A` at once.
`testdata/reentry` under `./cmd/direct` is exactly that: `y ∈ R_x` and
`y ∈ L_y`.

**Proposition 4 (rule 3's guard is sufficient).** Assume, under rules 1 and 2,
that every reachable external package has a non-empty owner set and that
`S_X^local = ∅` for every direct root `X`. Then

```text
distinct external packages − Σ_X |L_X| = #{ p : |owners(p)| ≥ 2 }
```

By Proposition 1 the `L_X` are pairwise disjoint, so `Σ_X |L_X| = |⋃_X L_X|`.
Partition the reachable external packages by `|owners(p)|`; completeness empties
the class `|owners(p)| = 0`.

- `|owners(p)| ≥ 2` ⇒ `p ∉ ⋃ L_X`. For a root `X ∈ owners(p)` this is
  Proposition 3, applied with any second owner; for `X ∉ owners(p)` it is
  Proposition 2, since `p ∈ L_X` would put `X` in `owners(p)`.
- `owners(p) = {X}` ⇒ `p ∈ L_X`. Suppose not: then `p ∈ after_X`, and
  `p ∈ R_X`, so `p ∈ S_X`. Since `owners(p) = {X}`, `p ∉ R_Y` for every
  `Y ≠ X`, and by **rule 2** that set is precisely
  `Reachable( ⋃_{Y≠X} E_Y )`, so `p ∉ S_X^root` and `p ∈ S_X^local` —
  contradicting the hypothesis.
- `p ∈ L_X` ⇒ `owners(p) = {X}`. Proposition 2 gives `X ∈ owners(p)`;
  Proposition 3 excludes a second owner.

So `⋃_X L_X = { p : |owners(p)| = 1 }` exactly, and the count of external
packages splits as `|⋃ L_X| + #{|owners| ≥ 2}`. ∎

Rule 2 is load-bearing in the second bullet and nowhere else — which is why
dropping it breaks the guard while leaving every other property intact.

### A note on corroboration, kept separate from the evidence

While drafting, Propositions 1–4 were also checked mechanically against a
few hundred thousand randomly generated small graphs mixing first-party,
external and unresolved-`local` packages, cycles and multiple seeds. That
generator is a scratch script and is **not** in this repository, so the run is
not reproducible from it and is **not evidence for anything in this ADR**. It
is recorded only to say that the propositions were exercised before being
written down. Every figure in the sections above is either printed by the
`go list` command quoted at the top or derived by hand from the specification's
own definitions, per §7.5.

## Alternatives considered

### Alternative A — plain reachability throughout

`R_X` is plain graph reachability from `X`'s entry edges, re-entry included;
`Reachable` in §4.8 likewise. This is the literal reading of §3.4's current
words, and it is the reading `REACH` is easiest to explain under: *everything
your import of `X` can reach.*

**Rejected: it fails the identity in the exact state §4.8 says the identity is
checked in.** On `testdata/reentry` under `./cmd/direct`, computed by hand from
the graph above:

```text
R_x = {x, y, z}   L_x = {x}       S_x = {y, z}
R_y = {y, z}      L_y = {y, z}    S_y = ∅
owners(x) = {x}   owners(y) = owners(z) = {x, y}
```

`REACH = LOST + SHARED` balances on both rows (3 = 1 + 2, 2 = 2 + 0), and no
external package is ownerless, so `ownership_complete` is **true**. Yet

```text
3 distinct external packages − (1 + 2) = 0,  against 2 packages of cardinality ≥ 2
```

The identity fails. Rule 3's extra condition does not save it either: both
`S_x^local` and `S_y^local` are empty here, because `S_x = {y, z}` is reached
from the other root's entry edge `f → y` under any reading. So under
Alternative A the guard cannot be repaired by strengthening it — the defect is
in `R_X`, not in the guard.

A second reason, independent of arithmetic: under Alternative A `who y` would
report `corp.example/x` as an owner of `y`, while `impact corp.example/x` shows
`y` surviving that root's removal. Two commands, one graph, contradictory
answers.

### Alternative B — frontier-stopping `R_X`, plain `Reachable` in §4.8

Rule 1 without rule 2. This is the reading a careful implementer arrives at by
default, because §3.2 uses `Reachable` for plain graph reachability and §4.8
reuses the word without qualifying it. It is the sharpest of the three
rejections, because everything looks right until it does not.

**Rejected: the guard goes silent on a graph where the identity fails.**

```text
app -> f      app, f first-party; app is a matched package  =>  F0 = {app, f}
app -> a      a external, module A
app -> b      b external, module B
a   -> p      p external, module P
b   -> f      (external -> first-party: re-entry, and f IS in F0)
f   -> l      l local, ownership not established
l   -> p
```

Entry edges are `app → a` and `app → b`; `f → l` is not one, because `l` is not
external (§2.6). Direct roots: `A`, `B`. Under rule 1:

```text
R_A = {a, p}      R_B = {b}    (the walk from b halts at f ∈ F0)
L_A = {a}         L_B = {b}
owners(a) = {A}   owners(b) = {B}   owners(p) = {A}
```

Every external package has an owner, so `ownership_complete` is true. The
identity gives `3 − 2 = 1` against **0** packages of cardinality ≥ 2 — it
fails, because `p` survives cutting `E_A` through `app → f → l → p`, a path no
root controls.

Rule 3's condition is what should catch this, and under plain `Reachable` it
does not: `S_A = {p}`, and plain `Reachable(E_B) = {b, f, l, p}` contains `p`,
so `S_A^root = {p}` and `S_A^local = ∅`. The tool would report `p` as *retained
through another root* when the only surviving path to it leaves `F0` through
an unresolved `local` module — precisely the false label §4.8's `SHARED`
discussion exists to prevent.

Under rule 2 the same figures give `S_A^root = ∅` and `S_A^local = {p}`: the
guard fires, the identity is not asserted, and the local boundary is reported.
One word, two meanings, opposite outcomes.

### Alternative C — stop at any first-party package

`R_X`'s walk halts at every first-party package, not only at those in `F0`. It
is simpler to describe ("the walk never enters your own code") and needs no
reference to `F0` at all.

**Rejected: it invents ownerless packages that plainly have an owner.**
Distinguishable from rules 1–2 on the same fixture under `./cmd/reentry`, where
`F0 = {cmd/reentry}` and `f` is first-party but outside `F0`:

| | rules 1–2 | Alternative C |
|---|---|---|
| `R_x` | `{x, y, z}` (walks `x → f → y → z`) | `{x}` (halts at `f`) |
| `owners(y)`, `owners(z)` | `{x}` both | ∅ both |
| `ownership_complete` | true | false |

Alternative C reports `corp.example/y` and `corp.example/z` as ownerless on a
graph containing **no `local` module at all**, and would print §4.8's ownerless
gloss — *"every path to them leaves the first-party closure through a local
module, so no direct root owns them"* — over packages every path to which
leaves `F0` through the external root `corp.example/x`. The report would be
false in its own terms.

It is also wrong on the merits of the user's question: cutting
`cmd/reentry → x` does make `y` and `z` unreachable, so `x` does own them, and
a reading that cannot say so has lost the answer the tool exists to give.

Two further grounds, both internal to the specification. Alternative C breaks
`REACH = LOST + SHARED` on that same target — `REACH = |R_x| = 1` against
`LOST = 3` — which §3.4 requires to hold *always, by construction* and to be
asserted at runtime, and it breaks `L_X ⊆ R_X` with it. And §11.2's
frontier-root fixture states the expected answer for exactly this shape:
`who Z` gives `owners = { X }`, cardinality 1. Alternative C gives the empty
set.

Recorded here because D7's original table named only two readings, and a
decision taken against two of three is not taken on the record.

### Alternative D — leave §3.4's identity unguarded and drop it

Delete the identity rather than repair its guard: `REACH = LOST + SHARED` is
asserted per row (§3.4) and is unaffected by any of this, so the tool would
still have a runtime balance check.

**Rejected**, but recorded because it is the cheapest option and would close
D8 outright. The identity is the only statement that ties the per-root numbers
back to the target-level total, and §14.4 makes confirmatory corpus
observations conditional on `ownership_complete` — i.e. on attribution being
complete enough for exactly this kind of cross-check. Dropping it removes a
whole-result invariant to avoid stating a two-clause guard. The owner may still
prefer it; it is not this ADR's recommendation.

## Consequences

### Positive

- Steps 6 and 8 unblock; step 7 was never blocked and is unchanged.
- The disjointness theorem gains a proof that is true, and one that holds under
  every reading, so it does not have to be revisited if (a) is ever revisited.
- The identity gains a guard that is provably sufficient rather than
  plausibly so, and the two conditions map onto two things §4.8 already
  computes — no new quantity is introduced anywhere.
- `who` and `impact` cannot contradict each other on a re-entry graph.

### Negative / tradeoffs

- **`REACH` changes meaning**, and this is the real cost. Under rules 1–2,
  `REACH` for `corp.example/x` on `./cmd/direct` is 1, not 3: the surface
  reached by going back out through the project's own code is attributed to
  the root that actually crosses the frontier there. The number is smaller and
  the sentence explaining it is longer — *external packages this root reaches
  without re-entering the target's first-party closure* — and a gloss to that
  effect has to appear wherever the column is documented (§6.2, §7). The exact
  wording is not fixed here; see Specification impact. An earlier draft of this
  bullet said "without going back through your own code", which is Alternative
  C's criterion, not rule 1's: on `./cmd/reentry` the walk passes through the
  first-party package `f`, which is outside `F0`, and `REACH` is 3.
- Re-entry graphs are rare, so most users never see the difference and the
  longer explanation is paid on every screen for a case few hit.
- Rules 1 and 2 make `R_X` depend on `F0`, so a future change to `F0`'s seeding
  moves `R_X` too. §2.4 already says a widened `F0` moves the frontier; this
  extends that coupling to the reach numbers.
- Rule 3 adds a second way for the identity to go unchecked, so an
  implementation must report *which* condition failed or the diagnostic is
  useless.

### Compatibility / migration

None. Steps 6–8 are unbuilt, `F0` is not emitted (§8 gives it no emission
rule), and no released output contains `REACH`, `LOST`, `SHARED`,
`ownership_complete` or `ownerless_external_packages`. `F0` itself is
**identical** under all three readings — §2.4 defines it by first-party
reachability alone and names neither `R_X` nor entry edges — so MILESTONE-0004
needs no change whichever way this is decided.

## Specification impact

Accepting this ADR requires, in the same change:

- **§3.2** — define "target roots" (rule 4).
- **§3.4** — restate `R_X` (rule 1); replace the disjointness blockquote
  (rule 5, Proposition 1); replace the paragraph after the identity (rule 3).
- **§4.8** — qualify `Reachable` in the `S_X^root` definition (rule 2); replace
  the Rules bullet that gates the identity (rule 3).
- **§6.2 / §7** — the `REACH` column's gloss, wherever it is written, must say
  what rule 1 makes it mean. Not drafted here: those sections describe a
  surface table that does not exist yet, and writing its wording before step 10
  would be guessing.

The appendix gives verbatim replacement text for the first three. `spec/` is
read-only to an agent under `GOVERNANCE.md`; this ADR proposes the text and
does not apply it.

## Appendix — proposed replacement text

Each block quotes the current text exactly, then the proposed replacement.
Line references are to `spec/depmag_spec.md` at `f183ce4`.

### A1. §3.2 — target roots (rule 4)

Current (lines 363–373):

````text
```text
Let  G   = target package graph
     F0  = first-party closure of the target (§2.4)
     X   = direct root module

     E_X = { (f -> p) : f ∈ F0, p external, module(p) = X }

     before = Reachable(target roots, G)
     G'     = G with E_X removed
     after  = Reachable(target roots, G')
```
````

Proposed:

````text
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
````

### A2. §3.4 — the `R_X` definition (rule 1)

Current (lines 409–413):

````text
```text
R_X = external packages reachable from X's entry edges, before removal
L_X = before - after     (packages lost when X's entry edges are cut)
S_X = R_X ∩ after        (X's reachable surface that survives)
```
````

Proposed:

````text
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
````

Measured, on the fixture rather than in the proposed text, since the
specification cites no fixture: on `internal/collect/testdata/reentry` under
`./cmd/reentry`, cutting the sole entry edge `cmd/reentry -> x` disconnects
everything downstream, so `before - after` is `{x, f, y, z}` and contains the
first-party package `f`, against `R_X = {x, y, z}`. That is the row that does
not balance without the restriction, and it does not balance under any of the
three readings — which is why the restriction is attributed to itself and not
to rules 1 and 2.

`L_X ⊆ R_X` is likewise **not** what rules 1 and 2 buy. With the restriction it
holds under plain reachability too: if `p ∈ L_X` then every path to `p` uses an
edge of `E_X`, and the suffix of such a path after its last `E_X` edge is a
path from an entry-edge head to `p`, so `p ∈ R_X`. The only reading it fails
under is Alternative C, which halts at a first-party package outside `F0` and
so misses packages that are genuinely lost — on `./cmd/reentry`,
`L_x = {x, y, z}` against `R_x = {x}`.

### A3. §3.4 — the disjointness proof (rule 5, Proposition 1)

Current (lines 440–449):

````text
> Every path from the target to an external package crosses out of `F0`
> exactly once — at its *first* external edge. Later re-entries into
> first-party code do not produce further entry edges, because the re-entered
> packages are not in `F0`.
>
> Suppose `p ∈ L_A`. Then every path to `p` is severed by cutting `E_A`, so
> every path to `p` first-crosses into `A`. If also `p ∈ L_B` with `B ≠ A`,
> every path to `p` first-crosses into `B`. A path has exactly one first
> crossing, so no path to `p` can exist — contradicting `p` being reachable.
> Therefore `L_A ∩ L_B = ∅`.
````

Proposed:

````text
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
````

### A4. §3.4 — the paragraph after the identity (rule 3)

Current (lines 461–464):

````text
The identity assumes every external package is attributable to at least one
direct root. That assumption fails when an unresolved `local` module sits on
the frontier, which is why such cases are reported as incomplete rather than
counted (§4.8).
````

Proposed:

````text
The identity assumes two things, and §4.8 states both as the condition for
checking it. First, that every external package is attributable to at least
one direct root — `ownership_complete`. Second, that every package a root
retains is retained through another *root*, `S_X^local = ∅` for every `X`.
The second does not follow from the first: a package can have a root owner and
still survive that root's removal along a path through an unresolved `local`
module, in which case it is lost by no root, owned by one, and the two sides
of the identity differ by exactly the packages in that position. Both
conditions are computed from the owner sets `R_Y`, whose walk stops at `F0`
(§3.4), together with the post-removal reachability `S_X` is defined on; when
either fails the identity is not asserted and the condition is reported
(§4.8).
````

### A5. §4.8 — `S_X^root`'s `Reachable` (rule 2)

Current (lines 1162–1166):

````text
```text
S_X^root  = S_X ∩ Reachable( ⋃_{Y ≠ X} E_Y )     retained through another root
S_X^local = S_X \ S_X^root                        retained only via an
                                                   unresolved local boundary
```
````

Proposed:

````text
```text
S_X^root  = S_X ∩ ( ⋃_{Y ≠ X} R_Y )              retained through another root
S_X^local = S_X \ S_X^root                        retained only via an
                                                   unresolved local boundary
```

`S_X^root` is written on the owner sets rather than on a fresh reachability
computation deliberately. `Reachable( ⋃_{Y ≠ X} E_Y )` read as plain graph
reachability — the sense §3.2 uses — is not the same set: it follows paths
that re-enter `F0` and leave again elsewhere, so a package retained only
through an unresolved `local` boundary can appear inside it and be labelled
*retained through another root*, which is the false label this subsection
exists to prevent. `R_Y` stops at `F0` (§3.4), and that is the traversal
meant here.
````

### A6. §4.8 — the Rules bullet gating the identity (rule 3)

Current (line 1201):

````text
- the §3.4 identity is checked only when `ownership_complete` is true;
````

Proposed:

````text
- the §3.4 identity is checked only when `ownership_complete` is true **and**
  `S_X^local` is empty for every direct root `X`; when either condition fails
  the identity is not asserted, and the report states which one did;
````

## Required fixtures

**Specified, not built.** Nothing here can be built as a *pinning* test yet:
§13.1 steps 6, 7 and 8 do not exist, so no code computes `R_X`, `owners`,
`S_X^local` or the identity, and a fixture cannot assert a quantity nothing
produces. This section says what to build when those steps land, and says
plainly what a fixture added before then would and would not establish.

### F1 — the local-boundary identity failure (D8)

The shape, which is `localthrough`'s geometry plus one vendored external
module — with the `vendor/` directory at the **workspace root**, as `wsvendor`
already does, since that is the arrangement measured to work under a `go.work`
in this project:

```text
go.work                    use ./app, use ./tools
vendor/corp.example/e/e.go external, versioned, leaf
vendor/modules.txt

app/go.mod     module example.com/lb/app       (target: ./cmd/app)
  cmd/app/main.go   imports corp.example/e  AND  example.com/lb/tools

tools/go.mod   module example.com/lb/tools     (workspace member, `local` by
  lib.go          §4.3 — owns no matched package, carries no assertion)
  lib.go          imports corp.example/e
```

`F0 = {cmd/app}`: `tools` is `local` and stops traversal, `e` is external and
stops it. One entry edge, `cmd/app → e`; one direct root, `corp.example/e`.
The external package `e` is reachable both through that root and through
`cmd/app → tools → e`, which no root controls:

```text
before = {cmd/app, tools, e};  distinct external = {e} = 1
cut E_E = {cmd/app → e}  =>  after still contains e, via tools
L_E = ∅        R_E = {e}        owners(e) = {E}  =>  ownership_complete true
identity: 1 − 0 = 1  against 0 packages of cardinality ≥ 2 — fails
S_E = {e},  S_E^root = ∅ (no other root),  S_E^local = {e} — rule 3 fires
```

This is D8's failure with `x` and `e` collapsed into one package; the abstract
graph in D8 keeps them separate to show the root need not itself be the
shared package. Either instance exhibits the same defect, and the collapsed
one is the smaller fixture.

The essential requirement is that **the same external package be imported by
both `cmd/app` and the local member**. `localthrough` does not have that — its
local member imports back into the target's own module, not into external code
— which is why this cannot be an added target on the existing fixture.

**What it would pin, and when.** After step 8: that the identity is *not*
asserted on this graph, and that `S_E^local = {e}` is reported. After step 6
but before step 8: that `owners(e) = {E}` while `S_E^local` is non-empty,
which is the D8 condition itself. Today, before step 6: **nothing**. It would
be a legal-graph check only — evidence that the Go command accepts this shape
offline, and that `F0` is `{cmd/app}` — and its comment must say exactly that
rather than describing it as a test of D8. This project has repeatedly written
fixtures and comments that claimed more than their assertions pinned —
MILESTONE-0004's own follow-up 4 records a round of test renames made for that
reason, and this same change repairs another such comment in
`internal/collect/firstparty_test.go`. That is the specific failure worth not
repeating here.

### F2 — the mixed-reading failure (Alternative B)

The seven-edge graph under *Alternative B* needs a first-party package inside
`F0` that a **different** external root imports, plus a local member that same
package imports. It is buildable as a `go.work` with a vendored pair, and it
separates rule 2 from rule 1 — no other fixture does. It is worth building
**only** alongside step 6, since before that there is no `S_X^root` to
compute and it would pin nothing beyond legality.

### F3 — the third reading (Alternative C)

Already exists. `testdata/reentry` under `./cmd/reentry` separates Alternative
C from rules 1–2, and its `F0` is already pinned by
`TestFirstPartyClosureStopsAtExternalEvenWhenItReenters`. What is missing is
an `R_x` assertion, which needs step 6. No new fixture.

## Implementation notes

- Rule 1's walk is the existing `internal/reach` traversal with `F0` as a stop
  set instead of an admission predicate; it belongs in that package, beside
  `FirstPartyClosure`, and takes the same plain-values `Input` shape.
- Rule 2 means step 6 should compute `S_X^root` from the `R_Y` sets it already
  has, and should **not** call a reachability helper a second time. Writing it
  as `⋃_{Y≠X} R_Y` makes the wrong version hard to write by accident, which is
  why A5 proposes changing the formula and not only its prose.
- Rule 3's two conditions need separate reporting, per the Negative
  consequence above. `ownership_complete` already has a JSON field (§4.8); the
  `S_X^local` condition needs one, and naming it is step 6's business.
- §13.1 orders owner sets (6) before entry-edge derivation (7), yet entry
  edges are what `R_X` walks from. That ordering defect is MILESTONE-0004
  follow-up 10 and is untouched here; whoever takes step 6 hits it first.
- Nothing in this ADR requires a change to `internal/reach/reach.go` as it
  stands. `F0` is identical under all three readings.
- Decided by A2, though this note originally said otherwise: §3.5's
  module-level figures are read off `packages lost`, which §3.4 names as
  `L_X`, so A2's restriction of `L_X` to external packages settles them too.
  On `./cmd/reentry` the first-party module `example.com/re` is therefore
  NOT *affected* by `impact(corp.example/x)`, though `f` does become
  unreachable. The premise this note rested on - that §3.5's figures are
  aggregations "rather than definitions on `L_X`" - is not what §3.5 says:
  its worked example computes `packages lost from M` and reads *affected*
  off that. §3.5's one-line definition previously used the older "became
  unreachable" wording and was stale against A2; it now reads off `L_X`.

## Acceptance

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md` — §3.2, §3.4 and §4.8 per the
appendix, and the `REACH` gloss in §6.2/§7 when those surfaces are written.

All three defects need the same thing to close: this ADR accepted and the
appendix applied. D7 closes on A2 and A3; D8 on A4, A5 and A6, A5 because D8's guard works only
under rule 2; D9 on A1. None
closes on acceptance alone, because a defect in the specification is closed by
the specification changing. Accepting Alternative D instead closes D8 by
deleting the identity, and leaves D7 needing rules 1 and 5 and D9 needing
rule 4 regardless.

## Amended by ADR-0016

**Lemma 3's first claim is withdrawn.** It said that a path `π` from a target
root to an external package always has an edge whose tail is in `F0`, because a
matched package owning no module reaches no external package. A path can start
at such a package and never enter `F0`. The lemma now has that edge as a
premise: *let `p` be external and `π` a path from a target root to `p` with at
least one edge whose tail is in `F0`.* From "Let `(u → v)` be the **last** such
edge" on, it reads as before.

**Proposition 1.** In place of "Then `p ∈ before`, so some path `π` from a
target root reaches it, and `π`'s first vertex is a matched package. Apply
Lemma 3.", read: *Then `p ∈ before`; let `π` be any path from a target root to
`p`. Since `p ∉ after_A`, `π` uses an edge of `E_A`, or it would survive the
cut. That edge's tail is in `F0` (§2.6), so Lemma 3 applies to `π`.* The rest
is unchanged.

**Proposition 2.** `p ∈ L_A` gives the same premise for every path to `p`, so
its argument stands with Proposition 1's.

**Propositions 3 and 4** do not use the claim. Proposition 4 needs `S_X^local`
to be all of `S_X \ S_X^root`, and it is.

**A package with an unowned path** (§4.8) is in no `L_X`: such a path has no
entry edge once its part before the origin is replaced by Lemma 2's, or has
none to begin with, so it survives every cut.

Where this record, its appendix included, says that `S_X^local` is retained
only via an unresolved `local` boundary, or that a package survives a root's
removal through an unresolved `local` module, the cause is one of those §4.8
names. Where it says that "a package can have a root owner and" still survive that
root's removal, and is then owned by one, it speaks of a package with a single
root owner. The sets and the guard are as accepted.

Where this record says that a report would print §4.8's ownerless gloss, "every
path to them leaves the first-party closure through a local module, so no direct
root owns them", it quotes §4.8 as it stood before ADR-0016.
