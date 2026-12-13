package utils

import (
	"strings"
	"testing"

	"github.com/paulmach/orb"
)

const fixtures = "../../../upstream/jts/resources/testxml/general/"

func TestParsesAll24InteriorPointCases(t *testing.T) {
	cases := ParseXMLTestCases(fixtures+"TestInteriorPoint.xml", "getInteriorPoint")
	if len(cases) != 24 {
		t.Fatalf("got %d cases, want 24", len(cases))
	}
	if cases[0].Desc != "P - empty" {
		t.Errorf("desc = %q", cases[0].Desc)
	}
	if cases[0].Input != nil {
		t.Errorf("input = %v, want nil", cases[0].Input)
	}
	if cases[0].Expected != nil {
		t.Errorf("expected = %v, want nil", cases[0].Expected)
	}
}

func TestParsesAll38CentroidCases(t *testing.T) {
	cases := ParseXMLTestCases(fixtures+"TestCentroid.xml", "getCentroid")
	if len(cases) != 38 {
		t.Fatalf("got %d cases, want 38", len(cases))
	}
	if cases[1].Expected == nil || *cases[1].Expected != (orb.Point{10, 10}) {
		t.Errorf("expected = %v, want [10 10]", cases[1].Expected)
	}
}

func TestRejectsAFixtureWhoseOpDoesNotMatch(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected a panic")
		}
		if !strings.Contains(r.(string), "getCentroid") {
			t.Errorf("panic = %v, want it to mention getCentroid", r)
		}
	}()
	ParseXMLTestCases(fixtures+"TestCentroid.xml", "getInteriorPoint")
}
