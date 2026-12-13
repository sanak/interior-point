package interiorpoint

import (
	"github.com/paulmach/orb"

	"github.com/sanak/interior-point/go/internal/adapter"
	"github.com/sanak/interior-point/go/internal/algorithm"
	"github.com/sanak/interior-point/go/internal/algorithm/locate"
	location "github.com/sanak/interior-point/go/internal/geom"
)

// CentroidFirstInteriorPoint computes a representative point of geom, preferring its centroid.
//
// For an areal geometry it returns the centroid when the centroid lies strictly inside geom
// (interior, not boundary), and otherwise exactly what InteriorPoint returns. Dimensions 0 and 1
// are handed straight to InteriorPoint, since a centroid is never inside a puntal or lineal
// geometry. The centroid is preferred because it is a purely arithmetic function of the input,
// while the scanline result depends on the scan line chosen. Which branch produced the point is
// not reported.
//
// The second result is false when geom is empty, nil, or of a type outside orb's nine geometry
// types, and the point is then the zero value. An orb.Ring and an orb.Bound are read as
// InteriorPoint reads them, and an open polygon ring is closed first.
//
// It panics with "Interior Point robustness failure: odd number of scanline crossings" if a
// scan line crosses a ring an odd number of times, as InteriorPoint does.
//
// @jts-adapter InteriorPoint — an original surface with no JTS counterpart:
//
//	JTS has no centroid-first entry point, and nothing here is ported. Every
//	member it calls is.
func CentroidFirstInteriorPoint(geom orb.Geometry) (orb.Point, bool) {
	geometry := adapter.Normalize(geom)
	if adapter.IsGeometryEmpty(geometry) {
		return orb.Point{}, false
	}

	dim := algorithm.DimensionNonEmpty(geometry)
	if dim != 2 {
		return algorithm.InteriorPoint(geometry)
	}

	if centroid, ok := algorithm.GetCentroid(geometry); ok && locate.Locate(centroid, geometry) == location.INTERIOR {
		return centroid, true
	}
	return algorithm.InteriorPoint(geometry)
}
