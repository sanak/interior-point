/**
 * Orchestration of the interior-point CLI. Results go to `out`, diagnostics to
 * `err`, and the return value is the process exit code.
 *
 * @jts-adapter JTSOpCmd — jtsop (org.locationtech.jtstest.cmd.JTSOpCmd) is the
 *   prior art; the code is original, nothing is ported.
 */
import { readFileSync } from "node:fs";
import { interiorPoint } from "../algorithm/InteriorPoint.ts";
import { centroidFirstInteriorPoint } from "../CentroidFirstInteriorPoint.ts";
import { Verification, verifyInteriorPoint } from "../VerifyInteriorPoint.ts";
import { HELP_TEXT, parseCliArgs, type CliOptions } from "./args.ts";
import { readInput, serialize, writeOutput, type Sink } from "./io.ts";

/** The order the verify summary line lists outcomes in; shared with the Rust CLI. */
const OUTCOME_ORDER = [
  Verification.Interior,
  Verification.OnGeometry,
  Verification.OffGeometry,
  Verification.Unverifiable,
];

export function run(
  argv: string[],
  out: Sink,
  err: Sink,
  readStdin: () => string = () => readFileSync(0, "utf-8"),
): number {
  let options: CliOptions;
  try {
    options = parseCliArgs(argv);
  } catch (e) {
    err(`${e instanceof Error ? e.message : String(e)}\n`);
    err(HELP_TEXT);
    return 1;
  }
  if (options.help) {
    out(HELP_TEXT);
    return 0;
  }
  const phases: Phase[] = [];
  try {
    const input = measured(phases, "read", () => readInput(options.input, readStdin));
    const computePoint = options.centroidFirst ? centroidFirstInteriorPoint : interiorPoint;
    const results = measured(phases, "compute", () =>
      input.records.map((record) => ({
        point: computePoint(record.geometry),
        meta: record.meta,
      })),
    );
    const outcomes = options.verify
      ? measured(phases, "verify", () =>
          input.records.map((record, index) => verifyInteriorPoint(results[index].point, record.geometry)),
        )
      : [];
    // --quiet beats --output: nothing is written anywhere.
    if (!options.quiet) {
      measured(phases, "write", () => writeOutput(serialize(input.kind, results, options.format), options.output, out));
    }
    const code = options.verify ? reportVerification(outcomes, options.quiet, err) : 0;
    // Last, so the verification lines keep their position.
    if (options.time) err(timeReport(input.records.length, phases));
    return code;
  } catch (e) {
    err(`${e instanceof Error ? e.message : String(e)}\n`);
    return 1;
  }
}

/** One phase of a run and what it cost, in milliseconds. */
interface Phase {
  name: string;
  ms: number;
}

/** Runs `work`, recording what it took under `name`. */
function measured<T>(phases: Phase[], name: string, work: () => T): T {
  const started = performance.now();
  const result = work();
  phases.push({ name, ms: performance.now() - started });
  return result;
}

/**
 * The `--time` line: the record count, each phase that ran, then their sum.
 * `total` excludes process startup and teardown.
 */
function timeReport(records: number, phases: Phase[]): string {
  const segments = phases.map((phase) => `${phase.name} ${phase.ms.toFixed(1)} ms`);
  const total = phases.reduce((sum, phase) => sum + phase.ms, 0);
  return `time: ${records} records, ${segments.join(", ")}, total ${total.toFixed(1)} ms\n`;
}

/**
 * Writes the verification messages to `err` and returns the exit code.
 * Failure lines survive `--quiet`; only an off-geometry record fails.
 */
function reportVerification(outcomes: Verification[], quiet: boolean, err: Sink): number {
  if (!quiet) {
    let summary = `verify: ${outcomes.length} records`;
    for (const outcome of OUTCOME_ORDER) {
      const count = outcomes.filter((o) => o === outcome).length;
      if (count > 0) summary += `, ${count} ${outcome}`;
    }
    err(`${summary}\n`);
  }
  let failed = false;
  outcomes.forEach((outcome, index) => {
    if (outcome !== Verification.OffGeometry) return;
    failed = true;
    err(`verify: record ${index + 1}: ${outcome}\n`);
  });
  return failed ? 2 : 0;
}
