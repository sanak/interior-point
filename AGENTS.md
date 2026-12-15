# AGENTS.md

Guidance for anyone — human or coding agent — changing this repository. The reasoning behind the rules
below is in [`docs/architecture.md`](docs/architecture.md) and
[`docs/jts-porting-rules.md`](docs/jts-porting-rules.md).

## Project

A port of JTS's `InteriorPoint` algorithm to **TypeScript**, **Rust** and **Go** as independent
libraries. It computes a point guaranteed to lie inside a geometry: a scanline for polygons, the
vertex nearest the centroid for lines and points.

## Layout (pnpm workspace)

- `js/` — TypeScript library `interior-point`, GeoJSON-native, no runtime dependencies; the bundled
  CLI uses `betterknown`.
- `rs/` — Rust workspace. `rs/core/` is the published crate `interior-point` (`geo-types` is its
  only required dependency; the `cli` feature adds the rest). `rs/wasm/` holds the wasm-bindgen
  bindings, `publish = false`.
- `go/` — Go module `github.com/sanak/interior-point/go`, package `interiorpoint`; `orb` is its only
  dependency. The CLI is `go/cmd/interior-point` over `go/internal/cli`; tests under `go/test/`
  mirror `upstream/jts/test/`.
- `upstream/jts/` — verbatim JTS sources and test resources, pinned by `upstream/jts/pin.json`.
  **Never edit these files.** `js/src`, `rs/core/src` and `go/internal` mirror `upstream/jts/main/`,
  and the test trees mirror `upstream/jts/test/`, so each pair can be folder-diffed.
- `docs/` — documentation. Only `docs/site/` (VitePress) and `docs/slides/` (Marp) are published.
  To publish a document, move it into `docs/site/`; do not reach for `srcExclude`.
- `examples/` — the benchmark app and its data. `testdata/` — locally generated fixtures only.

## Commands

```bash
pnpm test             # scripts + js + rs (--all-features) + go + docs examples
pnpm lint && pnpm format:check
pnpm typecheck:js     # the only typecheck covering js/test
pnpm build:js && pnpm typecheck:docs   # docs types come from the built declarations
pnpm docs:dev         # quit with q
pnpm slides:build
pnpm bench
```

Rust: pass `--all-features` to `cargo test`, `cargo clippy --all-targets` and `cargo build`. The
`cli` feature is off by default, so without it the CLI binary and `tests/cli/` are silently
skipped. Run the CLI from a checkout with
`cargo run -p interior-point --features cli -- -i "POINT (1 2)"`.

Go is installed outside the repo (it is not in `mise.toml`). Check it with
`cd go && gofmt -l . && go vet ./... && go test ./...`, and run the CLI from a checkout with
`cd go && go run ./cmd/interior-point -i "POINT (1 2)"`.

WASM: `rustup target add wasm32-unknown-unknown && cd rs/wasm && wasm-pack build`.
`test-wasm.yml` builds it and smoke-tests the exported functions.

## CI guards

- `node scripts/jts-sync.mjs anchors` — every ported member carries a `@jts` anchor naming its JTS
  counterpart, and every anchor names a real member. See [`docs/upstream-sync.md`](docs/upstream-sync.md).
- `pnpm test:docs` (`scripts/docs-examples.mjs`) — runs every `typescript`, `rust` and `go` block in
  the tracked Markdown and checks each `// =>` comment against the value the code produces. Two rules:
  1. A `// =>` holds one value and nothing else; put explanations in prose or on their own line.
     Go is the exception: its `// =>` holds a result list such as `orb.Point{1, 5}, true`.
  2. All blocks of one language in one file are concatenated into one program, so a later block may
     use an earlier binding but must not redeclare it.

  Inside a `::: code-group`, give each block a tab title (` ```typescript [TypeScript] `) or VitePress
  drops it. `docs/slides/` and `rs/core/README.md` (already a doctest) are exempt.

## Rules

- **Upstream sync**: follow [`docs/upstream-sync.md`](docs/upstream-sync.md). Tag ported code with
  `@jts`, original surfaces with `@jts-adapter`, and intentional departures with `@jts-deviate`.
- **JTS comments**: copy them in their Java form (wording, line breaks, `/**` / `/*` / `//`); see
  [the comment rule](docs/jts-porting-rules.md#the-comment-rule) for the few departures allowed.
- **Adapter boundary**: geometry-model helpers live only in `js/src/GeometryAdapter.ts`,
  `rs/core/src/geometry_adapter.rs` and `go/internal/adapter/geometry_adapter.go`. `Coordinate` is
  the TypeScript name for GeoJSON's `Position`; ESLint bans importing `Position` anywhere else in
  `js/src`.
- **Three ports, one behaviour**: a change to `js/src` needs its counterparts in `rs/core/src` and
  `go/`. The three CLIs must produce byte-identical output, except for the divergences listed in
  `docs/site/cli.md`. Where TypeScript and Rust differ, Go follows Rust.
- **Public surface** (kept identical across `js/src/index.ts`, `rs/core/src/lib.rs`,
  `rs/wasm/src/lib.rs` and the Go root package `go/`, minus the types WASM has no use for):
  `interiorPoint`, `verifyInteriorPoint`, `Verification`, `centroidFirstInteriorPoint` and the
  `Coordinate` type (TS) / their snake_case equivalents (Rust) / `InteriorPoint`,
  `VerifyInteriorPoint`, `Verification`, `CentroidFirstInteriorPoint` (Go, which uses `orb.Point`).
  Everything else stays internal (`pub(crate)` in Rust, `go/internal/` in Go).
- **Tests**: port the JTS test first, then implement. The JS runner is `node:test` with the glob
  `test/**/*Test.ts`, so a test file not matching it is skipped. Relative imports under `js/` carry
  an explicit `.ts` extension. Each Rust integration test under `rs/core/tests/` needs a `[[test]]`
  entry in `rs/core/Cargo.toml`. Go's ported JTS tests go under `go/test/`; tests of port-original
  code sit beside that code as `_test.go`.
- **Style**: everything in English. `printWidth` is 120 to match JTS; keep it. Commit messages are
  single-line Conventional Commits.
- **Comments** explain what the code cannot say. History, measurements and the reasons behind a
  change belong in the commit message or pull request.

## Slides

`pnpm slides:build` converts every `docs/slides/<event>/index.md` into
`docs/slides/dist/<event>/index.html` and copies the deck's other files alongside, so a relative
image path works from both. `ci.yml` copies the result into the site under `/slides/<event>/`; it is
the only Pages publisher, so do not deploy a deck from another workflow.

- Raw HTML in a deck must be allowlisted in the top-level `html` key of `marp.config.mjs` (nesting
  it under `options` is silently ignored). Use it only where Markdown cannot express the markup,
  such as emphasis inside a code block, written as `<pre is="marp-pre" data-auto-scaling="downscale-only">`.
- Marp shrinks a code block until its longest line fits, so two blocks on one slide come out the
  same size only if their longest lines are about as long.
- PDF/PPTX export needs `--allow-local-files`, or local images are dropped without an error.

## OGP images

`pnpm og` regenerates the Open Graph images through Playwright. It needs a browser and a network, so
it runs by hand and its output is committed. Targets are `docs`, `benchmark-table` and
`benchmark-map-table`; `--write` requires `--only`, and the benchmark targets need
`pnpm examples:wasm` first.

## Releasing

See [`docs/releasing.md`](docs/releasing.md).
