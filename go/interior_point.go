package interiorpoint

import (
	"github.com/paulmach/orb"

	"github.com/sanak/interior-point/go/internal/adapter"
	"github.com/sanak/interior-point/go/internal/algorithm"
)

// InteriorPoint computes a point that lies in the interior of geom. For a polygonal geometry it
// is the midpoint of the widest interior section of a horizontal scan line; for a lineal one it
// is the vertex closest to the centroid, interior vertices first; for a puntal one it is the
// input point closest to the centroid. For a collection, only the non-empty members of the
// highest dimension count.
//
// The second result is false when geom is empty, nil, or of a type outside orb's nine geometry
// types, and the point is then the zero value.
//
// An orb.Ring is read as the polygon orb.Polygon{ring} and an orb.Bound as bound.ToPolygon(),
// at any depth inside an orb.Collection. An open polygon ring is closed first, since orb never
// closes rings. The caller's geometry is not modified.
//
// It panics with "Interior Point robustness failure: odd number of scanline crossings" if a
// scan line crosses a ring an odd number of times, as JTS's assertion does. A ring with a NaN
// ordinate in Y can cause that.
//
// @jts InteriorPoint#getInteriorPoint(Geometry)
// @jts-deviate package-level name; reshapes orb.Ring, orb.Bound and open rings first, and returns false for empty input.
func InteriorPoint(geom orb.Geometry) (orb.Point, bool) {
	return algorithm.InteriorPoint(adapter.Normalize(geom))
}
