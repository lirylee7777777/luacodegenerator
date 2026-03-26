package lua_md5

import (
	"crypto/md5"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "md5"

func lua_New(L *lua.LState) int {

	result1 := md5.New()

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Sum(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))

	result1 := md5.Sum(arg1)

	var lresult1 = lua.LString(result1[:])
	L.Push(lresult1)
	return 1
}

// lua_BlockSize_getter 获取常量 BlockSize 的值
// Lua 用法: local value = mypkg.BlockSize
// 注意: 常量只读，无 setter
func lua_BlockSize_getter(L *lua.LState) lua.LValue {
	var BlockSize = lua.LNumber(md5.BlockSize)
	return BlockSize
}

// lua_Size_getter 获取常量 Size 的值
// Lua 用法: local value = mypkg.Size
// 注意: 常量只读，无 setter
func lua_Size_getter(L *lua.LState) lua.LValue {
	var Size = lua.LNumber(md5.Size)
	return Size
}

// loader 模块加载函数
// 当 Lua 调用 require("md5") 时执行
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
		"BlockSize": lua_BlockSize_getter,
		"Size":      lua_Size_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("New", L.NewFunction(lua_New))
	tb.RawSetString("Sum", L.NewFunction(lua_Sum))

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
//	local mypkg = require("md5")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
