package algorithm

// Computes a point in the interior of an point geometry.
// <h2>Algorithm</h2>
// Find a point which is closest to the centroid of the geometry.
//
// @jts InteriorPointPoint

import (
	"math"

	"github.com/paulmach/orb"

	"github.com/sanak/interior-point/go/internal/adapter"
)

type InteriorPointPoint struct {
	centroid      orb.Point
	hasCentroid   bool
	minDistance   float64
	interiorPoint orb.Point
	hasInterior   bool
}

// @jts InteriorPointPoint#InteriorPointPoint(Geometry)
func newInteriorPointPoint(g orb.Geometry) *InteriorPointPoint {
	centroid, ok := GetCentroid(g)
	intPt := &InteriorPointPoint{
		centroid:    centroid,
		hasCentroid: ok,
		minDistance: math.MaxFloat64,
	}
	intPt.addGeometry(g)
	return intPt
}

// Tests the point(s) defined by a Geometry for the best inside point.
// If a Geometry is not of dimension 0 it is not tested.
// @param geom the geometry to add
// @jts InteriorPointPoint#add(Geometry)
func (p *InteriorPointPoint) addGeometry(geom orb.Geometry) {
	if adapter.IsGeometryEmpty(geom) {
		return
	}
	switch geom := geom.(type) {
	case orb.Point:
		p.addCoordinate(geom)
	// orb's MultiPoint is not a GeometryCollection, so it is expanded here.
	case orb.MultiPoint:
		for _, pt := range geom {
			p.addCoordinate(pt)
		}
	case orb.Collection:
		for _, g := range geom {
			p.addGeometry(g)
		}
	}
}

// @jts InteriorPointPoint#add(Coordinate)
func (p *InteriorPointPoint) addCoordinate(point orb.Point) {
	adapter.AssertTrue(p.hasCentroid, "centroid is set for a non-empty input")
	dist := adapter.Distance(point, p.centroid)
	if dist < p.minDistance {
		p.interiorPoint = point
		p.hasInterior = true
		p.minDistance = dist
	}
}

// @jts InteriorPointPoint#getInteriorPoint()
func (p *InteriorPointPoint) getInteriorPoint() (orb.Point, bool) {
	return p.interiorPoint, p.hasInterior
}

// Computes an interior point for the
// puntal components of a Geometry.
//
// @param geom the geometry to compute
// @return the computed interior point,
// or <code>nil</code> if the geometry has no puntal components
// @jts InteriorPointPoint#getInteriorPoint(Geometry)
// @jts-deviate package-level name (avoids colliding with the other files' factories).
func interiorPointPoint(geom orb.Geometry) (orb.Point, bool) {
	intPt := newInteriorPointPoint(geom)
	return intPt.getInteriorPoint()
}
