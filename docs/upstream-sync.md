# Following upstream JTS

`scripts/jts-sync.mjs` keeps `upstream/jts/` honest. It needs Node only.

```bash
node scripts/jts-sync.mjs check [--ref master] [--diff]  # verify hashes, compare against upstream
node scripts/jts-sync.mjs pull --ref <tag|sha>           # refresh upstream/jts/ and pin.json
node scripts/jts-sync.mjs anchors                        # check @jts anchor integrity
node scripts/jts-sync.mjs locate <file>:<line>           # Java line -> ported counterpart
pnpm test:scripts                                        # unit tests for the above
```

Exit codes: `0` clean, `1` findings, `2` operational failure. `--ref` defaults to `master`,
upstream's default branch.

`.github/workflows/jts-drift.yml` runs `check` weekly and opens or updates an issue labelled
`jts-drift`. `anchors` runs in CI on every push.

## Applying an upstream change

1. `node scripts/jts-sync.mjs pull --ref <tag|sha>`
2. `git diff upstream/` — this diff is the work order.
3. Apply each hunk to the anchored counterpart in `js/src`, `rs/core/src` and `go/`;
   `locate` finds it from a Java line.
4. `pnpm test && pnpm bench`
5. `node scripts/jts-sync.mjs anchors`

## Anchors

Every ported member carries a tag in its doc comment:

- `@jts Class#member(Args)` — a ported member. The target must exist in a vendored file.
- `@jts-adapter Name` — an original surface or a stand-in for JTS infrastructure.
- `@jts-deviate Name` — an intentional departure from JTS, with the reason beside it.

`anchors` checks both directions: every in-scope Java member has a counterpart, and every anchor
names a real member.

## `pin.json` coverage

A file entry may declare `portedMembers`, listing the only members that must carry an anchor. That
is how a deliberately partial port such as `DD` avoids tagging every unported member. An entry
without the field requires full coverage.

`portedMembers` may name a constant, as `Location.java`'s entry does. The Java scanner only yields
methods, so such an entry is not validated itself; its effect is to drop the unported methods out of
the coverage requirement. Anchors in the port that name a constant are checked separately.

## Vendored JTS tests

A JTS test class is vendored, with `portedMembers`, only when some of its methods are ported, because
an `@jts` anchor must name a vendored file. Today that is `CentroidTest`, `InteriorPointTest`,
`AbstractPointInRingTest`, `RayCrossingCounterTest` and `SimplePointInAreaLocatorTest`.

A JTS test class with no ported counterpart is not vendored. `GeometryTestCase` (replaced by
`node:test`, `cargo test`, Go's `testing` and the XML parsers) and `InteriorPointAreaPerfTest`
(replaced by tinybench, criterion and `testing.B`) are referenced through `@jts-adapter` instead.
