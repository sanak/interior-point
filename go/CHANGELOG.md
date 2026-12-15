# Changelog

All notable changes to the Go module `github.com/sanak/interior-point/go` are documented here.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.2] - 2026-12-15

### Added

- `InteriorPoint` computes a point guaranteed to lie inside a geometry, ported
  from JTS's `InteriorPoint`: a scanline for polygons, the vertex nearest the
  centroid for lines and points.
- `VerifyInteriorPoint` checks a point against a geometry and answers with a
  `Verification`.
- `CentroidFirstInteriorPoint` returns the centroid when it lies inside the
  geometry, and the interior point otherwise.
- Geometries are [`orb`](https://github.com/paulmach/orb) geometries. An
  `orb.Ring` and an `orb.Bound` are treated as polygons.
- The `interior-point` CLI, with the same flags and output as the Rust CLI.
