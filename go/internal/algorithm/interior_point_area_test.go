package algorithm

import (
	"testing"

	"github.com/paulmach/orb"
)

// @jts-deviate in-file unit tests: an odd crossing count is unreachable through the public API.

func unitSquare() orb.Polygon {
	return orb.Polygon{{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}}}
}

func TestRejectsAnOddNumberOfCrossings(t *testing.T) {
	const want = "Interior Point robustness failure: odd number of scanline crossings"
	defer func() {
		if got := recover(); got != want {
			t.Errorf("panic = %v, want %q", got, want)
		}
	}()
	intPt := newInteriorPointPolygon(unitSquare())
	intPt.findBestMidpoint([]float64{1, 2, 3})
}

func TestAcceptsAnEvenNumberOfCrossings(t *testing.T) {
	intPt := newInteriorPointPolygon(unitSquare())
	intPt.findBestMidpoint([]float64{1, 2, 10, 30})
	// The widest section is 10..30, so the midpoint is x = 20.
	if intPt.getWidth() != 20 {
		t.Errorf("width = %v, want 20", intPt.getWidth())
	}
	if p, ok := intPt.getInteriorPoint(); !ok || p[0] != 20 {
		t.Errorf("point = %v, %v, want x = 20", p, ok)
	}
}

func TestTreatsAnEmptyCrossingListAsAZeroAreaPolygon(t *testing.T) {
	intPt := newInteriorPointPolygon(unitSquare())
	intPt.findBestMidpoint(nil)
	if intPt.getWidth() != 0 {
		t.Errorf("width = %v, want 0", intPt.getWidth())
	}
}

func TestAveragesTwoOrdinates(t *testing.T) {
	if avg(1, 3) != 2 || avg(-4, 4) != 0 {
		t.Errorf("avg(1, 3) = %v, avg(-4, 4) = %v", avg(1, 3), avg(-4, 4))
	}
}
