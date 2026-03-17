package lua_math

import (
	"math"

	lua "github.com/yuin/gopher-lua"
)

var LuaPackageName = "math"

func lua_Abs(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Abs(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Acos(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Acos(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Acosh(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Acosh(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Asin(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Asin(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Asinh(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Asinh(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Atan(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Atan(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Atan2(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (float64)(lua.LVAsNumber(L.Get(2)))

	result1 := math.Atan2(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Atanh(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Atanh(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Cbrt(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Cbrt(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Ceil(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Ceil(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Copysign(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (float64)(lua.LVAsNumber(L.Get(2)))

	result1 := math.Copysign(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Cos(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Cos(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Cosh(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Cosh(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Dim(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (float64)(lua.LVAsNumber(L.Get(2)))

	result1 := math.Dim(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Erf(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Erf(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Erfc(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Erfc(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Erfcinv(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Erfcinv(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Erfinv(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Erfinv(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Exp(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Exp(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Exp2(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Exp2(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Expm1(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Expm1(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_FMA(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (float64)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (float64)(lua.LVAsNumber(L.Get(3)))

	result1 := math.FMA(arg1, arg2, arg3)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Float32bits(L *lua.LState) int {
	var arg1 = (float32)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Float32bits(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Float32frombits(L *lua.LState) int {
	var arg1 = (uint32)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Float32frombits(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Float64bits(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Float64bits(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Float64frombits(L *lua.LState) int {
	var arg1 = (uint64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Float64frombits(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Floor(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Floor(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Frexp(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1, result2 := math.Frexp(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = lua.LNumber(result2)
	L.Push(lresult2)
	return 2
}

func lua_Gamma(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Gamma(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Hypot(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (float64)(lua.LVAsNumber(L.Get(2)))

	result1 := math.Hypot(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Ilogb(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Ilogb(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Inf(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Inf(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsInf(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

	result1 := math.IsInf(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsNaN(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.IsNaN(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_J0(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.J0(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_J1(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.J1(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Jn(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (float64)(lua.LVAsNumber(L.Get(2)))

	result1 := math.Jn(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Ldexp(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

	result1 := math.Ldexp(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Lgamma(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1, result2 := math.Lgamma(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = lua.LNumber(result2)
	L.Push(lresult2)
	return 2
}

func lua_Log(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Log(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Log10(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Log10(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Log1p(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Log1p(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Log2(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Log2(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Logb(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Logb(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Max(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (float64)(lua.LVAsNumber(L.Get(2)))

	result1 := math.Max(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Min(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (float64)(lua.LVAsNumber(L.Get(2)))

	result1 := math.Min(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Mod(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (float64)(lua.LVAsNumber(L.Get(2)))

	result1 := math.Mod(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Modf(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1, result2 := math.Modf(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = lua.LNumber(result2)
	L.Push(lresult2)
	return 2
}

func lua_NaN(L *lua.LState) int {

	result1 := math.NaN()

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Nextafter(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (float64)(lua.LVAsNumber(L.Get(2)))

	result1 := math.Nextafter(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Nextafter32(L *lua.LState) int {
	var arg1 = (float32)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (float32)(lua.LVAsNumber(L.Get(2)))

	result1 := math.Nextafter32(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Pow(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (float64)(lua.LVAsNumber(L.Get(2)))

	result1 := math.Pow(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Pow10(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Pow10(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Remainder(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (float64)(lua.LVAsNumber(L.Get(2)))

	result1 := math.Remainder(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Round(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Round(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_RoundToEven(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.RoundToEven(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Signbit(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Signbit(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Sin(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Sin(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Sincos(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1, result2 := math.Sincos(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = lua.LNumber(result2)
	L.Push(lresult2)
	return 2
}

func lua_Sinh(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Sinh(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Sqrt(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Sqrt(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Tan(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Tan(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Tanh(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Tanh(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Trunc(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Trunc(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Y0(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Y0(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Y1(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))

	result1 := math.Y1(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Yn(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (float64)(lua.LVAsNumber(L.Get(2)))

	result1 := math.Yn(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

// lua_E_getter 获取常量 E 的值
// Lua 用法: local value = mypkg.E
// 注意: 常量只读，无 setter
func lua_E_getter(L *lua.LState) int {
	var E = lua.LNumber(math.E)
	L.Push(E)
	return 1
}

// lua_Ln10_getter 获取常量 Ln10 的值
// Lua 用法: local value = mypkg.Ln10
// 注意: 常量只读，无 setter
func lua_Ln10_getter(L *lua.LState) int {
	var Ln10 = lua.LNumber(math.Ln10)
	L.Push(Ln10)
	return 1
}

// lua_Ln2_getter 获取常量 Ln2 的值
// Lua 用法: local value = mypkg.Ln2
// 注意: 常量只读，无 setter
func lua_Ln2_getter(L *lua.LState) int {
	var Ln2 = lua.LNumber(math.Ln2)
	L.Push(Ln2)
	return 1
}

// lua_Log10E_getter 获取常量 Log10E 的值
// Lua 用法: local value = mypkg.Log10E
// 注意: 常量只读，无 setter
func lua_Log10E_getter(L *lua.LState) int {
	var Log10E = lua.LNumber(math.Log10E)
	L.Push(Log10E)
	return 1
}

// lua_Log2E_getter 获取常量 Log2E 的值
// Lua 用法: local value = mypkg.Log2E
// 注意: 常量只读，无 setter
func lua_Log2E_getter(L *lua.LState) int {
	var Log2E = lua.LNumber(math.Log2E)
	L.Push(Log2E)
	return 1
}

// lua_MaxFloat32_getter 获取常量 MaxFloat32 的值
// Lua 用法: local value = mypkg.MaxFloat32
// 注意: 常量只读，无 setter
func lua_MaxFloat32_getter(L *lua.LState) int {
	var MaxFloat32 = lua.LNumber(math.MaxFloat32)
	L.Push(MaxFloat32)
	return 1
}

// lua_MaxFloat64_getter 获取常量 MaxFloat64 的值
// Lua 用法: local value = mypkg.MaxFloat64
// 注意: 常量只读，无 setter
func lua_MaxFloat64_getter(L *lua.LState) int {
	var MaxFloat64 = lua.LNumber(math.MaxFloat64)
	L.Push(MaxFloat64)
	return 1
}

// lua_MaxInt_getter 获取常量 MaxInt 的值
// Lua 用法: local value = mypkg.MaxInt
// 注意: 常量只读，无 setter
func lua_MaxInt_getter(L *lua.LState) int {
	var MaxInt = lua.LNumber(math.MaxInt)
	L.Push(MaxInt)
	return 1
}

// lua_MaxInt16_getter 获取常量 MaxInt16 的值
// Lua 用法: local value = mypkg.MaxInt16
// 注意: 常量只读，无 setter
func lua_MaxInt16_getter(L *lua.LState) int {
	var MaxInt16 = lua.LNumber(math.MaxInt16)
	L.Push(MaxInt16)
	return 1
}

// lua_MaxInt32_getter 获取常量 MaxInt32 的值
// Lua 用法: local value = mypkg.MaxInt32
// 注意: 常量只读，无 setter
func lua_MaxInt32_getter(L *lua.LState) int {
	var MaxInt32 = lua.LNumber(math.MaxInt32)
	L.Push(MaxInt32)
	return 1
}

// lua_MaxInt64_getter 获取常量 MaxInt64 的值
// Lua 用法: local value = mypkg.MaxInt64
// 注意: 常量只读，无 setter
func lua_MaxInt64_getter(L *lua.LState) int {
	var MaxInt64 = lua.LNumber(math.MaxInt64)
	L.Push(MaxInt64)
	return 1
}

// lua_MaxInt8_getter 获取常量 MaxInt8 的值
// Lua 用法: local value = mypkg.MaxInt8
// 注意: 常量只读，无 setter
func lua_MaxInt8_getter(L *lua.LState) int {
	var MaxInt8 = lua.LNumber(math.MaxInt8)
	L.Push(MaxInt8)
	return 1
}

// lua_MaxUint_getter 获取常量 MaxUint 的值
// Lua 用法: local value = mypkg.MaxUint
// 注意: 常量只读，无 setter
func lua_MaxUint_getter(L *lua.LState) int {
	var MaxUint = lua.LNumber(math.MaxUint)
	L.Push(MaxUint)
	return 1
}

// lua_MaxUint16_getter 获取常量 MaxUint16 的值
// Lua 用法: local value = mypkg.MaxUint16
// 注意: 常量只读，无 setter
func lua_MaxUint16_getter(L *lua.LState) int {
	var MaxUint16 = lua.LNumber(math.MaxUint16)
	L.Push(MaxUint16)
	return 1
}

// lua_MaxUint32_getter 获取常量 MaxUint32 的值
// Lua 用法: local value = mypkg.MaxUint32
// 注意: 常量只读，无 setter
func lua_MaxUint32_getter(L *lua.LState) int {
	var MaxUint32 = lua.LNumber(math.MaxUint32)
	L.Push(MaxUint32)
	return 1
}

// lua_MaxUint64_getter 获取常量 MaxUint64 的值
// Lua 用法: local value = mypkg.MaxUint64
// 注意: 常量只读，无 setter
func lua_MaxUint64_getter(L *lua.LState) int {
	var MaxUint64 = lua.LNumber(math.MaxUint64)
	L.Push(MaxUint64)
	return 1
}

// lua_MaxUint8_getter 获取常量 MaxUint8 的值
// Lua 用法: local value = mypkg.MaxUint8
// 注意: 常量只读，无 setter
func lua_MaxUint8_getter(L *lua.LState) int {
	var MaxUint8 = lua.LNumber(math.MaxUint8)
	L.Push(MaxUint8)
	return 1
}

// lua_MinInt_getter 获取常量 MinInt 的值
// Lua 用法: local value = mypkg.MinInt
// 注意: 常量只读，无 setter
func lua_MinInt_getter(L *lua.LState) int {
	var MinInt = lua.LNumber(math.MinInt)
	L.Push(MinInt)
	return 1
}

// lua_MinInt16_getter 获取常量 MinInt16 的值
// Lua 用法: local value = mypkg.MinInt16
// 注意: 常量只读，无 setter
func lua_MinInt16_getter(L *lua.LState) int {
	var MinInt16 = lua.LNumber(math.MinInt16)
	L.Push(MinInt16)
	return 1
}

// lua_MinInt32_getter 获取常量 MinInt32 的值
// Lua 用法: local value = mypkg.MinInt32
// 注意: 常量只读，无 setter
func lua_MinInt32_getter(L *lua.LState) int {
	var MinInt32 = lua.LNumber(math.MinInt32)
	L.Push(MinInt32)
	return 1
}

// lua_MinInt64_getter 获取常量 MinInt64 的值
// Lua 用法: local value = mypkg.MinInt64
// 注意: 常量只读，无 setter
func lua_MinInt64_getter(L *lua.LState) int {
	var MinInt64 = lua.LNumber(math.MinInt64)
	L.Push(MinInt64)
	return 1
}

// lua_MinInt8_getter 获取常量 MinInt8 的值
// Lua 用法: local value = mypkg.MinInt8
// 注意: 常量只读，无 setter
func lua_MinInt8_getter(L *lua.LState) int {
	var MinInt8 = lua.LNumber(math.MinInt8)
	L.Push(MinInt8)
	return 1
}

// lua_Phi_getter 获取常量 Phi 的值
// Lua 用法: local value = mypkg.Phi
// 注意: 常量只读，无 setter
func lua_Phi_getter(L *lua.LState) int {
	var Phi = lua.LNumber(math.Phi)
	L.Push(Phi)
	return 1
}

// lua_Pi_getter 获取常量 Pi 的值
// Lua 用法: local value = mypkg.Pi
// 注意: 常量只读，无 setter
func lua_Pi_getter(L *lua.LState) int {
	var Pi = lua.LNumber(math.Pi)
	L.Push(Pi)
	return 1
}

// lua_SmallestNonzeroFloat32_getter 获取常量 SmallestNonzeroFloat32 的值
// Lua 用法: local value = mypkg.SmallestNonzeroFloat32
// 注意: 常量只读，无 setter
func lua_SmallestNonzeroFloat32_getter(L *lua.LState) int {
	var SmallestNonzeroFloat32 = lua.LNumber(math.SmallestNonzeroFloat32)
	L.Push(SmallestNonzeroFloat32)
	return 1
}

// lua_SmallestNonzeroFloat64_getter 获取常量 SmallestNonzeroFloat64 的值
// Lua 用法: local value = mypkg.SmallestNonzeroFloat64
// 注意: 常量只读，无 setter
func lua_SmallestNonzeroFloat64_getter(L *lua.LState) int {
	var SmallestNonzeroFloat64 = lua.LNumber(math.SmallestNonzeroFloat64)
	L.Push(SmallestNonzeroFloat64)
	return 1
}

// lua_Sqrt2_getter 获取常量 Sqrt2 的值
// Lua 用法: local value = mypkg.Sqrt2
// 注意: 常量只读，无 setter
func lua_Sqrt2_getter(L *lua.LState) int {
	var Sqrt2 = lua.LNumber(math.Sqrt2)
	L.Push(Sqrt2)
	return 1
}

// lua_SqrtE_getter 获取常量 SqrtE 的值
// Lua 用法: local value = mypkg.SqrtE
// 注意: 常量只读，无 setter
func lua_SqrtE_getter(L *lua.LState) int {
	var SqrtE = lua.LNumber(math.SqrtE)
	L.Push(SqrtE)
	return 1
}

// lua_SqrtPhi_getter 获取常量 SqrtPhi 的值
// Lua 用法: local value = mypkg.SqrtPhi
// 注意: 常量只读，无 setter
func lua_SqrtPhi_getter(L *lua.LState) int {
	var SqrtPhi = lua.LNumber(math.SqrtPhi)
	L.Push(SqrtPhi)
	return 1
}

// lua_SqrtPi_getter 获取常量 SqrtPi 的值
// Lua 用法: local value = mypkg.SqrtPi
// 注意: 常量只读，无 setter
func lua_SqrtPi_getter(L *lua.LState) int {
	var SqrtPi = lua.LNumber(math.SqrtPi)
	L.Push(SqrtPi)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("math") 时执行
// 返回包含所有导出函数、变量、常量的表
func loader(L *lua.LState) int {

	// 创建模块表
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString(LuaPackageName))
	L.SetGlobal(LuaPackageName, tb)

	// 创建 metatable 用于访问变量和常量
	mt := L.NewTypeMetatable(LuaPackageName)
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		key := L.CheckString(2)
		if len(key) > 0 {
			switch key {
			case "E":
				return lua_E_getter(L)
			case "Ln10":
				return lua_Ln10_getter(L)
			case "Ln2":
				return lua_Ln2_getter(L)
			case "Log10E":
				return lua_Log10E_getter(L)
			case "Log2E":
				return lua_Log2E_getter(L)
			case "MaxFloat32":
				return lua_MaxFloat32_getter(L)
			case "MaxFloat64":
				return lua_MaxFloat64_getter(L)
			case "MaxInt":
				return lua_MaxInt_getter(L)
			case "MaxInt16":
				return lua_MaxInt16_getter(L)
			case "MaxInt32":
				return lua_MaxInt32_getter(L)
			case "MaxInt64":
				return lua_MaxInt64_getter(L)
			case "MaxInt8":
				return lua_MaxInt8_getter(L)
			case "MaxUint":
				return lua_MaxUint_getter(L)
			case "MaxUint16":
				return lua_MaxUint16_getter(L)
			case "MaxUint32":
				return lua_MaxUint32_getter(L)
			case "MaxUint64":
				return lua_MaxUint64_getter(L)
			case "MaxUint8":
				return lua_MaxUint8_getter(L)
			case "MinInt":
				return lua_MinInt_getter(L)
			case "MinInt16":
				return lua_MinInt16_getter(L)
			case "MinInt32":
				return lua_MinInt32_getter(L)
			case "MinInt64":
				return lua_MinInt64_getter(L)
			case "MinInt8":
				return lua_MinInt8_getter(L)
			case "Phi":
				return lua_Phi_getter(L)
			case "Pi":
				return lua_Pi_getter(L)
			case "SmallestNonzeroFloat32":
				return lua_SmallestNonzeroFloat32_getter(L)
			case "SmallestNonzeroFloat64":
				return lua_SmallestNonzeroFloat64_getter(L)
			case "Sqrt2":
				return lua_Sqrt2_getter(L)
			case "SqrtE":
				return lua_SqrtE_getter(L)
			case "SqrtPhi":
				return lua_SqrtPhi_getter(L)
			case "SqrtPi":
				return lua_SqrtPi_getter(L)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		key := L.CheckString(2)
		if len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("Abs", L.NewFunction(lua_Abs))
	tb.RawSetString("Acos", L.NewFunction(lua_Acos))
	tb.RawSetString("Acosh", L.NewFunction(lua_Acosh))
	tb.RawSetString("Asin", L.NewFunction(lua_Asin))
	tb.RawSetString("Asinh", L.NewFunction(lua_Asinh))
	tb.RawSetString("Atan", L.NewFunction(lua_Atan))
	tb.RawSetString("Atan2", L.NewFunction(lua_Atan2))
	tb.RawSetString("Atanh", L.NewFunction(lua_Atanh))
	tb.RawSetString("Cbrt", L.NewFunction(lua_Cbrt))
	tb.RawSetString("Ceil", L.NewFunction(lua_Ceil))
	tb.RawSetString("Copysign", L.NewFunction(lua_Copysign))
	tb.RawSetString("Cos", L.NewFunction(lua_Cos))
	tb.RawSetString("Cosh", L.NewFunction(lua_Cosh))
	tb.RawSetString("Dim", L.NewFunction(lua_Dim))
	tb.RawSetString("Erf", L.NewFunction(lua_Erf))
	tb.RawSetString("Erfc", L.NewFunction(lua_Erfc))
	tb.RawSetString("Erfcinv", L.NewFunction(lua_Erfcinv))
	tb.RawSetString("Erfinv", L.NewFunction(lua_Erfinv))
	tb.RawSetString("Exp", L.NewFunction(lua_Exp))
	tb.RawSetString("Exp2", L.NewFunction(lua_Exp2))
	tb.RawSetString("Expm1", L.NewFunction(lua_Expm1))
	tb.RawSetString("FMA", L.NewFunction(lua_FMA))
	tb.RawSetString("Float32bits", L.NewFunction(lua_Float32bits))
	tb.RawSetString("Float32frombits", L.NewFunction(lua_Float32frombits))
	tb.RawSetString("Float64bits", L.NewFunction(lua_Float64bits))
	tb.RawSetString("Float64frombits", L.NewFunction(lua_Float64frombits))
	tb.RawSetString("Floor", L.NewFunction(lua_Floor))
	tb.RawSetString("Frexp", L.NewFunction(lua_Frexp))
	tb.RawSetString("Gamma", L.NewFunction(lua_Gamma))
	tb.RawSetString("Hypot", L.NewFunction(lua_Hypot))
	tb.RawSetString("Ilogb", L.NewFunction(lua_Ilogb))
	tb.RawSetString("Inf", L.NewFunction(lua_Inf))
	tb.RawSetString("IsInf", L.NewFunction(lua_IsInf))
	tb.RawSetString("IsNaN", L.NewFunction(lua_IsNaN))
	tb.RawSetString("J0", L.NewFunction(lua_J0))
	tb.RawSetString("J1", L.NewFunction(lua_J1))
	tb.RawSetString("Jn", L.NewFunction(lua_Jn))
	tb.RawSetString("Ldexp", L.NewFunction(lua_Ldexp))
	tb.RawSetString("Lgamma", L.NewFunction(lua_Lgamma))
	tb.RawSetString("Log", L.NewFunction(lua_Log))
	tb.RawSetString("Log10", L.NewFunction(lua_Log10))
	tb.RawSetString("Log1p", L.NewFunction(lua_Log1p))
	tb.RawSetString("Log2", L.NewFunction(lua_Log2))
	tb.RawSetString("Logb", L.NewFunction(lua_Logb))
	tb.RawSetString("Max", L.NewFunction(lua_Max))
	tb.RawSetString("Min", L.NewFunction(lua_Min))
	tb.RawSetString("Mod", L.NewFunction(lua_Mod))
	tb.RawSetString("Modf", L.NewFunction(lua_Modf))
	tb.RawSetString("NaN", L.NewFunction(lua_NaN))
	tb.RawSetString("Nextafter", L.NewFunction(lua_Nextafter))
	tb.RawSetString("Nextafter32", L.NewFunction(lua_Nextafter32))
	tb.RawSetString("Pow", L.NewFunction(lua_Pow))
	tb.RawSetString("Pow10", L.NewFunction(lua_Pow10))
	tb.RawSetString("Remainder", L.NewFunction(lua_Remainder))
	tb.RawSetString("Round", L.NewFunction(lua_Round))
	tb.RawSetString("RoundToEven", L.NewFunction(lua_RoundToEven))
	tb.RawSetString("Signbit", L.NewFunction(lua_Signbit))
	tb.RawSetString("Sin", L.NewFunction(lua_Sin))
	tb.RawSetString("Sincos", L.NewFunction(lua_Sincos))
	tb.RawSetString("Sinh", L.NewFunction(lua_Sinh))
	tb.RawSetString("Sqrt", L.NewFunction(lua_Sqrt))
	tb.RawSetString("Tan", L.NewFunction(lua_Tan))
	tb.RawSetString("Tanh", L.NewFunction(lua_Tanh))
	tb.RawSetString("Trunc", L.NewFunction(lua_Trunc))
	tb.RawSetString("Y0", L.NewFunction(lua_Y0))
	tb.RawSetString("Y1", L.NewFunction(lua_Y1))
	tb.RawSetString("Yn", L.NewFunction(lua_Yn))

	// 注册所有类型

	return 1
}

// Preload 注册模块到 Lua 的 package.preload 表
// 使用方式:
//
//	L := lua.NewState()
//	defer L.Close()
//	Preload(L)
//	if err := L.DoFile("script.lua"); err != nil {
//	    panic(err)
//	}
//
// Lua 脚本中:
//
//	local mypkg = require("math")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
