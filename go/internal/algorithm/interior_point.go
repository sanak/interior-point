package algorithm

// Computes an interior point of a <code>{@link Geometry}</code>.
// An interior point is guaranteed to lie in the interior of the Geometry,
// if it possible to calculate such a point exactly.
// Otherwise, the point may lie on the boundary of the geometry.
// For collections the interior point is computed for the collection of
// non-empty elements of highest dimension.
// The interior point of an empty geometry is <code>nil</code>.
//
// <h2>Algorithm</h2>
// The point is chosen to be "close to the center" of the geometry.
// The location depends on the dimension of the input:
//
// <ul>
// <li><b>Dimension 2</b> - the interior point is constructed in the middle of the longest interior segment
// of a line bisecting the area.
//
// <li><b>Dimension 1</b> - the interior point is the interior or boundary vertex closest to the centroid.
//
// <li><b>Dimension 0</b> - the point is the point closest to the centroid.
// </ul>
//
// @see Centroid
//
// @jts InteriorPoint

import (
	"github.com/paulmach/orb"

	"github.com/sanak/interior-point/go/internal/adapter"
)

// Computes a location of an interior point in a {@link Geometry}.
// Handles all geometry types.
//
// @param geom a geometry in which to find an interior point
// @return the location of an interior point, or <code>nil</code> if the input is empty
// @jts InteriorPoint#getInteriorPoint(Geometry)
// @jts-deviate package-level name (avoids colliding with the other files' factories).
func InteriorPoint(geom orb.Geometry) (orb.Point, bool) {
	if adapter.IsGeometryEmpty(geom) {
		return orb.Point{}, false
	}

	dim := DimensionNonEmpty(geom)
	// this should not happen, but just in case...
	if dim < 0 {
		return orb.Point{}, false
	}
	var interiorPt orb.Point
	var ok bool
	if dim == 0 {
		interiorPt, ok = interiorPointPoint(geom)
	} else if dim == 1 {
		interiorPt, ok = interiorPointLine(geom)
	} else {
		interiorPt, ok = interiorPointArea(geom)
	}
	return interiorPt, ok
}

// @jts InteriorPoint#dimensionNonEmpty(Geometry)
func DimensionNonEmpty(geom orb.Geometry) int {
	return dimensionNonEmptyFilter(geom)
}

// @jts InteriorPoint.DimensionNonEmptyFilter#filter(Geometry)
// @jts InteriorPoint.DimensionNonEmptyFilter#getDimension()
// @jts-deviate no GeometryFilter in the adapted model, so the filter is a recursive traversal (structure rule).
func dimensionNonEmptyFilter(elem orb.Geometry) int {
	dim := -1
	if gc, ok := elem.(orb.Collection); ok {
		for _, g := range gc {
			elemDim := dimensionNonEmptyFilter(g)
			if elemDim > dim {
				dim = elemDim
			}
		}
		return dim
	}
	if !adapter.IsGeometryEmpty(elem) {
		elemDim := adapter.Dimension(elem)
		if elemDim > dim {
			dim = elemDim
		}
	}
	return dim
}
