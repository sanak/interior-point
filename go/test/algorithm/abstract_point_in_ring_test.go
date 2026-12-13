// Ports of JTS's AbstractPointInRingTest, run through both entry points.
//
// JUnit expresses this as one abstract test class and two subclasses, each
// binding the shared cases to a different entry point. `go test` has no
// counterpart, so the cases become a table and each subclass's `runPtInRing`
// becomes a function per entry point, with its tests prefixed by that entry point.
//
// @jts-adapter AbstractPointInRingTest — JUnit's abstract-test-class-plus-two-
//
//	subclasses shape becomes a shared case table plus one entry-point function
//	per subclass.
package algorithmtest

import (
	"math"
	"testing"

	"github.com/paulmach/orb"

	"github.com/sanak/interior-point/go/internal/algorithm"
	"github.com/sanak/interior-point/go/internal/algorithm/locate"
	"github.com/sanak/interior-point/go/internal/geom"
	"github.com/sanak/interior-point/go/test/utils"
)

type pointInRingCase struct {
	expected int
	pt       orb.Point
	wkt      string
}

func c(expected int, x, y float64, wkt string) pointInRingCase {
	return pointInRingCase{expected, orb.Point{x, y}, wkt}
}

const box = "POLYGON ((0 0, 0 20, 20 20, 20 0, 0 0))"

const complexRing = "POLYGON ((-40 80, -40 -80, 20 0, 20 -100, 40 40, 80 -80, 100 80, 140 -20, 120 140, 40 180, 60 40, 0 120, -20 -20, -40 80))"

const comb = "POLYGON ((0 0, 0 10, 4 5, 6 10, 7 5, 9 10, 10 5, 13 5, 15 10, 16 3, 17 10, 18 3, 25 10, 30 10, 30 0, 15 0, 14 5, 13 0, 9 0, 8 5, 6 0, 0 0))"

const repeatedPts = "POLYGON ((0 0, 0 10, 2 5, 2 5, 2 5, 2 5, 2 5, 3 10, 6 10, 8 5, 8 5, 8 5, 8 5, 10 10, 10 5, 10 5, 10 5, 10 5, 10 0, 0 0))"

// @jts AbstractPointInRingTest#testBox()
var testBox = []pointInRingCase{c(geom.INTERIOR, 10, 10, box)}

// @jts AbstractPointInRingTest#testComplexRing()
var testComplexRing = []pointInRingCase{c(geom.INTERIOR, 0, 0, complexRing)}

// @jts AbstractPointInRingTest#testComb()
var testComb = []pointInRingCase{
	c(geom.BOUNDARY, 0, 0, comb),
	c(geom.BOUNDARY, 0, 1, comb),
	// at vertex
	c(geom.BOUNDARY, 4, 5, comb),
	c(geom.BOUNDARY, 8, 5, comb),
	// on horizontal segment
	c(geom.BOUNDARY, 11, 5, comb),
	// on vertical segment
	c(geom.BOUNDARY, 30, 5, comb),
	// on angled segment
	c(geom.BOUNDARY, 22, 7, comb),
	c(geom.INTERIOR, 1, 5, comb),
	c(geom.INTERIOR, 5, 5, comb),
	c(geom.INTERIOR, 1, 7, comb),
	c(geom.EXTERIOR, 12, 10, comb),
	c(geom.EXTERIOR, 16, 5, comb),
	c(geom.EXTERIOR, 35, 5, comb),
}

// @jts AbstractPointInRingTest#testRepeatedPts()
var testRepeatedPts = []pointInRingCase{
	c(geom.BOUNDARY, 0, 0, repeatedPts),
	c(geom.BOUNDARY, 0, 1, repeatedPts),
	// at vertex
	c(geom.BOUNDARY, 2, 5, repeatedPts),
	c(geom.BOUNDARY, 8, 5, repeatedPts),
	c(geom.BOUNDARY, 10, 5, repeatedPts),
	c(geom.INTERIOR, 1, 5, repeatedPts),
	c(geom.INTERIOR, 3, 5, repeatedPts),
}

// @jts AbstractPointInRingTest#testRobustStressTriangles()
var testRobustStressTriangles = []pointInRingCase{
	c(geom.EXTERIOR, 25.374625374625374, 128.35564435564436,
		"POLYGON ((0.0 0.0, 0.0 172.0, 100.0 0.0, 0.0 0.0))"),
	c(geom.INTERIOR, 97.96039603960396, 782.0,
		"POLYGON ((642.0 815.0, 69.0 764.0, 394.0 966.0, 642.0 815.0))"),
}

// @jts AbstractPointInRingTest#testRobustTriangle()
var testRobustTriangle = []pointInRingCase{
	c(geom.EXTERIOR, 3.166572116932842, 48.5390194687463,
		"POLYGON ((2.152214146946829 50.470470727186765, 18.381941666723034 19.567250592139274, 2.390837642830135 49.228045261718165, 2.152214146946829 50.470470727186765))"),
}

func parsePolygon(text string) orb.Polygon {
	return utils.ReadWKT(text).(orb.Polygon)
}

func TestRunsAll25OfJtsAssertions(t *testing.T) {
	// A guard, not a behaviour test: it fails loudly if a case is dropped while
	// editing the table above.
	total := len(testBox) + len(testComplexRing) + len(testComb) + len(testRepeatedPts) +
		len(testRobustStressTriangles) + len(testRobustTriangle)
	if total != 25 {
		t.Errorf("got %d cases, want 25", total)
	}
}

// Entry point 1. JTS passes `geom.getCoordinates()`, which for these
// single-ring polygons is the shell; the port has no whole-geometry
// coordinate accessor, so the shell is read directly.
//
// @jts RayCrossingCounterTest#runPtInRing(int,Coordinate,String)
func runPtInRingRayCrossingCounter(t *testing.T, cases []pointInRingCase) {
	for i, cs := range cases {
		poly := parsePolygon(cs.wkt)
		actual := algorithm.LocatePointInRingCoordinateCoordinates(cs.pt, poly[0])
		if actual != cs.expected {
			t.Errorf("case %d: %v in %s: got %d, want %d", i, cs.pt, cs.wkt, actual, cs.expected)
		}
	}
}

func TestRayCrossingCounterBox(t *testing.T) { runPtInRingRayCrossingCounter(t, testBox) }
func TestRayCrossingCounterComplexRing(t *testing.T) {
	runPtInRingRayCrossingCounter(t, testComplexRing)
}
func TestRayCrossingCounterComb(t *testing.T) { runPtInRingRayCrossingCounter(t, testComb) }
func TestRayCrossingCounterRepeatedPts(t *testing.T) {
	runPtInRingRayCrossingCounter(t, testRepeatedPts)
}
func TestRayCrossingCounterRobustStressTriangles(t *testing.T) {
	runPtInRingRayCrossingCounter(t, testRobustStressTriangles)
}
func TestRayCrossingCounterRobustTriangle(t *testing.T) {
	runPtInRingRayCrossingCounter(t, testRobustTriangle)
}

// GetCount and IsPointInPolygon are ported but unreached inside the ported subset,
// since LocatePointInRingCoordinateCoordinates reads GetLocation directly. Driven here
// segment by segment against the box fixture already verified above (testBox).
//
// Box ring (0,0)-(0,20)-(20,20)-(20,0)-(0,0), test point (10,10): the
// (0,0)-(0,20) edge lies entirely to the left of the test point (both
// endpoints have x=0 < 10) so CountSegment's own fast path skips it;
// the two edges at y=0 and y=20 are horizontal and off the test y=10, so
// neither is counted either. Only (20,0)-(20,20) can cross a rightward
// ray from (10,10), and it does, so the count is 1 (odd, hence INTERIOR) and
// IsPointInPolygon must be true.
//
// @jts RayCrossingCounter#getCount()
// @jts RayCrossingCounter#isPointInPolygon()
func TestRayCrossingCounterGetCountAndIsPointInPolygonOnAnInteriorPoint(t *testing.T) {
	ring := parsePolygon(box)[0]
	counter := algorithm.NewRayCrossingCounter(orb.Point{10, 10})
	for i := 1; i < len(ring); i++ {
		counter.CountSegment(ring[i], ring[i-1])
	}
	if counter.GetCount() != 1 {
		t.Errorf("count %d", counter.GetCount())
	}
	if !counter.IsPointInPolygon() {
		t.Error("expected in polygon")
	}
}

// Same box ring, test point (100,100): every edge's endpoints have both
// x < 100, so CountSegment's left-of-point fast path skips all four
// and the count stays 0 (even, hence EXTERIOR), so IsPointInPolygon must be false.
//
// @jts RayCrossingCounter#getCount()
// @jts RayCrossingCounter#isPointInPolygon()
func TestRayCrossingCounterGetCountAndIsPointInPolygonOnAnExteriorPoint(t *testing.T) {
	ring := parsePolygon(box)[0]
	counter := algorithm.NewRayCrossingCounter(orb.Point{100, 100})
	for i := 1; i < len(ring); i++ {
		counter.CountSegment(ring[i], ring[i-1])
	}
	if counter.GetCount() != 0 {
		t.Errorf("count %d", counter.GetCount())
	}
	if counter.IsPointInPolygon() {
		t.Error("expected outside polygon")
	}
}

// IsInRing is ported but unreached inside the ported subset, since
// SimplePointInAreaLocator reaches for LocateInRing directly. Its own doc defines
// "in ring" as LocateInRing(...) != EXTERIOR, so an interior point and a shell
// vertex (on the boundary) both count as true, and a point far outside the shell
// counts as false.
//
// @jts PointLocation#isInRing(Coordinate,Coordinate[])
func TestPointLocationTrueForInteriorAndBoundaryFalseForExterior(t *testing.T) {
	ring := parsePolygon(testBox[0].wkt)[0]
	if !algorithm.IsInRing(testBox[0].pt, ring) { // (10,10) - INTERIOR
		t.Error("interior")
	}
	if !algorithm.IsInRing(orb.Point{0, 0}, ring) { // shell vertex - BOUNDARY
		t.Error("boundary")
	}
	if algorithm.IsInRing(orb.Point{100, 100}, ring) { // far outside - EXTERIOR
		t.Error("exterior")
	}
}

// Entry point 2, which additionally exercises the polygon/hole walk and both
// envelope short-circuits.
//
// @jts SimplePointInAreaLocatorTest#runPtInRing(int,Coordinate,String)
func runPtInRingSimplePointInAreaLocator(t *testing.T, cases []pointInRingCase) {
	for i, cs := range cases {
		g := utils.ReadWKT(cs.wkt)
		actual := locate.NewSimplePointInAreaLocator(g).Locate(cs.pt)
		if actual != cs.expected {
			t.Errorf("case %d: %v in %s: got %d, want %d", i, cs.pt, cs.wkt, actual, cs.expected)
		}
	}
}

func TestSimplePointInAreaLocatorBox(t *testing.T) { runPtInRingSimplePointInAreaLocator(t, testBox) }
func TestSimplePointInAreaLocatorComplexRing(t *testing.T) {
	runPtInRingSimplePointInAreaLocator(t, testComplexRing)
}
func TestSimplePointInAreaLocatorComb(t *testing.T) { runPtInRingSimplePointInAreaLocator(t, testComb) }
func TestSimplePointInAreaLocatorRepeatedPts(t *testing.T) {
	runPtInRingSimplePointInAreaLocator(t, testRepeatedPts)
}
func TestSimplePointInAreaLocatorRobustStressTriangles(t *testing.T) {
	runPtInRingSimplePointInAreaLocator(t, testRobustStressTriangles)
}
func TestSimplePointInAreaLocatorRobustTriangle(t *testing.T) {
	runPtInRingSimplePointInAreaLocator(t, testRobustTriangle)
}

func withHole() orb.Polygon {
	return orb.Polygon{
		{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}},
		{{2, 2}, {6, 2}, {6, 6}, {2, 6}, {2, 2}},
	}
}

// The 25 shared cases are all single-ring polygons, so the hole walk, the
// multipolygon branch, and the collection recursion need their own coverage.
func TestSimplePointInAreaLocatorWalksHolesAndReportsThemAsJtsDoes(t *testing.T) {
	var g orb.Geometry = withHole()
	if locate.Locate(orb.Point{4, 4}, g) != geom.EXTERIOR {
		t.Error("in hole")
	}
	if locate.Locate(orb.Point{2, 4}, g) != geom.BOUNDARY {
		t.Error("on hole")
	}
	if locate.Locate(orb.Point{1, 1}, g) != geom.INTERIOR {
		t.Error("in shell")
	}
	if locate.LocatePointInPolygon(orb.Point{4, 4}, withHole()) != geom.EXTERIOR {
		t.Error("locatePointInPolygon")
	}
}

func TestSimplePointInAreaLocatorFindsTheContainingMemberOfAMultipolygon(t *testing.T) {
	// Verified against real JTS 1.19.0 (SimplePointInAreaLocator, WKT
	// `MULTIPOLYGON (((0 0, 1 0, 1 1, 0 1, 0 0)), ((5 5, 8 5, 8 8, 5 8, 5 5)))`):
	// (6,6) -> INTERIOR, (0.5,0.5) -> INTERIOR, (3,3) -> EXTERIOR.
	near := orb.Polygon{{{0, 0}, {1, 0}, {1, 1}, {0, 1}, {0, 0}}}
	far := orb.Polygon{{{5, 5}, {8, 5}, {8, 8}, {5, 8}, {5, 5}}}
	var g orb.Geometry = orb.MultiPolygon{near, far}
	// (6, 6): member 1 is EXTERIOR, so the loop proceeds to member 2, which is
	// INTERIOR: the non-first-member branch, reached.
	if locate.Locate(orb.Point{6, 6}, g) != geom.INTERIOR {
		t.Error("(6,6)")
	}
	// (0.5, 0.5): member 1 alone answers INTERIOR; the loop never reaches member 2.
	if locate.Locate(orb.Point{0.5, 0.5}, g) != geom.INTERIOR {
		t.Error("(0.5,0.5)")
	}
	// (3, 3): both members answer EXTERIOR.
	if locate.Locate(orb.Point{3, 3}, g) != geom.EXTERIOR {
		t.Error("(3,3)")
	}
}

func TestSimplePointInAreaLocatorRecursesIntoANestedCollection(t *testing.T) {
	inner := orb.Collection{withHole()}
	var g orb.Geometry = orb.Collection{inner, orb.Point{100, 100}}
	if locate.Locate(orb.Point{1, 1}, g) != geom.INTERIOR {
		t.Error("(1,1)")
	}
	if locate.Locate(orb.Point{4, 4}, g) != geom.EXTERIOR {
		t.Error("(4,4)")
	}
}

func TestSimplePointInAreaLocatorReportsEmptyAndFarAwayPointsAsExterior(t *testing.T) {
	if locate.Locate(orb.Point{0, 0}, orb.MultiPolygon{}) != geom.EXTERIOR {
		t.Error("empty multipolygon")
	}
	// A member with one empty ring is not "empty" by shape, but has no envelope,
	// so it takes the intersects-nothing path rather than reading a coordinate out of it.
	if locate.Locate(orb.Point{0, 0}, orb.MultiPolygon{orb.Polygon{orb.Ring{}}}) != geom.EXTERIOR {
		t.Error("empty ring")
	}
	// The fast path in Locate, before locateInGeometry is reached at all.
	if locate.Locate(orb.Point{1000, 1000}, withHole()) != geom.EXTERIOR {
		t.Error("far away")
	}
}

func TestSimplePointInAreaLocatorLocatesAPointWithANaNOrdinateAsJtsDoes(t *testing.T) {
	// Expected values are JTS's own answers. The envelope test lets a NaN
	// ordinate through, so these come from RayCrossingCounter.
	square := utils.ReadWKT("POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0))")
	nan := math.NaN()
	at := func(x, y float64) int { return locate.Locate(orb.Point{x, y}, square) }
	if at(nan, 5) != geom.BOUNDARY {
		t.Error("(NaN,5)")
	}
	if at(nan, 0) != geom.BOUNDARY {
		t.Error("(NaN,0)")
	}
	if at(nan, 10) != geom.EXTERIOR {
		t.Error("(NaN,10)")
	}
	if at(nan, 20) != geom.EXTERIOR {
		t.Error("(NaN,20)")
	}
	if at(5, nan) != geom.EXTERIOR {
		t.Error("(5,NaN)")
	}
	if at(nan, nan) != geom.EXTERIOR {
		t.Error("(NaN,NaN)")
	}
}
