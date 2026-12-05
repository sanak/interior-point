import type { Geometry } from "geojson";

import type { Coordinate } from "../GeometryAdapter.ts";
import { dimension, isGeometryEmpty } from "../GeometryAdapter.ts";
import { interiorPointArea } from "./InteriorPointArea.ts";
import { interiorPointLine } from "./InteriorPointLine.ts";
import { interiorPointPoint } from "./InteriorPointPoint.ts";

/**
 * Computes a location of an interior point in a {@link Geometry}.
 * Handles all geometry types.
 *
 * @param geom a geometry in which to find an interior point
 * @return the location of an interior point, or <code>null</code> if the input is empty
 * @jts InteriorPoint#getInteriorPoint(Geometry)
 * @jts-deviate module-level name (avoids colliding with the other modules' factories); also accepts `null`.
 */
export function interiorPoint(geom: Geometry | null): Coordinate | null {
  if (geom === null) return null;
  if (isGeometryEmpty(geom)) return null;

  let interiorPt: Coordinate | null = null;
  const dim = dimensionNonEmpty(geom);
  // this should not happen, but just in case...
  if (dim < 0) {
    return null;
  }
  if (dim === 0) {
    interiorPt = interiorPointPoint(geom);
  } else if (dim === 1) {
    interiorPt = interiorPointLine(geom);
  } else {
    interiorPt = interiorPointArea(geom);
  }
  return interiorPt;
}

/** @jts InteriorPoint#dimensionNonEmpty(Geometry) */
export function dimensionNonEmpty(geom: Geometry): number {
  return dimensionNonEmptyFilter(geom);
}

/**
 * @jts InteriorPoint.DimensionNonEmptyFilter#filter(Geometry)
 * @jts InteriorPoint.DimensionNonEmptyFilter#getDimension()
 * @jts-deviate no GeometryFilter in the adapted model, so the filter is a recursive traversal (structure rule).
 */
function dimensionNonEmptyFilter(elem: Geometry): number {
  let dim = -1;
  if (elem.type === "GeometryCollection") {
    for (const g of elem.geometries) {
      const elemDim = dimensionNonEmptyFilter(g);
      if (elemDim > dim) dim = elemDim;
    }
    return dim;
  }
  if (!isGeometryEmpty(elem)) {
    const elemDim = dimension(elem);
    if (elemDim > dim) dim = elemDim;
  }
  return dim;
}
