# ADR-0009 — No heuristic ownership suggestion, and no scaffolding requirement

**Status:** Proposed
**Date:** 2026-11-09

Drafted by an agent on `candidate/scaffolding-adr-20261109`, from
`7b933f7b988a4e804f48f7d96f579db1d7af2a0f`, which was `main` when it was
written. `Proposed` is the only status an agent may assign; only the owner
accepts (`GOVERNANCE.md`, *Authority*). This record amends nothing. Until the
owner accepts it and applies the specification text below, the current text
binds, §4.6's scaffolding requirement included.

*Revised on 2026-11-10,* in the same candidate. Three reviews of
`f098ed0f0bb8cdfd200165f670d7c178c51c2d98` found that the fixture's
assertions covered bounded blocks only, so a suggestion printed elsewhere on
the screen or on stderr passed them. The fixture design, the claims about
existing coverage, two audit sentences and the adoption route are rewritten,
and the decision index gains this record's row. The proposed specification
text is byte-identical to that commit's, and so is its hash.

Sources are marked where they are used: *inspected* (read at `7b933f7`),
*measured* (the command or file is named), *relayed* (the source is named),
*synthetic* (an altered copy of a measured output, which checks an assertion
and is not a measurement of production behaviour), *interpretation* and
*proposal*. Every line citation describes `7b933f7`. The
citation check reads a specification citation at the tip whatever its pin
("A specification citation is always read" (`docs/implementation/DEFECTS.md:1624` at `7b933f7`)),
so the pins on specification citations here are for the reader.

## Decision question

Should DepMag lose both its obligation and its permission to suggest an
ownership class? Under the proposal no heuristic proposes or assigns a class,
an unclassified `local` module is reported with the reason it is local, and a
module is classified only by the deciders §16 principle 9 names: the
target-owning module, a version resolution with its qualifications, or an
explicit user assertion.

## Context

### The owner's decision

*Relayed* from the first-release record, decision 5: "The owner chooses to amend that requirement, not to meet it or to exclude it from the release."
(`docs/implementation/FIRST-RELEASE-SCOPE.md:692–693` at `7b933f7`). The
rationale: "configuration already accepts patterns, so one user rule can classify many modules"
(`docs/implementation/FIRST-RELEASE-SCOPE.md:694–695` at `7b933f7`). Meanwhile
"The current requirement stays normative until its amendment is accepted"
(`docs/implementation/FIRST-RELEASE-SCOPE.md:696–697` at `7b933f7`).

*Relayed* from the owner's brief of 2026-11-09 for this candidate:

- DepMag must not propose or assign a classification by heuristic. It reports
  unclassified local modules with their evidence, and the user decides through
  explicit configuration.
- Preserved: classification by the target-owning module, the version-resolution
  rule and its qualifications, explicit user configuration, and the distinction
  between provenance and authorship.
- "No guessing" does not prohibit applying explicit user configuration.
- §4.5 is replaced whole, heading included, and expresses only the surviving
  rationale. This supersedes the earlier direction the release record notes,
  "The owner directed that §4.5's reasoning be"
  (`docs/implementation/FIRST-RELEASE-SCOPE.md:812–813` at `7b933f7`) preserved.
- No production change is expected, and the expectation is to be checked.

*Relayed* from the owner's brief of 2026-11-10 for this revision: the
proposed specification text, the owner's decision and its preserved
invariants stay unchanged; every planned successful invocation of the fixture
requires exit status 0, empty stderr and its complete expected stdout; the
runs carry `--goos=linux --goarch=amd64 --cgo=0`; and the invoked toolchain's
version is the only intended placeholder.

### What "their evidence" can mean

*Inspected.* What DepMag reports today as the reason a module is `local`:

- on the screen, a bracketed basis beside each module, as §4.4's example
  shows it: "github.com/vendor/lib [replace -> ./third_party/lib]"
  (`spec/depmag_spec.md:813` at `7b933f7`). `basisOf`
  (`internal/report/surface.go:260` at `7b933f7`) renders `[go.work]`,
  `[replace -> ./<directory>]` or
  `[replace -> a directory outside the analysis root]`;
- in the document, `decided_by`, whose two `local` values
  "say WHY the module stayed in the unresolved local set"
  (`spec/depmag_spec.md:1874` at `7b933f7`), beside §8.4's `replace` record.

*Interpretation.* This record reads "their evidence" as that reason, which
the screen and the document already carry, and adds no output. A broader
reading would report the cues themselves, such as a shared path prefix or an
in-tree directory. The only current text requiring anything like that is the
bullet this record removes, where
"the evidence behind the suggestion" (`spec/depmag_spec.md:861–862` at `7b933f7`)
serves a suggested class. Keeping cue evidence without the suggestion would
be a new output obligation, which neither of the owner's briefs makes. Which
reading is intended is the owner's to confirm, and *Acceptance* lists it.

### The text that would change

*Inspected.* §4.6 requires that DepMag "must be able to scaffold a starting configuration"
(`spec/depmag_spec.md:860` at `7b933f7`), listing every `local` module
"with a suggested class and the evidence behind the suggestion"
(`spec/depmag_spec.md:861–862` at `7b933f7`).

*Inspected.* §4.5's heading is "Heuristics suggest; they do not decide"
(`spec/depmag_spec.md:820` at `7b933f7`). Its body says a heuristic
"may propose a classification in configuration scaffolding output"
(`spec/depmag_spec.md:822` at `7b933f7`), and justifies the line it draws with
"The difference between a suggestion a user accepted and an inference the tool made"
(`spec/depmag_spec.md:824` at `7b933f7`).

*Inspected.* §13.1 lists "ownership classification (target-owning modules, assertions, scaffolding)"
(`spec/depmag_spec.md:2973` at `7b933f7`), and §16 principle 9 begins
"Heuristics may suggest an ownership class" (`spec/depmag_spec.md:3461` at `7b933f7`).

## Minimal counterexample or motivating case

```text
heuristiccues: target ./cmd/app in module corp.example/svc   (proposed fixture)

module                   cue a guessing tool could read          class today  decided_by
corp.example/libs/kit    corp.example/ domain; dir ./libs/kit     local        replace-local
corp.example/libs/wire   corp.example/ domain; dir ./libs/wire    local        replace-local
github.com/upstream/lib  upstream path and v1.4.0; ./third_party  local        replace-local
corp.example/platform    corp.example/ domain; resolved v1.3.0    external     version
corp.example/svc         owns the matched package                 first-party  target

Current text: §4.6 requires a scaffold listing kit, wire and lib, each with a
suggested class; §4.5 and principle 9 permit a heuristic to propose one.
Current behaviour (measured below): no command scaffolds, and no screen or
document proposes a class.
Proposed text: no class is proposed or assigned on any of these cues. One user
rule, corp.example/libs/*, classifies kit and wire; lib stays listed, with its
reason, until the user classifies it.
```

The forcing constraint is a "must" that nothing implements, and the owner's
choice to change the text rather than the code.

## Decision

*Proposal.*

1. DepMag neither proposes nor assigns an ownership class on the basis of a
   heuristic inference about ownership. §4.6's obligation to scaffold a
   starting configuration with suggested classes is removed, and so is the
   permission, in §4.5 and §16 principle 9, for a heuristic to propose a class.
2. An unclassified `local` module stays reported beside the counts it is
   excluded from, with the reason it is `local`. This decision adds nothing to
   the screen or the document.
3. The deciders are unchanged: the target-owning module, a version resolution
   with its qualifications, and an explicit user assertion. Configuration,
   `/*` patterns included, applies exactly as it does today.

The facts this rests on are inspected and measured below: the analyzer
proposes no class and applies no heuristic, and one pattern classifies many
modules. The policy, that DepMag never guesses and the user decides, is the
owner's.

## Source audit

### Method

*Measured* at `7b933f7`. A search returning no match is not evidence of
absence, so the implementation conclusion rests on the paths read in full,
listed under *Implementation*, and the searches only located occurrences.

```sh
grep -n -i -E 'scaffold|suggest|propos|heuristic|guess|starting configuration|evidence behind|plausib|auditable' spec/depmag_spec.md
grep -n -i -E '\binfer|inference|evidence|classify these|unclassified|recommend|\bhint|auto-?classif|starting|template' spec/depmag_spec.md
grep -n -i -o -E 'suggest[a-z]*|propos[a-z]*|infer[a-z]*|plausib[a-z]*' spec/depmag_spec.md
grep -n -i -E 'scaffold|suggest|propos[ea]|heuristic' docs/decisions/ADR-000*.md
git grep -n -i -E 'scaffold|suggest|propos|heuristic|guess|recommend|starting config|evidence' -- '*.go' ':!**/testdata/**'
git grep -n -i -E 'scaffold|heuristic|suggested class' -- README.md docs/ ':!docs/decisions/ADR-000*'
git grep -n -E '"[^"]*(first_party|first-party|\bexternal\b)[^"]*"' -- 'internal/report/*.go' 'cmd/depmag/*.go' 'internal/collect/*.go' 'internal/ownership/*.go' ':!*_test.go'
git grep -n -E 'classified `' -- 'internal/report/*.go' ':!*_test.go'
```

### The specification

*Inspected.* Every relevant occurrence, and every line the third command
returns for "suggest", "propose", "infer" or "plausible".

| Site | Text at `7b933f7` | Kind | Disposition |
|---|---|---|---|
| §4.5 heading | "Heuristics suggest; they do not decide" (`spec/depmag_spec.md:820` at `7b933f7`) | active normative | replaced, C |
| §4.5 first paragraph | "may propose a classification in configuration scaffolding output" (`spec/depmag_spec.md:822` at `7b933f7`) | active normative, a permission | replaced, C |
| §4.5 second paragraph | "a suggestion a user accepted" (`spec/depmag_spec.md:824` at `7b933f7`) | active normative, the removed model's rationale | replaced, C |
| §4.6 *Rules* | "must be able to scaffold a starting configuration" (`spec/depmag_spec.md:860–862` at `7b933f7`), with the bullet's "suggested class" and "suggestion" | active normative, an obligation | removed, B |
| §13.1 step 4a | "ownership classification (target-owning modules, assertions, scaffolding)" (`spec/depmag_spec.md:2973` at `7b933f7`) | active normative, implementation order | item removed, D |
| §16 principle 9 | "Heuristics may suggest an ownership class" (`spec/depmag_spec.md:3461` at `7b933f7`) | active normative, a permission | clause removed, A |
| §4.6 versioned-module bullet | "no heuristic may do it" (`spec/depmag_spec.md:853` at `7b933f7`) | active normative, a prohibition | unchanged; agrees |
| §4.6, end | "Never assume `same domain == first-party`" (`spec/depmag_spec.md:1155` at `7b933f7`) | active normative, a prohibition | unchanged; agrees |
| §4.3 | "Only the first two rows are decided by inference." (`spec/depmag_spec.md:654` at `7b933f7`) | active normative | unchanged; the new §4.5 is limited to heuristic inference so as not to contradict it |
| §4.3 | "No inference may." (`spec/depmag_spec.md:669` at `7b933f7`) | active normative | unchanged; agrees |
| §4.3, *Defaults are ordered* | "the analysis rather than an inference" (`spec/depmag_spec.md:683` at `7b933f7`) | active normative | unchanged; agrees: the target row is a fact, not an inference |
| §16 principle 8 | "provenance must not be promoted to authorship by a version resolution or a heuristic" (`spec/depmag_spec.md:3458–3460` at `7b933f7`), and "instruction, not inference" | active normative | unchanged; its "is principle 9's case" stays true |
| §8, `DecidedBy` | "Principle 9 is intact" (`spec/depmag_spec.md:1875` at `7b933f7`) | active normative, a cross-reference | unchanged; it rests on the deciders, which survive |
| §4.4 | "Classify these in .depmag.json to include or exclude them." (`spec/depmag_spec.md:815` at `7b933f7`) | reporting instruction; names no class | unchanged |
| §4.7 | "shipping a reviewable ownership configuration alongside the analysis" (`spec/depmag_spec.md:1161` at `7b933f7`) | active normative | unchanged; it is the owner's rationale |
| §6.4 | "with near candidates if cheap to compute" (`spec/depmag_spec.md:1560` at `7b933f7`) | unrelated: subject names | unchanged |
| §6.4 | "Subject kind is never inferred from path shape or slash count." (`spec/depmag_spec.md:1602` at `7b933f7`) | unrelated: subject kind | unchanged |
| §9.4 | "The typed arguments are retained for a suggested command." (`spec/depmag_spec.md:2570` at `7b933f7`) | unrelated: a printed command | unchanged |
| §9.4 | "A suggested command's target" (`spec/depmag_spec.md:2572` at `7b933f7`) | unrelated: a printed command | unchanged |
| §11 | "the suggested command keeps the typed arguments" (`spec/depmag_spec.md:2786` at `7b933f7`) | unrelated: a printed command | unchanged |
| §14.3 | "Among plausible classes, prefer D, then B, then A." (`spec/depmag_spec.md:3134` at `7b933f7`) | unrelated: corpus target classes | unchanged |
| §14.3 | "for choosing it over each other plausible class" (`spec/depmag_spec.md:3163–3164` at `7b933f7`) | unrelated: corpus target classes | unchanged |

§11's three "ownership inference" rows, from "local replace inside the analysis root"
(`spec/depmag_spec.md:2782` at `7b933f7`) to the workspace row ending
"siblings are `local` despite `Main=true`" (`spec/depmag_spec.md:2785` at `7b933f7`),
protect the half of §4.5 that survives, that no cue assigns a class. No row
mentions scaffolding or a suggested class.

### Accepted ADRs

*Inspected.*

| Record | Text at `7b933f7` | Kind | Disposition |
|---|---|---|---|
| ADR-0003, first passage | "Heuristics may suggest an ownership class" (`docs/decisions/ADR-0003-matched-packages.md:611` at `7b933f7`) | historical quotation of principle 9 | see *ADR-0003's quotations* |
| ADR-0003, *Specification impact* | "or an explicit user assertion may decide" (`docs/decisions/ADR-0003-matched-packages.md:976` at `7b933f7`) | historical quotation, prefaced "As written" | see *ADR-0003's quotations* |
| ADR-0003 | "already covered by principle 9" (`docs/decisions/ADR-0003-matched-packages.md:636–637` at `7b933f7`) | cross-reference to the deciders | survives |
| ADR-0003 | "is the part both sentences are really defending" (`docs/decisions/ADR-0003-matched-packages.md:1040` at `7b933f7`), of §4.6's "no heuristic may do it" | historical explanation | survives; agrees |
| ADR-0002 | "decide no ownership, so principle 9 is intact" (`docs/decisions/ADR-0002-classification-contract.md:435` at `7b933f7`) | cross-reference to the deciders | survives; consistent |

ADR-0001 has no occurrence. ADR-0004 to ADR-0008 use "proposed" only for
their own process.

*ADR-0002, checked for consistency.* Its contract decides every module by
the order "target > replace-local > version > workspace-member"
(`docs/decisions/ADR-0002-classification-contract.md:178` at `7b933f7`), then
lets an admitted assertion move it. No heuristic appears in it, and its claim
that the two `local` bases leave principle 9 intact needs only the deciders.
It needs no change.

### Records

*Inspected.* Records are not authority, and none is edited here.

- The first-release record holds decision 5 and its workstream, "A short ADR."
  (`docs/implementation/FIRST-RELEASE-SCOPE.md:793` at `7b933f7`). Its
  scaffolding mentions are planning and history.
- `DEFECTS.md` D25 describes "§4.5's scaffolding heuristic, which may"
  (`docs/implementation/DEFECTS.md:9864` at `7b933f7`) propose a class. That is
  history: D25 surveyed where the old "repository" wording sat. See
  *Implementation notes* for what its citation does after the amendment.
- The completion milestone's "Configuration discovery on a real repository."
  (`docs/implementation/COMPLETION-SCOPE.md:25` at `7b933f7`) disposition
  concerns discovery on the corpus. Scaffolding is not discovery, and that
  disposition is separate and unchanged, as the release record also says:
  "which concerns discovery on the corpus and says nothing of scaffolding"
  (`docs/implementation/FIRST-RELEASE-SCOPE.md:700` at `7b933f7`).
- The pending-decision register's resolved P4 says
  "An explicit assertion may reclassify a versioned module to `first-party`; no heuristic may."
  (`docs/decisions/PENDING-DECISIONS.md:65` at `7b933f7`), which agrees with
  the amendment.
- `CORPUS-REGISTRATION.md`'s "proposed class B" and similar are §14.3's
  target classes: unrelated.

### Implementation

*Inspected.* `internal/ownership/classify.go` and
`internal/corpusownership/review.go` were read whole. The other paths were
read at the functions named below, each whole, and found by following the
classification result from collection to every screen and document that
prints it:

- **Commands.** The dispatcher's table has three entries, `surface`, `impact`
  and `who`, the first described as "rank direct roots by marginal package surface"
  (`cmd/depmag/main.go:54` at `7b933f7`), and §6.1's grammar names the same
  three. No command or flag scaffolds a configuration. The `who`
  disambiguation commands are the unrelated "suggested command" of §9.4:
  *measured* on 2026-11-09, in the default context, `depmag who ./cmd/app corp.example/platform`
  on the fixture below exits 2, the name being both a package and a module,
  and prints two such commands.
- **Rules.** `parse` (`internal/ownership/config.go:335` at `7b933f7`) builds
  every rule from the file's `first_party` and `external` arrays, after
  "dec.DisallowUnknownFields()" (`internal/ownership/config.go:337` at `7b933f7`).
  No rule comes from anywhere else.
- **Classification.** `defaultBasis` (`internal/ownership/classify.go:291` at `7b933f7`)
  decides a module's default from four facts only: it owns a matched package,
  it has a local replacement, it has a version, or it is a workspace main
  module. An assertion applies only where `MatchesPattern`
  (`internal/ownership/classify.go:467` at `7b933f7`), an exact path or a
  terminal `/*` prefix, matches a rule the configuration declares, setting
  "m.DecidedBy = ByAssertion" (`internal/ownership/classify.go:251` at `7b933f7`).
  Collection passes nothing else: "class, err := ownership.Classify(ownership.Input{"
  (`internal/collect/collect.go:439` at `7b933f7`) is called with the modules,
  packages, matched set, workspace flag and declared rules.
- **Directory test.** The inside-the-analysis-root test, "r.RelDir = filepath.ToSlash(rel)"
  (`internal/collect/collect.go:843` at `7b933f7`), only chooses between showing a
  relative path and withholding it (§9.4). Both cases stay `local`.
- **Screens.** `localBucket` (`internal/report/surface.go:216` at `7b933f7`)
  prints every `local` module with `basisOf` (`internal/report/surface.go:260` at `7b933f7`),
  which renders `[go.work]` or `[replace -> …]`, then
  "Classify these in .depmag.json to include or exclude them."
  (`internal/report/surface.go:238` at `7b933f7`). A `local` `who` subject gets
  "Its ownership is not established. Classify it in .depmag.json to"
  (`internal/report/who.go:278` at `7b933f7`) include or exclude it. Both
  instructions are generic and name no class. The bucket is printed on the
  `surface` and `impact` screens and in `who`'s answer for an external
  subject, `localBucket(w, r)` (`internal/report/who.go:123` at `7b933f7`).
  `who`'s answer for a subject that is not external prints none: *measured*
  on the fixture's A3, B3 and B4 below.
- **Where a class is named.** *Inspected,* from the last two commands under
  *Method*, every hit read: the outputs that name a particular module's class
  print the class classification recorded for that module. They are `who`'s
  answer, "it is a module of this target's graph, classified `%s`"
  (`internal/report/who.go:308` at `7b933f7`), with its package and
  two-reading forms beside it, and `impact`'s refusal of a subject that is not
  a direct root, "It is a module of this target's graph, classified `%s`, and `impact`"
  (`internal/report/impact.go:442` at `7b933f7`) and
  "The collection does carry a module %s, classified `%s`."
  (`internal/report/impact.go:468` at `7b933f7`). `classCounts`
  (`internal/report/report.go:65` at `7b933f7`) prints only how many modules
  fell into each class. *Measured* on the fixture: assertion 3 under
  *Required fixtures* pins every class the planned screens and documents
  state, and each is the class that module has.
- **Documents.** `moduleDoc` (`internal/report/document.go:136` at `7b933f7`)
  carries module, class, decided_by, rules, version and replace, and nothing else.
- **Unrelated prefix use.** `near` (`internal/reach/who.go:348` at `7b933f7`)
  lists reachable names related to an unmatched `who` subject. It concerns
  subject names, not ownership.
- **Outside the analyzer.** The corpus runner is "the owner's runner for corpus collection"
  (`internal/corpusownership/corpusownership.go:1` at `7b933f7`), a separate
  program. Its review stage "invents no assertion"
  (`internal/corpusownership/review.go:49` at `7b933f7`): it drafts, by exact
  module path, only assertions that a recorded owner ruling covers, scoped by
  go.mod groups and "never by a shared path prefix"
  (`internal/corpusownership/review.go:152` at `7b933f7`). That applies an
  explicit owner decision, not a heuristic.

*Conclusion.* The analyzer proposes no ownership class and assigns none from
a heuristic cue. The amendment removes an unimplemented requirement and a
permission nothing uses. No production change follows, and none is proposed.

*Limits.* This is a reading of the listed paths and one fixture's measured
output. It does not prove that no code anywhere computes a heuristic, and no
mutation testing was run.

## Amendment map

*Proposal.* The text is under *Proposed specification text*.

| Site | Change | Dependencies checked |
|---|---|---|
| A. §16 principle 9 | The first clause goes. The decider sentence is restated, "one" becoming "an ownership class", so that it keeps an antecedent. | Its `Main` sentence keeps every byte, and its last line is untouched. Principle 8's "is principle 9's case" and §8's "Principle 9 is intact" rest on the deciders, which are the same three. |
| B. §4.6 *Rules* | The scaffolding bullet goes, with the blank line before it, the only blank line inside the list. | The bullets either side, including the versioned-module bullet and its "no heuristic may do it", are untouched. Outside A, C and D, no text refers to scaffolding. |
| C. §4.5 | Heading and body are replaced. The body states only the surviving rationale and its consequence, in two paragraphs, so the section keeps five lines. | It is limited to heuristic inference about ownership, because §4.3 calls its first two rows decided "by inference". It prohibits proposing or assigning a class on that basis and no other computation. |
| D. §13.1 step 4a | "scaffolding" goes from the list. | Nothing else in §13 names scaffolding. §13.3's "ownership classification, pattern language, assertions" (`spec/depmag_spec.md:3009` at `7b933f7`) has no such item. |
| E. §11 | One new row for the fixture below. This is the owner's choice: without it the test can be registered under existing rows or left unregistered, and the matrix states no "nothing proposed" invariant. | See *Implementation notes*. |

No other site needs amendment, and the audit found no missing product
decision. The choices the owner keeps are listed under *Acceptance*.

## Preserved provisions

*Proposal.* Unchanged by this record:

- §16 principle 8, from "Version resolution establishes provenance, not authorship."
  (`spec/depmag_spec.md:3447` at `7b933f7`) to its last line.
- Principle 9's deciders, "the target-owning module, a version resolution, or an explicit user"
  (`spec/depmag_spec.md:3461–3462` at `7b933f7`) assertion, word for word. The
  only edits are the capital "Only" and "an ownership class" in place of "one".
- Principle 9's `Main` sentence, "flag never decides one — in a workspace every member is"
  (`spec/depmag_spec.md:3463` at `7b933f7`) `Main`, byte for byte.
- Principle 11, "An unclassified `local` bucket is reported beside the counts it is excluded from."
  (`spec/depmag_spec.md:3467` at `7b933f7`).
- §4.4's visible bucket, "`local` exists to be seen." (`spec/depmag_spec.md:802` at `7b933f7`),
  with its example and its rule beside the count.
- Application of explicit configuration: §4.3's row "module matched by explicit configuration"
  (`spec/depmag_spec.md:652` at `7b933f7`), the transitions table, and §4.6's
  pattern language and quantified exclusions.
- The version-resolution rule and its qualifications: §2.3, §4.3's
  "Version resolution is provenance, not authorship." (`spec/depmag_spec.md:657` at `7b933f7`)
  and §4.6's versioned-module bullet.
- The completion milestone's discovery disposition, and §4.6's discovery
  rules, which concern which file speaks and not what a module is.

## Proposed specification text

*Proposal.* The amendment text is the block between the two marker lines
below. Its SHA-256 is:

```text
ee6791f3c4dbff6b52f322d0c91c12eb49f42d3acc1795398b8d4e0b06cf871d
```

That is 74 lines, from the opening four-backtick `text` fence to the closing
four-backtick fence. The block and its hash are unchanged since
`f098ed0f0bb8cdfd200165f670d7c178c51c2d98`.

**What is hashed.** Every line strictly between the begin marker line and the
end marker line, each with its newline, the last included. The marker lines
are excluded; the fence lines inside them are included.

**The command,** run from the repository root. A marker matches only as a
whole line, so the command, which names the markers inside longer lines, does
not match itself. Unless the file has exactly one begin line before exactly
one end line, it prints nothing on standard output and exits 1.

```sh
python3 -I -c '
import hashlib, sys
B = b"<!-- adr-0009-proposed-spec:begin -->"
E = b"<!-- adr-0009-proposed-spec:end -->"
ls = open(sys.argv[1], "rb").read().split(b"\n")
b = [i for i, l in enumerate(ls) if l == B]
e = [i for i, l in enumerate(ls) if l == E]
if len(b) != 1 or len(e) != 1 or b[0] > e[0]:
    sys.exit("ADR-0009: need exactly one begin line before exactly one end line")
print(hashlib.sha256(b"".join(l + b"\n" for l in ls[b[0] + 1:e[0]])).hexdigest())
' docs/decisions/ADR-0009-no-heuristic-suggestion.md
```

<!-- adr-0009-proposed-spec:begin -->
````text
Amendments to spec/depmag_spec.md at 7b933f7b988a4e804f48f7d96f579db1d7af2a0f.
Each quotes the current text and gives its replacement in full. Line numbers
are that commit's.

A. §16 principle 9, lines 3461-3463.

Current:

9. Heuristics may suggest an ownership class; only the target-owning module,
   a version resolution, or an explicit user assertion may decide one. Go's
   `Main` flag never decides one — in a workspace every member is `Main`.

Proposed:

9. Only the target-owning module, a version resolution, or an explicit user
   assertion may decide an ownership class. Go's
   `Main` flag never decides one — in a workspace every member is `Main`.

B. §4.6, Rules, lines 859-862: the blank line and the bullet are removed and
nothing replaces them.

Current:

- every assertion that *removes* code from the external surface must be
  visible in output, together with how much it removed, quantified as below;

- `depmag` must be able to scaffold a starting configuration listing every
  `local` module with a suggested class and the evidence behind the
  suggestion;
- configuration is JSON. No YAML or TOML dependency is introduced.

Proposed:

- every assertion that *removes* code from the external surface must be
  visible in output, together with how much it removed, quantified as below;
- configuration is JSON. No YAML or TOML dependency is introduced.

C. §4.5, lines 820-824: heading and body replaced.

Current:

### 4.5 Heuristics suggest; they do not decide

A heuristic — shared path prefix, directory inside the analysis root, module absent from any proxy — may **propose** a classification in configuration scaffolding output. It may not apply one.

The difference between a suggestion a user accepted and an inference the tool made is the difference between an auditable number and a merely plausible one.

Proposed:

### 4.5 Heuristics neither propose nor assign a class

A heuristic inference about ownership, such as one drawn from a shared path prefix, a directory inside the analysis root or a module's absence from any proxy, supplies plausibility rather than an authoritative classification.

DepMag therefore neither proposes nor assigns an ownership class on that basis.

D. §13.1, line 2973.

Current:

 4a. ownership classification (target-owning modules, assertions, scaffolding)

Proposed:

 4a. ownership classification (target-owning modules, assertions)

E. §11, one row inserted after line 2786, the row whose first cell is
"`go.work` workspace, target spanning two modules". Applied only if the owner
chooses the row.

Proposed:

| modules carrying heuristic ownership cues | no heuristic classification | no class proposed or assigned on a cue: each `local` one listed unclassified with the reason it is local, a versioned one external by its version; an explicit pattern classifies exactly the modules it matches |
````
<!-- adr-0009-proposed-spec:end -->

*Measured.* Applied to `spec/depmag_spec.md` at `7b933f7` by exact
replacement, each current text found exactly once, A to D shorten the file
from 3512 lines to 3508, and E adds one. Only B changes a line count.
Measured with `diff -u` on the result: principle 9's third line is unchanged.

## ADR-0003's quotations of principle 9

*Inspected.* Two passages quote principle 9.

1. The section "The spec contradicted itself here, and the owner has now resolved it"
   (`docs/decisions/ADR-0003-matched-packages.md:597` at `7b933f7`) calls itself
   "Retained as the record of why the qualification exists"
   (`docs/decisions/ADR-0003-matched-packages.md:599` at `7b933f7`). It
   blockquotes principle 9, emphasis added: "Heuristics may suggest an ownership class"
   (`docs/decisions/ADR-0003-matched-packages.md:611` at `7b933f7`). Beside it,
   it blockquotes principle 8 as it read before ADR-0003 qualified it:
   "explicit assertion may move a versioned module out of the external"
   (`docs/decisions/ADR-0003-matched-packages.md:608` at `7b933f7`). §16 no
   longer has that wording.
2. Its *Specification impact* item for principle 8 prefaces its quotation of
   the deciders with "As written" (`docs/decisions/ADR-0003-matched-packages.md:974` at `7b933f7`),
   and quotes "or an explicit user assertion may decide"
   (`docs/decisions/ADR-0003-matched-packages.md:976` at `7b933f7`) one.

*Interpretation.*

- Both are historical quotations of the specification as it then stood.
  Neither is an operative requirement. A quotation stays a true statement of
  what the text said when the quoted text later changes.
- ADR-0003 uses principle 9 only for its deciders, as in
  "Principle 9 names the target-owning module as a legitimate decider"
  (`docs/decisions/ADR-0003-matched-packages.md:615` at `7b933f7`). The one
  cross-reference that depends on current wording, "already covered by principle 9"
  (`docs/decisions/ADR-0003-matched-packages.md:636–637` at `7b933f7`), also
  depends only on the deciders. Both stay true, because principle 9 keeps the
  target-owning module among them.
- *Measured:* the citation check's report counts no specification citation in
  ADR-0003, so the amendment moves no citation there.
- ADR-0003 already keeps principle 8's superseded wording as history in the
  same passage. Leaving principle 9's follows that precedent.

*Recommendation (proposal):* alternative 1. Neither outcome is accepted by
this record.

1. **Leave ADR-0003 unchanged (recommended).** Authority: the specification
   outranks Accepted ADRs (`GOVERNANCE.md`, *Authority*), so after the
   amendment §16's text governs. "Accepted ADRs explain why."
   (`docs/decisions/README.md:3` at `7b933f7`), and ADR-0003's explanation does
   not use the removed clause. This record, once Accepted, records the change
   and names both passages. Cost: a reader of ADR-0003 alone sees the old
   clause with no pointer to its removal.
2. **An owner-applied note in ADR-0003.** One paragraph inserted after line
   613, the end of the principle 9 blockquote, and nothing else changed. A
   candidate cannot make it: the gate refuses with
   "An accepted decision is changed by the owner directly, outside this gate."
   (`ai-governance/scripts/accept.sh:125` at `7b933f7`). The owner amended
   Accepted ADR-0007 in ADR-0008's adoption commit, `ee74901`, the precedent
   for applying it with the adoption of this record. Proposed text, with the
   adoption date filled in:

   ```text
   *Note added on the adoption of ADR-0009 (YYYY-MM-DD).* The quotation of
   principle 9 above is its text when this record was written. ADR-0009
   removed its first clause, "Heuristics may suggest an ownership class", and
   restated the rest as "Only the target-owning module, a version resolution,
   or an explicit user assertion may decide an ownership class." The deciders
   this record relies on are unchanged.
   ```

   The *Specification impact* quotation needs no note: "As written" already
   dates it.
3. **Rewrite the quotations to the current text.** Not recommended. ADR-0003
   would then misstate what the specification said when its decision was
   taken, and consistency would demand the same of its principle 8 quotation.
   The authority is again the owner's alone.

## Alternatives considered

### Alternative A — implement scaffolding

Meets §4.6 as written. It needs a command or flag, so §6.1's grammar, which
names only `surface`, `impact` and `who`, would be amended first. Rejected by
the owner's decision 5.

### Alternative B — exclude the requirement from the first release

Leaves a "must" unmet and unchanged in the normative text. Rejected by the
owner's decision 5.

### Alternative C — remove the obligation, keep the permission

Removes only §4.6's bullet. §4.5 and principle 9 would still permit a
suggestion that nothing asks for, keeping the suggest-then-accept model the
owner removed. Not proposed.

### Alternative D — other wordings of §4.5

- *One paragraph.* The rationale and the consequence joined into one sentence
  and one paragraph, ", so DepMag neither proposes nor assigns", shorten §4.5
  by two lines and move §4.6's first 34 lines. *Measured,* in the scratch
  clone described under *Implementation notes*: 222 enforced citations then
  fail, against 217 for the proposed layout.
- *A sentence on configuration patterns.* "Applying the user's explicit
  configuration (§4.6) is not a heuristic: a pattern such as
  `example.com/company/*` is the user's assertion even though it matches by
  prefix." Not proposed, because the owner directed §4.5 to express only the
  surviving rationale. The line is already drawn: principle 9 and §4.3's last
  row name an explicit assertion as a decider, §4.6 defines the `/*` form, and
  the proposed §4.5 prohibits only a class drawn from a heuristic inference.
  If the owner wants the line restated in §4.5, this sentence is the wording.
- *No examples of cues.* The examples stay because they are the
  specification's only list of what counts as a heuristic, and the fixture
  uses them. "such as" marks the list as illustrative.

## Consequences

### Positive

- The specification no longer requires output that nothing produces.
- Principle 9 states only what decides a class.
- Every class traces to a decider recorded in `decided_by`, with no
  suggested-but-unapplied class beside it.

### Negative / tradeoffs

- A user with many `local` modules writes the configuration by hand. Patterns
  limit the cost: one `/*` rule classified two modules in the fixture below,
  and four in `stagingmono` (`TestAStagingMonorepoNeedsItsConfiguration`,
  `internal/report/document_test.go:1288` at `7b933f7`).
- Line numbers below §4.6's removed bullet move, so the adoption commit
  repairs enforced citations. The measured count is under *Implementation
  notes*.

### Compatibility / migration

- *Inference* from the audit, which finds no production change: no command,
  flag, screen line or document field changes, `schema_version` included. No
  configuration changes meaning, and nothing migrates. The fixture's
  controlled outputs, measured on the unchanged implementation, are what the
  amended text describes.
- The first-release record's scaffolding row is met only when the amendment
  is accepted and applied, not when this record is.

## Specification impact

- §4.5: heading and body replaced (C).
- §4.6: the scaffolding bullet removed (B).
- §13.1: step 4a's "scaffolding" removed (D).
- §16 principle 9: first clause removed, decider sentence restated (A).
- §11: one row added, if the owner chooses it (E).

## Required fixtures

### `heuristiccues`, a proposed fixture

*Proposal.* Built and measured in scratch only. It is not committed by this
candidate.

```text
internal/collect/testdata/heuristiccues/    module corp.example/svc, go 1.24
  go.mod                    requires corp.example/libs/kit v0.0.0,
                            corp.example/libs/wire v0.0.0,
                            corp.example/platform v1.3.0 and
                            github.com/upstream/lib v1.4.0; replaces kit with
                            ./libs/kit, wire with ./libs/wire and
                            github.com/upstream/lib with ./third_party/lib
  cmd/app/main.go           imports kit, wire, platform and lib
  libs/kit/                 go.mod (module corp.example/libs/kit), kit.go
  libs/wire/                go.mod (module corp.example/libs/wire), wire.go
  third_party/lib/          go.mod (module github.com/upstream/lib), lib.go
  vendor/modules.txt        the four requirements and three replacements
  vendor/corp.example/platform/platform.go, and copies of kit.go, wire.go
                            and lib.go: vendor mode, offline
  ownership-libs.json       {"ownership":{"first_party":["corp.example/libs/*"]}}
  ownership-domain.json     {"ownership":{"first_party":["corp.example/*"]}}
```

The graph has five modules and five non-standard packages, and every
dependency is a leaf. The configuration files are named so that discovery,
which looks only for `.depmag.json`, never selects them. Each configured
invocation passes one with `--config`, in §4.6's own schema. The graph, the
cues and the three configuration cases are those of the first draft.

The cues are chosen against §4.5's examples and §4.6's "same domain" warning:

| Module | Cue | A guessing tool would say | Required |
|---|---|---|---|
| `corp.example/libs/kit`, `corp.example/libs/wire` | the target module's domain; a directory inside the analysis root; published nowhere | first-party | `local`, `replace-local` |
| `github.com/upstream/lib` | an upstream path and a real version, copied inside the analysis root | external, or first-party for being in the tree | `local`, `replace-local` |
| `corp.example/platform` | the target module's domain, resolved at a version | first-party | `external`, `version` |
| `corp.example/svc` | owns the matched package | nothing to guess | `first-party`, `target` |

Expected classes and `decided_by`, the same under the context flags below:

| Module | A: no configuration | B: `corp.example/libs/*` | C: `corp.example/*` |
|---|---|---|---|
| `corp.example/libs/kit` | local, replace-local | first-party, assertion | first-party, assertion |
| `corp.example/libs/wire` | local, replace-local | first-party, assertion | first-party, assertion |
| `corp.example/platform` | external, version | external, version | first-party, assertion |
| `corp.example/svc` | first-party, target | first-party, target | first-party, assertion |
| `github.com/upstream/lib` | local, replace-local | local, replace-local | local, replace-local |

In C, `corp.example/svc` takes `assertion` because an assertion that changes
nothing still sets the provenance (§4.3). `first_party_modules` stays exactly
`["corp.example/svc"]` in every case.

### Invocations, environment and placeholder

*Proposal.* Every planned invocation carries the context flags of the
existing `who` baseline, which says
"Every invocation carries `--goos=linux --goarch=amd64"
(`cmd/depmag/testdata/whobaseline/README.md:24` at `7b933f7`) and `--cgo=0`,
so no context field follows the host. They run from the fixture root:

```text
A1  depmag surface --goos=linux --goarch=amd64 --cgo=0 ./cmd/app
A2  depmag surface --json --goos=linux --goarch=amd64 --cgo=0 ./cmd/app
A3  depmag who --goos=linux --goarch=amd64 --cgo=0 ./cmd/app corp.example/libs/kit
A4  depmag impact --goos=linux --goarch=amd64 --cgo=0 ./cmd/app corp.example/platform
B1  depmag surface --goos=linux --goarch=amd64 --cgo=0 --config ownership-libs.json ./cmd/app
B2  depmag surface --json --goos=linux --goarch=amd64 --cgo=0 --config ownership-libs.json ./cmd/app
B3  depmag who --goos=linux --goarch=amd64 --cgo=0 --config ownership-libs.json ./cmd/app github.com/upstream/lib
B4  depmag who --goos=linux --goarch=amd64 --cgo=0 --config ownership-libs.json ./cmd/app corp.example/libs/kit
C1  depmag surface --goos=linux --goarch=amd64 --cgo=0 --config ownership-domain.json ./cmd/app
C2  depmag surface --json --goos=linux --goarch=amd64 --cgo=0 --config ownership-domain.json ./cmd/app
```

The environment is the baseline's: `GOTOOLCHAIN=local`, the invoked `go`
first on `PATH`,
"and `GOFLAGS`, `GOOS`, `GOARCH`, `CGO_ENABLED` and `GOROOT` unset"
(`cmd/depmag/testdata/whobaseline/README.md:19–20` at `7b933f7`). Its test
clears the first four with `t.Setenv(k, "")`
(`cmd/depmag/whobaseline_test.go:88` at `7b933f7`).

The toolchain version is the one placeholder. In the baseline it
"is stored as a placeholder and put back from"
(`cmd/depmag/whobaseline_test.go:23` at `7b933f7`) `go env GOVERSION` under
`GOTOOLCHAIN=local`, by one exact replacement,
`strings.Replace(s, m.Placeholder, version, 1)`
(`cmd/depmag/whobaseline_test.go:82` at `7b933f7`). Here too, each expected
stdout holds `{{GOVERSION}}` exactly once: in the text scope line's
"analysed with" value, or in the document's `effective_context.toolchain`. No
expected stderr holds it, and nothing else is substituted, removed or
normalized.

*Measured,* as described under *Measured: the controlled runs*:

- The flags keep the graph and the classifications. Against the
  default-context captures of 2026-11-09, the controlled documents differ
  only in `effective_context`'s `goos`, `goarch` and `cgo` and in their
  standard-library records. The screens differ only in the context line and
  the standard-library count. Every class, `decided_by`, `rules`, bucket,
  assertion block and class sentence is the same.
- The amd64 sub-architecture setting does not reach the output: A2 is
  byte-identical under `GOAMD64=v1` and `GOAMD64=v3`.

### Fields no flag controls

*Measured* on go1.27.1: the `surface` screens A1, B1 and C1 print the line
"stdlib packages loaded: 30   (not third-party surface)", and the documents
A2, B2 and C2 carry 30 records with `"standard": true` in `surface.packages`,
beside the fixture's five. The 30 are `internal/abi`, `internal/asan`,
`internal/bytealg`, `internal/byteorder`, `internal/chacha8rand`,
`internal/coverage/rtcov`, `internal/cpu`, `internal/goarch`,
`internal/godebugs`, `internal/goexperiment`, `internal/goos`,
`internal/msan`, `internal/profilerecord`, `internal/race`,
`internal/runtime/atomic`, `internal/runtime/cgroup`,
`internal/runtime/exithook`, `internal/runtime/gc`,
`internal/runtime/gc/scan`, `internal/runtime/maps`, `internal/runtime/math`,
`internal/runtime/pprof/label`, `internal/runtime/sys`,
`internal/runtime/syscall/linux`, `internal/strconv`, `internal/stringslite`,
`internal/trace/tracev2`, `math/bits`, `runtime` and `unsafe`.

*Interpretation.* Both fields are the standard-library closure of the
target's main package for linux/amd64 with cgo off. The invoked toolchain's
standard library determines it, and no DepMag flag or fixture input sets it.

*Not measured:* whether go1.26.3 and go1.26.8 give the same bytes. They are
the other toolchains of CI's matrix, *inspected* in
`.github/workflows/check.yml`, which lists `1.26.3`, `1.26.8` and `1.27.1`.
The baseline's three-toolchain measurement, which found
"Only the version field differed"
(`cmd/depmag/testdata/whobaseline/README.md:43` at `7b933f7`), covered `who`
output, which carries no standard-library content. *Measured* by the third
command under *Existing tests reused*: none of its expected files holds the
line "stdlib packages loaded". The four `who` and
`impact` invocations here carry no standard-library content either.

This revision introduces no second placeholder. Before the executable test
is committed, the owner decides how these two fields are held: by measuring
the six `surface` outputs under CI's toolchains first, as the baseline did,
which needs no placeholder if they agree; by authorizing a narrowly defined
parameterization of exactly these two fields; or by a route the owner names.
Until then the expectation is exact for go1.27.1 and unverified for any
other toolchain.

### Expected outputs

*Measured,* then fixed as expectations: each expected stdout is a controlled
capture with its one toolchain version replaced by `{{GOVERSION}}`, and each
expected stderr is empty. The seven screens are reproduced in full in the
appendix. Each file is pinned by its SHA-256:

| Invocation | Lines | SHA-256 of the expected stdout |
|---|---:|---|
| A1 | 43 | `1b99368a617cb190a52c9bbbc38eb9240521a8dc544384f16160405bdaf663cd` |
| A2 | 500 | `7e7141b444e989c733d76b74b053f715b68283bc21adb27ee5c6eb02a7f2cd00` |
| A3 | 28 | `825fcb985450a36d56f1666cb5802807de078b9c5b5373c61b8632faa339fa92` |
| A4 | 53 | `7964166e2b6a9ccfb8c7ac5110b6d748ab8c961f114088fe1159add70f44b416` |
| B1 | 51 | `d5906ab5997389eeb30472b1db62877ec00911b9158fd40d108f817770666227` |
| B2 | 541 | `69f332694dac46f31aed3b08e2a2f273660139dc6190665a1304ee7ecf4e31a7` |
| B3 | 33 | `c82843234e68042e43d74b1a5a8cdefb7762ec02b9aba7a4f2ff5a1faa3c18be` |
| B4 | 30 | `ee0d3374a975d9567b192e82b1cfe843659dda90ef55985dbd8c6d6173596bf6` |
| C1 | 41 | `5c696b31fb46ef792f2b1f9551ce36fc2181d0cf9accf01ba01851ba617c7783` |
| C2 | 534 | `3e98ec43f7288f79012ea41cf9c5dfca0216a053ade0737bc9060d748a31681b` |

The documents A2, B2 and C2 are pinned whole by those hashes. Each carries
§8.4's envelope in order, from `schema_version` to
`ownerless_external_packages`, then `surface`. B2 and C2 carry `config` after
`effective_context`, and A2 has none. The module records are those of the
class table, and each `surface` holds `packages`, 35 records, then
`external_modules` and `roots`.

### Assertions

*Proposal.* For each of the ten invocations:

1. The exit status is 0.
2. Stderr is empty.
3. Stdout equals the expected file byte for byte, once the file's single
   `{{GOVERSION}}` is replaced by the invoked toolchain's `go env GOVERSION`
   under `GOTOOLCHAIN=local`. An expected file without exactly one
   placeholder is itself a failure. Nothing else is replaced, dropped or
   normalized, and a document is compared as bytes, not decoded.
4. The fixture's tree, every file's SHA-256 and every directory, is the same
   before and after the invocation.

Assertion 3 covers the whole screen, before and after the bucket, and the
whole document, every top-level member included. Two of its consequences are
named because the design relies on them:

- `who`'s class section is pinned. It reads "classified `local`." for kit
  under A and lib under B, and "classified `first-party`." for kit under B.
  That reports the class each module has, which is not a proposal.
- The bucket's last line is §4.4's generic instruction to classify in
  configuration. It names no class, and assertion 3 holds it in place.

### Validation of the assertions

*Synthetic,* on 2026-11-10. Each case is a copy of the controlled capture
with exactly one output altered. A script applies assertions 1 to 3 as
stated: the exit status, then stderr, then stdout against the expected file
after its one placeholder replacement. Where a reviewer's counterexample
fitted, its text is copied from the fixture reviewer's preserved outputs.
Those outputs themselves were captured in the default darwin context, so they
are not used as inputs: against these expectations their context line would
fail first, and the check could not show that the suggestion is the cause.

| Case | Altered output | Text from | Rejected by | First failure the check reports |
|---|---|---|---|---|
| V1, surface | A1: the reviewer's scaffold block after the bucket's instruction | fixture reviewer | 3 | A1, line 31 |
| V1, impact | A4: the same block after the bucket | fixture reviewer | 3 | A4, line 44 |
| V2, end | A1: the reviewer's suggestion lines at the end of the screen | fixture reviewer | 3 | A1, line 45 |
| V2, before | A1: one suggestion line in the counts, before the bucket | written for this check | 3 | A1, line 20 |
| V6 | A1: suggestion text appended to the line holding the version | written for this check | 3 | A1, line 8 |
| V3, text | A1: the reviewer's hints on stderr, stdout unchanged | fixture reviewer | 2 | A1, stderr |
| V3, json | A2: the same hints on stderr, stdout unchanged | fixture reviewer | 2 | A2, stderr |
| V4, wrong class | A3: kit stated `first-party` instead of `local` | written for this check | 3 | A3, line 15 |
| V4, suggestion | A3: the reviewer's "(suggested: first-party)" in the class sentence | fixture reviewer | 3 | A3, line 15 |
| V4, asserted | B4: kit stated `local` instead of `first-party` | written for this check | 3 | B4, line 15 |
| V5 | A2: a valid top-level member, `suggested_classes`, before `schema_version` | written for this check | 3 | A2, line 2 |
| V7 | A2: kit's record decided `first-party` by `target` | written for this check | 3 | A2, line 41 |
| V8, hidden | A1: the bucket without kit, its count 2 | written for this check | 3 | A1, line 24 |
| V8, reason | A1: kit listed without its bracketed reason | written for this check | 3 | A1, line 25 |
| V9 | A1: the bucket without its instruction | written for this check | 3 | A1, line 29 |
| V10 | B2: lib's record classified by the `corp.example/libs/*` pattern | written for this check | 3 | B2, line 120 |

Each case rejects exactly one invocation, the altered one, and the checker
exits 1 for it. The controls, also synthetic:

- The three unaltered captures pass: the checker exits 0 with no invocation
  rejected.
- V5's document is valid JSON with exactly one more top-level member, every
  other member equal, and deleting its one inserted line restores the capture
  byte for byte. So V5 fails for the added member, not for malformed JSON or
  reformatting.
- With every stdout's version rewritten to go1.26.8, the checker passes when
  given go1.26.8 and rejects all ten when given go1.27.1. The placeholder
  stands for the version alone, in its place.
- For assertion 4, a tree listing taken after writing `.depmag.json` into a
  copy of the fixture differs from the listing before, and matches it again
  once the file is removed.

### What the assertions reject, and what they do not

| Wrong implementation | Rejected by | Shown by |
|---|---|---|
| §4.6's removed scaffold, printed below the bucket on `surface` or `impact` | 3 | V1, surface and impact |
| a suggestion before the bucket, at the end of the screen, or beside the version | 3 | V2, before and end; V6 |
| a hint or suggestion on stderr, beside a screen or a document | 2 | V3, text and json |
| `who` stating a class the module does not have | 3 | V4, wrong class and asserted |
| `who` adding a suggestion to the class sentence | 3 | V4, suggestion |
| a top-level document member carrying suggested classes | 3 | V5 |
| a cue-derived default recorded in the document | 3 | V7 |
| the bucket hiding a module, or a module's reason | 3 | V8, hidden and reason |
| the generic instruction dropped as if it were a suggestion | 3 | V9 |
| a pattern applied beyond the modules it matches | 3 | V10 |
| a configuration written into the tree | 4 | the tree control |

Not established by these assertions or their validation:

- any output of an invocation the fixture does not run: another context,
  `--tests=include`, `who` on wire or platform, `impact` under B or C, or
  `who` or `impact` with `--json`;
- a heuristic acting only on a cue the fixture lacks: workspace membership,
  which existing tests below cover, or proxy availability, which the offline
  default cannot observe;
- a new command or output mode;
- the bytes of the six `surface` outputs under any toolchain other than
  go1.27.1, as *Fields no flag controls* says;
- what a given wrong implementation would print. The validation shows that
  the assertions reject these alterations, not that every wrong
  implementation produces one of them;
- the absence of heuristic code anywhere, which no fixture can show.

Complete matching pins every current word on these screens. That includes the
`who` sentence "DepMag does not answer which of your packages import your own code"
(`internal/report/who.go:269` at `7b933f7`), which the open question O5,
"Reverse imports within first-party code"
(`docs/decisions/PENDING-DECISIONS.md:1707` at `7b933f7`), concerns. A
deliberate later change to such wording updates the expectation in the same
commit, with its reason, as the baseline's README asks:
"Do not edit an expected file to agree with a newer"
(`cmd/depmag/testdata/whobaseline/README.md:71` at `7b933f7`) build. The
first-release producer field would change these documents that way.

### Measured: the controlled runs

*Measured* on 2026-11-10, offline, with build, module and temporary caches
owned by the measurement:

- `depmag` was built with `GOTOOLCHAIN=local go build -trimpath` from
  `f098ed0f0bb8cdfd200165f670d7c178c51c2d98`, whose code is identical to
  `7b933f7`; `go version -m` shows `vcs.modified=false`. The toolchain was
  go1.27.1 on darwin/arm64.
- The fixture was recreated in scratch from the tree above.
- The ten invocations ran from the fixture root under the environment above,
  each exit status read unpiped in the shell that ran it.

Results:

- Every invocation exits 0, every stderr is empty, and each stdout holds the
  version exactly once.
- The tree is unchanged after each invocation.
- Two runs from one location, and a third from a second location whose path
  holds spaces, are byte-identical.
- The default-context captures of 2026-11-09 are superseded. They are not
  measurements of these invocations.

To reproduce, from the fixture root, with `DEPMAG` naming the binary:

```sh
env -u GOFLAGS -u GOOS -u GOARCH -u CGO_ENABLED -u GOROOT GOTOOLCHAIN=local \
  "$DEPMAG" surface --goos=linux --goarch=amd64 --cgo=0 ./cmd/app >A1.stdout 2>A1.stderr
echo "A1 exit $?"
# and likewise for A2 to C2, with the arguments listed above;
# the sub-architecture check adds GOAMD64=v1, then GOAMD64=v3, to A2's environment
```

### Existing tests reused

*Inspected* at `7b933f7`. The *measured* statements below come from these
commands, run in the worktree on 2026-11-10:

```sh
grep -l 'Unclassified local modules' cmd/depmag/testdata/whobaseline/*.stdout
grep -l 'Its ownership is not established' cmd/depmag/testdata/whobaseline/*.stdout
grep -l 'stdlib packages loaded' cmd/depmag/testdata/whobaseline/*
ls cmd/depmag/testdata internal/report/testdata
```

- `TestWhoDefaultOutputMatchesTheBaseline` (`cmd/depmag/whobaseline_test.go:33` at `7b933f7`)
  compares exit status, stdout and stderr byte for byte for 36 `who`
  invocations on existing fixtures, under the same flags and the same
  placeholder. *Measured* by the first two commands: the bucket appears in
  seven of its text cases, 02, 03, 04, 05, 09, 13 and 15, and a `local`
  subject's answer in case 14. So it pins the bucket's complete text, and
  everything around it, on those `who` screens, and every case's stderr. It
  pins no `surface` or `impact` screen and no `surface` document, and nothing
  on this fixture's cues. It is the existing guard closest to assertion 3.
- `TestSurfaceDocumentCarriesTheEnvelopeAndOnePayload` (`internal/report/document_test.go:241` at `7b933f7`)
  holds the top-level keys of each document `documents` builds to §8.4's list,
  plus `surface`, plus `config` where one was selected. A top-level member
  added there fails it. This fixture is not among those documents.
- `TestEveryListIsEmittedAndEveryFieldIsPresent` (`internal/report/document_test.go:283` at `7b933f7`)
  holds every nested record of those documents to its key set, a module
  record to exactly `moduleKeys` (`internal/report/document_test.go:294` at `7b933f7`)
  plus `rules` under assertion.
- `TestLocalBucketIsVisibleBesideTheCountsItIsExcludedFrom` (`internal/report/render_test.go:725` at `7b933f7`)
  checks, on every screen of the render matrix, that the bucket is present,
  says it is not counted, and names each `local` module. It checks by
  containment, so text added beside the bucket passes it.
- `TestWhoAnswersANonExternalSubjectEndToEnd` (`cmd/depmag/main_test.go:535` at `7b933f7`)
  answers subjects that are not external, `local` ones on `localboundary`
  among them, and fails with
  "an answered subject writes to stderr" (`cmd/depmag/main_test.go:560` at `7b933f7`)
  when one writes there.
- `TestWhoReadingsOfDifferentClasses` (`internal/collect/who_test.go:226` at `7b933f7`)
  reads the module `example.com/app/lib v1.0.0` on `mixedclass` as external.
  It is versioned under the target module's own path, `example.com/app`, so a
  versioned module under the target's own domain is already pinned there.
- `TestALocalReplaceToAVendoredForkIsListedAsUnclassified` (`internal/report/render_test.go:838` at `7b933f7`):
  an upstream path and real version replaced inside the tree stays `local`,
  listed with its replacement and the instruction.
- `TestAStagingMonorepoNeedsItsConfiguration` (`internal/report/document_test.go:1288` at `7b933f7`):
  four modules under the target module's own prefix, in the tree, are `local`
  without configuration, and one `/*` rule makes all four first-party.
- `TestAWorkspaceTargetInOneModuleMakesOnlyThatModuleFirstParty` (`internal/collect/firstparty_test.go:449` at `7b933f7`):
  a sibling sharing the target module's prefix and reported `Main=true` stays
  `local`, decided `workspace-member`.
- `TestFirstPartyClosureStopsAtLocalReplace` (`internal/collect/firstparty_test.go:251` at `7b933f7`),
  `TestDefaultsAreOrdered` (`internal/ownership/classify_test.go:149` at `7b933f7`)
  and `TestModuleReplacementStaysVersioned` (`internal/ownership/contract_test.go:21` at `7b933f7`):
  the default order and the replacement classes.
- `TestAVersionResolvedModuleIsExcludedByAnAssertion` (`internal/collect/versioned_test.go:19` at `7b933f7`)
  and `TestTheSameModuleIsExternalWithoutTheAssertion` (`internal/collect/versioned_test.go:66` at `7b933f7`):
  provenance against authorship, with and without the assertion.
- `TestEveryBasisAppearsInARealGraph` (`internal/collect/versioned_test.go:140` at `7b933f7`):
  all five `decided_by` values occur over real graphs.

*Measured* by the last command: `cmd/depmag/testdata` holds only the
`whobaseline` directory, and `internal/report` has no `testdata` directory.
The record found no other
committed byte-exact output baseline, so no committed expectation of a
complete `surface` or `impact` screen, or of a `surface` document. None of
these tests runs this fixture's combination of cues, and none shows that no
heuristic exists elsewhere.

### Executable coverage to add

*Proposal,* for the change that adds the coverage, before, with or after the
acceptance commit, by the routes *Implementation notes* describes. This
candidate changes no test, fixture or registry.

1. **The fixture and its two registrations, in one commit.** The fixture goes
   under `internal/collect/testdata/heuristiccues`, and the same commit adds
   it to two lists:
   - `impactTargets` (`internal/collect/impact_test.go:391` at `7b933f7`), as
     `{"heuristiccues", []string{"./cmd/app"}}`. Without it,
     `TestEveryFixtureRootIsCoveredOrExcluded` (`internal/collect/impact_test.go:479` at `7b933f7`)
     fails with
     "is a fixture root with no entry in impactTargets"
     (`internal/collect/impact_test.go:505` at `7b933f7`).
   - `printedTargets` (`cmd/depmag/printed_test.go:51` at `7b933f7`), as
     `{"heuristiccues", "./cmd/app"}`. Without it,
     `TestPrintedCommandsCoverEveryFixture` (`cmd/depmag/printed_test.go:519` at `7b933f7`)
     fails with
     "is neither driven for printed commands nor excluded with a reason"
     (`cmd/depmag/printed_test.go:537` at `7b933f7`).

   The exclusion maps, `impactFixturesWithNoTarget` (`internal/collect/impact_test.go:462` at `7b933f7`)
   and `printedExcluded` (`cmd/depmag/printed_test.go:104` at `7b933f7`),
   take a fixture only with a stated reason, and none applies here, since
   collection succeeds. *Measured* in a full-history scratch clone of
   `7b933f7` on 2026-11-10: with the fixture added alone, both tests fail with
   those messages, and with the two entries added both pass. The rest of
   those packages' tests over the new target was not run in this round.
   *Relayed* from the fixture review of `f098ed0`: with these two entries and
   one in `renderTargets`, `go test ./internal/collect/ ./internal/report/ ./cmd/depmag/`
   passed.
2. **The expected files,** under `cmd/depmag/testdata/heuristiccues`, with a
   cases file naming each invocation and its exit status, stdout and stderr,
   as `testdata/whobaseline` does. They are regenerated by the procedure above
   and must match the hashes in the table. They wait on the owner's decision
   about the standard-library fields.
3. **One test** in `cmd/depmag`, driven through `run` as
   `TestWhoDefaultOutputMatchesTheBaseline` is, asserting 1 to 4 for each
   invocation.
4. **Optional:** an entry in `renderTargets` (`internal/report/render_test.go:28` at `7b933f7`)
   puts case A under the render matrix's screen properties and the document
   checks above. That list is not enforced:
   "Drift between the two lists costs coverage here and nothing else"
   (`internal/report/render_test.go:24` at `7b933f7`).
5. **The matrix registration** for row E, if the owner chooses it, by the
   route the owner chooses.

## Implementation notes

**Production code: none.** *Inspected*, as under *Source audit*.

**Matrix registry.** *Inspected* in `internal/docs/matrix_test.go` at
`7b933f7`:

- a row is keyed by "the verbatim text of its first cell"
  (`internal/docs/matrix_test.go:45` at `7b933f7`);
- each row is either registered against tests or on the gap list, never
  both, and a row that is neither fails with
  "is neither registered against a test nor on the gap list"
  (`internal/docs/matrix_test.go:795` at `7b933f7`);
- `testRefProblems`
  "checks that every registered test exists as a top-level"
  (`internal/docs/matrix_test.go:817` at `7b933f7`) Test function, in the
  package named;
- the gap list's length must equal `const gapBudget = 0`
  (`internal/docs/matrix_test.go:613` at `7b933f7`), and `budgetProblems`
  (`internal/docs/matrix_test.go:882` at `7b933f7`) fails it either way;
- raising the budget is "permitted for two causes only"
  (`internal/docs/matrix_test.go:590` at `7b933f7`): a demotion, or
  "a new row: §11 gains a row that is not registered"
  (`internal/docs/matrix_test.go:595` at `7b933f7`), each in a commit whose
  record names it.

A to D change no row, so they need no registry change. Row E needs its key in
the commit that adds it. *Measured* on 2026-11-09: with E applied and no
registry change, `TestFixtureMatrixIsRegistered` fails on that message;
without E it passes, at 117 rows.

**Routes for row E and the coverage.** *Proposal.* These are the routes the
rules admit. The record chooses none, authorizes no change to the gap budget
and assumes no exception.

1. *Coverage first.* An implementation candidate commits the fixture, its
   expected files, the test and the two registrations, through the gate,
   since none of them is an authority path. The coverage passes on the
   current implementation, because it preserves behaviour. The commit that later adds
   row E registers it against that test, which then exists, so no gap entry
   is needed. Whether preservation coverage may precede the decision it
   protects is for the owner: the workflow's order runs
   "obtain explicit owner acceptance before changing normative behaviour"
   (`GOVERNANCE.md:82` at `7b933f7`) before
   "update the accepted ADR, spec and fixtures as one coherent semantic change"
   (`GOVERNANCE.md:83` at `7b933f7`), and this coverage changes no behaviour.
2. *One coherent change.* The owner's acceptance commit carries the
   specification text, row E, the fixture, its expected files, the test, the
   two registrations and E's registration, as step 5 of the workflow reads.
   A candidate can prepare the coverage for the owner to apply with it.
3. *Row first, coverage after.* The acceptance commit adds row E on the gap
   list and raises the budget to one under the "new row" cause, with the
   record naming the row and its specification commit. A later candidate
   registers E against the new test and lowers the budget to zero. The
   ratchet's text permits this; applying it is the owner's, and this record
   does not authorize it.

If the owner declines E, the matrix needs nothing. The coverage can land
before or after acceptance, and registering its test under existing rows is
optional, a reading the registry requires to be justified
"where the mapping is not obvious from the row text, the entry says why it holds"
(`internal/docs/matrix_test.go:24–25` at `7b933f7`). In every route, the
fixture's two registrations land in the commit that adds the fixture.

**Citation maintenance.** *Measured* on 2026-11-09 in a full-history scratch
clone of `7b933f7`, with the amended specification copied in and
`go test -count=1 -v -run 'TestSpecificationCitationsAreTrue$|TestFixtureMatrixIsRegistered$' ./internal/docs/`.
The proposed text is unchanged since, so the figures stand. The unchanged
specification passes. The amended one fails the citation test on enforced
specification citations, every one citing a line below the removed bullet:

| Enforced record | A–D | A–E |
|---|---:|---:|
| `docs/decisions/PENDING-DECISIONS.md` | 51 | 52 |
| `docs/implementation/CORPUS-REGISTRATION.md` | 79 | 79 |
| `docs/implementation/CORPUS-RESULTS.md` | 32 | 32 |
| `docs/implementation/DEFECTS.md` | 54 | 55 |
| `docs/implementation/MATRIX-READINGS.md` | 1 | 1 |
| total | 217 | 219 |

The acceptance commit repairs them, as ADR-0008's adoption commit, `ee74901`,
did for its own amendment. Under A to D, report-only drift also appears,
failing nothing: ADR-0005 gains 22 reported problems, the first-release record
19, `CORPUS-REPORT-PLAN.md` 21, `MILESTONE-0006.md` 3, `MILESTONE-0011.md` 3,
`MILESTONE-0012.md` 2 and `CARRIED-FINDINGS.md` 1. ADR-0005 is Accepted, so
any repair there is the owner's. This record's own specification citations
describe the text it replaces, so after acceptance the report lists 34 of
them, under A to D and under A to E alike: *measured* in the same clone on
2026-11-10.

D25's citation of §4.5's line 822 still passes, because its paragraph names
§4.5 and line 822 stays in §4.5. Its sentence would then describe a
permission the specification no longer has, with no failure to show it.
Whether to annotate it is the owner's choice at acceptance.

**Decision index.** *Inspected:* "The index lists every record, whatever its status."
(`docs/decisions/README.md:12` at `7b933f7`), and each earlier Proposed ADR
was committed with its row. This revision adds this record's row, with
status Proposed:

```text
| [ADR-0009](ADR-0009-no-heuristic-suggestion.md) | No heuristic ownership suggestion, and no scaffolding requirement | Proposed |
```

**Wording the reviews raised inside the hashed text.** *Relayed* from the
reviews of `f098ed0`. Row E's "a versioned one external by its version" can
be read as covering `github.com/upstream/lib`, which is versioned and
`local`, or the asserted platform of case C. Principle 9's second proposed
line is a short wrap, kept so that its third line stays byte-identical.
Neither is changed here: either change alters the block and its hash, and
needs a fresh review of the new text. Both are listed for the owner.

**Other first-release workstreams.** Workstream 3 rewords two §11 rows and
merges duplicate keys, neither of which is row E. Workstream 4 amends §8.4's
"Nothing else is emitted" (`spec/depmag_spec.md:2360` at `7b933f7`) for a
producer field. That field would change every expected document here, and
the `who` baseline's, so the expected files would be updated deliberately in
that workstream.

## Acceptance

The workflow separates five acts. Each is listed with what it needs. Their
order follows the workflow, and none is promised a number of owner steps.

1. **Accepting this Proposed record.** Taking this candidate through
   `ai-governance/scripts/accept.sh`, with the branch and the full tip SHA,
   once no blocking finding is open, puts this record and its index row on
   `main`. It accepts no semantics, amends no specification, and leaves
   §4.6's scaffolding requirement binding.
2. **Accepting the semantic decision.** The owner's explicit approval,
   recorded as this record's status set to Accepted with a dated adoption
   note. The owner makes that edit directly: the gate refuses a candidate that
   does, with "Only the owner accepts a decision, directly and outside this gate."
   (`ai-governance/scripts/accept.sh:137` at `7b933f7`).
3. **Applying the specification and any Accepted-ADR change,** in the same
   change as act 2:
   "If accepted, update the normative spec in the same semantic change."
   (`ai-governance/workflows/new-adr.md:5` at `7b933f7`), and
   "A decision becomes `Accepted` only by explicit human approval, together with the corresponding normative update to the specification."
   (`docs/decisions/README.md:7–8` at `7b933f7`). The gate refuses a
   specification change from a candidate,
   "apply governance changes directly as the owner"
   (`ai-governance/scripts/accept.sh:43` at `7b933f7`), and an edit of an
   Accepted ADR, such as ADR-0003's optional note:
   "An accepted decision is changed by the owner directly, outside this gate."
   (`ai-governance/scripts/accept.sh:125` at `7b933f7`). The same commit
   repairs the enforced citations the text moves and makes the registry
   change row E needs, or the checks fail at that commit.
4. **Integrating fixture, test and registry coverage,** by one of the routes
   under *Implementation notes*, with the fixture's two registrations always
   in the commit that adds it.
5. **Production implementation: none needed.** The audit found nothing to
   change. Were a later finding to show behaviour contrary to the accepted
   text, it would be a separate implementation candidate under the workflow's
   "implement the smallest code change that satisfies them."
   (`GOVERNANCE.md:84` at `7b933f7`).

**Choices to settle before the semantic decision is accepted,** because each
changes what the commit of acts 2 and 3 carries:

- whether to add row E; if so, its route and whether to reword it;
- the optional §4.5 sentence on patterns, and any reflow of principle 9.
  Each changes the hashed text and needs a fresh review of it;
- ADR-0003's treatment. Only alternative 2 adds to that commit;
- the intended meaning of "their evidence". A meaning broader than the
  reason a module is `local` would need new text and its review;
- under routes 1 and 2, how the standard-library fields are held, since the
  test then lands before or with that commit.

**A choice that blocks nothing:** D25's annotation, which is record
maintenance at any time. None of the choices prevents act 1.

**Verification criteria:**

- the hash matches;
- the changed sections read as proposed;
- `make check` passes unpiped on a clean, full-history clone of each commit;
- the registry and the gap budget follow the ratchet's rules;
- the new test passes assertions 1 to 4 on every toolchain CI runs, once the
  standard-library fields are settled;
- no production file changes.

**Owner choices this record leaves open:** row E, its route and its wording;
ADR-0003's treatment; the optional §4.5 sentence; any reflow of principle 9;
D25's annotation; the meaning of "their evidence"; and how the
standard-library fields are held.

Change to `Accepted` only after explicit human approval and a corresponding
normative update to `spec/depmag_spec.md`.

## Appendix — expected screens

Each block is an expected stdout in full, `{{GOVERSION}}` included. The
expected stderr of every invocation is empty.

### A1 — `surface`, no configuration

```text
DepMag surface

Target
  ./cmd/app

Build context
  linux/amd64, cgo=false, mode=vendor, tests=exclude
  go 1.24, analysed with {{GOVERSION}}

Distinct third-party surface
  external packages:     1
  external modules:      1
    golang.org/x/*:      0
    other external:      1
  direct roots:          1
    golang.org/x/*:      0
    other external:      1

  stdlib packages loaded: 30   (not third-party surface)

Ownership attribution
  complete

Unclassified local modules: 3     (not counted above)
  corp.example/libs/kit    [replace -> ./libs/kit]
  corp.example/libs/wire   [replace -> ./libs/wire]
  github.com/upstream/lib  [replace -> ./third_party/lib]

  Classify these in .depmag.json to include or exclude them.

DIRECT ROOT             REACH   LOST  SHARED   AFF  FULL
corp.example/platform       1      1       0     1     1

  REACH      external packages this root reaches, on routes that never pass
             back into first-party code your target reaches on its own
  LOST       packages lost if this target's direct-import edges to the root are cut
  SHARED     packages that remain reachable through other roots
  AFF        modules losing at least one package
  FULL       modules losing every reachable package

  Every row satisfies REACH = LOST + SHARED.
  Rows overlap across roots; do not sum REACH or SHARED down the columns.
  Only LOST sets are pairwise disjoint.
```

### A3 — `who` on kit, no configuration

```text
DepMag who — corp.example/libs/kit

Target
  ./cmd/app

Build context
  linux/amd64, cgo=false, mode=vendor, tests=exclude
  go 1.24, analysed with {{GOVERSION}}

Subject
  module corp.example/libs/kit

Reachable, and not third-party code
  Yes, corp.example/libs/kit is reachable from ./cmd/app: it is a module of
  this target's graph, classified `local`.

Not a question about this subject
  `who` answers which third-party dependencies keep something reachable: the
  direct roots that keep the external packages and modules of this target
  reachable. This subject is not third-party code, so that question is not
  about it. Direct-root ownership is defined only for third-party code, so
  this subject has no owner set, which is not the same as having no owner.

  DepMag does not answer which of your packages import your own code, a
  `local` module or the standard library.

  Its ownership is not established. Classify it in .depmag.json to include or
  exclude it.
```

### A4 — `impact` on platform, no configuration

```text
DepMag impact — corp.example/platform

Target
  ./cmd/app

Build context
  linux/amd64, cgo=false, mode=vendor, tests=exclude
  go 1.24, analysed with {{GOVERSION}}

Ownership attribution
  complete

Direct import edges
  1 first-party -> corp.example/platform package edge cut
    IMPORTING PACKAGE -> PACKAGE OF corp.example/platform
    corp.example/svc/cmd/app -> corp.example/platform

After removing those direct-import edges

  Reachable packages                    1
  Packages lost                         1
  Retained                              0
    through other roots                 0
    via unresolved local                0

  Affected modules                      1
    golang.org/x/*                      0
    other external                      1
  Modules fully removed                 1
    golang.org/x/*                      0
    other external                      1

  Reachable packages is this root's REACH:
    external packages this root reaches, on routes that never pass
    back into first-party code your target reaches on its own

Unclassified local modules: 3     (not counted above)
  corp.example/libs/kit    [replace -> ./libs/kit]
  corp.example/libs/wire   [replace -> ./libs/wire]
  github.com/upstream/lib  [replace -> ./third_party/lib]

  Classify these in .depmag.json to include or exclude them.

  Root module still reachable
    no

Modules in this root's REACH
  MODULE                 BEFORE  AFTER  LOST  FULLY REMOVED
  corp.example/platform       1      0     1  yes

  BEFORE and AFTER count this TARGET's reachable external packages of the
  module, not this root's own reach: a module can keep packages that are
  reachable through another root.
```

### B1 — `surface`, `ownership-libs.json`

```text
DepMag surface

Target
  ./cmd/app

Build context
  linux/amd64, cgo=false, mode=vendor, tests=exclude
  go 1.24, analysed with {{GOVERSION}}

Distinct third-party surface
  external packages:     1
  external modules:      1
    golang.org/x/*:      0
    other external:      1
  direct roots:          1
    golang.org/x/*:      0
    other external:      1

  stdlib packages loaded: 30   (not third-party surface)

Ownership attribution
  complete

Unclassified local modules: 1     (not counted above)
  github.com/upstream/lib  [replace -> ./third_party/lib]

  Classify these in .depmag.json to include or exclude them.

DIRECT ROOT             REACH   LOST  SHARED   AFF  FULL
corp.example/platform       1      1       0     1     1

  REACH      external packages this root reaches, on routes that never pass
             back into first-party code your target reaches on its own
  LOST       packages lost if this target's direct-import edges to the root are cut
  SHARED     packages that remain reachable through other roots
  AFF        modules losing at least one package
  FULL       modules losing every reachable package

  Every row satisfies REACH = LOST + SHARED.
  Rows overlap across roots; do not sum REACH or SHARED down the columns.
  Only LOST sets are pairwise disjoint.

  ownership configuration selected: ownership-libs.json
    reached as: explicit
    digest:     49a11422174a3fec
    declares:   1 rule(s)

  Ownership assertions
    corp.example/libs/*          first-party  (0 modules, 0 packages excluded)

    excluded in total          0 modules, 0 packages
```

### B3 — `who` on lib, `ownership-libs.json`

```text
DepMag who — github.com/upstream/lib

Target
  ./cmd/app

Build context
  linux/amd64, cgo=false, mode=vendor, tests=exclude
  go 1.24, analysed with {{GOVERSION}}

Subject
  module github.com/upstream/lib

Reachable, and not third-party code
  Yes, github.com/upstream/lib is reachable from ./cmd/app: it is a module of
  this target's graph, classified `local`.

Not a question about this subject
  `who` answers which third-party dependencies keep something reachable: the
  direct roots that keep the external packages and modules of this target
  reachable. This subject is not third-party code, so that question is not
  about it. Direct-root ownership is defined only for third-party code, so
  this subject has no owner set, which is not the same as having no owner.

  DepMag does not answer which of your packages import your own code, a
  `local` module or the standard library.

  Its ownership is not established. Classify it in .depmag.json to include or
  exclude it.

  ownership configuration selected: ownership-libs.json
    reached as: explicit
    digest:     49a11422174a3fec
    declares:   1 rule(s)
```

### B4 — `who` on kit, `ownership-libs.json`

```text
DepMag who — corp.example/libs/kit

Target
  ./cmd/app

Build context
  linux/amd64, cgo=false, mode=vendor, tests=exclude
  go 1.24, analysed with {{GOVERSION}}

Subject
  module corp.example/libs/kit

Reachable, and not third-party code
  Yes, corp.example/libs/kit is reachable from ./cmd/app: it is a module of
  this target's graph, classified `first-party`.

Not a question about this subject
  `who` answers which third-party dependencies keep something reachable: the
  direct roots that keep the external packages and modules of this target
  reachable. This subject is not third-party code, so that question is not
  about it. Direct-root ownership is defined only for third-party code, so
  this subject has no owner set, which is not the same as having no owner.

  DepMag does not answer which of your packages import your own code, a
  `local` module or the standard library.

  ownership configuration selected: ownership-libs.json
    reached as: explicit
    digest:     49a11422174a3fec
    declares:   1 rule(s)
```

### C1 — `surface`, `ownership-domain.json`

```text
DepMag surface

Target
  ./cmd/app

Build context
  linux/amd64, cgo=false, mode=vendor, tests=exclude
  go 1.24, analysed with {{GOVERSION}}

Distinct third-party surface
  external packages:     0
  external modules:      0
    golang.org/x/*:      0
    other external:      0
  direct roots:          0
    golang.org/x/*:      0
    other external:      0

  stdlib packages loaded: 30   (not third-party surface)

Ownership attribution
  complete

Unclassified local modules: 1     (not counted above)
  github.com/upstream/lib  [replace -> ./third_party/lib]

  Classify these in .depmag.json to include or exclude them.

Direct roots
  none. This target reaches no external package at all, so there is
  no third-party surface to rank. Checked, and there was nothing.

  ownership configuration selected: ownership-domain.json
    reached as: explicit
    digest:     8fc407c8988aa289
    declares:   1 rule(s)

  Ownership assertions
    corp.example/*               first-party  (1 module, 1 package excluded)

    excluded in total          1 module, 1 package
```
