package lua_filepath

import (
	"io/fs"
	"luacodegenerator/pkg/converter"
	"path/filepath"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "filepath"

func lua_Abs(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := filepath.Abs(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Base(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := filepath.Base(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Clean(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := filepath.Clean(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Dir(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := filepath.Dir(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_EvalSymlinks(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := filepath.EvalSymlinks(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Ext(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := filepath.Ext(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_FromSlash(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := filepath.FromSlash(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Glob(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := filepath.Glob(arg1)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = lua.LString(gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_HasPrefix(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := filepath.HasPrefix(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsAbs(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := filepath.IsAbs(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsLocal(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := filepath.IsLocal(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Join(L *lua.LState) int {
	var arg1 = []string{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = (string)(lua.LVAsString(L.Get(i)))
		arg1 = append(arg1, gv)
	}

	result1 := filepath.Join(arg1...)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Localize(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := filepath.Localize(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Match(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := filepath.Match(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Rel(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := filepath.Rel(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Split(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := filepath.Split(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = lua.LString(result2)
	L.Push(lresult2)
	return 2
}

func lua_SplitList(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := filepath.SplitList(arg1)

	var lresult1 = L.NewTable()
	if len(result1) > 0 {
		for _, gv := range result1 {
			var lresult1_item = lua.LString(gv)
			lresult1.Append(lresult1_item)
		}
	}
	L.Push(lresult1)
	return 1
}

func lua_ToSlash(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := filepath.ToSlash(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_VolumeName(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := filepath.VolumeName(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Walk(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 filepath.WalkFunc
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 string, a2 fs.FileInfo, a3 error) error {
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
			var arg2 = converter.GoGenericToLuaValue(L, a2)
			luaArgs = append(luaArgs, arg2)
			var arg3 = converter.GoErrorToLuaValue(a3)
			luaArgs = append(luaArgs, arg3)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(1)
			return r1
		}
	}

	result1 := filepath.Walk(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_WalkDir(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 fs.WalkDirFunc
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func(a1 string, a2 fs.DirEntry, a3 error) error {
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
			var arg2 = converter.GoGenericToLuaValue(L, a2)
			luaArgs = append(luaArgs, arg2)
			var arg3 = converter.GoErrorToLuaValue(a3)
			luaArgs = append(luaArgs, arg3)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(1)
			return r1
		}
	}

	result1 := filepath.WalkDir(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

// lua_ErrBadPattern_getter 获取 ErrBadPattern 字段值
// Lua 用法: local value = obj.ErrBadPattern
func lua_ErrBadPattern_getter(L *lua.LState) lua.LValue {
	var ErrBadPattern = converter.GoErrorToLuaValue(filepath.ErrBadPattern)
	return ErrBadPattern
}

// lua_ErrBadPattern_setter 设置 ErrBadPattern 字段值
// Lua 用法: obj.ErrBadPattern = value
func lua_ErrBadPattern_setter(L *lua.LState, index int) int {
	var ErrBadPattern = converter.LuaValueToGoError(L, L.Get(index))
	filepath.ErrBadPattern = ErrBadPattern
	return 0
}

// lua_SkipAll_getter 获取 SkipAll 字段值
// Lua 用法: local value = obj.SkipAll
func lua_SkipAll_getter(L *lua.LState) lua.LValue {
	var SkipAll = converter.GoErrorToLuaValue(filepath.SkipAll)
	return SkipAll
}

// lua_SkipAll_setter 设置 SkipAll 字段值
// Lua 用法: obj.SkipAll = value
func lua_SkipAll_setter(L *lua.LState, index int) int {
	var SkipAll = converter.LuaValueToGoError(L, L.Get(index))
	filepath.SkipAll = SkipAll
	return 0
}

// lua_SkipDir_getter 获取 SkipDir 字段值
// Lua 用法: local value = obj.SkipDir
func lua_SkipDir_getter(L *lua.LState) lua.LValue {
	var SkipDir = converter.GoErrorToLuaValue(filepath.SkipDir)
	return SkipDir
}

// lua_SkipDir_setter 设置 SkipDir 字段值
// Lua 用法: obj.SkipDir = value
func lua_SkipDir_setter(L *lua.LState, index int) int {
	var SkipDir = converter.LuaValueToGoError(L, L.Get(index))
	filepath.SkipDir = SkipDir
	return 0
}

// lua_ListSeparator_getter 获取常量 ListSeparator 的值
// Lua 用法: local value = mypkg.ListSeparator
// 注意: 常量只读，无 setter
func lua_ListSeparator_getter(L *lua.LState) lua.LValue {
	var ListSeparator = lua.LNumber(filepath.ListSeparator)
	return ListSeparator
}

// lua_Separator_getter 获取常量 Separator 的值
// Lua 用法: local value = mypkg.Separator
// 注意: 常量只读，无 setter
func lua_Separator_getter(L *lua.LState) lua.LValue {
	var Separator = lua.LNumber(filepath.Separator)
	return Separator
}

// loader 模块加载函数
// 当 Lua 调用 require("filepath") 时执行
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
		"ErrBadPattern": lua_ErrBadPattern_getter,
		"SkipAll":       lua_SkipAll_getter,
		"SkipDir":       lua_SkipDir_getter,
		"ListSeparator": lua_ListSeparator_getter,
		"Separator":     lua_Separator_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{
		"ErrBadPattern": lua_ErrBadPattern_setter,
		"SkipAll":       lua_SkipAll_setter,
		"SkipDir":       lua_SkipDir_setter,
	}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("Abs", L.NewFunction(lua_Abs))
	tb.RawSetString("Base", L.NewFunction(lua_Base))
	tb.RawSetString("Clean", L.NewFunction(lua_Clean))
	tb.RawSetString("Dir", L.NewFunction(lua_Dir))
	tb.RawSetString("EvalSymlinks", L.NewFunction(lua_EvalSymlinks))
	tb.RawSetString("Ext", L.NewFunction(lua_Ext))
	tb.RawSetString("FromSlash", L.NewFunction(lua_FromSlash))
	tb.RawSetString("Glob", L.NewFunction(lua_Glob))
	tb.RawSetString("HasPrefix", L.NewFunction(lua_HasPrefix))
	tb.RawSetString("IsAbs", L.NewFunction(lua_IsAbs))
	tb.RawSetString("IsLocal", L.NewFunction(lua_IsLocal))
	tb.RawSetString("Join", L.NewFunction(lua_Join))
	tb.RawSetString("Localize", L.NewFunction(lua_Localize))
	tb.RawSetString("Match", L.NewFunction(lua_Match))
	tb.RawSetString("Rel", L.NewFunction(lua_Rel))
	tb.RawSetString("Split", L.NewFunction(lua_Split))
	tb.RawSetString("SplitList", L.NewFunction(lua_SplitList))
	tb.RawSetString("ToSlash", L.NewFunction(lua_ToSlash))
	tb.RawSetString("VolumeName", L.NewFunction(lua_VolumeName))
	tb.RawSetString("Walk", L.NewFunction(lua_Walk))
	tb.RawSetString("WalkDir", L.NewFunction(lua_WalkDir))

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
//	local mypkg = require("filepath")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
