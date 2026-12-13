// Ports of the Rust CLI tests (rs/core/tests/cli/interior_point_cli_test.rs), one section per Rust module.
//
// @jts-adapter JTSOpCmd — jtsop (org.locationtech.jtstest.cmd.JTSOpCmd) is the prior art for this CLI's surface; the code is original, nothing is ported.
package clitest

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/sanak/interior-point/go/internal/cli"
)

func strp(s string) *string { return &s }

// args_tests

func TestDefaultsWithNoFlags(t *testing.T) {
	got, err := cli.ParseCliArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, cli.CliOptions{Format: cli.GeoJSON}) {
		t.Errorf("got %+v", got)
	}
}

func TestCarriesAWktLiteralThroughShortInput(t *testing.T) {
	got, err := cli.ParseCliArgs([]string{"-i", "POINT (1 2)"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Input == nil || *got.Input != "POINT (1 2)" {
		t.Errorf("got %v", got.Input)
	}
}

// A flag given twice is its last occurrence, not an error.
func TestTakesTheLastOccurrenceOfARepeatedFlag(t *testing.T) {
	got, err := cli.ParseCliArgs([]string{"-i", "POINT (9 9)", "-i", "POINT (1 2)", "-f", "wkt", "--format", "geojson", "-q", "-q"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Input == nil || *got.Input != "POINT (1 2)" {
		t.Errorf("input %v", got.Input)
	}
	if got.Format != cli.GeoJSON {
		t.Errorf("format %v", got.Format)
	}
	if !got.Quiet {
		t.Error("quiet not set")
	}
}

func TestCarriesAGeojsonLiteralThroughLongInputUnaltered(t *testing.T) {
	literal := `{"type":"Point","coordinates":[1,2]}`
	got, err := cli.ParseCliArgs([]string{"--input", literal})
	if err != nil {
		t.Fatal(err)
	}
	if got.Input == nil || *got.Input != literal {
		t.Errorf("got %v", got.Input)
	}
}

func TestAcceptsFormatWkt(t *testing.T) {
	got, err := cli.ParseCliArgs([]string{"-f", "wkt"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Format != cli.WKT {
		t.Errorf("got %v", got.Format)
	}
}

func TestRejectsAnUnknownFormat(t *testing.T) {
	_, err := cli.ParseCliArgs([]string{"-f", "xml"})
	if err == nil || !strings.Contains(err.Error(), "xml") {
		t.Errorf("got %v", err)
	}
}

func TestRejectsAnUnknownFlag(t *testing.T) {
	if _, err := cli.ParseCliArgs([]string{"--bogus"}); err == nil {
		t.Error("expected an error")
	}
}

func TestRejectsAPositionalArgument(t *testing.T) {
	if _, err := cli.ParseCliArgs([]string{"POINT (1 2)"}); err == nil {
		t.Error("expected an error")
	}
}

func parseOK(t *testing.T, argv ...string) cli.CliOptions {
	t.Helper()
	got, err := cli.ParseCliArgs(argv)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestSetsCentroidFirstFromEitherSpelling(t *testing.T) {
	if !parseOK(t, "-c").CentroidFirst || !parseOK(t, "--centroid-first").CentroidFirst {
		t.Error("centroid-first not set")
	}
	if parseOK(t, "-q").CentroidFirst {
		t.Error("centroid-first set by -q")
	}
}

func TestTakesTheLastOccurrenceOfARepeatedCentroidFirst(t *testing.T) {
	if !parseOK(t, "-c", "--centroid-first").CentroidFirst {
		t.Error("centroid-first not set")
	}
}

func TestSetsVerifyFromEitherSpelling(t *testing.T) {
	if !parseOK(t, "-v").Verify || !parseOK(t, "--verify").Verify {
		t.Error("verify not set")
	}
	if parseOK(t, "-q").Verify {
		t.Error("verify set by -q")
	}
}

func TestSetsTimeFromEitherSpelling(t *testing.T) {
	if !parseOK(t, "-t").Time || !parseOK(t, "--time").Time {
		t.Error("time not set")
	}
	if parseOK(t, "-q").Time {
		t.Error("time set by -q")
	}
}

func TestSetsHelpAndQuietFromShortFlags(t *testing.T) {
	got := parseOK(t, "-h", "-q")
	if !got.Help || !got.Quiet {
		t.Errorf("got %+v", got)
	}
}

// One assertion over the whole list: the order is the surface.
func TestListsEveryLongFlagInTheHelpTextInSurfaceOrder(t *testing.T) {
	var flags []string
	for _, line := range strings.Split(cli.HelpText(), "\n") {
		for _, word := range strings.Fields(line) {
			if strings.HasPrefix(word, "--") {
				flags = append(flags, word)
				break
			}
		}
	}
	want := []string{"--input", "--format", "--output", "--verify", "--centroid-first", "--time", "--quiet", "--help"}
	if !reflect.DeepEqual(flags, want) {
		t.Errorf("got %v", flags)
	}
}

// Pins clap's own column, which the TypeScript CLI does not share.
func TestAlignsEachFlagDescriptionAtClapsColumn(t *testing.T) {
	lines := strings.Split(cli.HelpText(), "\n")
	line := func(flag string) string {
		for _, l := range lines {
			if strings.Contains(l, flag) {
				return l
			}
		}
		t.Fatalf("%s missing from help text", flag)
		return ""
	}
	if got, want := line("--centroid-first"), "  -c, --centroid-first     Prefer the centroid when it lies inside"; got != want {
		t.Errorf("got %q", got)
	}
	if got := line("--time"); !strings.Contains(got, "Report elapsed time per phase on stderr") {
		t.Errorf("unexpected --time line: %q", got)
	}
}

func TestParsesClapFormsAsRustDoes(t *testing.T) {
	ok := []struct {
		argv  []string
		input string
		wkt   bool
		other func(cli.CliOptions) bool
	}{
		{[]string{"-iX"}, "X", false, nil},
		{[]string{"-i=X"}, "X", false, nil},
		{[]string{"--input=X"}, "X", false, nil},
		{[]string{"-vqi", "X"}, "X", false, func(o cli.CliOptions) bool { return o.Verify && o.Quiet }},
		{[]string{"-cfwkt"}, "", true, func(o cli.CliOptions) bool { return o.CentroidFirst }},
		{[]string{"-i", ""}, "", false, nil},
		{[]string{"-i", "-"}, "-", false, nil},
		{[]string{"-i", "X", "--"}, "X", false, nil},
	}
	for _, c := range ok {
		got, err := cli.ParseCliArgs(c.argv)
		if err != nil {
			t.Errorf("%q: %v", c.argv, err)
			continue
		}
		if c.input == "" && c.argv[0] == "-cfwkt" {
			if got.Input != nil {
				t.Errorf("%q: input %v", c.argv, *got.Input)
			}
		} else if got.Input == nil || *got.Input != c.input {
			t.Errorf("%q: input %v", c.argv, got.Input)
		}
		if (got.Format == cli.WKT) != c.wkt {
			t.Errorf("%q: format %v", c.argv, got.Format)
		}
		if c.other != nil && !c.other(got) {
			t.Errorf("%q: flags %+v", c.argv, got)
		}
	}

	bad := [][]string{
		{"-i"}, {"--input"}, {"-i", "-v"}, {"-i", "-5"}, {"-f", ""}, {"-f", "WKT"}, {"--verify=true"},
		{"--help=x"}, {"--fo", "wkt"}, {"--Input", "x"}, {"-"}, {"-x"}, {"--", "-i"},
	}
	for _, argv := range bad {
		_, err := cli.ParseCliArgs(argv)
		var usage *cli.UsageError
		if !errors.As(err, &usage) {
			t.Errorf("%q: got %v, want *cli.UsageError", argv, err)
		}
	}
}

func TestHelpTextIsRustsByteForByte(t *testing.T) {
	want := `Compute an interior point of each input geometry.

Usage: interior-point [OPTIONS]

Options:
  -i, --input <geom|file>  WKT literal, GeoJSON literal, or a path. Defaults to stdin
  -f, --format <fmt>       Output format: geojson (default) or wkt [default: geojson] [possible values: geojson, wkt]
  -o, --output <file>      Write to a file instead of stdout
  -v, --verify             Check each result against its input geometry
  -c, --centroid-first     Prefer the centroid when it lies inside
  -t, --time               Report elapsed time per phase on stderr
  -q, --quiet              Suppress the result; exit code only
  -h, --help               Print this help
`
	if got := cli.HelpText(); got != want {
		t.Errorf("got %q", got)
	}
}
