// Package wkt is a small WKT reader for the tests and the CLI. It accepts what the
// Rust and TypeScript CLIs accept and does not close rings.
package wkt

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/paulmach/orb"
)

type parser struct {
	s   string
	pos int
	dim int // numbers per position

	depth int // GEOMETRYCOLLECTION levels being read
}

// maxNesting is the deepest GEOMETRYCOLLECTION nesting Read accepts.
const maxNesting = 128

// Read parses one WKT geometry. Text after the geometry is ignored. POINT EMPTY
// reads as an empty MultiPoint, because orb cannot hold an empty Point.
func Read(text string) (orb.Geometry, error) {
	p := &parser{s: text}
	return p.geometry()
}

func (p *parser) errf(format string, args ...any) error {
	return fmt.Errorf("wkt: %s at offset %d", fmt.Sprintf(format, args...), p.pos)
}

func (p *parser) skipSpace() {
	for p.pos < len(p.s) {
		switch p.s[p.pos] {
		case ' ', '\t', '\n', '\r':
			p.pos++
		default:
			return
		}
	}
}

func upper(c byte) byte {
	if c >= 'a' && c <= 'z' {
		return c - 'a' + 'A'
	}
	return c
}

// word reads a run of letters, upper-cased.
func (p *parser) word() string {
	p.skipSpace()
	start := p.pos
	for p.pos < len(p.s) {
		c := upper(p.s[p.pos])
		if c < 'A' || c > 'Z' {
			break
		}
		p.pos++
	}
	b := []byte(p.s[start:p.pos])
	for i := range b {
		b[i] = upper(b[i])
	}
	return string(b)
}

func (p *parser) peek() byte {
	p.skipSpace()
	if p.pos < len(p.s) {
		return p.s[p.pos]
	}
	return 0
}

func (p *parser) expect(c byte) error {
	if p.peek() != c {
		return p.errf("expected %q", c)
	}
	p.pos++
	return nil
}

// emptyOrOpen consumes EMPTY and reports true, or consumes "(" and reports false.
func (p *parser) emptyOrOpen() (bool, error) {
	if c := p.peek(); c == '(' {
		p.pos++
		return false, nil
	} else if c == 'E' || c == 'e' {
		save := p.pos
		if p.word() == "EMPTY" {
			return true, nil
		}
		p.pos = save
	}
	return false, p.errf("expected EMPTY or \"(\"")
}

// list parses "item, item, ..." up to and including the closing parenthesis.
func (p *parser) list(item func() error) error {
	for {
		if err := item(); err != nil {
			return err
		}
		switch p.peek() {
		case ',':
			p.pos++
		case ')':
			p.pos++
			return nil
		default:
			return p.errf("expected \",\" or \")\"")
		}
	}
}

func (p *parser) geometry() (orb.Geometry, error) {
	kind := p.word()
	switch kind {
	case "POINT", "LINESTRING", "POLYGON", "MULTIPOINT", "MULTILINESTRING", "MULTIPOLYGON", "GEOMETRYCOLLECTION":
	default:
		return nil, p.errf("unknown geometry type %q", kind)
	}
	save := p.pos
	switch p.word() {
	case "Z", "M":
		p.dim = 3
	case "ZM":
		p.dim = 4
	default:
		p.pos = save
		p.dim = 2
	}
	switch kind {
	case "POINT":
		empty, err := p.emptyOrOpen()
		if err != nil {
			return nil, err
		}
		if empty {
			return orb.MultiPoint{}, nil
		}
		pt, err := p.position()
		if err != nil {
			return nil, err
		}
		return pt, p.expect(')')
	case "LINESTRING":
		return p.lineString()
	case "POLYGON":
		return p.polygon()
	case "MULTIPOINT":
		empty, err := p.emptyOrOpen()
		if err != nil {
			return nil, err
		}
		mp := orb.MultiPoint{}
		if empty {
			return mp, nil
		}
		err = p.list(func() error {
			paren := p.peek() == '('
			if paren {
				p.pos++
			}
			pt, err := p.position()
			if err != nil {
				return err
			}
			mp = append(mp, pt)
			if paren {
				return p.expect(')')
			}
			return nil
		})
		return mp, err
	case "MULTILINESTRING":
		empty, err := p.emptyOrOpen()
		if err != nil {
			return nil, err
		}
		ml := orb.MultiLineString{}
		if empty {
			return ml, nil
		}
		err = p.list(func() error {
			ls, err := p.lineString()
			if err != nil {
				return err
			}
			ml = append(ml, ls)
			return nil
		})
		return ml, err
	case "MULTIPOLYGON":
		empty, err := p.emptyOrOpen()
		if err != nil {
			return nil, err
		}
		mpoly := orb.MultiPolygon{}
		if empty {
			return mpoly, nil
		}
		err = p.list(func() error {
			poly, err := p.polygon()
			if err != nil {
				return err
			}
			mpoly = append(mpoly, poly)
			return nil
		})
		return mpoly, err
	default: // GEOMETRYCOLLECTION
		p.depth++
		defer func() { p.depth-- }()
		if p.depth > maxNesting {
			return nil, p.errf("GEOMETRYCOLLECTION nested deeper than %d", maxNesting)
		}
		empty, err := p.emptyOrOpen()
		if err != nil {
			return nil, err
		}
		c := orb.Collection{}
		if empty {
			return c, nil
		}
		err = p.list(func() error {
			g, err := p.geometry()
			if err != nil {
				return err
			}
			c = append(c, g)
			return nil
		})
		return c, err
	}
}

func (p *parser) lineString() (orb.LineString, error) {
	empty, err := p.emptyOrOpen()
	if err != nil {
		return nil, err
	}
	ls := orb.LineString{}
	if empty {
		return ls, nil
	}
	err = p.list(func() error {
		pt, err := p.position()
		if err != nil {
			return err
		}
		ls = append(ls, pt)
		return nil
	})
	return ls, err
}

func (p *parser) polygon() (orb.Polygon, error) {
	empty, err := p.emptyOrOpen()
	if err != nil {
		return nil, err
	}
	poly := orb.Polygon{}
	if empty {
		return poly, nil
	}
	err = p.list(func() error {
		ls, err := p.lineString()
		if err != nil {
			return err
		}
		poly = append(poly, orb.Ring(ls))
		return nil
	})
	return poly, err
}

// position reads exactly p.dim numbers and keeps the first two.
func (p *parser) position() (orb.Point, error) {
	var pt orb.Point
	for i := 0; i < p.dim; i++ {
		v, err := p.number()
		if err != nil {
			return pt, err
		}
		if i < 2 {
			pt[i] = v
		}
	}
	return pt, nil
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// number matches [+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?
func (p *parser) number() (float64, error) {
	p.skipSpace()
	s := p.s
	i := p.pos
	start := i
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := i
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	if i > digits {
		if i < len(s) && s[i] == '.' {
			i++
			for i < len(s) && isDigit(s[i]) {
				i++
			}
		}
	} else if i+1 < len(s) && s[i] == '.' && isDigit(s[i+1]) {
		i++
		for i < len(s) && isDigit(s[i]) {
			i++
		}
	} else {
		return 0, p.errf("expected a number")
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		if j < len(s) && isDigit(s[j]) {
			for j < len(s) && isDigit(s[j]) {
				j++
			}
			i = j
		}
	}
	v, err := strconv.ParseFloat(s[start:i], 64)
	if err != nil && !(errors.Is(err, strconv.ErrRange) && math.IsInf(v, 0)) {
		return 0, p.errf("bad number %q", s[start:i])
	}
	// A number ends at a separator, so "1-2" and "1.5.5" are not two numbers.
	if i < len(s) {
		switch s[i] {
		case ' ', '\t', '\n', '\r', '\f', '\v', ',', ')':
		default:
			return 0, p.errf("expected a separator after %q", s[start:i])
		}
	}
	p.pos = i
	return v, nil
}
