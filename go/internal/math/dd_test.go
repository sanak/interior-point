package math

import (
	stdmath "math"
	"testing"
)

// Reproduces CGAlgorithmsDD's unrolled 2x2 determinant.
func det(ax, ay, bx, by float64) int {
	a := ValueOfDouble(ax)
	b := ValueOfDouble(by)
	c := ValueOfDouble(ay)
	d := ValueOfDouble(bx)
	a.SelfMultiplyDD(b)
	c.SelfMultiplyDD(d)
	a.SelfSubtractDD(c)
	return a.Signum()
}

func TestRepresentsAPlainDoubleExactly(t *testing.T) {
	if ValueOfDouble(0.0).Signum() != 0 {
		t.Error("0.0")
	}
	if ValueOfDouble(1.5).Signum() != 1 {
		t.Error("1.5")
	}
	if ValueOfDouble(-1.5).Signum() != -1 {
		t.Error("-1.5")
	}
}

func TestKeepsTheSignOfADeterminantThatCancelsInPlainF64(t *testing.T) {
	// With e = 2^-52 every input is exactly representable and the true
	// determinant is (1+e)^2 - (1+2e) = e^2 = 2^-104: positive, but far below
	// the ulp of the products, so plain float64 rounds it away. Real JTS DD reports 1.
	e := stdmath.Pow(2.0, -52)
	ax, ay, bx, by := 1.0+e, 1.0, 1.0+2.0*e, 1.0+e
	if float64(ax*by)-float64(ay*bx) != 0.0 {
		t.Error("plain float64 should cancel to 0")
	}
	if got := det(ax, ay, bx, by); got != 1 {
		t.Errorf("det = %d, want 1", got)
	}
}

func TestTreatsADeterminantOfFourIdenticalValuesAsCollinear(t *testing.T) {
	// At 1e17 the ulp is 16, so 1e17+1, +2 and +3 all collapse onto 1e17 and
	// the true determinant really is 0. DD must not invent a sign.
	v := 1e17
	if v+1.0 != 1e17 {
		t.Error("1e17+1 should collapse")
	}
	if got := det(1e17, v+1.0, v+2.0, v+3.0); got != 0 {
		t.Errorf("det = %d, want 0", got)
	}
}

func TestAddsWithoutLosingTheLowOrderComponent(t *testing.T) {
	tiny := 1e-30
	if (1.0+tiny)-1.0 != 0.0 {
		t.Error("plain float64 should lose the low part")
	}
	dd := ValueOfDouble(1.0)
	dd.SelfAddDouble(tiny)
	dd.SelfSubtractDD(ValueOfDouble(1.0))
	if dd.Signum() != 1 {
		t.Errorf("signum = %d, want 1", dd.Signum())
	}
}
