// @jts-adapter JTSOpCmd — jtsop (org.locationtech.jtstest.cmd.JTSOpCmd) is the prior art for this CLI's surface; the code is original, nothing is ported.
package cli

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

func TestParseJSONKeepsMemberOrderAndLastDuplicate(t *testing.T) {
	v, err := ParseJSON(`{"b":1,"a":2,"b":3}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Object) != 2 || v.Object[0].Key != "b" || v.Object[1].Key != "a" {
		t.Fatalf("members = %+v", v.Object)
	}
	if got := v.Get("b").Number; got != 3 {
		t.Errorf("b = %v, want 3", got)
	}
	if v.Get("zz") != nil || v.Get("a").Get("x") != nil {
		t.Error("Get must be nil for a missing key or a non-object")
	}
}

func TestParseJSONRejects(t *testing.T) {
	for _, in := range []string{
		`{"a":1} x`, `{"a":1,}`, `{"a":01}`, `{"a":+1}`, `{"a":NaN}`, `{"a":1e400}`,
		`{"a":"\ud800"}`, `{"s":"\udc00"}`, `{"s":"\ud800\u0041"}`, `{"s":"\ud800A"}`, `{"a":"` + "\x01" + `"}`, `{/*c*/"a":1}`, `{"a":1}` + "\v",
	} {
		if _, err := ParseJSON(in); err == nil {
			t.Errorf("ParseJSON(%q) succeeded, want an error", in)
		}
	}
}

func TestParseJSONDepthLimit(t *testing.T) {
	nested := func(n int) string {
		return `{"a":` + strings.Repeat("[", n) + strings.Repeat("]", n) + `}`
	}
	if _, err := ParseJSON(nested(126)); err != nil {
		t.Errorf("126 nested arrays: %v", err)
	}
	if _, err := ParseJSON(nested(127)); err == nil {
		t.Error("127 nested arrays parsed, want an error")
	}
}

func TestParseJSONSurrogatePair(t *testing.T) {
	v, err := ParseJSON(`{"s":"\ud83d\ude00"}`)
	if err != nil {
		t.Fatal(err)
	}
	if got := v.Get("s").String; got != "😀" {
		t.Errorf("s = %q", got)
	}
}

func roundTrip(t *testing.T, in string) string {
	t.Helper()
	v, err := ParseJSON(in)
	if err != nil {
		t.Fatalf("ParseJSON(%q): %v", in, err)
	}
	var b strings.Builder
	writeJSON(&b, v)
	return b.String()
}

func TestWriteJSONEscapesLikeJSONStringify(t *testing.T) {
	in := `{"s":"\"\\\/\u0001\u001f\u007f <>&é"}`
	want := `{"s":"\"\\/\u0001\u001f` + "\x7f " + `<>&é"}`
	if got := roundTrip(t, in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := roundTrip(t, `{"s":"\b\f\n\r\t"}`); got != `{"s":"\b\f\n\r\t"}` {
		t.Errorf("control escapes: %q", got)
	}
	for _, s := range []string{"true", "false", "null", "[]", "{}"} {
		if got := roundTrip(t, s); got != s {
			t.Errorf("round trip %q = %q", s, got)
		}
	}
}

func TestJSONNumber(t *testing.T) {
	for _, c := range [][2]string{
		{"1186772172624852.2", "1186772172624852.2"},
		{"-7.464683915807455e-51", "-7.464683915807455e-51"},
		{"1e21", "1e+21"},
		{"1e-7", "1e-7"},
		{"0.000001", "0.000001"},
		{"1.2345678901234568e22", "1.2345678901234568e+22"},
		{"100", "100"},
		{"2.5", "2.5"},
		{"-0.0", "0"},
		{"NaN", "null"},
		{"+Inf", "null"},
	} {
		f, err := strconv.ParseFloat(c[0], 64)
		if err != nil {
			t.Fatal(err)
		}
		if got := jsonNumber(f); got != c[1] {
			t.Errorf("jsonNumber(%s) = %s, want %s", c[0], got, c[1])
		}
	}
	if jsonNumber(math.Inf(-1)) != "null" {
		t.Error("-Inf must be null")
	}
}
