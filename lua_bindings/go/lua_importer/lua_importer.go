package lua_importer

import (
	"go/importer"
	"go/token"
	"io"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "importer"

func lua_Default(L *lua.LState) int {

	result1 := importer.Default()

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_For(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 importer.Lookup
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 string) (io.ReadCloser, error) {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LString(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoGeneric[io.ReadCloser](L, L.Get(-2))
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}

	result1 := importer.For(arg1, arg2)

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_ForCompiler(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoGeneric[*token.FileSet](L, L.Get(1))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 importer.Lookup
	if value, ok := (L.Get(3)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg3 = func(a1 string) (io.ReadCloser, error) {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var arg1 = lua.LString(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 2, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoGeneric[io.ReadCloser](L, L.Get(-2))
			var r2 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(2)
			return r1, r2
		}
	}

	result1 := importer.ForCompiler(arg1, arg2, arg3)

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("importer") 时执行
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
	tb.RawSetString("Default", L.NewFunction(lua_Default))
	tb.RawSetString("For", L.NewFunction(lua_For))
	tb.RawSetString("ForCompiler", L.NewFunction(lua_ForCompiler))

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
//	local mypkg = require("importer")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
