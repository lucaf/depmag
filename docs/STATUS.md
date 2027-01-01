# Status

What is open in DepMag now. *Product questions* are about the tool, its
specification, tests and documents. *Process questions* are about how changes to
it are made and checked. In each section, what waits on the owner comes first,
then the work for a candidate, a change prepared for `main`.

An entry opens with the problem. What is seen follows, then the next step and
whose it is, and last, in brackets, the entry's old ID or title and one link to
its record. "§" is a section of the
[specification](../spec/depmag_spec.md), an "ADR" one of the
[decision records](decisions/README.md), and a "fixture" a small Go project that
the tests run on, in `internal/collect/testdata`.

An entry is deleted when it closes; its history stays in Git. For a verified
defect it records the reproduction. An inference, or a coverage gap, which is
something that no test or check covers, is labelled as one. "Measured" marks
what the writer ran, "by reading" what the writer only read in the code, and
"relayed" what the writer credits only to another session or review: the
record's writer for a claim carried from a record, and the entry's writer for a
claim that no record holds.

Entry IDs such as D27 and O9, here and in code, tests, ADRs and the frozen
records, refer to
[DEFECTS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md)
and
[PENDING-DECISIONS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md),
read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`;
closed entries and rulings are read there.
Use that commit to look up an entry by its ID. For a citation of one of their
lines that names no commit, verify the cited passage in Git history before
relying on the line number.

## Product questions

- **Five of §14.6's seven continuation criteria are not evaluated.** Package
  against module ranking, edge-removal impact against subtree size, surprising
  package surface, shared ownership's effect on removal conclusions, and if
  reverse ownership speeds up tracing.
  *Next, the owner:* decide which to define and measure, if any.
  (O11, 2026-12-24, question 1, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md#146-continuation-criteria))
- **What share of repositories makes a criterion "common" is not defined.**
  §14.6's criteria for continuing DepMag use that word, so whether target
  scoping's measured share of repositories is common is not evaluated.
  *Next, the owner:* rule the share, or rule that none is needed.
  (O11, 2026-12-24, question 2; corpus report, Findings 3, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md#findings))
- **Some of the conditions for reconsidering DepMag are not evaluated.** Of
  those in §14.6, this entry covers only A and B, which are one condition and
  must both hold, and "target scoping rarely changes conclusions", where
  "conclusions" has no definition.
  *Next, the owner:* decide this together with O11's question 1, above.
  (O11, 2026-12-24, question 3, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md?plain=1#L1382))
- **It is not ruled whether repositories with and without an ownership
  configuration may share one figure.** So every figure that combines the two
  kinds of application repository is conditional.
  *Next, the owner:* rule it.
  (Corpus report, Findings 1, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md#findings))
- **A summary of a repository's ratios is mentioned and never defined.** §14.5
  defines the ratios, whole repository against one target. It and ADR-0005
  mention a summary of them, and neither says what that is.
  *Next, the owner:* define it, or remove the mention.
  (Corpus report, Findings 2, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md#findings))
- **It is not ruled where a repository with an empty ownership configuration
  counts.** When repositories with and without a configuration are reported
  apart, either group could take one whose verified configuration declares no
  rule.
  *Next, the owner:* rule it together with the corpus report's Findings 1,
  above.
  (Corpus report, Findings 5, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md#findings))
- **It is not decided whether DepMag answers which of your own packages import
  a given one of your own.** The specification's purpose (§1) limits it to
  third-party code.
  *Next, the owner:* widen §1's scope, or drop the question.
  (O5, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md#o5--reverse-imports-within-first-party-code--open))
- **It is not decided whether DepMag outputs a graph that other tools can
  draw.**
  *Next, the owner:* decide it; a yes needs a decision record (ADR).
  (O6, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md#o6--graph-format-output--open))
- **It is open whether a repository on a Windows drive, reached through WSL's
  mount, is in scope.** §15.1, on hosts, does not say. No release was verified
  under WSL, and what the Windows path handling is for on a POSIX host is
  undetermined.
  *Next, the owner:* rule it in scope, out of scope or deferred.
  (O9, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md#o9--whether-a-repository-under-wsls-windows-drive-mount-is-in-scope--open))
- **ADR-0003 still assumes a limit that DepMag no longer has.** Its Alternative
  D and its §4.3.1 example assume that DepMag cannot run from a pure workspace
  root, one with a `go.work` and no `go.mod`. It can since `b03d7aa`.
  *Next, the owner:* revisit both in ADR-0003.
  (D2, its residue, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d2--the-tool-cannot-run-from-a-pure-workspace-root))
- **Two texts rest on a fixture that does not show their point.** ADR-0003's
  fixture 5 and §11's `all` row say what `all` would give if not refused.
  `versioned` does not show it: its own configuration makes the dependency
  first-party. `vendorplain` does.
  *Next, the owner:* correct both.
  (D38, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d38--adr-0003-names-a-fixture-on-which-the-counterfactual-it-calls-decisive-does-not-discriminate))
- **The specification ranks even an unused `replace` above workspace
  membership.** This order in §4.3 sets the reason recorded for a module's
  class, `replace-local` or `workspace-member`. The ruled edit, to count only a
  `replace` in use, is not applied, and the reason in §11's "staging-module
  monorepo" row waits on it.
  *Next, the owner:* apply it to §4.3.
  (D42, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L9802))
- **Three patterns' errors name the unavailable module only in a progress
  line.** They are `./nosuch`, `./empty` and `./nosuch/...`, given beside a
  pattern whose load failed. Whether that says what is missing, as §9.2
  requires, is not ruled.
  *Next, the owner:* rule it.
  (D62, §9.2, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L2453))
- **It is not ruled whether three kinds of pattern match no package.** They are
  a nested module's directory, a missing import path of the main module, and
  `./...` from a pure `go.work` root, one with no `go.mod`.
  *Next, the owner:* rule each.
  (D62, §4.3.1, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L2325))
- **A result does not record which `GOFLAGS` entries DepMag dropped.** The
  warning does not say which of them change the graph. Those that change none,
  such as `-work`, are not "preserved" as §2.2.1 and §9.3 say.
  *Next, the owner:* decide what a result records, and amend the two sections
  or the behaviour.
  (D43, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L4395))
- **DepMag runs even where `go list` refuses a `GOFLAGS` entry that DepMag
  drops.** It analyses, with a warning. Measured on `sharedmodule`: `-toolexec`
  with no value, `-e=maybe` and the unknown `-bogus` each exit 0.
  *Next, the owner:* decide whether DepMag refuses them, which needs the Go
  command's list of flags.
  (D47, dropped flags, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L9127))
- **One build tag and two build tags can look the same on the screen.** One tag
  holding a no-break space, and the two tags of `--tags=a,b`, both read as
  `tags: [a b]`. The JSON document tells them apart.
  *Next, the owner:* decide whether the screen quotes tags.
  (D47, tags on screen, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L9157))
- **An invalid byte in a build tag is shown as another character.** An invalid
  UTF-8 byte in a tag from `GOFLAGS` is shown as U+FFFD (relayed, for
  `-tags=a`, the byte 0xFF and `b`). Whether that meets §9.4's "with its bytes
  unchanged" is not ruled.
  *Next, the owner:* rule it.
  (Carried, 2026-12-21: invalid byte in a tag, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#the-release-candidates-rel1-and-rel2-carried-on-2026-12-21))
- **The specification does not say that DepMag refuses some workspace runs.**
  They are the runs that need a write to `go.work.sum`.
  *Next, the owner:* add the sentence.
  (Carried, 2026-12-21: D53's rule, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#the-release-candidates-rel1-and-rel2-carried-on-2026-12-21))
- **The specification uses two terms about vendoring without defining them.**
  They are "vendor context" in §9.3 and "vendored repository" in §11. D16's
  reading is that a vendor directory which the Go command does not use is no
  vendor context.
  *Next, the owner:* define them, or accept that reading.
  (D16, terms, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L8028))
- **The screen leaves a blank where it withholds a path.**
  `GOFLAGS=-overlay=FILE depmag surface TARGET`, with FILE outside the analysis
  root, prints `overlay:  (digest)`: a blank where the path would be, and no
  word that it is withheld. `-modfile` does the same.
  *Next, the owner:* decide how the screen says so.
  (D27, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L999))
- **A replacement by the root directory is shown as `[replace -> ./.]`.** It is
  one whose directory is the analysis root; measured with `replace x => ../` in
  a member of a `go.work` at the root. No rule is broken.
  *Next, the owner:* choose another form, or close it.
  (D28, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d28--a-replacement-whose-directory-is-the-analysis-root-is-shown-as-))
- **DepMag can garble a path in a Go error message.** There the sanitizer also
  rewrites the analysis root inside a longer path. On macOS, run from a module
  under `/tmp`, `surface` with its `/private/tmp` spelling of `cmd/app` fails
  naming `/private./cmd/app`.
  *Next, the owner:* decide whether to repair it.
  (D34, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d34--the-diagnostic-sanitizer-rewrites-the-root-inside-a-longer-path))
- **A summary function labels a count wrongly.** `report.Summary`, which only
  tests call, prints "packages reachable" for a count of every package loaded,
  reachable or not. Shown on `matchednotreachable`.
  *Next, the owner:* relabel it, narrow the count, or remove the function.
  (D15, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d15--summary-labels-countspackages-packages-reachable-and-that-set-is-a-proper-superset-of-reachablet-g))
- **It is open whether exit 2 suits a name that `who` finds ambiguous.** `who`
  exits 2 for a name with one external reading and one that is not. That
  behaviour is defined. Open is only whether exit 2 fits, since the question is
  well formed and §6.1 calls 2 "analysis or configuration error".
  *Next, the owner:* say whether it fits.
  (D6, exit 2, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L11532))
- **The specification's sketch of the graph does not match the code.** In §8,
  `Graph` has `Packages` and `Reverse` where the code has `Edges`.
  *Next, the owner:* correct the sketch.
  (Milestone 4, follow-up 7, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0004.md?plain=1#L315))
- **The specification lists two steps in the wrong order.** §13.1 puts owner
  sets before the entry edges they are computed from.
  *Next, the owner:* correct the order.
  (Milestone 4, follow-up 10, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0004.md?plain=1#L329))
- **An example in the specification shows a label that the tool does not
  print.** §5.1's example prints `stdlib packages reachable: 119`; the tool
  prints `stdlib packages loaded`.
  *Next, the owner:* correct the example.
  (Milestone 10, follow-up 1, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0010.md#known-follow-ups-not-acted-on))
- **The specification's validation format and the `--json` document give the
  target differently.** §14.4's observation gives `target` as a string, the
  document as a list.
  *Next, the owner:* align §14.4, or say that it is a separate format.
  (Milestone 11, §14.4's target, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md#plain-list))
- **The specification names one exception where there are two.** §10.3 calls
  `matched_packages` "the stated exception", though `packages` is one too.
  *Next, the owner:* correct the sentence.
  (Milestone 11, §10.3, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L1104))
- **The specification says too much in "Go's `Main` flag, which decides
  nothing".** That sentence of §8.4 should say that the flag decides no class:
  it selects the `workspace-member` basis.
  *Next, the owner:* correct the sentence.
  (Milestone 11, `Main`, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L1101))
- **The rule for finding a package's owners has two gaps.** §8.4's lists of the
  document fields it covers, and of those it does not, both omit a package
  `subject`. It leaves out edges and paths as "not projected" (not cut to the
  test-only surface), a reason only under `--tests=only`.
  *Next, the owner:* complete both, or accept them.
  (Milestone 11, the `owners(p)` join, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L989))
- **No rule is named for comparing results whose targets differ.** For each
  other part of a result's identity, §8.4 names the section that rules how
  results compare. For `target` and `matched_packages` it names none.
  *Next, the owner:* name the rule, or say that there is none.
  (Milestone 11, comparing targets, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L1001))
- **The specification leaves out what `who` reads for one of its notes.** §8.4
  lists what the screens read beyond their payload, and not what `who` reads
  for its note that a module "is itself a direct root".
  *Next, the owner:* add it to the list, or accept the omission.
  (Milestone 11, `who`'s direct-root note, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L1116))
- **Two statements in the specification are too broad.** §8.4 says that no
  `impact` or `who` payload gives a package's module, though a module subject's
  `distinct_packages` and an entry edge's head do; and that `impact` carries no
  owner sets, beside its `root_owners_after`.
  *Next, the owner:* tighten both, or accept them.
  (Milestone 11, §8.4's loose wording, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L998))
- **No rule says how two results compare when their declared Go versions
  differ.** Both, `declared_go` and `declared_toolchain`, are in
  `effective_context`, so in what identifies a result, but not in §2.2's list
  of the inputs that affect the graph, which the rule for comparing results
  goes by.
  *Next, the owner:* rule it.
  (Milestone 11, declared versions, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L983))
- **A document does not show that the source tree changed between two runs.**
  So two documents with one target and context may describe different graphs.
  *Next, the owner:* say so in §8.4, or accept it.
  (Milestone 11, edited trees, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md#plain-list))
- **Two accepted decision records do not say when they were accepted.**
  ADR-0004 and ADR-0006 are Accepted, give no acceptance date, and keep "Change
  to `Accepted` only after".
  *Next, the owner:* add the dates and correct the sections, or accept them.
  (Carried, 27: acceptance dates, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#further-findings-of-r5-on-patch-r5))
- **A decision record cites an outside draft without saying when it was
  checked.** ADR-0006 cites a superseded draft kept outside the repository and
  does not say when that was checked.
  *Next, the owner:* date it, or accept it.
  (Carried, 16: ADR-0006, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#authority-presentation))
- **A decision record leaves out a limit on how to recognise an old result.**
  ADR-0006 says that package IDs with a bracketed part can tell one apart. It
  does not say that a result with tests loaded has them too, for the copies of
  packages built for a test.
  *Next, the owner:* add the limit, or accept it.
  (Carried, 20: ADR-0006, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#further-observations-of-r4-sr-on-patch-r4))
- **A decision record says package IDs where a result holds package paths.**
  ADR-0006 speaks of package IDs in a root's reachable and lost sets, which
  hold package paths.
  *Next, the owner:* correct it, or accept it.
  (Carried, 21: ADR-0006, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#further-observations-of-r4-sr-on-patch-r4))
- **A sentence in a decision record stands apart from what it refers to.**
  ADR-0006's "This is the position of any behavioural correction" is a sentence
  away from what "This" means.
  *Next, the owner:* move it, or accept it.
  (Carried, 22: ADR-0006, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#further-observations-of-r4-sr-on-patch-r4))
- **A decision record uses the word "quoted" loosely.** ADR-0006's "Quoted
  profile paths" does not mean it in the Go command's sense.
  *Next, the owner:* reword it, or accept it.
  (Carried, 23: ADR-0006, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#further-observations-of-r4-sr-on-patch-r4))
- **A note on a decision record is mentioned, but its content is missing.** The
  record names an annotation to ADR-0012 without what it says.
  *Next, the owner:* supply it, or drop it.
  (Carried, 2026-12-21: ADR-0012, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#the-release-candidates-rel1-and-rel2-carried-on-2026-12-21))
- **`who --all-paths` does not mark which listed path the default output
  shows.** A marker is optional.
  *Next, the owner:* adopt a marker, or drop it.
  (Completion scope: default path, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/COMPLETION-SCOPE.md#follow-ups-outside-this-milestone))
- **`go install` works where it was tried, but is not a supported way to
  install DepMag.** It has no approved verification plan.
  *Next, the owner:* approve a plan, or leave it unsupported.
  (Release v0.2.0: `go install`, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.2.0.md#gaps))
- **The checks of release v0.3.0 ran only part of DepMag.** *Coverage gap.*
  They ran it with no arguments and as `surface` only, never as `impact` or
  `who`, only on the README's example and one fixture, and with one Go version,
  1.27.1.
  *Next, the owner:* decide which commands, targets and versions the next
  release runs.
  (Release v0.3.0: narrow coverage, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.3.0.md#gaps))
- **Some builds were not tried for release v0.3.0.** *Coverage gap.* They are
  `go install`; a build with Go 1.26.3 and linux/amd64, both outside CI;
  darwin/amd64; and a binary analysing with another Go version than the one
  that built it.
  *Next, the owner:* choose what the next release runs.
  (Release v0.3.0: builds not run, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.3.0.md#gaps))
- **DepMag was not run on Linux with the musl C library.** *Coverage gap.*
  Release v0.2.0 did not run it, and no later record shows a run.
  *Next, the owner:* decide whether the next release runs it.
  (Release v0.2.0: musl, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.2.0.md#gaps))
- **Two builds of the same release are not identical.** Two builds of one tag
  with one toolchain and image have different SHA-256 checksums, and the cause
  was not looked for.
  *Next, the owner:* ask for the cause, or drop it.
  (Release v0.2.0: differing builds, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.2.0.md?plain=1#L147))
- **Reporting an ID conflict beside another error is tested in one place
  only.** *Coverage gap.* The conflict is two packages listed under one ID. The
  one place tested is the check for a pattern that matches no package. By
  reading, no other place where the two could meet is reachable today.
  *Next, the owner:* accept it, or ask for tests on constructed records.
  (D60, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L7248))
- **One kind of `who` answer escapes the tests' checks on what it may show.**
  *Coverage gap.* The checks for a non-external answer never run on the answer
  for a name whose two readings are both non-external.
  *Next, the owner:* decide whether to run them there; one call does it.
  (D6, N1, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L11480))
- **It is unverified that the workspace fixtures' vendor lists are what Go
  writes.** The files are `vendor/modules.txt`, and the command is `go work
  vendor`; offline it cannot run.
  *Next, the owner:* run it with the network on, or accept them.
  (D6, vendored workspaces, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L11458))
- **"Retained" means two things on two screens.** `RETAINED` on `surface`
  counts what another root keeps, with `VIA-LOCAL` or `NO-ROOT` beside it.
  `Retained` on `impact` is the sum of the two.
  *Next, the owner:* choose one meaning, or accept two.
  (Milestone 9, follow-up 9, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0009.md#known-follow-ups))
- **The release notes say more than the owner's policy for 0.x versions.**
  Their "A release that changes one says so in its notes" goes beyond the
  owner's wording. Published notes keep their text.
  *Next, the owner:* decide whether the next notes say it.
  (Carried, 2026-12-21: the 0.x sentence, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#the-release-candidate-rel3-carried-on-2026-12-21))
- **Equal tool tags in another order are refused.** In a workspace `go list -m`
  prints them for each member, and DepMag compares the lines before it sorts the
  tags. By reading `cmd/go/internal/list/list.go` of go1.26.3, go1.26.8 and
  go1.27.1, a run prints one build context for every member. *Inferred:* another
  version could print two orders.
  *Next, the owner:* adopt or reject comparing the sorted lists.
  (ADR-0018, [record](decisions/ADR-0018-tool-tags-in-the-build-context.md#how-the-sources-were-chosen))
- **An invalid byte in `GOFLAGS` may be changed before the Go command sees
  it.** *Inferred.* An entry that DepMag passes on may reach the Go command
  with U+FFFD in place of the byte.
  *Next, a candidate:* measure it.
  (Carried, 2026-12-21: invalid bytes passed on, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L910))
- **A summary function gives a module count without its breakdown.**
  `report.Summary` prints an external module count without the split between
  `golang.org/x` and other modules in §5.2. Only tests call it.
  *Next, a candidate:* split the count if `Summary` gains a caller; removing it
  for D15 closes this too.
  (Milestone 10, follow-up 5, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0010.md#known-follow-ups-not-acted-on))
- **DepMag gives wrong advice on a missing `go.sum` entry.** It advises
  `--allow-download`, untried in the release run. Measured since on
  `missingdep`, with its module in a file proxy: with or without the flag,
  `surface .` exits 2 on that entry. With a complete `go.sum` the flag works.
  *Next, a candidate:* drop or correct it.
  (Release v0.3.0: wrong advice, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.3.0.md#observations))
- **An error says that an argument follows the others when it is the first.**
  `depmag impact -- -x ROOT` is refused because "-x" "follows the arguments",
  though it is the first of them.
  *Next, a candidate:* correct the message.
  (Carried: D17's leading dash, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#d17-leading-dash-diagnostic))
- **`impact` leaves out part of what it checked when it refuses a subject.**
  For a subject that matches nothing, its message says what it checked and
  leaves out the package paths that it also scans.
  *Next, a candidate:* complete the text.
  (Carried: NEW-2, `impact`'s "Checked:", [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#new-2-the-checked-explanation-in-impacts-final-branch))
- **`impact` can drop an unexpected error.** Its helper `notExternalModule`
  drops any error of `who` but the one it looks for. The reviews named no
  source for one but a broken invariant (relayed).
  *Next, a candidate:* report the error, or say why not.
  (Carried: NIT-4, a dropped error, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#nit-4-an-error-notexternalmodule-does-not-report))
- **The refusal of an `-overlay` beside a workspace explains too little.** It
  says that the `go.work` was detected, `go.work (detected)`, even when
  `GOWORK` names the file. It does not say what it prevents, a write to
  `go.work.sum`, or the way out, `GOWORK=off` or no `-overlay`.
  *Next, a candidate:* correct the message, and test it.
  (D53, wording, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L8085))
- **The merge of exclusions under `--tests=only` is untested.** *Coverage gap.*
  No test covers it; the merge is by package path.
  *Next, a candidate:* add one.
  (D6, exclusion merge, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L10396))
- **Part of the note that `--tests=only` prints is untested.** *Coverage gap.*
  The note, the projection statement, says which figures cover the test-only
  surface alone. No test checks what it says of the assertion and
  unclassified-local blocks.
  *Next, a candidate:* add one.
  (D6, projection statement, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L10397))
- **`impact`'s refusal gives a package count without saying what it covers.**
  Under `--tests=only` it counts over the whole graph with tests loaded, where
  `surface` prints the count for the test-only surface.
  *Next, a candidate:* name the basis.
  (D6, `impact`'s refusal, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L10398))
- **A code comment is wrong about how a set is keyed.** The comment on
  `ExcludedPackages` says "by underlying path" of a set that is keyed by node
  until `ReportByPath`.
  *Next, a candidate:* correct the comment.
  (D6, `ExcludedPackages`, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L10400))
- **An internal error lacks its usual prefix.** The error of `aggregateWho`
  does not have "internal invariant violated".
  *Next, a candidate:* add it.
  (D6, `aggregateWho`, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L10401))
- **A sort that ignored letter case would go unnoticed.** *Coverage gap.* No
  test fails when scopecheck, which compares two `surface` documents, sorts
  pairs without regard to case, by root or by package, although ADR-0005
  requires byte order.
  *Next, a candidate:* add a case for each.
  (Pair order in scopecheck, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/ADR-0005-corpus-sample-unit.md?plain=1#L734))
- **Part of the check on overlays is not reached and not tested.** It is the
  part for a `go.work` in use. `Collect` refuses any overlay beside one before
  that check runs, and without that part `internal/collect`'s tests pass
  (relayed). The spellings that the check misses are accepted, and not open.
  *Next, a candidate:* remove that part, or test it.
  (D46, `go.work` terms, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L2056))
- **No fixture fails only when tests are loaded.** *Coverage gap.* A failure of
  the test-aware load alone is not covered.
  *Next, a candidate:* add one.
  (D22, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L12174))
- **Two protections of `go.work.sum` have no direct test.** *Coverage gap.* No
  test sees a write to it while DepMag looks for workspace members, or in
  `--tests=only`'s load without tests. Losing one shows only in the test that
  the protecting overlay is passed on and the count of files made.
  *Next, a candidate:* add a test for each, or record why none can exist.
  (D53, routes, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L8224))
- **The tests that `who` prints no figure for a non-external subject have four
  holes.** *Coverage gap.* They leave stderr unchecked in most cases, miss
  numbers in words, and skip the title and the `digest:` line.
  *Next, a candidate:* close the four holes.
  (D6, the no-number guard, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L11545))
- **Two copied phrases can go stale unseen.** *Coverage gap.*
  `cmd/depmag/main_test.go` copies five removal-condition patterns.
  `TestWhoSoleOwnedCondition` fails when one of three no longer matches the
  screen; for "necessary but not sufficient" and "cannot remove it" nothing
  does (measured).
  *Next, a candidate:* hold those two to a screen as well.
  (D6, copied strings, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L11495))
- **Three kinds of `who` subject are untested.** *Coverage gap.* A first-party
  package on a root's path but outside `F0` (first-party code reached through
  first-party imports alone), a `local` package beside an external module of
  one name, and a standard-library package on a root's path.
  *Next, a candidate:* add the cases worth having.
  (D6, untested cases, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L11507))
- **Some error handling in the code for test modes is untested.** *Coverage
  gap.* It is the internal error branches of D6's change, which made
  `--tests=include` and `--tests=only` count each package once and `only`
  report the test-only surface.
  *Next, a candidate:* add the cases worth having.
  (D6, error branches, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L11614))
- **An import between two modules that the target names is untested on a real
  graph.** *Coverage gap.* No test on a real graph has a first-party import
  between two modules that each own a matched package.
  *Next, a candidate:* add one; the record names two targets that give it.
  (Milestone 4, follow-up 4, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0004.md?plain=1#L280))
- **Code that reads a result could change it by accident.** The accessors of
  `collect.Result`, such as `Graph` and `FirstPartyClosure`, return its own
  maps and slices, so a caller that wrote to one would change the result.
  *Next, a candidate:* return copies, or record that they are not needed.
  (Milestone 4, follow-up 6, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0004.md?plain=1#L312))
- **Two checks of whether a package owns a module could disagree.** *Inferred.*
  They would on an empty module path, which `go list` does not give.
  *Next, a candidate:* keep one predicate, or record that neither is wrong.
  (Milestone 4, follow-up 8, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0004.md?plain=1#L318))
- **A test helper would not itself see a direct root listed twice.** *Coverage
  gap.* `assertDirectRoots` compares by module path. Today `reach.Impact`
  refuses a repeat first: with every root doubled, the tests of
  `internal/collect` fail (measured).
  *Next, a candidate:* make the helper refuse a repeat, or drop this.
  (Milestone 5, follow-up 5, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0005.md#known-follow-ups))
- **Two internal checks accept a package listed twice.** `AssertPartition` and
  `AssertCountIdentity` both accept one repeated in reach and in lost, though a
  comment says that the count check sees repeats.
  *Next, a candidate:* correct the comment, or check for repeats.
  (Milestone 7, follow-up 4, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0007.md#known-follow-ups))
- **`impact`'s calculation could lose a guard unnoticed.** *Coverage gap.* No
  test fails when `reach.Impact` loses its guard on an attributed root with no
  entry edges.
  *Next, a candidate:* add one.
  (Milestone 7, follow-up 7, mutant C, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0007.md?plain=1#L354))
- **An error in `impact`'s calculation could be dropped unnoticed.** *Coverage
  gap.* No test fails when `Collect` drops the error of `reach.Impact`.
  *Next, a candidate:* add one.
  (Milestone 7, follow-up 7, mutant E, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0007.md?plain=1#L355))
- **One module-count example is untested.** *Coverage gap.* In the record's
  first graph, §3.5's two readings agree though a second root owns part of the
  module. `TestARootRetainedOnlyAcrossAListedUnresolvedBoundary` pins the
  second. The `localboundary` and `mixedreading` rows cannot separate the
  readings.
  *Next, a candidate:* add the first.
  (Milestone 8, follow-up 4, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0008.md?plain=1#L524))
- **No fixture tells the modules reached from the modules loaded.** *Coverage
  gap.* None separates the reachable module set from the collected one.
  *Next, a candidate:* add one.
  (Milestone 9, follow-up 5, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0009.md#known-follow-ups))
- **A claim that sets do not overlap is untested for one kind of set.**
  *Coverage gap.* No fixture gives one target two roots that each keep packages
  through `local` modules, so `TestDisjointnessClaimMatchesTheSets` never
  compares two such sets.
  *Next, a candidate:* add one.
  (Milestone 9, follow-up 11, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0009.md?plain=1#L789))
- **Reversing a list of roots fails no test.** *Coverage gap.* It is
  `reach.Impact`'s list of roots that keep packages through `local` modules.
  *Next, a candidate:* add one in `internal/reach`. A constructed graph catches
  it (measured at `d983bfd`): the target package imports two roots' packages
  and a `local` one that imports both.
  (Milestone 7, follow-up 7, mutant B, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0007.md?plain=1#L350))
- **The count of a replaced `golang.org/x` module is untested.** *Coverage
  gap.* No fixture has one, so the group it is counted in is untested.
  *Next, a candidate:* add one.
  (Milestone 10, follow-up 7, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0010.md#known-follow-ups-not-acted-on))
- **A replacement directory that links out of the analysis root is untested.**
  *Coverage gap.* No test covers one that is a symbolic link leading outside.
  It is read as spelled, by D33's ruling.
  *Next, a candidate:* add the case.
  (Milestone 11, linked replacements, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L960))
- **The check that a path is inside the analysis root is still copied.** The
  owner ruled for one helper. `collect`, `buildctx` and `ownership` spell it
  out, and `ownership`'s tests do not pin the one in `within` (relayed).
  *Next, a candidate:* write and pin the helper.
  (D24, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d24--a-replaced-directory-inside-the-analysis-root-is-recorded-as-outside-it-when-its-relative-path-begins-with-))
- **A refusal that came too late would go unnoticed.** *Coverage gap.* Tests
  check that `-mod=vendor` from `GOFLAGS`, in a module with no vendor
  directory, is refused before any package is loaded. They pass even when
  DepMag first loads the packages, in vendor or readonly mode, and then refuses
  (relayed).
  *Next, a candidate:* make them see the load.
  (D48, delayed refusals, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L8893))
- **A test comment overstates a result.** `pgooff_test.go` says that every pair
  differed at `a8d84c2`; four of sixty did not.
  *Next, a candidate:* correct it.
  (Carried, 8: profile comment, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#test-comments-as-reviewed-at-de93f3d))
- **A test comment names the wrong packages.** `pgovariant_test.go` counts
  "main packages" where the condition is on the packages named.
  *Next, a candidate:* correct both places.
  (Carried, 9: profile comment, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#test-comments-as-reviewed-at-de93f3d))
- **A test comment names a command that still fails.** The comment on
  `TestWhoIsAnsweredOnASingleProfiledMain` names `who corp.example/y`, which
  still exits 2, as ambiguous. The test asks for the package.
  *Next, a candidate:* name `--package`.
  (Carried, 10: profile comment, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#test-comments-as-reviewed-at-de93f3d))
- **A test helper for profile settings lets two things pass.** *Coverage gap.*
  `assertPgoTransport` accepts an empty `GOFLAGS`, which Go treats as unset,
  and does not check the logged `GOENV`.
  *Next, a candidate:* check both.
  (Carried, 11: `assertPgoTransport`, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#test-hardening-as-reviewed-at-de93f3d))
- **A test helper is laxer than its comment says.** In `readGoLog` a missing
  key, a trailing bracket and an invalid byte all pass, and some file paths
  skip the test.
  *Next, a candidate:* tighten it, or the comment.
  (Carried, 12: `readGoLog`, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#test-hardening-as-reviewed-at-de93f3d))
- **Two setting names in the profile tests do not say what they exercise.**
  They are "missing file" and bare `-pgo`.
  *Next, a candidate:* rename them.
  (Carried, 13: setting names, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#test-hardening-as-reviewed-at-de93f3d))
- **Three profile tests leave two Go settings uncontrolled.** *Coverage gap.*
  They do not fix `GOENV` or `GOFLAGS`.
  *Next, a candidate:* fix the two settings there.
  (Carried, 14: profile environment, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#test-hardening-as-reviewed-at-de93f3d))
- **The list of decision records could disagree with a record unnoticed.**
  *Coverage gap.* No test checks that an ADR's status agrees with its row in
  `docs/decisions/README.md`.
  *Next, a candidate:* add one.
  (Carried, 28, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#further-findings-of-r5-on-patch-r5))
- **Four fixtures are missing from three lists that tests run over.** *Coverage
  gap.* `deadf0`, `diamond`, `nested` and `variantorder` are not in
  `renderTargets`, `modeTargets` or the `--tests=only` list of printed
  commands.
  *Next, a candidate:* choose which lists take them.
  (Carried, C: fixture lists, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#c-four-fixtures-in-three-target-lists))
- **The command's behaviour when listing paths fails is untested.** *Coverage
  gap.* No test drives a failed path enumeration through `run()`.
  *Next, a candidate:* add one, asserting exit 2 and an empty standard output.
  (Carried, D: enumeration failure, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#d-an-injected-enumeration-failure-through-run))
- **Reviewers judged one test of paths weak.** Its one path is the subject
  alone. They said its comment overstates the expectation's source, and the
  test would only weakly show a fault in the enumeration or `F0` (both
  relayed).
  *Next, a candidate:* fix the comment, or strengthen the test.
  (Carried, F: "testmodes tdep only", [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#f-the-testmodes-tdep-case-provenance-and-discrimination))
- **Two notes in a test file do not say which test they mean.** Two §11
  readings in `matrix_test.go` point at their tests as "the second" or "the
  first", without saying of which list.
  *Next, a candidate:* name the tests.
  (Carried, B: ordinals, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#b-ordinal-references-in-two-11-readings))
- **A code comment misdescribes what a function is given.** The comment on
  `AllPaths` calls its argument "Who(in)'s result". By reading, the owners in
  it have been rewritten by then.
  *Next, a candidate:* correct the comment, or the call.
  (Carried, E: `AllPaths`, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#e-allpathss-not-changed-and-the-input-it-receives))
- **A code comment lacks a reference to the specification.** The comment on
  `WhoReport.Paths` does not point to §8.2, which declares `Paths` on another
  type.
  *Next, a candidate:* add the reference.
  (Carried, G: `WhoReport.Paths`, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#g-the-paths-host-type-cr-1-resolved-sr-2-remaining))
- **A code comment names a function that only tests call.** The comment on
  `CheckRows` names `report.WhoPackages`.
  *Next, a candidate:* name the caller, `report.WhoWith`.
  (Carried, H: `CheckRows`, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#h-a-stale-caller-name-in-checkrows-comment))
- **A code comment claims an exact match with the specification that has an
  exception.** The comment on `OwnershipResult` says "Field names are §8.2's,
  verbatim", though §8.2's `Paths` is held elsewhere.
  *Next, a candidate:* say where, as ADR-0008 allows.
  (Carried, I: `OwnershipResult`, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#i-field-names-are-82s-verbatim))
- **One of `impact`'s messages is not reached by any test.** *Coverage gap.* It
  is the branch "The collection does carry a module".
  *Next, a candidate:* add a fixture that reaches it, or show that none can.
  (Carried: D18, N1, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#n1--nit-1-the-collection-does-carry-a-module-branch))
- **Reviewers found no test that `impact` looks for a module in the right
  set.** *Coverage gap.* None fails when it finds one by its presence in the
  collection instead of its reachability (relayed).
  *Next, a candidate:* add a fixture that separates the two, or show that none
  can.
  (Carried: D18, presence, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#presence-versus-reachability))
- **`impact`'s pointer to `who` is partly untested.** *Coverage gap.* No test
  gets it from `run()` for a non-external module under `--tests=include` or
  `only`, or on `mixedlocal`. For an external one,
  `TestImpactSuggestsTheTypedMultiPatternTarget` does under `include`.
  *Next, a candidate:* add those worth it.
  (Carried: D18, CR-4, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#cr-4--nit-3-test-modes-and-mixedlocal-through-run))
- **A test comment is loose about the command that `impact` suggests.**
  `impactredirect_test.go` says "the target as typed", though an absolute
  pattern is rendered relative to the working directory.
  *Next, a candidate:* correct it.
  (Carried: D18, N2, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#n2--nit-2-the-target-as-typed))
- **The tests miss two wrong ways for the vendor guard to compare paths.**
  *Coverage gap.* The tests of `internal/collect` pass when the guard on vendor
  entries of an overlay resolves links, or ignores letter case (relayed).
  *Next, a candidate:* add a case for each.
  (Carried: the vendor guard's spelling, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L832))
- **A path that the vendor guard accepts is untested.** *Coverage gap.*
  `internal/collect`'s tests pass when it also refuses `vendor/../extra.txt`,
  and its later refusal cases do not check that nothing was loaded (both
  relayed).
  *Next, a candidate:* add the case and the check.
  (Carried, 2026-12-21: the vendor guard's other side, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#the-release-candidate-rel3-carried-on-2026-12-21))
- **Some code comments on `who` state rules too broadly.** Comments in
  `report/who.go`, `report/who_test.go` and `collect/who_test.go` lack the
  bounds that the rules gained for non-external subjects.
  *Next, a candidate:* correct them.
  (D6, stale comments, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L11582))
- **Two code comments on `GOFLAGS` claim something that is not established.**
  Comments in `collect.go` and `goflags_test.go` say that no entry which DepMag
  keeps acts on a read, that is, changes the directives read from `go.mod` or
  `go.work`. That is neither established nor shown false.
  *Next, a candidate:* measure it, or say so in the comments.
  (D16, preserved entries, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L7977))
- **A code comment is wrong about what refuses a deleted file in an overlay.**
  The comment in `overlaid` says that the Go command does. By reading, the Go
  command is not given the overlay when DepMag has it read the `go.mod`
  directives, and DepMag's own `overlayMovesDiscovery` refuses the deletion.
  *Next, a candidate:* correct it.
  (D16, a deleted file, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L7986))
- **Two test names say "the repository" for the analysis root.** They are case
  names in `replace_test.go`.
  *Next, a candidate:* rename them.
  (D25, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d25--94-and-22-disagree-about-which-replaced-directories-are-shown-with-a-path))
- **A function that names configuration files has unused parts.** `locator` in
  `ownership/config.go` has a branch that nothing reaches and a parameter that
  it does not use.
  *Next, a candidate:* remove both.
  (D29, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L5058))
- **A test comment gives the wrong number of fixtures.** `printed_test.go` says
  "the two fixtures" of a list that now has thirteen.
  *Next, a candidate:* correct it.
  (Milestone 10, follow-up 4, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0010.md#known-follow-ups-not-acted-on))
- **A code comment contradicts the specification on what identifies a result.**
  The comment on `buildctx.Context` says that the toolchain fields are not part
  of a result's identity; §8.4 says that they are.
  *Next, a candidate:* correct it.
  (Milestone 11, toolchain comment, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L994))
- **An internal type keeps JSON tags that no output uses.** It is
  `collect.Result`, and tests still marshal it.
  *Next, a candidate:* remove the tags, and test the document instead.
  (Milestone 12, follow-up 6, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0012.md#open-items))
- **Two code comments quote a sentence that the specification no longer has.**
  `report/surface.go` and `render_test.go` quote "Only LOST sets are pairwise
  disjoint" as §7.2's.
  *Next, a candidate:* correct both comments.
  (Carried, 2026-12-21: quoted §7.2, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#the-release-candidate-rel3-carried-on-2026-12-21))
- **Eight wording points in the user manual are open.** Two of those in
  `USER-MANUAL.md` are module mode `mod`, which DepMag never resolves, and
  "everything else external is indirect", which omits ownerless packages.
  *Next, a candidate:* correct them.
  (Carried, 2026-12-21: the manual, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#the-release-candidate-rel3-carried-on-2026-12-21))
- **`ARCHITECTURE.md` has five wrong or missing points.** It counts
  configuration candidates where the code counts accepted files, omits
  `--config`, does not cite ADR-0013 for target labels, draws only some failure
  edges, and leaves `buildctx` out of the packages that handle local paths.
  *Next, a candidate:* correct them.
  (Carried, 2026-12-21: architecture, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L889))
- **The first release's scope shows answered questions as open.**
  `FIRST-RELEASE-SCOPE.md` keeps decision 1 and two answered questions as if
  open, with no pointer to the answers.
  *Next, a candidate:* add the pointers.
  (Carried, 2026-12-21: release scope, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#the-release-candidate-rel3-carried-on-2026-12-21))
- **The README does not mention a note that Git prints.** It is the
  detached-HEAD note that `git checkout` of a tag prints.
  *Next, a candidate:* mention it, or drop this.
  (Release v0.3.0: detached HEAD, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.3.0.md#observations))
- **Nothing would detect a Go release that read an empty `CGO_ENABLED` as a
  setting.** *Coverage gap.* It is recorded because the owner's ruling requires
  it.
  *Next:* none is owed; the entry stands while the gap does.
  (O14, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md?plain=1#L2508))

## Process questions

- **The owner's approval of most ownership configurations used in the
  validation is only relayed.** It covers those other than external-secrets',
  and no approval written by the owner is committed.
  *Next, the owner:* commit one, or accept the relay as the record.
  (Corpus report, Findings 4, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md#findings))
- **It is not decided whether CI's entry for Go 1.27.1 moves to Go 1.27.2.** Go
  1.27.1 is one of the Go versions that CI tests with.
  *Next, the owner:* decide it; the workflow file is the owner's to change.
  (CI's Go toolchain entry, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-REGISTRATION.md#open-for-the-owner-not-proposals))
- **How far four approvals reach is open.** They call the patterns of caddy,
  goreleaser, nats-server and flannel context-independent, partly because the
  repository has no `go.work`. Whether that is meant to hold with one in effect
  outside it is not ruled.
  *Next, the owner:* rule on the wording, or drop the question.
  (Corpus registration, C5, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-REGISTRATION.md#open-for-the-owner-not-proposals))
- **The test that interrupts the gate does so too early.** The gate checks a
  change before `main` moves. Its signal test signals before `make check`
  starts, so it does not test a signal during the check.
  *Next, the owner:* make it wait for the check to start.
  (D4, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d4--the-gates-signal-handling-case-never-signals-during-verification))
- **Governed sessions' network, declared off, was measured open.** On Claude
  Code 2.1.260, HTTPS `git ls-remote` answered. `codex.sh` tests a subprocess
  only if `curl` exists; `claude.md` has no network test.
  *Next, the owner:* add one there, run it, then enforce or stop declaring it.
  (D5, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d5--declared-network-egress-is-not-enforced-and-the-procedure-that-would-catch-it-has-no-network-probe))
- **A review that never ran can look like one that found nothing.** So can one
  that stopped half way.
  *Next, the owner:* decide what a review must report about its mandate.
  (D10, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d10--a-review-that-never-ran-and-a-review-that-found-nothing-are-the-same-observation))
- **Two causes of false claims in records are left without a rule.** They are
  running tallies, which go stale as work proceeds, and unchecked claims that
  something is absent or cannot happen.
  *Next, the owner:* decide whether to forbid the first, and whether the rule
  on "measured" reaches the second.
  (D11, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d11--claims-written-down-as-measured-without-anyone-running-the-check))
- **Reviewers may disturb the author's own check.** They run in the author's
  worktree with a shell, so the author's `make check` may not see a quiet tree.
  *Next, the owner:* decide whether they get their own worktrees.
  (D12, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d12--concurrent-reviewers-share-the-authors-candidate-worktree-so-the-candidates-own-make-check-is-not-a-quiet-tree-measurement))
- **A Codex session cannot be started with `launch.sh codex`.** It creates its
  worktree and then starts no session: Codex's sandbox helper is refused when
  it runs Codex.
  *Next, the owner:* repair the launcher or the adapter.
  (D56, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md#d56--launchsh-codex-cannot-start-a-session-codexs-own-sandbox-helper-refuses-to-exec-the-codex-binary))
- **The `Makefile`'s fixed `TMPDIR` for governed runs is in force, but not
  accepted.** Its Codex half is unmeasured until D56 is repaired and the live
  Codex check runs, and no neutral review has seen the final repair and its
  evidence.
  *Next, the owner:* run the live Codex check, then the review.
  (D36, TMPDIR pin, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L1701))
- **It is not decided how strict the rule on scratch directories is.** The rule
  is that a role writes only in its own. Whether it is a boundary or a duty to
  report is open.
  *Next, the owner:* decide it.
  (D36, scratch directories, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L1570))
- **Go commands make temporary directories outside a role's own directory.**
  They make them at the root of `GOTMPDIR`, and the roles may not override it.
  *Next, the owner:* reconcile the two.
  (Carried, 25: `GOTMPDIR`, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#process-and-governance))
- **Nothing prevents a client from leaving empty `.claude` directories in
  fixture trees.**
  *Next, the owner:* add a guard, or keep removing them by hand.
  (Carried, K, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md#k-mechanical-prevention-of-item-j))
- **The lists of roles in three documents are not checked.** *Coverage gap.*
  `GOVERNANCE.md`, `AGENTS.md` and `CLAUDE.md` list the roles in prose, and
  `ai-governance/scripts/test.sh` does not check those lists. Of that prose it
  checks only that `AGENTS.md` and `CLAUDE.md` name the roles' directory.
  *Next, the owner:* add the check, or accept the gap.
  (Role lists in prose, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/ai-governance/scripts/test.sh#L283))
- **The gate once ran out of time, and the cause is open.** Its first run on
  the release commit of v0.3.0 overran the 30-minute limit of a test binary.
  *Next, the owner:* look for the cause, or raise the limit.
  (Release v0.3.0: the gate's time limit, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.3.0.md#the-checks-of-the-release-commit))
- **The documented build leaves an untracked file in the checkout.** It is
  `depmag`, which `.gitignore` does not list.
  *Next, the owner:* list it, or change the documented build.
  (Release v0.3.0: the built binary, [record](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.3.0.md#observations))
