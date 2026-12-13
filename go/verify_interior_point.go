package interiorpoint

import (
	"math"
	"strconv"

	"github.com/paulmach/orb"

	"github.com/sanak/interior-point/go/internal/adapter"
	"github.com/sanak/interior-point/go/internal/algorithm"
	"github.com/sanak/interior-point/go/internal/algorithm/locate"
	location "github.com/sanak/interior-point/go/internal/geom"
)

// Verification is where a computed interior point sits relative to its geometry.
//
// Interior and OnGeometry are both passes; a boundary point is the algorithm's fallback when no
// exact interior point can be calculated. Unverifiable is the absence of an answer, so
// OffGeometry alone is a failure.
//
// @jts-adapter InteriorPoint — an original surface with no JTS counterpart:
//
//	JTS ships no result-verification API, and nothing here is ported.
type Verification int

const (
	// Interior means the point lies in the interior of an areal geometry.
	Interior Verification = iota
	// OnGeometry means the point lies on the boundary of an areal geometry, or equals a
	// coordinate of a dimension 0 or 1 geometry.
	OnGeometry
	// OffGeometry means the point lies outside the geometry.
	OffGeometry
	// Unverifiable means no point, a point with a non-finite ordinate, no geometry, or a
	// geometry whose every element is empty.
	Unverifiable
)

// String returns the words the CLI prints: "interior", "on-geometry", "off-geometry" or
// "unverifiable", matching the TypeScript port's enum values. Any other value reads
// "Verification(N)".
func (v Verification) String() string {
	switch v {
	case Interior:
		return "interior"
	case OnGeometry:
		return "on-geometry"
	case OffGeometry:
		return "off-geometry"
	case Unverifiable:
		return "unverifiable"
	}
	return "Verification(" + strconv.Itoa(int(v)) + ")"
}

// VerifyInteriorPoint reports where point sits relative to geometry.
//
// Pass nil as point when the producer found none: InteriorPoint returns the zero point when its
// second result is false, and passing &p anyway would verify (0, 0), which can lie on the
// geometry by accident. Write
//
//	p, ok := InteriorPoint(g)
//	var pp *orb.Point
//	if ok {
//		pp = &p
//	}
//	v := VerifyInteriorPoint(pp, g)
//
// A nil point or geometry, or a point whose x or y is not finite, is Unverifiable. So is a
// geometry whose every element is empty. Areal geometries are checked with a point-in-polygon
// locator, a code path independent of the scanline; dimensions 0 and 1 have no interior, so the
// point must equal one of their coordinates exactly, with no tolerance. Dispatch is on the
// highest dimension among the non-empty elements, as in InteriorPoint, so a collection holding
// an empty element of higher dimension is checked against its non-empty part.
//
// An orb.Ring and an orb.Bound are read as InteriorPoint reads them, and an open polygon ring
// is closed first. This is not OGC geometry validity; neither property implies the other.
//
// @jts-adapter InteriorPoint — an original surface with no JTS counterpart:
//
//	JTS ships no result-verification API, and nothing here is ported.
func VerifyInteriorPoint(point *orb.Point, geometry orb.Geometry) Verification {
	if point == nil || geometry == nil {
		return Unverifiable
	}
	p := *point
	// A non-finite point is no location, so any locator answer for it would be noise.
	if math.IsNaN(p[0]) || math.IsInf(p[0], 0) || math.IsNaN(p[1]) || math.IsInf(p[1], 0) {
		return Unverifiable
	}
	geometry = adapter.Normalize(geometry)
	dim := algorithm.DimensionNonEmpty(geometry)
	if dim < 0 {
		return Unverifiable
	}
	if dim == 2 {
		loc := locate.Locate(p, geometry)
		if loc == location.INTERIOR {
			return Interior
		}
		if loc == location.BOUNDARY {
			return OnGeometry
		}
		return OffGeometry
	}
	// Exact comparison, never an epsilon.
	for _, c := range adapter.CoordinatesAtDimension(geometry, dim) {
		if c[0] == p[0] && c[1] == p[1] {
			return OnGeometry
		}
	}
	return OffGeometry
}
