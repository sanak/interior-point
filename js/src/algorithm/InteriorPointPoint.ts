import type { Geometry } from "geojson";

import { getCentroid } from "./Centroid.ts";
import type { Coordinate } from "../GeometryAdapter.ts";
import { distance, isGeometryEmpty } from "../GeometryAdapter.ts";

/**
 * Computes a point in the interior of an point geometry.
 * <h2>Algorithm</h2>
 * Find a point which is closest to the centroid of the geometry.
 *
 * @jts InteriorPointPoint
 */
export class InteriorPointPoint {
  private centroid: Coordinate | null;
  private minDistance = Number.MAX_VALUE;
  private interiorPoint: Coordinate | null = null;

  /** @jts InteriorPointPoint#InteriorPointPoint(Geometry) */
  constructor(g: Geometry) {
    this.centroid = getCentroid(g);
    this.addGeometry(g);
  }

  /**
   * Tests the point(s) defined by a Geometry for the best inside point.
   * If a Geometry is not of dimension 0 it is not tested.
   *
   * @param geom the geometry to add
   * @jts InteriorPointPoint#add(Geometry)
   */
  private addGeometry(geom: Geometry): void {
    if (isGeometryEmpty(geom)) return;

    switch (geom.type) {
      case "Point":
        this.addCoordinate(geom.coordinates);
        break;
      // GeoJSON's MultiPoint is not a GeometryCollection, so it is expanded here.
      case "MultiPoint":
        for (const c of geom.coordinates) {
          // JTS's per-child `isEmpty()` guard.
          if (c.length === 0) continue;
          this.addCoordinate(c);
        }
        break;
      case "GeometryCollection":
        for (const g of geom.geometries) this.addGeometry(g);
        break;
      default:
        break;
    }
  }

  /** @jts InteriorPointPoint#add(Coordinate) */
  private addCoordinate(point: Coordinate): void {
    // `centroid` is null only for an empty input, which never reaches here.
    const dist = distance(point, this.centroid as Coordinate);
    if (dist < this.minDistance) {
      this.interiorPoint = [...point];
      this.minDistance = dist;
    }
  }

  /**
   * Gets the computed interior point.
   *
   * @return the computed interior point, or null if the input geometry is empty
   * @jts InteriorPointPoint#getInteriorPoint()
   */
  getInteriorPoint(): Coordinate | null {
    return this.interiorPoint;
  }
}

/**
 * Computes an interior point for the puntal components of a Geometry.
 *
 * @param geom the geometry to compute
 * @return the computed interior point, or null if the geometry has no puntal components
 * @jts InteriorPointPoint#getInteriorPoint(Geometry)
 * @jts-deviate module-level name (avoids colliding with the other modules' factories).
 */
export function interiorPointPoint(geom: Geometry): Coordinate | null {
  const intPt = new InteriorPointPoint(geom);
  return intPt.getInteriorPoint();
}
