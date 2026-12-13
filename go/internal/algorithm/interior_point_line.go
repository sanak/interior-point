package algorithm

// Computes a point in the interior of an linear geometry.
// <h2>Algorithm</h2>
// <ul>
// <li>Find an interior vertex which is closest to
// the centroid of the linestring.
// <li>If there is no interior vertex, find the endpoint which is
// closest to the centroid.
// </ul>
//
// @jts InteriorPointLine

import (
	"math"

	"github.com/paulmach/orb"

	"github.com/sanak/interior-point/go/internal/adapter"
)

type InteriorPointLine struct {
	centroid      orb.Point
	hasCentroid   bool
	minDistance   float64
	interiorPoint orb.Point
	hasInterior   bool
}

// @jts InteriorPointLine#InteriorPointLine(Geometry)
func newInteriorPointLine(g orb.Geometry) *InteriorPointLine {
	centroid, ok := GetCentroid(g)
	intPt := &InteriorPointLine{
		centroid:    centroid,
		hasCentroid: ok,
		minDistance: math.MaxFloat64,
	}
	intPt.addInteriorGeometry(g)
	if !intPt.hasInterior {
		intPt.addEndpointsGeometry(g)
	}
	return intPt
}

// @jts InteriorPointLine#getInteriorPoint()
func (l *InteriorPointLine) getInteriorPoint() (orb.Point, bool) {
	return l.interiorPoint, l.hasInterior
}

// Tests the interior vertices (if any)
// defined by a linear Geometry for the best inside point.
// If a Geometry is not of dimension 1 it is not tested.
// @param geom the geometry to add
// @jts InteriorPointLine#addInterior(Geometry)
func (l *InteriorPointLine) addInteriorGeometry(geom orb.Geometry) {
	if adapter.IsGeometryEmpty(geom) {
		return
	}
	switch geom := geom.(type) {
	case orb.LineString:
		l.addInteriorCoordinates(geom)
	// JTS's MultiLineString is a GeometryCollection; orb's is not.
	case orb.MultiLineString:
		for _, ls := range geom {
			// JTS's per-child `isEmpty()` guard.
			if len(ls) == 0 {
				continue
			}
			l.addInteriorCoordinates(ls)
		}
	case orb.Collection:
		for _, g := range geom {
			l.addInteriorGeometry(g)
		}
	}
}

// @jts InteriorPointLine#addInterior(Coordinate[])
func (l *InteriorPointLine) addInteriorCoordinates(pts []orb.Point) {
	for i := 1; i < len(pts)-1; i++ {
		l.add(pts[i])
	}
}

// Tests the endpoint vertices
// defined by a linear Geometry for the best inside point.
// If a Geometry is not of dimension 1 it is not tested.
// @param geom the geometry to add
// @jts InteriorPointLine#addEndpoints(Geometry)
func (l *InteriorPointLine) addEndpointsGeometry(geom orb.Geometry) {
	if adapter.IsGeometryEmpty(geom) {
		return
	}
	switch geom := geom.(type) {
	case orb.LineString:
		l.addEndpointsCoordinates(geom)
	// JTS's MultiLineString is a GeometryCollection; orb's is not.
	case orb.MultiLineString:
		for _, ls := range geom {
			// JTS's per-child `isEmpty()` guard.
			if len(ls) == 0 {
				continue
			}
			l.addEndpointsCoordinates(ls)
		}
	case orb.Collection:
		for _, g := range geom {
			l.addEndpointsGeometry(g)
		}
	}
}

// @jts InteriorPointLine#addEndpoints(Coordinate[])
func (l *InteriorPointLine) addEndpointsCoordinates(pts []orb.Point) {
	l.add(pts[0])
	l.add(pts[len(pts)-1])
}

// @jts InteriorPointLine#add(Coordinate)
// @jts-deviate a NaN ordinate leaves `centroid` unset; JTS throws a NullPointerException, this adds no point.
func (l *InteriorPointLine) add(point orb.Point) {
	if !l.hasCentroid {
		return
	}
	dist := adapter.Distance(point, l.centroid)
	if dist < l.minDistance {
		l.interiorPoint = point
		l.hasInterior = true
		l.minDistance = dist
	}
}

// Computes an interior point for the
// linear components of a Geometry.
//
// @param geom the geometry to compute
// @return the computed interior point,
// or <code>nil</code> if the geometry has no linear components
// @jts InteriorPointLine#getInteriorPoint(Geometry)
// @jts-deviate package-level name (avoids colliding with the other files' factories).
func interiorPointLine(geom orb.Geometry) (orb.Point, bool) {
	intPt := newInteriorPointLine(geom)
	return intPt.getInteriorPoint()
}
