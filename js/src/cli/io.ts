/**
 * The format boundary of the interior-point CLI. The input half turns an
 * `--input` argument (WKT literal, GeoJSON literal, or file path — stdin when
 * absent) into an `Input` of records; the output half turns the computed
 * points back into bytes.
 *
 * @jts-adapter JTSOpCmd — jtsop (org.locationtech.jtstest.cmd.JTSOpCmd) is the
 *   prior art; the code is original, nothing is ported.
 */
import { existsSync, readFileSync, writeFileSync } from "node:fs";
import { geoJSONToWkt, wktToGeoJSON } from "betterknown";
import type { Geometry } from "geojson";
import type { OutputFormat } from "./args.ts";
import type { Coordinate } from "../GeometryAdapter.ts";

/** Which envelope the input arrived in; GeoJSON output preserves it. */
export type InputKind = "geometry" | "feature" | "featureCollection";

export interface InputRecord {
  /** GeoJSON permits `Feature.geometry === null`. */
  geometry: Geometry | null;
  /** `properties`, `id`, and foreign members; `null` when kind is "geometry". */
  meta: Record<string, unknown> | null;
}

export interface Input {
  kind: InputKind;
  records: InputRecord[];
}

/** Structurally invalid input: bad JSON, or a `type` this CLI cannot compute on. */
export class InputError extends Error {}

/** How deeply each type nests its positions in `coordinates`. */
const POSITION_DEPTH = new Map([
  ["Point", 0],
  ["MultiPoint", 1],
  ["LineString", 1],
  ["MultiLineString", 2],
  ["Polygon", 2],
  ["MultiPolygon", 3],
]);

/**
 * A leading `{` marks a GeoJSON literal, an existing path marks a file, and
 * anything else is a WKT literal. A file's contents are classified by the same
 * rule.
 */
export function readInput(inputArg: string | undefined, readStdin: () => string): Input {
  return parseInput(resolveText(inputArg, readStdin));
}

function resolveText(inputArg: string | undefined, readStdin: () => string): string {
  if (inputArg === undefined) {
    return readStdin();
  }
  if (inputArg.trimStart().startsWith("{")) {
    return inputArg;
  }
  if (existsSync(inputArg)) {
    return readFileSync(inputArg, "utf-8");
  }
  return inputArg;
}

function parseInput(text: string): Input {
  const trimmed = text.trim();
  if (trimmed.startsWith("{")) {
    return parseGeoJson(trimmed);
  }
  // Whitespace is folded because betterknown rejects a raw newline inside a
  // coordinate list, and a WKT file may wrap its coordinates across lines.
  const geometry = wktToGeoJSON(trimmed.replace(/\s+/g, " "));
  return {
    kind: "geometry",
    records: [{ geometry: geometry === null ? null : checkGeometry(geometry, isWktOrdinate), meta: null }],
  };
}

function parseGeoJson(text: string): Input {
  let parsed: unknown;
  try {
    parsed = JSON.parse(text);
  } catch (e) {
    throw new InputError(`Invalid JSON: ${e instanceof Error ? e.message : String(e)}`);
  }
  const type = typeMember(parsed);
  if (type === "FeatureCollection") {
    const features = (parsed as { features?: unknown }).features;
    if (!Array.isArray(features)) {
      throw new InputError("FeatureCollection has no features array");
    }
    return { kind: "featureCollection", records: features.map(featureRecord) };
  }
  if (type === "Feature") {
    return { kind: "feature", records: [featureRecord(parsed)] };
  }
  return { kind: "geometry", records: [{ geometry: checkGeometry(parsed, Number.isFinite), meta: null }] };
}

/**
 * Rejects what the Rust CLI's readers reject, and reshapes polygons the way
 * geo-types' `Polygon::new` does: an open ring is closed, and a polygon whose
 * shell is empty is empty. Empty holes and empty members, which geo-types keeps
 * and the computation skips, are dropped here, because the TypeScript library
 * throws on them.
 */
function checkGeometry(value: unknown, isOrdinate: (n: number) => boolean): Geometry {
  const type = typeMember(value);
  if (type === "GeometryCollection") {
    const geometries = (value as { geometries?: unknown }).geometries;
    if (!Array.isArray(geometries)) {
      throw new InputError("GeometryCollection has no geometries array");
    }
    return { type, geometries: geometries.map((geometry) => checkGeometry(geometry, isOrdinate)) };
  }
  const depth = typeof type === "string" ? POSITION_DEPTH.get(type) : undefined;
  if (depth === undefined) {
    throw new InputError(`Unsupported GeoJSON type '${String(type)}'`);
  }
  const coordinates = checkCoordinates((value as { coordinates?: unknown }).coordinates, depth, isOrdinate);
  if (type === "Polygon") {
    return { type, coordinates: closePolygon(coordinates as Coordinate[][]) };
  }
  if (type === "MultiPolygon") {
    const polygons = (coordinates as Coordinate[][][]).map(closePolygon);
    return { type, coordinates: polygons.filter((polygon) => polygon.length > 0) };
  }
  return { type, coordinates } as Geometry;
}

function checkCoordinates(value: unknown, depth: number, isOrdinate: (n: number) => boolean): unknown[] {
  if (!Array.isArray(value)) {
    throw new InputError(`Expected an array of coordinates, but got ${JSON.stringify(value) ?? "nothing"}`);
  }
  if (depth > 0) {
    return value.map((item) => checkCoordinates(item, depth - 1, isOrdinate));
  }
  if (value.length < 2) {
    throw new InputError(`A position must contain two or more elements, but got \`${value.length}\``);
  }
  for (const element of value) {
    if (typeof element !== "number" || !isOrdinate(element)) {
      throw new InputError(`Expected a number in a position, but got ${String(element)}`);
    }
  }
  return value;
}

/**
 * betterknown reads a word such as `a` or `Infinity` as NaN, which Rust's wkt
 * rejects; both read a literal too large for a double as infinity. serde_json
 * rejects that literal in JSON, hence `Number.isFinite` there.
 */
function isWktOrdinate(n: number): boolean {
  return !Number.isNaN(n);
}

function closePolygon(rings: Coordinate[][]): Coordinate[][] {
  if (rings.length === 0 || rings[0].length === 0) {
    return [];
  }
  return rings.filter((ring) => ring.length > 0).map(closeRing);
}

function closeRing(ring: Coordinate[]): Coordinate[] {
  const first = ring[0];
  const last = ring[ring.length - 1];
  return first[0] === last[0] && first[1] === last[1] ? ring : [...ring, first];
}

function typeMember(value: unknown): unknown {
  return typeof value === "object" && value !== null ? (value as { type?: unknown }).type : undefined;
}

/**
 * Splits a Feature into its geometry and the members carried to the output.
 * `bbox` is dropped: it described the input geometry, not the point.
 */
function featureRecord(feature: unknown): InputRecord {
  if (typeMember(feature) !== "Feature") {
    throw new InputError("FeatureCollection contains a non-Feature member");
  }
  const meta: Record<string, unknown> = {};
  let geometry: Geometry | null = null;
  for (const [key, value] of Object.entries(feature as Record<string, unknown>)) {
    if (key === "geometry") {
      geometry = value === null ? null : checkGeometry(value, Number.isFinite);
    } else if (key !== "type" && key !== "bbox") {
      meta[key] = value;
    }
  }
  return { geometry, meta };
}

/** Where output text goes; `bin/` binds this to stdout, tests to a buffer. */
export type Sink = (text: string) => void;

export interface OutputRecord {
  point: Coordinate | null;
  meta: Record<string, unknown> | null;
}

/**
 * GeoJSON output preserves the envelope the input arrived in; WKT output
 * ignores the envelope and emits one line per record.
 */
export function serialize(kind: InputKind, records: OutputRecord[], format: OutputFormat): string {
  if (format === "wkt") {
    return records.map((record) => pointToWkt(record.point) + "\n").join("");
  }
  switch (kind) {
    case "geometry":
      return JSON.stringify(pointGeometry(records[0].point)) + "\n";
    case "feature":
      return JSON.stringify(toFeature(records[0])) + "\n";
    case "featureCollection":
      return JSON.stringify({ type: "FeatureCollection", features: records.map(toFeature) }) + "\n";
  }
}

export function writeOutput(text: string, outputPath: string | undefined, out: Sink): void {
  if (outputPath === undefined) {
    out(text);
  } else {
    writeFileSync(outputPath, text);
  }
}

function pointGeometry(point: Coordinate | null): { type: "Point"; coordinates: Coordinate } | null {
  return point === null ? null : { type: "Point", coordinates: point };
}

function toFeature(record: OutputRecord): Record<string, unknown> {
  return { type: "Feature", ...(record.meta ?? {}), geometry: pointGeometry(record.point) };
}

/** betterknown renders a Point with no coordinates as POINT EMPTY. */
function pointToWkt(point: Coordinate | null): string {
  return geoJSONToWkt({ type: "Point", coordinates: point ?? [] });
}
