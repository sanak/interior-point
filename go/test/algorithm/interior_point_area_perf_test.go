// Performance benchmark for InteriorPoint (SineStar polygons).
// Port of JTS InteriorPointAreaPerfTest.java.
//
// Run with: pnpm bench:go (or cd go && go test -run '^$' -bench . ./test/...)
//
// @jts-adapter InteriorPointAreaPerfTest — JTS's perf harness is not vendored,
//
//	so this stands in for it; testing.B replaces its timing loop.
package algorithmtest

import (
	"strconv"
	"testing"

	interiorpoint "github.com/sanak/interior-point/go"
	"github.com/sanak/interior-point/go/test/utils"
)

// JTS InteriorPointAreaPerfTest parameters
const (
	orgX     = 100.0
	orgY     = 100.0
	size     = 100.0
	nArms    = 20
	armRatio = 0.3
)

func BenchmarkInteriorPoint(b *testing.B) {
	sizes := []int{10, 100, 1_000, 10_000, 100_000}

	for _, nPts := range sizes {
		star := utils.CreateSineStar(orgX, orgY, size, nPts, nArms, armRatio)
		scale := float64(nPts) / size
		geom := utils.ReducePrecision(star, scale)

		b.Run(strconv.Itoa(nPts), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				interiorpoint.InteriorPoint(geom)
			}
		})
	}
}
