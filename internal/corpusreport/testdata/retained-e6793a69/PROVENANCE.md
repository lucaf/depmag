# Retained regression fixtures

These fourteen tables are the committed `docs/implementation/corpus-data/*.tsv`
of the unaccepted branch `candidate/corpus-report` at its tip
`e6793a69fbdeb39e30c076031ba62abf1db6937e`, copied on 2026-10-17 with

```sh
git show e6793a69:docs/implementation/corpus-data/<name>.tsv > <name>.tsv
```

They are comparison fixtures only (CORPUS-REPORT-PLAN.md §6 and §9, Q3): no
generator reads them, and no generated table or block is derived from them.
`TestRegressionAgainstRetainedTables` compares the regenerated tables with
them: byte for byte where a table's format is unchanged, and by named
quantities where it changed, with every difference listed in that test.
Agreement with them is not proof of correctness; both implementations read
the same archive. The hand-worked fixtures under `../handworked/` are what
establish the calculations independently.

SHA-256 of each copy, as `shasum -a 256` printed it on 2026-10-17:

```text
500d4b28fa68385074e8c05790af7549560b9db13cf35e761f2e1868dd6a846e  aggregates.tsv
de2708751a44620ff2b9be4dc86d0de625928fc499c27222b61aa69c81fa1265  archive.tsv
416b65402c161c52383590ffa697c54c3c0acb68c677efa785d0930a298db72d  comparisons.tsv
aee3d8f96ed32695829dc52fca6d9ed6df02c3d9851ef9b70566c7397a9251bf  configs.tsv
52fc101f2daf4e3870c1fec85dfb5b82773cadb4026416079c858a0f4caee6e2  configurations.tsv
6a9804ba5f630c161b2158169efa4a0e9498454e999f7ae7c19f117db3b19816  criteria.tsv
71da5c7d455964656ef5b9cbb3b05d6d3f1fce43606881d0af59a4caf6de64fd  findings.tsv
a59eab1a536b40b6679c31e1926915cbea40874c000f753890af86a4ce57a32e  membership.tsv
6589ee13bd331ff93ccd1eb653677603fa2e31f5e39ce6c0072aa14a4ea768d2  registration.tsv
9fab22ad7fd7f5244a25ccefba9341debe7919e2b9085726324050ade043d2b5  repositories.tsv
f291c2ab776c79aa99b87509cb56a281d334555a1ec123c515e4be27c766cb2c  sensitivity.tsv
9b20d4b71204d9bf8337df0e093fdd093ec76cd4bc133e059ce86e8e36ecd047  sessions.tsv
78150f27219de768ab53e1530e7ba9b1bf8095895051529bb99894a1bb93a5f9  strata.tsv
8a8f0bd37d3affbac186007c57f63f61f65ba0af0d5e2349b750677816ecd6fb  targets.tsv
```
