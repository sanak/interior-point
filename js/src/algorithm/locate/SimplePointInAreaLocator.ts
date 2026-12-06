import type { Geometry, Polygon } from "geojson";

import type { Coordinate } from "../../GeometryAdapter.ts";
import {
  envelopeInternal,
  envelopeInternalGeometry,
  envelopeIntersectsCoordinate,
  isGeometryEmpty,
} from "../../GeometryAdapter.ts";
import { BOUNDARY, EXTERIOR, INTERIOR } from "../../geom/Location.ts";
import { locateInRing } from "../PointLocation.ts";

/**
 * Computes the location of points
 * relative to a {@link Polygonal} {@link Geometry},
 * using a simple <tt>O(n)</tt> algorithm.
 * <p>
 * The algorithm used reports
 * if a point lies in the interior, exterior,
 * or exactly on the boundary of the Geometry.
 * <p>
 * Instance methods are provided to implement
 * the interface {@link SimplePointInAreaLocator}.
 * However, they provide no performance
 * advantage over the class methods.
 * <p>
 * This algorithm is suitable for use in cases where
 * only a few points will be tested.
 *
 * @jts SimplePointInAreaLocator
 */

/**
 * Determines the {@link Location} of a point in an areal {@link Geometry}.
 * The return value is one of:
 * <ul>
 * <li>{@link Location#INTERIOR} if the point is in the geometry interior
 * <li>{@link Location#BOUNDARY} if the point lies exactly on the boundary
 * <li>{@link Location#EXTERIOR} if the point is outside the geometry
 * </ul>
 *
 * @param p the point to test
 * @param geom the areal geometry to test
 * @return the Location of the point in the geometry
 * @jts SimplePointInAreaLocator#locate(Coordinate,Geometry)
 */
export function locate(p: Coordinate, geom: Geometry): number {
  if (isGeometryEmpty(geom)) return EXTERIOR;
  /**
   * Do a fast check against the geometry envelope first
   */
  if (!envelopeIntersectsCoordinate(envelopeInternalGeometry(geom), p)) return EXTERIOR;

  return locateInGeometry(p, geom);
}

/**
 * @jts SimplePointInAreaLocator#locateInGeometry(Coordinate,Geometry)
 * @jts-deviate GeometryCollectionIterator — JTS walks a collection with a deep
 *   preorder iterator; plain recursion is equivalent because this returns on
 *   the first non-EXTERIOR answer.
 * @jts-deviate MultiPolygon — JTS reaches it through
 *   `MultiPolygon extends GeometryCollection`, which GeoJSON lacks.
 */
function locateInGeometry(p: Coordinate, geom: Geometry): number {
  if (geom.type === "Polygon") {
    return locatePointInPolygon(p, geom);
  }

  if (geom.type === "MultiPolygon") {
    for (const coordinates of geom.coordinates) {
      const loc = locatePointInPolygon(p, { type: "Polygon", coordinates });
      if (loc !== EXTERIOR) return loc;
    }
  }

  if (geom.type === "GeometryCollection") {
    for (const g2 of geom.geometries) {
      const loc = locateInGeometry(p, g2);
      if (loc !== EXTERIOR) return loc;
    }
  }
  return EXTERIOR;
}

/**
 * Determines the {@link Location} of a point in a {@link Polygon}.
 * The return value is one of:
 * <ul>
 * <li>{@link Location#INTERIOR} if the point is in the geometry interior
 * <li>{@link Location#BOUNDARY} if the point lies exactly on the boundary
 * <li>{@link Location#EXTERIOR} if the point is outside the geometry
 * </ul>
 *
 * This method is provided for backwards compatibility only.
 * Use {@link #locate(Coordinate, Geometry)} instead.
 *
 * @param p the point to test
 * @param poly the geometry to test
 * @return the Location of the point in the polygon
 *
 * @jts SimplePointInAreaLocator#locatePointInPolygon(Coordinate,Polygon)
 */
export function locatePointInPolygon(p: Coordinate, poly: Polygon): number {
  if (isGeometryEmpty(poly)) return EXTERIOR;
  const shell = poly.coordinates[0];
  const shellLoc = locatePointInRing(p, shell);
  if (shellLoc !== INTERIOR) return shellLoc;

  // now test if the point lies in or on the holes
  for (let i = 1; i < poly.coordinates.length; i++) {
    const hole = poly.coordinates[i];
    const holeLoc = locatePointInRing(p, hole);
    if (holeLoc === BOUNDARY) return BOUNDARY;
    if (holeLoc === INTERIOR) return EXTERIOR;
    // if in EXTERIOR of this hole keep checking the other ones
  }
  // If not in any hole must be inside polygon
  return INTERIOR;
}

/**
 * Determines whether a point lies in a LinearRing,
 * using the ring envelope to short-circuit if possible.
 *
 * @param p the point to test
 * @param ring a linear ring
 * @return true if the point lies inside the ring
 * @jts SimplePointInAreaLocator#locatePointInRing(Coordinate,LinearRing)
 */
function locatePointInRing(p: Coordinate, ring: Coordinate[]): number {
  // short-circuit if point is not in ring envelope
  if (!envelopeIntersectsCoordinate(envelopeInternal(ring), p)) return EXTERIOR;
  return locateInRing(p, ring);
}

// An instance-based point-in-area locator over one areal geometry. The static
// JTS `locate` is the module-level function above (factory/getter rule).
/**
 * Create an instance of a point-in-area locator,
 * using the provided areal geometry.
 *
 * @param geom the areal geometry to locate in
 * @jts SimplePointInAreaLocator#SimplePointInAreaLocator(Geometry)
 */
export class SimplePointInAreaLocator {
  private geom: Geometry;

  constructor(geom: Geometry) {
    this.geom = geom;
  }

  /**
   * Determines the {@link Location} of a point in an areal {@link Geometry}.
   * The return value is one of:
   * <ul>
   * <li>{@link Location#INTERIOR} if the point is in the geometry interior
   * <li>{@link Location#BOUNDARY} if the point lies exactly on the boundary
   * <li>{@link Location#EXTERIOR} if the point is outside the geometry
   * </ul>
   *
   * @param p the point to test
   * @return the Location of the point in the geometry
   * @jts SimplePointInAreaLocator#locate(Coordinate)
   */
  locate(p: Coordinate): number {
    return locate(p, this.geom);
  }
}
