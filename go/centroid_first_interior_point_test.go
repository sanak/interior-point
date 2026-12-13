package interiorpoint

import (
	"math"
	"testing"

	"github.com/paulmach/orb"

	"github.com/sanak/interior-point/go/internal/algorithm"
	"github.com/sanak/interior-point/go/internal/algorithm/locate"
	"github.com/sanak/interior-point/go/internal/geom"
)

func triangle() orb.Geometry { return orb.Polygon{{{0, 0}, {10, 0}, {0, 10}, {0, 0}}} }

// A square with a central hole. Its centroid falls in the hole.
func donut() orb.Geometry {
	return orb.Polygon{
		{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}},
		{{3, 3}, {7, 3}, {7, 7}, {3, 7}, {3, 3}},
	}
}

// A C, notched from the right between y = 2 and y = 8. Its centroid falls in the notch.
func cShape() orb.Geometry {
	return orb.Polygon{{{0, 0}, {10, 0}, {10, 2}, {3, 2}, {3, 8}, {10, 8}, {10, 10}, {0, 10}, {0, 0}}}
}

// An L, notched from the upper right. Its centroid falls in the notch.
func lShape() orb.Geometry {
	return orb.Polygon{{{0, 0}, {10, 0}, {10, 3}, {3, 3}, {3, 10}, {0, 10}, {0, 0}}}
}

// A ring whose hole is its shell, so the polygon encloses no area at all.
func shellIdenticalToHole() orb.Geometry {
	ring := orb.Ring{{0, 0}, {4, 0}, {4, 4}, {0, 4}, {0, 0}}
	return orb.Polygon{ring, ring}
}

// A ring whose vertices are collinear: dimension 2, zero area.
func collinearRing() orb.Polygon { return orb.Polygon{{{0, 0}, {5, 0}, {10, 0}, {0, 0}}} }

func lineGeom() orb.Geometry { return orb.LineString{{0, 0}, {10, 10}} }

func cf(g orb.Geometry) (orb.Point, bool) { return CentroidFirstInteriorPoint(g) }

func wantPoint(t *testing.T, name string, g orb.Geometry, want orb.Point) {
	t.Helper()
	got, ok := cf(g)
	if !ok || got != want {
		t.Errorf("%s: expected %v, got %v (%v)", name, want, got, ok)
	}
}

func centroidOf(t *testing.T, g orb.Geometry) orb.Point {
	t.Helper()
	c, ok := algorithm.GetCentroid(g)
	if !ok {
		t.Fatal("expected a centroid")
	}
	return c
}

func TestReturnsTheCentroidWhenItLiesInsideAnArealGeometry(t *testing.T) {
	g := triangle()
	c := centroidOf(t, g)
	if locate.Locate(c, g) != geom.INTERIOR {
		t.Error("centroid should be interior")
	}
	if c != (orb.Point{3.333333333333333, 3.333333333333333}) {
		t.Errorf("unexpected centroid %v", c)
	}
	wantPoint(t, "triangle", g, c)
	// The point it did not return.
	if p, _ := InteriorPoint(g); p != (orb.Point{2.5, 5}) {
		t.Errorf("unexpected interior point %v", p)
	}
}

// The one shape where both branches agree.
func TestReturnsTheCentroidForASquareWhereBothBranchesAgree(t *testing.T) {
	g := square(10)
	c := centroidOf(t, g)
	if c != (orb.Point{5, 5}) {
		t.Errorf("unexpected centroid %v", c)
	}
	wantPoint(t, "square", g, c)
	if p, _ := InteriorPoint(g); p != c {
		t.Errorf("unexpected interior point %v", p)
	}
}

func TestReturnsTheCentroidForACollectionWhoseArealPartAcceptsIt(t *testing.T) {
	g := orb.Collection{square(4), orb.LineString{{0, 50}, {10, 60}}}
	c := centroidOf(t, g)
	if c != (orb.Point{2, 2}) {
		t.Errorf("unexpected centroid %v", c)
	}
	if locate.Locate(c, g) != geom.INTERIOR {
		t.Error("centroid should be interior")
	}
	wantPoint(t, "collection", g, c)
}

func TestFallsBackWhenTheCentroidLandsInAHole(t *testing.T) {
	g := donut()
	if locate.Locate(centroidOf(t, g), g) != geom.EXTERIOR {
		t.Error("centroid should be exterior")
	}
	wantPoint(t, "donut", g, orb.Point{1.5, 5})
	if p, _ := InteriorPoint(g); p != (orb.Point{1.5, 5}) {
		t.Errorf("unexpected interior point %v", p)
	}
}

func TestFallsBackWhenTheCentroidLandsInANotch(t *testing.T) {
	for _, g := range []orb.Geometry{cShape(), lShape()} {
		c := centroidOf(t, g)
		if locate.Locate(c, g) != geom.EXTERIOR {
			t.Error("centroid should be exterior")
		}
		got, _ := cf(g)
		want, _ := InteriorPoint(g)
		if got != want || got == c {
			t.Errorf("expected the interior point %v, not the centroid %v; got %v", want, c, got)
		}
	}
}

func TestFallsBackForAMultiPolygonWhoseCentroidIsBetweenItsParts(t *testing.T) {
	g := orb.MultiPolygon{
		{{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}}},
		{{{20, 0}, {30, 0}, {30, 10}, {20, 10}, {20, 0}}},
	}
	if c := centroidOf(t, g); c != (orb.Point{15, 5}) {
		t.Errorf("unexpected centroid %v", c)
	}
	if locate.Locate(orb.Point{15, 5}, g) != geom.EXTERIOR {
		t.Error("centroid should be exterior")
	}
	wantPoint(t, "multipolygon", g, orb.Point{5, 5})
}

func TestFallsBackWhenTheShellIsItsOwnHole(t *testing.T) {
	g := shellIdenticalToHole()
	if c := centroidOf(t, g); c != (orb.Point{2, 2}) {
		t.Errorf("unexpected centroid %v", c)
	}
	if locate.Locate(orb.Point{2, 2}, g) != geom.EXTERIOR {
		t.Error("centroid should be exterior")
	}
	wantPoint(t, "shell is hole", g, orb.Point{0, 0})
}

// This centroid is on the degenerate ring (BOUNDARY), so it is rejected.
func TestRejectsACentroidThatLandsOnTheBoundary(t *testing.T) {
	g := collinearRing()
	c := centroidOf(t, g)
	if c != (orb.Point{5, 0}) {
		t.Errorf("unexpected centroid %v", c)
	}
	if locate.Locate(c, g) != geom.BOUNDARY {
		t.Error("centroid should be on the boundary")
	}
	wantPoint(t, "collinear", g, orb.Point{0, 0})
	if p, _ := InteriorPoint(g); p != (orb.Point{0, 0}) {
		t.Errorf("unexpected interior point %v", p)
	}
}

// At dimension 2 with no area anywhere, the centroid falls through to the lineal branch and is
// pulled toward the line, far from the polygon.
func TestFallsBackForACollectionWhoseCentroidIsDraggedOffByALine(t *testing.T) {
	g := orb.Collection{collinearRing(), orb.LineString{{0, 50}, {10, 60}}}
	if c := centroidOf(t, g); c != (orb.Point{5, 22.781745930520227}) {
		t.Errorf("unexpected centroid %v", c)
	}
	wantPoint(t, "dragged", g, orb.Point{0, 0})
}

func TestDelegatesEveryDimensionBelowTwo(t *testing.T) {
	for _, g := range []orb.Geometry{
		orb.Point{5, 5},
		lineGeom(),
		orb.MultiPoint{{0, 0}, {10, 10}},
		orb.Collection{orb.Point{5, 5}, lineGeom()},
	} {
		got, gok := cf(g)
		want, wok := InteriorPoint(g)
		if got != want || gok != wok {
			t.Errorf("%v: %v,%v vs %v,%v", g, got, gok, want, wok)
		}
	}
}

// The locator answers EXTERIOR for a lineal geometry's own vertices, so the check could never
// pass there.
func TestALinealCentroidWouldHaveBeenRejectedAnyway(t *testing.T) {
	g := lineGeom()
	c := centroidOf(t, g)
	if c != (orb.Point{5, 5}) {
		t.Errorf("unexpected centroid %v", c)
	}
	if locate.Locate(c, g) != geom.EXTERIOR {
		t.Error("centroid should be exterior")
	}
	wantPoint(t, "line", g, orb.Point{0, 0})
}

func TestAnswersNoneForALineWithANaNVertexAsInteriorPointDoes(t *testing.T) {
	g := orb.LineString{{0, 0}, {math.NaN(), 1}, {2, 2}}
	if _, ok := InteriorPoint(g); ok {
		t.Error("InteriorPoint should be none")
	}
	if _, ok := cf(g); ok {
		t.Error("CentroidFirstInteriorPoint should be none")
	}
}

func TestAnswersNoneForEveryEmptyShape(t *testing.T) {
	for _, g := range []orb.Geometry{
		orb.Polygon{},
		orb.MultiPolygon{},
		orb.MultiPolygon{{}},
		orb.Polygon{{}, {{0, 0}, {4, 0}, {4, 4}, {0, 0}}}, // a hole without a shell
	} {
		if _, ok := cf(g); ok {
			t.Errorf("%#v: CentroidFirstInteriorPoint should be none", g)
		}
		if _, ok := InteriorPoint(g); ok {
			t.Errorf("%#v: InteriorPoint should be none", g)
		}
	}
}

// The result is always one of exactly two points.
func TestAlwaysReturnsEitherTheCentroidOrTheAlgorithmsOwnPoint(t *testing.T) {
	for _, g := range []orb.Geometry{
		triangle(), square(10), donut(), cShape(), lShape(), shellIdenticalToHole(), collinearRing(), lineGeom(),
	} {
		got, _ := cf(g)
		c, _ := algorithm.GetCentroid(g)
		ip, _ := InteriorPoint(g)
		if got != c && got != ip {
			t.Errorf("%v: %v is neither %v nor %v", g, got, c, ip)
		}
	}
}
