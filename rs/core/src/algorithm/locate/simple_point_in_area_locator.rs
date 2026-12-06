//! Computes the location of points
//! relative to a {@link Polygonal} {@link Geometry},
//! using a simple <tt>O(n)</tt> algorithm.
//! <p>
//! The algorithm used reports
//! if a point lies in the interior, exterior,
//! or exactly on the boundary of the Geometry.
//! <p>
//! Instance methods are provided to implement
//! the interface {@link SimplePointInAreaLocator}.
//! However, they provide no performance
//! advantage over the class methods.
//! <p>
//! This algorithm is suitable for use in cases where
//! only a few points will be tested.
//!
//! @jts SimplePointInAreaLocator

use geo_types::{Coord, Geometry, Polygon};

use crate::algorithm::point_location::locate_in_ring;
use crate::geom::location::{BOUNDARY, EXTERIOR, INTERIOR};
use crate::geometry_adapter::{
    envelope_internal, envelope_internal_geometry, envelope_intersects_coordinate,
    is_geometry_empty,
};

/// Determines the {@link Location} of a point in an areal {@link Geometry}.
/// The return value is one of:
/// <ul>
/// <li>{@link Location#INTERIOR} if the point is in the geometry interior
/// <li>{@link Location#BOUNDARY} if the point lies exactly on the boundary
/// <li>{@link Location#EXTERIOR} if the point is outside the geometry
/// </ul>
///
/// @param p the point to test
/// @param geom the areal geometry to test
/// @return the Location of the point in the geometry
/// @jts SimplePointInAreaLocator#locate(Coordinate,Geometry)
pub(crate) fn locate(p: Coord<f64>, geom: &Geometry<f64>) -> i32 {
    if is_geometry_empty(geom) {
        return EXTERIOR;
    }
    /*
     * Do a fast check against the geometry envelope first
     */
    if !envelope_intersects_coordinate(envelope_internal_geometry(geom), p) {
        return EXTERIOR;
    }

    locate_in_geometry(p, geom)
}

/// @jts SimplePointInAreaLocator#locateInGeometry(Coordinate,Geometry)
/// @jts-deviate GeometryCollectionIterator — JTS walks a collection with a deep
///   preorder iterator; plain recursion is equivalent because this returns on
///   the first non-EXTERIOR answer.
/// @jts-deviate MultiPolygon — JTS reaches it through
///   `MultiPolygon extends GeometryCollection`, which geo-types lacks.
fn locate_in_geometry(p: Coord<f64>, geom: &Geometry<f64>) -> i32 {
    if let Geometry::Polygon(poly) = geom {
        return locate_point_in_polygon(p, poly);
    }

    if let Geometry::MultiPolygon(mp) = geom {
        for poly in &mp.0 {
            let loc = locate_point_in_polygon(p, poly);
            if loc != EXTERIOR {
                return loc;
            }
        }
    }

    if let Geometry::GeometryCollection(gc) = geom {
        for g2 in &gc.0 {
            let loc = locate_in_geometry(p, g2);
            if loc != EXTERIOR {
                return loc;
            }
        }
    }
    EXTERIOR
}

/// Determines the {@link Location} of a point in a {@link Polygon}.
/// The return value is one of:
/// <ul>
/// <li>{@link Location#INTERIOR} if the point is in the geometry interior
/// <li>{@link Location#BOUNDARY} if the point lies exactly on the boundary
/// <li>{@link Location#EXTERIOR} if the point is outside the geometry
/// </ul>
///
/// This method is provided for backwards compatibility only.
/// Use {@link #locate(Coordinate, Geometry)} instead.
///
/// @param p the point to test
/// @param poly the geometry to test
/// @return the Location of the point in the polygon
///
/// @jts SimplePointInAreaLocator#locatePointInPolygon(Coordinate,Polygon)
pub(crate) fn locate_point_in_polygon(p: Coord<f64>, poly: &Polygon<f64>) -> i32 {
    // Inlined `is_geometry_empty`: calling it would need a `Geometry` clone.
    if poly.exterior().0.is_empty() {
        return EXTERIOR;
    }
    let shell = &poly.exterior().0;
    let shell_loc = locate_point_in_ring(p, shell);
    if shell_loc != INTERIOR {
        return shell_loc;
    }

    // now test if the point lies in or on the holes
    for hole in poly.interiors() {
        let hole_loc = locate_point_in_ring(p, &hole.0);
        if hole_loc == BOUNDARY {
            return BOUNDARY;
        }
        if hole_loc == INTERIOR {
            return EXTERIOR;
        }
        // if in EXTERIOR of this hole keep checking the other ones
    }
    // If not in any hole must be inside polygon
    INTERIOR
}

/// Determines whether a point lies in a LinearRing,
/// using the ring envelope to short-circuit if possible.
///
/// @param p the point to test
/// @param ring a linear ring
/// @return true if the point lies inside the ring
/// @jts SimplePointInAreaLocator#locatePointInRing(Coordinate,LinearRing)
fn locate_point_in_ring(p: Coord<f64>, ring: &[Coord<f64>]) -> i32 {
    // short-circuit if point is not in ring envelope
    if !envelope_intersects_coordinate(envelope_internal(ring), p) {
        return EXTERIOR;
    }
    locate_in_ring(p, ring)
}

/// An instance-based point-in-area locator over one areal geometry. The static
/// JTS `locate` is the free function above (factory/getter rule).
///
/// Only tests use it; ported because `pin.json` lists it in `portedMembers`.
#[allow(dead_code)]
pub(crate) struct SimplePointInAreaLocator<'a> {
    geom: &'a Geometry<f64>,
}

/// Only tests use these; see the struct above.
#[allow(dead_code)]
impl<'a> SimplePointInAreaLocator<'a> {
    /// Create an instance of a point-in-area locator,
    /// using the provided areal geometry.
    ///
    /// @param geom the areal geometry to locate in
    /// @jts SimplePointInAreaLocator#SimplePointInAreaLocator(Geometry)
    pub(crate) fn new(geom: &'a Geometry<f64>) -> Self {
        Self { geom }
    }

    /// Determines the {@link Location} of a point in an areal {@link Geometry}.
    /// The return value is one of:
    /// <ul>
    /// <li>{@link Location#INTERIOR} if the point is in the geometry interior
    /// <li>{@link Location#BOUNDARY} if the point lies exactly on the boundary
    /// <li>{@link Location#EXTERIOR} if the point is outside the geometry
    /// </ul>
    ///
    /// @param p the point to test
    /// @return the Location of the point in the geometry
    /// @jts SimplePointInAreaLocator#locate(Coordinate)
    pub(crate) fn locate(&self, p: Coord<f64>) -> i32 {
        locate(p, self.geom)
    }
}
