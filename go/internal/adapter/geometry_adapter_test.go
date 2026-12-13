package adapter

import (
	"math"
	"reflect"
	"testing"

	"github.com/paulmach/orb"
)

func square() orb.Polygon {
	return orb.Polygon{{{0, 0}, {1, 0}, {1, 1}, {0, 0}}}
}

func TestReportsTheDimensionOfEachGeometryType(t *testing.T) {
	if Dimension(orb.Point{}) != 0 {
		t.Error("point")
	}
	if Dimension(orb.MultiPoint{{0, 0}}) != 0 {
		t.Error("multipoint")
	}
	if Dimension(orb.LineString{{0, 0}, {1, 1}}) != 1 {
		t.Error("linestring")
	}
	if Dimension(square()) != 2 {
		t.Error("polygon")
	}
}

func TestGivesACollectionTheHighestDimensionOfItsMembers(t *testing.T) {
	gc := orb.Collection{orb.Point{}, square()}
	if Dimension(gc) != 2 {
		t.Error("collection")
	}
}

func TestDetectsEmptyGeometries(t *testing.T) {
	if !IsGeometryEmpty(orb.MultiPoint{}) {
		t.Error("empty multipoint")
	}
	if IsGeometryEmpty(orb.Point{}) {
		t.Error("point")
	}
	if !IsGeometryEmpty(orb.Collection{}) {
		t.Error("empty collection")
	}
}

func TestCollectsTheCoordinatesOfEveryElementOfTheAskedDimension(t *testing.T) {
	points := orb.MultiPoint{{0, 0}, {10, 10}}
	if got := CoordinatesAtDimension(points, 0); !reflect.DeepEqual(got, []orb.Point{{0, 0}, {10, 10}}) {
		t.Errorf("got %v", got)
	}
	// The dimension is asked for, not inferred: a MultiPoint contributes
	// nothing to dimension 1.
	if got := CoordinatesAtDimension(points, 1); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestSkipsEmptyElements(t *testing.T) {
	lines := orb.MultiLineString{{}, {{0, 0}, {1, 1}}}
	if got := CoordinatesAtDimension(lines, 1); !reflect.DeepEqual(got, []orb.Point{{0, 0}, {1, 1}}) {
		t.Errorf("got %v", got)
	}
	onlyEmpty := orb.MultiLineString{{}}
	if got := CoordinatesAtDimension(onlyEmpty, 1); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestDescendsACollectionInTraversalOrder(t *testing.T) {
	gc := orb.Collection{
		orb.Point{5, 5},
		orb.LineString{{0, 0}, {10, 10}},
		orb.Collection{orb.Point{7, 7}},
	}
	if got := CoordinatesAtDimension(gc, 0); !reflect.DeepEqual(got, []orb.Point{{5, 5}, {7, 7}}) {
		t.Errorf("got %v", got)
	}
	if got := CoordinatesAtDimension(gc, 1); !reflect.DeepEqual(got, []orb.Point{{0, 0}, {10, 10}}) {
		t.Errorf("got %v", got)
	}
}

func TestTakesAPolygonsShellAndHolesAtDimensionTwo(t *testing.T) {
	poly := orb.Polygon{
		{{0, 0}, {4, 0}, {4, 4}, {0, 0}},
		{{1, 1}, {2, 1}, {2, 2}, {1, 1}},
	}
	want := []orb.Point{{0, 0}, {4, 0}, {4, 4}, {0, 0}, {1, 1}, {2, 1}, {2, 2}, {1, 1}}
	if got := CoordinatesAtDimension(poly, 2); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestComputesEuclideanDistance(t *testing.T) {
	if Distance(orb.Point{0, 0}, orb.Point{3, 4}) != 5.0 {
		t.Error("3-4-5")
	}
	if Distance(orb.Point{1, 1}, orb.Point{1, 1}) != 0.0 {
		t.Error("same point")
	}
}

func TestTestsAPointAgainstAnEnvelope(t *testing.T) {
	env := EnvelopeInternal([]orb.Point{{0, 0}, {10, 4}})
	in := []orb.Point{{5, 2}, {0, 0}, {10, 4}} // the boundary counts, as in JTS
	for _, p := range in {
		if !EnvelopeIntersectsCoordinate(env, p) {
			t.Errorf("%v should intersect", p)
		}
	}
	out := []orb.Point{{-1, 2}, {11, 2}, {5, -1}, {5, 5}}
	for _, p := range out {
		if EnvelopeIntersectsCoordinate(env, p) {
			t.Errorf("%v should not intersect", p)
		}
	}
	// The null envelope intersects nothing.
	if EnvelopeIntersectsCoordinate(NullEnvelope, orb.Point{0, 0}) {
		t.Error("null envelope")
	}
	if EnvelopeIntersectsCoordinate(NullEnvelope, orb.Point{math.NaN(), math.NaN()}) {
		t.Error("null envelope, NaN")
	}
}

// JTS tests for being outside, so a NaN ordinate never rules a point out.
func TestTreatsANaNOrdinateAsJtsDoes(t *testing.T) {
	env := EnvelopeInternal([]orb.Point{{0, 0}, {10, 4}})
	nan := math.NaN()
	at := func(x, y float64) bool { return EnvelopeIntersectsCoordinate(env, orb.Point{x, y}) }
	if !at(nan, 2) || !at(5, nan) || !at(nan, nan) {
		t.Error("NaN ordinate should not rule the point out")
	}
	if at(nan, 5) || at(20, nan) {
		t.Error("the other ordinate still rules the point out")
	}
}

func TestTakesAWholeGeometrysEnvelope(t *testing.T) {
	// A polygon's envelope comes from its shell: the hole is inside it.
	poly := orb.Polygon{
		{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}},
		{{2, 2}, {3, 2}, {3, 3}, {2, 2}},
	}
	want := Envelope{Bound: orb.Bound{Min: orb.Point{0, 0}, Max: orb.Point{10, 10}}}
	if got := EnvelopeInternalGeometry(poly); got != want {
		t.Errorf("polygon: got %v", got)
	}
	far := orb.Polygon{{{5, 5}, {7, 5}, {7, 8}, {5, 5}}}
	if got := EnvelopeInternalGeometry(orb.MultiPolygon{poly, far}); got != want {
		t.Errorf("multipolygon: got %v", got)
	}
	gc := orb.Collection{orb.Point{-3, 1}, orb.LineString{{0, 0}, {4, 9}}}
	wantGc := Envelope{Bound: orb.Bound{Min: orb.Point{-3, 0}, Max: orb.Point{4, 9}}}
	if got := EnvelopeInternalGeometry(gc); got != wantGc {
		t.Errorf("collection: got %v", got)
	}
	if got := EnvelopeInternalGeometry(orb.MultiPoint{}); !got.IsNull {
		t.Errorf("empty multipoint: got %v", got)
	}
}

func TestNormalizeRingIsAPolygon(t *testing.T) {
	ring := orb.Ring{{0, 0}, {1, 0}, {1, 1}, {0, 0}}
	if got := Normalize(ring); !reflect.DeepEqual(got, orb.Polygon{ring}) {
		t.Errorf("got %v", got)
	}
}

func TestNormalizeBoundIsAPolygon(t *testing.T) {
	b := orb.Bound{Min: orb.Point{0, 0}, Max: orb.Point{2, 3}}
	if got := Normalize(b); !reflect.DeepEqual(got, b.ToPolygon()) {
		t.Errorf("got %v", got)
	}
}

func TestNormalizeClosesAnOpenRingWithoutMutatingInput(t *testing.T) {
	open := orb.Ring{{0, 0}, {1, 0}, {1, 1}}
	poly := orb.Polygon{open}
	got := Normalize(poly)
	want := orb.Polygon{{{0, 0}, {1, 0}, {1, 1}, {0, 0}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
	if len(open) != 3 || len(poly[0]) != 3 {
		t.Error("input was mutated")
	}
	// Spare capacity must not be written into either.
	roomy := make(orb.Ring, 3, 8)
	copy(roomy, open)
	Normalize(orb.Polygon{roomy})
	if roomy[:4][3] != (orb.Point{}) {
		t.Error("input backing array was written")
	}
}

func TestNormalizeRecursesIntoCollections(t *testing.T) {
	ring := orb.Ring{{0, 0}, {1, 0}, {1, 1}, {0, 0}}
	in := orb.Collection{orb.Point{9, 9}, orb.Collection{ring}}
	want := orb.Collection{orb.Point{9, 9}, orb.Collection{orb.Polygon{ring}}}
	if got := Normalize(in); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestNormalizeReturnsUnchangedInputAsIs(t *testing.T) {
	poly := square()
	got, ok := Normalize(poly).(orb.Polygon)
	if !ok || &got[0][0] != &poly[0][0] {
		t.Error("a closed polygon should come back as the same slices")
	}
}

// orb.Geometry has an unexported method, so a type outside orb's nine embeds the interface.
type foreign struct{ orb.Geometry }

func TestUnknownGeometryTypeIsEmpty(t *testing.T) {
	var g orb.Geometry = foreign{}
	if !IsGeometryEmpty(g) {
		t.Error("IsGeometryEmpty")
	}
	if Dimension(g) != -1 {
		t.Error("Dimension")
	}
	if got := CoordinatesAtDimension(g, 0); len(got) != 0 {
		t.Error("CoordinatesAtDimension")
	}
	if Normalize(g) != g {
		t.Error("Normalize")
	}
}

func TestNilIsEmpty(t *testing.T) {
	if !IsGeometryEmpty(nil) {
		t.Error("IsGeometryEmpty")
	}
	if Dimension(nil) != -1 {
		t.Error("Dimension")
	}
}

func TestAssertTruePanicsWithTheMessage(t *testing.T) {
	AssertTrue(true, "fine")
	defer func() {
		if r := recover(); r != "boom" {
			t.Errorf("recovered %v", r)
		}
	}()
	AssertTrue(false, "boom")
	t.Error("did not panic")
}
