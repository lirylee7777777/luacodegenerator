package lua_hash

import (
	"hash"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
)

var LuaPackageName = "hash"

// ============================================================
//
// # Hash - Lua 类型绑定
//
// ============================================================

// Go 类型: hash.Hash
// Lua 类型: Hash
// Metatable 名称: hash.Hash
// LuaValueToHash 将 Lua 值转换为 Go hash.Hash 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - hash.Hash: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToHash(L *lua.LState, lv lua.LValue) hash.Hash {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(hash.Hash)
	if !ok {
		L.ArgError(1, "is not 'hash.Hash'")
		return nil
	}
	return obj
}

// HashToLuaValue 将 Go hash.Hash 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func HashToLuaValue(L *lua.LState, obj hash.Hash) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "hash.Hash")
}

func lua_Hash_Sum(L *lua.LState) int {
	if obj := LuaValueToHash(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.Sum(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Sum'")
	return 0
}

func lua_Hash_Reset(L *lua.LState) int {
	if obj := LuaValueToHash(L, L.Get(1)); obj != nil {

		obj.Reset()

		return 0
	}
	L.ArgError(1, "does not 'Reset'")
	return 0
}

func lua_Hash_Size(L *lua.LState) int {
	if obj := LuaValueToHash(L, L.Get(1)); obj != nil {

		result1 := obj.Size()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Size'")
	return 0
}

func lua_Hash_BlockSize(L *lua.LState) int {
	if obj := LuaValueToHash(L, L.Get(1)); obj != nil {

		result1 := obj.BlockSize()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'BlockSize'")
	return 0
}

// registerHash 注册 Hash 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerHash(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("hash.Hash")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToHash(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Sum":
				L.Push(L.NewFunction(lua_Hash_Sum))
				return 1
			case "Reset":
				L.Push(L.NewFunction(lua_Hash_Reset))
				return 1
			case "Size":
				L.Push(L.NewFunction(lua_Hash_Size))
				return 1
			case "BlockSize":
				L.Push(L.NewFunction(lua_Hash_BlockSize))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToHash(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() hash.Hash { return nil }
	convertFunc := HashToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Hash"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Hash", tb)
}

// ============================================================
//
// # Hash32 - Lua 类型绑定
//
// ============================================================

// Go 类型: hash.Hash32
// Lua 类型: Hash32
// Metatable 名称: hash.Hash32
// LuaValueToHash32 将 Lua 值转换为 Go hash.Hash32 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - hash.Hash32: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToHash32(L *lua.LState, lv lua.LValue) hash.Hash32 {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(hash.Hash32)
	if !ok {
		L.ArgError(1, "is not 'hash.Hash32'")
		return nil
	}
	return obj
}

// Hash32ToLuaValue 将 Go hash.Hash32 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func Hash32ToLuaValue(L *lua.LState, obj hash.Hash32) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "hash.Hash32")
}

func lua_Hash32_Sum32(L *lua.LState) int {
	if obj := LuaValueToHash32(L, L.Get(1)); obj != nil {

		result1 := obj.Sum32()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Sum32'")
	return 0
}

// registerHash32 注册 Hash32 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerHash32(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("hash.Hash32")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToHash32(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Sum32":
				L.Push(L.NewFunction(lua_Hash32_Sum32))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToHash32(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() hash.Hash32 { return nil }
	convertFunc := Hash32ToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Hash32"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Hash32", tb)
}

// ============================================================
//
// # Hash64 - Lua 类型绑定
//
// ============================================================

// Go 类型: hash.Hash64
// Lua 类型: Hash64
// Metatable 名称: hash.Hash64
// LuaValueToHash64 将 Lua 值转换为 Go hash.Hash64 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - hash.Hash64: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToHash64(L *lua.LState, lv lua.LValue) hash.Hash64 {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(hash.Hash64)
	if !ok {
		L.ArgError(1, "is not 'hash.Hash64'")
		return nil
	}
	return obj
}

// Hash64ToLuaValue 将 Go hash.Hash64 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func Hash64ToLuaValue(L *lua.LState, obj hash.Hash64) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "hash.Hash64")
}

func lua_Hash64_Sum64(L *lua.LState) int {
	if obj := LuaValueToHash64(L, L.Get(1)); obj != nil {

		result1 := obj.Sum64()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Sum64'")
	return 0
}

// registerHash64 注册 Hash64 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerHash64(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("hash.Hash64")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToHash64(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Sum64":
				L.Push(L.NewFunction(lua_Hash64_Sum64))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToHash64(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() hash.Hash64 { return nil }
	convertFunc := Hash64ToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Hash64"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Hash64", tb)
}

// loader 模块加载函数
// 当 Lua 调用 require("hash") 时执行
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

	// 注册所有类型
	registerHash(L, tb)
	registerHash32(L, tb)
	registerHash64(L, tb)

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
//	local mypkg = require("hash")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
