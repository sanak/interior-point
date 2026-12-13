// Ports of the Rust CLI tests (rs/core/tests/cli/interior_point_cli_test.rs), one section per Rust module.
//
// @jts-adapter JTSOpCmd — jtsop (org.locationtech.jtstest.cmd.JTSOpCmd) is the prior art for this CLI's surface; the code is original, nothing is ported.
package clitest

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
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
