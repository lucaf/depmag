# Pending semantic and acquisition decisions

**Review input only — NOT normative.** `spec/depmag_spec.md` is the normative
specification. An item listed here is not implementable until it has been
resolved and written into the spec.

**Status:** P1–P8, O1 and ADR-0003 are resolved and normative. Two items
remain open: O2, corpus repository selection, now **partially resolved** —
the five pilot repositories are pre-registered, the twenty confirmatory
repositories are not chosen; and O3, whether a first-party module can be
"affected"/"fully removed" under §3.5 - implementation and a test both
answer "no", but ADR-0004 (Accepted) still records the question as
undecided, and only the owner can decide it.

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
normative specification. They are recorded here so they are not re-opened.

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

## Open

The items below are unresolved at the level that matters, and are recorded
so a reader is not left concluding they are settled. A resolution is written
into `spec/depmag_spec.md` (see *Maintenance*); whether it also needs an ADR
of its own is the owner's to decide, not something recorded here.

### O3 — Can a first-party module be "affected"/"fully removed"?

`docs/decisions/ADR-0004-frontier-stopping-traversal.md` (**Accepted**),
*Implementation notes*, still reads: "Untouched and still unspecified: §3.5's
module-level figures are aggregations computed after the fact (§3.1) rather
than definitions on `L_X`, so on `./cmd/reentry` it is not stated whether the
first-party module `example.com/re` counts as *affected* by
`impact(corp.example/x)` when `f` becomes unreachable... Pre-existing,
adjacent to A2's restriction of `L_X` to external packages, and deliberately
not decided here."

**The question.** Does `ModuleImpact` (§8.1) ever carry a row for a
first-party module - i.e. can `AffectedModules()`/`FullyRemovedModules()`
(§3.5) name a module that is not `external`?

**Where the answer currently lives, and at what authority level.** §13.1
step 9's implementation (`internal/reach/impact.go`'s `moduleImpacts`)
answers **no**: it scopes strictly to modules classified `external`, so no
first-party or `local` module can ever get a row. That answer is pinned by a
test, `TestReentryModuleAccountingExcludesFirstPartyModules`
(`internal/collect/moduleimpact_test.go`), which measures exactly the
`./cmd/reentry` case ADR-0004 names and confirms `example.com/re` is absent
from `impact(corp.example/x).Modules`, and is narrated in
`docs/implementation/MILESTONE-0008.md`. Per `GOVERNANCE.md`'s authority
order that is level 3 (executable fixture) and level 5 (milestone record).
The level-2 document, ADR-0004 - Accepted - still states the question is
"deliberately not decided here", with nothing in it pointing to where a
decision was later made. A reader of the ADR alone would conclude the
question remains open; this entry exists so that reader finds the actual
state instead.

**The argument for "no", stronger than what implementation practice alone
gives.** §2.3 states the general rule directly: "Only `external` contributes
to third-party surface", and §3.1 makes the module figures aggregations
computed over reachable packages rather than a category of their own. §6.2's
`surface` table carries `AFF`/`FULL` - "modules losing at least one package"
/ "modules losing every reachable package" - beside `REACH`, whose gloss it
does spell "external packages reachable from this root", over rows that are
direct roots and so external by §2.5. That is consistency with §2.3, not a
second independent statement of it, and the corroboration is weaker than it
may first look. `AFF`/`FULL`'s glosses do not repeat the word "external",
but neither do `LOST`'s and `SHARED`'s - though those two are tied to an
external count inside §6.2 all the same, by `REACH`'s gloss reading "(= LOST
+ SHARED)" and by the closing "Every row satisfies REACH = LOST + SHARED".
`AFF`/`FULL` are the two columns with no such tie, which is the whole of
what §6.2 contributes here. §5.1's stdlib exclusion and §5.2's
`golang.org/x/*` worked breakdown (`Affected modules: 4` = `golang.org/x/*:
3` + `other external: 1`, both addends external) are consistent with "no"
but are weaker evidence for it than §2.3/§6.2: §5.1 is written for stdlib
specifically, and §5.2 is one worked example, not a general rule stated as
such.

**The reading that points the other way, stated so the owner weighs both.**
§3.5's own text defines an affected module as one where "at least one of its
packages became unreachable", with no class restriction anywhere in the
section. Read literally, and on the very graph ADR-0004 names, that makes
`example.com/re` affected by `impact(corp.example/x)`: `example.com/re/f`
does become unreachable. ADR-0004 gives its own reason for parking the
question - §3.5's figures are aggregations "rather than definitions on
`L_X`", so A2's restriction of `L_X` to external packages does not reach
them - and the argument above answers it from elsewhere in the specification
rather than from §3.5.

**This entry does not resolve the question.** It states where the answer
currently sits, in implementation and in a test, and separately what ADR-0004
- the level-2 document - still says. Deciding it either way, and retiring the
ADR's "not decided here" sentence, is a normative change to an Accepted
document and is the owner's to make, not an agent's. Recorded as **open**
until the owner does so.

**Blocks:** nothing today, because step 9 already ships one of the two
answers and is tested against it. That is not the same as the question being
settled: under "yes", `moduleImpacts`' scope, the milestone's
`Σ_M PackagesLost = |L_X|` argument and
`TestReentryModuleAccountingExcludesFirstPartyModules` all change. The ledger
is not catching up to a decision already taken; the decision is still open.
Per `GOVERNANCE.md`'s *Reviews*, the candidate that shipped step 9 carries
this as an open finding and is not declared complete until the owner resolves
it.

### O2 — Pilot and corpus repository selection — *partially resolved*

§14.2 requires the pilot to use the corpus target-selection protocol, and
§14.3 requires repository classes and targets to be pre-registered **before**
collection.

This is a human decision by construction: selecting repositories after seeing
results is the specific bias the protocol exists to prevent.

**Resolved — the pilot.** Five repositories covering all four §14.3 classes
are pre-registered in `docs/implementation/PILOT-REGISTRATION.md`, with
targets and selection basis fixed. Three class assignments are provisional
pending a shape check that reveals no analysis result, and collection is
blocked until that check is recorded there.

**Still open — the confirmatory corpus.** The twenty repositories are
unchosen. §14.3's pre-registered composition constrains that set, and §14.2
clause 4 requires the five pilot repositories to be excluded from it or
declared as development-set carry-overs — a choice that must be made before
measuring, and that the registration records as undecided.

**Also open:** no `go.work` repository is in the pilot set, so workspace
geometry stays fixture-only. Whether the confirmatory corpus must cover it is
a selection constraint on the twenty.

**Blocks:** the narrative-band decision that governs corpus design. It no
longer blocks the §14.2 pilot, which is blocked instead on ADR-0003's
implementation and on the recorded shape verification.

---

## Maintenance

When an item here is resolved:

1. write the resolution into `spec/depmag_spec.md`;
2. move the item to **Resolved** in the same change, with its spec sections.

A pending list that outlives its resolutions is worse than no list: it tells
the next session to distrust settled semantics.
