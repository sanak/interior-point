// Package utils holds the helpers the ported tests and benchmarks share: the JTS XML fixture
// parser and the SineStar polygon generator.
package utils

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/paulmach/orb"

	"github.com/sanak/interior-point/go/internal/adapter"
	"github.com/sanak/interior-point/go/internal/wkt"
)

// XMLTestCase is one <case> of a JTS test XML file. Input is nil for a top-level EMPTY
// geometry, and Expected is nil for POINT EMPTY.
type XMLTestCase struct {
	Desc     string
	Input    orb.Geometry
	Expected *orb.Point
}

// ReadWKT parses a WKT string, panicking on error, and closes open polygon rings.
func ReadWKT(text string) orb.Geometry {
	geom, err := wkt.Read(text)
	if err != nil {
		panic(fmt.Sprintf("invalid WKT %q: %v", text, err))
	}
	return adapter.Normalize(geom)
}

// normalizeWKT normalizes whitespace in WKT: collapse newlines, tabs, and multiple spaces into
// single spaces.
func normalizeWKT(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// stripMultiEmpty removes EMPTY members from MULTI* WKT strings.
// Rust's `wkt` crate cannot parse `MULTIPOINT((0 0), EMPTY)` etc.; the Go reader accepts more,
// but the preprocessing stays so that both ports read the same fixtures the same way.
func stripMultiEmpty(text string) string {
	upper := strings.ToUpper(strings.TrimSpace(text))
	if !strings.HasPrefix(upper, "MULTI") {
		return text
	}
	// After whitespace normalization, ", EMPTY" is the only pattern to match
	result := text
	for {
		pos := strings.Index(strings.ToUpper(result), ", EMPTY")
		if pos < 0 {
			return result
		}
		result = result[:pos] + result[pos+7:]
	}
}

// parseWKTGeometry parses a WKT string into a geometry, returning nil for EMPTY geometries.
func parseWKTGeometry(text string) orb.Geometry {
	normalized := normalizeWKT(text)
	// Check for top-level EMPTY (e.g. "POINT EMPTY", "POLYGON EMPTY")
	upper := strings.ToUpper(normalized)
	if strings.HasSuffix(upper, " EMPTY") && !strings.Contains(upper, "(") {
		return nil
	}
	return ReadWKT(stripMultiEmpty(normalized))
}

// parseExpectedPoint parses a POINT WKT into a point, returning nil for POINT EMPTY.
func parseExpectedPoint(text string) *orb.Point {
	normalized := normalizeWKT(text)
	if strings.ToUpper(normalized) == "POINT EMPTY" {
		return nil
	}
	// Parse "POINT (x y)" or "POINT(x y)"
	inner := strings.TrimSpace(normalized)
	inner = strings.TrimPrefix(inner, "POINT")
	inner = strings.TrimSpace(inner)
	inner = strings.TrimPrefix(inner, "(")
	inner = strings.TrimSuffix(inner, ")")
	parts := strings.Fields(strings.TrimSpace(inner))
	x, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		panic(err)
	}
	y, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		panic(err)
	}
	return &orb.Point{x, y}
}

// ParseXMLTestCases parses a JTS test XML file and returns the cases for the named operation.
// It panics on an I/O or parse failure.
//
//	path  the fixture to read
//	op    the expected <op name="…">; every case must use it
func ParseXMLTestCases(path, op string) []XMLTestCase {
	file, err := os.Open(path)
	if err != nil {
		panic(fmt.Sprintf("Failed to read %s: %v", path, err))
	}
	defer file.Close()
	decoder := xml.NewDecoder(file)

	var cases []XMLTestCase
	inCase := false
	currentTag := ""
	var desc, inputWKT, expectedWKT strings.Builder
	opName := ""

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(fmt.Sprintf("XML parse error: %v", err))
		}
		switch e := token.(type) {
		case xml.StartElement:
			name := e.Name.Local
			switch {
			case name == "case":
				inCase = true
				desc.Reset()
				inputWKT.Reset()
				expectedWKT.Reset()
				opName = ""
			case (name == "desc" || name == "a") && inCase:
				currentTag = name
			case name == "op" && inCase:
				for _, attr := range e.Attr {
					if attr.Name.Local == "name" {
						opName = attr.Value
					}
				}
				currentTag = name
			}
		case xml.CharData:
			if inCase {
				switch currentTag {
				case "desc":
					desc.Write(e)
				case "a":
					inputWKT.Write(e)
				case "op":
					expectedWKT.Write(e)
				}
			}
		case xml.EndElement:
			name := e.Name.Local
			if name == "case" && inCase {
				if opName != op {
					panic(fmt.Sprintf("%s: case %q uses op %s, expected %s",
						path, strings.TrimSpace(desc.String()), opName, op))
				}
				cases = append(cases, XMLTestCase{
					Desc:     strings.TrimSpace(desc.String()),
					Input:    parseWKTGeometry(inputWKT.String()),
					Expected: parseExpectedPoint(expectedWKT.String()),
				})
				inCase = false
			}
			if name == currentTag {
				currentTag = ""
			}
		}
	}

	return cases
}
