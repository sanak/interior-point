package algorithm

import (
	"slices"
	"testing"

	"github.com/paulmach/orb"
)

// The triples JTS's own OrientationIndexFailureTest documents as defeating
// non-robust predicates.
var hard = [9][3][2]float64{
	{
		{1.4540766091864998, -7.989685402102996},
		{23.131039116367354, -7.004368924503866},
		{1.4540766091865, -7.989685402102996},
	},
	{{0.0, 100.0}, {1.0, 102.1082}, {3.0, 106.3246}},
	{
		{219.3649559090992, 140.84159161824724},
		{168.9018919682399, -5.713787599646864},
		{186.80814046338352, 46.28973405831556},
	},
	{
		{279.56857838488514, -186.3790522565901},
		{-20.43142161511487, 13.620947743409914},
		{0.0, 0.0},
	},
	{{-26.2, 188.7}, {37.0, 290.7}, {21.2, 265.2}},
	{{-5.9, 163.1}, {76.1, 250.7}, {14.6, 185.0}},
	{{-0.9575, 0.4511}, {-0.9295, 0.3291}, {-0.8945, 0.1766}},
	{{-9575.0, 4511.0}, {-9295.0, 3291.0}, {-8945.0, 1766.0}},
	{{0.0, 0.0}, {0.0, 1.0}, {1.0, 1.0}},
}

var perms = [6][3]int{
	{0, 1, 2},
	{0, 2, 1},
	{1, 0, 2},
	{1, 2, 0},
	{2, 0, 1},
	{2, 1, 0},
}

// Real JTS's CGAlgorithmsDD.orientationIndex output; regenerate if the pin moves.
// Rows 7 and 8 (JTS's testBadCCW7 and testBadCCW7_2) are exactly collinear.
var jtsExpected = []int{
	-1, 1, 1, -1, -1, 1,
	1, -1, -1, 1, 1, -1,
	-1, 1, 1, -1, -1, 1,
	1, -1, -1, 1, 1, -1,
	1, -1, -1, 1, 1, -1,
	1, -1, -1, 1, 1, -1,
	0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0,
	-1, 1, 1, -1, -1, 1,
}

func pt(p [2]float64) orb.Point {
	return orb.Point{p[0], p[1]}
}

func TestAgreesWithRealJtsOnEveryPermutation(t *testing.T) {
	var actual []int
	for _, tri := range hard {
		for _, p := range perms {
			actual = append(actual, orientationIndexCoordinate(pt(tri[p[0]]), pt(tri[p[1]]), pt(tri[p[2]])))
		}
	}
	if !slices.Equal(actual, jtsExpected) {
		t.Errorf("got %v, want %v", actual, jtsExpected)
	}
}

func TestIsAntisymmetricUnderSwappingTheFirstTwoArguments(t *testing.T) {
	for _, tri := range hard {
		forward := orientationIndexCoordinate(pt(tri[0]), pt(tri[1]), pt(tri[2]))
		reversed := orientationIndexCoordinate(pt(tri[1]), pt(tri[0]), pt(tri[2]))
		if reversed != -forward {
			t.Errorf("%v: %d vs %d", tri, forward, reversed)
		}
	}
}

func TestTakesTheSameAnswerThroughBothEntryPoints(t *testing.T) {
	for _, tri := range hard {
		got := orientationIndexDouble(tri[0][0], tri[0][1], tri[1][0], tri[1][1], tri[2][0], tri[2][1])
		want := orientationIndexCoordinate(pt(tri[0]), pt(tri[1]), pt(tri[2]))
		if got != want {
			t.Errorf("%v: %d vs %d", tri, got, want)
		}
	}
}

func TestReturnsThePlainOrientationForWellConditionedInput(t *testing.T) {
	// The Shewchuk filter answers these without reaching the DD path.
	o := orb.Point{0, 0}
	e := orb.Point{1, 0}
	if orientationIndexCoordinate(o, e, orb.Point{0, 1}) != 1 {
		t.Error("left")
	}
	if orientationIndexCoordinate(o, e, orb.Point{0, -1}) != -1 {
		t.Error("right")
	}
	if orientationIndexCoordinate(o, e, orb.Point{2, 0}) != 0 {
		t.Error("collinear")
	}
}
