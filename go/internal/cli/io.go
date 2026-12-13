// Input and output for the interior-point CLI: WKT and GeoJSON text in from an argument, a file or stdin, and results out.
//
// @jts-adapter JTSOpCmd — jtsop (org.locationtech.jtstest.cmd.JTSOpCmd) is the prior art for this CLI's surface; the code is original, nothing is ported.
package cli

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/paulmach/orb"

	"github.com/sanak/interior-point/go/internal/wkt"
)

// InputKind is the envelope the input arrived in; GeoJSON output preserves it.
type InputKind int

const (
	KindGeometry InputKind = iota
	KindFeature
	KindFeatureCollection
)

// InputRecord holds a nil Geometry for a null geometry. Meta is every Feature member except type, bbox
// and geometry, in input order; nil for a bare geometry.
type InputRecord struct {
	Geometry orb.Geometry
	Meta     []Member
}

// Input is a parsed input and the envelope it arrived in.
type Input struct {
	Kind    InputKind
	Records []InputRecord
}

// ReadInput reads from stdin when inputArg is nil. A leading `{` marks a GeoJSON literal, an existing
// regular file marks a file, and anything else is a WKT literal. A file's contents are classified by
// the same rule.
func ReadInput(inputArg *string, readStdin func() (string, error)) (Input, error) {
	var text string
	switch {
	case inputArg == nil:
		s, err := readStdin()
		if err != nil {
			return Input{}, err
		}
		text = s
	case isGeoJSON(*inputArg):
		text = *inputArg
	default:
		if info, err := os.Stat(*inputArg); err == nil && info.Mode().IsRegular() {
			data, err := os.ReadFile(*inputArg)
			if err != nil {
				return Input{}, fmt.Errorf("%s: %w", *inputArg, err)
			}
			text = string(data)
		} else {
			text = *inputArg
		}
	}
	if !utf8.ValidString(text) {
		return Input{}, errors.New("input is not valid UTF-8")
	}
	if isGeoJSON(text) {
		return parseGeoJSON(text)
	}
	return parseWKT(text)
}

func isGeoJSON(text string) bool {
	return strings.HasPrefix(strings.TrimLeftFunc(text, unicode.IsSpace), "{")
}

func parseWKT(text string) (Input, error) {
	g, err := wkt.Read(strings.TrimSpace(text))
	if err != nil {
		return Input{}, err
	}
	return Input{Kind: KindGeometry, Records: []InputRecord{{Geometry: g}}}, nil
}

func typeMember(v *Value) (string, bool) {
	t := v.Get("type")
	if t == nil || t.Kind != String {
		return "", false
	}
	return t.String, true
}

func parseGeoJSON(text string) (Input, error) {
	v, err := ParseJSON(text)
	if err != nil {
		return Input{}, fmt.Errorf("Invalid JSON: %w", err)
	}
	t, _ := typeMember(v)
	switch t {
	case "FeatureCollection":
		features := v.Get("features")
		if features == nil || features.Kind != Array {
			return Input{}, errors.New("FeatureCollection has no features array")
		}
		records := make([]InputRecord, 0, len(features.Array))
		for _, f := range features.Array {
			r, err := splitFeature(f)
			if err != nil {
				return Input{}, err
			}
			records = append(records, r)
		}
		return Input{Kind: KindFeatureCollection, Records: records}, nil
	case "Feature":
		r, err := splitFeature(v)
		if err != nil {
			return Input{}, err
		}
		return Input{Kind: KindFeature, Records: []InputRecord{r}}, nil
	case "Point", "MultiPoint", "LineString", "MultiLineString", "Polygon", "MultiPolygon", "GeometryCollection":
		g, err := decodeGeometry(v)
		if err != nil {
			return Input{}, err
		}
		return Input{Kind: KindGeometry, Records: []InputRecord{{Geometry: g}}}, nil
	}
	if _, ok := typeMember(v); !ok {
		t = "undefined"
	}
	return Input{}, fmt.Errorf("Unsupported GeoJSON type '%s'", t)
}

// splitFeature drops bbox: it described the input geometry, not the point.
func splitFeature(v *Value) (InputRecord, error) {
	if t, _ := typeMember(v); v.Kind != Object || t != "Feature" {
		return InputRecord{}, errors.New("Expected a Feature")
	}
	rec := InputRecord{Meta: []Member{}}
	for _, m := range v.Object {
		switch m.Key {
		case "geometry":
			if m.Value.Kind != Null {
				g, err := decodeGeometry(m.Value)
				if err != nil {
					return InputRecord{}, err
				}
				rec.Geometry = g
			}
		case "type", "bbox":
		default:
			rec.Meta = append(rec.Meta, m)
		}
	}
	return rec, nil
}

// checkPositions rejects a position shorter than two numbers before decoding reads [0] and [1] of it.
// Anything that is not an array is left for decodeGeometry to reject.
func checkPositions(v *Value) error {
	t, _ := typeMember(v)
	depth := 0
	switch t {
	case "Point":
	case "MultiPoint", "LineString":
		depth = 1
	case "MultiLineString", "Polygon":
		depth = 2
	case "MultiPolygon":
		depth = 3
	case "GeometryCollection":
		if g := v.Get("geometries"); g != nil && g.Kind == Array {
			for _, item := range g.Array {
				if err := checkPositions(item); err != nil {
					return err
				}
			}
		}
		return nil
	default:
		return nil
	}
	if c := v.Get("coordinates"); c != nil {
		return checkPositionArray(c, depth)
	}
	return nil
}

func checkPositionArray(v *Value, depth int) error {
	if v.Kind != Array {
		return nil
	}
	if depth > 0 {
		for _, item := range v.Array {
			if err := checkPositionArray(item, depth-1); err != nil {
				return err
			}
		}
		return nil
	}
	if len(v.Array) < 2 {
		return fmt.Errorf("A position must contain two or more elements, but got `%d`", len(v.Array))
	}
	return nil
}

func decodeGeometry(v *Value) (orb.Geometry, error) {
	if err := checkPositions(v); err != nil {
		return nil, err
	}
	return decodeChecked(v)
}

func decodeChecked(v *Value) (orb.Geometry, error) {
	if v.Kind != Object {
		return nil, errors.New("Geometry must be an object")
	}
	// Rust's deserializer rejects a bbox that is not null or an array of numbers; the Go decoder would otherwise drop it.
	if bbox := v.Get("bbox"); bbox != nil && bbox.Kind != Null {
		if bbox.Kind != Array {
			return nil, errors.New("bbox must be an array of numbers")
		}
		for _, e := range bbox.Array {
			if e.Kind != Number {
				return nil, errors.New("bbox must be an array of numbers")
			}
		}
	}
	t, _ := typeMember(v)
	if t == "GeometryCollection" {
		geometries := v.Get("geometries")
		if geometries == nil || geometries.Kind != Array {
			return nil, errors.New("GeometryCollection has no geometries array")
		}
		c := orb.Collection{}
		for _, item := range geometries.Array {
			g, err := decodeChecked(item)
			if err != nil {
				return nil, err
			}
			c = append(c, g)
		}
		return c, nil
	}
	coordinates := v.Get("coordinates")
	if coordinates == nil || coordinates.Kind != Array {
		if _, known := typeMember(v); !known || !isGeometryType(t) {
			return nil, fmt.Errorf("Unsupported GeoJSON geometry type '%s'", typeOrUndefined(v))
		}
		return nil, errors.New("Geometry has no coordinates array")
	}
	switch t {
	case "Point":
		return position(coordinates)
	case "MultiPoint":
		ps, err := positions(coordinates)
		return orb.MultiPoint(ps), err
	case "LineString":
		ps, err := positions(coordinates)
		return orb.LineString(ps), err
	case "MultiLineString":
		return mapArray(coordinates, func(a *Value) (orb.LineString, error) {
			ps, err := positions(a)
			return orb.LineString(ps), err
		}, func(ls []orb.LineString) orb.Geometry { return orb.MultiLineString(ls) })
	case "Polygon":
		p, err := polygon(coordinates)
		return p, err
	case "MultiPolygon":
		return mapArray(coordinates, polygon, func(ps []orb.Polygon) orb.Geometry { return orb.MultiPolygon(ps) })
	}
	return nil, fmt.Errorf("Unsupported GeoJSON geometry type '%s'", typeOrUndefined(v))
}

func isGeometryType(t string) bool {
	switch t {
	case "Point", "MultiPoint", "LineString", "MultiLineString", "Polygon", "MultiPolygon":
		return true
	}
	return false
}

func typeOrUndefined(v *Value) string {
	if t, ok := typeMember(v); ok {
		return t
	}
	return "undefined"
}

// mapArray decodes each element of an array, which must itself be an array.
func mapArray[T any](v *Value, item func(*Value) (T, error), wrap func([]T) orb.Geometry) (orb.Geometry, error) {
	out := make([]T, 0, len(v.Array))
	for _, e := range v.Array {
		if e.Kind != Array {
			return nil, errors.New("Expected an array of coordinates")
		}
		x, err := item(e)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return wrap(out), nil
}

func polygon(v *Value) (orb.Polygon, error) {
	p := make(orb.Polygon, 0, len(v.Array))
	for _, r := range v.Array {
		if r.Kind != Array {
			return nil, errors.New("Expected an array of coordinates")
		}
		ps, err := positions(r)
		if err != nil {
			return nil, err
		}
		p = append(p, orb.Ring(ps))
	}
	return p, nil
}

func positions(v *Value) ([]orb.Point, error) {
	ps := make([]orb.Point, 0, len(v.Array))
	for _, e := range v.Array {
		p, err := position(e)
		if err != nil {
			return nil, err
		}
		ps = append(ps, p)
	}
	return ps, nil
}

func position(v *Value) (orb.Point, error) {
	if v.Kind != Array {
		return orb.Point{}, errors.New("A position must be an array")
	}
	for _, e := range v.Array {
		if e.Kind != Number {
			return orb.Point{}, errors.New("A position must contain only numbers")
		}
	}
	if len(v.Array) < 2 {
		return orb.Point{}, fmt.Errorf("A position must contain two or more elements, but got `%d`", len(v.Array))
	}
	return orb.Point{v.Array[0].Number, v.Array[1].Number}, nil
}

// OutputRecord is one computed interior point with the envelope metadata its input arrived in.
// Point is nil for no result.
type OutputRecord struct {
	Point *orb.Point
	Meta  []Member
}

// Serialize preserves the input's envelope in GeoJSON output; WKT output ignores the envelope and
// emits one line per record.
func Serialize(kind InputKind, records []OutputRecord, format OutputFormat) string {
	var b strings.Builder
	if format == WKT {
		for _, r := range records {
			b.WriteString(pointWKT(r.Point))
			b.WriteByte('\n')
		}
		return b.String()
	}
	var v *Value
	switch kind {
	case KindGeometry:
		var point *orb.Point
		if len(records) > 0 {
			point = records[0].Point
		}
		v = pointGeometry(point)
	case KindFeature:
		var record OutputRecord
		if len(records) > 0 {
			record = records[0]
		}
		v = featureFor(record)
	case KindFeatureCollection:
		features := make([]*Value, 0, len(records))
		for _, r := range records {
			features = append(features, featureFor(r))
		}
		v = &Value{Kind: Object, Object: []Member{
			{Key: "type", Value: &Value{Kind: String, String: "FeatureCollection"}},
			{Key: "features", Value: &Value{Kind: Array, Array: features}},
		}}
	}
	writeJSON(&b, v)
	b.WriteByte('\n')
	return b.String()
}

// featureFor puts type first, then the input's metadata in order, then geometry.
func featureFor(r OutputRecord) *Value {
	members := make([]Member, 0, len(r.Meta)+2)
	members = append(members, Member{Key: "type", Value: &Value{Kind: String, String: "Feature"}})
	members = append(members, r.Meta...)
	members = append(members, Member{Key: "geometry", Value: pointGeometry(r.Point)})
	return &Value{Kind: Object, Object: members}
}

func pointGeometry(p *orb.Point) *Value {
	if p == nil {
		return &Value{Kind: Null}
	}
	return &Value{Kind: Object, Object: []Member{
		{Key: "type", Value: &Value{Kind: String, String: "Point"}},
		{Key: "coordinates", Value: &Value{Kind: Array, Array: []*Value{
			{Kind: Number, Number: p[0]},
			{Kind: Number, Number: p[1]},
		}}},
	}}
}

// pointWKT writes JTS's form: a space after the type name and POINT EMPTY for no result.
// Coordinates are plain decimal, never exponential.
func pointWKT(p *orb.Point) string {
	if p == nil {
		return "POINT EMPTY"
	}
	return "POINT (" + wktNumber(p[0]) + " " + wktNumber(p[1]) + ")"
}

func wktNumber(v float64) string {
	switch {
	case math.IsInf(v, 1):
		return "inf"
	case math.IsInf(v, -1):
		return "-inf"
	case math.IsNaN(v):
		return "NaN"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// WriteOutput writes to the file at outputPath when one is given, otherwise to out.
func WriteOutput(text string, outputPath *string, out io.Writer) error {
	if outputPath != nil {
		return os.WriteFile(*outputPath, []byte(text), 0o666)
	}
	_, err := io.WriteString(out, text)
	return err
}
