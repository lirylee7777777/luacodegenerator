package lua_utils

import (
	"luacodegenerator/pkg/converter"
	"luacodegenerator/pkg/utils"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "utils"

// ============================================================
//
// # LStatePool - Lua 类型绑定
//
// ============================================================

// Go 类型: *utils.LStatePool
// Lua 类型: LStatePool
// Metatable 名称: utils.LStatePool
// LuaValueToLStatePool 将 Lua 值转换为 Go *utils.LStatePool 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *utils.LStatePool: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLStatePool(L *lua.LState, lv lua.LValue) *utils.LStatePool {
	return converter.LuaValueToGoGeneric[*utils.LStatePool](L, lv)
}

// LStatePoolToLuaValue 将 Go *utils.LStatePool 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LStatePoolToLuaValue(L *lua.LState, obj *utils.LStatePool) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_LStatePool_Get(L *lua.LState) int {
	if obj := LuaValueToLStatePool(L, L.Get(1)); obj != nil {

		result1 := obj.Get()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Get'")
	return 0
}

func lua_LStatePool_Put(L *lua.LState) int {
	if obj := LuaValueToLStatePool(L, L.Get(1)); obj != nil {

		obj.Put(L)

		return 0
	}
	L.ArgError(1, "does not 'Put'")
	return 0
}

// registerLStatePool 注册 LStatePool 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLStatePool(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*utils.LStatePool](L)
	L.SetField(mt, "__metatable", lua.LString("utils.LStatePool"))
	getter := map[string]func(L *lua.LState, obj *utils.LStatePool) lua.LValue{
		"Get": func(L *lua.LState, obj *utils.LStatePool) lua.LValue { return L.NewFunction(lua_LStatePool_Get) },
		"Put": func(L *lua.LState, obj *utils.LStatePool) lua.LValue { return L.NewFunction(lua_LStatePool_Put) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLStatePool)))

	setter := map[string]func(L *lua.LState, obj *utils.LStatePool, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLStatePool)))

	// 注册构造方法
	creatorFunc := func() *utils.LStatePool { return new(utils.LStatePool) }
	convertFunc := LStatePoolToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LStatePool"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*utils.LStatePool](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("LStatePool", tb)
}

func lua_AsyncRunMultiple(L *lua.LState) int {
	var arg2 = L.Get(1).(*lua.LFunction)
	var arg3 = L.Get(2).(*lua.LTable)

	result1 := utils.AsyncRunMultiple(L, arg2, arg3)

	var lresult1 = result1
	L.Push(lresult1)
	return 1
}

func lua_AsyncRunSingle(L *lua.LState) int {
	var arg2 = L.Get(1).(*lua.LFunction)
	var arg3 = []lua.LValue{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = L.Get(i)
		arg3 = append(arg3, gv)
	}

	utils.AsyncRunSingle(L, arg2, arg3...)

	return 0
}

func lua_DebugDump(L *lua.LState) int {
	var arg1 = L.Get(1)
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))

	utils.DebugDump(arg1, arg2, arg3)

	return 0
}

func lua_DebugLStatePtr(L *lua.LState) int {

	result1 := utils.DebugLStatePtr(L)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_DebugPrintStack(L *lua.LState) int {

	utils.DebugPrintStack(L)

	return 0
}

func lua_GetRegistryValue(L *lua.LState) int {
	var arg2 = (string)(lua.LVAsString(L.Get(1)))
	var arg3 utils.RegistryValueCreator[any]
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg3 = func(a1 *lua.LState) any {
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
			var r1 = converter.LuaValueToGoAny(L, L.Get(-1))
			L.Pop(1)
			return r1
		}
	}

	result1 := utils.GetRegistryValue(L, arg2, arg3)

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewLStatePool(L *lua.LState) int {

	result1 := utils.NewLStatePool(L)

	var lresult1 = LStatePoolToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_SetRegistryValue(L *lua.LState) int {
	var arg2 = (string)(lua.LVAsString(L.Get(1)))
	var arg3 = converter.LuaValueToGoAny(L, L.Get(2))

	result1 := utils.SetRegistryValue(L, arg2, arg3)

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("utils") 时执行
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
	tb.RawSetString("AsyncRunMultiple", L.NewFunction(lua_AsyncRunMultiple))
	tb.RawSetString("AsyncRunSingle", L.NewFunction(lua_AsyncRunSingle))
	tb.RawSetString("DebugDump", L.NewFunction(lua_DebugDump))
	tb.RawSetString("DebugLStatePtr", L.NewFunction(lua_DebugLStatePtr))
	tb.RawSetString("DebugPrintStack", L.NewFunction(lua_DebugPrintStack))
	tb.RawSetString("GetRegistryValue", L.NewFunction(lua_GetRegistryValue))
	tb.RawSetString("NewLStatePool", L.NewFunction(lua_NewLStatePool))
	tb.RawSetString("SetRegistryValue", L.NewFunction(lua_SetRegistryValue))

	// 注册所有类型
	registerLStatePool(L, tb)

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
//	local mypkg = require("utils")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
