---@meta

error("DO NOT REQUIRE THIS FILE")


---@class math
math = {}


-- Abs returns the absolute value of x.
-- 
-- Special cases are:
-- 
-- 	Abs(±Inf) = +Inf
-- 	Abs(NaN) = NaN

---Abs
---func(float64) float64
-- Abs returns the absolute value of x.
-- 
-- Special cases are:
-- 
-- 	Abs(±Inf) = +Inf
-- 	Abs(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Abs(x) end


-- Acos returns the arccosine, in radians, of x.
-- 
-- Special case is:
-- 
-- 	Acos(x) = NaN if x < -1 or x > 1

---Acos
---func(float64) float64
-- Acos returns the arccosine, in radians, of x.
-- 
-- Special case is:
-- 
-- 	Acos(x) = NaN if x < -1 or x > 1
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Acos(x) end


-- Acosh returns the inverse hyperbolic cosine of x.
-- 
-- Special cases are:
-- 
-- 	Acosh(+Inf) = +Inf
-- 	Acosh(x) = NaN if x < 1
-- 	Acosh(NaN) = NaN

---Acosh
---func(float64) float64
-- Acosh returns the inverse hyperbolic cosine of x.
-- 
-- Special cases are:
-- 
-- 	Acosh(+Inf) = +Inf
-- 	Acosh(x) = NaN if x < 1
-- 	Acosh(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Acosh(x) end


-- Asin returns the arcsine, in radians, of x.
-- 
-- Special cases are:
-- 
-- 	Asin(±0) = ±0
-- 	Asin(x) = NaN if x < -1 or x > 1

---Asin
---func(float64) float64
-- Asin returns the arcsine, in radians, of x.
-- 
-- Special cases are:
-- 
-- 	Asin(±0) = ±0
-- 	Asin(x) = NaN if x < -1 or x > 1
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Asin(x) end


-- Asinh returns the inverse hyperbolic sine of x.
-- 
-- Special cases are:
-- 
-- 	Asinh(±0) = ±0
-- 	Asinh(±Inf) = ±Inf
-- 	Asinh(NaN) = NaN

---Asinh
---func(float64) float64
-- Asinh returns the inverse hyperbolic sine of x.
-- 
-- Special cases are:
-- 
-- 	Asinh(±0) = ±0
-- 	Asinh(±Inf) = ±Inf
-- 	Asinh(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Asinh(x) end


-- Atan returns the arctangent, in radians, of x.
-- 
-- Special cases are:
-- 
-- 	Atan(±0) = ±0
-- 	Atan(±Inf) = ±Pi/2

---Atan
---func(float64) float64
-- Atan returns the arctangent, in radians, of x.
-- 
-- Special cases are:
-- 
-- 	Atan(±0) = ±0
-- 	Atan(±Inf) = ±Pi/2
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Atan(x) end


-- Atan2 returns the arc tangent of y/x, using
-- the signs of the two to determine the quadrant
-- of the return value.
-- 
-- Special cases are (in order):
-- 
-- 	Atan2(y, NaN) = NaN
-- 	Atan2(NaN, x) = NaN
-- 	Atan2(+0, x>=0) = +0
-- 	Atan2(-0, x>=0) = -0
-- 	Atan2(+0, x<=-0) = +Pi
-- 	Atan2(-0, x<=-0) = -Pi
-- 	Atan2(y>0, 0) = +Pi/2
-- 	Atan2(y<0, 0) = -Pi/2
-- 	Atan2(+Inf, +Inf) = +Pi/4
-- 	Atan2(-Inf, +Inf) = -Pi/4
-- 	Atan2(+Inf, -Inf) = 3Pi/4
-- 	Atan2(-Inf, -Inf) = -3Pi/4
-- 	Atan2(y, +Inf) = 0
-- 	Atan2(y>0, -Inf) = +Pi
-- 	Atan2(y<0, -Inf) = -Pi
-- 	Atan2(+Inf, x) = +Pi/2
-- 	Atan2(-Inf, x) = -Pi/2

---Atan2
---func(float64, float64) float64
-- Atan2 returns the arc tangent of y/x, using
-- the signs of the two to determine the quadrant
-- of the return value.
-- 
-- Special cases are (in order):
-- 
-- 	Atan2(y, NaN) = NaN
-- 	Atan2(NaN, x) = NaN
-- 	Atan2(+0, x>=0) = +0
-- 	Atan2(-0, x>=0) = -0
-- 	Atan2(+0, x<=-0) = +Pi
-- 	Atan2(-0, x<=-0) = -Pi
-- 	Atan2(y>0, 0) = +Pi/2
-- 	Atan2(y<0, 0) = -Pi/2
-- 	Atan2(+Inf, +Inf) = +Pi/4
-- 	Atan2(-Inf, +Inf) = -Pi/4
-- 	Atan2(+Inf, -Inf) = 3Pi/4
-- 	Atan2(-Inf, -Inf) = -3Pi/4
-- 	Atan2(y, +Inf) = 0
-- 	Atan2(y>0, -Inf) = +Pi
-- 	Atan2(y<0, -Inf) = -Pi
-- 	Atan2(+Inf, x) = +Pi/2
-- 	Atan2(-Inf, x) = -Pi/2
---@param y number|any "float64"
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Atan2(y, x) end


-- Atanh returns the inverse hyperbolic tangent of x.
-- 
-- Special cases are:
-- 
-- 	Atanh(1) = +Inf
-- 	Atanh(±0) = ±0
-- 	Atanh(-1) = -Inf
-- 	Atanh(x) = NaN if x < -1 or x > 1
-- 	Atanh(NaN) = NaN

---Atanh
---func(float64) float64
-- Atanh returns the inverse hyperbolic tangent of x.
-- 
-- Special cases are:
-- 
-- 	Atanh(1) = +Inf
-- 	Atanh(±0) = ±0
-- 	Atanh(-1) = -Inf
-- 	Atanh(x) = NaN if x < -1 or x > 1
-- 	Atanh(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Atanh(x) end


-- Cbrt returns the cube root of x.
-- 
-- Special cases are:
-- 
-- 	Cbrt(±0) = ±0
-- 	Cbrt(±Inf) = ±Inf
-- 	Cbrt(NaN) = NaN

---Cbrt
---func(float64) float64
-- Cbrt returns the cube root of x.
-- 
-- Special cases are:
-- 
-- 	Cbrt(±0) = ±0
-- 	Cbrt(±Inf) = ±Inf
-- 	Cbrt(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Cbrt(x) end


-- Ceil returns the least integer value greater than or equal to x.
-- 
-- Special cases are:
-- 
-- 	Ceil(±0) = ±0
-- 	Ceil(±Inf) = ±Inf
-- 	Ceil(NaN) = NaN

---Ceil
---func(float64) float64
-- Ceil returns the least integer value greater than or equal to x.
-- 
-- Special cases are:
-- 
-- 	Ceil(±0) = ±0
-- 	Ceil(±Inf) = ±Inf
-- 	Ceil(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Ceil(x) end


-- Copysign returns a value with the magnitude of f
-- and the sign of sign.

---Copysign
---func(float64, float64) float64
-- Copysign returns a value with the magnitude of f
-- and the sign of sign.
---@param f number|any "float64"
---@param sign number|any "float64"
---@return number|any r1 "float64"
function math.Copysign(f, sign) end


-- Cos returns the cosine of the radian argument x.
-- 
-- Special cases are:
-- 
-- 	Cos(±Inf) = NaN
-- 	Cos(NaN) = NaN

---Cos
---func(float64) float64
-- Cos returns the cosine of the radian argument x.
-- 
-- Special cases are:
-- 
-- 	Cos(±Inf) = NaN
-- 	Cos(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Cos(x) end


-- Cosh returns the hyperbolic cosine of x.
-- 
-- Special cases are:
-- 
-- 	Cosh(±0) = 1
-- 	Cosh(±Inf) = +Inf
-- 	Cosh(NaN) = NaN

---Cosh
---func(float64) float64
-- Cosh returns the hyperbolic cosine of x.
-- 
-- Special cases are:
-- 
-- 	Cosh(±0) = 1
-- 	Cosh(±Inf) = +Inf
-- 	Cosh(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Cosh(x) end


-- Dim returns the maximum of x-y or 0.
-- 
-- Special cases are:
-- 
-- 	Dim(+Inf, +Inf) = NaN
-- 	Dim(-Inf, -Inf) = NaN
-- 	Dim(x, NaN) = Dim(NaN, x) = NaN

---Dim
---func(float64, float64) float64
-- Dim returns the maximum of x-y or 0.
-- 
-- Special cases are:
-- 
-- 	Dim(+Inf, +Inf) = NaN
-- 	Dim(-Inf, -Inf) = NaN
-- 	Dim(x, NaN) = Dim(NaN, x) = NaN
---@param x number|any "float64"
---@param y number|any "float64"
---@return number|any r1 "float64"
function math.Dim(x, y) end


-- Erf returns the error function of x.
-- 
-- Special cases are:
-- 
-- 	Erf(+Inf) = 1
-- 	Erf(-Inf) = -1
-- 	Erf(NaN) = NaN

---Erf
---func(float64) float64
-- Erf returns the error function of x.
-- 
-- Special cases are:
-- 
-- 	Erf(+Inf) = 1
-- 	Erf(-Inf) = -1
-- 	Erf(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Erf(x) end


-- Erfc returns the complementary error function of x.
-- 
-- Special cases are:
-- 
-- 	Erfc(+Inf) = 0
-- 	Erfc(-Inf) = 2
-- 	Erfc(NaN) = NaN

---Erfc
---func(float64) float64
-- Erfc returns the complementary error function of x.
-- 
-- Special cases are:
-- 
-- 	Erfc(+Inf) = 0
-- 	Erfc(-Inf) = 2
-- 	Erfc(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Erfc(x) end


-- Erfcinv returns the inverse of [Erfc](x).
-- 
-- Special cases are:
-- 
-- 	Erfcinv(0) = +Inf
-- 	Erfcinv(2) = -Inf
-- 	Erfcinv(x) = NaN if x < 0 or x > 2
-- 	Erfcinv(NaN) = NaN

---Erfcinv
---func(float64) float64
-- Erfcinv returns the inverse of [Erfc](x).
-- 
-- Special cases are:
-- 
-- 	Erfcinv(0) = +Inf
-- 	Erfcinv(2) = -Inf
-- 	Erfcinv(x) = NaN if x < 0 or x > 2
-- 	Erfcinv(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Erfcinv(x) end


-- Erfinv returns the inverse error function of x.
-- 
-- Special cases are:
-- 
-- 	Erfinv(1) = +Inf
-- 	Erfinv(-1) = -Inf
-- 	Erfinv(x) = NaN if x < -1 or x > 1
-- 	Erfinv(NaN) = NaN

---Erfinv
---func(float64) float64
-- Erfinv returns the inverse error function of x.
-- 
-- Special cases are:
-- 
-- 	Erfinv(1) = +Inf
-- 	Erfinv(-1) = -Inf
-- 	Erfinv(x) = NaN if x < -1 or x > 1
-- 	Erfinv(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Erfinv(x) end


-- Exp returns e**x, the base-e exponential of x.
-- 
-- Special cases are:
-- 
-- 	Exp(+Inf) = +Inf
-- 	Exp(NaN) = NaN
-- 
-- Very large values overflow to 0 or +Inf.
-- Very small values underflow to 1.

---Exp
---func(float64) float64
-- Exp returns e**x, the base-e exponential of x.
-- 
-- Special cases are:
-- 
-- 	Exp(+Inf) = +Inf
-- 	Exp(NaN) = NaN
-- 
-- Very large values overflow to 0 or +Inf.
-- Very small values underflow to 1.
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Exp(x) end


-- Exp2 returns 2**x, the base-2 exponential of x.
-- 
-- Special cases are the same as [Exp].

---Exp2
---func(float64) float64
-- Exp2 returns 2**x, the base-2 exponential of x.
-- 
-- Special cases are the same as [Exp].
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Exp2(x) end


-- Expm1 returns e**x - 1, the base-e exponential of x minus 1.
-- It is more accurate than [Exp](x) - 1 when x is near zero.
-- 
-- Special cases are:
-- 
-- 	Expm1(+Inf) = +Inf
-- 	Expm1(-Inf) = -1
-- 	Expm1(NaN) = NaN
-- 
-- Very large values overflow to -1 or +Inf.

---Expm1
---func(float64) float64
-- Expm1 returns e**x - 1, the base-e exponential of x minus 1.
-- It is more accurate than [Exp](x) - 1 when x is near zero.
-- 
-- Special cases are:
-- 
-- 	Expm1(+Inf) = +Inf
-- 	Expm1(-Inf) = -1
-- 	Expm1(NaN) = NaN
-- 
-- Very large values overflow to -1 or +Inf.
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Expm1(x) end


-- FMA returns x * y + z, computed with only one rounding.
-- (That is, FMA returns the fused multiply-add of x, y, and z.)

---FMA
---func(float64, float64, float64) float64
-- FMA returns x * y + z, computed with only one rounding.
-- (That is, FMA returns the fused multiply-add of x, y, and z.)
---@param x number|any "float64"
---@param y number|any "float64"
---@param z number|any "float64"
---@return number|any r1 "float64"
function math.FMA(x, y, z) end


-- Float32bits returns the IEEE 754 binary representation of f,
-- with the sign bit of f and the result in the same bit position.
-- Float32bits(Float32frombits(x)) == x.

---Float32bits
---func(float32) uint32
-- Float32bits returns the IEEE 754 binary representation of f,
-- with the sign bit of f and the result in the same bit position.
-- Float32bits(Float32frombits(x)) == x.
---@param f number|any "float32"
---@return number|any r1 "uint32"
function math.Float32bits(f) end


-- Float32frombits returns the floating-point number corresponding
-- to the IEEE 754 binary representation b, with the sign bit of b
-- and the result in the same bit position.
-- Float32frombits(Float32bits(x)) == x.

---Float32frombits
---func(uint32) float32
-- Float32frombits returns the floating-point number corresponding
-- to the IEEE 754 binary representation b, with the sign bit of b
-- and the result in the same bit position.
-- Float32frombits(Float32bits(x)) == x.
---@param b number|any "uint32"
---@return number|any r1 "float32"
function math.Float32frombits(b) end


-- Float64bits returns the IEEE 754 binary representation of f,
-- with the sign bit of f and the result in the same bit position,
-- and Float64bits(Float64frombits(x)) == x.

---Float64bits
---func(float64) uint64
-- Float64bits returns the IEEE 754 binary representation of f,
-- with the sign bit of f and the result in the same bit position,
-- and Float64bits(Float64frombits(x)) == x.
---@param f number|any "float64"
---@return number|any r1 "uint64"
function math.Float64bits(f) end


-- Float64frombits returns the floating-point number corresponding
-- to the IEEE 754 binary representation b, with the sign bit of b
-- and the result in the same bit position.
-- Float64frombits(Float64bits(x)) == x.

---Float64frombits
---func(uint64) float64
-- Float64frombits returns the floating-point number corresponding
-- to the IEEE 754 binary representation b, with the sign bit of b
-- and the result in the same bit position.
-- Float64frombits(Float64bits(x)) == x.
---@param b number|any "uint64"
---@return number|any r1 "float64"
function math.Float64frombits(b) end


-- Floor returns the greatest integer value less than or equal to x.
-- 
-- Special cases are:
-- 
-- 	Floor(±0) = ±0
-- 	Floor(±Inf) = ±Inf
-- 	Floor(NaN) = NaN

---Floor
---func(float64) float64
-- Floor returns the greatest integer value less than or equal to x.
-- 
-- Special cases are:
-- 
-- 	Floor(±0) = ±0
-- 	Floor(±Inf) = ±Inf
-- 	Floor(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Floor(x) end


-- Frexp breaks f into a normalized fraction
-- and an integral power of two.
-- It returns frac and exp satisfying f == frac × 2**exp,
-- with the absolute value of frac in the interval [½, 1).
-- 
-- Special cases are:
-- 
-- 	Frexp(±0) = ±0, 0
-- 	Frexp(±Inf) = ±Inf, 0
-- 	Frexp(NaN) = NaN, 0

---Frexp
---func(float64) (float64, int)
-- Frexp breaks f into a normalized fraction
-- and an integral power of two.
-- It returns frac and exp satisfying f == frac × 2**exp,
-- with the absolute value of frac in the interval [½, 1).
-- 
-- Special cases are:
-- 
-- 	Frexp(±0) = ±0, 0
-- 	Frexp(±Inf) = ±Inf, 0
-- 	Frexp(NaN) = NaN, 0
---@param f number|any "float64"
---@return number|any frac "float64"
---@return number|any exp "int"
function math.Frexp(f) end


-- Gamma returns the Gamma function of x.
-- 
-- Special cases are:
-- 
-- 	Gamma(+Inf) = +Inf
-- 	Gamma(+0) = +Inf
-- 	Gamma(-0) = -Inf
-- 	Gamma(x) = NaN for integer x < 0
-- 	Gamma(-Inf) = NaN
-- 	Gamma(NaN) = NaN

---Gamma
---func(float64) float64
-- Gamma returns the Gamma function of x.
-- 
-- Special cases are:
-- 
-- 	Gamma(+Inf) = +Inf
-- 	Gamma(+0) = +Inf
-- 	Gamma(-0) = -Inf
-- 	Gamma(x) = NaN for integer x < 0
-- 	Gamma(-Inf) = NaN
-- 	Gamma(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Gamma(x) end


-- Hypot returns [Sqrt](p*p + q*q), taking care to avoid
-- unnecessary overflow and underflow.
-- 
-- Special cases are:
-- 
-- 	Hypot(±Inf, q) = +Inf
-- 	Hypot(p, ±Inf) = +Inf
-- 	Hypot(NaN, q) = NaN
-- 	Hypot(p, NaN) = NaN

---Hypot
---func(float64, float64) float64
-- Hypot returns [Sqrt](p*p + q*q), taking care to avoid
-- unnecessary overflow and underflow.
-- 
-- Special cases are:
-- 
-- 	Hypot(±Inf, q) = +Inf
-- 	Hypot(p, ±Inf) = +Inf
-- 	Hypot(NaN, q) = NaN
-- 	Hypot(p, NaN) = NaN
---@param p number|any "float64"
---@param q number|any "float64"
---@return number|any r1 "float64"
function math.Hypot(p, q) end


-- Ilogb returns the binary exponent of x as an integer.
-- 
-- Special cases are:
-- 
-- 	Ilogb(±Inf) = MaxInt32
-- 	Ilogb(0) = MinInt32
-- 	Ilogb(NaN) = MaxInt32

---Ilogb
---func(float64) int
-- Ilogb returns the binary exponent of x as an integer.
-- 
-- Special cases are:
-- 
-- 	Ilogb(±Inf) = MaxInt32
-- 	Ilogb(0) = MinInt32
-- 	Ilogb(NaN) = MaxInt32
---@param x number|any "float64"
---@return number|any r1 "int"
function math.Ilogb(x) end


-- Inf returns positive infinity if sign >= 0, negative infinity if sign < 0.

---Inf
---func(int) float64
-- Inf returns positive infinity if sign >= 0, negative infinity if sign < 0.
---@param sign number|any "int"
---@return number|any r1 "float64"
function math.Inf(sign) end


-- IsInf reports whether f is an infinity, according to sign.
-- If sign > 0, IsInf reports whether f is positive infinity.
-- If sign < 0, IsInf reports whether f is negative infinity.
-- If sign == 0, IsInf reports whether f is either infinity.

---IsInf
---func(float64, int) bool
-- IsInf reports whether f is an infinity, according to sign.
-- If sign > 0, IsInf reports whether f is positive infinity.
-- If sign < 0, IsInf reports whether f is negative infinity.
-- If sign == 0, IsInf reports whether f is either infinity.
---@param f number|any "float64"
---@param sign number|any "int"
---@return boolean|any r1 "bool"
function math.IsInf(f, sign) end


-- IsNaN reports whether f is an IEEE 754 “not-a-number” value.

---IsNaN
---func(float64) bool
-- IsNaN reports whether f is an IEEE 754 “not-a-number” value.
---@param f number|any "float64"
---@return boolean|any is "bool"
function math.IsNaN(f) end


-- J0 returns the order-zero Bessel function of the first kind.
-- 
-- Special cases are:
-- 
-- 	J0(±Inf) = 0
-- 	J0(0) = 1
-- 	J0(NaN) = NaN

---J0
---func(float64) float64
-- J0 returns the order-zero Bessel function of the first kind.
-- 
-- Special cases are:
-- 
-- 	J0(±Inf) = 0
-- 	J0(0) = 1
-- 	J0(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.J0(x) end


-- J1 returns the order-one Bessel function of the first kind.
-- 
-- Special cases are:
-- 
-- 	J1(±Inf) = 0
-- 	J1(NaN) = NaN

---J1
---func(float64) float64
-- J1 returns the order-one Bessel function of the first kind.
-- 
-- Special cases are:
-- 
-- 	J1(±Inf) = 0
-- 	J1(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.J1(x) end


-- Jn returns the order-n Bessel function of the first kind.
-- 
-- Special cases are:
-- 
-- 	Jn(n, ±Inf) = 0
-- 	Jn(n, NaN) = NaN

---Jn
---func(int, float64) float64
-- Jn returns the order-n Bessel function of the first kind.
-- 
-- Special cases are:
-- 
-- 	Jn(n, ±Inf) = 0
-- 	Jn(n, NaN) = NaN
---@param n number|any "int"
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Jn(n, x) end


-- Ldexp is the inverse of [Frexp].
-- It returns frac × 2**exp.
-- 
-- Special cases are:
-- 
-- 	Ldexp(±0, exp) = ±0
-- 	Ldexp(±Inf, exp) = ±Inf
-- 	Ldexp(NaN, exp) = NaN

---Ldexp
---func(float64, int) float64
-- Ldexp is the inverse of [Frexp].
-- It returns frac × 2**exp.
-- 
-- Special cases are:
-- 
-- 	Ldexp(±0, exp) = ±0
-- 	Ldexp(±Inf, exp) = ±Inf
-- 	Ldexp(NaN, exp) = NaN
---@param frac number|any "float64"
---@param exp number|any "int"
---@return number|any r1 "float64"
function math.Ldexp(frac, exp) end


-- Lgamma returns the natural logarithm and sign (-1 or +1) of [Gamma](x).
-- 
-- Special cases are:
-- 
-- 	Lgamma(+Inf) = +Inf
-- 	Lgamma(0) = +Inf
-- 	Lgamma(-integer) = +Inf
-- 	Lgamma(-Inf) = -Inf
-- 	Lgamma(NaN) = NaN

---Lgamma
---func(float64) (float64, int)
-- Lgamma returns the natural logarithm and sign (-1 or +1) of [Gamma](x).
-- 
-- Special cases are:
-- 
-- 	Lgamma(+Inf) = +Inf
-- 	Lgamma(0) = +Inf
-- 	Lgamma(-integer) = +Inf
-- 	Lgamma(-Inf) = -Inf
-- 	Lgamma(NaN) = NaN
---@param x number|any "float64"
---@return number|any lgamma "float64"
---@return number|any sign "int"
function math.Lgamma(x) end


-- Log returns the natural logarithm of x.
-- 
-- Special cases are:
-- 
-- 	Log(+Inf) = +Inf
-- 	Log(0) = -Inf
-- 	Log(x < 0) = NaN
-- 	Log(NaN) = NaN

---Log
---func(float64) float64
-- Log returns the natural logarithm of x.
-- 
-- Special cases are:
-- 
-- 	Log(+Inf) = +Inf
-- 	Log(0) = -Inf
-- 	Log(x < 0) = NaN
-- 	Log(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Log(x) end


-- Log10 returns the decimal logarithm of x.
-- The special cases are the same as for [Log].

---Log10
---func(float64) float64
-- Log10 returns the decimal logarithm of x.
-- The special cases are the same as for [Log].
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Log10(x) end


-- Log1p returns the natural logarithm of 1 plus its argument x.
-- It is more accurate than [Log](1 + x) when x is near zero.
-- 
-- Special cases are:
-- 
-- 	Log1p(+Inf) = +Inf
-- 	Log1p(±0) = ±0
-- 	Log1p(-1) = -Inf
-- 	Log1p(x < -1) = NaN
-- 	Log1p(NaN) = NaN

---Log1p
---func(float64) float64
-- Log1p returns the natural logarithm of 1 plus its argument x.
-- It is more accurate than [Log](1 + x) when x is near zero.
-- 
-- Special cases are:
-- 
-- 	Log1p(+Inf) = +Inf
-- 	Log1p(±0) = ±0
-- 	Log1p(-1) = -Inf
-- 	Log1p(x < -1) = NaN
-- 	Log1p(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Log1p(x) end


-- Log2 returns the binary logarithm of x.
-- The special cases are the same as for [Log].

---Log2
---func(float64) float64
-- Log2 returns the binary logarithm of x.
-- The special cases are the same as for [Log].
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Log2(x) end


-- Logb returns the binary exponent of x.
-- 
-- Special cases are:
-- 
-- 	Logb(±Inf) = +Inf
-- 	Logb(0) = -Inf
-- 	Logb(NaN) = NaN

---Logb
---func(float64) float64
-- Logb returns the binary exponent of x.
-- 
-- Special cases are:
-- 
-- 	Logb(±Inf) = +Inf
-- 	Logb(0) = -Inf
-- 	Logb(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Logb(x) end


-- Max returns the larger of x or y.
-- 
-- Special cases are:
-- 
-- 	Max(x, +Inf) = Max(+Inf, x) = +Inf
-- 	Max(x, NaN) = Max(NaN, x) = NaN
-- 	Max(+0, ±0) = Max(±0, +0) = +0
-- 	Max(-0, -0) = -0
-- 
-- Note that this differs from the built-in function max when called
-- with NaN and +Inf.

---Max
---func(float64, float64) float64
-- Max returns the larger of x or y.
-- 
-- Special cases are:
-- 
-- 	Max(x, +Inf) = Max(+Inf, x) = +Inf
-- 	Max(x, NaN) = Max(NaN, x) = NaN
-- 	Max(+0, ±0) = Max(±0, +0) = +0
-- 	Max(-0, -0) = -0
-- 
-- Note that this differs from the built-in function max when called
-- with NaN and +Inf.
---@param x number|any "float64"
---@param y number|any "float64"
---@return number|any r1 "float64"
function math.Max(x, y) end


-- Min returns the smaller of x or y.
-- 
-- Special cases are:
-- 
-- 	Min(x, -Inf) = Min(-Inf, x) = -Inf
-- 	Min(x, NaN) = Min(NaN, x) = NaN
-- 	Min(-0, ±0) = Min(±0, -0) = -0
-- 
-- Note that this differs from the built-in function min when called
-- with NaN and -Inf.

---Min
---func(float64, float64) float64
-- Min returns the smaller of x or y.
-- 
-- Special cases are:
-- 
-- 	Min(x, -Inf) = Min(-Inf, x) = -Inf
-- 	Min(x, NaN) = Min(NaN, x) = NaN
-- 	Min(-0, ±0) = Min(±0, -0) = -0
-- 
-- Note that this differs from the built-in function min when called
-- with NaN and -Inf.
---@param x number|any "float64"
---@param y number|any "float64"
---@return number|any r1 "float64"
function math.Min(x, y) end


-- Mod returns the floating-point remainder of x/y.
-- The magnitude of the result is less than y and its
-- sign agrees with that of x.
-- 
-- Special cases are:
-- 
-- 	Mod(±Inf, y) = NaN
-- 	Mod(NaN, y) = NaN
-- 	Mod(x, 0) = NaN
-- 	Mod(x, ±Inf) = x
-- 	Mod(x, NaN) = NaN

---Mod
---func(float64, float64) float64
-- Mod returns the floating-point remainder of x/y.
-- The magnitude of the result is less than y and its
-- sign agrees with that of x.
-- 
-- Special cases are:
-- 
-- 	Mod(±Inf, y) = NaN
-- 	Mod(NaN, y) = NaN
-- 	Mod(x, 0) = NaN
-- 	Mod(x, ±Inf) = x
-- 	Mod(x, NaN) = NaN
---@param x number|any "float64"
---@param y number|any "float64"
---@return number|any r1 "float64"
function math.Mod(x, y) end


-- Modf returns integer and fractional floating-point numbers
-- that sum to f. Both values have the same sign as f.
-- 
-- Special cases are:
-- 
-- 	Modf(±Inf) = ±Inf, NaN
-- 	Modf(NaN) = NaN, NaN

---Modf
---func(float64) (float64, float64)
-- Modf returns integer and fractional floating-point numbers
-- that sum to f. Both values have the same sign as f.
-- 
-- Special cases are:
-- 
-- 	Modf(±Inf) = ±Inf, NaN
-- 	Modf(NaN) = NaN, NaN
---@param f number|any "float64"
---@return number|any int "float64"
---@return number|any frac "float64"
function math.Modf(f) end


-- NaN returns an IEEE 754 “not-a-number” value.

---NaN
---func() float64
-- NaN returns an IEEE 754 “not-a-number” value.
---@return number|any r1 "float64"
function math.NaN() end


-- Nextafter returns the next representable float64 value after x towards y.
-- 
-- Special cases are:
-- 
-- 	Nextafter(x, x)   = x
-- 	Nextafter(NaN, y) = NaN
-- 	Nextafter(x, NaN) = NaN

---Nextafter
---func(float64, float64) float64
-- Nextafter returns the next representable float64 value after x towards y.
-- 
-- Special cases are:
-- 
-- 	Nextafter(x, x)   = x
-- 	Nextafter(NaN, y) = NaN
-- 	Nextafter(x, NaN) = NaN
---@param x number|any "float64"
---@param y number|any "float64"
---@return number|any r "float64"
function math.Nextafter(x, y) end


-- Nextafter32 returns the next representable float32 value after x towards y.
-- 
-- Special cases are:
-- 
-- 	Nextafter32(x, x)   = x
-- 	Nextafter32(NaN, y) = NaN
-- 	Nextafter32(x, NaN) = NaN

---Nextafter32
---func(float32, float32) float32
-- Nextafter32 returns the next representable float32 value after x towards y.
-- 
-- Special cases are:
-- 
-- 	Nextafter32(x, x)   = x
-- 	Nextafter32(NaN, y) = NaN
-- 	Nextafter32(x, NaN) = NaN
---@param x number|any "float32"
---@param y number|any "float32"
---@return number|any r "float32"
function math.Nextafter32(x, y) end


-- Pow returns x**y, the base-x exponential of y.
-- 
-- Special cases are (in order):
-- 
-- 	Pow(x, ±0) = 1 for any x
-- 	Pow(1, y) = 1 for any y
-- 	Pow(x, 1) = x for any x
-- 	Pow(NaN, y) = NaN
-- 	Pow(x, NaN) = NaN
-- 	Pow(±0, y) = ±Inf for y an odd integer < 0
-- 	Pow(±0, -Inf) = +Inf
-- 	Pow(±0, +Inf) = +0
-- 	Pow(±0, y) = +Inf for finite y < 0 and not an odd integer
-- 	Pow(±0, y) = ±0 for y an odd integer > 0
-- 	Pow(±0, y) = +0 for finite y > 0 and not an odd integer
-- 	Pow(-1, ±Inf) = 1
-- 	Pow(x, +Inf) = +Inf for |x| > 1
-- 	Pow(x, -Inf) = +0 for |x| > 1
-- 	Pow(x, +Inf) = +0 for |x| < 1
-- 	Pow(x, -Inf) = +Inf for |x| < 1
-- 	Pow(+Inf, y) = +Inf for y > 0
-- 	Pow(+Inf, y) = +0 for y < 0
-- 	Pow(-Inf, y) = Pow(-0, -y)
-- 	Pow(x, y) = NaN for finite x < 0 and finite non-integer y

---Pow
---func(float64, float64) float64
-- Pow returns x**y, the base-x exponential of y.
-- 
-- Special cases are (in order):
-- 
-- 	Pow(x, ±0) = 1 for any x
-- 	Pow(1, y) = 1 for any y
-- 	Pow(x, 1) = x for any x
-- 	Pow(NaN, y) = NaN
-- 	Pow(x, NaN) = NaN
-- 	Pow(±0, y) = ±Inf for y an odd integer < 0
-- 	Pow(±0, -Inf) = +Inf
-- 	Pow(±0, +Inf) = +0
-- 	Pow(±0, y) = +Inf for finite y < 0 and not an odd integer
-- 	Pow(±0, y) = ±0 for y an odd integer > 0
-- 	Pow(±0, y) = +0 for finite y > 0 and not an odd integer
-- 	Pow(-1, ±Inf) = 1
-- 	Pow(x, +Inf) = +Inf for |x| > 1
-- 	Pow(x, -Inf) = +0 for |x| > 1
-- 	Pow(x, +Inf) = +0 for |x| < 1
-- 	Pow(x, -Inf) = +Inf for |x| < 1
-- 	Pow(+Inf, y) = +Inf for y > 0
-- 	Pow(+Inf, y) = +0 for y < 0
-- 	Pow(-Inf, y) = Pow(-0, -y)
-- 	Pow(x, y) = NaN for finite x < 0 and finite non-integer y
---@param x number|any "float64"
---@param y number|any "float64"
---@return number|any r1 "float64"
function math.Pow(x, y) end


-- Pow10 returns 10**n, the base-10 exponential of n.
-- 
-- Special cases are:
-- 
-- 	Pow10(n) =    0 for n < -323
-- 	Pow10(n) = +Inf for n > 308

---Pow10
---func(int) float64
-- Pow10 returns 10**n, the base-10 exponential of n.
-- 
-- Special cases are:
-- 
-- 	Pow10(n) =    0 for n < -323
-- 	Pow10(n) = +Inf for n > 308
---@param n number|any "int"
---@return number|any r1 "float64"
function math.Pow10(n) end


-- Remainder returns the IEEE 754 floating-point remainder of x/y.
-- 
-- Special cases are:
-- 
-- 	Remainder(±Inf, y) = NaN
-- 	Remainder(NaN, y) = NaN
-- 	Remainder(x, 0) = NaN
-- 	Remainder(x, ±Inf) = x
-- 	Remainder(x, NaN) = NaN

---Remainder
---func(float64, float64) float64
-- Remainder returns the IEEE 754 floating-point remainder of x/y.
-- 
-- Special cases are:
-- 
-- 	Remainder(±Inf, y) = NaN
-- 	Remainder(NaN, y) = NaN
-- 	Remainder(x, 0) = NaN
-- 	Remainder(x, ±Inf) = x
-- 	Remainder(x, NaN) = NaN
---@param x number|any "float64"
---@param y number|any "float64"
---@return number|any r1 "float64"
function math.Remainder(x, y) end


-- Round returns the nearest integer, rounding half away from zero.
-- 
-- Special cases are:
-- 
-- 	Round(±0) = ±0
-- 	Round(±Inf) = ±Inf
-- 	Round(NaN) = NaN

---Round
---func(float64) float64
-- Round returns the nearest integer, rounding half away from zero.
-- 
-- Special cases are:
-- 
-- 	Round(±0) = ±0
-- 	Round(±Inf) = ±Inf
-- 	Round(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Round(x) end


-- RoundToEven returns the nearest integer, rounding ties to even.
-- 
-- Special cases are:
-- 
-- 	RoundToEven(±0) = ±0
-- 	RoundToEven(±Inf) = ±Inf
-- 	RoundToEven(NaN) = NaN

---RoundToEven
---func(float64) float64
-- RoundToEven returns the nearest integer, rounding ties to even.
-- 
-- Special cases are:
-- 
-- 	RoundToEven(±0) = ±0
-- 	RoundToEven(±Inf) = ±Inf
-- 	RoundToEven(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.RoundToEven(x) end


-- Signbit reports whether x is negative or negative zero.

---Signbit
---func(float64) bool
-- Signbit reports whether x is negative or negative zero.
---@param x number|any "float64"
---@return boolean|any r1 "bool"
function math.Signbit(x) end


-- Sin returns the sine of the radian argument x.
-- 
-- Special cases are:
-- 
-- 	Sin(±0) = ±0
-- 	Sin(±Inf) = NaN
-- 	Sin(NaN) = NaN

---Sin
---func(float64) float64
-- Sin returns the sine of the radian argument x.
-- 
-- Special cases are:
-- 
-- 	Sin(±0) = ±0
-- 	Sin(±Inf) = NaN
-- 	Sin(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Sin(x) end


-- Sincos returns Sin(x), Cos(x).
-- 
-- Special cases are:
-- 
-- 	Sincos(±0) = ±0, 1
-- 	Sincos(±Inf) = NaN, NaN
-- 	Sincos(NaN) = NaN, NaN

---Sincos
---func(float64) (float64, float64)
-- Sincos returns Sin(x), Cos(x).
-- 
-- Special cases are:
-- 
-- 	Sincos(±0) = ±0, 1
-- 	Sincos(±Inf) = NaN, NaN
-- 	Sincos(NaN) = NaN, NaN
---@param x number|any "float64"
---@return number|any sin "float64"
---@return number|any cos "float64"
function math.Sincos(x) end


-- Sinh returns the hyperbolic sine of x.
-- 
-- Special cases are:
-- 
-- 	Sinh(±0) = ±0
-- 	Sinh(±Inf) = ±Inf
-- 	Sinh(NaN) = NaN

---Sinh
---func(float64) float64
-- Sinh returns the hyperbolic sine of x.
-- 
-- Special cases are:
-- 
-- 	Sinh(±0) = ±0
-- 	Sinh(±Inf) = ±Inf
-- 	Sinh(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Sinh(x) end


-- Sqrt returns the square root of x.
-- 
-- Special cases are:
-- 
-- 	Sqrt(+Inf) = +Inf
-- 	Sqrt(±0) = ±0
-- 	Sqrt(x < 0) = NaN
-- 	Sqrt(NaN) = NaN

---Sqrt
---func(float64) float64
-- Sqrt returns the square root of x.
-- 
-- Special cases are:
-- 
-- 	Sqrt(+Inf) = +Inf
-- 	Sqrt(±0) = ±0
-- 	Sqrt(x < 0) = NaN
-- 	Sqrt(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Sqrt(x) end


-- Tan returns the tangent of the radian argument x.
-- 
-- Special cases are:
-- 
-- 	Tan(±0) = ±0
-- 	Tan(±Inf) = NaN
-- 	Tan(NaN) = NaN

---Tan
---func(float64) float64
-- Tan returns the tangent of the radian argument x.
-- 
-- Special cases are:
-- 
-- 	Tan(±0) = ±0
-- 	Tan(±Inf) = NaN
-- 	Tan(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Tan(x) end


-- Tanh returns the hyperbolic tangent of x.
-- 
-- Special cases are:
-- 
-- 	Tanh(±0) = ±0
-- 	Tanh(±Inf) = ±1
-- 	Tanh(NaN) = NaN

---Tanh
---func(float64) float64
-- Tanh returns the hyperbolic tangent of x.
-- 
-- Special cases are:
-- 
-- 	Tanh(±0) = ±0
-- 	Tanh(±Inf) = ±1
-- 	Tanh(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Tanh(x) end


-- Trunc returns the integer value of x.
-- 
-- Special cases are:
-- 
-- 	Trunc(±0) = ±0
-- 	Trunc(±Inf) = ±Inf
-- 	Trunc(NaN) = NaN

---Trunc
---func(float64) float64
-- Trunc returns the integer value of x.
-- 
-- Special cases are:
-- 
-- 	Trunc(±0) = ±0
-- 	Trunc(±Inf) = ±Inf
-- 	Trunc(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Trunc(x) end


-- Y0 returns the order-zero Bessel function of the second kind.
-- 
-- Special cases are:
-- 
-- 	Y0(+Inf) = 0
-- 	Y0(0) = -Inf
-- 	Y0(x < 0) = NaN
-- 	Y0(NaN) = NaN

---Y0
---func(float64) float64
-- Y0 returns the order-zero Bessel function of the second kind.
-- 
-- Special cases are:
-- 
-- 	Y0(+Inf) = 0
-- 	Y0(0) = -Inf
-- 	Y0(x < 0) = NaN
-- 	Y0(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Y0(x) end


-- Y1 returns the order-one Bessel function of the second kind.
-- 
-- Special cases are:
-- 
-- 	Y1(+Inf) = 0
-- 	Y1(0) = -Inf
-- 	Y1(x < 0) = NaN
-- 	Y1(NaN) = NaN

---Y1
---func(float64) float64
-- Y1 returns the order-one Bessel function of the second kind.
-- 
-- Special cases are:
-- 
-- 	Y1(+Inf) = 0
-- 	Y1(0) = -Inf
-- 	Y1(x < 0) = NaN
-- 	Y1(NaN) = NaN
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Y1(x) end


-- Yn returns the order-n Bessel function of the second kind.
-- 
-- Special cases are:
-- 
-- 	Yn(n, +Inf) = 0
-- 	Yn(n ≥ 0, 0) = -Inf
-- 	Yn(n < 0, 0) = +Inf if n is odd, -Inf if n is even
-- 	Yn(n, x < 0) = NaN
-- 	Yn(n, NaN) = NaN

---Yn
---func(int, float64) float64
-- Yn returns the order-n Bessel function of the second kind.
-- 
-- Special cases are:
-- 
-- 	Yn(n, +Inf) = 0
-- 	Yn(n ≥ 0, 0) = -Inf
-- 	Yn(n < 0, 0) = +Inf if n is odd, -Inf if n is even
-- 	Yn(n, x < 0) = NaN
-- 	Yn(n, NaN) = NaN
---@param n number|any "int"
---@param x number|any "float64"
---@return number|any r1 "float64"
function math.Yn(n, x) end


---E
---untyped float
-- Mathematical constants.
---@type number|any
math.E = nil

---Ln10
---untyped float
-- Mathematical constants.
---@type number|any
math.Ln10 = nil

---Ln2
---untyped float
-- Mathematical constants.
---@type number|any
math.Ln2 = nil

---Log10E
---untyped float
-- Mathematical constants.
---@type number|any
math.Log10E = nil

---Log2E
---untyped float
-- Mathematical constants.
---@type number|any
math.Log2E = nil

---MaxFloat32
---untyped float
-- Floating-point limit values.
-- Max is the largest finite value representable by the type.
-- SmallestNonzero is the smallest positive, non-zero value representable by the type.
---@type number|any
math.MaxFloat32 = nil

---MaxFloat64
---untyped float
-- Floating-point limit values.
-- Max is the largest finite value representable by the type.
-- SmallestNonzero is the smallest positive, non-zero value representable by the type.
---@type number|any
math.MaxFloat64 = nil

---MaxInt
---untyped int
-- Integer limit values.
---@type number|any
math.MaxInt = nil

---MaxInt16
---untyped int
-- Integer limit values.
---@type number|any
math.MaxInt16 = nil

---MaxInt32
---untyped int
-- Integer limit values.
---@type number|any
math.MaxInt32 = nil

---MaxInt64
---untyped int
-- Integer limit values.
---@type number|any
math.MaxInt64 = nil

---MaxInt8
---untyped int
-- Integer limit values.
---@type number|any
math.MaxInt8 = nil

---MaxUint
---untyped int
-- Integer limit values.
---@type number|any
math.MaxUint = nil

---MaxUint16
---untyped int
-- Integer limit values.
---@type number|any
math.MaxUint16 = nil

---MaxUint32
---untyped int
-- Integer limit values.
---@type number|any
math.MaxUint32 = nil

---MaxUint64
---untyped int
-- Integer limit values.
---@type number|any
math.MaxUint64 = nil

---MaxUint8
---untyped int
-- Integer limit values.
---@type number|any
math.MaxUint8 = nil

---MinInt
---untyped int
-- Integer limit values.
---@type number|any
math.MinInt = nil

---MinInt16
---untyped int
-- Integer limit values.
---@type number|any
math.MinInt16 = nil

---MinInt32
---untyped int
-- Integer limit values.
---@type number|any
math.MinInt32 = nil

---MinInt64
---untyped int
-- Integer limit values.
---@type number|any
math.MinInt64 = nil

---MinInt8
---untyped int
-- Integer limit values.
---@type number|any
math.MinInt8 = nil

---Phi
---untyped float
-- Mathematical constants.
---@type number|any
math.Phi = nil

---Pi
---untyped float
-- Mathematical constants.
---@type number|any
math.Pi = nil

---SmallestNonzeroFloat32
---untyped float
-- Floating-point limit values.
-- Max is the largest finite value representable by the type.
-- SmallestNonzero is the smallest positive, non-zero value representable by the type.
---@type number|any
math.SmallestNonzeroFloat32 = nil

---SmallestNonzeroFloat64
---untyped float
-- Floating-point limit values.
-- Max is the largest finite value representable by the type.
-- SmallestNonzero is the smallest positive, non-zero value representable by the type.
---@type number|any
math.SmallestNonzeroFloat64 = nil

---Sqrt2
---untyped float
-- Mathematical constants.
---@type number|any
math.Sqrt2 = nil

---SqrtE
---untyped float
-- Mathematical constants.
---@type number|any
math.SqrtE = nil

---SqrtPhi
---untyped float
-- Mathematical constants.
---@type number|any
math.SqrtPhi = nil

---SqrtPi
---untyped float
-- Mathematical constants.
---@type number|any
math.SqrtPi = nil


return math