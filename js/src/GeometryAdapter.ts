// The one `Position` import in `js/src`: it defines the `Coordinate` alias.
// eslint-disable-next-line no-restricted-imports
import type { Geometry, Position } from "geojson";

/**
 * The adapter between JTS's geometry model and GeoJSON. Every geometry-model
 * helper the ported algorithms need lives here and nowhere else.
 */

/**
 * JTS's `Coordinate`; GeoJSON calls it `Position`.
 *
 * @jts-adapter Coordinate
 */
export type Coordinate = Position;

/**
 * JTS's `Envelope`, reduced to what the ported algorithms read. GeoJSON has no
 * named record for it, so it keeps the JTS name.
 *
 * @jts-adapter Envelope
 */
export interface Envelope {
  minX: number;
  minY: number;
  maxX: number;
  maxY: number;
}

/**
 * Computes a ring's envelope in a single pass. JTS caches this on the
 * `LinearRing`; a GeoJSON ring cannot, so callers share the result instead.
 *
 * @jts-adapter LinearRing.getEnvelopeInternal()
 */
export function envelopeInternal(ring: Coordinate[]): Envelope {
  let minX = Infinity;
  let minY = Infinity;
  let maxX = -Infinity;
  let maxY = -Infinity;
  // Indexed loop: destructuring each Position allocates on this hot path.
  for (let i = 0; i < ring.length; i++) {
    const x = ring[i][0];
    const y = ring[i][1];
    if (x < minX) minX = x;
    if (x > maxX) maxX = x;
    if (y < minY) minY = y;
    if (y > maxY) maxY = y;
  }
  return { minX, minY, maxX, maxY };
}

/**
 * Widens `a` to cover `b`. A private helper of `envelopeInternalGeometry`.
 */
function union(a: Envelope, b: Envelope): Envelope {
  return {
    minX: Math.min(a.minX, b.minX),
    minY: Math.min(a.minY, b.minY),
    maxX: Math.max(a.maxX, b.maxX),
    maxY: Math.max(a.maxY, b.maxY),
  };
}

/**
 * A whole geometry's envelope; `envelopeInternal` is the ring form, split out
 * because GeoJSON has no type spanning rings and geometries.
 *
 * A polygon's envelope is its shell's, since holes cannot widen it. An empty
 * geometry yields reversed bounds, which intersect nothing, as in JTS.
 *
 * @jts-adapter Geometry.getEnvelopeInternal()
 */
export function envelopeInternalGeometry(geometry: Geometry): Envelope {
  switch (geometry.type) {
    case "Point":
      return envelopeInternal([geometry.coordinates]);
    case "MultiPoint":
    case "LineString":
      return envelopeInternal(geometry.coordinates);
    case "MultiLineString":
      return geometry.coordinates.map((line) => envelopeInternal(line)).reduce(union, envelopeInternal([]));
    case "Polygon":
      return envelopeInternal(geometry.coordinates[0] ?? []);
    case "MultiPolygon":
      return geometry.coordinates.map((poly) => envelopeInternal(poly[0] ?? [])).reduce(union, envelopeInternal([]));
    case "GeometryCollection":
      return geometry.geometries.map(envelopeInternalGeometry).reduce(union, envelopeInternal([]));
  }
}

/**
 * Tests whether an envelope contains a point, boundary included.
 *
 * Written as a test for being outside, as in JTS, so a NaN ordinate does not by
 * itself put the point outside.
 *
 * @jts-adapter Envelope.intersects(Coordinate)
 */
export function envelopeIntersectsCoordinate(env: Envelope, p: Coordinate): boolean {
  // Envelope.isNull(): the empty envelope runs from +Infinity down to -Infinity.
  if (env.maxX < env.minX) return false;
  return !(p[0] > env.maxX || p[0] < env.minX || p[1] > env.maxY || p[1] < env.minY);
}

/**
 * @jts-adapter Geometry.isEmpty()
 */
export function isGeometryEmpty(geometry: Geometry): boolean {
  switch (geometry.type) {
    case "Point":
      return geometry.coordinates.length === 0;
    case "LineString":
      return geometry.coordinates.length === 0;
    case "MultiPoint":
    case "MultiLineString":
      return geometry.coordinates.every((member) => member.length === 0);
    case "Polygon":
      return geometry.coordinates.length === 0 || geometry.coordinates[0].length === 0;
    case "MultiPolygon":
      return geometry.coordinates.every((rings) => rings.length === 0 || rings[0].length === 0);
    case "GeometryCollection":
      return geometry.geometries.length === 0 || geometry.geometries.every(isGeometryEmpty);
  }
}

/**
 * The topological dimension of a geometry: 0 for puntal, 1 for lineal, 2 for
 * areal. A GeometryCollection takes the highest dimension among its members.
 * Unlike `InteriorPoint.dimensionNonEmpty`, empty elements are not skipped.
 *
 * @jts-adapter Geometry.getDimension()
 */
export function dimension(geometry: Geometry): number {
  switch (geometry.type) {
    case "Point":
    case "MultiPoint":
      return 0;
    case "LineString":
    case "MultiLineString":
      return 1;
    case "Polygon":
    case "MultiPolygon":
      return 2;
    case "GeometryCollection": {
      let maxDim = -1;
      for (const g of geometry.geometries) {
        const d = dimension(g);
        if (d > maxDim) maxDim = d;
      }
      return maxDim;
    }
  }
}

/**
 * The coordinates of every non-empty element whose own `dimension` equals `dim`,
 * in traversal order, descending through a `GeometryCollection`.
 *
 * `dim` is a parameter because computing `dimensionNonEmpty` here would create
 * an import cycle.
 *
 * @jts-adapter Geometry.getCoordinates()
 */
export function coordinatesAtDimension(geometry: Geometry, dim: number): Coordinate[] {
  if (geometry.type === "GeometryCollection") {
    const found: Coordinate[] = [];
    for (const g of geometry.geometries) {
      for (const coordinate of coordinatesAtDimension(g, dim)) found.push(coordinate);
    }
    return found;
  }
  if (isGeometryEmpty(geometry) || dimension(geometry) !== dim) return [];
  switch (geometry.type) {
    case "Point":
      return [geometry.coordinates];
    case "MultiPoint":
    case "LineString":
      return geometry.coordinates;
    case "MultiLineString":
    case "Polygon":
      return geometry.coordinates.flat();
    case "MultiPolygon":
      return geometry.coordinates.flat(2);
  }
}

/**
 * @jts-adapter Coordinate.distance(Coordinate)
 */
export function distance(a: Coordinate, b: Coordinate): number {
  const dx = a[0] - b[0];
  const dy = a[1] - b[1];
  return Math.sqrt(dx * dx + dy * dy);
}
