package interiorpoint

import (
	"math"
	"testing"

	"github.com/paulmach/orb"
)

func square(n float64) orb.Polygon {
	return orb.Polygon{{{0, 0}, {n, 0}, {n, n}, {0, n}, {0, 0}}}
}

func ptr(x, y float64) *orb.Point { return &orb.Point{x, y} }

// Verifies the point the algorithm actually returned for geometry.
func verifyComputed(g orb.Geometry) Verification {
	p, ok := InteriorPoint(g)
	if !ok {
		return VerifyInteriorPoint(nil, g)
	}
	return VerifyInteriorPoint(&p, g)
}

func expect(t *testing.T, name string, got, want Verification) {
	t.Helper()
	if got != want {
		t.Errorf("%s: expected %v, got %v", name, want, got)
	}
}

func TestReportsInteriorForAPointInsideAnArealGeometry(t *testing.T) {
	sq := square(10)
	if p, _ := InteriorPoint(sq); p != (orb.Point{5, 5}) {
		t.Errorf("expected (5 5), got %v", p)
	}
	expect(t, "square", verifyComputed(sq), Interior)
}

func TestReportsOnGeometryForDegenerateAndLowerDimensionalInputs(t *testing.T) {
	line := orb.LineString{{0, 0}, {10, 10}}
	if p, _ := InteriorPoint(line); p != (orb.Point{0, 0}) {
		t.Errorf("expected (0 0), got %v", p)
	}
	cases := map[string]orb.Geometry{
		"zero-area polygon":   orb.Polygon{{{10, 10}, {10, 10}, {10, 10}, {10, 10}}},
		"segment polygon":     orb.Polygon{{{0, 0}, {10, 0}, {0, 0}}},
		"point":               orb.Point{5, 5},
		"line string":         line,
		"multi point":         orb.MultiPoint{{0, 0}, {10, 10}},
		"point and line":      orb.Collection{orb.Point{5, 5}, line},
		"empty line in coll.": orb.Collection{orb.Point{5, 5}, orb.LineString{}},
	}
	for name, g := range cases {
		expect(t, name, verifyComputed(g), OnGeometry)
	}
	// Dimension 1 but non-empty dimension 0: the comparison must run against the Point.
	if p, _ := InteriorPoint(cases["empty line in coll."]); p != (orb.Point{5, 5}) {
		t.Errorf("expected (5 5), got %v", p)
	}
}

func TestReportsOffGeometryForAFabricatedPoint(t *testing.T) {
	expect(t, "polygon", VerifyInteriorPoint(ptr(100, 100), square(1)), OffGeometry)
	expect(t, "line", VerifyInteriorPoint(ptr(100, 100), orb.LineString{{0, 0}, {10, 10}}), OffGeometry)
}

func TestReportsUnverifiableForEmptyGeometries(t *testing.T) {
	empty := orb.Polygon{}
	if _, ok := InteriorPoint(empty); ok {
		t.Error("expected no interior point")
	}
	expect(t, "empty polygon", verifyComputed(empty), Unverifiable)
	expect(t, "multi line of one empty", verifyComputed(orb.MultiLineString{{}}), Unverifiable)
}

func TestReportsUnverifiableWhenEitherArgumentIsAbsent(t *testing.T) {
	sq := square(1)
	expect(t, "nil point", VerifyInteriorPoint(nil, sq), Unverifiable)
	expect(t, "nil geometry", VerifyInteriorPoint(ptr(0, 0), nil), Unverifiable)
	expect(t, "both nil", VerifyInteriorPoint(nil, nil), Unverifiable)
}

func TestReportsUnverifiableForANonFinitePoint(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	geoms := []orb.Geometry{square(1), orb.LineString{{0, 0}, {10, 10}}, orb.Point{5, 5}}
	for _, xy := range [][2]float64{{nan, 5}, {5, nan}, {nan, nan}, {inf, 5}, {5, -inf}} {
		for _, g := range geoms {
			expect(t, "non-finite", VerifyInteriorPoint(ptr(xy[0], xy[1]), g), Unverifiable)
		}
	}
}

func TestVerificationString(t *testing.T) {
	want := map[Verification]string{
		Interior: "interior", OnGeometry: "on-geometry", OffGeometry: "off-geometry", Unverifiable: "unverifiable",
	}
	for v, s := range want {
		if v.String() != s {
			t.Errorf("expected %q, got %q", s, v.String())
		}
	}
	if Interior != 0 || OnGeometry != 1 || OffGeometry != 2 || Unverifiable != 3 {
		t.Error("Verification constants out of order")
	}
}

func TestRingAndBoundMatchTheirPolygons(t *testing.T) {
	ring := orb.Ring{{0, 0}, {4, 0}, {4, 2}, {0, 2}, {0, 0}}
	bound := orb.Bound{Min: orb.Point{0, 0}, Max: orb.Point{4, 2}}
	pairs := []struct {
		name       string
		got, equiv orb.Geometry
	}{
		{"ring", ring, orb.Polygon{ring}},
		{"bound", bound, bound.ToPolygon()},
		{"ring in collection", orb.Collection{orb.Collection{ring}}, orb.Collection{orb.Collection{orb.Polygon{ring}}}},
		{"bound in collection", orb.Collection{bound}, orb.Collection{bound.ToPolygon()}},
	}
	for _, c := range pairs {
		a, aok := InteriorPoint(c.got)
		b, bok := InteriorPoint(c.equiv)
		if a != b || aok != bok || !aok {
			t.Errorf("%s: InteriorPoint %v,%v vs %v,%v", c.name, a, aok, b, bok)
		}
		a, aok = CentroidFirstInteriorPoint(c.got)
		b, bok = CentroidFirstInteriorPoint(c.equiv)
		if a != b || aok != bok || !aok {
			t.Errorf("%s: CentroidFirstInteriorPoint %v,%v vs %v,%v", c.name, a, aok, b, bok)
		}
		p := orb.Point{2, 1}
		expect(t, c.name, VerifyInteriorPoint(&p, c.got), VerifyInteriorPoint(&p, c.equiv))
		expect(t, c.name+" interior", VerifyInteriorPoint(&p, c.got), Interior)
		expect(t, c.name+" computed", verifyComputed(c.got), Interior)
	}
}

func TestNilAndTypedNilInputs(t *testing.T) {
	inputs := []orb.Geometry{nil, orb.Collection{nil}, orb.Polygon(nil), orb.MultiPolygon{nil}}
	for _, g := range inputs {
		if p, ok := InteriorPoint(g); ok || p != (orb.Point{}) {
			t.Errorf("%#v: InteriorPoint %v,%v", g, p, ok)
		}
		if p, ok := CentroidFirstInteriorPoint(g); ok || p != (orb.Point{}) {
			t.Errorf("%#v: CentroidFirstInteriorPoint %v,%v", g, p, ok)
		}
		expect(t, "nil point", VerifyInteriorPoint(nil, g), Unverifiable)
		expect(t, "some point", VerifyInteriorPoint(ptr(0, 0), g), Unverifiable)
	}
}

func TestOpenRingMatchesClosedRing(t *testing.T) {
	open := orb.Polygon{{{0, 0}, {4, 0}, {4, 4}, {0, 4}}}
	closed := orb.Polygon{{{0, 0}, {4, 0}, {4, 4}, {0, 4}, {0, 0}}}
	a, aok := InteriorPoint(open)
	b, bok := InteriorPoint(closed)
	if a != b || aok != bok || !aok {
		t.Errorf("InteriorPoint: %v,%v vs %v,%v", a, aok, b, bok)
	}
	a, aok = CentroidFirstInteriorPoint(open)
	b, bok = CentroidFirstInteriorPoint(closed)
	if a != b || aok != bok || !aok {
		t.Errorf("CentroidFirstInteriorPoint: %v,%v vs %v,%v", a, aok, b, bok)
	}
	p := orb.Point{2, 2}
	expect(t, "open ring", VerifyInteriorPoint(&p, open), VerifyInteriorPoint(&p, closed))
	expect(t, "open ring interior", VerifyInteriorPoint(&p, open), Interior)
}

func TestVerificationStringNamesEveryValueAndFallsBackToItsNumber(t *testing.T) {
	cases := map[Verification]string{
		Interior:         "interior",
		OnGeometry:       "on-geometry",
		OffGeometry:      "off-geometry",
		Unverifiable:     "unverifiable",
		Verification(7):  "Verification(7)",
		Verification(-1): "Verification(-1)",
	}
	for v, want := range cases {
		if got := v.String(); got != want {
			t.Errorf("Verification(%d).String() = %q, want %q", int(v), got, want)
		}
	}
}
