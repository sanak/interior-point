/**
 * A centroid-first variant of `interiorPoint`. For an areal geometry it returns
 * the centroid when the centroid lies strictly inside (INTERIOR, not BOUNDARY),
 * and otherwise exactly what `interiorPoint` returns. Dimensions 0 and 1 are
 * handed straight to `interiorPoint`.
 *
 * The centroid is preferred because it is a purely arithmetic function of the
 * input, while the scanline result depends on the scan line chosen.
 */
import type { Geometry } from "geojson";

import type { Coordinate } from "./GeometryAdapter.ts";
import { isGeometryEmpty } from "./GeometryAdapter.ts";
import { getCentroid } from "./algorithm/Centroid.ts";
import { dimensionNonEmpty, interiorPoint } from "./algorithm/InteriorPoint.ts";
import { locate } from "./algorithm/locate/SimplePointInAreaLocator.ts";
import { INTERIOR } from "./geom/Location.ts";

/**
 * Computes a representative point of a geometry, preferring its centroid.
 *
 * Same signature as `interiorPoint`. Which branch produced the point is not
 * reported. Below dimension 2 no centroid is computed, since the locator answers
 * EXTERIOR for every point against a puntal or lineal geometry.
 *
 * @param geom a geometry in which to find a representative point
 * @return the centroid when it lies inside `geom`, otherwise `interiorPoint(geom)`,
 *   or `null` if the input is empty
 * @jts-adapter centroidFirstInteriorPoint
 */
export function centroidFirstInteriorPoint(geom: Geometry | null): Coordinate | null {
  if (geom === null) return null;
  if (isGeometryEmpty(geom)) return null;

  const dim = dimensionNonEmpty(geom);
  if (dim !== 2) return interiorPoint(geom);

  const cent = getCentroid(geom);
  if (cent !== null && locate(cent, geom) === INTERIOR) return cent;
  return interiorPoint(geom);
}
