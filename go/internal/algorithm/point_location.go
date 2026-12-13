package algorithm

// Functions for locating points within basic geometric
// structures such as line segments, lines and rings.
//
// @jts PointLocation

// Only the ring functions are ported.

import (
	"github.com/paulmach/orb"

	"github.com/sanak/interior-point/go/internal/geom"
)

// Tests whether a point lies inside or on a ring. The ring may be oriented in
// either direction. A point lying exactly on the ring boundary is considered
// to be inside the ring.
// <p>
// This method does <i>not</i> first check the point against the envelope of
// the ring.
//
// @param p
//
//	point to check for ring inclusion
//
// @param ring
//
//	an array of coordinates representing the ring (which must have
//	first point identical to last point)
//
// @return true if p is inside ring
//
// @see PointLocation#locateInRing(Coordinate, Coordinate[])
// @jts PointLocation#isInRing(Coordinate,Coordinate[])
func IsInRing(p orb.Point, ring []orb.Point) bool {
	return LocateInRing(p, ring) != geom.EXTERIOR
}

// Determines whether a point lies in the interior, on the boundary, or in the
// exterior of a ring. The ring may be oriented in either direction.
// <p>
// This method does <i>not</i> first check the point against the envelope of
// the ring.
//
// @param p
//
//	point to check for ring inclusion
//
// @param ring
//
//	an array of coordinates representing the ring (which must have
//	first point identical to last point)
//
// @return the {@link Location} of p relative to the ring
// @jts PointLocation#locateInRing(Coordinate,Coordinate[])
func LocateInRing(p orb.Point, ring []orb.Point) int {
	return LocatePointInRingCoordinateCoordinates(p, ring)
}
