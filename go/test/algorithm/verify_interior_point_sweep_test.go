// Sweeps every upstream fixture through InteriorPoint and asserts that each computed point
// verifies against the geometry it came from.
//
// This reaches the library through its public API alone: InteriorPoint, VerifyInteriorPoint and
// Verification.
package algorithmtest

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/paulmach/orb"

	interiorpoint "github.com/sanak/interior-point/go"
	"github.com/sanak/interior-point/go/test/utils"
)

const (
	interiorPointFixture = "../../../upstream/jts/resources/testxml/general/TestInteriorPoint.xml"
	worldFixture         = "../../../upstream/jts/resources/testdata/world.wkt"
)

// Returns a failure line when the point does not verify. An absent point is an empty input and
// is not a failure.
//
// @jts InteriorPointTest#checkInteriorPoint(Geometry)
// @jts-deviate predicate — JTS asserts `g.contains(ip)`; this asserts the
//
//	outcome is not `OffGeometry`, because `contains` is false for
//	`LINESTRING (0 0, 10 10)`: its interior point is the endpoint, i.e. the
//	line's boundary.
func verifyFailure(label string, g orb.Geometry) string {
	p, ok := interiorpoint.InteriorPoint(g)
	if !ok {
		return ""
	}
	v := interiorpoint.VerifyInteriorPoint(&p, g)
	if v != interiorpoint.OffGeometry {
		return ""
	}
	return fmt.Sprintf("%s: interior point (%v, %v) is %v", label, p[0], p[1], v)
}

func sweepVerifyXML(t *testing.T, path, op string, expectedCases int) {
	t.Helper()
	cases := utils.ParseXMLTestCases(path, op)
	if len(cases) != expectedCases {
		t.Fatalf("%s: unexpected case count %d", path, len(cases))
	}
	var failures []string
	for _, tc := range cases {
		if tc.Input == nil {
			continue
		}
		if f := verifyFailure(tc.Desc, tc.Input); f != "" {
			failures = append(failures, f)
		}
	}
	if len(failures) != 0 {
		t.Errorf("%d of %d cases in %s did not verify:\n%s", len(failures), len(cases), path, strings.Join(failures, "\n"))
	}
}

func TestVerifiesEveryInteriorPointFixtureCase(t *testing.T) {
	sweepVerifyXML(t, interiorPointFixture, "getInteriorPoint", 24)
}

func TestVerifiesEveryCentroidFixtureCase(t *testing.T) {
	sweepVerifyXML(t, centroidFixture, "getCentroid", 38)
}

func readWorld(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(worldFixture)
	if err != nil {
		t.Fatalf("Failed to read world.wkt: %v", err)
	}
	wkts := splitWKTGeometries(string(data))
	if len(wkts) != 244 {
		t.Fatalf("unexpected world.wkt geometry count %d", len(wkts))
	}
	return wkts
}

func TestVerifiesEveryWorldGeometry(t *testing.T) {
	var failures []string
	wkts := readWorld(t)
	for i, w := range wkts {
		if f := verifyFailure(fmt.Sprintf("geometry %d", i+1), utils.ReadWKT(w)); f != "" {
			failures = append(failures, f)
		}
	}
	if len(failures) != 0 {
		t.Errorf("%d of %d world.wkt geometries did not verify:\n%s", len(failures), len(wkts), strings.Join(failures, "\n"))
	}
}

// The sweeps above skip what they cannot verify: an XML case whose input is absent is dropped,
// and an empty input has no point to verify. None of their case-count assertions catches a
// regression that made InteriorPoint return false for every geometry.
//
// This test tallies every one of the 306 fixture entries instead, an XML case with no input
// counting as Unverifiable, and every world.wkt string required to parse (utils.ReadWKT panics
// otherwise), so a regression of that shape moves the tally instead of passing silently.
func TestTalliesEveryOutcomeAcrossAll306FixtureGeometries(t *testing.T) {
	var all []orb.Geometry
	for _, c := range utils.ParseXMLTestCases(interiorPointFixture, "getInteriorPoint") {
		all = append(all, c.Input)
	}
	for _, c := range utils.ParseXMLTestCases(centroidFixture, "getCentroid") {
		all = append(all, c.Input)
	}
	for _, w := range readWorld(t) {
		all = append(all, utils.ReadWKT(w))
	}
	if len(all) != 306 {
		t.Fatalf("unexpected total fixture geometry count %d", len(all))
	}

	var tally [4]int
	for _, g := range all {
		var point *orb.Point
		if g != nil {
			if p, ok := interiorpoint.InteriorPoint(g); ok {
				point = &p
			}
		}
		tally[interiorpoint.VerifyInteriorPoint(point, g)]++
	}
	if tally != [4]int{260, 39, 0, 7} {
		t.Errorf("outcome tally (interior, on-geometry, off-geometry, unverifiable) = %v", tally)
	}
}
