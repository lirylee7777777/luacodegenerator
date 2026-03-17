package lua_errors

import (
	"errors"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
)

var LuaPackageName = "errors"

func lua_As(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoError(L, L.Get(1))
	var arg2 = converter.LuaValueToGoAny(L, L.Get(2))

	result1 := errors.As(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Is(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoError(L, L.Get(1))
	var arg2 = converter.LuaValueToGoError(L, L.Get(2))

	result1 := errors.Is(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Join(L *lua.LState) int {
	var arg1 = []error{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoError(L, L.Get(i))
		arg1 = append(arg1, gv)
	}

	result1 := errors.Join(arg1...)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_New(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := errors.New(arg1)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_Unwrap(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoError(L, L.Get(1))

	result1 := errors.Unwrap(arg1)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

// lua_ErrUnsupported_getter 获取 ErrUnsupported 字段值
// Lua 用法: local value = obj.ErrUnsupported
func lua_ErrUnsupported_getter(L *lua.LState) int {
	var ErrUnsupported = converter.GoErrorToLuaValue(errors.ErrUnsupported)
	L.Push(ErrUnsupported)
	return 1
}

// lua_ErrUnsupported_setter 设置 ErrUnsupported 字段值
// Lua 用法: obj.ErrUnsupported = value
func lua_ErrUnsupported_setter(L *lua.LState, index int) int {
	var ErrUnsupported = converter.LuaValueToGoError(L, L.Get(index))
	errors.ErrUnsupported = ErrUnsupported
	return 0
}

// loader 模块加载函数
// 当 Lua 调用 require("errors") 时执行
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
			case "ErrUnsupported":
				return lua_ErrUnsupported_getter(L)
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
			case "ErrUnsupported":
				return lua_ErrUnsupported_setter(L, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("As", L.NewFunction(lua_As))
	tb.RawSetString("Is", L.NewFunction(lua_Is))
	tb.RawSetString("Join", L.NewFunction(lua_Join))
	tb.RawSetString("New", L.NewFunction(lua_New))
	tb.RawSetString("Unwrap", L.NewFunction(lua_Unwrap))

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
//	local mypkg = require("errors")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
