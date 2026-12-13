package algorithm

import (
	"testing"

	"github.com/paulmach/orb"
)

func ring(pts ...[2]float64) []orb.Point {
	out := make([]orb.Point, len(pts))
	for i, p := range pts {
		out[i] = orb.Point{p[0], p[1]}
	}
	return out
}

func TestNamesTheJtsConstants(t *testing.T) {
	if CLOCKWISE != -1 || COUNTERCLOCKWISE != 1 || COLLINEAR != 0 {
		t.Error("constants")
	}
}

func TestClassifiesACounterClockwiseRing(t *testing.T) {
	r := ring([2]float64{0, 0}, [2]float64{1, 0}, [2]float64{1, 1}, [2]float64{0, 1}, [2]float64{0, 0})
	if !isCCWCoordinates(r) {
		t.Error("expected ccw")
	}
}

func TestClassifiesAClockwiseRing(t *testing.T) {
	r := ring([2]float64{0, 0}, [2]float64{0, 1}, [2]float64{1, 1}, [2]float64{1, 0}, [2]float64{0, 0})
	if isCCWCoordinates(r) {
		t.Error("expected cw")
	}
}

func TestReturnsFalseForARingWithTooFewPoints(t *testing.T) {
	r := ring([2]float64{0, 0}, [2]float64{1, 1}, [2]float64{0, 0})
	if isCCWCoordinates(r) {
		t.Error("expected false")
	}
}

func TestReturnsFalseForAFlatRing(t *testing.T) {
	r := ring([2]float64{0, 0}, [2]float64{1, 0}, [2]float64{2, 0}, [2]float64{1, 0}, [2]float64{0, 0})
	if isCCWCoordinates(r) {
		t.Error("expected false")
	}
}

func TestHandlesARingWithAFlatTop(t *testing.T) {
	r := ring([2]float64{0, 0}, [2]float64{2, 0}, [2]float64{2, 1}, [2]float64{1, 1}, [2]float64{0, 1}, [2]float64{0, 0})
	if !isCCWCoordinates(r) {
		t.Error("expected ccw")
	}
}

func TestHandlesRepeatedPointsAlongTheTop(t *testing.T) {
	r := ring([2]float64{0, 0}, [2]float64{2, 0}, [2]float64{2, 1}, [2]float64{2, 1}, [2]float64{0, 1}, [2]float64{0, 0})
	if !isCCWCoordinates(r) {
		t.Error("expected ccw")
	}
}

func TestDelegatesThePointedCapCaseToTheRobustIndex(t *testing.T) {
	o := orb.Point{0, 0}
	e := orb.Point{1, 0}
	if index(o, e, orb.Point{0, 1}) != COUNTERCLOCKWISE {
		t.Error("ccw")
	}
	if index(o, e, orb.Point{0, -1}) != CLOCKWISE {
		t.Error("cw")
	}
	if index(o, e, orb.Point{2, 0}) != COLLINEAR {
		t.Error("collinear")
	}
}

func TestNamesEachOrientationTwiceAsJtsDoes(t *testing.T) {
	if RIGHT != CLOCKWISE || LEFT != COUNTERCLOCKWISE || STRAIGHT != COLLINEAR {
		t.Error("aliases")
	}
}
