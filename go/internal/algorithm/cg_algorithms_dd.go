package algorithm

// Implements basic computational geometry algorithms using {@link DD} arithmetic.
//
// @jts CGAlgorithmsDD

// Only the subset reachable from Orientation.isCCW is ported.
// Every product feeding an addition or subtraction is wrapped in float64(), which is
// how Go forbids fusing it into a fused multiply-add.

import (
	"github.com/paulmach/orb"

	jtsmath "github.com/sanak/interior-point/go/internal/math"
)

// Returns the index of the direction of the point {@code q} relative to
// a vector specified by {@code p1-p2}.
//
// @param p1 the origin point of the vector
// @param p2 the final point of the vector
// @param q the point to compute the direction to
//
// @return {@code 1} if q is counter-clockwise (left) from p1-p2
//
//	{@code -1} if q is clockwise (right) from p1-p2
//	{@code 0} if q is collinear with p1-p2
//
// @jts CGAlgorithmsDD#orientationIndex(Coordinate,Coordinate,Coordinate)
func orientationIndexCoordinate(p1, p2, q orb.Point) int {
	return orientationIndexDouble(p1[0], p1[1], p2[0], p2[1], q[0], q[1])
}

// Returns the index of the direction of the point {@code q} relative to
// a vector specified by {@code p1-p2}.
//
// @param p1x the x ordinate of the vector origin point
// @param p1y the y ordinate of the vector origin point
// @param p2x the x ordinate of the vector final point
// @param p2y the y ordinate of the vector final point
// @param qx the x ordinate of the query point
// @param qy the y ordinate of the query point
//
// @return 1 if q is counter-clockwise (left) from p1-p2
//
//	-1 if q is clockwise (right) from p1-p2
//	 0 if q is collinear with p1-p2
//
// @jts CGAlgorithmsDD#orientationIndex(double,double,double,double,double,double)
func orientationIndexDouble(p1x, p1y, p2x, p2y, qx, qy float64) int {
	// fast filter for orientation index
	// avoids use of slow extended-precision arithmetic in many cases
	index := orientationIndexFilter(p1x, p1y, p2x, p2y, qx, qy)
	if index <= 1 {
		return index
	}

	// normalize coordinates
	dx1 := jtsmath.ValueOfDouble(p2x).SelfAddDouble(-p1x)
	dy1 := jtsmath.ValueOfDouble(p2y).SelfAddDouble(-p1y)
	dx2 := jtsmath.ValueOfDouble(qx).SelfAddDouble(-p2x)
	dy2 := jtsmath.ValueOfDouble(qy).SelfAddDouble(-p2y)

	// sign of determinant - unrolled for performance
	dx1.SelfMultiplyDD(dy2)
	dy1.SelfMultiplyDD(dx2)
	dx1.SelfSubtractDD(dy1)
	return dx1.Signum()
}

// A value which is safely greater than the
// relative round-off error in double-precision numbers
//
// @jts CGAlgorithmsDD#DP_SAFE_EPSILON
const DP_SAFE_EPSILON float64 = 1e-15

// A filter for computing the orientation index of three coordinates.
// <p>
// If the orientation can be computed safely using standard DP
// arithmetic, this routine returns the orientation index.
// Otherwise, a value i > 1 is returned.
// In this case the orientation index must
// be computed using some other more robust method.
// The filter is fast to compute, so can be used to
// avoid the use of slower robust methods except when they are really needed,
// thus providing better average performance.
// <p>
// Uses an approach due to Jonathan Shewchuk, which is in the public domain.
//
// @param pax A coordinate
// @param pay A coordinate
// @param pbx B coordinate
// @param pby B coordinate
// @param pcx C coordinate
// @param pcy C coordinate
// @return the orientation index if it can be computed safely
// @return i > 1 if the orientation index cannot be computed safely
//
// @jts CGAlgorithmsDD#orientationIndexFilter(double,double,double,double,double,double)
func orientationIndexFilter(pax, pay, pbx, pby, pcx, pcy float64) int {
	var detsum float64

	detleft := float64((pax - pcx) * (pby - pcy))
	detright := float64((pay - pcy) * (pbx - pcx))
	det := detleft - detright

	if detleft > 0.0 {
		if detright <= 0.0 {
			return signum(det)
		} else {
			detsum = detleft + detright
		}
	} else if detleft < 0.0 {
		if detright >= 0.0 {
			return signum(det)
		} else {
			detsum = -detleft - detright
		}
	} else {
		return signum(det)
	}

	errbound := DP_SAFE_EPSILON * detsum
	if (det >= errbound) || (-det >= errbound) {
		return signum(det)
	}

	return 2
}

// @jts CGAlgorithmsDD#signum(double)
func signum(x float64) int {
	if x > 0.0 {
		return 1
	}
	if x < 0.0 {
		return -1
	}
	return 0
}
