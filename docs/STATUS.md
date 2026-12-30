# Status

What is open now. An entry is deleted when it closes; its history stays in Git.
Each entry gives its old ID where it has one, what is open, the next step and
whose it is, and one link to its evidence. For a verified defect it records the
reproduction. An inference or a coverage gap is labelled as one.

Entry IDs D… and O… in code, tests, ADRs and the frozen records refer to
[DEFECTS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1)
and
[PENDING-DECISIONS.md](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md?plain=1),
read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`;
closed entries and rulings are read there.
Use that commit to look up an entry by its ID. For a citation of one of their
lines that names no commit, verify the cited passage in Git history before
relying on the line number.

## Product questions

- **O11, 2026-12-24, question 1.** Five of §14.6's seven continuation criteria
  are not evaluated: package against module ranking, edge-removal impact
  against subtree size, surprising package surface, shared ownership's effect
  on removal conclusions, and whether reverse ownership speeds up tracing.
  *Next, the owner:* decide which of them to define and measure, if any.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md?plain=1#L1350)
- **O11, 2026-12-24, question 2; corpus report, Findings 3.** What share of
  repositories makes a §14.6 criterion "common" is not defined, so whether
  target scoping's measured share is common is not evaluated.
  *Next, the owner:* rule the share, or rule that none is needed.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md?plain=1#L1416)
- **O11, 2026-12-24, question 3.** §14.6's reconsideration conditions A and B,
  and "target scoping rarely changes conclusions", are not evaluated, and
  "conclusions" has no definition.
  *Next, the owner:* decide this together with question 1.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md?plain=1#L1382)
- **Corpus report, Findings 1.** Whether configured and unconfigured
  application repositories may be combined in one figure is not ruled, so every
  combined figure is conditional.
  *Next, the owner:* rule it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md?plain=1#L1403)
- **Corpus report, Findings 2.** §14.5 and ADR-0005 mention a summary of a
  repository's §14.5 ratios, and neither defines it.
  *Next, the owner:* define it, or remove the mention.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md?plain=1#L1412)
- **Corpus report, Findings 5.** When configured and unconfigured repositories
  are reported apart, which group takes a repository whose verified
  configuration declares no rule is not ruled.
  *Next, the owner:* rule it together with Findings 1.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md?plain=1#L1422)
- **O5.** Whether DepMag answers which first-party packages import a given
  first-party package. §1 limits it to third-party code.
  *Next, the owner:* widen §1's scope, or drop the question.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md?plain=1#L1712)
- **O6.** Whether DepMag emits a graph in a format external tools can render.
  *Next, the owner:* decide it; a yes needs an ADR.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md?plain=1#L1732)
- **O9.** Whether a repository on a Windows drive, reached through WSL's mount,
  is in scope. §15.1 does not say, no release was verified under WSL, and what
  the Windows path handling is for on a POSIX host is undetermined.
  *Next, the owner:* rule it in scope, out of scope or deferred.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md?plain=1#L2106)
- **O14.** *Coverage gap.* Recorded because the owner's ruling requires it:
  nothing detects a Go release that would read an empty `CGO_ENABLED` as a
  setting.
  *Next:* none is owed; the entry stands while the gap does.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md?plain=1#L2508)
- **D2, its residue.** ADR-0003's Alternative D and its §4.3.1 example assume
  that DepMag cannot run from a pure workspace root. It can since `b03d7aa`.
  *Next, the owner:* revisit both in ADR-0003.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L10022)
- **D38.** ADR-0003's fixture 5 and §11's `all` row rest on a counterfactual
  that `versioned` does not show, because its own configuration makes the
  dependency first-party. `vendorplain` shows it.
  *Next, the owner:* correct both texts.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L1805)
- **D42.** §4.3 puts `replace-local` above `workspace-member` even for a
  `replace` the build does not use; the ruled edit is not applied, and the
  "staging-module monorepo" row's basis waits on it.
  *Next, the owner:* apply the edit to §4.3.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L9802)
- **D62, §9.2.** Beside a pattern whose load failed, `./nosuch`, `./empty` and
  `./nosuch/...` fail with the unavailable module named only in a progress
  line. Whether that says what is missing, as §9.2 requires, is not ruled.
  *Next, the owner:* rule it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L2453)
- **D62, §4.3.1.** Whether a nested module's directory, a missing import path
  of the main module, or `./...` from a pure `go.work` root is a pattern that
  matches no package is not ruled.
  *Next, the owner:* rule each.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L2325)
- **D43.** No result records the `GOFLAGS` entries DepMag drops, and the
  warning does not say which of them change the graph. Those that change none,
  such as `-work`, are not "preserved" as §2.2.1 and §9.3 say.
  *Next, the owner:* decide what a result records, and amend the two sections
  or the behaviour.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L4395)
- **D47, dropped flags.** A `GOFLAGS` entry that DepMag drops is analysed, with
  a warning, even where `go list` refuses it. Measured on `sharedmodule`:
  `-toolexec` with no value, `-e=maybe` and the unknown `-bogus` each exit 0.
  *Next, the owner:* decide whether DepMag refuses them, which needs the Go
  command's list of flags.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L9127)
- **D47, tags on screen.** One build tag holding a no-break space, and the two
  tags of `--tags=a,b`, both read as `tags: [a b]` on the screen. The document
  tells them apart.
  *Next, the owner:* decide whether the screen quotes tags.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L9157)
- **Carried, 2026-12-21: invalid byte in a tag.** An invalid UTF-8 byte in a
  build tag from `GOFLAGS` is shown as U+FFFD; measured with `-tags=a`, the
  byte 0xFF and `b`. Whether that meets §9.4's "with its bytes unchanged" is
  not ruled.
  *Next, the owner:* rule it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L821)
- **Carried, 2026-12-21: invalid bytes passed on.** *Inferred.* A `GOFLAGS`
  entry that DepMag passes to the Go command may reach it with U+FFFD in place
  of an invalid byte.
  *Next, a candidate:* measure it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L910)
- **Carried, 2026-12-21: D53's rule.** The specification does not state that a
  workspace run needing a write to `go.work.sum` is refused.
  *Next, the owner:* add the sentence.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L816)
- **D16, terms.** §9.3's "vendor context" and §11's "vendored repository" are
  not defined.
  *Next, the owner:* define them, or accept D16's reading.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L8028)
- **D27.** `GOFLAGS=-overlay=FILE depmag surface TARGET`, with FILE outside the
  analysis root, prints `overlay:  (digest)`: a blank where the path would be,
  and no word that it is withheld. `-modfile` does the same.
  *Next, the owner:* decide how the screen says so.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L999)
- **D28.** A replacement whose directory is the analysis root is shown as
  `[replace -> ./.]`; measured with `replace x => ../` in a member of a
  `go.work` at the root. No rule is broken.
  *Next, the owner:* choose another form, or close it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L1017)
- **D34.** In a Go error message, the sanitizer also rewrites the analysis root
  inside a longer path. On macOS, run from a module under `/tmp`, `surface`
  with its `/private/tmp` spelling of `cmd/app` fails naming
  `/private./cmd/app`.
  *Next, the owner:* decide whether to repair it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L1041)
- **D15.** `report.Summary`, which only tests call, labels "packages reachable"
  a count of every package loaded, reachable or not. Shown on
  `matchednotreachable`.
  *Next, the owner:* relabel it, narrow the count, or remove the function.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L686)
- **Milestone 10, follow-up 5.** `report.Summary` prints an external module
  count without §5.2's split. Only tests call it.
  *Next, a candidate:* split the count if `Summary` gains a caller; removing it
  for D15 closes this too.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0010.md?plain=1#L238)
- **D6, exit 2.** `who` exits 2 for a name with one external reading and one
  that is not. That behaviour is defined. Open is only whether exit 2 fits a
  well-formed question, since §6.1 calls it "analysis or configuration error".
  *Next, the owner:* say whether it fits.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L11532)
- **Milestone 4, follow-up 7.** §8's `Graph` sketch has `Packages` and
  `Reverse` where the code has `Edges`.
  *Next, the owner:* correct the sketch.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0004.md?plain=1#L315)
- **Milestone 4, follow-up 10.** §13.1 lists owner sets before the entry edges
  they are computed from.
  *Next, the owner:* correct the order.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0004.md?plain=1#L329)
- **Milestone 10, follow-up 1.** §5.1's example prints `stdlib packages
  reachable: 119`; the tool prints `stdlib packages loaded`.
  *Next, the owner:* correct the example.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0010.md?plain=1#L226)
- **Milestone 11, §14.4's target.** §14.4's observation gives `target` as a
  string, where the `--json` document gives a list.
  *Next, the owner:* align §14.4, or say that it is a separate format.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L1072)
- **Milestone 11, §10.3.** §10.3 calls `matched_packages` "the stated
  exception", though `packages` is one too.
  *Next, the owner:* correct the sentence.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L1104)
- **Milestone 11, `Main`.** §8.4's "Go's `Main` flag, which decides nothing"
  should say that it decides no class: it selects the `workspace-member` basis.
  *Next, the owner:* correct the sentence.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L1101)
- **Milestone 11, the `owners(p)` join.** §8.4's join that derives a package's
  owners names a package `subject` neither in its list nor in its exclusion. It
  leaves edges and paths out because they "are not projected", which is a
  reason only under `--tests=only`.
  *Next, the owner:* complete both sentences, or accept them as they are.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L989)
- **Milestone 11, comparing targets.** §8.4 names the section that rules the
  comparability of each part of a result's identity but `target` and
  `matched_packages`.
  *Next, the owner:* name the rule, or say that there is none.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L1001)
- **Milestone 11, `who`'s direct-root note.** §8.4 lists what the screens read
  beyond their payload, and not what `who` reads for its note that a module "is
  itself a direct root".
  *Next, the owner:* add it to the list, or accept the omission.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L1116)
- **Milestone 11, §8.4's loose wording.** §8.4 says that no `impact` or `who`
  payload tells which module a package belongs to, though a module subject's
  `distinct_packages` and an entry edge's head do; and that `impact` carries no
  owner sets, beside its `root_owners_after`.
  *Next, the owner:* tighten both, or accept them.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L998)
- **Milestone 11, declared versions.** `declared_go` and `declared_toolchain`
  are in `effective_context`, so in a result's identity, and not in §2.2's
  list, so no section rules how two results that differ in them compare.
  *Next, the owner:* rule it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L983)
- **Milestone 11, edited trees.** Nothing in a document shows that the tree
  changed between two runs, so two documents with one target and context may
  describe different graphs.
  *Next, the owner:* say so in §8.4, or accept it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L1094)
- **Carried, 27: acceptance dates.** ADR-0004 and ADR-0006 are Accepted, give
  no acceptance date, and keep "Change to `Accepted` only after".
  *Next, the owner:* add the dates and correct the sections, or accept them.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L220)
- **Carried, 16: ADR-0006.** It cites a superseded draft kept outside the
  repository and does not say when that was checked.
  *Next, the owner:* date it, or accept it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L163)
- **Carried, 20: ADR-0006.** It says that bracketed package IDs can tell an old
  result apart, and not that a test-aware result has them too.
  *Next, the owner:* add the limit, or accept it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L181)
- **Carried, 21: ADR-0006.** It speaks of package IDs in a root's reachable and
  lost sets, which hold package paths.
  *Next, the owner:* correct it, or accept it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L184)
- **Carried, 22: ADR-0006.** "This is the position of any behavioural
  correction" stands a sentence away from what "This" means.
  *Next, the owner:* move it, or accept it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L188)
- **Carried, 23: ADR-0006.** "Quoted profile paths" uses "quoted" loosely, not
  in the Go command's sense.
  *Next, the owner:* reword it, or accept it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L190)
- **Carried, 2026-12-21: ADR-0012.** An annotation to ADR-0012 is named in the
  record, without its content.
  *Next, the owner:* supply it, or drop it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L801)
- **Completion scope: default path.** `who --all-paths` does not mark which
  listed path the default output shows. Optional.
  *Next, the owner:* adopt a marker, or drop it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/COMPLETION-SCOPE.md?plain=1#L176)
- **Release v0.2.0: `go install`.** `go install` works where it was tried and
  is not a supported route, for want of an approved verification plan.
  *Next, the owner:* approve a plan, or leave it unsupported.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.2.0.md?plain=1#L103)
- **Release v0.3.0: narrow coverage.** *Coverage gap.* The release stages ran
  the binary with no arguments and as `surface` only, never as `impact` or
  `who`, only on the README's example and one fixture, and with one Go version,
  1.27.1.
  *Next, the owner:* decide which commands, targets and versions the next
  release runs.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.3.0.md?plain=1#L78)
- **Release v0.3.0: builds not run.** *Coverage gap.* `go install`; a build
  with Go 1.26.3 and linux/amd64, both outside CI; darwin/amd64; and a binary
  analysing with another Go version than the one that built it.
  *Next, the owner:* choose what the next release runs.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.3.0.md?plain=1#L82)
- **Release v0.2.0: musl.** *Coverage gap.* Linux with musl was not run, and no
  later record shows a run.
  *Next, the owner:* decide whether the next release runs it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.2.0.md?plain=1#L91)
- **Release v0.2.0: differing builds.** Two builds of one tag with one
  toolchain and image have different SHA-256 checksums, and the cause was not
  looked for.
  *Next, the owner:* ask for the cause, or drop it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.2.0.md?plain=1#L147)
- **Release v0.3.0: wrong advice.** After a missing `go.sum` entry DepMag
  advises `--allow-download`. The release run did not try it. Measured since on
  `missingdep`, a file proxy holding its module: with or without the flag,
  `surface .` exits 2 on that entry. With a complete `go.sum` the flag works.
  *Next, a candidate:* drop or correct the advice.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.3.0.md?plain=1#L381)
- **Carried: D17's leading dash.** `depmag impact -- -x ROOT` is refused
  because "-x" "follows the arguments", though it is the first of them.
  *Next, a candidate:* correct the message.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L612)
- **Carried: NEW-2, `impact`'s "Checked:".** `impact`'s refusal of an unmatched
  subject says what it checked and leaves out the package paths that it also
  scans.
  *Next, a candidate:* complete the text.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L655)
- **Carried: NIT-4, a dropped error.** `notExternalModule` drops any error of
  `who` but the one it looks for. The reviews named no source for one but a
  broken invariant (relayed).
  *Next, a candidate:* report the error, or say why not.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L728)
- **D53, wording.** The refusal of an `-overlay` beside a workspace says
  `go.work (detected)` even when `GOWORK` names the file, and gives neither the
  write it prevents nor the way out.
  *Next, a candidate:* correct the message, and test it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L8085)
- **D6, exclusion merge.** *Coverage gap.* No test covers the merge of
  exclusions by path under `--tests=only`.
  *Next, a candidate:* add one.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L10396)
- **D6, projection statement.** *Coverage gap.* No test checks what the
  projection statement says of the assertion and unclassified-local blocks.
  *Next, a candidate:* add one.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L10397)
- **D6, `impact`'s refusal.** It counts packages over the whole test-aware
  graph without saying so, where `surface` prints the projected count.
  *Next, a candidate:* name the basis.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L10398)
- **D6, `ExcludedPackages`.** Its comment says "by underlying path" of a set
  that is keyed by node until `ReportByPath`.
  *Next, a candidate:* correct the comment.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L10400)
- **D6, `aggregateWho`.** Its error lacks the prefix "internal invariant
  violated".
  *Next, a candidate:* add it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L10401)
- **Pair order in scopecheck.** *Coverage gap.* No test fails when scopecheck
  sorts pairs without regard to case, by root or by package, although ADR-0005
  requires byte order.
  *Next, a candidate:* add a case for each.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/ADR-0005-corpus-sample-unit.md?plain=1#L734)
- **D46, `go.work` terms.** The overlay guard's terms for a `go.work` in use
  are not reached through `Collect`, which refuses that overlay earlier, and
  nothing pins them: without them the tests of `internal/collect` pass
  (measured). The spellings that the guard misses are accepted, and not open.
  *Next, a candidate:* remove the terms, or pin them.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L2056)
- **D22.** *Coverage gap.* No fixture fails only under the test-aware load.
  *Next, a candidate:* add one.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L12174)
- **D53, routes.** *Coverage gap.* No test sees a write to `go.work.sum`
  through member discovery or the runtime load of `--tests=only`. Losing the
  protection of either is caught only by the overlay's plumbing test and the
  count of files made.
  *Next, a candidate:* add a test for each, or record why none can exist.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L8224)
- **D60.** *Coverage gap.* No test reports a finding beside an ID conflict
  except at the zero-match check. By reading, none of the other sites is
  reachable today.
  *Next, the owner:* accept it, or ask for tests on constructed records.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L7248)
- **D6, the no-number guard.** *Coverage gap.* The tests that `who` prints no
  figure for a non-external subject leave stderr unchecked in most cases, miss
  numbers in words, and skip the title and the `digest:` line.
  *Next, a candidate:* close the four holes.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L11545)
- **D6, N1.** *Coverage gap.* The checks of what a non-external answer may show
  never run on the answer for a name whose two readings are both non-external.
  *Next, the owner:* decide whether to run them there; one call does it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L11480)
- **D6, copied strings.** *Coverage gap.* `cmd/depmag/main_test.go` copies five
  removal-condition patterns. `TestWhoSoleOwnedCondition` fails when one of
  three no longer matches the screen; for "necessary but not sufficient" and
  "cannot remove it" nothing does (measured).
  *Next, a candidate:* hold those two to a screen as well.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L11495)
- **D6, untested cases.** *Coverage gap.* As a `who` subject, no test covers a
  first-party package outside `F0` on a root's path, a `local` package beside
  an external module of one name, or a standard-library package on a root's
  path.
  *Next, a candidate:* add the cases worth having.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L11507)
- **D6, error branches.** *Coverage gap.* The internal error branches of D6's
  change are untested.
  *Next, a candidate:* add the cases worth having.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L11614)
- **D6, vendored workspaces.** Whether the workspace fixtures'
  `vendor/modules.txt` files are what `go work vendor` writes is unverified;
  offline it cannot run.
  *Next, the owner:* run it with the network on, or accept them.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L11458)
- **Milestone 4, follow-up 4.** *Coverage gap.* No test on a real graph has a
  first-party import between two modules that each own a matched package.
  *Next, a candidate:* add one; the record names two targets that give it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0004.md?plain=1#L280)
- **Milestone 4, follow-up 6.** `collect.Result`'s accessors, such as `Graph`
  and `FirstPartyClosure`, return its own maps and slices, so a caller that
  wrote to one would change the result.
  *Next, a candidate:* return copies, or record that they are not needed.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0004.md?plain=1#L312)
- **Milestone 4, follow-up 8.** *Inferred.* Two predicates for "owns a module"
  would disagree on an empty module path, which `go list` does not give.
  *Next, a candidate:* keep one predicate, or record that neither is wrong.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0004.md?plain=1#L318)
- **Milestone 5, follow-up 5.** *Coverage gap.* `assertDirectRoots` compares by
  module path, so it would not itself see a module listed twice. Today
  `reach.Impact` refuses that first: with every root doubled, the tests of
  `internal/collect` fail (measured).
  *Next, a candidate:* make the helper refuse a repeat, or drop this.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0005.md?plain=1#L282)
- **Milestone 7, follow-up 4.** `AssertPartition` and `AssertCountIdentity`
  both accept a package listed in reach and lost twice, though a comment says
  that the count check sees repeats.
  *Next, a candidate:* correct the comment, or check for repeats.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0007.md?plain=1#L326)
- **Milestone 7, follow-up 7, mutant C.** *Coverage gap.* No test fails when
  `reach.Impact` loses its guard on an attributed root with no entry edges.
  *Next, a candidate:* add one.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0007.md?plain=1#L354)
- **Milestone 7, follow-up 7, mutant E.** *Coverage gap.* No test fails when
  `Collect` drops the error of `reach.Impact`.
  *Next, a candidate:* add one.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0007.md?plain=1#L355)
- **Milestone 8, follow-up 4.** *Coverage gap.* No test pins the record's first
  graph, where §3.5's two readings agree though a second root owns part of the
  module. The second is pinned, by
  `TestARootRetainedOnlyAcrossAListedUnresolvedBoundary`. The rows of
  `localboundary` and `mixedreading` cannot separate the readings.
  *Next, a candidate:* add the first graph.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0008.md?plain=1#L524)
- **Milestone 9, follow-up 5.** *Coverage gap.* No fixture separates the
  reachable module set from the collected one.
  *Next, a candidate:* add one.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0009.md?plain=1#L754)
- **Milestone 9, follow-up 11.** *Coverage gap.* No fixture gives one target
  two roots that each keep packages through `local` modules, so
  `TestDisjointnessClaimMatchesTheSets` never compares two such sets.
  *Next, a candidate:* add one.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0009.md?plain=1#L789)
- **Milestone 7, follow-up 7, mutant B.** *Coverage gap.* No test fails when
  `reach.Impact` reverses its list of the roots that keep packages through
  `local` modules.
  *Next, a candidate:* add one; a constructed graph in `internal/reach` is
  enough (measured).
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0007.md?plain=1#L350)
- **Milestone 9, follow-up 9.** `RETAINED` on `surface` counts what another
  root keeps, with `VIA-LOCAL` or `NO-ROOT` beside it. `Retained` on `impact`
  is the sum of the two.
  *Next, the owner:* choose one meaning, or accept two.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0009.md?plain=1#L781)
- **Milestone 10, follow-up 7.** *Coverage gap.* No fixture has a replaced
  `golang.org/x` module, so the group it is counted in is untested.
  *Next, a candidate:* add one.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0010.md?plain=1#L255)
- **Milestone 11, linked replacements.** *Coverage gap.* No test covers a
  replacement directory that is a symbolic link leading outside the analysis
  root. It is read as spelled, by D33's ruling.
  *Next, a candidate:* add the case.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L960)
- **D24.** The owner ruled that one helper replaces the copies of the test that
  a path is inside the analysis root. It was not written: the test is spelled
  out again in `collect`, `buildctx` and `ownership`, and `ownership`'s tests
  do not pin the copy in `within` (measured).
  *Next, a candidate:* write the helper, and pin it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L12225)
- **D24, a nil read.** In `internal/buildctx`,
  `TestADotDotPrefixedDirectoryIsInsideTheRoot` reads `got.Overlay` without a
  nil check, so it would panic, and not fail, if no overlay were recorded.
  *Next, a candidate:* add the check.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L12235)
- **D24, a printed path.** In `internal/ownership/config_test.go`, a failure of
  the `--config` locator case prints the absolute `tc.path`.
  *Next, a candidate:* name the case without its path.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L12236)
- **D48, delayed refusals.** *Coverage gap.* The tests that an inherited
  `-mod=vendor` is refused before the load pass when DepMag first loads the
  packages, in vendor or readonly mode, and then returns the refusal
  (measured).
  *Next, a candidate:* make them see the load.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L8893)
- **Carried, 8: profile comment.** `pgooff_test.go` says that every pair
  differed at `a8d84c2`; four of sixty did not.
  *Next, a candidate:* correct it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L118)
- **Carried, 9: profile comment.** `pgovariant_test.go` counts "main packages"
  where the condition is on the packages named.
  *Next, a candidate:* correct both places.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L123)
- **Carried, 10: profile comment.** The comment on
  `TestWhoIsAnsweredOnASingleProfiledMain` names `who corp.example/y`, which
  still exits 2, as ambiguous. The test asks for the package.
  *Next, a candidate:* name `--package`.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L128)
- **Carried, 11: `assertPgoTransport`.** *Coverage gap.* It accepts an empty
  `GOFLAGS`, which Go treats as unset, and does not check the logged `GOENV`.
  *Next, a candidate:* check both.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L134)
- **Carried, 12: `readGoLog`.** It is laxer than its comment: a missing key, a
  trailing bracket and an invalid byte all pass, and some paths skip the test.
  *Next, a candidate:* tighten it, or the comment.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L138)
- **Carried, 13: setting names.** In the profile tests, "missing file" and bare
  `-pgo` do not say what they exercise.
  *Next, a candidate:* rename them.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L143)
- **Carried, 14: profile environment.** *Coverage gap.* Three profile tests do
  not fix `GOENV` or `GOFLAGS`.
  *Next, a candidate:* fix them.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L149)
- **Carried, 28.** *Coverage gap.* No test checks that an ADR's status agrees
  with its row in `docs/decisions/README.md`.
  *Next, a candidate:* add one.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L225)
- **Carried, C: fixture lists.** *Coverage gap.* `deadf0`, `diamond`, `nested`
  and `variantorder` are missing from `renderTargets`, `modeTargets` and the
  `--tests=only` list of printed commands.
  *Next, a candidate:* choose which lists take them.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L416)
- **Carried, D: enumeration failure.** *Coverage gap.* No test drives a failed
  path enumeration through `run()`.
  *Next, a candidate:* add one, asserting exit 2 and an empty standard output.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L442)
- **Carried, F: "testmodes tdep only".** The case's one path is the subject
  alone. The reviewers judged that its comment overstates where the expectation
  comes from, and that the case would only weakly show a fault in the
  enumeration or in `F0` (both relayed).
  *Next, a candidate:* correct the comment, or strengthen the case.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L490)
- **Carried, B: ordinals.** Two §11 readings in `matrix_test.go` point at their
  tests as "the second" or "the first", without saying of which list.
  *Next, a candidate:* name the tests.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L371)
- **Carried, E: `AllPaths`.** Its comment calls its argument "Who(in)'s
  result". By reading, the owners in it have been rewritten by then.
  *Next, a candidate:* correct the comment, or the call.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L464)
- **Carried, G: `WhoReport.Paths`.** Its comment does not point to §8.2, which
  declares `Paths` on another type.
  *Next, a candidate:* add the reference.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L517)
- **Carried, H: `CheckRows`.** Its comment names `report.WhoPackages`, which
  only tests call.
  *Next, a candidate:* name the caller, `report.WhoWith`.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L535)
- **Carried, I: `OwnershipResult`.** Its comment says "Field names are §8.2's,
  verbatim", though §8.2's `Paths` is held elsewhere.
  *Next, a candidate:* say where, as ADR-0008 allows.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L559)
- **Carried: D18, N1.** *Coverage gap.* No test reaches `impact`'s "The
  collection does carry a module" branch.
  *Next, a candidate:* add a fixture that does, or show that none can.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L673)
- **Carried: D18, presence.** *Coverage gap.* No test fails when `impact` finds
  a module by its presence in the collection instead of its reachability
  (relayed).
  *Next, a candidate:* add a fixture that separates the two, or show that none
  can.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L764)
- **Carried: D18, CR-4.** *Coverage gap.* No test drives `impact`'s redirect
  for a module that is not external through `run()` under `--tests=include` or
  `--tests=only`, or on `mixedlocal`. For an external module,
  `TestImpactSuggestsTheTypedMultiPatternTarget` does so under
  `--tests=include`.
  *Next, a candidate:* add the cases worth having.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L708)
- **Carried: D18, N2.** `impactredirect_test.go` says "the target as typed",
  though an absolute pattern is rendered relative to the working directory.
  *Next, a candidate:* correct it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L689)
- **Carried: the vendor guard's spelling.** *Coverage gap.* The tests of
  `internal/collect` pass when the guard on vendor entries of an overlay
  resolves links, or ignores letter case (measured).
  *Next, a candidate:* add a case for each.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L832)
- **Carried, 2026-12-21: the vendor guard's other side.** *Coverage gap.* The
  tests of `internal/collect` pass when that guard also refuses
  `vendor/../extra.txt` (measured). By reading, its later refusal cases do not
  check that nothing was loaded.
  *Next, a candidate:* add the case and the check.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L872)
- **D6, stale comments.** Comments in `report/who.go`, `report/who_test.go` and
  `collect/who_test.go` still state rules without the bounds they gained for
  non-external subjects.
  *Next, a candidate:* correct them.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L11582)
- **D16, preserved entries.** Comments in `collect.go` and `goflags_test.go`
  say that no preserved `GOFLAGS` entry acts on a read. That is neither
  established nor shown false.
  *Next, a candidate:* measure it, or say so in the comments.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L7977)
- **D16, a deleted file.** The comment in `overlaid` says that the Go command
  refuses a deletion. By reading, the read is given no overlay, and
  `overlayMovesDiscovery` refuses it.
  *Next, a candidate:* correct it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L7986)
- **D25.** `replace_test.go` says "the repository" for the analysis root in two
  case names.
  *Next, a candidate:* rename them.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L12334)
- **D29.** `locator` in `ownership/config.go` has a branch that nothing reaches
  and a parameter that it does not use.
  *Next, a candidate:* remove both.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L5058)
- **Milestone 10, follow-up 4.** `printed_test.go` says "the two fixtures" of a
  list that now has thirteen.
  *Next, a candidate:* correct it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0010.md?plain=1#L235)
- **Milestone 11, toolchain comment.** The comment on `buildctx.Context` says
  that the toolchain fields are not part of a result's identity; §8.4 says that
  they are.
  *Next, a candidate:* correct it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0011.md?plain=1#L994)
- **Milestone 12, follow-up 6.** `collect.Result` keeps JSON tags, and tests
  marshal it, though no output uses them.
  *Next, a candidate:* remove the tags, and test the document instead.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/MILESTONE-0012.md?plain=1#L354)
- **Carried, 2026-12-21: quoted §7.2.** `report/surface.go` and
  `render_test.go` quote "Only LOST sets are pairwise disjoint" as §7.2's
  sentence, which it no longer is.
  *Next, a candidate:* correct both comments.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L870)
- **Carried, 2026-12-21: the manual.** Eight wording points in `USER-MANUAL.md`
  are open, such as module mode `mod`, which DepMag never resolves, and
  "everything else external is indirect", which omits ownerless packages.
  *Next, a candidate:* correct them.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L880)
- **Carried, 2026-12-21: architecture.** `ARCHITECTURE.md` counts configuration
  candidates where the code counts accepted files, omits `--config`, does not
  cite ADR-0013 for target labels, draws only some failure edges, and leaves
  `buildctx` out of the packages that handle local paths.
  *Next, a candidate:* correct them.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L889)
- **Carried, 2026-12-21: release scope.** `FIRST-RELEASE-SCOPE.md` keeps
  decision 1 and two answered questions as if open, with no pointer to the
  answers.
  *Next, a candidate:* add the pointers.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L863)
- **Release v0.3.0: detached HEAD.** The README does not mention the
  detached-HEAD note that `git checkout` of a tag prints.
  *Next, a candidate:* mention it, or drop this.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.3.0.md?plain=1#L394)
- **Carried, 2026-12-21: the 0.x sentence.** The release notes' "A release that
  changes one says so in its notes" goes beyond the owner's wording of the 0.x
  policy. Published notes keep their text.
  *Next, the owner:* decide whether the next notes say it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L878)

## Process questions

- **Corpus report, Findings 4.** The corpus configurations other than
  external-secrets' rest on a relayed approval, and no approval written by the
  owner is committed.
  *Next, the owner:* commit one, or accept the relay as the record.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-RESULTS.md?plain=1#L1418)
- **CI's Go toolchain entry.** Whether CI's go1.27.1 entry moves to go1.27.2 is
  not decided.
  *Next, the owner:* decide it; the workflow file is the owner's to change.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-REGISTRATION.md?plain=1#L5982)
- **Corpus registration, C5.** Whether the context-independence approved for
  caddy's, goreleaser's, nats-server's and flannel's patterns is meant to hold
  when a `go.work` outside the repository is in effect is not ruled.
  *Next, the owner:* rule on the wording, or drop the question.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CORPUS-REGISTRATION.md?plain=1#L5997)
- **D4.** The gate's signal test signals before `make check` starts, so it does
  not test a signal during the check.
  *Next, the owner:* make it wait for the check to start.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L28)
- **D5.** Network access is declared off for governed sessions. On Claude Code
  2.1.260 it was measured open: `git ls-remote` over HTTPS answered.
  `claude.md`'s procedure has no network probe, and `codex.sh` probes a
  subprocess only where `curl` is present.
  *Next, the owner:* add a probe for Claude and run it, then enforce the
  boundary or stop declaring it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L69)
- **D10.** A review that never ran, or stopped half way, can look like one that
  found nothing.
  *Next, the owner:* decide what a review must report about its mandate.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L123)
- **D11.** Two causes of false claims in records are left without a rule:
  running tallies, which go stale as work proceeds, and unchecked claims that
  something is absent or cannot happen.
  *Next, the owner:* decide whether to forbid the first, and whether the rule
  on "measured" reaches the second.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L295)
- **D12.** Reviewers run in the author's worktree with a shell, so the author's
  `make check` may not see a quiet tree.
  *Next, the owner:* decide whether they get their own worktrees.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L602)
- **D56.** `launch.sh codex` creates its worktree and then starts no session:
  Codex's sandbox helper is refused when it runs Codex.
  *Next, the owner:* repair the launcher or the adapter.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L12711)
- **D36, TMPDIR pin.** The pin is in force and not accepted: its Codex half is
  unmeasured until D56 is repaired and the live Codex check runs, and no
  neutral review has seen the final repair and its evidence.
  *Next, the owner:* run the live Codex check, then the review.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L1701)
- **D36, scratch directories.** Whether the rule that a role writes only in its
  own scratch directory is a boundary or a duty to report is not decided.
  *Next, the owner:* decide it.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/DEFECTS.md?plain=1#L1570)
- **Carried, 25: `GOTMPDIR`.** Go commands make temporary directories at the
  root of `GOTMPDIR`, outside a role's own directory, and the roles may not
  override it.
  *Next, the owner:* reconcile the two.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L206)
- **Carried, K.** Nothing prevents a client from leaving empty `.claude`
  directories in fixture trees.
  *Next, the owner:* add a guard, or keep removing them by hand.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/CARRIED-FINDINGS.md?plain=1#L606)
- **Role lists in prose.** *Coverage gap.* `GOVERNANCE.md`, `AGENTS.md` and
  `CLAUDE.md` list the roles in prose, and `ai-governance/scripts/test.sh` does
  not check those lists. Of that prose it checks only that `AGENTS.md` and
  `CLAUDE.md` name the roles' directory.
  *Next, the owner:* add the check, or accept the gap.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/ai-governance/scripts/test.sh#L283)
- **Release v0.3.0: the gate's time limit.** The gate's first run on the
  release commit overran the 30-minute limit of a test binary, and the cause is
  open.
  *Next, the owner:* look for the cause, or raise the limit.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.3.0.md?plain=1#L255)
- **Release v0.3.0: the built binary.** The documented build leaves an
  untracked `depmag` in the checkout, which `.gitignore` does not list.
  *Next, the owner:* list it, or change the documented build.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/implementation/RELEASE-VERIFICATION-v0.3.0.md?plain=1#L390)
