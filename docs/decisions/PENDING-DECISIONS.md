# Pending semantic and acquisition decisions

**Review input only — NOT normative.** `spec/depmag_spec.md` is the normative
specification. An item listed here is not implementable until it has been
resolved and written into the spec.

**Status:** P1–P8, O1 and ADR-0003 are resolved and normative. One item
remains open: O2, corpus repository selection, now **partially resolved** —
the five pilot repositories are pre-registered, the twenty confirmatory
repositories are not chosen. O3 is **decided but not yet normative**: the
owner ruled that ADR-0004's A2 already settles it, and the two text repairs
that would make the specification say so are drafted below and not applied.
It is the one item in *Resolved* whose Maintenance step 1 is outstanding.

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
normative specification - except O3, whose decision is made but whose
*Maintenance* step 1 is outstanding, as its own entry states. They are
recorded here so they are not re-opened.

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

### O3 — Can a first-party module be affected or fully removed? — decided; not yet normative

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

**What is still outstanding is normative text, not a decision.** Until
Repair 1 lands, §3.5 read alone still admits a first-party module, and until
Repair 2 lands an Accepted level-2 document still records the question as
undecided. This file's *Maintenance* rule is "1. write the resolution into
`spec/depmag_spec.md`; 2. move the item to *Resolved* in the same change" -
step 1 cannot be done from a candidate, since `spec/` is refused to this
role. (Repair 2 is refused separately and for a different reason: the
acceptance gate rejects a candidate touching an ADR already Accepted on
`main`.) So this
entry sits in *Resolved* with step 1 outstanding, which is a departure from
the file's own procedure and is flagged here rather than left to be noticed.
The stale §3.5 line is filed as a specification defect in
`docs/implementation/DEFECTS.md` D13, per this file's *Not tracked here*
rule.

**What is wrong is text, in two places, both written before A2 existed.**
§3.5's one-line definition says "at least one of its packages became
unreachable" without naming the quantity, which read alone admits a
first-party module; and ADR-0004's own *Implementation notes* record the
question as undecided when A2, four appendices earlier in the same ADR,
had decided it. Both are drafted below in that ADR's appendix style. Neither
is applied here: `spec/` is refused to this role, and the acceptance gate
separately refuses a candidate that touches an ADR already Accepted on
`main`.

#### Repair 1 — `spec/depmag_spec.md` §3.5

Current:

````text
```text
affected module        at least one of its packages became unreachable
fully removed module   every one of its reachable packages became unreachable
```
````

Proposed:

````text
```text
affected module        at least one of its packages is in L_X
fully removed module   every one of its reachable packages is in L_X
```

Both range over `L_X`, which §3.4 restricts to external packages, so both
range over external modules only. Cutting `X`'s entry edges can disconnect
first-party and `local` packages too; those are not third-party surface
(§3.4) and do not make their module affected. `packages lost from M` below
is `L_X` grouped by module, which is what the two quantities are read off.
````

#### Repair 2 — ADR-0004 *Implementation notes*, the last bullet

Current:

````text
- Untouched and still unspecified: §3.5's module-level figures are
  aggregations computed after the fact (§3.1) rather than definitions on
  `L_X`, so on `./cmd/reentry` it is not stated whether the first-party module
  `example.com/re` counts as *affected* by `impact(corp.example/x)` when `f`
  becomes unreachable. Pre-existing, adjacent to A2's restriction of `L_X` to
  external packages, and deliberately not decided here.
````

Proposed:

````text
- Decided by A2, though this note originally said otherwise: §3.5's
  module-level figures are read off `packages lost`, which §3.4 names as
  `L_X`, so A2's restriction of `L_X` to external packages settles them too.
  On `./cmd/reentry` the first-party module `example.com/re` is therefore
  NOT *affected* by `impact(corp.example/x)`, though `f` does become
  unreachable. The premise this note rested on - that §3.5's figures are
  aggregations "rather than definitions on `L_X`" - is not what §3.5 says:
  its worked example computes `packages lost from M` and reads *affected*
  off that. §3.5's one-line definition still uses the older "became
  unreachable" wording and is stale against A2; see the §3.5 repair filed
  with this correction.
````

#### What happens to this entry once the two repairs are applied

Delete the two repair blocks and the paragraph introducing them, and keep
the resolution above as a short entry in this section, the way P1–P8 are
kept: recorded so the question is not re-opened. The entry does not move
back to *Open* in the meantime — it is not open now; what is pending is an
editorial correction the owner applies, not a decision the owner owes.

---

## Open

The item below is unresolved, and is recorded so a reader is not left
concluding it is settled. A resolution is written into
`spec/depmag_spec.md` (see *Maintenance*).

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
