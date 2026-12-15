//! Functions to compute the orientation of basic geometric structures
//! including point triplets (triangles) and rings.
//! Orientation is a fundamental property of planar geometries
//! (and more generally geometry on two-dimensional manifolds).
//! <p>
//! Determining triangle orientation
//! is notoriously subject to numerical precision errors
//! in the case of collinear or nearly collinear points.
//! JTS uses extended-precision arithmetic to increase
//! the robustness of the computation.
//!
//! @jts Orientation

// Only the subset reachable from Centroid.addShell is ported.

use geo_types::Coord;

use crate::algorithm::cg_algorithms_dd::orientation_index_coordinate;

// Unused in the ported subset, but kept so the JTS constant set is complete.
/// A value that indicates an orientation of clockwise, or a right turn.
///
/// @jts Orientation#CLOCKWISE
#[allow(dead_code)]
pub(crate) const CLOCKWISE: i32 = -1;

/// A value that indicates an orientation of counterclockwise, or a left turn.
///
/// @jts Orientation#COUNTERCLOCKWISE
pub(crate) const COUNTERCLOCKWISE: i32 = 1;

/// A value that indicates an orientation of collinear, or no turn (straight).
///
/// @jts Orientation#COLLINEAR
pub(crate) const COLLINEAR: i32 = 0;

// JTS's alias for `CLOCKWISE`.
/// A value that indicates an orientation of clockwise, or a right turn.
///
/// @jts Orientation#RIGHT
#[allow(dead_code)]
pub(crate) const RIGHT: i32 = CLOCKWISE;

// JTS's alias for `COUNTERCLOCKWISE`.
/// A value that indicates an orientation of counterclockwise, or a left turn.
///
/// @jts Orientation#LEFT
pub(crate) const LEFT: i32 = COUNTERCLOCKWISE;

// JTS's alias for `COLLINEAR`.
/// A value that indicates an orientation of collinear, or no turn (straight).
///
/// @jts Orientation#STRAIGHT
#[allow(dead_code)]
pub(crate) const STRAIGHT: i32 = COLLINEAR;

/// Returns the orientation index of the direction of the point <code>q</code> relative to
/// a directed infinite line specified by <code>p1-p2</code>.
/// The index indicates whether the point lies to the {@link #LEFT} or {@link #RIGHT}
/// of the line, or lies on it {@link #COLLINEAR}.
/// The index also indicates the orientation of the triangle formed by the three points
/// ( {@link #COUNTERCLOCKWISE}, {@link #CLOCKWISE}, or {@link #STRAIGHT} )
///
/// @param p1 the origin point of the line vector
/// @param p2 the final point of the line vector
/// @param q the point to compute the direction to
///
/// @return -1 ( {@link #CLOCKWISE} or {@link #RIGHT} ) if q is clockwise (right) from p1-p2;
///         1 ( {@link #COUNTERCLOCKWISE} or {@link #LEFT} ) if q is counter-clockwise (left) from p1-p2;
///         0 ( {@link #COLLINEAR} or {@link #STRAIGHT} ) if q is collinear with p1-p2
///
/// @jts Orientation#index(Coordinate,Coordinate,Coordinate)
pub(crate) fn index(p1: Coord<f64>, p2: Coord<f64>, q: Coord<f64>) -> i32 {
    /*
     * MD - 9 Aug 2010 It seems that the basic algorithm is slightly orientation
     * dependent, when computing the orientation of a point very close to a
     * line. This is possibly due to the arithmetic in the translation to the
     * origin.
     *
     * For instance, the following situation produces identical results in spite
     * of the inverse orientation of the line segment:
     *
     * Coordinate p0 = new Coordinate(219.3649559090992, 140.84159161824724);
     * Coordinate p1 = new Coordinate(168.9018919682399, -5.713787599646864);
     *
     * Coordinate p = new Coordinate(186.80814046338352, 46.28973405831556); int
     * orient = orientationIndex(p0, p1, p); int orientInv =
     * orientationIndex(p1, p0, p);
     *
     * A way to force consistent results is to normalize the orientation of the
     * vector using the following code. However, this may make the results of
     * orientationIndex inconsistent through the triangle of points, so it's not
     * clear this is an appropriate patch.
     *
     */
    orientation_index_coordinate(p1, p2, q)
}

/// Tests if a ring defined by an array of {@link Coordinate}s is
/// oriented counter-clockwise.
/// <ul>
/// <li>The list of points is assumed to have the first and last points equal.
/// <li>This handles coordinate lists which contain repeated points.
/// <li>This handles rings which contain collapsed segments
///     (in particular, along the top of the ring).
/// </ul>
/// This algorithm is guaranteed to work with valid rings.
/// It also works with "mildly invalid" rings
/// which contain collapsed (coincident) flat segments along the top of the ring.
/// If the ring is "more" invalid (e.g. self-crosses or touches),
/// the computed result may not be correct.
///
/// @param ring an array of Coordinates forming a ring (with first and last point identical)
/// @return true if the ring is oriented counter-clockwise.
///
/// @jts Orientation#isCCW(Coordinate[])
pub(crate) fn is_ccw_coordinates(ring: &[Coord<f64>]) -> bool {
    // wrap with an XY CoordinateSequence
    is_ccw_coordinate_sequence(ring)
}

/// Tests if a ring defined by a {@link CoordinateSequence} is
/// oriented counter-clockwise.
/// <ul>
/// <li>The list of points is assumed to have the first and last points equal.
/// <li>This handles coordinate lists which contain repeated points.
/// <li>This handles rings which contain collapsed segments
///     (in particular, along the top of the ring).
/// </ul>
/// This algorithm is guaranteed to work with valid rings.
/// It also works with "mildly invalid" rings
/// which contain collapsed (coincident) flat segments along the top of the ring.
/// If the ring is "more" invalid (e.g. self-crosses or touches),
/// the computed result may not be correct.
///
/// @param ring a CoordinateSequence forming a ring (with first and last point identical)
/// @return true if the ring is oriented counter-clockwise.
///
/// @jts Orientation#isCCW(CoordinateSequence)
/// @jts-adapter CoordinateSequence — the ports have no sequence abstraction, so
///   both overloads take the same slice and the array overload's
///   CoordinateArraySequence wrap is a no-op.
// Exact float comparisons mirror Java's `equals2D`; never substitute an epsilon.
pub(crate) fn is_ccw_coordinate_sequence(ring: &[Coord<f64>]) -> bool {
    // # of points without closing endpoint
    let n_pts = ring.len().saturating_sub(1);
    // return default value if ring is flat
    if n_pts < 3 {
        return false;
    }

    /*
     * Find first highest point after a lower point, if one exists
     * (e.g. a rising segment)
     * If one does not exist, hiIndex will remain 0
     * and the ring must be flat.
     * Note this relies on the convention that
     * rings have the same start and end point.
     */
    let mut up_hi_pt = ring[0];
    let mut prev_y = up_hi_pt.y;
    let mut up_low_pt = None;
    let mut i_up_hi = 0;
    for i in 1..=n_pts {
        let py = ring[i].y;
        /*
         * If segment is upwards and endpoint is higher, record it
         */
        if py > prev_y && py >= up_hi_pt.y {
            up_hi_pt = ring[i];
            i_up_hi = i;
            up_low_pt = Some(ring[i - 1]);
        }
        prev_y = py;
    }
    /*
     * Check if ring is flat and return default value if so
     */
    if i_up_hi == 0 {
        return false;
    }

    /*
     * Find the next lower point after the high point
     * (e.g. a falling segment).
     * This must exist since ring is not flat.
     */
    // Java's do/while, condition negated.
    let mut i_down_low = i_up_hi;
    loop {
        i_down_low = (i_down_low + 1) % n_pts;
        if i_down_low == i_up_hi || ring[i_down_low].y != up_hi_pt.y {
            break;
        }
    }

    let down_low_pt = ring[i_down_low];
    let i_down_hi = if i_down_low > 0 {
        i_down_low - 1
    } else {
        n_pts - 1
    };
    let down_hi_pt = ring[i_down_hi];

    /*
     * Two cases can occur:
     * 1) the hiPt and the downPrevPt are the same.
     *    This is the general position case of a "pointed cap".
     *    The ring orientation is determined by the orientation of the cap
     * 2) The hiPt and the downPrevPt are different.
     *    In this case the top of the cap is flat.
     *    The ring orientation is given by the direction of the flat segment
     */
    if up_hi_pt == down_hi_pt {
        /*
         * Check for the case where the cap has configuration A-B-A.
         * This can happen if the ring does not contain 3 distinct points
         * (including the case where the input array has fewer than 4 elements), or
         * it contains coincident line segments.
         */
        // The `None` arm only satisfies the compiler; it returns what A-B-A returns.
        let Some(up_low_pt) = up_low_pt else {
            return false;
        };
        if up_low_pt == up_hi_pt || down_low_pt == up_hi_pt || up_low_pt == down_low_pt {
            return false;
        }

        /*
         * It can happen that the top segments are coincident.
         * This is an invalid ring, which cannot be computed correctly.
         * In this case the orientation is 0, and the result is false.
         */
        index(up_low_pt, up_hi_pt, down_low_pt) == COUNTERCLOCKWISE
    } else {
        /*
         * Flat cap - direction of flat top determines orientation
         */
        let del_x = down_hi_pt.x - up_hi_pt.x;
        del_x < 0.0
    }
}

#[cfg(test)]
mod tests {
    use super::{
        CLOCKWISE, COLLINEAR, COUNTERCLOCKWISE, LEFT, RIGHT, STRAIGHT, index, is_ccw_coordinates,
    };
    use geo_types::Coord;

    fn ring(pts: &[(f64, f64)]) -> Vec<Coord<f64>> {
        pts.iter().map(|&(x, y)| Coord { x, y }).collect()
    }

    #[test]
    fn names_the_jts_constants() {
        assert_eq!(CLOCKWISE, -1);
        assert_eq!(COUNTERCLOCKWISE, 1);
        assert_eq!(COLLINEAR, 0);
    }

    #[test]
    fn classifies_a_counter_clockwise_ring() {
        let r = ring(&[(0.0, 0.0), (1.0, 0.0), (1.0, 1.0), (0.0, 1.0), (0.0, 0.0)]);
        assert!(is_ccw_coordinates(&r));
    }

    #[test]
    fn classifies_a_clockwise_ring() {
        let r = ring(&[(0.0, 0.0), (0.0, 1.0), (1.0, 1.0), (1.0, 0.0), (0.0, 0.0)]);
        assert!(!is_ccw_coordinates(&r));
    }

    #[test]
    fn returns_false_for_a_ring_with_too_few_points() {
        let r = ring(&[(0.0, 0.0), (1.0, 1.0), (0.0, 0.0)]);
        assert!(!is_ccw_coordinates(&r));
    }

    #[test]
    fn returns_false_for_a_flat_ring() {
        let r = ring(&[(0.0, 0.0), (1.0, 0.0), (2.0, 0.0), (1.0, 0.0), (0.0, 0.0)]);
        assert!(!is_ccw_coordinates(&r));
    }

    #[test]
    fn handles_a_ring_with_a_flat_top() {
        let r = ring(&[
            (0.0, 0.0),
            (2.0, 0.0),
            (2.0, 1.0),
            (1.0, 1.0),
            (0.0, 1.0),
            (0.0, 0.0),
        ]);
        assert!(is_ccw_coordinates(&r));
    }

    #[test]
    fn handles_repeated_points_along_the_top() {
        let r = ring(&[
            (0.0, 0.0),
            (2.0, 0.0),
            (2.0, 1.0),
            (2.0, 1.0),
            (0.0, 1.0),
            (0.0, 0.0),
        ]);
        assert!(is_ccw_coordinates(&r));
    }

    #[test]
    fn delegates_the_pointed_cap_case_to_the_robust_index() {
        let o = Coord { x: 0.0, y: 0.0 };
        let e = Coord { x: 1.0, y: 0.0 };
        assert_eq!(index(o, e, Coord { x: 0.0, y: 1.0 }), COUNTERCLOCKWISE);
        assert_eq!(index(o, e, Coord { x: 0.0, y: -1.0 }), CLOCKWISE);
        assert_eq!(index(o, e, Coord { x: 2.0, y: 0.0 }), COLLINEAR);
    }

    #[test]
    fn names_each_orientation_twice_as_jts_does() {
        assert_eq!(RIGHT, CLOCKWISE);
        assert_eq!(LEFT, COUNTERCLOCKWISE);
        assert_eq!(STRAIGHT, COLLINEAR);
    }
}
