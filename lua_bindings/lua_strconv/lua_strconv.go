package lua_strconv

import (
	"luacodegenerator/pkg/converter"
	"strconv"

	lua "github.com/yuin/gopher-lua"
)

var LuaPackageName = "strconv"

// ============================================================
//
// # NumError - Lua 类型绑定
//
// ============================================================

// Go 类型: *strconv.NumError
// Lua 类型: NumError
// Metatable 名称: strconv.NumError
// LuaValueToNumError 将 Lua 值转换为 Go *strconv.NumError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *strconv.NumError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToNumError(L *lua.LState, lv lua.LValue) *strconv.NumError {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*strconv.NumError)
	if !ok {
		L.ArgError(1, "is not '*strconv.NumError'")
		return nil
	}
	return obj
}

// NumErrorToLuaValue 将 Go *strconv.NumError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func NumErrorToLuaValue(L *lua.LState, obj *strconv.NumError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "strconv.NumError")
}

// lua_NumError_Func_getter 获取 NumError.Func 字段值
// Lua 用法: local value = obj.Func
func lua_NumError_Func_getter(L *lua.LState, obj *strconv.NumError) int {
	var Func = lua.LString(obj.Func)
	L.Push(Func)
	return 1
}

// lua_NumError_Func_setter 设置 NumError.Func 字段值
// Lua 用法: obj.Func = value
func lua_NumError_Func_setter(L *lua.LState, obj *strconv.NumError, index int) int {
	var Func = (string)(lua.LVAsString(L.Get(index)))
	obj.Func = Func
	return 0
}

// lua_NumError_Num_getter 获取 NumError.Num 字段值
// Lua 用法: local value = obj.Num
func lua_NumError_Num_getter(L *lua.LState, obj *strconv.NumError) int {
	var Num = lua.LString(obj.Num)
	L.Push(Num)
	return 1
}

// lua_NumError_Num_setter 设置 NumError.Num 字段值
// Lua 用法: obj.Num = value
func lua_NumError_Num_setter(L *lua.LState, obj *strconv.NumError, index int) int {
	var Num = (string)(lua.LVAsString(L.Get(index)))
	obj.Num = Num
	return 0
}

// lua_NumError_Err_getter 获取 NumError.Err 字段值
// Lua 用法: local value = obj.Err
func lua_NumError_Err_getter(L *lua.LState, obj *strconv.NumError) int {
	var Err = converter.GoErrorToLuaValue(obj.Err)
	L.Push(Err)
	return 1
}

// lua_NumError_Err_setter 设置 NumError.Err 字段值
// Lua 用法: obj.Err = value
func lua_NumError_Err_setter(L *lua.LState, obj *strconv.NumError, index int) int {
	var Err = converter.LuaValueToGoError(L, L.Get(index))
	obj.Err = Err
	return 0
}

func lua_NumError_Error(L *lua.LState) int {
	if obj := LuaValueToNumError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_NumError_Unwrap(L *lua.LState) int {
	if obj := LuaValueToNumError(L, L.Get(1)); obj != nil {

		result1 := obj.Unwrap()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Unwrap'")
	return 0
}

// registerNumError 注册 NumError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerNumError(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("strconv.NumError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToNumError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_NumError_Error))
				return 1
			case "Unwrap":
				L.Push(L.NewFunction(lua_NumError_Unwrap))
				return 1
			case "Func":
				return lua_NumError_Func_getter(L, obj)
			case "Num":
				return lua_NumError_Num_getter(L, obj)
			case "Err":
				return lua_NumError_Err_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToNumError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Func":
				return lua_NumError_Func_setter(L, obj, 3)
			case "Num":
				return lua_NumError_Num_setter(L, obj, 3)
			case "Err":
				return lua_NumError_Err_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *strconv.NumError { return new(strconv.NumError) }
	convertFunc := NumErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("NumError"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("NumError", tb)
}

func lua_AppendBool(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (bool)(lua.LVAsBool(L.Get(2)))

	result1 := strconv.AppendBool(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_AppendFloat(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (float64)(lua.LVAsNumber(L.Get(2)))
	var arg3 = converter.LuaValueToGoAny(L, L.Get(3)).(byte)
	var arg4 = (int)(lua.LVAsNumber(L.Get(4)))
	var arg5 = (int)(lua.LVAsNumber(L.Get(5)))

	result1 := strconv.AppendFloat(arg1, arg2, arg3, arg4, arg5)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_AppendInt(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (int64)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))

	result1 := strconv.AppendInt(arg1, arg2, arg3)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_AppendQuote(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strconv.AppendQuote(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_AppendQuoteRune(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (rune)(lua.LVAsNumber(L.Get(2)))

	result1 := strconv.AppendQuoteRune(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_AppendQuoteRuneToASCII(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (rune)(lua.LVAsNumber(L.Get(2)))

	result1 := strconv.AppendQuoteRuneToASCII(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_AppendQuoteRuneToGraphic(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (rune)(lua.LVAsNumber(L.Get(2)))

	result1 := strconv.AppendQuoteRuneToGraphic(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_AppendQuoteToASCII(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strconv.AppendQuoteToASCII(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_AppendQuoteToGraphic(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := strconv.AppendQuoteToGraphic(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_AppendUint(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (uint64)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))

	result1 := strconv.AppendUint(arg1, arg2, arg3)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Atoi(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := strconv.Atoi(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_CanBackquote(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := strconv.CanBackquote(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_FormatBool(L *lua.LState) int {
	var arg1 = (bool)(lua.LVAsBool(L.Get(1)))

	result1 := strconv.FormatBool(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_FormatComplex(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(complex128)
	var arg2 = converter.LuaValueToGoAny(L, L.Get(2)).(byte)
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))
	var arg4 = (int)(lua.LVAsNumber(L.Get(4)))

	result1 := strconv.FormatComplex(arg1, arg2, arg3, arg4)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_FormatFloat(L *lua.LState) int {
	var arg1 = (float64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = converter.LuaValueToGoAny(L, L.Get(2)).(byte)
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))
	var arg4 = (int)(lua.LVAsNumber(L.Get(4)))

	result1 := strconv.FormatFloat(arg1, arg2, arg3, arg4)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_FormatInt(L *lua.LState) int {
	var arg1 = (int64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

	result1 := strconv.FormatInt(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_FormatUint(L *lua.LState) int {
	var arg1 = (uint64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

	result1 := strconv.FormatUint(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsGraphic(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := strconv.IsGraphic(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsPrint(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := strconv.IsPrint(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Itoa(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))

	result1 := strconv.Itoa(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_ParseBool(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := strconv.ParseBool(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseComplex(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

	result1, result2 := strconv.ParseComplex(arg1, arg2)

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseFloat(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

	result1, result2 := strconv.ParseFloat(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseInt(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))

	result1, result2 := strconv.ParseInt(arg1, arg2, arg3)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseUint(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))

	result1, result2 := strconv.ParseUint(arg1, arg2, arg3)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Quote(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := strconv.Quote(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_QuoteRune(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := strconv.QuoteRune(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_QuoteRuneToASCII(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := strconv.QuoteRuneToASCII(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_QuoteRuneToGraphic(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := strconv.QuoteRuneToGraphic(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_QuoteToASCII(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := strconv.QuoteToASCII(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_QuoteToGraphic(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := strconv.QuoteToGraphic(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_QuotedPrefix(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := strconv.QuotedPrefix(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Unquote(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := strconv.Unquote(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_UnquoteChar(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = converter.LuaValueToGoAny(L, L.Get(2)).(byte)

	result1, result2, result3, result4 := strconv.UnquoteChar(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = lua.LBool(result2)
	L.Push(lresult2)
	var lresult3 = lua.LString(result3)
	L.Push(lresult3)
	var lresult4 = converter.GoErrorToLuaValue(result4)
	L.Push(lresult4)
	return 4
}

// lua_ErrRange_getter 获取 ErrRange 字段值
// Lua 用法: local value = obj.ErrRange
func lua_ErrRange_getter(L *lua.LState) int {
	var ErrRange = converter.GoErrorToLuaValue(strconv.ErrRange)
	L.Push(ErrRange)
	return 1
}

// lua_ErrRange_setter 设置 ErrRange 字段值
// Lua 用法: obj.ErrRange = value
func lua_ErrRange_setter(L *lua.LState, index int) int {
	var ErrRange = converter.LuaValueToGoError(L, L.Get(index))
	strconv.ErrRange = ErrRange
	return 0
}

// lua_ErrSyntax_getter 获取 ErrSyntax 字段值
// Lua 用法: local value = obj.ErrSyntax
func lua_ErrSyntax_getter(L *lua.LState) int {
	var ErrSyntax = converter.GoErrorToLuaValue(strconv.ErrSyntax)
	L.Push(ErrSyntax)
	return 1
}

// lua_ErrSyntax_setter 设置 ErrSyntax 字段值
// Lua 用法: obj.ErrSyntax = value
func lua_ErrSyntax_setter(L *lua.LState, index int) int {
	var ErrSyntax = converter.LuaValueToGoError(L, L.Get(index))
	strconv.ErrSyntax = ErrSyntax
	return 0
}

// lua_IntSize_getter 获取常量 IntSize 的值
// Lua 用法: local value = mypkg.IntSize
// 注意: 常量只读，无 setter
func lua_IntSize_getter(L *lua.LState) int {
	var IntSize = lua.LNumber(strconv.IntSize)
	L.Push(IntSize)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("strconv") 时执行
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
			case "ErrRange":
				return lua_ErrRange_getter(L)
			case "ErrSyntax":
				return lua_ErrSyntax_getter(L)
			case "IntSize":
				return lua_IntSize_getter(L)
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
			case "ErrRange":
				return lua_ErrRange_setter(L, 3)
			case "ErrSyntax":
				return lua_ErrSyntax_setter(L, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("AppendBool", L.NewFunction(lua_AppendBool))
	tb.RawSetString("AppendFloat", L.NewFunction(lua_AppendFloat))
	tb.RawSetString("AppendInt", L.NewFunction(lua_AppendInt))
	tb.RawSetString("AppendQuote", L.NewFunction(lua_AppendQuote))
	tb.RawSetString("AppendQuoteRune", L.NewFunction(lua_AppendQuoteRune))
	tb.RawSetString("AppendQuoteRuneToASCII", L.NewFunction(lua_AppendQuoteRuneToASCII))
	tb.RawSetString("AppendQuoteRuneToGraphic", L.NewFunction(lua_AppendQuoteRuneToGraphic))
	tb.RawSetString("AppendQuoteToASCII", L.NewFunction(lua_AppendQuoteToASCII))
	tb.RawSetString("AppendQuoteToGraphic", L.NewFunction(lua_AppendQuoteToGraphic))
	tb.RawSetString("AppendUint", L.NewFunction(lua_AppendUint))
	tb.RawSetString("Atoi", L.NewFunction(lua_Atoi))
	tb.RawSetString("CanBackquote", L.NewFunction(lua_CanBackquote))
	tb.RawSetString("FormatBool", L.NewFunction(lua_FormatBool))
	tb.RawSetString("FormatComplex", L.NewFunction(lua_FormatComplex))
	tb.RawSetString("FormatFloat", L.NewFunction(lua_FormatFloat))
	tb.RawSetString("FormatInt", L.NewFunction(lua_FormatInt))
	tb.RawSetString("FormatUint", L.NewFunction(lua_FormatUint))
	tb.RawSetString("IsGraphic", L.NewFunction(lua_IsGraphic))
	tb.RawSetString("IsPrint", L.NewFunction(lua_IsPrint))
	tb.RawSetString("Itoa", L.NewFunction(lua_Itoa))
	tb.RawSetString("ParseBool", L.NewFunction(lua_ParseBool))
	tb.RawSetString("ParseComplex", L.NewFunction(lua_ParseComplex))
	tb.RawSetString("ParseFloat", L.NewFunction(lua_ParseFloat))
	tb.RawSetString("ParseInt", L.NewFunction(lua_ParseInt))
	tb.RawSetString("ParseUint", L.NewFunction(lua_ParseUint))
	tb.RawSetString("Quote", L.NewFunction(lua_Quote))
	tb.RawSetString("QuoteRune", L.NewFunction(lua_QuoteRune))
	tb.RawSetString("QuoteRuneToASCII", L.NewFunction(lua_QuoteRuneToASCII))
	tb.RawSetString("QuoteRuneToGraphic", L.NewFunction(lua_QuoteRuneToGraphic))
	tb.RawSetString("QuoteToASCII", L.NewFunction(lua_QuoteToASCII))
	tb.RawSetString("QuoteToGraphic", L.NewFunction(lua_QuoteToGraphic))
	tb.RawSetString("QuotedPrefix", L.NewFunction(lua_QuotedPrefix))
	tb.RawSetString("Unquote", L.NewFunction(lua_Unquote))
	tb.RawSetString("UnquoteChar", L.NewFunction(lua_UnquoteChar))

	// 注册所有类型
	registerNumError(L, tb)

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
//	local mypkg = require("strconv")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
