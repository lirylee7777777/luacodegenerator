package lua_context

import (
	"context"
	"luacodegenerator/pkg/converter"
	"time"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "context"

// ============================================================
//
// # Context - Lua 类型绑定
//
// ============================================================

// Go 类型: context.Context
// Lua 类型: Context
// Metatable 名称: context.Context
// LuaValueToContext 将 Lua 值转换为 Go context.Context 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - context.Context: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToContext(L *lua.LState, lv lua.LValue) context.Context {
	return converter.LuaValueToGoGeneric[context.Context](L, lv)
}

// ContextToLuaValue 将 Go context.Context 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ContextToLuaValue(L *lua.LState, obj context.Context) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Context_Deadline(L *lua.LState) int {
	if obj := LuaValueToContext(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Deadline()

		var lresult1 = converter.GoGenericToLuaValue(L, &result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Deadline'")
	return 0
}

func lua_Context_Done(L *lua.LState) int {
	if obj := LuaValueToContext(L, L.Get(1)); obj != nil {

		result1 := obj.Done()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Done'")
	return 0
}

func lua_Context_Err(L *lua.LState) int {
	if obj := LuaValueToContext(L, L.Get(1)); obj != nil {

		result1 := obj.Err()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Err'")
	return 0
}

func lua_Context_Value(L *lua.LState) int {
	if obj := LuaValueToContext(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2))

		result1 := obj.Value(arg1)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Value'")
	return 0
}

// registerContext 注册 Context 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerContext(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[context.Context](L)
	L.SetField(mt, "__metatable", lua.LString("context.Context"))
	getter := map[string]func(L *lua.LState, obj context.Context) lua.LValue{
		"Deadline": func(L *lua.LState, obj context.Context) lua.LValue { return L.NewFunction(lua_Context_Deadline) },
		"Done":     func(L *lua.LState, obj context.Context) lua.LValue { return L.NewFunction(lua_Context_Done) },
		"Err":      func(L *lua.LState, obj context.Context) lua.LValue { return L.NewFunction(lua_Context_Err) },
		"Value":    func(L *lua.LState, obj context.Context) lua.LValue { return L.NewFunction(lua_Context_Value) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToContext)))

	setter := map[string]func(L *lua.LState, obj context.Context, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToContext)))

	// 注册构造方法
	creatorFunc := func() context.Context { return nil }
	convertFunc := ContextToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Context"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[context.Context](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Context", tb)
}

func lua_AfterFunc(L *lua.LState) int {
	var arg1 context.Context
	if value := LuaValueToContext(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 func()
	if value, ok := (L.Get(2)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		arg2 = func() {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
			luaArgs := []lua.LValue{}
			var err = L.CallByParam(lua.P{Fn: value, NRet: 0, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			L.Pop(0)
			return
		}
	}

	result1 := context.AfterFunc(arg1, arg2)

	var lresult1 = L.NewFunction(func(L *lua.LState) int {

		result1 := result1()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	})
	L.Push(lresult1)
	return 1
}

func lua_Background(L *lua.LState) int {

	result1 := context.Background()

	var lresult1 = ContextToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Cause(L *lua.LState) int {
	var arg1 context.Context
	if value := LuaValueToContext(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := context.Cause(arg1)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_TODO(L *lua.LState) int {

	result1 := context.TODO()

	var lresult1 = ContextToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_WithCancel(L *lua.LState) int {
	var arg1 context.Context
	if value := LuaValueToContext(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1, result2 := context.WithCancel(arg1)

	var lresult1 = ContextToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = L.NewFunction(func(L *lua.LState) int {

		result2()

		return 0
	})
	L.Push(lresult2)
	return 2
}

func lua_WithCancelCause(L *lua.LState) int {
	var arg1 context.Context
	if value := LuaValueToContext(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1, result2 := context.WithCancelCause(arg1)

	var lresult1 = ContextToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = L.NewFunction(func(L *lua.LState) int {
		var arg1 = converter.LuaValueToGoError(L, L.Get(1))

		result2(arg1)

		return 0
	})
	L.Push(lresult2)
	return 2
}

func lua_WithDeadline(L *lua.LState) int {
	var arg1 context.Context
	if value := LuaValueToContext(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 time.Time
	if value := converter.LuaValueToGoGeneric[*time.Time](L, L.Get(2)); value != nil {
		arg2 = *value
	}

	result1, result2 := context.WithDeadline(arg1, arg2)

	var lresult1 = ContextToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = L.NewFunction(func(L *lua.LState) int {

		result2()

		return 0
	})
	L.Push(lresult2)
	return 2
}

func lua_WithDeadlineCause(L *lua.LState) int {
	var arg1 context.Context
	if value := LuaValueToContext(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 time.Time
	if value := converter.LuaValueToGoGeneric[*time.Time](L, L.Get(2)); value != nil {
		arg2 = *value
	}
	var arg3 = converter.LuaValueToGoError(L, L.Get(3))

	result1, result2 := context.WithDeadlineCause(arg1, arg2, arg3)

	var lresult1 = ContextToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = L.NewFunction(func(L *lua.LState) int {

		result2()

		return 0
	})
	L.Push(lresult2)
	return 2
}

func lua_WithTimeout(L *lua.LState) int {
	var arg1 context.Context
	if value := LuaValueToContext(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (time.Duration)(lua.LVAsNumber(L.Get(2)))

	result1, result2 := context.WithTimeout(arg1, arg2)

	var lresult1 = ContextToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = L.NewFunction(func(L *lua.LState) int {

		result2()

		return 0
	})
	L.Push(lresult2)
	return 2
}

func lua_WithTimeoutCause(L *lua.LState) int {
	var arg1 context.Context
	if value := LuaValueToContext(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (time.Duration)(lua.LVAsNumber(L.Get(2)))
	var arg3 = converter.LuaValueToGoError(L, L.Get(3))

	result1, result2 := context.WithTimeoutCause(arg1, arg2, arg3)

	var lresult1 = ContextToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = L.NewFunction(func(L *lua.LState) int {

		result2()

		return 0
	})
	L.Push(lresult2)
	return 2
}

func lua_WithValue(L *lua.LState) int {
	var arg1 context.Context
	if value := LuaValueToContext(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = converter.LuaValueToGoAny(L, L.Get(2))
	var arg3 = converter.LuaValueToGoAny(L, L.Get(3))

	result1 := context.WithValue(arg1, arg2, arg3)

	var lresult1 = ContextToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_WithoutCancel(L *lua.LState) int {
	var arg1 context.Context
	if value := LuaValueToContext(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := context.WithoutCancel(arg1)

	var lresult1 = ContextToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

// lua_Canceled_getter 获取 Canceled 字段值
// Lua 用法: local value = obj.Canceled
func lua_Canceled_getter(L *lua.LState) lua.LValue {
	var Canceled = converter.GoErrorToLuaValue(context.Canceled)
	return Canceled
}

// lua_Canceled_setter 设置 Canceled 字段值
// Lua 用法: obj.Canceled = value
func lua_Canceled_setter(L *lua.LState, index int) int {
	var Canceled = converter.LuaValueToGoError(L, L.Get(index))
	context.Canceled = Canceled
	return 0
}

// lua_DeadlineExceeded_getter 获取 DeadlineExceeded 字段值
// Lua 用法: local value = obj.DeadlineExceeded
func lua_DeadlineExceeded_getter(L *lua.LState) lua.LValue {
	var DeadlineExceeded = converter.GoErrorToLuaValue(context.DeadlineExceeded)
	return DeadlineExceeded
}

// lua_DeadlineExceeded_setter 设置 DeadlineExceeded 字段值
// Lua 用法: obj.DeadlineExceeded = value
func lua_DeadlineExceeded_setter(L *lua.LState, index int) int {
	var DeadlineExceeded = converter.LuaValueToGoError(L, L.Get(index))
	context.DeadlineExceeded = DeadlineExceeded
	return 0
}

// loader 模块加载函数
// 当 Lua 调用 require("context") 时执行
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
		"Canceled":         lua_Canceled_getter,
		"DeadlineExceeded": lua_DeadlineExceeded_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{
		"Canceled":         lua_Canceled_setter,
		"DeadlineExceeded": lua_DeadlineExceeded_setter,
	}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("AfterFunc", L.NewFunction(lua_AfterFunc))
	tb.RawSetString("Background", L.NewFunction(lua_Background))
	tb.RawSetString("Cause", L.NewFunction(lua_Cause))
	tb.RawSetString("TODO", L.NewFunction(lua_TODO))
	tb.RawSetString("WithCancel", L.NewFunction(lua_WithCancel))
	tb.RawSetString("WithCancelCause", L.NewFunction(lua_WithCancelCause))
	tb.RawSetString("WithDeadline", L.NewFunction(lua_WithDeadline))
	tb.RawSetString("WithDeadlineCause", L.NewFunction(lua_WithDeadlineCause))
	tb.RawSetString("WithTimeout", L.NewFunction(lua_WithTimeout))
	tb.RawSetString("WithTimeoutCause", L.NewFunction(lua_WithTimeoutCause))
	tb.RawSetString("WithValue", L.NewFunction(lua_WithValue))
	tb.RawSetString("WithoutCancel", L.NewFunction(lua_WithoutCancel))

	// 注册所有类型
	registerContext(L, tb)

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
//	local mypkg = require("context")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
