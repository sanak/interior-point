//! Functions for locating points within basic geometric
//! structures such as line segments, lines and rings.
//!
//! @jts PointLocation

// Only the ring functions are ported.

use geo_types::Coord;

use crate::algorithm::ray_crossing_counter::RayCrossingCounter;
use crate::geom::location::EXTERIOR;

/// Tests whether a point lies inside or on a ring. The ring may be oriented in
/// either direction. A point lying exactly on the ring boundary is considered
/// to be inside the ring.
/// <p>
/// This method does <i>not</i> first check the point against the envelope of
/// the ring.
///
/// @param p
///          point to check for ring inclusion
/// @param ring
///          an array of coordinates representing the ring (which must have
///          first point identical to last point)
/// @return true if p is inside ring
///
/// @see PointLocation#locateInRing(Coordinate, Coordinate[])
/// @jts PointLocation#isInRing(Coordinate,Coordinate[])
// Unused, but ported because `pin.json` lists it in `portedMembers`.
#[allow(dead_code)]
pub(crate) fn is_in_ring(p: Coord<f64>, ring: &[Coord<f64>]) -> bool {
    locate_in_ring(p, ring) != EXTERIOR
}

/// Determines whether a point lies in the interior, on the boundary, or in the
/// exterior of a ring. The ring may be oriented in either direction.
/// <p>
/// This method does <i>not</i> first check the point against the envelope of
/// the ring.
///
/// @param p
///          point to check for ring inclusion
/// @param ring
///          an array of coordinates representing the ring (which must have
///          first point identical to last point)
/// @return the {@link Location} of p relative to the ring
/// @jts PointLocation#locateInRing(Coordinate,Coordinate[])
pub(crate) fn locate_in_ring(p: Coord<f64>, ring: &[Coord<f64>]) -> i32 {
    RayCrossingCounter::locate_point_in_ring_coordinate_coordinates(p, ring)
}
