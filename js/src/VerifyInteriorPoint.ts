/**
 * Output verification for `interiorPoint`: reports where a computed point sits
 * relative to the geometry it was computed from.
 *
 * Areal geometries go through the point-in-polygon locator, a code path
 * independent of the scanline. Dimensions 0 and 1 have no interior, so the point
 * must equal one of their coordinates instead.
 *
 * This is not OGC geometry validity; neither property implies the other.
 */
import type { Geometry } from "geojson";

import type { Coordinate } from "./GeometryAdapter.ts";
import { coordinatesAtDimension } from "./GeometryAdapter.ts";
import { dimensionNonEmpty } from "./algorithm/InteriorPoint.ts";
import { locate } from "./algorithm/locate/SimplePointInAreaLocator.ts";
import { BOUNDARY, INTERIOR } from "./geom/Location.ts";

/**
 * Where a computed point sits relative to the geometry it came from.
 *
 * `Interior` and `OnGeometry` are both passes; a boundary point is the
 * algorithm's fallback when no exact interior point can be calculated.
 * `Unverifiable` is the absence of an answer, so `OffGeometry` alone is a failure.
 * The string values are what the CLI prints.
 *
 * @jts-adapter Verification
 */
export enum Verification {
  Interior = "interior",
  OnGeometry = "on-geometry",
  OffGeometry = "off-geometry",
  Unverifiable = "unverifiable",
}

/**
 * Checks a computed interior point against the geometry it came from.
 *
 * A null on either side, or a point whose x or y is not finite, is
 * `Unverifiable`. Dispatch is on `dimensionNonEmpty`,
 * as in `interiorPoint`, not on `dimension`: they differ when a collection holds
 * an empty element of higher dimension.
 *
 * @param point the point to check, or null
 * @param geometry the geometry the point was computed from, or null
 * @return where the point sits relative to the geometry
 * @jts-adapter verifyInteriorPoint
 */
export function verifyInteriorPoint(point: Coordinate | null, geometry: Geometry | null): Verification {
  if (point === null || geometry === null) return Verification.Unverifiable;
  // A non-finite point is no location, so any locator answer for it would be noise.
  if (!Number.isFinite(point[0]) || !Number.isFinite(point[1])) return Verification.Unverifiable;

  const dim = dimensionNonEmpty(geometry);
  // Every element is empty.
  if (dim < 0) return Verification.Unverifiable;

  if (dim === 2) {
    const location = locate(point, geometry);
    if (location === INTERIOR) return Verification.Interior;
    if (location === BOUNDARY) return Verification.OnGeometry;
    return Verification.OffGeometry;
  }

  // Exact per-ordinate comparison: the returned point is a fresh array, so
  // identity never holds.
  for (const coordinate of coordinatesAtDimension(geometry, dim)) {
    if (coordinate.length === point.length && coordinate.every((ordinate, i) => ordinate === point[i])) {
      return Verification.OnGeometry;
    }
  }
  return Verification.OffGeometry;
}
