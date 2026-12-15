---
layout: doc
---

# Go API

Accepts [`orb`](https://github.com/paulmach/orb) geometries and returns an `(orb.Point, bool)`.

The import path is `github.com/sanak/interior-point/go` and the package name is `interiorpoint`, because `go` is a keyword. Write the alias in your imports:

```go
import (
	"math"

	"github.com/paulmach/orb"
	interiorpoint "github.com/sanak/interior-point/go"
)
```

## `InteriorPoint(geom)`

Computes an interior point of the given geometry, dispatching by dimension.

**Parameters:**

- `geom orb.Geometry` — Any `orb` geometry

**Returns:** `(orb.Point, bool)` — The interior point and `true`, or the zero point and `false` if the geometry is empty. `false` plays the part of Rust's `None`.

```go
polygon := orb.Polygon{{{0, 0}, {6, 0}, {6, 2}, {2, 2}, {2, 8}, {0, 8}, {0, 0}}}
interiorpoint.InteriorPoint(polygon) // => orb.Point{1, 5}, true
```

Returns `false` for empty geometries:

```go
interiorpoint.InteriorPoint(orb.Polygon{}) // => orb.Point{}, false
```

A line with a NaN ordinate has no centroid to measure its vertices against, so it returns `false` as well, where JTS throws a `NullPointerException`:

```go
interiorpoint.InteriorPoint(orb.LineString{{0, 0}, {math.NaN(), 1}, {2, 2}}) // => orb.Point{}, false
```

## `VerifyInteriorPoint(point, geometry)`

Checks a point against the geometry it was computed from, using a point-in-polygon locator that shares no code with the algorithm that produced the point. It answers a question about this module's output, not about the input's OGC validity — an invalid geometry can still yield a point that verifies.

**Parameters:**

- `point *orb.Point` — the point to check, normally the return value of `InteriorPoint`, or `nil`
- `geometry orb.Geometry` — the geometry the point should lie on or in, or `nil`

**Returns:** `Verification` — one of four outcomes:

| Value                        | Reached when                                                                                              |
| ---------------------------- | --------------------------------------------------------------------------------------------------------- |
| `interiorpoint.Interior`     | an area geometry, and the point lies inside it                                                            |
| `interiorpoint.OnGeometry`   | the point lies on the boundary of an area geometry, or is a vertex of a line or point geometry            |
| `interiorpoint.OffGeometry`  | the point lies outside an area geometry, or matches no vertex of a line or point geometry                 |
| `interiorpoint.Unverifiable` | `point` is `nil` or has a non-finite x or y, `geometry` is `nil`, or every element of `geometry` is empty |

Compare the outcome against the constant you mean. `OffGeometry` and `Unverifiable` are not the same thing — `OffGeometry` is a failed check, `Unverifiable` the absence of one — which is why the CLI leaves an unverifiable record at exit code 0. The `String()` output is the four kebab-case strings `interior`, `on-geometry`, `off-geometry` and `unverifiable`, which is what the CLI prints.

When `InteriorPoint` returned `false`, pass `nil` rather than `&p`: `&p` would verify the zero point `(0, 0)`.

```go
square := orb.Polygon{{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}}}
p, ok := interiorpoint.InteriorPoint(square) // => orb.Point{5, 5}, true

var pp *orb.Point
if ok {
	pp = &p
}
interiorpoint.VerifyInteriorPoint(pp, square) // => interiorpoint.Interior
interiorpoint.VerifyInteriorPoint(nil, square) // => interiorpoint.Unverifiable
interiorpoint.VerifyInteriorPoint(pp, nil) // => interiorpoint.Unverifiable
```

## `CentroidFirstInteriorPoint(geom)`

Computes the geometry's centroid and returns it when it lies strictly inside the geometry; otherwise falls back to `InteriorPoint`. A representative point is more useful when it is the centroid: the fallback returns whichever point the scanline algorithm lands on, which depends on how the algorithm is implemented, so this entry point reaches for it as rarely as it can.

**Parameters:**

- `geom orb.Geometry` — Any `orb` geometry

**Returns:** `(orb.Point, bool)` — The point and `true`, or the zero point and `false` if empty

Area geometries take the centroid only when it locates as interior. Strictly inside means the interior and nothing else: a centroid lying exactly on the boundary is rejected and `InteriorPoint` runs. Line and point geometries delegate to `InteriorPoint` unchanged, since at those dimensions it already returns the vertex nearest the centroid.

```go
triangle := orb.Polygon{{{0, 0}, {6, 0}, {0, 6}, {0, 0}}}
interiorpoint.CentroidFirstInteriorPoint(triangle) // => orb.Point{2, 2}, true
interiorpoint.InteriorPoint(triangle) // => orb.Point{1.5, 3}, true
```

The return value is the point alone; which of the two branches produced it is not reported. A caller that needs to know can compare the result against a centroid it computes itself. Every path that does not accept the centroid ends in `InteriorPoint`, so a degenerate geometry behaves exactly as it does through `InteriorPoint`.

## Differences from the Rust API

The two ports agree on every geometry both can express. They differ where `orb` and `geo-types` model things differently.

`orb.Ring` is handled as `orb.Polygon{ring}` and `orb.Bound` as `bound.ToPolygon()`, which is `orb`'s own convention in `geojson.NewGeometry`. Rust treats the corresponding `Rect`, `Triangle` and `Line` as empty.

```go
interiorpoint.InteriorPoint(orb.Bound{Min: orb.Point{0, 0}, Max: orb.Point{10, 10}}) // => orb.Point{5, 5}, true
interiorpoint.InteriorPoint(orb.Ring{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}}) // => orb.Point{5, 5}, true
```

An open ring is closed, as `geo-types`' `Polygon::new` does:

```go
interiorpoint.InteriorPoint(orb.Polygon{{{0, 0}, {10, 0}, {10, 10}, {0, 10}}}) // => orb.Point{5, 5}, true
```

A `nil` geometry, or a type outside `orb`'s nine, is empty:

```go
interiorpoint.InteriorPoint(nil) // => orb.Point{}, false
```

## Type Reference

| Type           | Definition                                                               |
| -------------- | ------------------------------------------------------------------------ |
| `orb.Geometry` | `orb.Geometry`, the interface every `orb` geometry satisfies             |
| `orb.Point`    | `[2]float64`, as `{x, y}`                                                |
| `Verification` | an integer type: `Interior`, `OnGeometry`, `OffGeometry`, `Unverifiable` |

`InteriorPoint`, `VerifyInteriorPoint`, `Verification` and `CentroidFirstInteriorPoint` are the module's whole public surface.
