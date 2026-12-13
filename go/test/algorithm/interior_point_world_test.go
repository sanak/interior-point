// Comprehensive test using JTS world.wkt data.
//
// Verifies that for every geometry in world.wkt, the computed interior
// point lies within the original geometry. This mirrors JTS
// InteriorPointTest.testAll().
package algorithmtest

import (
	"fmt"
	"os"
	"strings"
	"testing"

	interiorpoint "github.com/sanak/interior-point/go"
	"github.com/sanak/interior-point/go/internal/algorithm/locate"
	"github.com/sanak/interior-point/go/internal/geom"
	"github.com/sanak/interior-point/go/test/utils"
)

// Splits a multi-line WKT file into individual WKT strings.
// Each geometry starts with a keyword like POLYGON, MULTIPOLYGON, etc.
func splitWKTGeometries(data string) []string {
	var geometries []string
	var current string

	for _, line := range strings.Split(data, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// Check if this line starts a new geometry
		startsNew := false
		for _, kw := range []string{
			"POINT", "LINESTRING", "POLYGON", "MULTIPOINT", "MULTILINESTRING", "MULTIPOLYGON", "GEOMETRYCOLLECTION",
		} {
			if strings.HasPrefix(trimmed, kw) {
				startsNew = true
				break
			}
		}

		if startsNew && current != "" {
			geometries = append(geometries, strings.TrimSpace(current))
			current = ""
		}

		if current != "" {
			current += " "
		}
		current += trimmed
	}

	if strings.TrimSpace(current) != "" {
		geometries = append(geometries, strings.TrimSpace(current))
	}
	return geometries
}

// @jts InteriorPointTest#testAll()
func TestWorldWKTInteriorPoints(t *testing.T) {
	data, err := os.ReadFile("../../../upstream/jts/resources/testdata/world.wkt")
	if err != nil {
		t.Fatalf("Failed to read world.wkt: %v", err)
	}

	wktStrings := splitWKTGeometries(string(data))

	count := 0
	var failures []string

	for i, wktStr := range wktStrings {
		g := utils.ReadWKT(wktStr)

		coord, ok := interiorpoint.InteriorPoint(g)
		if !ok {
			failures = append(failures, fmt.Sprintf("Geometry %d: no interior point", i+1))
		} else if locate.Locate(coord, g) != geom.INTERIOR {
			failures = append(failures, fmt.Sprintf(
				"Geometry %d: interior point (%v, %v) not contained in geometry", i+1, coord[0], coord[1]))
		}

		count++
	}

	if len(failures) != 0 {
		t.Errorf("Interior point containment failures (%d of %d geometries):\n%s",
			len(failures), count, strings.Join(failures, "\n"))
	}

	// Sanity check: world.wkt holds exactly 244 geometries
	if count != 244 {
		t.Errorf("Expected 244 geometries in world.wkt, got %d", count)
	}
}
