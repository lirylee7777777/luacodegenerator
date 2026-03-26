package lua_embed

import (
	"embed"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "embed"

// ============================================================
//
// # FS - Lua 类型绑定
//
// ============================================================

// Go 类型: *embed.FS
// Lua 类型: FS
// Metatable 名称: embed.FS
// LuaValueToFS 将 Lua 值转换为 Go *embed.FS 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *embed.FS: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFS(L *lua.LState, lv lua.LValue) *embed.FS {
	return converter.LuaValueToGoGeneric[*embed.FS](L, lv)
}

// FSToLuaValue 将 Go *embed.FS 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FSToLuaValue(L *lua.LState, obj *embed.FS) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_FS_Open(L *lua.LState) int {
	if obj := LuaValueToFS(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Open(arg1)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Open'")
	return 0
}

func lua_FS_ReadDir(L *lua.LState) int {
	if obj := LuaValueToFS(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.ReadDir(arg1)

		var lresult1 = L.NewTable()
		if len(result1) > 0 {
			for _, gv := range result1 {
				var lresult1_item = converter.GoGenericToLuaValue(L, gv)
				lresult1.Append(lresult1_item)
			}
		}
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ReadDir'")
	return 0
}

func lua_FS_ReadFile(L *lua.LState) int {
	if obj := LuaValueToFS(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.ReadFile(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ReadFile'")
	return 0
}

// registerFS 注册 FS 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFS(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*embed.FS](L)
	L.SetField(mt, "__metatable", lua.LString("embed.FS"))
	getter := map[string]func(L *lua.LState, obj *embed.FS) lua.LValue{
		"Open":     func(L *lua.LState, obj *embed.FS) lua.LValue { return L.NewFunction(lua_FS_Open) },
		"ReadDir":  func(L *lua.LState, obj *embed.FS) lua.LValue { return L.NewFunction(lua_FS_ReadDir) },
		"ReadFile": func(L *lua.LState, obj *embed.FS) lua.LValue { return L.NewFunction(lua_FS_ReadFile) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFS)))

	setter := map[string]func(L *lua.LState, obj *embed.FS, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFS)))

	// 注册构造方法
	creatorFunc := func() *embed.FS { return new(embed.FS) }
	convertFunc := FSToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FS"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*embed.FS](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("FS", tb)
}

// loader 模块加载函数
// 当 Lua 调用 require("embed") 时执行
// 返回包含所有导出函数、变量、常量的表
func loader(L *lua.LState) int {

	// 创建模块表
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString(LuaPackageName))
	L.SetGlobal(LuaPackageName, tb)

	// 创建 metatable 用于访问变量和常量
	mt := L.NewTypeMetatable(LuaPackageName)
	L.SetField(mt, "__name", lua.LString(LuaPackageName))
	getter := map[string]func(L *lua.LState) lua.LValue{}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数

	// 注册所有类型
	registerFS(L, tb)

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
//	local mypkg = require("embed")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
