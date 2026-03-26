package lua_parser

import (
	"go/parser"
	"go/token"
	"io/fs"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "parser"

// ============================================================
//
// # Mode - Lua 类型绑定
//
// ============================================================

// Go 类型: *parser.Mode
// Lua 类型: Mode
// Metatable 名称: parser.Mode
// LuaValueToMode 将 Lua 值转换为 Go *parser.Mode 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *parser.Mode: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToMode(L *lua.LState, lv lua.LValue) *parser.Mode {
	return converter.LuaValueToGoGeneric[*parser.Mode](L, lv)
}

// ModeToLuaValue 将 Go *parser.Mode 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ModeToLuaValue(L *lua.LState, obj *parser.Mode) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// registerMode 注册 Mode 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerMode(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*parser.Mode](L)
	L.SetField(mt, "__metatable", lua.LString("parser.Mode"))
	getter := map[string]func(L *lua.LState, obj *parser.Mode) lua.LValue{}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToMode)))

	setter := map[string]func(L *lua.LState, obj *parser.Mode, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToMode)))

	// 注册构造方法
	creatorFunc := func() *parser.Mode { return new(parser.Mode) }
	convertFunc := ModeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Mode"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*parser.Mode](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Mode", tb)
}

func lua_ParseDir(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*token.FileSet](L, L.Get(1))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 func(fs.FileInfo) bool
	if value, ok := (L.Get(3)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg3 = func(a1 fs.FileInfo) bool {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = converter.GoGenericToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}
	var arg4 = (parser.Mode)(lua.LVAsNumber(L.Get(4)))

	result1, result2 := parser.ParseDir(arg1, arg2, arg3, arg4)

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseExpr(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := parser.ParseExpr(arg1)

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseExprFrom(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*token.FileSet](L, L.Get(1))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = converter.LuaValueToGoAny(L, L.Get(3))
	var arg4 = (parser.Mode)(lua.LVAsNumber(L.Get(4)))

	result1, result2 := parser.ParseExprFrom(arg1, arg2, arg3, arg4)

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseFile(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*token.FileSet](L, L.Get(1))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = converter.LuaValueToGoAny(L, L.Get(3))
	var arg4 = (parser.Mode)(lua.LVAsNumber(L.Get(4)))

	result1, result2 := parser.ParseFile(arg1, arg2, arg3, arg4)

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

// lua_AllErrors_getter 获取常量 AllErrors 的值
// Lua 用法: local value = mypkg.AllErrors
// 注意: 常量只读，无 setter
func lua_AllErrors_getter(L *lua.LState) lua.LValue {
	var AllErrors = lua.LNumber(parser.AllErrors)
	return AllErrors
}

// lua_DeclarationErrors_getter 获取常量 DeclarationErrors 的值
// Lua 用法: local value = mypkg.DeclarationErrors
// 注意: 常量只读，无 setter
func lua_DeclarationErrors_getter(L *lua.LState) lua.LValue {
	var DeclarationErrors = lua.LNumber(parser.DeclarationErrors)
	return DeclarationErrors
}

// lua_ImportsOnly_getter 获取常量 ImportsOnly 的值
// Lua 用法: local value = mypkg.ImportsOnly
// 注意: 常量只读，无 setter
func lua_ImportsOnly_getter(L *lua.LState) lua.LValue {
	var ImportsOnly = lua.LNumber(parser.ImportsOnly)
	return ImportsOnly
}

// lua_PackageClauseOnly_getter 获取常量 PackageClauseOnly 的值
// Lua 用法: local value = mypkg.PackageClauseOnly
// 注意: 常量只读，无 setter
func lua_PackageClauseOnly_getter(L *lua.LState) lua.LValue {
	var PackageClauseOnly = lua.LNumber(parser.PackageClauseOnly)
	return PackageClauseOnly
}

// lua_ParseComments_getter 获取常量 ParseComments 的值
// Lua 用法: local value = mypkg.ParseComments
// 注意: 常量只读，无 setter
func lua_ParseComments_getter(L *lua.LState) lua.LValue {
	var ParseComments = lua.LNumber(parser.ParseComments)
	return ParseComments
}

// lua_SkipObjectResolution_getter 获取常量 SkipObjectResolution 的值
// Lua 用法: local value = mypkg.SkipObjectResolution
// 注意: 常量只读，无 setter
func lua_SkipObjectResolution_getter(L *lua.LState) lua.LValue {
	var SkipObjectResolution = lua.LNumber(parser.SkipObjectResolution)
	return SkipObjectResolution
}

// lua_SpuriousErrors_getter 获取常量 SpuriousErrors 的值
// Lua 用法: local value = mypkg.SpuriousErrors
// 注意: 常量只读，无 setter
func lua_SpuriousErrors_getter(L *lua.LState) lua.LValue {
	var SpuriousErrors = lua.LNumber(parser.SpuriousErrors)
	return SpuriousErrors
}

// lua_Trace_getter 获取常量 Trace 的值
// Lua 用法: local value = mypkg.Trace
// 注意: 常量只读，无 setter
func lua_Trace_getter(L *lua.LState) lua.LValue {
	var Trace = lua.LNumber(parser.Trace)
	return Trace
}

// loader 模块加载函数
// 当 Lua 调用 require("parser") 时执行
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
		"AllErrors":            lua_AllErrors_getter,
		"DeclarationErrors":    lua_DeclarationErrors_getter,
		"ImportsOnly":          lua_ImportsOnly_getter,
		"PackageClauseOnly":    lua_PackageClauseOnly_getter,
		"ParseComments":        lua_ParseComments_getter,
		"SkipObjectResolution": lua_SkipObjectResolution_getter,
		"SpuriousErrors":       lua_SpuriousErrors_getter,
		"Trace":                lua_Trace_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("ParseDir", L.NewFunction(lua_ParseDir))
	tb.RawSetString("ParseExpr", L.NewFunction(lua_ParseExpr))
	tb.RawSetString("ParseExprFrom", L.NewFunction(lua_ParseExprFrom))
	tb.RawSetString("ParseFile", L.NewFunction(lua_ParseFile))

	// 注册所有类型
	registerMode(L, tb)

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
//	local mypkg = require("parser")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
