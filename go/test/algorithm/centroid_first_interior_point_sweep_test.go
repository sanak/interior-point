// Sweeps every upstream fixture through CentroidFirstInteriorPoint and asserts two things per
// geometry: the result verifies, and its verification outcome is the same as the outcome of the
// point InteriorPoint would have returned.
//
// The last of those is the real invariant. Swapping the function changes which point comes back
// for 199 of these geometries and changes the verdict on none of them.
//
// This reaches the library through its public API alone.
package algorithmtest

import (
	"fmt"
	"strings"
	"testing"

	"github.com/paulmach/orb"

	interiorpoint "github.com/sanak/interior-point/go"
	"github.com/sanak/interior-point/go/test/utils"
)

// How one fixture came out: how many geometries were swept, and how many of them the centroid
// branch answered differently from InteriorPoint.
type sweep struct {
	swept, differs int
}

// Asserts one geometry and folds it into the running counts. Returns a failure line instead of
// failing, so one run reports every bad geometry at once.
func sweepOne(label string, g orb.Geometry, counts *sweep) string {
	counts.swept++
	result, rok := interiorpoint.CentroidFirstInteriorPoint(g)
	plain, pok := interiorpoint.InteriorPoint(g)
	if result != plain || rok != pok {
		counts.differs++
	}
	if !rok {
		// An empty input, where both functions answer false. Nothing to verify.
		if pok {
			return label + ": empty where InteriorPoint was not"
		}
		return ""
	}
	verification := interiorpoint.VerifyInteriorPoint(&result, g)
	if verification == interiorpoint.OffGeometry {
		return fmt.Sprintf("%s: result is %v", label, verification)
	}
	var plainPoint *orb.Point
	if pok {
		plainPoint = &plain
	}
	plainVerification := interiorpoint.VerifyInteriorPoint(plainPoint, g)
	if verification != plainVerification {
		return fmt.Sprintf("%s: result is %v where the algorithm's own point is %v",
			label, verification, plainVerification)
	}
	return ""
}

func reportSweep(t *testing.T, failures []string, label string) {
	t.Helper()
	if len(failures) != 0 {
		t.Errorf("%d geometries in %s failed:\n%s", len(failures), label, strings.Join(failures, "\n"))
	}
}

func sweepCentroidFirstXML(t *testing.T, path, op string, expectedCases int, expected sweep) {
	t.Helper()
	cases := utils.ParseXMLTestCases(path, op)
	if len(cases) != expectedCases {
		t.Fatalf("%s: unexpected case count %d", path, len(cases))
	}
	var counts sweep
	var failures []string
	for _, tc := range cases {
		if tc.Input == nil {
			continue
		}
		if f := sweepOne(tc.Desc, tc.Input, &counts); f != "" {
			failures = append(failures, f)
		}
	}
	reportSweep(t, failures, path)
	if counts != expected {
		t.Errorf("%s: unexpected branch counts %+v, want %+v", path, counts, expected)
	}
}

// Not every fixture case carries an input the parser can build, which is why swept is below the
// case count for both XML files.
func TestSweepsEveryInteriorPointFixtureCase(t *testing.T) {
	sweepCentroidFirstXML(t, interiorPointFixture, "getInteriorPoint", 24, sweep{swept: 21, differs: 3})
}

func TestSweepsEveryCentroidFixtureCase(t *testing.T) {
	sweepCentroidFirstXML(t, centroidFixture, "getCentroid", 38, sweep{swept: 36, differs: 2})
}

func TestSweepsEveryWorldGeometry(t *testing.T) {
	var counts sweep
	var failures []string
	for i, w := range readWorld(t) {
		if f := sweepOne(fmt.Sprintf("geometry %d", i+1), utils.ReadWKT(w), &counts); f != "" {
			failures = append(failures, f)
		}
	}
	reportSweep(t, failures, "world.wkt")
	// Every one of the 244 is areal, so none is skipped, and the centroid is accepted often
	// enough that the fallback fires for only 50 of them.
	if counts != (sweep{swept: 244, differs: 194}) {
		t.Errorf("unexpected counts %+v", counts)
	}
}
