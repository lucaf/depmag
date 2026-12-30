# Status

What is open now. An entry is deleted when it closes; its history stays in
Git. Each entry gives its old ID where it has one, what is open, the next step
and whose it is, and one link to its evidence.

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
- **O2, the corpus-analyst role.** The role records ownership assertions
  "before measurement", and the owner ruled that they are recorded per
  measurement run.
  *Next, the owner:* amend the role's text, or retire the role.
  [Evidence](https://github.com/lucaf/depmag/blob/99c929fa51b328d686a76be721a3ce42c9dfe4c5/docs/decisions/PENDING-DECISIONS.md?plain=1#L923)
