package wkt

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/paulmach/orb"
)

func TestRead(t *testing.T) {
	ring := orb.Ring{{0, 0}, {4, 0}, {4, 4}, {0, 0}}
	cases := []struct {
		in   string
		want orb.Geometry // nil means an error is expected
	}{
		{"point(1 2)", orb.Point{1, 2}},
		{"  POINT   (  1   2 )  ", orb.Point{1, 2}},
		{"POINT(1 2) x", orb.Point{1, 2}},
		{"POINT EMPTY", orb.MultiPoint{}},
		{"Point Empty", orb.MultiPoint{}},
		{"POINT Z (1 2 3)", orb.Point{1, 2}},
		{"POINT M (1 2 3)", orb.Point{1, 2}},
		{"POINT ZM (1 2 3 4)", orb.Point{1, 2}},
		{"LINESTRING Z (0 0 0, 2 2 2)", orb.LineString{{0, 0}, {2, 2}}},
		{"POINT (1 2 3)", nil},
		{"POINT (1)", nil},
		{"POINT (+1 -2)", orb.Point{1, -2}},
		{"POINT (.5 1.)", orb.Point{0.5, 1}},
		{"POINT (1e30 2e-8)", orb.Point{1e30, 2e-8}},
		{"POINT (1-2)", nil},
		{"POINT (1.5.5)", nil},
		{"LINESTRING (1+2 3 4)", nil},
		{"POINT (1e5e5 2)", nil},
		{"POINT (1\t2)", orb.Point{1, 2}},
		{"POINT (1\n2)", orb.Point{1, 2}},
		{"LINESTRING (0 0,1 1)", orb.LineString{{0, 0}, {1, 1}}},
		{"POINT (1 2 )", orb.Point{1, 2}},
		{"POINT (nan 0)", nil},
		{"POINT (inf 0)", nil},
		{"POINT (0x10 1)", nil},
		{"POINT (1_0 1)", nil},
		{"MULTIPOINT (1 2, 3 4)", orb.MultiPoint{{1, 2}, {3, 4}}},
		{"MULTIPOINT ((1 2), (3 4))", orb.MultiPoint{{1, 2}, {3, 4}}},
		{"MULTIPOINT ((1 2), EMPTY)", nil},
		{"MULTIPOINT EMPTY", orb.MultiPoint{}},
		{"LINESTRING EMPTY", orb.LineString{}},
		{"POLYGON EMPTY", orb.Polygon{}},
		{"POLYGON (EMPTY)", orb.Polygon{orb.Ring{}}},
		{"POLYGON ((0 0, 4 0, 4 4, 0 0), EMPTY)", orb.Polygon{ring, orb.Ring{}}},
		{"POLYGON ((0 0, 4 0, 4 4))", orb.Polygon{{{0, 0}, {4, 0}, {4, 4}}}},
		{"LINESTRING (1 2)", orb.LineString{{1, 2}}},
		{"MULTILINESTRING ((0 0, 2 2), EMPTY)", orb.MultiLineString{{{0, 0}, {2, 2}}, orb.LineString{}}},
		{"MULTIPOLYGON (EMPTY, ((0 0, 4 0, 4 4, 0 0)))", orb.MultiPolygon{orb.Polygon{}, orb.Polygon{ring}}},
		{"GEOMETRYCOLLECTION EMPTY", orb.Collection{}},
		{"GEOMETRYCOLLECTION (POINT EMPTY, POINT (1 2))", orb.Collection{orb.MultiPoint{}, orb.Point{1, 2}}},
		{
			"GEOMETRYCOLLECTION (POINT (1 2), GEOMETRYCOLLECTION (LINESTRING (0 0, 2 0)))",
			orb.Collection{orb.Point{1, 2}, orb.Collection{orb.LineString{{0, 0}, {2, 0}}}},
		},
		{"TRIANGLE ((0 0, 1 0, 0 1, 0 0))", nil},
		{"SRID=4326;POINT (1 2)", nil},
		{"NOTAGEOM", nil},
		{"", nil},
	}
	for _, c := range cases {
		got, err := Read(c.in)
		if c.want == nil {
			if err == nil {
				t.Errorf("Read(%q) = %#v, want an error", c.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("Read(%q) error: %v", c.in, err)
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("Read(%q) = %#v, want %#v", c.in, got, c.want)
		}
	}
}

func TestReadOverflowIsInfinity(t *testing.T) {
	got, err := Read("POINT (1e400 0)")
	if err != nil {
		t.Fatal(err)
	}
	p, ok := got.(orb.Point)
	if !ok || !math.IsInf(p[0], 1) || p[1] != 0 {
		t.Errorf("got %#v, want {+Inf, 0}", got)
	}
}

func TestReadSeparatorsAreSpaceTabNewlineAndReturn(t *testing.T) {
	for _, in := range []string{"POINT\v(1 2)", "POINT (1\f2)"} {
		if _, err := Read(in); err == nil {
			t.Errorf("%q: want an error", in)
		}
	}
	if _, err := Read("POINT\t(1\r\n2)"); err != nil {
		t.Error(err)
	}
}

func TestReadLimitsGeometryCollectionNesting(t *testing.T) {
	nested := func(n int) string {
		return strings.Repeat("GEOMETRYCOLLECTION (", n) + "POINT (1 2)" + strings.Repeat(")", n)
	}
	if _, err := Read(nested(128)); err != nil {
		t.Errorf("128 levels: %v", err)
	}
	if _, err := Read(nested(129)); err == nil {
		t.Error("129 levels: want an error")
	}
}
