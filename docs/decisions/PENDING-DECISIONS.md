# Pending semantic and acquisition decisions

**Review input only — NOT normative.** `spec/depmag_spec.md` is the normative
specification. An item listed here is not implementable until it has been
resolved and written into the spec, except O4, which the owner resolved without a spec edit.

**Status:** P1–P8, O1, O3 and ADR-0003 are resolved and normative. O4 is
resolved by the owner and not yet written into the specification. Three items
remain open: O2, corpus repository selection, now **partially resolved** —
the five pilot repositories are pre-registered, the twenty confirmatory
repositories are not chosen — and two product questions, O5, reverse imports
within first-party code, and O6, graph-format output.

**Not tracked here.** Defects found in the specification after a resolution
was written are filed in `docs/implementation/DEFECTS.md`, not reopened as
items on this list. Three bore on entries below — D7, D8 and D9, routed
through ADR-0004 — and P1's resolution in particular was narrower than its
wording: cross-root `LOST` disjointness was true and proved from the frontier
definition, but **not** by the first-crossing argument §3.4 gave at the time,
which D7 measured false. That gap is closed: ADR-0004 is now Accepted, its six
specification edits are applied at `cd7bf00`, and all three defects are moved
to Fixed in `DEFECTS.md` in the same change that records this note. §3.4 now
proves disjointness by the last-crossing argument ADR-0004 supplies, so the
proof matches the theorem it always supported. This paragraph is kept, rather
than deleted, so a reader who remembers the caveat can see it was resolved and
how, not merely that it vanished.

---

## Resolved

The following were raised by earlier spec reviews and are now settled in the
normative specification, except O4, settled by the owner and not yet in it. They are recorded here so they are not re-opened.

| ID | Concern | Resolution | Spec |
|---|---|---|---|
| P1 | A path can leave first-party code, traverse an external module, re-enter first-party code, and leave again — making nested roots and overlapping `LOST` sets possible under a broad root definition. | Direct roots are the **first external frontier of the first-party closure `F0`**. Entry edges are `F0 → external` only. Cross-root `LOST` disjointness is proved from that definition, and is false without it. | §2.4, §2.5, §2.6, §3.4 |
| P2 | External code reachable only through an unresolved `local` module has no direct-root owner. | Attribution completeness is defined on owner sets: `ownership_complete` iff every reachable external package has a non-empty frontier-owner set. Ownerless packages and the boundaries on their paths are reported; retained surface is split into `S_X^root` and `S_X^local`; `who` qualifies its removal condition. Corpus admission requires `ownership_complete == true`. | §4.8, §3.4, §6.3, §6.4, §14.4 |
| P3 | `-mod=readonly` does not prove offline behaviour. | Explicit offline contract on the default path: `GOPROXY=off`, `GONOPROXY=none`, `GOSUMDB=off`, `GOTOOLCHAIN=local`. Missing source or toolchain fails with a diagnostic. Downloads only under `--allow-download`. Module mode follows the build context (`-mod=vendor` when vendored). | §9.2, §9.3 |
| P4 | A versioned private module can be organization-owned, so `external` conflates provenance with ownership. | Version resolution is the **default** class, not an unappealable one. An explicit assertion may reclassify a versioned module to `first-party`; no heuristic may. Every assertion that removes external surface is displayed with the surface it removed, and each classification records the rule that decided it. | §2.3, §4.3, §4.3.1, §4.6 |
| P5 | Whether the target-scoped path needs the full active module build list. | It does not. `go list -m all` is off the default path; module attribution comes from `Package.Module` in the target's package records. Targeted module queries only when a field is genuinely absent. | §9.1 |
| P6 | Exact meaning of the three test modes. | `P_test_only = P_test − P_runtime` is a set, not a graph. Every mode analyses a real graph; `only` computes on `G_test` and projects **reported sets** to `P_test_only`. Per-command behaviour defined for `surface`, `impact`, `who`. Synthetic variants stay distinct during analysis and merge only at the reporting boundary. | §10.1, §10.2, §10.3 |

Two further items were raised and resolved during the same reviews:

| ID | Concern | Resolution | Spec |
|---|---|---|---|
| P7 | Go's `Main` flag cannot identify project code: in a `go.work` workspace every member reports `Main=true`. | Default first-party is the set of modules **owning the packages matched by the target**, read from package records, never from `Main`. Multi-module targets record the full first-party set. | §4.3.1 |
| P8 | `GOFLAGS` can carry graph-affecting settings (`-tags`, `-mod`, `-modfile`, `-overlay`) with no precedence rule against CLI flags. | An effective context is resolved by merging CLI flags with the environment and is recorded in full. Graph-affecting inputs that disagree are **rejected** (exit 2), never resolved by precedence. `-modfile` and `-overlay` are recorded by digest. Toolchain difference is a warning, not a hard incompatibility. | §2.2, §2.2.1, §2.2.2 |
| ADR-0003 | The seed of the first-party closure had no representation: §2.4 defined `F0` as *packages reachable from the target*, and the target existed only as `Target []string`. Nothing downstream of §2.4 was implementable. | The target's **matched packages** are the seed. A target names packages by an **anchored** pattern, tested on the reported `Match` value; the five reserved names, `work` and unanchored wildcards are rejected with exit 2. Membership is `Match` non-empty, plus `ForTest`-of-a-matched-package with `¬DepOnly`. Every pattern must resolve; a target whose matched packages own no module is rejected on that anchor. The set enters canonical JSON as `matched_packages`, at variant identity, never projected and never empty. §16 principle 8 and §4.6 gain the qualification that an anchored target naming a module may also move it out of the external surface. | ADR-0003, §2.1, §2.4, §4.3.1, §4.6, §8, §9, §9.1.1, §10.2, §10.3, §11, §16 |
| O1 | Where ownership configuration lives and how it is located. | Candidates are the analysis root plus the roots of modules owning **matched** packages — never reachable dependencies. Containment precedes deduplication; more than one distinct candidate is a conflict. No merging, no precedence. Read once, so digest and parse share bytes. Identified by an ordered `sources` list plus digest, since one file can be reached by several origins and "relative to the analysis root" is undefined for a member outside it. | ADR-0001, §2.2, §4.6, §8, §9.1.1 |

### Withdrawn

One review finding was withdrawn on inspection rather than resolved.

**W1 — module-deletion counterexample.** A review argued that entry-edge
removal and module deletion diverge in `F0 → X → D`, `F0 → B → D`. They do
not: `D` survives through `B` under both operations. The two diverge exactly
when the root itself remains reachable after the cut.

The associated specification change was still made, for a different and valid
reason: a validation statistic must be defined on a value the tool computes
(`RootStillReachable`), not on a counterfactual operation the product does not
implement. Recorded so the counterexample is not reintroduced. See §14.1.

---

### O3 — Can a first-party module be affected or fully removed?

**Decided: no — by the owner, not by an agent.** This was reported as an open
AMBIGUITY through four review rounds, on the reading that §3.5's text left it
undecided and ADR-0004 (Accepted) parked it. The owner ruled that ADR-0004's
A2 edit - applied at `cd7bf00` and now standing as `spec/depmag_spec.md` §3.4
- already settles it, and directed that the ruling be checked rather than
taken. It was, and it holds. The chain is inside the
specification and needs nothing added to it:

- §3.4 defines `L_X = (before - after) ∩ external` and glosses it, at the
  definition site, as "EXTERNAL packages lost when `X`'s entry edges are
  cut"; A2's paragraph beneath states that cutting `X`'s entry edges "can
  also disconnect first-party and `local` packages, and those are not
  third-party surface".
- §3.4 then sets `LOST = |L_X|`, and §5.1 lists `packages lost` among the
  third-party metrics the standard library "contributes to none of".
- §3.5's worked example computes `packages lost from M: 1` and reads
  `M affected: yes` off it, and §3.5's own Terminology line fixes
  `packages lost` as the term. So §3.5's module rollup *is* `L_X` grouped by
  module.

- §8.1 closes the last step structurally rather than by juxtaposition:
  `AffectedModules() []ModuleID // PackagesLost > 0`, under "One source of
  truth per fact. Views are derived, never stored in parallel". A first-party
  module being affected would mean `PackagesLost` counting packages that
  appear in none of `ImpactResult`'s four package-set fields. (A first-party
  package can appear in `EntryEdgesRemoved`, whose tails are in `F0` - that
  field names edges, not surface, so it is not one of the four.)
- §2.3 states the general rule the whole chain sits on: "Only `external`
  contributes to third-party surface."

A first-party module therefore has no packages in `L_X` under any graph, so
`packages lost from M` is zero for it, so it is never affected and never
fully removed. §13.1 step 9's implementation is right.

---

### O4 — `who` on a reachable subject that is not external

**Decided: refused, exit 2 — by the owner**, on review of `c6c04ff`
(`candidate/who-reverse-ownership`). §6.4's subject precedence does not
restrict a subject's class, so a reachable first-party, `local` or
standard-library subject had no stated outcome. The review raised it as an
AMBIGUITY; the refusal the candidate implemented is kept.

The reasoning, as the owner gave it:

- `owners(p) = { X : p ∈ R_X }`, and `R_X` is a set of external packages by
  construction (§3.4). Such a subject therefore has **no owner set at all**,
  not an empty one.
- §5.1 puts the standard library outside ownership rankings explicitly.
- Exit 0 with "no owners" would be read, by a script or by a person skimming,
  as "no direct root owns it", which is the opposite of true.
- It matches §4.3.1, which refuses a moduleless target rather than reporting
  zero, and `impact`'s non-root message, which names the sets it checked.

The refusal says the subject is reachable, names its class as §4.3 classified
it, says which question `who` answers, and says plainly that DepMag does not
answer which of your packages import your own code.

This departs from §6.4 rule 3's literal order, by the owner's rulings on
review of `043837c` and `2029d37`: the subject's class is checked before
ambiguity is reported. A name with no external reading is refused directly,
naming its class, and naming each reading's class when they differ. A name
with exactly one external reading is reported as ambiguous, with a command
printed only for that reading. A name with both readings external is
reported as ambiguous in §6.4's ordinary form, with a command for each.

**Not yet in the specification.** §6.4 could gain a sentence stating this
outcome. The owner directed that this record not edit the specification, so
it is written here and not there, which departs from *Maintenance* below
until that sentence is written.

---

## Open

The items below are unresolved, and are recorded so a reader is not left
concluding they are settled. A resolution is written into
`spec/depmag_spec.md` (see *Maintenance*).

### O2 — Pilot and corpus repository selection — *partially resolved*

§14.2 requires the pilot to use the corpus target-selection protocol, and
§14.3 requires repository classes and targets to be pre-registered **before**
collection.

This is a human decision by construction: selecting repositories after seeing
results is the specific bias the protocol exists to prevent.

**Resolved — the pilot.** Five repositories covering all four §14.3 classes
are pre-registered in `docs/implementation/PILOT-REGISTRATION.md`, with
targets and selection basis fixed. The class assignments of rows 2–5 were
provisional pending a shape check that reveals no analysis result (this entry
said three; the registration's table marked four). That check is now recorded
there (2026-09-10): every class is resolved — rows 2 and 4 by the owner,
with their §14.3 A evidence now recorded in the registration's row-2 and
row-4 evidence sections — and Prometheus' target list was
corrected from two to four before any measurement.

**Still open — the confirmatory corpus.** The twenty repositories are
unchosen. §14.3's pre-registered composition constrains that set. §14.2
clause 4 required the five pilot repositories to be excluded from it or
declared as development-set carry-overs, and the registration recorded that
choice as undecided. *Decided by the owner 2026-09-10:* they are carry-overs,
reported separately.

~~**Also open:** no `go.work` repository is in the pilot set, so workspace
geometry stays fixture-only.~~ *Corrected 2026-09-10:* Kubernetes and
Prometheus both carry a `go.work`. The registered build context leaves
`GOWORK` unset for all five rows (pre-run fact 5 of
`docs/implementation/PILOT-REGISTRATION.md`), so the pilot exercises
workspace-active collection on real repositories. It does not exercise
§4.3.1's classification
rule in a way that could fail, because Kubernetes asserts every sibling module
first-party. Still fixture-only: the `local`-sibling case (unless, with a
workspace active, a Prometheus target reaches a workspace member), a pure
workspace root, a target spanning several workspace modules, and the
workspace half of ADR-0003 rule 1. Whether
the confirmatory corpus must cover those is a selection constraint on the
twenty.

**Blocks:** the narrative-band decision that governs corpus design. It no
longer blocks the §14.2 pilot. The pilot was blocked on ADR-0003's
implementation, done at `fe0e850`, and on the recorded shape verification,
now done. What remains before collection is listed in the registration's
*Before collection* section.

### O5 — Reverse imports within first-party code — *open*

*Which of my packages import this package of mine?* Users will ask it, and a
`who` pointed at a first-party subject is where they will ask it; O4 refuses
that invocation.

As written it is out of scope. §1 scopes DepMag to the third-party surface of
a target, and `who` answers which direct roots keep third-party code
reachable.

What makes it a real question rather than a request to reject: the graph
needed to answer it is already computed. The package import graph is
authoritative (§3.1), and the first-party closure `F0` is part of every
analysis (§2.4).

Recorded as a question, not a plan. No command, flag or output shape is
proposed here, and nothing is implemented. Deciding it would mean deciding
whether §1's scope widens.

### O6 — Graph-format output — *open*

Should DepMag emit a graph in a format external tools can render?

The graphs are already computed. The package import graph is authoritative
(§3.1), `F0` is part of every analysis (§2.4), each direct root's entry edges
are stored explicitly (§2.6), and `who` reads owner sets and one shortest path
per owner off them (§6.4). Emitting one of them in an existing format should
be cheap next to computing it. That is an estimate: nothing has been built to
measure it. Three views are worth drawing: `impact`'s entry edges, `who`'s
ownership set with its paths, and the `F0` frontier.

The question is limited to emitting a format; rendering one is not part of
it. §1.1 lists what DepMag "must not grow into" and closes: "Integrations may consume the output of such tools. DepMag
does not reimplement them." A renderer is not on that list. The sentence is
about the listed tools' output, not DepMag's, so it supports "do not
reimplement a renderer" only by analogy and says nothing either way about
whether DepMag should feed one.

It would come after §13.1 step 16. JSON is the machine-readable surface, and
a graph format should follow from the same semantic objects (§8.3) rather
than be designed before them.

It is ADR-sized. §6 and §8 would have to say what each view contains and at
what granularity: packages or modules, and, under a test-aware load, variant
nodes or the package paths §10.3 reports.

Recorded as a question, not a plan. No format, flag or command is proposed
here, and nothing is implemented.

---

## Maintenance

When an item here is resolved:

1. write the resolution into `spec/depmag_spec.md`;
2. move the item to **Resolved** in the same change, with its spec sections.

A pending list that outlives its resolutions is worse than no list: it tells
the next session to distrust settled semantics.
