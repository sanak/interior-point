// Integration tests for the InteriorPoint dispatcher.
//
// Loads test cases directly from JTS TestInteriorPoint.xml (24 cases from XML)
// plus extra cases from InteriorPointTest.java that are not in the XML.
// Mirrors JTS InteriorPointTest.java: single test file, all via the root function.
package algorithmtest

import (
	"math"
	"testing"

	"github.com/paulmach/orb"

	interiorpoint "github.com/sanak/interior-point/go"
	"github.com/sanak/interior-point/go/test/utils"
)

// Checks the result against the expected coordinate, exactly. Both languages evaluate the same
// IEEE 754 operations in the same order, so equality is expected and a failure is information
// worth having. That is the exact-comparison rule.
func checkInteriorPoint(t *testing.T, desc string, geom orb.Geometry, expected *orb.Point) {
	t.Helper()
	got, ok := interiorpoint.InteriorPoint(geom)
	switch {
	case !ok && expected == nil:
	case ok && expected != nil:
		if got != *expected {
			t.Errorf("%s: expected %v, got %v", desc, *expected, got)
		}
	case !ok:
		t.Errorf("%s: expected %v, got none", desc, *expected)
	default:
		t.Errorf("%s: expected none, got %v", desc, got)
	}
}

func pt(x, y float64) *orb.Point {
	return &orb.Point{x, y}
}

// @jts-adapter GeometryTestCase — JUnit-bound test infrastructure; `go test`
// plus the XML parser fill the role. JTS drives these cases through
// GeometryTestCase's XML runner, which has no counterpart here.
func TestInteriorPointXMLAllCases(t *testing.T) {
	cases := utils.ParseXMLTestCases(
		"../../../upstream/jts/resources/testxml/general/TestInteriorPoint.xml",
		"getInteriorPoint",
	)
	if len(cases) != 24 {
		t.Fatalf("Expected 24 test cases from XML, got %d", len(cases))
	}
	for _, tc := range cases {
		checkInteriorPoint(t, tc.Desc, tc.Input, tc.Expected)
	}
}

// @jts InteriorPointTest#testPolygonZeroArea()
func TestPolygonZeroArea(t *testing.T) {
	poly := orb.Polygon{{{10, 10}, {10, 10}, {10, 10}, {10, 10}}}
	checkInteriorPoint(t, "zero-area polygon", poly, pt(10, 10))
}

// @jts InteriorPointTest#testMultiLineWithEmpty()
func TestMultiLineWithEmpty(t *testing.T) {
	ml := orb.MultiLineString{{{0, 0}, {1, 1}}}
	checkInteriorPoint(t, "multiline with empty", ml, pt(0, 0))
}

// Odd scanline crossings (the even-crossing assertion).
//
// JTS asserts `0 == crossings.size() % 2`. A closed ring always produces an even count, so
// only a ring that is not closed can reach the assertion. The root function closes open rings
// first, as geo-types' Polygon::new does, so no end-to-end input reaches it except through a
// NaN ordinate in Y, below. The direct coverage is the unit test of `findBestMidpoint` in
// `interior_point_area_test.go`.

func TestSelfIntersectingClosedRingDoesNotPanic(t *testing.T) {
	// A bowtie is invalid too, but it is closed, so the crossing count stays
	// even. The assertion must not fire here -- it guards parity, not validity.
	poly := orb.Polygon{{{0, 0}, {10, 10}, {10, 0}, {0, 10}, {0, 0}}}
	checkInteriorPoint(t, "bowtie", poly, pt(2.5, 5))
}

func TestZeroLengthLinesAsymmetric(t *testing.T) {
	// Zero-length-line centroid defect regression. Confirmed against JTS 1.19.0.
	mls := orb.MultiLineString{
		{{0, 0}, {0, 0}},
		{{10, 10}, {10, 10}},
		{{10, 10}, {10, 10}},
	}
	checkInteriorPoint(t, "zero-length lines", mls, pt(10, 10))
}

// Polygon with a hole — shared shell envelope. Shell 0..10 square,
// hole 2..8 square. The scan line lands at y = 5 and the hole contributes
// crossings at x = 2 and 8, so the widest section is [0, 2] and the midpoint is
// (1, 5). If the hole's crossings were dropped the section would be [0, 10] and
// the midpoint (5, 5) — inside the hole.
func TestPolygonWithHole(t *testing.T) {
	poly := orb.Polygon{
		{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}},
		{{2, 2}, {2, 8}, {8, 8}, {8, 2}, {2, 2}},
	}
	checkInteriorPoint(t, "polygon with a hole", poly, pt(1, 5))
}

// NaN ordinates.

// JTS throws a NullPointerException for these: a NaN length leaves the
// centroid null, and InteriorPointLine passes it to `distance`.
func TestNaNLinesReturnNone(t *testing.T) {
	nan := math.NaN()
	cases := []struct {
		desc string
		geom orb.Geometry
	}{
		{"a LineString with a NaN x", orb.LineString{{0, 0}, {nan, 1}, {2, 2}}},
		{"a LineString with a NaN y", orb.LineString{{0, 0}, {1, nan}, {2, 2}}},
		{"a LineString of NaN vertices only", orb.LineString{{nan, nan}, {nan, nan}}},
		{"a MultiLineString with a NaN in one member", orb.MultiLineString{
			{{0, 0}, {nan, 1}, {2, 2}},
			{{5, 5}, {6, 6}},
		}},
	}
	for _, c := range cases {
		checkInteriorPoint(t, c.desc, c.geom, nil)
	}
}

// Expected values below are JTS's own answers.

func TestNaNLineInCollectionWithPoint(t *testing.T) {
	geom := orb.Collection{
		orb.LineString{{0, 0}, {math.NaN(), 1}, {2, 2}},
		orb.Point{1, 1},
	}
	checkInteriorPoint(t, "a GeometryCollection whose point gives the centroid", geom, pt(0, 0))
}

func TestNaNPolygons(t *testing.T) {
	nan := math.NaN()
	square := func() orb.Ring { return orb.Ring{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}} }
	notched := func() orb.Polygon {
		return orb.Polygon{{{0, 0}, {10, 0}, {nan, 5}, {10, 10}, {0, 10}, {0, 0}}}
	}
	cases := []struct {
		desc     string
		geom     orb.Geometry
		expected *orb.Point
	}{
		{"a Polygon with a NaN x on its shell", notched(), pt(0, 0)},
		{
			"a Polygon with a NaN x on its hole",
			orb.Polygon{square(), {{2, 2}, {nan, 4}, {4, 4}, {4, 2}, {2, 2}}},
			pt(5, 7),
		},
		{
			"a MultiPolygon with a NaN x in one member",
			orb.MultiPolygon{
				notched(),
				{{{20, 0}, {30, 0}, {30, 10}, {20, 10}, {20, 0}}},
			},
			pt(25, 5),
		},
		// A comparator that cannot order NaN leaves the crossings unsorted,
		// which pairs them wrongly and moves the midpoint.
		{
			"a NaN crossing sorted last, as Double.compare does",
			orb.Polygon{{{3, 5}, {nan, 7}, {5, 9}, {10, 0}, {10, 2}, {2, 10}, {0, 4}, {3, 5}}},
			pt(3.3333333333333335, 6),
		},
	}
	for _, c := range cases {
		checkInteriorPoint(t, c.desc, c.geom, c.expected)
	}
}

func TestNaNYPolygonKeepsJTSAssertion(t *testing.T) {
	const want = "Interior Point robustness failure: odd number of scanline crossings"
	defer func() {
		if got := recover(); got != want {
			t.Errorf("panic = %v, want %q", got, want)
		}
	}()
	poly := orb.Polygon{{{0, 0}, {10, 0}, {10, math.NaN()}, {0, 10}, {0, 0}}}
	interiorpoint.InteriorPoint(poly)
}
