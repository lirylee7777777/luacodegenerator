package lua_math

import (
	"luacodegenerator/pkg/converter"
	"math"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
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
func lua_E_getter(L *lua.LState) lua.LValue {
	var E = lua.LNumber(math.E)
	return E
}

// lua_Ln10_getter 获取常量 Ln10 的值
// Lua 用法: local value = mypkg.Ln10
// 注意: 常量只读，无 setter
func lua_Ln10_getter(L *lua.LState) lua.LValue {
	var Ln10 = lua.LNumber(math.Ln10)
	return Ln10
}

// lua_Ln2_getter 获取常量 Ln2 的值
// Lua 用法: local value = mypkg.Ln2
// 注意: 常量只读，无 setter
func lua_Ln2_getter(L *lua.LState) lua.LValue {
	var Ln2 = lua.LNumber(math.Ln2)
	return Ln2
}

// lua_Log10E_getter 获取常量 Log10E 的值
// Lua 用法: local value = mypkg.Log10E
// 注意: 常量只读，无 setter
func lua_Log10E_getter(L *lua.LState) lua.LValue {
	var Log10E = lua.LNumber(math.Log10E)
	return Log10E
}

// lua_Log2E_getter 获取常量 Log2E 的值
// Lua 用法: local value = mypkg.Log2E
// 注意: 常量只读，无 setter
func lua_Log2E_getter(L *lua.LState) lua.LValue {
	var Log2E = lua.LNumber(math.Log2E)
	return Log2E
}

// lua_MaxFloat32_getter 获取常量 MaxFloat32 的值
// Lua 用法: local value = mypkg.MaxFloat32
// 注意: 常量只读，无 setter
func lua_MaxFloat32_getter(L *lua.LState) lua.LValue {
	var MaxFloat32 = lua.LNumber(math.MaxFloat32)
	return MaxFloat32
}

// lua_MaxFloat64_getter 获取常量 MaxFloat64 的值
// Lua 用法: local value = mypkg.MaxFloat64
// 注意: 常量只读，无 setter
func lua_MaxFloat64_getter(L *lua.LState) lua.LValue {
	var MaxFloat64 = lua.LNumber(math.MaxFloat64)
	return MaxFloat64
}

// lua_MaxInt_getter 获取常量 MaxInt 的值
// Lua 用法: local value = mypkg.MaxInt
// 注意: 常量只读，无 setter
func lua_MaxInt_getter(L *lua.LState) lua.LValue {
	var MaxInt = lua.LNumber(math.MaxInt)
	return MaxInt
}

// lua_MaxInt16_getter 获取常量 MaxInt16 的值
// Lua 用法: local value = mypkg.MaxInt16
// 注意: 常量只读，无 setter
func lua_MaxInt16_getter(L *lua.LState) lua.LValue {
	var MaxInt16 = lua.LNumber(math.MaxInt16)
	return MaxInt16
}

// lua_MaxInt32_getter 获取常量 MaxInt32 的值
// Lua 用法: local value = mypkg.MaxInt32
// 注意: 常量只读，无 setter
func lua_MaxInt32_getter(L *lua.LState) lua.LValue {
	var MaxInt32 = lua.LNumber(math.MaxInt32)
	return MaxInt32
}

// lua_MaxInt64_getter 获取常量 MaxInt64 的值
// Lua 用法: local value = mypkg.MaxInt64
// 注意: 常量只读，无 setter
func lua_MaxInt64_getter(L *lua.LState) lua.LValue {
	var MaxInt64 = lua.LNumber(math.MaxInt64)
	return MaxInt64
}

// lua_MaxInt8_getter 获取常量 MaxInt8 的值
// Lua 用法: local value = mypkg.MaxInt8
// 注意: 常量只读，无 setter
func lua_MaxInt8_getter(L *lua.LState) lua.LValue {
	var MaxInt8 = lua.LNumber(math.MaxInt8)
	return MaxInt8
}

// lua_MaxUint_getter 获取常量 MaxUint 的值
// Lua 用法: local value = mypkg.MaxUint
// 注意: 常量只读，无 setter
func lua_MaxUint_getter(L *lua.LState) lua.LValue {
	var MaxUint = lua.LNumber(math.MaxUint)
	return MaxUint
}

// lua_MaxUint16_getter 获取常量 MaxUint16 的值
// Lua 用法: local value = mypkg.MaxUint16
// 注意: 常量只读，无 setter
func lua_MaxUint16_getter(L *lua.LState) lua.LValue {
	var MaxUint16 = lua.LNumber(math.MaxUint16)
	return MaxUint16
}

// lua_MaxUint32_getter 获取常量 MaxUint32 的值
// Lua 用法: local value = mypkg.MaxUint32
// 注意: 常量只读，无 setter
func lua_MaxUint32_getter(L *lua.LState) lua.LValue {
	var MaxUint32 = lua.LNumber(math.MaxUint32)
	return MaxUint32
}

// lua_MaxUint64_getter 获取常量 MaxUint64 的值
// Lua 用法: local value = mypkg.MaxUint64
// 注意: 常量只读，无 setter
func lua_MaxUint64_getter(L *lua.LState) lua.LValue {
	var MaxUint64 = lua.LNumber(math.MaxUint64)
	return MaxUint64
}

// lua_MaxUint8_getter 获取常量 MaxUint8 的值
// Lua 用法: local value = mypkg.MaxUint8
// 注意: 常量只读，无 setter
func lua_MaxUint8_getter(L *lua.LState) lua.LValue {
	var MaxUint8 = lua.LNumber(math.MaxUint8)
	return MaxUint8
}

// lua_MinInt_getter 获取常量 MinInt 的值
// Lua 用法: local value = mypkg.MinInt
// 注意: 常量只读，无 setter
func lua_MinInt_getter(L *lua.LState) lua.LValue {
	var MinInt = lua.LNumber(math.MinInt)
	return MinInt
}

// lua_MinInt16_getter 获取常量 MinInt16 的值
// Lua 用法: local value = mypkg.MinInt16
// 注意: 常量只读，无 setter
func lua_MinInt16_getter(L *lua.LState) lua.LValue {
	var MinInt16 = lua.LNumber(math.MinInt16)
	return MinInt16
}

// lua_MinInt32_getter 获取常量 MinInt32 的值
// Lua 用法: local value = mypkg.MinInt32
// 注意: 常量只读，无 setter
func lua_MinInt32_getter(L *lua.LState) lua.LValue {
	var MinInt32 = lua.LNumber(math.MinInt32)
	return MinInt32
}

// lua_MinInt64_getter 获取常量 MinInt64 的值
// Lua 用法: local value = mypkg.MinInt64
// 注意: 常量只读，无 setter
func lua_MinInt64_getter(L *lua.LState) lua.LValue {
	var MinInt64 = lua.LNumber(math.MinInt64)
	return MinInt64
}

// lua_MinInt8_getter 获取常量 MinInt8 的值
// Lua 用法: local value = mypkg.MinInt8
// 注意: 常量只读，无 setter
func lua_MinInt8_getter(L *lua.LState) lua.LValue {
	var MinInt8 = lua.LNumber(math.MinInt8)
	return MinInt8
}

// lua_Phi_getter 获取常量 Phi 的值
// Lua 用法: local value = mypkg.Phi
// 注意: 常量只读，无 setter
func lua_Phi_getter(L *lua.LState) lua.LValue {
	var Phi = lua.LNumber(math.Phi)
	return Phi
}

// lua_Pi_getter 获取常量 Pi 的值
// Lua 用法: local value = mypkg.Pi
// 注意: 常量只读，无 setter
func lua_Pi_getter(L *lua.LState) lua.LValue {
	var Pi = lua.LNumber(math.Pi)
	return Pi
}

// lua_SmallestNonzeroFloat32_getter 获取常量 SmallestNonzeroFloat32 的值
// Lua 用法: local value = mypkg.SmallestNonzeroFloat32
// 注意: 常量只读，无 setter
func lua_SmallestNonzeroFloat32_getter(L *lua.LState) lua.LValue {
	var SmallestNonzeroFloat32 = lua.LNumber(math.SmallestNonzeroFloat32)
	return SmallestNonzeroFloat32
}

// lua_SmallestNonzeroFloat64_getter 获取常量 SmallestNonzeroFloat64 的值
// Lua 用法: local value = mypkg.SmallestNonzeroFloat64
// 注意: 常量只读，无 setter
func lua_SmallestNonzeroFloat64_getter(L *lua.LState) lua.LValue {
	var SmallestNonzeroFloat64 = lua.LNumber(math.SmallestNonzeroFloat64)
	return SmallestNonzeroFloat64
}

// lua_Sqrt2_getter 获取常量 Sqrt2 的值
// Lua 用法: local value = mypkg.Sqrt2
// 注意: 常量只读，无 setter
func lua_Sqrt2_getter(L *lua.LState) lua.LValue {
	var Sqrt2 = lua.LNumber(math.Sqrt2)
	return Sqrt2
}

// lua_SqrtE_getter 获取常量 SqrtE 的值
// Lua 用法: local value = mypkg.SqrtE
// 注意: 常量只读，无 setter
func lua_SqrtE_getter(L *lua.LState) lua.LValue {
	var SqrtE = lua.LNumber(math.SqrtE)
	return SqrtE
}

// lua_SqrtPhi_getter 获取常量 SqrtPhi 的值
// Lua 用法: local value = mypkg.SqrtPhi
// 注意: 常量只读，无 setter
func lua_SqrtPhi_getter(L *lua.LState) lua.LValue {
	var SqrtPhi = lua.LNumber(math.SqrtPhi)
	return SqrtPhi
}

// lua_SqrtPi_getter 获取常量 SqrtPi 的值
// Lua 用法: local value = mypkg.SqrtPi
// 注意: 常量只读，无 setter
func lua_SqrtPi_getter(L *lua.LState) lua.LValue {
	var SqrtPi = lua.LNumber(math.SqrtPi)
	return SqrtPi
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
	L.SetField(mt, "__name", lua.LString(LuaPackageName))
	getter := map[string]func(L *lua.LState) lua.LValue{
		"E":                      lua_E_getter,
		"Ln10":                   lua_Ln10_getter,
		"Ln2":                    lua_Ln2_getter,
		"Log10E":                 lua_Log10E_getter,
		"Log2E":                  lua_Log2E_getter,
		"MaxFloat32":             lua_MaxFloat32_getter,
		"MaxFloat64":             lua_MaxFloat64_getter,
		"MaxInt":                 lua_MaxInt_getter,
		"MaxInt16":               lua_MaxInt16_getter,
		"MaxInt32":               lua_MaxInt32_getter,
		"MaxInt64":               lua_MaxInt64_getter,
		"MaxInt8":                lua_MaxInt8_getter,
		"MaxUint":                lua_MaxUint_getter,
		"MaxUint16":              lua_MaxUint16_getter,
		"MaxUint32":              lua_MaxUint32_getter,
		"MaxUint64":              lua_MaxUint64_getter,
		"MaxUint8":               lua_MaxUint8_getter,
		"MinInt":                 lua_MinInt_getter,
		"MinInt16":               lua_MinInt16_getter,
		"MinInt32":               lua_MinInt32_getter,
		"MinInt64":               lua_MinInt64_getter,
		"MinInt8":                lua_MinInt8_getter,
		"Phi":                    lua_Phi_getter,
		"Pi":                     lua_Pi_getter,
		"SmallestNonzeroFloat32": lua_SmallestNonzeroFloat32_getter,
		"SmallestNonzeroFloat64": lua_SmallestNonzeroFloat64_getter,
		"Sqrt2":                  lua_Sqrt2_getter,
		"SqrtE":                  lua_SqrtE_getter,
		"SqrtPhi":                lua_SqrtPhi_getter,
		"SqrtPi":                 lua_SqrtPi_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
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

	L.Push(tb)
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
