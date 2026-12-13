// Package locate holds the ported JTS point locators.
package locate

// Computes the location of points
// relative to a {@link Polygonal} {@link Geometry},
// using a simple <tt>O(n)</tt> algorithm.
// <p>
// The algorithm used reports
// if a point lies in the interior, exterior,
// or exactly on the boundary of the Geometry.
// <p>
// Instance methods are provided to implement
// the interface {@link SimplePointInAreaLocator}.
// However, they provide no performance
// advantage over the class methods.
// <p>
// This algorithm is suitable for use in cases where
// only a few points will be tested.
//
// @jts SimplePointInAreaLocator

import (
	"github.com/paulmach/orb"

	"github.com/sanak/interior-point/go/internal/adapter"
	"github.com/sanak/interior-point/go/internal/algorithm"
	"github.com/sanak/interior-point/go/internal/geom"
)

// Determines the {@link Location} of a point in an areal {@link Geometry}.
// The return value is one of:
// <ul>
// <li>{@link Location#INTERIOR} if the point is in the geometry interior
// <li>{@link Location#BOUNDARY} if the point lies exactly on the boundary
// <li>{@link Location#EXTERIOR} if the point is outside the geometry
// </ul>
//
// @param p the point to test
// @param geom the areal geometry to test
// @return the Location of the point in the geometry
// @jts SimplePointInAreaLocator#locate(Coordinate,Geometry)
func Locate(p orb.Point, geometry orb.Geometry) int {
	if adapter.IsGeometryEmpty(geometry) {
		return geom.EXTERIOR
	}
	/*
	 * Do a fast check against the geometry envelope first
	 */
	if !adapter.EnvelopeIntersectsCoordinate(adapter.EnvelopeInternalGeometry(geometry), p) {
		return geom.EXTERIOR
	}

	return locateInGeometry(p, geometry)
}

// @jts SimplePointInAreaLocator#locateInGeometry(Coordinate,Geometry)
// @jts-deviate GeometryCollectionIterator — JTS walks a collection with a deep
//
//	preorder iterator; plain recursion is equivalent because this returns on
//	the first non-EXTERIOR answer.
//
// @jts-deviate MultiPolygon — JTS reaches it through
//
//	`MultiPolygon extends GeometryCollection`, which orb's MultiPolygon is not.
//
// @jts-deviate Ring, Bound — orb.Ring and orb.Bound are areal shapes of their own;
//
//	they take the polygon path, as orb.Polygon{ring} and bound.ToPolygon() would.
func locateInGeometry(p orb.Point, geometry orb.Geometry) int {
	switch g := geometry.(type) {
	case orb.Polygon:
		return LocatePointInPolygon(p, g)
	case orb.Ring:
		return LocatePointInPolygon(p, orb.Polygon{g})
	case orb.Bound:
		return LocatePointInPolygon(p, g.ToPolygon())
	case orb.MultiPolygon:
		for _, poly := range g {
			loc := LocatePointInPolygon(p, poly)
			if loc != geom.EXTERIOR {
				return loc
			}
		}
	case orb.Collection:
		for _, g2 := range g {
			loc := locateInGeometry(p, g2)
			if loc != geom.EXTERIOR {
				return loc
			}
		}
	}
	return geom.EXTERIOR
}

// Determines the {@link Location} of a point in a {@link Polygon}.
// The return value is one of:
// <ul>
// <li>{@link Location#INTERIOR} if the point is in the geometry interior
// <li>{@link Location#BOUNDARY} if the point lies exactly on the boundary
// <li>{@link Location#EXTERIOR} if the point is outside the geometry
// </ul>
//
// This method is provided for backwards compatibility only.
// Use {@link #locate(Coordinate, Geometry)} instead.
//
// @param p the point to test
// @param poly the geometry to test
// @return the Location of the point in the polygon
//
// @jts SimplePointInAreaLocator#locatePointInPolygon(Coordinate,Polygon)
func LocatePointInPolygon(p orb.Point, poly orb.Polygon) int {
	// Inlined `IsGeometryEmpty`: an empty polygon has no shell, or an empty one.
	if len(poly) == 0 || len(poly[0]) == 0 {
		return geom.EXTERIOR
	}
	shell := poly[0]
	shellLoc := locatePointInRing(p, shell)
	if shellLoc != geom.INTERIOR {
		return shellLoc
	}

	// now test if the point lies in or on the holes
	for _, hole := range poly[1:] {
		holeLoc := locatePointInRing(p, hole)
		if holeLoc == geom.BOUNDARY {
			return geom.BOUNDARY
		}
		if holeLoc == geom.INTERIOR {
			return geom.EXTERIOR
		}
		// if in EXTERIOR of this hole keep checking the other ones
	}
	// If not in any hole must be inside polygon
	return geom.INTERIOR
}

// Determines whether a point lies in a LinearRing,
// using the ring envelope to short-circuit if possible.
//
// @param p the point to test
// @param ring a linear ring
// @return true if the point lies inside the ring
// @jts SimplePointInAreaLocator#locatePointInRing(Coordinate,LinearRing)
func locatePointInRing(p orb.Point, ring orb.Ring) int {
	// short-circuit if point is not in ring envelope
	if !adapter.EnvelopeIntersectsCoordinate(adapter.EnvelopeInternal(ring), p) {
		return geom.EXTERIOR
	}
	return algorithm.LocateInRing(p, ring)
}

// An instance-based point-in-area locator over one areal geometry. The static
// JTS `locate` is the package function above (factory/getter rule).
//
// @jts SimplePointInAreaLocator
type SimplePointInAreaLocator struct {
	geom orb.Geometry
}

// Create an instance of a point-in-area locator,
// using the provided areal geometry.
//
// @param geom the areal geometry to locate in
// @jts SimplePointInAreaLocator#SimplePointInAreaLocator(Geometry)
func NewSimplePointInAreaLocator(geometry orb.Geometry) *SimplePointInAreaLocator {
	return &SimplePointInAreaLocator{geom: geometry}
}

// Determines the {@link Location} of a point in an areal {@link Geometry}.
// The return value is one of:
// <ul>
// <li>{@link Location#INTERIOR} if the point is in the geometry interior
// <li>{@link Location#BOUNDARY} if the point lies exactly on the boundary
// <li>{@link Location#EXTERIOR} if the point is outside the geometry
// </ul>
//
// @param p the point to test
// @return the Location of the point in the geometry
// @jts SimplePointInAreaLocator#locate(Coordinate)
func (l *SimplePointInAreaLocator) Locate(p orb.Point) int {
	return Locate(p, l.geom)
}
