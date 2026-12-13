package utils

import (
	"math"

	"github.com/paulmach/orb"
)

// CreateSineStar generates a SineStar polygon (port of JTS SineStarFactory.createSineStar).
//
// Creates a polygon shaped like a star with sinusoidal arms.
func CreateSineStar(centreX, centreY, size float64, nPts, nArms int, armRatio float64) orb.Polygon {
	radius := size / 2.0
	clampedRatio := math.Min(math.Max(armRatio, 0.0), 1.0)
	armMaxLen := clampedRatio * radius
	insideRadius := (1.0 - clampedRatio) * radius

	ring := make(orb.Ring, 0, nPts+1)
	for i := 0; i < nPts; i++ {
		ptArcFrac := (float64(i) / float64(nPts)) * float64(nArms)
		armAngFrac := ptArcFrac - math.Floor(ptArcFrac)
		armAng := 2.0 * math.Pi * armAngFrac
		armLenFrac := (math.Cos(armAng) + 1.0) / 2.0
		curveRadius := insideRadius + float64(armMaxLen*armLenFrac)

		ang := float64(i) * (2.0 * math.Pi / float64(nPts))
		x := float64(curveRadius*math.Cos(ang)) + centreX
		y := float64(curveRadius*math.Sin(ang)) + centreY
		ring = append(ring, orb.Point{x, y})
	}
	// Close the ring
	ring = append(ring, ring[0])

	return orb.Polygon{ring}
}

// ReducePrecision reduces coordinate precision (port of JTS GeometryPrecisionReducer).
// Rounds each coordinate to: round(coord * scale) / scale
func ReducePrecision(poly orb.Polygon, scale float64) orb.Polygon {
	reduce := func(ring orb.Ring) orb.Ring {
		out := make(orb.Ring, len(ring))
		for i, c := range ring {
			out[i] = orb.Point{math.Round(c[0]*scale) / scale, math.Round(c[1]*scale) / scale}
		}
		return out
	}
	out := make(orb.Polygon, len(poly))
	for i, ring := range poly {
		out[i] = reduce(ring)
	}
	return out
}
