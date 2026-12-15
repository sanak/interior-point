# Architecture

How the three ports are put together. The rules that shaped them are in
[`jts-porting-rules.md`](jts-porting-rules.md); day-to-day commands are in
[`AGENTS.md`](../AGENTS.md).

## Entry points

| TypeScript                   | Rust                            | Go                           | What it does                                            |
| ---------------------------- | ------------------------------- | ---------------------------- | ------------------------------------------------------- |
| `interiorPoint`              | `interior_point`                | `InteriorPoint`              | JTS's `InteriorPoint`, dispatched by dimension          |
| `verifyInteriorPoint`        | `verify_interior_point`         | `VerifyInteriorPoint`        | Checks a computed point against its geometry            |
| `centroidFirstInteriorPoint` | `centroid_first_interior_point` | `CentroidFirstInteriorPoint` | Returns the centroid if strictly inside, else the above |
| `Verification`               | `Verification`                  | `Verification`               | The verdict `verifyInteriorPoint` returns               |

Go's are in the root package `interiorpoint` (`go/interior_point.go`, `go/verify_interior_point.go`,
`go/centroid_first_interior_point.go`); everything they call is under `go/internal/`.

The last three have no JTS member behind them and are tagged `@jts-adapter`. The nearest JTS
relative of `verifyInteriorPoint` is the private test helper `InteriorPointTest#checkInteriorPoint`,
which is why the verify sweep test, not the API module, carries that `@jts` anchor.
`centroidFirstInteriorPoint` composes `Centroid` and `SimplePointInAreaLocator`, each anchored where
it is defined.

## Supporting ports

| Module (TS / Rust)                                                                | Go (under `go/internal/`)                          | Purpose                                  |
| --------------------------------------------------------------------------------- | -------------------------------------------------- | ---------------------------------------- |
| `algorithm/Centroid` / `algorithm/centroid.rs`                                    | `algorithm/centroid.go`                            | Weighted centroid for any dimension      |
| `algorithm/Orientation` / `algorithm/orientation.rs`                              | `algorithm/orientation.go`                         | `isCCW` and `index`                      |
| `algorithm/CGAlgorithmsDD` / `algorithm/cg_algorithms_dd.rs`                      | `algorithm/cg_algorithms_dd.go`                    | Robust orientation via double-double     |
| `math/DD` / `math/dd.rs`                                                          | `math/dd.go`                                       | The subset of `DD` those predicates need |
| `GeometryAdapter` / `geometry_adapter.rs`                                         | `adapter/geometry_adapter.go`                      | The geometry-model boundary (below)      |
| `Assert` / — (Rust uses `assert!`)                                                | `adapter/assert.go`                                | Shim for JTS's `Assert`                  |
| `geom/Location` / `geom/location.rs`                                              | `geom/location.go`                                 | INTERIOR / BOUNDARY / EXTERIOR           |
| `algorithm/PointLocation` / `algorithm/point_location.rs`                         | `algorithm/point_location.go`                      | `locateInRing`, `isInRing`               |
| `algorithm/RayCrossingCounter` / `algorithm/ray_crossing_counter.rs`              | `algorithm/ray_crossing_counter.go`                | Crossing count                           |
| `algorithm/locate/SimplePointInAreaLocator` / `…/simple_point_in_area_locator.rs` | `algorithm/locate/simple_point_in_area_locator.go` | Point-in-area location                   |

The last four form the point-in-polygon stack. `interiorPoint` never reaches them; they serve
`verifyInteriorPoint`, `centroidFirstInteriorPoint`, and the world tests' containment assertions.
They replaced two third-party predicates (`point-in-polygon-hao`, `geo`'s `Contains`). They are not
exported: `js/src/index.ts` does not re-export them, Rust keeps them `pub(crate)` and Go keeps them
under `go/internal/`.

## Adapter boundary

`js/src/GeometryAdapter.ts`, `rs/core/src/geometry_adapter.rs` and
`go/internal/adapter/geometry_adapter.go` are the only places a geometry-model helper may be defined.

| JTS                                | TypeScript                                 | Rust                             | Go                                             |
| ---------------------------------- | ------------------------------------------ | -------------------------------- | ---------------------------------------------- |
| `Coordinate`                       | `Coordinate` (alias of GeoJSON `Position`) | `geo_types::Coord<f64>`          | `orb.Point`                                    |
| `Geometry`                         | `GeoJSON.Geometry`                         | `geo_types::Geometry<f64>`       | `orb.Geometry`                                 |
| `Polygon`                          | `GeoJSON.Polygon`                          | `geo_types::Polygon<f64>`        | `orb.Polygon`                                  |
| `LinearRing` / `Coordinate[]`      | `Coordinate[]`                             | `&[Coord<f64>]`                  | `orb.Ring` / `[]orb.Point`                     |
| `Envelope`                         | adapter's `Envelope` record                | `geo_types::Rect<f64>`           | `adapter.Envelope` (`orb.Bound` plus `IsNull`) |
| `Geometry.isEmpty()`               | `isGeometryEmpty`                          | `is_geometry_empty`              | `IsGeometryEmpty`                              |
| `Geometry.getDimension()`          | `dimension`                                | `dimension`                      | `Dimension`                                    |
| `Coordinate.distance(Coordinate)`  | `distance`                                 | `distance`                       | `Distance`                                     |
| `LinearRing.getEnvelopeInternal()` | `envelopeInternal`                         | `envelope_internal`              | `EnvelopeInternal`                             |
| `Envelope.intersects(Coordinate)`  | `envelopeIntersectsCoordinate`             | `envelope_intersects_coordinate` | `EnvelopeIntersectsCoordinate`                 |
| `Geometry.getEnvelopeInternal()`   | `envelopeInternalGeometry`                 | `envelope_internal_geometry`     | `EnvelopeInternalGeometry`                     |
| `Assert.isTrue`                    | `assertTrue` (`js/src/Assert.ts`)          | `assert!`                        | `AssertTrue` (`go/internal/adapter/assert.go`) |
| `List<Double>`                     | `number[]`                                 | `Vec<f64>` / `&mut [f64]`        | `[]float64`                                    |
| —                                  | `coordinatesAtDimension`                   | `coordinates_at_dimension`       | `CoordinatesAtDimension`                       |
| —                                  | —                                          | —                                | `Normalize`                                    |

`getEnvelopeInternal()` is split in two because no target model has a supertype spanning rings
and geometries. Rust computes envelopes itself rather than through `geo`, which is not a dependency,
and returns `Option<Rect<f64>>` because `Rect` cannot represent an empty envelope. Go has the same
problem with `orb.Bound`, so `adapter.Envelope` wraps one with an `IsNull` flag, and
`NullEnvelope` stands for the empty envelope.

`adapter.Normalize` reshapes a Go input before any algorithm sees it: an `orb.Ring` becomes a
one-ring `orb.Polygon`, an `orb.Bound` its `ToPolygon()`, and an open non-empty polygon ring is
closed, as geo-types' `Polygon::new` does for Rust; orb never closes rings. It copies only what it
changes and never mutates the caller's slices. In the library it runs only at the three public entry
points, so the code under `go/internal/` sees closed rings and no `orb.Ring` or `orb.Bound`
geometry; the tests' `go/test/utils.ReadWKT` calls it too.

`coordinatesAtDimension` feeds the vertex comparison in `verifyInteriorPoint`. `Coord<f64>` and
`orb.Point` have no Z, so Rust and Go compare x and y only, while TypeScript compares the whole
`Position`; at dimension 2 all three defer to the planar locator.

## CLI

All three packages ship an `interior-point` CLI. It is an original surface (`@jts-adapter`)
modelled on JTS's `jtsop`; nothing is ported from it.

| Module (TS / Rust)                                | Go                              | Responsibility                                    |
| ------------------------------------------------- | ------------------------------- | ------------------------------------------------- |
| `cli/args.ts` / `cli/args.rs`                     | `go/internal/cli/args.go`       | Flag parsing into an options record               |
| `cli/io.ts` / `cli/io.rs`                         | `go/internal/cli/io.go`         | Reading, format detection, parsing, serialisation |
| `cli/run.ts` / `cli/run.rs`                       | `go/internal/cli/run.go`        | `run(argv, out, err, readStdin) -> exit code`     |
| `bin/interior-point.ts` / `bin/interior_point.rs` | `go/cmd/interior-point/main.go` | Process wiring only                               |

`run` writes to caller-supplied sinks, so all three CLIs are tested in-process. All format
knowledge lives in `io`.

- TypeScript emits the CLI with its own `tsc` pass (`js/tsconfig.cli.json`), and `betterknown` is a
  runtime dependency.
- Rust gates the whole `cli` module behind the non-default `cli` feature, so library users pull none
  of `wkt`, `geojson`, `clap`, `ryu`, `serde` or the JSON crates. The `[[bin]]` entry is written out
  so the command is named `interior-point`, not `interior_point`. `wkt` is also a dev-dependency so
  the WKT test helpers build without the feature.
- The Rust CLI reads the GeoJSON Feature envelope through `serde_json_lenient` with
  `preserve_order`, so member order survives, and writes numbers from `ryu`'s digits so its output
  matches the TypeScript CLI byte for byte.
- Go uses `orb` and the standard library only. WKT goes through a hand-written reader,
  `go/internal/wkt`, which the tests share, and the GeoJSON envelope through an order-preserving
  JSON reader and a `JSON.stringify`-compatible writer in `go/internal/cli/json.go`. The library
  package imports none of the code under `go/cmd/` and `go/internal/cli`, which is the Go stand-in
  for Rust's `cli` feature. `go/cmd/interior-point/main_unix.go` ignores `SIGPIPE`, so a closed
  stdout exits 1 as in Rust.

## Tests

All three languages mirror JTS's test layout, with two Rust exceptions caused by visibility: an
integration test under `rs/core/tests/` sees only the public API, so tests that need a
`pub(crate)` item live inside the crate.

- `rs/core/src/test/algorithm/centroid_test.rs` drives `TestCentroid.xml` and reaches the shared
  XML parser with `include!`. Tagged `@jts-deviate`.
- `rs/core/src/test/algorithm/interior_point_world_test.rs` asserts containment through the
  `pub(crate)` locator. Tagged `@jts-deviate`.
- The `centroid_first_interior_point` and `verify_interior_point` unit tests are in-file
  `#[cfg(test)] mod tests`.

`rs/core/tests/` holds the tests that need only the public API: `algorithm/interior_point_test.rs`,
the two sweep tests, `cli/interior_point_cli_test.rs` and `utils/`.

On the TypeScript side, `node --import tsx --test 'test/**/*Test.ts'` runs every test file, and
`InteriorPointAreaPerfTest.bench.ts` stays out of the glob because it is a benchmark. tsx does not
typecheck, so `pnpm typecheck:js` is what covers `js/test`.

Go needs no visibility exception: `go/test/` is inside the module, so it may import `go/internal/`.
`go/test/algorithm/` holds the ported JTS tests, the world test and the two sweep tests,
`go/test/cli/` the CLI test, and `go/test/utils/` the XML parser and the SineStar generator.
`go/test/algorithm/interior_point_area_perf_test.go` is a `testing.B` benchmark, run by
`pnpm bench:go`. Tests of port-original code sit beside that code as `_test.go`, in the root
package and under `go/internal/`.
