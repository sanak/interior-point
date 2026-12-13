// Ports of JTS's CentroidTest, with the TestCentroid.xml sweep.
package algorithmtest

import (
	"math"
	"testing"

	"github.com/paulmach/orb"

	"github.com/sanak/interior-point/go/internal/algorithm"
	"github.com/sanak/interior-point/go/test/utils"
)

const centroidFixture = "../../../upstream/jts/resources/testxml/general/TestCentroid.xml"

func TestCentroidMatchesJTSOnEveryUpstreamCase(t *testing.T) {
	cases := utils.ParseXMLTestCases(centroidFixture, "getCentroid")
	if len(cases) != 38 {
		t.Fatalf("TestCentroid.xml should yield 38 cases, got %d", len(cases))
	}
	for _, tc := range cases {
		var actual *orb.Point
		if tc.Input != nil {
			if p, ok := algorithm.GetCentroid(tc.Input); ok {
				actual = &p
			}
		}
		// Exact comparison, per the exact-comparison rule.
		if (actual == nil) != (tc.Expected == nil) || (actual != nil && *actual != *tc.Expected) {
			t.Errorf("case %s: got %v, want %v", tc.Desc, actual, tc.Expected)
		}
	}
}

func TestCentroidTreatsZeroLengthLinesAsPoints(t *testing.T) {
	// Zero-length-line centroid defect: JTS 1.19.0 gives (6.666…, 6.666…) here; the
	// pre-retrofit inline centroid gave (0, 0).
	mls := orb.MultiLineString{
		{{0, 0}, {0, 0}},
		{{10, 10}, {10, 10}},
		{{10, 10}, {10, 10}},
	}
	c, ok := algorithm.GetCentroid(mls)
	if !ok {
		t.Fatal("no centroid")
	}
	if math.Abs(c[0]-6.666666666666667) >= 1e-12 || math.Abs(c[1]-6.666666666666667) >= 1e-12 {
		t.Errorf("got %v", c)
	}
}

func TestCentroidReturnsNoneForAnEmptyGeometry(t *testing.T) {
	if p, ok := algorithm.GetCentroid(orb.MultiPoint{}); ok {
		t.Errorf("got %v, want none", p)
	}
}

// @jts-adapter CentroidTest#TOLERANCE
const centroidTolerance = 1e-10

// The area of a ring, transcribed from JTS `Area.ofRing(Coordinate[])` —
// which is what `Geometry.getArea()` calls. Test-local: no ported source
// module needs `Geometry.getArea()`, so it does not belong in the adapter.
//
// The translation by `x0` is load-bearing, not a micro-optimisation. This
// test's rings are slivers whose coordinates differ only around the 12th
// decimal place, so the textbook shoelace form
// `x[i] * y[i + 1] - x[i + 1] * y[i]` loses every significant digit to
// cancellation: it returns exactly 0 for two of the three rings here and
// overstates the third by eleven orders of magnitude.
//
// @jts-adapter Geometry.getArea()
func ringArea(ring orb.Ring) float64 {
	if len(ring) < 3 {
		return 0.0
	}
	sum := 0.0
	x0 := ring[0][0]
	for i := 1; i < len(ring)-1; i++ {
		x := ring[i][0] - x0
		y1 := ring[i+1][1]
		y2 := ring[i-1][1]
		// float64() forbids fusing the product into a fused multiply-add.
		sum += float64(x * (y2 - y1))
	}
	return math.Abs(sum / 2.0)
}

// @jts CentroidTest#areaWeightedCentroid(Geometry)
func areaWeightedCentroid(polys orb.MultiPolygon) orb.Point {
	totalArea := 0.0
	for _, p := range polys {
		totalArea += ringArea(p[0])
	}
	cx := 0.0
	cy := 0.0
	for _, poly := range polys {
		areaFraction := ringArea(poly[0]) / totalArea
		componentCentroid, _ := algorithm.GetCentroid(poly)
		cx += float64(areaFraction * componentCentroid[0])
		cy += float64(areaFraction * componentCentroid[1])
	}
	return orb.Point{cx, cy}
}

// @jts CentroidTest#testCentroidMultiPolygon()
func TestCentroidMultiPolygon(t *testing.T) {
	// Verify that the computed centroid of a MultiPolygon is equivalent to
	// the area-weighted average of its components.
	polys := orb.MultiPolygon{
		{{
			{-92.661322, 36.58994900000003},
			{-92.66132199999993, 36.58994900000005},
			{-92.66132199999993, 36.589949000000004},
			{-92.661322, 36.589949},
			{-92.661322, 36.58994900000003},
		}},
		{{
			{-92.65560500000008, 36.58708800000005},
			{-92.65560499999992, 36.58708800000005},
			{-92.65560499998745, 36.587087999992576},
			{-92.655605, 36.587088},
			{-92.65560500000008, 36.58708800000005},
		}},
		{{
			{-92.65512450000065, 36.586800000000466},
			{-92.65512449999994, 36.58680000000004},
			{-92.65512449998666, 36.5867999999905},
			{-92.65512450000065, 36.586800000000466},
		}},
	}
	expected := areaWeightedCentroid(polys)
	actual, ok := algorithm.GetCentroid(polys)
	if !ok {
		t.Fatal("no centroid")
	}
	if math.Abs(actual[0]-expected[0]) >= centroidTolerance || math.Abs(actual[1]-expected[1]) >= centroidTolerance {
		t.Errorf("got %v, want %v", actual, expected)
	}
}
