# Architecture

How the two ports are put together. The rules that shaped them are in
[`jts-porting-rules.md`](jts-porting-rules.md); day-to-day commands are in
[`AGENTS.md`](../AGENTS.md).

## Entry points

| TypeScript                   | Rust                            | What it does                                            |
| ---------------------------- | ------------------------------- | ------------------------------------------------------- |
| `interiorPoint`              | `interior_point`                | JTS's `InteriorPoint`, dispatched by dimension          |
| `verifyInteriorPoint`        | `verify_interior_point`         | Checks a computed point against its geometry            |
| `centroidFirstInteriorPoint` | `centroid_first_interior_point` | Returns the centroid if strictly inside, else the above |
| `Verification`               | `Verification`                  | The verdict `verifyInteriorPoint` returns               |

The last three have no JTS member behind them and are tagged `@jts-adapter`. The nearest JTS
relative of `verifyInteriorPoint` is the private test helper `InteriorPointTest#checkInteriorPoint`,
which is why the verify sweep test, not the API module, carries that `@jts` anchor.
`centroidFirstInteriorPoint` composes `Centroid` and `SimplePointInAreaLocator`, each anchored where
it is defined.

## Supporting ports

| Module (TS / Rust)                                                                | Purpose                                  |
| --------------------------------------------------------------------------------- | ---------------------------------------- |
| `algorithm/Centroid` / `algorithm/centroid.rs`                                    | Weighted centroid for any dimension      |
| `algorithm/Orientation` / `algorithm/orientation.rs`                              | `isCCW` and `index`                      |
| `algorithm/CGAlgorithmsDD` / `algorithm/cg_algorithms_dd.rs`                      | Robust orientation via double-double     |
| `math/DD` / `math/dd.rs`                                                          | The subset of `DD` those predicates need |
| `GeometryAdapter` / `geometry_adapter.rs`                                         | The geometry-model boundary (below)      |
| `Assert` / — (Rust uses `assert!`)                                                | Shim for JTS's `Assert`                  |
| `geom/Location` / `geom/location.rs`                                              | INTERIOR / BOUNDARY / EXTERIOR           |
| `algorithm/PointLocation` / `algorithm/point_location.rs`                         | `locateInRing`, `isInRing`               |
| `algorithm/RayCrossingCounter` / `algorithm/ray_crossing_counter.rs`              | Crossing count                           |
| `algorithm/locate/SimplePointInAreaLocator` / `…/simple_point_in_area_locator.rs` | Point-in-area location                   |

The last four form the point-in-polygon stack. `interiorPoint` never reaches them; they serve
`verifyInteriorPoint`, `centroidFirstInteriorPoint`, and the world tests' containment assertions.
They replaced two third-party predicates (`point-in-polygon-hao`, `geo`'s `Contains`). They are not
exported: `js/src/index.ts` does not re-export them and Rust keeps them `pub(crate)`.

## Adapter boundary

`js/src/GeometryAdapter.ts` and `rs/core/src/geometry_adapter.rs` are the only places a
geometry-model helper may be defined.

| JTS                                | TypeScript                                 | Rust                             |
| ---------------------------------- | ------------------------------------------ | -------------------------------- |
| `Coordinate`                       | `Coordinate` (alias of GeoJSON `Position`) | `geo_types::Coord<f64>`          |
| `Geometry`                         | `GeoJSON.Geometry`                         | `geo_types::Geometry<f64>`       |
| `Polygon`                          | `GeoJSON.Polygon`                          | `geo_types::Polygon<f64>`        |
| `LinearRing` / `Coordinate[]`      | `Coordinate[]`                             | `&[Coord<f64>]`                  |
| `Envelope`                         | adapter's `Envelope` record                | `geo_types::Rect<f64>`           |
| `Geometry.isEmpty()`               | `isGeometryEmpty`                          | `is_geometry_empty`              |
| `Geometry.getDimension()`          | `dimension`                                | `dimension`                      |
| `Coordinate.distance(Coordinate)`  | `distance`                                 | `distance`                       |
| `LinearRing.getEnvelopeInternal()` | `envelopeInternal`                         | `envelope_internal`              |
| `Envelope.intersects(Coordinate)`  | `envelopeIntersectsCoordinate`             | `envelope_intersects_coordinate` |
| `Geometry.getEnvelopeInternal()`   | `envelopeInternalGeometry`                 | `envelope_internal_geometry`     |
| `Assert.isTrue`                    | `assertTrue` (`js/src/Assert.ts`)          | `assert!`                        |
| `List<Double>`                     | `number[]`                                 | `Vec<f64>` / `&mut [f64]`        |
| —                                  | `coordinatesAtDimension`                   | `coordinates_at_dimension`       |

`getEnvelopeInternal()` is split in two because neither target model has a supertype spanning rings
and geometries. Rust computes envelopes itself rather than through `geo`, which is not a dependency,
and returns `Option<Rect<f64>>` because `Rect` cannot represent an empty envelope.

`coordinatesAtDimension` feeds the vertex comparison in `verifyInteriorPoint`. `Coord<f64>` has no Z,
so Rust compares x and y only, while TypeScript compares the whole `Position`; at dimension 2 both
defer to the planar locator.

## CLI

Both packages ship an `interior-point` CLI. It is an original surface (`@jts-adapter`) modelled on
JTS's `jtsop`; nothing is ported from it.

| Module (TS / Rust)                                | Responsibility                                    |
| ------------------------------------------------- | ------------------------------------------------- |
| `cli/args.ts` / `cli/args.rs`                     | Flag parsing into an options record               |
| `cli/io.ts` / `cli/io.rs`                         | Reading, format detection, parsing, serialisation |
| `cli/run.ts` / `cli/run.rs`                       | `run(argv, out, err, readStdin) -> exit code`     |
| `bin/interior-point.ts` / `bin/interior_point.rs` | Process wiring only                               |

`run` writes to caller-supplied sinks, so both CLIs are tested in-process. All format knowledge
lives in `io`.

- TypeScript emits the CLI with its own `tsc` pass (`js/tsconfig.cli.json`), and `betterknown` is a
  runtime dependency.
- Rust gates the whole `cli` module behind the non-default `cli` feature, so library users pull none
  of `wkt`, `geojson`, `clap`, `ryu`, `serde` or the JSON crates. The `[[bin]]` entry is written out
  so the command is named `interior-point`, not `interior_point`. `wkt` is also a dev-dependency so
  the WKT test helpers build without the feature.
- The Rust CLI reads the GeoJSON Feature envelope through `serde_json_lenient` with
  `preserve_order`, so member order survives, and writes numbers from `ryu`'s digits so its output
  matches the TypeScript CLI byte for byte.

## Tests

Both languages mirror JTS's test layout, with two Rust exceptions caused by visibility: an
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
