package algorithm

// Functions to compute the orientation of basic geometric structures
// including point triplets (triangles) and rings.
// Orientation is a fundamental property of planar geometries
// (and more generally geometry on two-dimensional manifolds).
// <p>
// Determining triangle orientation
// is notoriously subject to numerical precision errors
// in the case of collinear or nearly collinear points.
// JTS uses extended-precision arithmetic to increase
// the robustness of the computation.
//
// @jts Orientation

// Only the subset reachable from Centroid.addShell is ported.

import "github.com/paulmach/orb"

// A value that indicates an orientation of clockwise, or a right turn.
//
// @jts Orientation#CLOCKWISE
const CLOCKWISE int = -1

// A value that indicates an orientation of counterclockwise, or a left turn.
//
// @jts Orientation#COUNTERCLOCKWISE
const COUNTERCLOCKWISE int = 1

// A value that indicates an orientation of collinear, or no turn (straight).
//
// @jts Orientation#COLLINEAR
const COLLINEAR int = 0

// JTS's alias for `CLOCKWISE`.
// A value that indicates an orientation of clockwise, or a right turn.
//
// @jts Orientation#RIGHT
const RIGHT int = CLOCKWISE

// JTS's alias for `COUNTERCLOCKWISE`.
// A value that indicates an orientation of counterclockwise, or a left turn.
//
// @jts Orientation#LEFT
const LEFT int = COUNTERCLOCKWISE

// JTS's alias for `COLLINEAR`.
// A value that indicates an orientation of collinear, or no turn (straight).
//
// @jts Orientation#STRAIGHT
const STRAIGHT int = COLLINEAR

// Returns the orientation index of the direction of the point <code>q</code> relative to
// a directed infinite line specified by <code>p1-p2</code>.
// The index indicates whether the point lies to the {@link #LEFT} or {@link #RIGHT}
// of the line, or lies on it {@link #COLLINEAR}.
// The index also indicates the orientation of the triangle formed by the three points
// ( {@link #COUNTERCLOCKWISE}, {@link #CLOCKWISE}, or {@link #STRAIGHT} )
//
// @param p1 the origin point of the line vector
// @param p2 the final point of the line vector
// @param q the point to compute the direction to
//
// @return -1 ( {@link #CLOCKWISE} or {@link #RIGHT} ) if q is clockwise (right) from p1-p2;
//
//	1 ( {@link #COUNTERCLOCKWISE} or {@link #LEFT} ) if q is counter-clockwise (left) from p1-p2;
//	0 ( {@link #COLLINEAR} or {@link #STRAIGHT} ) if q is collinear with p1-p2
//
// @jts Orientation#index(Coordinate,Coordinate,Coordinate)
func index(p1, p2, q orb.Point) int {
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
	return orientationIndexCoordinate(p1, p2, q)
}

// Tests if a ring defined by an array of {@link Coordinate}s is
// oriented counter-clockwise.
// <ul>
// <li>The list of points is assumed to have the first and last points equal.
// <li>This handles coordinate lists which contain repeated points.
// <li>This handles rings which contain collapsed segments
//
//	(in particular, along the top of the ring).
//
// </ul>
// This algorithm is guaranteed to work with valid rings.
// It also works with "mildly invalid" rings
// which contain collapsed (coincident) flat segments along the top of the ring.
// If the ring is "more" invalid (e.g. self-crosses or touches),
// the computed result may not be correct.
//
// @param ring an array of Coordinates forming a ring (with first and last point identical)
// @return true if the ring is oriented counter-clockwise.
//
// @jts Orientation#isCCW(Coordinate[])
func isCCWCoordinates(ring []orb.Point) bool {
	// wrap with an XY CoordinateSequence
	return isCCWCoordinateSequence(ring)
}

// Tests if a ring defined by a {@link CoordinateSequence} is
// oriented counter-clockwise.
// <ul>
// <li>The list of points is assumed to have the first and last points equal.
// <li>This handles coordinate lists which contain repeated points.
// <li>This handles rings which contain collapsed segments
//
//	(in particular, along the top of the ring).
//
// </ul>
// This algorithm is guaranteed to work with valid rings.
// It also works with "mildly invalid" rings
// which contain collapsed (coincident) flat segments along the top of the ring.
// If the ring is "more" invalid (e.g. self-crosses or touches),
// the computed result may not be correct.
//
// @param ring a CoordinateSequence forming a ring (with first and last point identical)
// @return true if the ring is oriented counter-clockwise.
//
// @jts Orientation#isCCW(CoordinateSequence)
// @jts-adapter CoordinateSequence — the ports have no sequence abstraction, so
//
//	both overloads take the same slice and the array overload's
//	CoordinateArraySequence wrap is a no-op.
//
// Exact float comparisons mirror Java's `equals2D`; never substitute an epsilon.
func isCCWCoordinateSequence(ring []orb.Point) bool {
	// # of points without closing endpoint
	nPts := len(ring) - 1
	// return default value if ring is flat
	if nPts < 3 {
		return false
	}

	/*
	 * Find first highest point after a lower point, if one exists
	 * (e.g. a rising segment)
	 * If one does not exist, hiIndex will remain 0
	 * and the ring must be flat.
	 * Note this relies on the convention that
	 * rings have the same start and end point.
	 */
	upHiPt := ring[0]
	prevY := upHiPt[1]
	var upLowPt *orb.Point
	iUpHi := 0
	for i := 1; i <= nPts; i++ {
		py := ring[i][1]
		/*
		 * If segment is upwards and endpoint is higher, record it
		 */
		if py > prevY && py >= upHiPt[1] {
			upHiPt = ring[i]
			iUpHi = i
			low := ring[i-1]
			upLowPt = &low
		}
		prevY = py
	}
	/*
	 * Check if ring is flat and return default value if so
	 */
	if iUpHi == 0 {
		return false
	}

	/*
	 * Find the next lower point after the high point
	 * (e.g. a falling segment).
	 * This must exist since ring is not flat.
	 */
	// Java's do/while, condition negated.
	iDownLow := iUpHi
	for {
		iDownLow = (iDownLow + 1) % nPts
		if iDownLow == iUpHi || ring[iDownLow][1] != upHiPt[1] {
			break
		}
	}

	downLowPt := ring[iDownLow]
	var iDownHi int
	if iDownLow > 0 {
		iDownHi = iDownLow - 1
	} else {
		iDownHi = nPts - 1
	}
	downHiPt := ring[iDownHi]

	/*
	 * Two cases can occur:
	 * 1) the hiPt and the downPrevPt are the same.
	 *    This is the general position case of a "pointed cap".
	 *    The ring orientation is determined by the orientation of the cap
	 * 2) The hiPt and the downPrevPt are different.
	 *    In this case the top of the cap is flat.
	 *    The ring orientation is given by the direction of the flat segment
	 */
	if upHiPt == downHiPt {
		/*
		 * Check for the case where the cap has configuration A-B-A.
		 * This can happen if the ring does not contain 3 distinct points
		 * (including the case where the input array has fewer than 4 elements), or
		 * it contains coincident line segments.
		 */
		// The nil arm only satisfies the compiler; it returns what A-B-A returns.
		if upLowPt == nil {
			return false
		}
		if *upLowPt == upHiPt || downLowPt == upHiPt || *upLowPt == downLowPt {
			return false
		}

		/*
		 * It can happen that the top segments are coincident.
		 * This is an invalid ring, which cannot be computed correctly.
		 * In this case the orientation is 0, and the result is false.
		 */
		return index(*upLowPt, upHiPt, downLowPt) == COUNTERCLOCKWISE
	}
	/*
	 * Flat cap - direction of flat top determines orientation
	 */
	delX := downHiPt[0] - upHiPt[0]
	return delX < 0.0
}
