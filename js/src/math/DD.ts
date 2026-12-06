// Only the subset reachable from CGAlgorithmsDD.orientationIndex is ported.
// Method bodies transcribe the Java literally: the error-free transformations depend on
// the exact operation order and on no fused multiply-add, so do not reorder or refactor.
/**
 * Implements extended-precision floating-point numbers
 * which maintain 106 bits (approximately 30 decimal digits) of precision.
 * <p>
 * A DoubleDouble uses a representation containing two double-precision values.
 * A number x is represented as a pair of doubles, x.hi and x.lo,
 * such that the number represented by x is x.hi + x.lo, where
 * <pre>
 *    |x.lo| &lt;= 0.5*ulp(x.hi)
 * </pre>
 * and ulp(y) means "unit in the last place of y".
 * The basic arithmetic operations are implemented using
 * convenient properties of IEEE-754 floating-point arithmetic.
 * <p>
 * The range of values which can be represented is the same as in IEEE-754.
 * The precision of the representable numbers
 * is twice as great as IEEE-754 double precision.
 * <p>
 * The correctness of the arithmetic algorithms relies on operations
 * being performed with standard IEEE-754 double precision and rounding.
 * <p>
 * This implementation uses algorithms originally designed variously by
 * Knuth, Kahan, Dekker, and Linnainmaa.
 * Douglas Priest developed the first C implementation of these techniques.
 * Other more recent C++ implementation are due to Keith M. Briggs and David Bailey et al.
 *
 * <h3>References</h3>
 * <ul>
 * <li>Priest, D., <i>Algorithms for Arbitrary Precision Floating Point Arithmetic</i>,
 * in P. Kornerup and D. Matula, Eds., Proc. 10th Symposium on Computer Arithmetic,
 * IEEE Computer Society Press, Los Alamitos, Calif., 1991.
 * <li>Yozo Hida, Xiaoye S. Li and David H. Bailey,
 * <i>Quad-Double Arithmetic: Algorithms, Implementation, and Application</i>,
 * manuscript, Oct 2000; Lawrence Berkeley National Laboratory Report BNL-46996.
 * <li>David Bailey, <i>High Precision Software Directory</i>;
 * <tt>http://crd.lbl.gov/~dhbailey/mpdist/index.html</tt>
 * </ul>
 *
 * @jts DD
 */
export class DD {
  /**
   * The value to split a double-precision value on during multiplication
   * @jts DD#SPLIT
   */
  private static readonly SPLIT = 134217729.0; // 2^27+1, for IEEE double

  /**
   * The high-order component of the double-double precision value.
   */
  private hi = 0.0;

  /**
   * The low-order component of the double-double precision value.
   */
  private lo = 0.0;

  /**
   * Converts the <tt>double</tt> argument to a DoubleDouble number.
   *
   * @param x a numeric value
   * @return the extended precision version of the value
   * @jts DD#valueOf(double)
   */
  static valueOfDouble(x: number): DD {
    return new DD(x);
  }

  /**
   * Creates a new DoubleDouble with value x.
   *
   * @param x the value to initialize
   * @jts DD#DD(double)
   */
  constructor(x: number) {
    this.initDouble(x);
  }

  /** @jts DD#init(double) */
  private initDouble(x: number): void {
    this.hi = x;
    this.lo = 0.0;
  }

  /** @jts DD#init(double,double) */
  private initDoubleDouble(hi: number, lo: number): void {
    this.hi = hi;
    this.lo = lo;
  }

  /**
   * Adds the argument to the value of <tt>this</tt>.
   * To prevent altering constants,
   * this method <b>must only</b> be used on values known to
   * be newly created.
   *
   * @param y the addend
   * @return this object, increased by y
   * @jts DD#selfAdd(double)
   */
  selfAddDouble(y: number): DD {
    // Locals are declared at first assignment (for `prefer-const`) rather than up front as in Java.
    const S = this.hi + y;
    const e = S - this.hi;
    let s = S - e;
    s = y - e + (this.hi - s);
    const f = s + this.lo;
    const H = S + f;
    const h = f + (S - H);
    this.hi = H + h;
    this.lo = h + (H - this.hi);
    return this;
  }

  /** @jts DD#selfAdd(double,double) */
  private selfAddDoubleDouble(yhi: number, ylo: number): DD {
    const S = this.hi + yhi;
    const T = this.lo + ylo;
    let e = S - this.hi;
    const f = T - this.lo;
    let s = S - e;
    let t = T - f;
    s = yhi - e + (this.hi - s);
    t = ylo - f + (this.lo - t);
    e = s + T;
    const H = S + e;
    const h = e + (S - H);
    e = t + h;
    const zhi = H + e;
    const zlo = e + (H - zhi);
    this.initDoubleDouble(zhi, zlo);
    return this;
  }

  /**
   * Subtracts the argument from the value of <tt>this</tt>.
   * To prevent altering constants,
   * this method <b>must only</b> be used on values known to
   * be newly created.
   *
   * @param y the addend
   * @return this object, decreased by y
   * @jts DD#selfSubtract(DD)
   * @jts-deviate Java guards with `if (isNaN()) return this;` before delegating.
   *   It is unobservable here: NaN reaches both components, so `signum()` returns 0 either way.
   */
  selfSubtractDD(y: DD): DD {
    return this.selfAddDoubleDouble(-y.hi, -y.lo);
  }

  /**
   * Multiplies this object by the argument, returning <tt>this</tt>.
   * To prevent altering constants,
   * this method <b>must only</b> be used on values known to
   * be newly created.
   *
   * @param y the value to multiply by
   * @return this object, multiplied by y
   * @jts DD#selfMultiply(DD)
   */
  selfMultiplyDD(y: DD): DD {
    return this.selfMultiplyDoubleDouble(y.hi, y.lo);
  }

  /** @jts DD#selfMultiply(double,double) */
  private selfMultiplyDoubleDouble(yhi: number, ylo: number): DD {
    let C = DD.SPLIT * this.hi;
    let hx = C - this.hi;
    let c = DD.SPLIT * yhi;
    hx = C - hx;
    const tx = this.hi - hx;
    let hy = c - yhi;
    C = this.hi * yhi;
    hy = c - hy;
    const ty = yhi - hy;
    // Prettier drops Java's redundant left-associative parentheses; evaluation order is unchanged.
    c = hx * hy - C + hx * ty + tx * hy + tx * ty + (this.hi * ylo + this.lo * yhi);
    const zhi = C + c;
    hx = C - zhi;
    const zlo = c + hx;
    this.initDoubleDouble(zhi, zlo);
    return this;
  }

  /**
   * Returns an integer indicating the sign of this value.
   * <ul>
   * <li>if this value is &gt; 0, returns 1
   * <li>if this value is &lt; 0, returns -1
   * <li>if this value is = 0, returns 0
   * <li>if this value is NaN, returns 0
   * </ul>
   *
   * @return an integer indicating the sign of this value
   * @jts DD#signum()
   */
  signum(): number {
    if (this.hi > 0) return 1;
    if (this.hi < 0) return -1;
    if (this.lo > 0) return 1;
    if (this.lo < 0) return -1;
    return 0;
  }
}
