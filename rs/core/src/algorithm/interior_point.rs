//! Ports `InteriorPoint.java`.
//!
//! Computes an interior point of a <code>{@link Geometry}</code>.
//! An interior point is guaranteed to lie in the interior of the Geometry,
//! if it possible to calculate such a point exactly.
//! Otherwise, the point may lie on the boundary of the geometry.
//! For collections the interior point is computed for the collection of
//! non-empty elements of highest dimension.
//! The interior point of an empty geometry is <code>None</code>.
//!
//! <h2>Algorithm</h2>
//! The point is chosen to be "close to the center" of the geometry.
//! The location depends on the dimension of the input:
//!
//! <ul>
//! <li><b>Dimension 2</b> - the interior point is constructed in the middle of the longest interior segment
//! of a line bisecting the area.
//!
//! <li><b>Dimension 1</b> - the interior point is the interior or boundary vertex closest to the centroid.
//!
//! <li><b>Dimension 0</b> - the point is the point closest to the centroid.
//! </ul>
//!
//! @see Centroid
//!
//! @jts InteriorPoint

use geo_types::{Coord, Geometry};

use crate::algorithm::interior_point_area::interior_point_area;
use crate::algorithm::interior_point_line::interior_point_line;
use crate::algorithm::interior_point_point::interior_point_point;
use crate::geometry_adapter::{dimension, is_geometry_empty};

/// Computes a location of an interior point in a `Geometry`.
/// Handles all geometry types.
///
/// For collections, the interior point is computed for the collection of
/// non-empty elements of highest dimension:
///
/// - **Dimension 2** (Polygon/MultiPolygon) — the point is in the interior of
///   the widest scan-line section.
/// - **Dimension 1** (LineString/MultiLineString) — the point is the interior
///   vertex closest to the centroid.
/// - **Dimension 0** (Point/MultiPoint) — the point is the point closest to
///   the centroid.
///
/// Returns the location of an interior point, or `None` if the input is empty.
///
/// @jts InteriorPoint#getInteriorPoint(Geometry)
/// @jts-deviate module-level name (avoids colliding with the other modules' factories).
pub fn interior_point(geom: &Geometry<f64>) -> Option<Coord<f64>> {
    if is_geometry_empty(geom) {
        return None;
    }

    // Keeps JTS's declare-then-assign shape.
    #[allow(clippy::needless_late_init)]
    let interior_pt;
    let dim = dimension_non_empty(geom);
    // this should not happen, but just in case...
    if dim < 0 {
        return None;
    }
    if dim == 0 {
        interior_pt = interior_point_point(geom);
    } else if dim == 1 {
        interior_pt = interior_point_line(geom);
    } else {
        interior_pt = interior_point_area(geom);
    }
    interior_pt
}

/// @jts InteriorPoint#dimensionNonEmpty(Geometry)
pub(crate) fn dimension_non_empty(geom: &Geometry<f64>) -> i32 {
    dimension_non_empty_filter(geom)
}

/// @jts InteriorPoint.DimensionNonEmptyFilter#filter(Geometry)
/// @jts InteriorPoint.DimensionNonEmptyFilter#getDimension()
/// @jts-deviate no GeometryFilter in the adapted model, so the filter is a recursive traversal (structure rule).
fn dimension_non_empty_filter(elem: &Geometry<f64>) -> i32 {
    let mut dim = -1;
    if let Geometry::GeometryCollection(gc) = elem {
        for g in &gc.0 {
            let elem_dim = dimension_non_empty_filter(g);
            if elem_dim > dim {
                dim = elem_dim;
            }
        }
        return dim;
    }
    if !is_geometry_empty(elem) {
        let elem_dim = dimension(elem);
        if elem_dim > dim {
            dim = elem_dim;
        }
    }
    dim
}
