package algorithm

// Computes the centroid of a {@link Geometry} of any dimension.
// For collections the centroid is computed for the collection of
// non-empty elements of highest dimension.
// The centroid of an empty geometry is {@code nil}.
//
// <h3>Algorithm</h3>
//
// <ul>
// <li><b>Dimension 2</b> - the centroid is computed
// as the weighted sum of the centroids
// of a decomposition of the area into (possibly overlapping) triangles.
// Holes and multipolygons are handled correctly.
// See http://www.faqs.org/faqs/graphics/algorithms-faq/
// for further details of the basic approach.
//
// <li><b>Dimension 1</b> - Computes the average of the midpoints
// of all line segments weighted by the segment length.
// Zero-length lines are treated as points.
//
// <li><b>Dimension 0</b> - Compute the average coordinate over all points.
// Repeated points are all included in the average.
// </ul>
//
// @see InteriorPoint
//
// @jts Centroid

// Every product feeding an addition or subtraction is wrapped in float64(), which is
// how Go forbids fusing it into a fused multiply-add.

import (
	"github.com/paulmach/orb"

	"github.com/sanak/interior-point/go/internal/adapter"
)

type Centroid struct {
	areaBasePt    *orb.Point // the point all triangles are based at
	triangleCent3 orb.Point  // temporary variable to hold centroid of triangle
	areasum2      float64    /* Partial area sum */
	cg3           orb.Point  // partial centroid sum

	// data for linear centroid computation, if needed
	lineCentSum orb.Point
	totalLength float64

	ptCount   int32
	ptCentSum orb.Point
}

// Creates a new instance for computing the centroid of a geometry
//
// @jts Centroid#Centroid(Geometry)
func newCentroid(geom orb.Geometry) *Centroid {
	c := &Centroid{}
	c.addGeometry(geom)
	return c
}

// Adds a Geometry to the centroid total.
//
// @param geom the geometry to add
// @jts Centroid#add(Geometry)
func (c *Centroid) addGeometry(geom orb.Geometry) {
	if adapter.IsGeometryEmpty(geom) {
		return
	}
	switch geom := geom.(type) {
	case orb.Point:
		c.addPoint(geom)
	case orb.LineString:
		c.addLineSegments(geom)
	case orb.Polygon:
		c.addPolygon(geom)
	// orb's Multi* types are not GeometryCollections as in JTS, so expand them here.
	case orb.MultiPoint:
		for _, p := range geom {
			c.addPoint(p)
		}
	case orb.MultiLineString:
		for _, ls := range geom {
			c.addLineSegments(ls)
		}
	case orb.MultiPolygon:
		for _, poly := range geom {
			c.addPolygon(poly)
		}
	case orb.Collection:
		for _, g := range geom {
			c.addGeometry(g)
		}
	// orb.Ring and orb.Bound are polygons here.
	case orb.Ring:
		c.addPolygon(orb.Polygon{geom})
	case orb.Bound:
		c.addPolygon(geom.ToPolygon())
	}
}

// Gets the computed centroid.
//
// @return the computed centroid, or nil if the input is empty
// @jts Centroid#getCentroid()
func (c *Centroid) getCentroid() (orb.Point, bool) {
	/*
	 * The centroid is computed from the highest dimension components present in the input.
	 * I.e. areas dominate lineal geometry, which dominates points.
	 * Degenerate geometry are computed using their effective dimension
	 * (e.g. areas may degenerate to lines or points)
	 */
	var cent orb.Point
	if c.areasum2 > 0.0 || c.areasum2 < 0.0 {
		/*
		 * Input contains areal geometry
		 */
		cent[0] = c.cg3[0] / 3.0 / c.areasum2
		cent[1] = c.cg3[1] / 3.0 / c.areasum2
	} else if c.totalLength > 0.0 {
		/*
		 * Input contains lineal geometry
		 */
		cent[0] = c.lineCentSum[0] / c.totalLength
		cent[1] = c.lineCentSum[1] / c.totalLength
	} else if c.ptCount > 0 {
		/*
		 * Input contains puntal geometry only
		 */
		cent[0] = c.ptCentSum[0] / float64(c.ptCount)
		cent[1] = c.ptCentSum[1] / float64(c.ptCount)
	} else {
		return orb.Point{}, false
	}
	return cent, true
}

// @jts Centroid#setAreaBasePoint(Coordinate)
func (c *Centroid) setAreaBasePoint(basePt orb.Point) {
	c.areaBasePt = &basePt
}

// @jts Centroid#add(Polygon)
func (c *Centroid) addPolygon(poly orb.Polygon) {
	c.addShell(poly[0])
	for _, hole := range poly[1:] {
		c.addHole(hole)
	}
}

// @jts Centroid#addShell(Coordinate[])
func (c *Centroid) addShell(pts []orb.Point) {
	if len(pts) > 0 {
		c.setAreaBasePoint(pts[0])
	}
	isPositiveArea := !isCCWCoordinates(pts)
	base := c.baseOrZero()
	for i := 0; i < len(pts)-1; i++ {
		c.addTriangle(base, pts[i], pts[i+1], isPositiveArea)
	}
	c.addLineSegments(pts)
}

// @jts Centroid#addHole(Coordinate[])
func (c *Centroid) addHole(pts []orb.Point) {
	isPositiveArea := isCCWCoordinates(pts)
	base := c.baseOrZero()
	for i := 0; i < len(pts)-1; i++ {
		c.addTriangle(base, pts[i], pts[i+1], isPositiveArea)
	}
	c.addLineSegments(pts)
}

// The area base point, or the origin before addShell has set one.
func (c *Centroid) baseOrZero() orb.Point {
	if c.areaBasePt == nil {
		return orb.Point{}
	}
	return *c.areaBasePt
}

// @jts Centroid#addTriangle(Coordinate,Coordinate,Coordinate,boolean)
func (c *Centroid) addTriangle(p0, p1, p2 orb.Point, isPositiveArea bool) {
	sign := -1.0
	if isPositiveArea {
		sign = 1.0
	}
	centroid3(p0, p1, p2, &c.triangleCent3)
	area2 := area2(p0, p1, p2)
	c.cg3[0] += float64(float64(sign*area2) * c.triangleCent3[0])
	c.cg3[1] += float64(float64(sign*area2) * c.triangleCent3[1])
	c.areasum2 += float64(sign * area2)
}

// Computes three times the centroid of the triangle p1-p2-p3.
// The factor of 3 is
// left in to permit division to be avoided until later.
//
// @jts Centroid#centroid3(Coordinate,Coordinate,Coordinate,Coordinate)
func centroid3(p1, p2, p3 orb.Point, c *orb.Point) {
	c[0] = p1[0] + p2[0] + p3[0]
	c[1] = p1[1] + p2[1] + p3[1]
}

// Returns twice the signed area of the triangle p1-p2-p3.
// The area is positive if the triangle is oriented CCW, and negative if CW.
//
// @jts Centroid#area2(Coordinate,Coordinate,Coordinate)
func area2(p1, p2, p3 orb.Point) float64 {
	return float64((p2[0]-p1[0])*(p3[1]-p1[1])) - float64((p3[0]-p1[0])*(p2[1]-p1[1]))
}

// Adds the line segments defined by an array of coordinates
// to the linear centroid accumulators.
//
// @param pts an array of {@link Coordinate}s
// @jts Centroid#addLineSegments(Coordinate[])
func (c *Centroid) addLineSegments(pts []orb.Point) {
	lineLen := 0.0
	for i := 0; i < len(pts)-1; i++ {
		segmentLen := adapter.Distance(pts[i], pts[i+1])
		if segmentLen == 0.0 {
			continue
		}

		lineLen += segmentLen

		midx := (pts[i][0] + pts[i+1][0]) / 2.0
		c.lineCentSum[0] += float64(segmentLen * midx)
		midy := (pts[i][1] + pts[i+1][1]) / 2.0
		c.lineCentSum[1] += float64(segmentLen * midy)
	}
	c.totalLength += lineLen
	if lineLen == 0.0 && len(pts) > 0 {
		c.addPoint(pts[0])
	}
}

// Adds a point to the point centroid accumulator.
// @param pt a {@link Coordinate}
// @jts Centroid#addPoint(Coordinate)
func (c *Centroid) addPoint(pt orb.Point) {
	c.ptCount++
	c.ptCentSum[0] += pt[0]
	c.ptCentSum[1] += pt[1]
}

// Computes the centroid point of a geometry.
//
// @param geom the geometry to use
// @return the centroid point, or nil if the geometry is empty
// @jts Centroid#getCentroid(Geometry)
func GetCentroid(geom orb.Geometry) (orb.Point, bool) {
	cent := newCentroid(adapter.Normalize(geom))
	return cent.getCentroid()
}
