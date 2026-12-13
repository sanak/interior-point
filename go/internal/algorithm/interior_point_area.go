package algorithm

// Computes a point in the interior of an areal geometry.
// The point will lie in the geometry interior
// in all except certain pathological cases.
//
// <h2>Algorithm</h2>
// For each input polygon:
// <ul>
// <li>Determine a horizontal scan line on which the interior
// point will be located.
// To increase the chance of the scan line
// having non-zero-width intersection with the polygon
// the scan line Y ordinate is chosen to be near the centre of the polygon's
// Y extent but distinct from all of vertex Y ordinates.
// <li>Compute the sections of the scan line
// which lie in the interior of the polygon.
// <li>Choose the widest interior section
// and take its midpoint as the interior point.
// </ul>
// The final interior point is chosen as
// the one occurring in the widest interior section.
// <p>
// This algorithm is a tradeoff between performance
// and point quality (where points further from the geometry
// boundary are considered to be higher quality)
// Priority is given to performance.
// This means that the computed interior point
// may not be suitable for some uses
// (such as label positioning).
// <p>
// The algorithm handles some kinds of invalid/degenerate geometry,
// including zero-area and self-intersecting polygons.
// <p>
// Empty geometry is handled by returning a <code>nil</code> point.
//
// <h3>KNOWN BUGS</h3>
// <ul>
// <li>If the input polygon is <i>extremely</i> narrow the computed point
// may not lie in the interior of the polygon.
// </ul>
//
// @jts InteriorPointArea

import (
	"math"
	"slices"

	"github.com/paulmach/orb"

	"github.com/sanak/interior-point/go/internal/adapter"
)

type InteriorPointArea struct {
	interiorPoint orb.Point
	hasInterior   bool
	maxWidth      float64
}

// Creates a new interior point finder
// for an areal geometry.
//
// @param g an areal geometry
// @jts InteriorPointArea#InteriorPointArea(Geometry)
func newInteriorPointArea(g orb.Geometry) *InteriorPointArea {
	intPt := &InteriorPointArea{maxWidth: -1}
	intPt.process(g)
	return intPt
}

// Gets the computed interior point.
//
// @return the coordinate of an interior point
// or <code>nil</code> if the input geometry is empty
// @jts InteriorPointArea#getInteriorPoint()
func (a *InteriorPointArea) getInteriorPoint() (orb.Point, bool) {
	return a.interiorPoint, a.hasInterior
}

// Processes a geometry to determine
// the best interior point for
// all component polygons.
//
// @param geom the geometry to process
// @jts InteriorPointArea#process(Geometry)
func (a *InteriorPointArea) process(geom orb.Geometry) {
	if adapter.IsGeometryEmpty(geom) {
		return
	}
	switch geom := geom.(type) {
	case orb.Polygon:
		a.processPolygon(geom)
	// orb.Ring and orb.Bound are polygons here.
	case orb.Ring:
		a.processPolygon(orb.Polygon{geom})
	case orb.Bound:
		a.processPolygon(geom.ToPolygon())
	// orb's MultiPolygon is not a GeometryCollection, so it is expanded here.
	case orb.MultiPolygon:
		for _, p := range geom {
			a.processPolygon(p)
		}
	case orb.Collection:
		for _, g := range geom {
			a.process(g)
		}
	}
}

// Computes an interior point of a component Polygon
// and updates current best interior point
// if appropriate.
//
// @param polygon the polygon to process
// @jts InteriorPointArea#processPolygon(Polygon)
func (a *InteriorPointArea) processPolygon(polygon orb.Polygon) {
	intPtPoly := newInteriorPointPolygon(polygon)
	intPtPoly.process()
	width := intPtPoly.getWidth()
	if width > a.maxWidth {
		a.maxWidth = width
		a.interiorPoint, a.hasInterior = intPtPoly.getInteriorPoint()
	}
}

// @jts InteriorPointArea#avg(double,double)
func avg(a, b float64) float64 {
	return (a + b) / 2.0
}

// Computes an interior point for the
// polygonal components of a Geometry.
//
// @param geom the geometry to compute
// @return the computed interior point,
// or <code>nil</code> if the geometry has no polygonal components
// @jts InteriorPointArea#getInteriorPoint(Geometry)
// @jts-deviate package-level name (avoids colliding with the other files' factories).
func interiorPointArea(geom orb.Geometry) (orb.Point, bool) {
	intPt := newInteriorPointArea(geom)
	return intPt.getInteriorPoint()
}

// Computes an interior point in a single {@link Polygon},
// as well as the width of the scan-line section it occurs in
// to allow choosing the widest section occurrence.
//
// @jts InteriorPointArea.InteriorPointPolygon
type InteriorPointPolygon struct {
	polygon orb.Polygon
	// The shell's envelope, computed once and shared with the scan-line finder and `scanRing`.
	//
	// @jts-deviate stands in for JTS's cached `getEnvelopeInternal()`, which an `orb.Ring` cannot carry.
	shellEnvelope        adapter.Envelope
	interiorPointY       float64
	interiorSectionWidth float64
	interiorPoint        orb.Point
	hasInterior          bool
}

// Creates a new InteriorPointPolygon instance.
//
// @param polygon the polygon to test
// @jts InteriorPointArea.InteriorPointPolygon#InteriorPointPolygon(Polygon)
func newInteriorPointPolygon(polygon orb.Polygon) *InteriorPointPolygon {
	shellEnvelope := adapter.EnvelopeInternal(exteriorRing(polygon))
	return &InteriorPointPolygon{
		polygon:        polygon,
		shellEnvelope:  shellEnvelope,
		interiorPointY: getScanLineY(polygon, shellEnvelope),
	}
}

// The shell of a polygon; an orb.Polygon with no rings has an empty shell.
func exteriorRing(polygon orb.Polygon) orb.Ring {
	if len(polygon) == 0 {
		return nil
	}
	return polygon[0]
}

// The holes of a polygon.
func interiorRings(polygon orb.Polygon) []orb.Ring {
	if len(polygon) == 0 {
		return nil
	}
	return polygon[1:]
}

// Gets the computed interior point.
//
// @return the interior point coordinate,
// or <code>nil</code> if the input geometry is empty
// @jts InteriorPointArea.InteriorPointPolygon#getInteriorPoint()
func (p *InteriorPointPolygon) getInteriorPoint() (orb.Point, bool) {
	return p.interiorPoint, p.hasInterior
}

// Gets the width of the scanline section containing the interior point.
// Used to determine the best point to use.
//
// @return the width
// @jts InteriorPointArea.InteriorPointPolygon#getWidth()
func (p *InteriorPointPolygon) getWidth() float64 {
	return p.interiorSectionWidth
}

// Compute the interior point.
//
// @jts InteriorPointArea.InteriorPointPolygon#process()
func (p *InteriorPointPolygon) process() {
	shell := exteriorRing(p.polygon)
	/*
	 * This results in returning a nil Coordinate
	 */
	if len(shell) == 0 {
		return
	}

	/*
	 * set default interior point in case polygon has zero area
	 */
	p.interiorPoint = shell[0]
	p.hasInterior = true

	var crossings []float64
	crossings = p.scanRing(shell, p.shellEnvelope, crossings)
	for _, ring := range interiorRings(p.polygon) {
		crossings = p.scanRing(ring, adapter.EnvelopeInternal(ring), crossings)
	}
	p.findBestMidpoint(crossings)
}

// @jts InteriorPointArea.InteriorPointPolygon#scanRing(LinearRing,List<Double>)
// @jts-deviate extra `env` parameter: an `orb.Ring` cannot cache its envelope; returns the grown `crossings` slice.
func (p *InteriorPointPolygon) scanRing(ring orb.Ring, env adapter.Envelope, crossings []float64) []float64 {
	// skip rings which don't cross scan line
	if env.IsNull {
		// An empty ring has no envelope; JTS's empty Envelope intersects nothing.
		return crossings
	}
	if !intersectsHorizontalLineEnvelope(env, p.interiorPointY) {
		return crossings
	}

	for i := 1; i < len(ring); i++ {
		ptPrev := ring[i-1]
		pt := ring[i]
		crossings = addEdgeCrossing(ptPrev, pt, p.interiorPointY, crossings)
	}
	return crossings
}

// @jts InteriorPointArea.InteriorPointPolygon#addEdgeCrossing(Coordinate,Coordinate,double,List<Double>)
func addEdgeCrossing(p0, p1 orb.Point, scanY float64, crossings []float64) []float64 {
	// skip non-crossing segments
	if !intersectsHorizontalLineCoordinate(p0, p1, scanY) {
		return crossings
	}
	if !isEdgeCrossingCounted(p0, p1, scanY) {
		return crossings
	}

	// edge intersects scan line, so add a crossing
	xInt := intersection(p0, p1, scanY)
	return append(crossings, xInt)
}

// Finds the midpoint of the widest interior section.
// Sets the {@link #interiorPoint} location
// and the {@link #interiorSectionWidth}
//
// @param crossings the list of scan-line crossing X ordinates
// @jts InteriorPointArea.InteriorPointPolygon#findBestMidpoint(List<Double>)
func (p *InteriorPointPolygon) findBestMidpoint(crossings []float64) {
	// zero-area polygons will have no crossings
	if len(crossings) == 0 {
		return
	}

	// TODO: is there a better way to verify the crossings are correct?
	adapter.AssertTrue(len(crossings)%2 == 0, "Interior Point robustness failure: odd number of scanline crossings")

	// Like Java's `Double::compare`, sorts NaN last, where Go's `slices.Sort` sorts it first.
	slices.SortStableFunc(crossings, compareNaNLast)
	/*
	 * Entries in crossings list are expected to occur in pairs representing a
	 * section of the scan line interior to the polygon (which may be zero-length)
	 */
	for i := 0; i < len(crossings); i += 2 {
		x1 := crossings[i]
		// crossings count must be even so this should be safe
		x2 := crossings[i+1]

		width := x2 - x1
		if width > p.interiorSectionWidth {
			p.interiorSectionWidth = width
			interiorPointX := avg(x1, x2)
			p.interiorPoint = orb.Point{interiorPointX, p.interiorPointY}
			p.hasInterior = true
		}
	}
}

// Orders NaN after every number and leaves -0 and 0 equal, as the Rust port's comparator does.
func compareNaNLast(a, b float64) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return nanRank(a) - nanRank(b)
}

func nanRank(x float64) int {
	if math.IsNaN(x) {
		return 1
	}
	return 0
}

// Tests if an edge intersection contributes to the crossing count.
// Some crossing situations are not counted,
// to ensure that the list of crossings
// captures strict inside/outside topology.
//
// @param p0 an endpoint of the segment
// @param p1 an endpoint of the segment
// @param scanY the Y-ordinate of the horizontal line
// @return true if the edge crossing is counted
// @jts InteriorPointArea.InteriorPointPolygon#isEdgeCrossingCounted(Coordinate,Coordinate,double)
func isEdgeCrossingCounted(p0, p1 orb.Point, scanY float64) bool {
	y0 := p0[1]
	y1 := p1[1]
	// skip horizontal lines
	if y0 == y1 {
		return false
	}
	// handle cases where vertices lie on scan-line
	// downward segment does not include start point
	if y0 == scanY && y1 < scanY {
		return false
	}
	// upward segment does not include endpoint
	if y1 == scanY && y0 < scanY {
		return false
	}
	return true
}

// Computes the intersection of a segment with a horizontal line.
// The segment is expected to cross the horizontal line
// \- this condition is not checked.
// Computation uses regular double-precision arithmetic.
// Test seems to indicate this is as good as using DD arithmetic.
//
// @param p0 an endpoint of the segment
// @param p1 an endpoint of the segment
// @param y  the Y-ordinate of the horizontal line
// @return
// @jts InteriorPointArea.InteriorPointPolygon#intersection(Coordinate,Coordinate,double)
func intersection(p0, p1 orb.Point, y float64) float64 {
	x0 := p0[0]
	x1 := p1[0]

	if x0 == x1 {
		return x0
	}

	// Assert: segDX is non-zero, due to previous equality test
	segDX := x1 - x0
	segDY := p1[1] - p0[1]
	m := segDY / segDX
	return x0 + (y-p0[1])/m
}

// Tests if an envelope intersects a horizontal line.
//
// @param env the envelope to test
// @param y the Y-ordinate of the horizontal line
// @return true if the envelope and line intersect
// @jts InteriorPointArea.InteriorPointPolygon#intersectsHorizontalLine(Envelope,double)
func intersectsHorizontalLineEnvelope(env adapter.Envelope, y float64) bool {
	if y < env.Bound.Min[1] {
		return false
	}
	if y > env.Bound.Max[1] {
		return false
	}
	return true
}

// Tests if a line segment intersects a horizontal line.
//
// @param p0 a segment endpoint
// @param p1 a segment endpoint
// @param y the Y-ordinate of the horizontal line
// @return true if the segment and line intersect
// @jts InteriorPointArea.InteriorPointPolygon#intersectsHorizontalLine(Coordinate,Coordinate,double)
func intersectsHorizontalLineCoordinate(p0, p1 orb.Point, y float64) bool {
	// both ends above?
	if p0[1] > y && p1[1] > y {
		return false
	}
	// both ends below?
	if p0[1] < y && p1[1] < y {
		return false
	}
	// segment must intersect line
	return true
}

// Finds a safe scan line Y ordinate by projecting
// the polygon segments
// to the Y axis and finding the
// Y-axis interval which contains the centre of the Y extent.
// The centre of
// this interval is returned as the scan line Y-ordinate.
// <p>
// Note that in the case of (degenerate, invalid)
// zero-area polygons the computed Y value
// may be equal to a vertex Y-ordinate.
//
// @jts InteriorPointArea.ScanLineYOrdinateFinder
type ScanLineYOrdinateFinder struct {
	poly    orb.Polygon
	centreY float64
	hiY     float64
	loY     float64
}

// @jts InteriorPointArea.ScanLineYOrdinateFinder#ScanLineYOrdinateFinder(Polygon)
// @jts-deviate extra `shellEnvelope` parameter, so the shell is not scanned twice.
func newScanLineYOrdinateFinder(poly orb.Polygon, shellEnvelope adapter.Envelope) *ScanLineYOrdinateFinder {
	// initialize using extremal values
	loY, hiY := -math.MaxFloat64, math.MaxFloat64
	if !shellEnvelope.IsNull {
		loY, hiY = shellEnvelope.Bound.Min[1], shellEnvelope.Bound.Max[1]
	}
	return &ScanLineYOrdinateFinder{
		poly:    poly,
		centreY: avg(loY, hiY),
		hiY:     hiY,
		loY:     loY,
	}
}

// @jts InteriorPointArea.ScanLineYOrdinateFinder#getScanLineY()
func (f *ScanLineYOrdinateFinder) getScanLineY() float64 {
	f.process(exteriorRing(f.poly))
	for _, ring := range interiorRings(f.poly) {
		f.process(ring)
	}
	return avg(f.hiY, f.loY)
}

// @jts InteriorPointArea.ScanLineYOrdinateFinder#process(LineString)
func (f *ScanLineYOrdinateFinder) process(line orb.Ring) {
	for _, pt := range line {
		y := pt[1]
		f.updateInterval(y)
	}
}

// @jts InteriorPointArea.ScanLineYOrdinateFinder#updateInterval(double)
func (f *ScanLineYOrdinateFinder) updateInterval(y float64) {
	if y <= f.centreY {
		if y > f.loY {
			f.loY = y
		}
	} else if y > f.centreY && y < f.hiY {
		f.hiY = y
	}
}

// @jts InteriorPointArea.ScanLineYOrdinateFinder#getScanLineY(Polygon)
// @jts-deviate package-level function (factory/getter rule); forwards `shellEnvelope`.
func getScanLineY(poly orb.Polygon, shellEnvelope adapter.Envelope) float64 {
	finder := newScanLineYOrdinateFinder(poly, shellEnvelope)
	return finder.getScanLineY()
}
