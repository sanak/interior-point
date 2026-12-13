package interiorpoint_test

import (
	"fmt"

	"github.com/paulmach/orb"

	interiorpoint "github.com/sanak/interior-point/go"
)

func ExampleInteriorPoint() {
	square := orb.Polygon{{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}}}
	p, ok := interiorpoint.InteriorPoint(square)
	fmt.Println(p, ok)
	// Output: [5 5] true
}

func ExampleVerifyInteriorPoint() {
	square := orb.Polygon{{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}}}
	p, ok := interiorpoint.InteriorPoint(square)

	// Pass nil when the producer returned false; &p would verify the zero point.
	var pp *orb.Point
	if ok {
		pp = &p
	}
	fmt.Println(interiorpoint.VerifyInteriorPoint(pp, square))

	// An empty geometry has no point, so nil is passed and the result is unverifiable.
	empty := orb.Polygon{}
	q, ok := interiorpoint.InteriorPoint(empty)
	var qp *orb.Point
	if ok {
		qp = &q
	}
	fmt.Println(interiorpoint.VerifyInteriorPoint(qp, empty))
	// Output:
	// interior
	// unverifiable
}

func ExampleCentroidFirstInteriorPoint() {
	square := orb.Polygon{{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}}}
	p, ok := interiorpoint.CentroidFirstInteriorPoint(square)
	fmt.Println(p, ok)
	// Output: [5 5] true
}
