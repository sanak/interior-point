// Package math holds the ported JTS math classes. Import it as jtsmath wherever the
// standard library's math is also used.
package math

// Only the subset reachable from CGAlgorithmsDD.orientationIndex is ported.
// Method bodies transcribe the Java literally: the error-free transformations depend on
// the exact operation order and on no fused multiply-add, so do not reorder or refactor.
// Every product is wrapped in float64(), which is how Go forbids fusing it into a
// neighbouring addition.

// Implements extended-precision floating-point numbers
// which maintain 106 bits (approximately 30 decimal digits) of precision.
// <p>
// A DoubleDouble uses a representation containing two double-precision values.
// A number x is represented as a pair of doubles, x.hi and x.lo,
// such that the number represented by x is x.hi + x.lo, where
// <pre>
//
//	|x.lo| &lt;= 0.5*ulp(x.hi)
//
// </pre>
// and ulp(y) means "unit in the last place of y".
// The basic arithmetic operations are implemented using
// convenient properties of IEEE-754 floating-point arithmetic.
// <p>
// The range of values which can be represented is the same as in IEEE-754.
// The precision of the representable numbers
// is twice as great as IEEE-754 double precision.
// <p>
// The correctness of the arithmetic algorithms relies on operations
// being performed with standard IEEE-754 double precision and rounding.
// <p>
// This implementation uses algorithms originally designed variously by
// Knuth, Kahan, Dekker, and Linnainmaa.
// Douglas Priest developed the first C implementation of these techniques.
// Other more recent C++ implementation are due to Keith M. Briggs and David Bailey et al.
//
// <h3>References</h3>
// <ul>
// <li>Priest, D., <i>Algorithms for Arbitrary Precision Floating Point Arithmetic</i>,
// in P. Kornerup and D. Matula, Eds., Proc. 10th Symposium on Computer Arithmetic,
// IEEE Computer Society Press, Los Alamitos, Calif., 1991.
// <li>Yozo Hida, Xiaoye S. Li and David H. Bailey,
// <i>Quad-Double Arithmetic: Algorithms, Implementation, and Application</i>,
// manuscript, Oct 2000; Lawrence Berkeley National Laboratory Report BNL-46996.
// <li>David Bailey, <i>High Precision Software Directory</i>;
// <tt>http://crd.lbl.gov/~dhbailey/mpdist/index.html</tt>
// </ul>
//
// @jts DD
type DD struct {
	// The high-order component of the double-double precision value.
	hi float64
	// The low-order component of the double-double precision value.
	lo float64
}

// The value to split a double-precision value on during multiplication
// @jts DD#SPLIT
const split float64 = 134217729.0 // 2^27+1, for IEEE double

// Converts the <tt>double</tt> argument to a DoubleDouble number.
//
// @param x a numeric value
// @return the extended precision version of the value
// @jts DD#valueOf(double)
func ValueOfDouble(x float64) *DD {
	return newDD(x)
}

// Creates a new DoubleDouble with value x.
//
// @param x the value to initialize
// @jts DD#DD(double)
func newDD(x float64) *DD {
	dd := &DD{}
	dd.initDouble(x)
	return dd
}

// @jts DD#init(double)
func (d *DD) initDouble(x float64) {
	d.hi = x
	d.lo = 0.0
}

// @jts DD#init(double,double)
func (d *DD) initDoubleDouble(hi, lo float64) {
	d.hi = hi
	d.lo = lo
}

// Adds the argument to the value of <tt>this</tt>.
// To prevent altering constants,
// this method <b>must only</b> be used on values known to
// be newly created.
//
// @param y the addend
// @return this object, increased by y
// @jts DD#selfAdd(double)
func (d *DD) SelfAddDouble(y float64) *DD {
	// Java's `H`, `S`, `T` and `C` become `bigH` etc.: Go would export a capital initial.
	bigS := d.hi + y
	e := bigS - d.hi
	s := bigS - e
	s = (y - e) + (d.hi - s)
	f := s + d.lo
	bigH := bigS + f
	h := f + (bigS - bigH)
	d.hi = bigH + h
	d.lo = h + (bigH - d.hi)
	return d
}

// @jts DD#selfAdd(double,double)
func (d *DD) selfAddDoubleDouble(yhi, ylo float64) *DD {
	bigS := d.hi + yhi
	bigT := d.lo + ylo
	e := bigS - d.hi
	f := bigT - d.lo
	s := bigS - e
	t := bigT - f
	s = (yhi - e) + (d.hi - s)
	t = (ylo - f) + (d.lo - t)
	e = s + bigT
	bigH := bigS + e
	h := e + (bigS - bigH)
	e = t + h
	zhi := bigH + e
	zlo := e + (bigH - zhi)
	d.initDoubleDouble(zhi, zlo)
	return d
}

// Subtracts the argument from the value of <tt>this</tt>.
// To prevent altering constants,
// this method <b>must only</b> be used on values known to
// be newly created.
//
// @param y the addend
// @return this object, decreased by y
// @jts DD#selfSubtract(DD)
// @jts-deviate Java guards with `if (isNaN()) return this;` before delegating.
//
//	It is unobservable here: NaN reaches both components, so `signum()` returns 0 either way.
func (d *DD) SelfSubtractDD(y *DD) *DD {
	return d.selfAddDoubleDouble(-y.hi, -y.lo)
}

// Multiplies this object by the argument, returning <tt>this</tt>.
// To prevent altering constants,
// this method <b>must only</b> be used on values known to
// be newly created.
//
// @param y the value to multiply by
// @return this object, multiplied by y
// @jts DD#selfMultiply(DD)
func (d *DD) SelfMultiplyDD(y *DD) *DD {
	return d.selfMultiplyDoubleDouble(y.hi, y.lo)
}

// @jts DD#selfMultiply(double,double)
func (d *DD) selfMultiplyDoubleDouble(yhi, ylo float64) *DD {
	bigC := float64(split * d.hi)
	hx := bigC - d.hi
	c := float64(split * yhi)
	hx = bigC - hx
	tx := d.hi - hx
	hy := c - yhi
	bigC = float64(d.hi * yhi)
	hy = c - hy
	ty := yhi - hy
	c = float64(float64(float64(float64(float64(hx*hy)-bigC)+float64(hx*ty))+float64(tx*hy))+float64(tx*ty)) +
		(float64(d.hi*ylo) + float64(d.lo*yhi))
	zhi := bigC + c
	hx = bigC - zhi
	zlo := c + hx
	d.initDoubleDouble(zhi, zlo)
	return d
}

// Returns an integer indicating the sign of this value.
// <ul>
// <li>if this value is &gt; 0, returns 1
// <li>if this value is &lt; 0, returns -1
// <li>if this value is = 0, returns 0
// <li>if this value is NaN, returns 0
// </ul>
//
// @return an integer indicating the sign of this value
// @jts DD#signum()
func (d *DD) Signum() int {
	if d.hi > 0 {
		return 1
	}
	if d.hi < 0 {
		return -1
	}
	if d.lo > 0 {
		return 1
	}
	if d.lo < 0 {
		return -1
	}
	return 0
}
