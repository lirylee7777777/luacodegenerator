package lua_md5

import (
	"crypto/md5"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
)

var LuaPackageName = "md5"

func lua_New(L *lua.LState) int {

	result1 := md5.New()

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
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
func lua_BlockSize_getter(L *lua.LState) int {
	var BlockSize = lua.LNumber(md5.BlockSize)
	L.Push(BlockSize)
	return 1
}

// lua_Size_getter 获取常量 Size 的值
// Lua 用法: local value = mypkg.Size
// 注意: 常量只读，无 setter
func lua_Size_getter(L *lua.LState) int {
	var Size = lua.LNumber(md5.Size)
	L.Push(Size)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("md5") 时执行
// 返回包含所有导出函数、变量、常量的表
func loader(L *lua.LState) int {
	// 注册所有类型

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
			case "BlockSize":
				return lua_BlockSize_getter(L)
			case "Size":
				return lua_Size_getter(L)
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
	tb.RawSetString("New", L.NewFunction(lua_New))
	tb.RawSetString("Sum", L.NewFunction(lua_Sum))

	// 注册go类型构造函数
	creator := L.NewTable()
	tb.RawSetString("GoTypeCreator", creator)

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
