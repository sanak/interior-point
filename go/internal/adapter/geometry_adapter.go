// Package adapter is the adapter between JTS's geometry model and orb. Every
// geometry-model helper the ported algorithms need lives here and nowhere else.
//
// `Coordinate` maps to orb.Point. `Envelope` is defined here, because orb.Bound cannot be
// null, and wraps an orb.Bound.
package adapter

import (
	"math"

	"github.com/paulmach/orb"
)

// Envelope is JTS's Envelope: an orb.Bound that can also be null (empty).
type Envelope struct {
	Bound  orb.Bound
	IsNull bool
}

// NullEnvelope is the empty envelope; it intersects nothing.
var NullEnvelope = Envelope{IsNull: true}

// Reshapes orb's geometries into the nine shapes the algorithms handle: an orb.Ring
// becomes orb.Polygon{ring}, an orb.Bound becomes its ToPolygon(), and an open non-empty
// polygon ring is closed, as geo-types' Polygon::new does for the Rust port. orb never
// closes rings. It recurses into an orb.Collection and returns the input itself when
// nothing needed changing. It never mutates the caller's slices.
//
// @jts-adapter Geometry.normalize()
func Normalize(g orb.Geometry) orb.Geometry {
	switch g := g.(type) {
	case orb.Ring:
		return normalizePolygon(orb.Polygon{g})
	case orb.Bound:
		return g.ToPolygon()
	case orb.Polygon:
		return normalizePolygon(g)
	case orb.MultiPolygon:
		var out orb.MultiPolygon
		for i, p := range g {
			np := normalizePolygon(p)
			if out == nil && !sameRings(np, p) {
				out = make(orb.MultiPolygon, len(g))
				copy(out, g[:i])
			}
			if out != nil {
				out[i] = np
			}
		}
		if out == nil {
			return g
		}
		return out
	case orb.Collection:
		var out orb.Collection
		for i, m := range g {
			nm := Normalize(m)
			if out == nil && !sameGeometry(nm, m) {
				out = make(orb.Collection, len(g))
				copy(out, g[:i])
			}
			if out != nil {
				out[i] = nm
			}
		}
		if out == nil {
			return g
		}
		return out
	}
	return g
}

// Closes every open non-empty ring, copying only what changes.
func normalizePolygon(p orb.Polygon) orb.Polygon {
	var out orb.Polygon
	for i, r := range p {
		if len(r) == 0 || r[0] == r[len(r)-1] {
			if out != nil {
				out[i] = r
			}
			continue
		}
		if out == nil {
			out = make(orb.Polygon, len(p))
			copy(out, p[:i])
		}
		closed := make(orb.Ring, len(r)+1)
		copy(closed, r)
		closed[len(r)] = r[0]
		out[i] = closed
	}
	if out == nil {
		return p
	}
	return out
}

func sameRings(a, b orb.Polygon) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if len(a[i]) != len(b[i]) || (len(a[i]) > 0 && &a[i][0] != &b[i][0]) {
			return false
		}
	}
	return true
}

// Whether Normalize returned its input untouched.
func sameGeometry(a, b orb.Geometry) bool {
	switch a := a.(type) {
	case orb.Polygon:
		b, ok := b.(orb.Polygon)
		return ok && sameRings(a, b)
	case orb.MultiPolygon:
		b, ok := b.(orb.MultiPolygon)
		if !ok || len(a) != len(b) {
			return false
		}
		for i := range a {
			if !sameRings(a[i], b[i]) {
				return false
			}
		}
		return true
	case orb.Collection:
		b, ok := b.(orb.Collection)
		if !ok || len(a) != len(b) {
			return false
		}
		for i := range a {
			if !sameGeometry(a[i], b[i]) {
				return false
			}
		}
		return true
	case orb.Ring, orb.Bound:
		return false // always reshaped
	}
	return true
}

// Computes a ring's envelope in a single pass. JTS caches this on the
// LinearRing; an orb.Ring cannot, so callers share the result instead.
//
// Returns NullEnvelope for an empty ring, since orb.Bound cannot represent JTS's empty
// Envelope; both intersect nothing.
//
// @jts-adapter LinearRing.getEnvelopeInternal()
func EnvelopeInternal(ring []orb.Point) Envelope {
	minX := math.Inf(1)
	minY := math.Inf(1)
	maxX := math.Inf(-1)
	maxY := math.Inf(-1)
	if len(ring) == 0 {
		return NullEnvelope
	}
	for _, c := range ring {
		if c[0] < minX {
			minX = c[0]
		}
		if c[0] > maxX {
			maxX = c[0]
		}
		if c[1] < minY {
			minY = c[1]
		}
		if c[1] > maxY {
			maxY = c[1]
		}
	}
	return Envelope{Bound: orb.Bound{Min: orb.Point{minX, minY}, Max: orb.Point{maxX, maxY}}}
}

// Widens a to cover b, treating a null envelope as the empty envelope. A private
// helper of EnvelopeInternalGeometry.
func union(a, b Envelope) Envelope {
	if a.IsNull {
		return b
	}
	if b.IsNull {
		return a
	}
	return Envelope{Bound: orb.Bound{
		Min: orb.Point{math.Min(a.Bound.Min[0], b.Bound.Min[0]), math.Min(a.Bound.Min[1], b.Bound.Min[1])},
		Max: orb.Point{math.Max(a.Bound.Max[0], b.Bound.Max[0]), math.Max(a.Bound.Max[1], b.Bound.Max[1])},
	}}
}

// A whole geometry's envelope; EnvelopeInternal is the ring form, split out
// because orb has no type spanning rings and geometries.
//
// A polygon's envelope is its shell's, since holes cannot widen it. Returns
// NullEnvelope for an empty geometry.
//
// @jts-adapter Geometry.getEnvelopeInternal()
func EnvelopeInternalGeometry(g orb.Geometry) Envelope {
	switch g := g.(type) {
	case orb.Point:
		return EnvelopeInternal([]orb.Point{g})
	case orb.MultiPoint:
		return EnvelopeInternal(g)
	case orb.LineString:
		return EnvelopeInternal(g)
	case orb.MultiLineString:
		acc := NullEnvelope
		for _, ls := range g {
			acc = union(acc, EnvelopeInternal(ls))
		}
		return acc
	case orb.Ring:
		return EnvelopeInternalGeometry(orb.Polygon{g})
	case orb.Polygon:
		if len(g) == 0 {
			return NullEnvelope
		}
		return EnvelopeInternal(g[0])
	case orb.MultiPolygon:
		acc := NullEnvelope
		for _, p := range g {
			acc = union(acc, EnvelopeInternalGeometry(p))
		}
		return acc
	case orb.Bound:
		return Envelope{Bound: g}
	case orb.Collection:
		acc := NullEnvelope
		for _, m := range g {
			acc = union(acc, EnvelopeInternalGeometry(m))
		}
		return acc
	}
	return NullEnvelope
}

// Tests whether an envelope contains a point, boundary included. The null envelope is
// empty and intersects nothing.
//
// Written as a test for being outside, as in JTS, so a NaN ordinate does not by
// itself put the point outside.
//
// @jts-adapter Envelope.intersects(Coordinate)
func EnvelopeIntersectsCoordinate(env Envelope, p orb.Point) bool {
	if env.IsNull {
		return false
	}
	r := env.Bound
	return !(p[0] > r.Max[0] || p[0] < r.Min[0] || p[1] > r.Max[1] || p[1] < r.Min[1])
}

// A nil geometry and a type outside orb's nine are empty, as Rust's `_ => true` is.
//
// @jts-adapter Geometry.isEmpty()
func IsGeometryEmpty(g orb.Geometry) bool {
	switch g := g.(type) {
	case orb.Point:
		return false // an orb.Point cannot be empty
	case orb.MultiPoint:
		return len(g) == 0
	case orb.LineString:
		return len(g) == 0
	case orb.MultiLineString:
		for _, ls := range g {
			if len(ls) != 0 {
				return false
			}
		}
		return true
	case orb.Ring:
		return len(g) == 0
	case orb.Polygon:
		return len(g) == 0 || len(g[0]) == 0
	case orb.MultiPolygon:
		for _, p := range g {
			if !IsGeometryEmpty(p) {
				return false
			}
		}
		return true
	case orb.Bound:
		return false
	case orb.Collection:
		for _, m := range g {
			if !IsGeometryEmpty(m) {
				return false
			}
		}
		return true
	}
	return true
}

// The topological dimension of a geometry: 0 for puntal, 1 for lineal, 2 for
// areal. A Collection takes the highest dimension among its members.
// Unlike dimensionNonEmpty, empty elements are not skipped. An empty Collection, nil and a
// type outside orb's nine are -1.
//
// @jts-adapter Geometry.getDimension()
func Dimension(g orb.Geometry) int {
	switch g := g.(type) {
	case orb.Point, orb.MultiPoint:
		return 0
	case orb.LineString, orb.MultiLineString:
		return 1
	case orb.Ring, orb.Polygon, orb.MultiPolygon, orb.Bound:
		return 2
	case orb.Collection:
		dim := -1
		for _, m := range g {
			if d := Dimension(m); d > dim {
				dim = d
			}
		}
		return dim
	}
	return -1
}

// The coordinates of every non-empty element whose own Dimension equals
// dim, in traversal order, descending through a Collection.
//
// dim is a parameter because computing dimensionNonEmpty here would make
// the adapter depend on the algorithm package.
//
// @jts-adapter Geometry.getCoordinates()
func CoordinatesAtDimension(g orb.Geometry, dim int) []orb.Point {
	var coordinates []orb.Point
	return collectCoordinatesAtDimension(g, dim, coordinates)
}

// The traversal behind CoordinatesAtDimension, appending into one buffer
// so a nested collection does not allocate per level.
func collectCoordinatesAtDimension(g orb.Geometry, dim int, out []orb.Point) []orb.Point {
	if gc, ok := g.(orb.Collection); ok {
		for _, m := range gc {
			out = collectCoordinatesAtDimension(m, dim, out)
		}
		return out
	}
	if IsGeometryEmpty(g) || Dimension(g) != dim {
		return out
	}
	switch g := g.(type) {
	case orb.Point:
		out = append(out, g)
	case orb.MultiPoint:
		out = append(out, g...)
	case orb.LineString:
		out = append(out, g...)
	case orb.MultiLineString:
		for _, ls := range g {
			out = append(out, ls...)
		}
	case orb.Ring:
		out = append(out, g...)
	case orb.Polygon:
		for _, r := range g {
			out = append(out, r...)
		}
	case orb.MultiPolygon:
		for _, p := range g {
			for _, r := range p {
				out = append(out, r...)
			}
		}
	case orb.Bound:
		out = collectCoordinatesAtDimension(g.ToPolygon(), dim, out)
	}
	return out
}

// @jts-adapter Coordinate.distance(Coordinate)
func Distance(a, b orb.Point) float64 {
	dx := a[0] - b[0]
	dy := a[1] - b[1]
	return math.Sqrt(float64(dx*dx) + float64(dy*dy))
}
