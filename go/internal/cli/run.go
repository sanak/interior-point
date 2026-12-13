// Orchestration of the interior-point CLI. Results go to out, diagnostics to errOut, and the return
// value is the process exit code.
//
// @jts-adapter JTSOpCmd — jtsop (org.locationtech.jtstest.cmd.JTSOpCmd) is the prior art for this CLI's surface; the code is original, nothing is ported.
package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/paulmach/orb"

	interiorpoint "github.com/sanak/interior-point/go"
)

// verificationOutcomes is the order the verify summary line lists outcomes in; shared with the Rust and TypeScript CLIs.
var verificationOutcomes = [...]interiorpoint.Verification{
	interiorpoint.Interior,
	interiorpoint.OnGeometry,
	interiorpoint.OffGeometry,
	interiorpoint.Unverifiable,
}

// verifySummary renders `verify: 3 records, 1 interior, 1 on-geometry, 1 off-geometry`; only the
// outcomes that occurred are listed.
func verifySummary(verifications []interiorpoint.Verification) string {
	var line strings.Builder
	line.WriteString("verify: " + strconv.Itoa(len(verifications)) + " records")
	for _, outcome := range verificationOutcomes {
		count := 0
		for _, v := range verifications {
			if v == outcome {
				count++
			}
		}
		if count > 0 {
			fmt.Fprintf(&line, ", %d %s", count, outcome)
		}
	}
	return line.String()
}

// phase is one stage of a run and what it cost.
type phase struct {
	name    string
	elapsed time.Duration
}

// timeReport renders the --time line: the record count, each phase that ran, then their sum.
// total excludes process startup and teardown.
func timeReport(records int, phases []phase) string {
	segments := make([]string, len(phases))
	var total time.Duration
	for i, p := range phases {
		segments[i] = fmt.Sprintf("%s %.1f ms", p.name, millis(p.elapsed))
		total += p.elapsed
	}
	return fmt.Sprintf("time: %d records, %s, total %.1f ms", records, strings.Join(segments, ", "), millis(total))
}

func millis(elapsed time.Duration) float64 {
	return elapsed.Seconds() * 1000.0
}

// Run executes one CLI invocation and returns the exit code.
func Run(argv []string, out, errOut io.Writer, readStdin func() (string, error)) int {
	options, err := ParseCliArgs(argv)
	if err != nil {
		// Exit 1, not a usage error's 2.
		fmt.Fprintf(errOut, "error: %s\n\n%s\n", err.Error(), HelpText())
		return 1
	}
	if options.Help {
		io.WriteString(out, HelpText())
		return 0
	}
	var phases []phase
	readStarted := time.Now()
	input, err := ReadInput(options.Input, readStdin)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	phases = append(phases, phase{"read", time.Since(readStarted)})
	records := len(input.Records)
	computePoint := interiorpoint.InteriorPoint
	if options.CentroidFirst {
		computePoint = interiorpoint.CentroidFirstInteriorPoint
	}
	var verifications []interiorpoint.Verification
	var verifyElapsed time.Duration
	results := make([]OutputRecord, 0, records)
	computeStarted := time.Now()
	for _, record := range input.Records {
		var point *orb.Point
		if record.Geometry != nil {
			if p, ok := computePoint(record.Geometry); ok {
				point = &p
			}
		}
		if options.Verify {
			// The clock is read only when --time will report it.
			var started time.Time
			if options.Time {
				started = time.Now()
			}
			verifications = append(verifications, interiorpoint.VerifyInteriorPoint(point, record.Geometry))
			if options.Time {
				verifyElapsed += time.Since(started)
			}
		}
		results = append(results, OutputRecord{Point: point, Meta: record.Meta})
	}
	// Verification ran inside this span and is reported separately.
	phases = append(phases, phase{"compute", max(time.Since(computeStarted)-verifyElapsed, 0)})
	if options.Verify {
		phases = append(phases, phase{"verify", verifyElapsed})
	}
	// --quiet beats --output: nothing is written anywhere.
	if !options.Quiet {
		writeStarted := time.Now()
		text := Serialize(input.Kind, results, options.Format)
		if err := WriteOutput(text, options.Output, out); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		phases = append(phases, phase{"write", time.Since(writeStarted)})
	}
	// After the write, so a failed write outranks a verification verdict.
	code := 0
	if options.Verify {
		if !options.Quiet {
			fmt.Fprintln(errOut, verifySummary(verifications))
		}
		// Failure lines survive --quiet.
		for i, v := range verifications {
			if v == interiorpoint.OffGeometry {
				fmt.Fprintf(errOut, "verify: record %d: %s\n", i+1, v)
				code = 2
			}
		}
	}
	// Last, so the verification lines keep their position.
	if options.Time {
		fmt.Fprintln(errOut, timeReport(records, phases))
	}
	return code
}
