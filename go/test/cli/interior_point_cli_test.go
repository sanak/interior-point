// Ports of the Rust CLI tests (rs/core/tests/cli/interior_point_cli_test.rs), one section per Rust module.
//
// @jts-adapter JTSOpCmd — jtsop (org.locationtech.jtstest.cmd.JTSOpCmd) is the prior art for this CLI's surface; the code is original, nothing is ported.
package clitest

import (
	"bytes"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/paulmach/orb"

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

// io_input_tests

func noStdin(t *testing.T) func() (string, error) {
	return func() (string, error) {
		t.Fatal("stdin must not be read when --input is given")
		return "", nil
	}
}

func readArg(t *testing.T, arg string) cli.Input {
	t.Helper()
	input, err := cli.ReadInput(&arg, noStdin(t))
	if err != nil {
		t.Fatal(err)
	}
	return input
}

func metaKeys(meta []cli.Member) []string {
	keys := []string{}
	for _, m := range meta {
		keys = append(keys, m.Key)
	}
	return keys
}

func metaGet(meta []cli.Member, key string) *cli.Value {
	for _, m := range meta {
		if m.Key == key {
			return m.Value
		}
	}
	return nil
}

func TestParsesAWktLiteralToKindGeometryWithOneRecord(t *testing.T) {
	input := readArg(t, "POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0))")
	if input.Kind != cli.KindGeometry || len(input.Records) != 1 {
		t.Fatalf("got %+v", input)
	}
	if input.Records[0].Geometry == nil || input.Records[0].Meta != nil {
		t.Errorf("got %+v", input.Records[0])
	}
}

func TestParsesAGeoJSONGeometryLiteralToKindGeometry(t *testing.T) {
	input := readArg(t, `{"type":"Point","coordinates":[1,2]}`)
	if input.Kind != cli.KindGeometry || len(input.Records) != 1 || input.Records[0].Meta != nil {
		t.Errorf("got %+v", input)
	}
	if got := input.Records[0].Geometry; !reflect.DeepEqual(got, orb.Point{1, 2}) {
		t.Errorf("got %#v", got)
	}
}

func TestParsesAFeatureKeepingPropertiesAndIdDroppingBbox(t *testing.T) {
	input := readArg(t, `{"type":"Feature","bbox":[0,0,10,10],"id":"a","properties":{"name":"x"},
		"geometry":{"type":"Point","coordinates":[1,2]}}`)
	if input.Kind != cli.KindFeature {
		t.Fatalf("kind %v", input.Kind)
	}
	meta := input.Records[0].Meta
	if !reflect.DeepEqual(metaKeys(meta), []string{"id", "properties"}) {
		t.Errorf("keys %v", metaKeys(meta))
	}
	if metaGet(meta, "id").String != "a" || metaGet(meta, "properties").Get("name").String != "x" {
		t.Errorf("meta %+v", meta)
	}
}

func TestParsesAFeatureCollectionInOrderKeepingANullGeometry(t *testing.T) {
	input := readArg(t, `{"type":"FeatureCollection","features":[
		{"type":"Feature","id":1,"properties":{"n":1},"geometry":{"type":"Point","coordinates":[1,2]}},
		{"type":"Feature","properties":null,"geometry":null}]}`)
	if input.Kind != cli.KindFeatureCollection || len(input.Records) != 2 {
		t.Fatalf("got %+v", input)
	}
	if input.Records[0].Geometry == nil || input.Records[1].Geometry != nil {
		t.Errorf("geometries %+v", input.Records)
	}
	if metaGet(input.Records[0].Meta, "id").Number != 1 {
		t.Error("id")
	}
	if metaGet(input.Records[1].Meta, "properties").Kind != cli.Null {
		t.Error("properties should stay null")
	}
}

func TestReadsStdinWhenInputIsAbsent(t *testing.T) {
	input, err := cli.ReadInput(nil, func() (string, error) { return "POINT (1 2)", nil })
	if err != nil {
		t.Fatal(err)
	}
	if input.Kind != cli.KindGeometry || len(input.Records) != 1 {
		t.Errorf("got %+v", input)
	}
}

func TestReadsAnExistingFileAndClassifiesItsContentsByTheSameRule(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.geojson")
	text := `{"type":"Feature","properties":{},"geometry":{"type":"Point","coordinates":[1,2]}}`
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := readArg(t, path).Kind; got != cli.KindFeature {
		t.Errorf("kind %v", got)
	}
}

func TestAcceptsNewlinesInsideAWktCoordinateList(t *testing.T) {
	input := readArg(t, "POLYGON ((0 0,\n 10 0,\n 10 10, 0 10, 0 0))")
	if input.Kind != cli.KindGeometry || input.Records[0].Geometry == nil {
		t.Errorf("got %+v", input)
	}
}

func TestErrorsOnUnparseableInput(t *testing.T) {
	for _, arg := range []string{"NOTAGEOM (1 2)", "{not json", `{"type":"Bogus"}`} {
		a := arg
		if _, err := cli.ReadInput(&a, noStdin(t)); err == nil {
			t.Errorf("%q: want an error", arg)
		}
	}
}

func TestTreatsAPathThatDoesNotExistAsAWktLiteral(t *testing.T) {
	arg := "/nope/missing.geojson"
	_, err := cli.ReadInput(&arg, noStdin(t))
	if err == nil || err.Error() == "" {
		t.Errorf("got %v", err)
	}
}

func TestReadInputRejectsInvalidInput(t *testing.T) {
	for _, arg := range []string{
		"POINT (a b)",
		"POINT (Infinity 1)",
		"LINESTRING (0 0, NaN 1, 2 2)",
		`{"type":"Point","coordinates":["a",1]}`,
		`{"type":"Point","coordinates":[1,2,null]}`,
		`{"type":"Point","coordinates":[1e400,2]}`,
		`{"type":"Point","coordinates":[1]}`,
		`{"type":"Point","coordinates":[]}`,
		`{"type":"Point"}`,
		`{"type":"LineString","coordinates":[[0,0],[1]]}`,
		`{"type":"LineString","coordinates":[[0,0,5],[2,2,"x"]]}`,
		`{"type":"LineString","coordinates":5}`,
		`{"type":"MultiPoint","coordinates":[[1]]}`,
		`{"type":"MultiPoint","coordinates":[[]]}`,
		`{"type":"GeometryCollection"}`,
		`{"type":"GeometryCollection","geometries":[{"type":"Bogus"}]}`,
		`{"type":"Feature","properties":null,"geometry":{"type":"Point","coordinates":[1]}}`,
	} {
		a := arg
		if _, err := cli.ReadInput(&a, noStdin(t)); err == nil {
			t.Errorf("%q: want an error", arg)
		}
	}
}

func TestReadInputNamesTheShortPositionLength(t *testing.T) {
	for _, c := range []struct {
		input  string
		length string
	}{
		{`{"type":"Point","coordinates":[1]}`, "1"},
		{`{"type":"Point","coordinates":[]}`, "0"},
		{`{"type":"MultiPoint","coordinates":[[1]]}`, "1"},
		{`{"type":"LineString","coordinates":[[0,0],[1]]}`, "1"},
		{`{"type":"MultiLineString","coordinates":[[[0,0],[]]]}`, "0"},
		{`{"type":"Polygon","coordinates":[[[0,0],[1],[1,1],[0,0]]]}`, "1"},
		{`{"type":"MultiPolygon","coordinates":[[[[0,0],[1],[1,1],[0,0]]]]}`, "1"},
		{`{"type":"GeometryCollection","geometries":[{"type":"MultiPoint","coordinates":[[1]]}]}`, "1"},
		{`{"type":"Feature","properties":null,"geometry":{"type":"LineString","coordinates":[[0,0],[1]]}}`, "1"},
	} {
		in := c.input
		_, err := cli.ReadInput(&in, noStdin(t))
		want := "A position must contain two or more elements, but got `" + c.length + "`"
		if err == nil || err.Error() != want {
			t.Errorf("%s: got %v, want %s", c.input, err, want)
		}
	}
}

func TestReadInputRejectsInvalidUTF8(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.wkt")
	if err := os.WriteFile(path, []byte("POINT (1 2)\xff"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.ReadInput(&path, noStdin(t)); err == nil {
		t.Error("file: want an error")
	}
	if _, err := cli.ReadInput(nil, func() (string, error) { return "POINT (1 2)\xff", nil }); err == nil {
		t.Error("stdin: want an error")
	}
}

func TestReadInputKeepsTheLastDuplicateGeometry(t *testing.T) {
	input := readArg(t, `{"type":"Feature","geometry":null,"type":"Feature","geometry":{"type":"Point","coordinates":[1,2]}}`)
	rec := input.Records[0]
	if rec.Geometry == nil {
		t.Error("geometry should be the last duplicate")
	}
	if rec.Meta == nil || metaGet(rec.Meta, "geometry") != nil {
		t.Errorf("meta %+v", rec.Meta)
	}
}

// io_output_tests

func ptp(x, y float64) *orb.Point { p := orb.Point{x, y}; return &p }

// featureWith builds the metadata of a Feature that carried id before properties.
func featureWith(id, key string, value float64) []cli.Member {
	return []cli.Member{
		{Key: "id", Value: &cli.Value{Kind: cli.String, String: id}},
		{Key: "properties", Value: &cli.Value{Kind: cli.Object, Object: []cli.Member{
			{Key: key, Value: &cli.Value{Kind: cli.Number, Number: value}},
		}}},
	}
}

func serializeOne(kind cli.InputKind, p *orb.Point, meta []cli.Member, format cli.OutputFormat) string {
	return cli.Serialize(kind, []cli.OutputRecord{{Point: p, Meta: meta}}, format)
}

func TestSerialisesAGeometryKindPointAsBareGeoJSON(t *testing.T) {
	got := serializeOne(cli.KindGeometry, ptp(5, 5), nil, cli.GeoJSON)
	if want := "{\"type\":\"Point\",\"coordinates\":[5,5]}\n"; got != want {
		t.Errorf("got %q", got)
	}
}

func TestSerialisesCoordinatesOutsideThePlainDecimalBandInExponentialForm(t *testing.T) {
	got := serializeOne(cli.KindGeometry, ptp(1e21, 1e-7), nil, cli.GeoJSON)
	if want := "{\"type\":\"Point\",\"coordinates\":[1e+21,1e-7]}\n"; got != want {
		t.Errorf("got %q", got)
	}
}

func TestBreaksATieBetweenEquallyShortFormsTowardsTheEvenDigit(t *testing.T) {
	got := serializeOne(cli.KindGeometry, ptp(1186772172624852.2, 0), nil, cli.GeoJSON)
	if want := "{\"type\":\"Point\",\"coordinates\":[1186772172624852.2,0]}\n"; got != want {
		t.Errorf("got %q", got)
	}
}

func TestSerialisesNegativeZeroAsZero(t *testing.T) {
	got := serializeOne(cli.KindGeometry, ptp(math.Copysign(0, -1), 0), nil, cli.GeoJSON)
	if want := "{\"type\":\"Point\",\"coordinates\":[0,0]}\n"; got != want {
		t.Errorf("got %q", got)
	}
}

func TestSerialisesAWholePassThroughPropertyWithoutADecimalPoint(t *testing.T) {
	meta := []cli.Member{{Key: "properties", Value: &cli.Value{Kind: cli.Object, Object: []cli.Member{
		{Key: "n", Value: &cli.Value{Kind: cli.Number, Number: 1.0}},
	}}}}
	got := serializeOne(cli.KindFeature, ptp(5, 5), meta, cli.GeoJSON)
	want := "{\"type\":\"Feature\",\"properties\":{\"n\":1},\"geometry\":{\"type\":\"Point\",\"coordinates\":[5,5]}}\n"
	if got != want {
		t.Errorf("got %q", got)
	}
}

func TestSerialisesAGeometryKindEmptyResultAsJSONNull(t *testing.T) {
	if got := serializeOne(cli.KindGeometry, nil, nil, cli.GeoJSON); got != "null\n" {
		t.Errorf("got %q", got)
	}
}

func TestSerialisesWktOneLinePerRecordPointEmptyForAnEmptyResult(t *testing.T) {
	got := cli.Serialize(cli.KindFeatureCollection, []cli.OutputRecord{{Point: ptp(5, 5)}, {}}, cli.WKT)
	if want := "POINT (5 5)\nPOINT EMPTY\n"; got != want {
		t.Errorf("got %q", got)
	}
}

func TestRebuildsAFeatureAroundThePointWithMetaIntact(t *testing.T) {
	got := serializeOne(cli.KindFeature, ptp(5, 5), featureWith("a", "n", 1), cli.GeoJSON)
	want := "{\"type\":\"Feature\",\"id\":\"a\",\"properties\":{\"n\":1},\"geometry\":{\"type\":\"Point\",\"coordinates\":[5,5]}}\n"
	if got != want {
		t.Errorf("got %q", got)
	}
}

func TestRebuildsAFeatureCollectionInRecordOrderNullGeometriesKept(t *testing.T) {
	got := cli.Serialize(cli.KindFeatureCollection, []cli.OutputRecord{
		{Point: ptp(5, 5), Meta: featureWith("a", "n", 1)},
		{Meta: featureWith("b", "n", 2)},
	}, cli.GeoJSON)
	if !strings.HasPrefix(got, "{\"type\":\"FeatureCollection\",\"features\":[") {
		t.Errorf("got %q", got)
	}
	if !strings.Contains(got, "\"geometry\":null") || !strings.HasSuffix(got, "}\n") {
		t.Errorf("got %q", got)
	}
	if strings.Index(got, "\"id\":\"a\"") < 0 || strings.Index(got, "\"id\":\"a\"") > strings.Index(got, "\"id\":\"b\"") {
		t.Errorf("got %q", got)
	}
}

func TestSerialisesZeroRecordsInWktModeAsZeroLines(t *testing.T) {
	if got := cli.Serialize(cli.KindFeatureCollection, nil, cli.WKT); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestSerialisesZeroRecordsInGeoJSONModeAsAnEmptyCollection(t *testing.T) {
	got := cli.Serialize(cli.KindFeatureCollection, nil, cli.GeoJSON)
	if want := "{\"type\":\"FeatureCollection\",\"features\":[]}\n"; got != want {
		t.Errorf("got %q", got)
	}
}

func TestSerialisesNegativeZeroAsMinusZeroInWkt(t *testing.T) {
	got := serializeOne(cli.KindGeometry, ptp(math.Copysign(0, -1), 1), nil, cli.WKT)
	if want := "POINT (-0 1)\n"; got != want {
		t.Errorf("got %q", got)
	}
}

func TestSerialisesNonFiniteCoordinates(t *testing.T) {
	inf, nan := math.Inf(1), math.NaN()
	if got, want := serializeOne(cli.KindGeometry, ptp(inf, 0.5), nil, cli.WKT), "POINT (inf 0.5)\n"; got != want {
		t.Errorf("got %q", got)
	}
	if got, want := serializeOne(cli.KindGeometry, ptp(inf, 0.5), nil, cli.GeoJSON), "{\"type\":\"Point\",\"coordinates\":[null,0.5]}\n"; got != want {
		t.Errorf("got %q", got)
	}
	if got, want := serializeOne(cli.KindGeometry, ptp(-inf, nan), nil, cli.WKT), "POINT (-inf NaN)\n"; got != want {
		t.Errorf("got %q", got)
	}
}

func TestSerialisesWktWithoutExponent(t *testing.T) {
	got := serializeOne(cli.KindGeometry, ptp(1e30, 2e-8), nil, cli.WKT)
	if want := "POINT (1000000000000000000000000000000 0.00000002)\n"; got != want {
		t.Errorf("got %q", got)
	}
}

func TestWriteOutputWritesTheFileInsteadOfTheSinkWhenAPathIsGiven(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output.txt")
	var sink strings.Builder
	if err := cli.WriteOutput("POINT (5 5)\n", &path, &sink); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "POINT (5 5)\n" || sink.Len() != 0 {
		t.Errorf("file %q sink %q", data, sink.String())
	}
}

func TestWriteOutputUsesTheSinkWhenNoPathIsGiven(t *testing.T) {
	var sink strings.Builder
	if err := cli.WriteOutput("POINT (5 5)\n", nil, &sink); err != nil {
		t.Fatal(err)
	}
	if sink.String() != "POINT (5 5)\n" {
		t.Errorf("sink %q", sink.String())
	}
}

// run_tests

func drive(argv []string, stdin string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := cli.Run(argv, &out, &errOut, func() (string, error) { return stdin, nil })
	return code, out.String(), errOut.String()
}

func args(a ...string) []string { return a }

func TestWktLiteralInGeojsonOutByDefault(t *testing.T) {
	code, out, err := drive(args("-i", "POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0))"), "")
	if code != 0 || out != "{\"type\":\"Point\",\"coordinates\":[5,5]}\n" || err != "" {
		t.Errorf("%d %q %q", code, out, err)
	}
}

func TestReadsACoordinateBackAsTheDoubleItWasWrittenAs(t *testing.T) {
	code, out, _ := drive(args("-i", `{"type":"Point","coordinates":[-7.464683915807455e-51,1.1867721726248522e15]}`), "")
	if code != 0 || out != "{\"type\":\"Point\",\"coordinates\":[-7.464683915807455e-51,1186772172624852.2]}\n" {
		t.Errorf("%d %q", code, out)
	}
}

func TestGeojsonGeometryLiteralInWktOut(t *testing.T) {
	code, out, _ := drive(args("-i", `{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}`, "-f", "wkt"), "")
	if code != 0 || out != "POINT (5 5)\n" {
		t.Errorf("%d %q", code, out)
	}
}

func TestFeatureInFeatureOutPropertiesAndIdIntactBboxGone(t *testing.T) {
	code, out, _ := drive(args("-i", `{"type":"Feature","bbox":[0,0,10,10],"id":"a","properties":{"name":"x"},
                    "geometry":{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}}`), "")
	if code != 0 {
		t.Fatalf("code %d", code)
	}
	if strings.Contains(out, "bbox") {
		t.Error(out)
	}
	for _, want := range []string{`"id":"a"`, `"name":"x"`, `"coordinates":[5,5]`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in %s", want, out)
		}
	}
}

func TestFeatureCollectionFileInFeatureCollectionOutOrderKeptBboxGone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "collection.geojson")
	content := `{"type":"FeatureCollection","bbox":[0,0,30,10],"features":[
                {"type":"Feature","id":1,"properties":{"n":1},
                 "geometry":{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}},
                {"type":"Feature","id":2,"properties":{"n":2},
                 "geometry":{"type":"Polygon","coordinates":[[[20,0],[30,0],[30,10],[20,10],[20,0]]]}}]}`
	if e := os.WriteFile(path, []byte(content), 0o666); e != nil {
		t.Fatal(e)
	}
	code, out, _ := drive(args("-i", path), "")
	if code != 0 || strings.Contains(out, "bbox") {
		t.Fatalf("%d %s", code, out)
	}
	a, b := strings.Index(out, "[5,5]"), strings.Index(out, "[25,5]")
	if a < 0 || b < 0 || a >= b {
		t.Errorf("%s", out)
	}
}

func TestFeatureCollectionInWithFormatWktOneLinePerFeatureInOrder(t *testing.T) {
	code, out, _ := drive(args("-f", "wkt", "-i", `{"type":"FeatureCollection","features":[
                    {"type":"Feature","properties":null,
                     "geometry":{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}},
                    {"type":"Feature","properties":null,
                     "geometry":{"type":"Polygon","coordinates":[]}}]}`), "")
	if code != 0 || out != "POINT (5 5)\nPOINT EMPTY\n" {
		t.Errorf("%d %q", code, out)
	}
}

func TestAnEmptyResultStaysInsideTheEnvelope(t *testing.T) {
	code, out, _ := drive(args("-i", `{"type":"FeatureCollection","features":[
                    {"type":"Feature","properties":{"n":1},
                     "geometry":{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}},
                    {"type":"Feature","properties":{"n":2},
                     "geometry":{"type":"Polygon","coordinates":[]}}]}`), "")
	if code != 0 || !strings.Contains(out, `"geometry":null`) || strings.Count(out, `"type":"Feature"`) != 2 {
		t.Errorf("%d %s", code, out)
	}
}

// Numbers survive the round trip in JSON.stringify form at every depth, whatever shape they were written in.
func TestPropertyNumbersComeBackOutTheWayJsonStringifyWritesThem(t *testing.T) {
	code, out, _ := drive(args("-i", `{"type":"Feature","properties":{"a":1.0,"b":2.50,"c":1e2,"d":3,"e":-0,
                    "nest":{"x":4.0,"y":[1.0,1e21]}},
                    "geometry":{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}}`), "")
	want := `{"type":"Feature","properties":{"a":1,"b":2.5,"c":100,"d":3,"e":0,` +
		`"nest":{"x":4,"y":[1,1e+21]}},` +
		`"geometry":{"type":"Point","coordinates":[5,5]}}` + "\n"
	if code != 0 || out != want {
		t.Errorf("%d %q", code, out)
	}
}

func TestRunReadsStdinWhenInputIsAbsent(t *testing.T) {
	code, out, _ := drive(nil, "POINT (1 2)")
	if code != 0 || out != "{\"type\":\"Point\",\"coordinates\":[1,2]}\n" {
		t.Errorf("%d %q", code, out)
	}
}

func TestOutputWritesTheFileAndNothingReachesStdout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "run-output.txt")
	code, out, _ := drive(args("-f", "wkt", "-o", path, "-i", "POINT (1 2)"), "")
	written, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if code != 0 || out != "" || string(written) != "POINT (1 2)\n" {
		t.Errorf("%d %q %q", code, out, written)
	}
}

func TestQuietSuppressesTheResultEntirelyAndBeatsOutput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "must-not-exist.txt")
	code, out, err := drive(args("-q", "-o", path, "-i", "POINT (1 2)"), "")
	if code != 0 || out != "" || err != "" {
		t.Errorf("%d %q %q", code, out, err)
	}
	if _, e := os.Stat(path); e == nil {
		t.Error("--quiet must beat --output")
	}
}

func TestHelpPrintsUsageToOutAndExitsZero(t *testing.T) {
	code, out, err := drive(args("--help"), "")
	if code != 0 || !strings.Contains(out, "--input") || err != "" {
		t.Errorf("%d %q %q", code, out, err)
	}
	code, out, _ = drive(args("-hq"), "")
	if code != 0 || out != cli.HelpText() {
		t.Errorf("-hq: %d %q", code, out)
	}
}

func TestUnparseableGeometryExitOneStdoutEmptyStderrNonEmpty(t *testing.T) {
	code, out, err := drive(args("-i", "NOTAGEOM (1 2)"), "")
	if code != 1 || out != "" || err == "" {
		t.Errorf("%d %q %q", code, out, err)
	}
}

func TestShortPositionExitOneNamingItsLength(t *testing.T) {
	cases := []struct {
		input  string
		length int
	}{
		{`{"type":"Point","coordinates":[1]}`, 1},
		{`{"type":"Point","coordinates":[]}`, 0},
		{`{"type":"MultiPoint","coordinates":[[1]]}`, 1},
		{`{"type":"LineString","coordinates":[[0,0],[1]]}`, 1},
		{`{"type":"MultiLineString","coordinates":[[[0,0],[]]]}`, 0},
		{`{"type":"Polygon","coordinates":[[[0,0],[1],[1,1],[0,0]]]}`, 1},
		{`{"type":"MultiPolygon","coordinates":[[[[0,0],[1],[1,1],[0,0]]]]}`, 1},
		{`{"type":"GeometryCollection","geometries":[{"type":"MultiPoint","coordinates":[[1]]}]}`, 1},
		{`{"type":"Feature","properties":null,"geometry":{"type":"LineString","coordinates":[[0,0],[1]]}}`, 1},
	}
	for _, c := range cases {
		code, out, err := drive(args("-i", c.input), "")
		want := "A position must contain two or more elements, but got `" + string(rune('0'+c.length)) + "`\n"
		if code != 1 || out != "" || err != want {
			t.Errorf("%s: %d %q %q", c.input, code, out, err)
		}
	}
}

func TestRejectsInvalidInputAsTheTypescriptCliDoes(t *testing.T) {
	for _, input := range []string{
		"POINT (a b)",
		"POINT (Infinity 1)",
		"LINESTRING (0 0, NaN 1, 2 2)",
		`{"type":"Point","coordinates":["a",1]}`,
		`{"type":"Point","coordinates":[1,2,null]}`,
		`{"type":"Point","coordinates":[1e400,2]}`,
		`{"type":"Point","coordinates":[1]}`,
		`{"type":"Point","coordinates":[]}`,
		`{"type":"Point"}`,
		`{"type":"LineString","coordinates":[[0,0],[1]]}`,
		`{"type":"LineString","coordinates":[[0,0,5],[2,2,"x"]]}`,
		`{"type":"LineString","coordinates":5}`,
		`{"type":"MultiPoint","coordinates":[[1]]}`,
		`{"type":"MultiPoint","coordinates":[[]]}`,
		`{"type":"GeometryCollection"}`,
		`{"type":"GeometryCollection","geometries":[{"type":"Bogus"}]}`,
		`{"type":"Feature","properties":null,"geometry":{"type":"Point","coordinates":[1]}}`,
	} {
		code, out, err := drive(args("-i", input), "")
		if code != 1 || out != "" || err == "" {
			t.Errorf("%s: %d %q %q", input, code, out, err)
		}
	}
}

func TestComputesOpenRingsAndEmptyShellsAsTheTypescriptCliDoes(t *testing.T) {
	cases := [][2]string{
		{"POLYGON ((0 0, 10 0, 10 10, 0 10))", "[5,5]"},
		{"POLYGON ((0 0, 1 1))", "[0,0]"},
		{`{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10]]]}`, "[5,5]"},
		{`{"type":"Polygon","coordinates":[[[0,0],[4,0],[4,4],[0,4]],[[1,1],[1,2],[2,2]]]}`, "[2,3]"},
		{`{"type":"Polygon","coordinates":[[[0,0],[4,0],[4,4],[0,4],[0,0]],[]]}`, "[2,2]"},
		{`{"type":"MultiPolygon","coordinates":[[[]],[[[0,0],[4,0],[4,4],[0,4],[0,0]]]]}`, "[2,2]"},
		// Both WKT readers take a literal too large for a double as infinity.
		{"POINT (1e400 2)", "null"},
		{`{"type":"Polygon","coordinates":[[]]}`, "null"},
		{`{"type":"Polygon","coordinates":[[],[[0,0],[4,0],[4,4],[0,4],[0,0]]]}`, "null"},
	}
	for _, c := range cases {
		code, out, err := drive(args("-i", c[0]), "")
		expected := "null"
		if c[1] != "null" {
			expected = `{"type":"Point","coordinates":` + c[1] + `}`
		}
		if code != 0 || out != expected+"\n" || err != "" {
			t.Errorf("%s: %d %q %q", c[0], code, out, err)
		}
	}
}

func TestMissingFileExitOneStdoutEmptyStderrNonEmpty(t *testing.T) {
	code, out, err := drive(args("-i", "/nope/missing.geojson"), "")
	if code != 1 || out != "" || err == "" {
		t.Errorf("%d %q %q", code, out, err)
	}
}

func TestUnwritableOutputPathExitOneStdoutEmptyStderrNonEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "no-such-dir", "output.txt")
	code, out, err := drive(args("-o", path, "-i", "POINT (1 2)"), "")
	if code != 1 || out != "" || err == "" {
		t.Errorf("%d %q %q", code, out, err)
	}
}

func TestUnknownFlagExitOneStdoutEmptyUsageOnStderr(t *testing.T) {
	code, out, err := drive(args("--bogus"), "")
	if code != 1 || out != "" || !strings.Contains(err, "--input") || strings.Count(err, "Usage:") != 1 {
		t.Errorf("%d %q %q", code, out, err)
	}
}

func TestReadErrorFromStdinHasNoTimeLine(t *testing.T) {
	var out, errOut bytes.Buffer
	code := cli.Run(args("-t"), &out, &errOut, func() (string, error) { return "", errors.New("boom") })
	if code != 1 || errOut.String() != "boom\n" {
		t.Errorf("%d %q", code, errOut.String())
	}
}

// Go-only: Rust's serde and the Go writer agree on these edge cases.
func TestOverflowingCoordinateRunsToInfAndNull(t *testing.T) {
	const polygon = "POLYGON ((1.7e308 0, 1.79e308 0, 1.79e308 1, 1.7e308 1, 1.7e308 0))"
	code, out, _ := drive(args("-i", polygon, "-f", "wkt"), "")
	if code != 0 || out != "POINT (inf 0.5)\n" {
		t.Errorf("wkt: %d %q", code, out)
	}
	code, out, _ = drive(args("-i", polygon), "")
	if code != 0 || out != "{\"type\":\"Point\",\"coordinates\":[null,0.5]}\n" {
		t.Errorf("geojson: %d %q", code, out)
	}
}

func TestDuplicateMembersKeepFirstPositionLastValue(t *testing.T) {
	code, out, _ := drive(args("-i", `{"type":"Feature","properties":{"a":1,"a":2,"b":3},"geometry":null}`), "")
	if code != 0 || out != "{\"type\":\"Feature\",\"properties\":{\"a\":2,\"b\":3},\"geometry\":null}\n" {
		t.Errorf("%d %q", code, out)
	}
}

func TestRejectsJsonNestedDeeperThanRust(t *testing.T) {
	nested := func(depth int) string {
		return `{"type":"Feature","properties":` + strings.Repeat("[", depth) + strings.Repeat("]", depth) + `,"geometry":null}`
	}
	if code, _, _ := drive(args("-i", nested(126)), ""); code != 0 {
		t.Errorf("126: exit %d", code)
	}
	if code, out, _ := drive(args("-i", nested(127)), ""); code != 1 || out != "" {
		t.Errorf("127: exit %d, stdout %q", code, out)
	}
}

// verify_tests

const (
	square              = "POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0))"
	holeLargerThanShell = "POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0), (-5 -5, 15 -5, 15 15, -5 15, -5 -5))"
	oneOfEach           = `{"type":"FeatureCollection","features":[
        {"type":"Feature","properties":null,
         "geometry":{"type":"Polygon","coordinates":[[[10,10],[10,10],[10,10],[10,10]]]}},
        {"type":"Feature","properties":null,
         "geometry":{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}},
        {"type":"Feature","properties":null,
         "geometry":{"type":"Polygon","coordinates":[
            [[0,0],[10,0],[10,10],[0,10],[0,0]],
            [[-5,-5],[15,-5],[15,15],[-5,15],[-5,-5]]]}},
        {"type":"Feature","properties":null,"geometry":null}]}`
)

func TestSummarisesAPassingRunOnStderrAndExitsZero(t *testing.T) {
	code, out, err := drive(args("--verify", "-i", square), "")
	if code != 0 || out != "{\"type\":\"Point\",\"coordinates\":[5,5]}\n" || err != "verify: 1 records, 1 interior\n" {
		t.Errorf("%d %q %q", code, out, err)
	}
}

func TestVerifyLeavesStdoutByteIdenticalToTheSameRunWithoutTheFlag(t *testing.T) {
	for _, in := range []string{square, holeLargerThanShell} {
		_, plain, _ := drive(args("-i", in), "")
		_, verified, _ := drive(args("--verify", "-i", in), "")
		if plain != verified {
			t.Errorf("%q != %q", plain, verified)
		}
	}
}

func TestNamesTheFailingRecordAndExitsTwo(t *testing.T) {
	code, out, err := drive(args("--verify", "-i", holeLargerThanShell), "")
	if code != 2 || out != "{\"type\":\"Point\",\"coordinates\":[-2.5,5]}\n" ||
		err != "verify: 1 records, 1 off-geometry\nverify: record 1: off-geometry\n" {
		t.Errorf("%d %q %q", code, out, err)
	}
}

func TestListsEachOutcomeThatOccurredInDeclarationOrder(t *testing.T) {
	code, _, err := drive(args("--verify", "-i", oneOfEach), "")
	want := "verify: 4 records, 1 interior, 1 on-geometry, 1 off-geometry, 1 unverifiable\n" +
		"verify: record 3: off-geometry\n"
	if code != 2 || err != want {
		t.Errorf("%d %q", code, err)
	}
}

// An unverifiable record is not a failure: it gets no line of its own and does not change the exit code.
func TestAnUnverifiableRecordAloneStillExitsZero(t *testing.T) {
	code, _, err := drive(args("--verify", "-i", `{"type":"Feature","properties":null,"geometry":null}`), "")
	if code != 0 || err != "verify: 1 records, 1 unverifiable\n" {
		t.Errorf("%d %q", code, err)
	}
}

func TestReportsZeroRecordsWithoutAnyOutcomeWords(t *testing.T) {
	code, _, err := drive(args("--verify", "-i", `{"type":"FeatureCollection","features":[]}`), "")
	if code != 0 || err != "verify: 0 records\n" {
		t.Errorf("%d %q", code, err)
	}
}

func TestQuietMakesAPassingVerifiedRunCompletelySilent(t *testing.T) {
	code, out, err := drive(args("--verify", "--quiet", "-i", square), "")
	if code != 0 || out != "" || err != "" {
		t.Errorf("%d %q %q", code, out, err)
	}
}

func TestQuietKeepsTheFailureLineAndTheExitCode(t *testing.T) {
	code, out, err := drive(args("--verify", "--quiet", "-i", holeLargerThanShell), "")
	if code != 2 || out != "" || err != "verify: record 1: off-geometry\n" {
		t.Errorf("%d %q %q", code, out, err)
	}
}

// centroid_first_tests

const (
	triangle         = "POLYGON ((0 0, 10 0, 0 10, 0 0))"
	triangleCentroid = "{\"type\":\"Point\",\"coordinates\":[3.333333333333333,3.333333333333333]}\n"
	donut            = "POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0), (3 3, 7 3, 7 7, 3 7, 3 3))"
)

func TestReturnsTheCentroidWhereTheAlgorithmReturnsSomethingElse(t *testing.T) {
	code, out, err := drive(args("-i", triangle, "-c"), "")
	if code != 0 || out != triangleCentroid || err != "" {
		t.Errorf("%d %q %q", code, out, err)
	}
}

func TestSkipsAnEmptyMemberOfAMultiPolygonWhenTakingTheCentroid(t *testing.T) {
	code, out, _ := drive(args("-i", "MULTIPOLYGON (EMPTY, ((0 0, 4 0, 4 4, 0 0)))", "-c"), "")
	if code != 0 || out != "{\"type\":\"Point\",\"coordinates\":[2.6666666666666665,1.3333333333333333]}\n" {
		t.Errorf("%d %q", code, out)
	}
}

func TestSkipsAnEmptyHoleWhenTakingTheCentroid(t *testing.T) {
	code, out, _ := drive(args("-i", "POLYGON ((0 0, 10 0, 10 10, 0 10, 0 0), EMPTY, (2 2, 4 2, 4 4, 2 4, 2 2))", "-c"), "")
	if code != 0 || out != "{\"type\":\"Point\",\"coordinates\":[5.083333333333333,5.083333333333333]}\n" {
		t.Errorf("%d %q", code, out)
	}
}

func TestTheLongSpellingIsTheSameFlag(t *testing.T) {
	code, out, _ := drive(args("-i", triangle, "--centroid-first"), "")
	if code != 0 || out != triangleCentroid {
		t.Errorf("%d %q", code, out)
	}
}

func TestWithoutTheFlagThePointIsTheAlgorithmsOwn(t *testing.T) {
	code, out, _ := drive(args("-i", triangle), "")
	if code != 0 || out != "{\"type\":\"Point\",\"coordinates\":[2.5,5]}\n" {
		t.Errorf("%d %q", code, out)
	}
}

func TestFallsBackWhenTheCentroidIsInAHole(t *testing.T) {
	code, out, _ := drive(args("-i", donut, "-c"), "")
	if code != 0 || out != "{\"type\":\"Point\",\"coordinates\":[1.5,5]}\n" {
		t.Errorf("%d %q", code, out)
	}
}

func TestLeavesALinealRecordToTheAlgorithm(t *testing.T) {
	code, out, _ := drive(args("-i", "LINESTRING (0 0, 10 10)", "-c"), "")
	if code != 0 || out != "{\"type\":\"Point\",\"coordinates\":[0,0]}\n" {
		t.Errorf("%d %q", code, out)
	}
}

func TestAppliesToEveryRecordOfAFeatureCollection(t *testing.T) {
	code, out, _ := drive(args("-i", `{"type":"FeatureCollection","features":[
                {"type":"Feature","properties":{"n":1},
                 "geometry":{"type":"Polygon","coordinates":[[[0,0],[10,0],[0,10],[0,0]]]}},
                {"type":"Feature","properties":{"n":2},
                 "geometry":{"type":"LineString","coordinates":[[0,0],[10,10]]}}]}`, "-c"), "")
	if code != 0 || !strings.Contains(out, `"coordinates":[3.333333333333333,3.333333333333333]`) ||
		!strings.Contains(out, `"coordinates":[0,0]`) || strings.Count(out, `"type":"Feature"`) != 2 {
		t.Errorf("%d %s", code, out)
	}
}

func TestFormatWktWritesTheCentroid(t *testing.T) {
	code, out, _ := drive(args("-i", triangle, "-c", "-f", "wkt"), "")
	if code != 0 || out != "POINT (3.333333333333333 3.333333333333333)\n" {
		t.Errorf("%d %q", code, out)
	}
}

func TestCentroidFirstQuietStillSuppressesTheResult(t *testing.T) {
	code, out, err := drive(args("-i", triangle, "-c", "-q"), "")
	if code != 0 || out != "" || err != "" {
		t.Errorf("%d %q %q", code, out, err)
	}
}

func TestVerifyChecksTheCentroidItProduced(t *testing.T) {
	code, out, err := drive(args("-i", triangle, "-c", "-v"), "")
	if code != 0 || out != triangleCentroid || err != "verify: 1 records, 1 interior\n" {
		t.Errorf("%d %q %q", code, out, err)
	}
}

func TestVerifyChecksTheFallbackWhenTheCentroidWasRejected(t *testing.T) {
	code, out, err := drive(args("-i", donut, "-c", "-v"), "")
	if code != 0 || out != "{\"type\":\"Point\",\"coordinates\":[1.5,5]}\n" || err != "verify: 1 records, 1 interior\n" {
		t.Errorf("%d %q %q", code, out, err)
	}
}

// The two flags do not interfere. This polygon's centroid locates as EXTERIOR, so -c falls straight
// through, and --verify then rejects the algorithm's own point exactly as it does without -c.
func TestVerifyStillExitsTwoOnThePolygonWhoseHoleSwallowsItsShell(t *testing.T) {
	code, out, err := drive(args("-i", holeLargerThanShell, "-c", "-v"), "")
	if code != 2 || out != "{\"type\":\"Point\",\"coordinates\":[-2.5,5]}\n" ||
		err != "verify: 1 records, 1 off-geometry\nverify: record 1: off-geometry\n" {
		t.Errorf("%d %q %q", code, out, err)
	}
}

// time_tests

const twoFeatures = `{"type":"FeatureCollection","features":[
        {"type":"Feature","properties":null,
         "geometry":{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[0,10],[0,0]]]}},
        {"type":"Feature","properties":null,"geometry":null}]}`

var millis = regexp.MustCompile(`^\d+\.\d ms$`)

// timeLine splits the --time line into its record count and the phases it names, in order. Each duration
// is checked for shape and then dropped: asserting a number would fail on a slow machine rather than on a bug.
func timeLine(t *testing.T, errText string) (int, []string) {
	t.Helper()
	for _, line := range strings.Split(errText, "\n") {
		rest, ok := strings.CutPrefix(line, "time: ")
		if !ok {
			continue
		}
		count, segments, ok := strings.Cut(rest, " records, ")
		if !ok {
			t.Fatalf("unexpected time line %q", line)
		}
		var phases []string
		for _, segment := range strings.Split(segments, ", ") {
			name, duration, ok := strings.Cut(segment, " ")
			if !ok || !millis.MatchString(duration) {
				t.Fatalf("unexpected segment %q", segment)
			}
			phases = append(phases, name)
		}
		n := 0
		for _, c := range count {
			n = n*10 + int(c-'0')
		}
		return n, phases
	}
	t.Fatalf("no time line in %q", errText)
	return 0, nil
}

func TestNamesReadComputeWriteAndTotalInThatOrder(t *testing.T) {
	code, _, err := drive(args("-i", square, "-t"), "")
	n, phases := timeLine(t, err)
	if code != 0 || n != 1 || !reflect.DeepEqual(phases, []string{"read", "compute", "write", "total"}) {
		t.Errorf("%d %d %v", code, n, phases)
	}
}

func TestTimeLeavesStdoutExactlyAsItWasWithoutTheFlag(t *testing.T) {
	_, plain, _ := drive(args("-i", twoFeatures), "")
	_, timed, _ := drive(args("-i", twoFeatures, "-t"), "")
	if plain != timed {
		t.Errorf("%q != %q", plain, timed)
	}
}

func TestDropsTheWritePhaseUnderQuiet(t *testing.T) {
	code, out, err := drive(args("-i", square, "-t", "-q"), "")
	_, phases := timeLine(t, err)
	if code != 0 || out != "" || !reflect.DeepEqual(phases, []string{"read", "compute", "total"}) {
		t.Errorf("%d %q %v", code, out, phases)
	}
}

func TestAddsAVerifyPhaseBetweenComputeAndWrite(t *testing.T) {
	code, _, err := drive(args("-i", square, "-t", "-v"), "")
	_, phases := timeLine(t, err)
	if code != 0 || !reflect.DeepEqual(phases, []string{"read", "compute", "verify", "write", "total"}) {
		t.Errorf("%d %v", code, phases)
	}
}

func TestPrintsItsLineAfterTheVerificationLinesAndKeepsTheirExitCode(t *testing.T) {
	code, _, err := drive(args("-i", holeLargerThanShell, "-t", "-v"), "")
	lines := strings.Split(strings.TrimSuffix(err, "\n"), "\n")
	if code != 2 || len(lines) != 3 ||
		lines[0] != "verify: 1 records, 1 off-geometry" || lines[1] != "verify: record 1: off-geometry" ||
		!strings.HasPrefix(lines[2], "time: ") {
		t.Errorf("%d %q", code, err)
	}
}

func TestCountsEveryRecordOfAFeatureCollection(t *testing.T) {
	code, _, err := drive(args("-i", twoFeatures, "-t"), "")
	if n, _ := timeLine(t, err); code != 0 || n != 2 {
		t.Errorf("%d %d", code, n)
	}
}

func TestSaysNothingAboutTimeWhenTheInputCouldNotBeRead(t *testing.T) {
	code, _, err := drive(args("-i", "NOTAGEOM (1 2)", "-t"), "")
	if code != 1 || strings.Contains(err, "time: ") {
		t.Errorf("%d %q", code, err)
	}
}

func TestChecksAGeometrysBboxAsRustDoes(t *testing.T) {
	const point = "{\"type\":\"Point\",\"coordinates\":[1,2]}\n"
	cases := []struct {
		name, input string
		code        int
	}{
		{"string", `{"type":"Point","coordinates":[1,2],"bbox":"x"}`, 1},
		{"non-number element", `{"type":"Point","coordinates":[1,2],"bbox":[1,"a"]}`, 1},
		{"object", `{"type":"Point","coordinates":[1,2],"bbox":{}}`, 1},
		{"null", `{"type":"Point","coordinates":[1,2],"bbox":null}`, 0},
		{"empty array", `{"type":"Point","coordinates":[1,2],"bbox":[]}`, 0},
		{"in a Feature geometry", `{"type":"Feature","properties":null,"geometry":{"type":"Point","coordinates":[1,2],"bbox":"x"}}`, 1},
		{"in a collection member", `{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[1,2],"bbox":"x"}]}`, 1},
	}
	for _, c := range cases {
		code, out, _ := drive(args("-i", c.input), "")
		want := ""
		if c.code == 0 {
			want = point
		}
		if code != c.code || out != want {
			t.Errorf("%s: %d %q", c.name, code, out)
		}
	}
}
