package lua_lua

import (
	"context"
	"fmt"
	"io"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
	"github.com/yuin/gopher-lua/ast"
)

var LuaPackageName = "lua"

// ============================================================
//
// # ApiError - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.ApiError
// Lua 类型: ApiError
// Metatable 名称: lua.ApiError
// LuaValueToApiError 将 Lua 值转换为 Go *lua.ApiError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.ApiError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToApiError(L *lua.LState, lv lua.LValue) *lua.ApiError {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.ApiError)
	if !ok {
		L.ArgError(1, "is not '*lua.ApiError'")
		return nil
	}
	return obj
}

// ApiErrorToLuaValue 将 Go *lua.ApiError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ApiErrorToLuaValue(L *lua.LState, obj *lua.ApiError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.ApiError")
}

// lua_ApiError_Type_getter 获取 ApiError.Type 字段值
// Lua 用法: local value = obj.Type
func lua_ApiError_Type_getter(L *lua.LState, obj *lua.ApiError) int {
	var Type = lua.LNumber(obj.Type)
	L.Push(Type)
	return 1
}

// lua_ApiError_Type_setter 设置 ApiError.Type 字段值
// Lua 用法: obj.Type = value
func lua_ApiError_Type_setter(L *lua.LState, obj *lua.ApiError, index int) int {
	var Type = (lua.ApiErrorType)(lua.LVAsNumber(L.Get(index)))
	obj.Type = Type
	return 0
}

// lua_ApiError_Object_getter 获取 ApiError.Object 字段值
// Lua 用法: local value = obj.Object
func lua_ApiError_Object_getter(L *lua.LState, obj *lua.ApiError) int {
	var Object = obj.Object
	L.Push(Object)
	return 1
}

// lua_ApiError_Object_setter 设置 ApiError.Object 字段值
// Lua 用法: obj.Object = value
func lua_ApiError_Object_setter(L *lua.LState, obj *lua.ApiError, index int) int {
	var Object = L.Get(index)
	obj.Object = Object
	return 0
}

// lua_ApiError_StackTrace_getter 获取 ApiError.StackTrace 字段值
// Lua 用法: local value = obj.StackTrace
func lua_ApiError_StackTrace_getter(L *lua.LState, obj *lua.ApiError) int {
	var StackTrace = lua.LString(obj.StackTrace)
	L.Push(StackTrace)
	return 1
}

// lua_ApiError_StackTrace_setter 设置 ApiError.StackTrace 字段值
// Lua 用法: obj.StackTrace = value
func lua_ApiError_StackTrace_setter(L *lua.LState, obj *lua.ApiError, index int) int {
	var StackTrace = (string)(lua.LVAsString(L.Get(index)))
	obj.StackTrace = StackTrace
	return 0
}

// lua_ApiError_Cause_getter 获取 ApiError.Cause 字段值
// Lua 用法: local value = obj.Cause
func lua_ApiError_Cause_getter(L *lua.LState, obj *lua.ApiError) int {
	var Cause = converter.GoErrorToLuaValue(obj.Cause)
	L.Push(Cause)
	return 1
}

// lua_ApiError_Cause_setter 设置 ApiError.Cause 字段值
// Lua 用法: obj.Cause = value
func lua_ApiError_Cause_setter(L *lua.LState, obj *lua.ApiError, index int) int {
	var Cause = converter.LuaValueToGoError(L, L.Get(index))
	obj.Cause = Cause
	return 0
}

func lua_ApiError_Error(L *lua.LState) int {
	if obj := LuaValueToApiError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

// registerApiError 注册 ApiError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerApiError(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.ApiError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToApiError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_ApiError_Error))
				return 1
			case "Type":
				return lua_ApiError_Type_getter(L, obj)
			case "Object":
				return lua_ApiError_Object_getter(L, obj)
			case "StackTrace":
				return lua_ApiError_StackTrace_getter(L, obj)
			case "Cause":
				return lua_ApiError_Cause_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToApiError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Type":
				return lua_ApiError_Type_setter(L, obj, 3)
			case "Object":
				return lua_ApiError_Object_setter(L, obj, 3)
			case "StackTrace":
				return lua_ApiError_StackTrace_setter(L, obj, 3)
			case "Cause":
				return lua_ApiError_Cause_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *lua.ApiError { return new(lua.ApiError) }
	convertFunc := ApiErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ApiError"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ApiError", tb)
}

// ============================================================
//
// # ApiErrorType - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.ApiErrorType
// Lua 类型: ApiErrorType
// Metatable 名称: lua.ApiErrorType
// LuaValueToApiErrorType 将 Lua 值转换为 Go *lua.ApiErrorType 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.ApiErrorType: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToApiErrorType(L *lua.LState, lv lua.LValue) *lua.ApiErrorType {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.ApiErrorType)
	if !ok {
		L.ArgError(1, "is not '*lua.ApiErrorType'")
		return nil
	}
	return obj
}

// ApiErrorTypeToLuaValue 将 Go *lua.ApiErrorType 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ApiErrorTypeToLuaValue(L *lua.LState, obj *lua.ApiErrorType) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.ApiErrorType")
} // registerApiErrorType 注册 ApiErrorType 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerApiErrorType(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.ApiErrorType")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToApiErrorType(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToApiErrorType(L, L.Get(1))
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
	creatorFunc := func() *lua.ApiErrorType { return new(lua.ApiErrorType) }
	convertFunc := ApiErrorTypeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ApiErrorType"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ApiErrorType", tb)
}

// ============================================================
//
// # CompileError - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.CompileError
// Lua 类型: CompileError
// Metatable 名称: lua.CompileError
// LuaValueToCompileError 将 Lua 值转换为 Go *lua.CompileError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.CompileError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToCompileError(L *lua.LState, lv lua.LValue) *lua.CompileError {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.CompileError)
	if !ok {
		L.ArgError(1, "is not '*lua.CompileError'")
		return nil
	}
	return obj
}

// CompileErrorToLuaValue 将 Go *lua.CompileError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CompileErrorToLuaValue(L *lua.LState, obj *lua.CompileError) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.CompileError")
}

// lua_CompileError_Line_getter 获取 CompileError.Line 字段值
// Lua 用法: local value = obj.Line
func lua_CompileError_Line_getter(L *lua.LState, obj *lua.CompileError) int {
	var Line = lua.LNumber(obj.Line)
	L.Push(Line)
	return 1
}

// lua_CompileError_Line_setter 设置 CompileError.Line 字段值
// Lua 用法: obj.Line = value
func lua_CompileError_Line_setter(L *lua.LState, obj *lua.CompileError, index int) int {
	var Line = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Line = Line
	return 0
}

// lua_CompileError_Message_getter 获取 CompileError.Message 字段值
// Lua 用法: local value = obj.Message
func lua_CompileError_Message_getter(L *lua.LState, obj *lua.CompileError) int {
	var Message = lua.LString(obj.Message)
	L.Push(Message)
	return 1
}

// lua_CompileError_Message_setter 设置 CompileError.Message 字段值
// Lua 用法: obj.Message = value
func lua_CompileError_Message_setter(L *lua.LState, obj *lua.CompileError, index int) int {
	var Message = (string)(lua.LVAsString(L.Get(index)))
	obj.Message = Message
	return 0
}

func lua_CompileError_Error(L *lua.LState) int {
	if obj := LuaValueToCompileError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

// registerCompileError 注册 CompileError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCompileError(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.CompileError")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToCompileError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Error":
				L.Push(L.NewFunction(lua_CompileError_Error))
				return 1
			case "Line":
				return lua_CompileError_Line_getter(L, obj)
			case "Message":
				return lua_CompileError_Message_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToCompileError(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Line":
				return lua_CompileError_Line_setter(L, obj, 3)
			case "Message":
				return lua_CompileError_Message_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *lua.CompileError { return new(lua.CompileError) }
	convertFunc := CompileErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("CompileError"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("CompileError", tb)
}

// ============================================================
//
// # DbgCall - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.DbgCall
// Lua 类型: DbgCall
// Metatable 名称: lua.DbgCall
// LuaValueToDbgCall 将 Lua 值转换为 Go *lua.DbgCall 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.DbgCall: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToDbgCall(L *lua.LState, lv lua.LValue) *lua.DbgCall {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.DbgCall)
	if !ok {
		L.ArgError(1, "is not '*lua.DbgCall'")
		return nil
	}
	return obj
}

// DbgCallToLuaValue 将 Go *lua.DbgCall 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DbgCallToLuaValue(L *lua.LState, obj *lua.DbgCall) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.DbgCall")
}

// lua_DbgCall_Name_getter 获取 DbgCall.Name 字段值
// Lua 用法: local value = obj.Name
func lua_DbgCall_Name_getter(L *lua.LState, obj *lua.DbgCall) int {
	var Name = lua.LString(obj.Name)
	L.Push(Name)
	return 1
}

// lua_DbgCall_Name_setter 设置 DbgCall.Name 字段值
// Lua 用法: obj.Name = value
func lua_DbgCall_Name_setter(L *lua.LState, obj *lua.DbgCall, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_DbgCall_Pc_getter 获取 DbgCall.Pc 字段值
// Lua 用法: local value = obj.Pc
func lua_DbgCall_Pc_getter(L *lua.LState, obj *lua.DbgCall) int {
	var Pc = lua.LNumber(obj.Pc)
	L.Push(Pc)
	return 1
}

// lua_DbgCall_Pc_setter 设置 DbgCall.Pc 字段值
// Lua 用法: obj.Pc = value
func lua_DbgCall_Pc_setter(L *lua.LState, obj *lua.DbgCall, index int) int {
	var Pc = (int)(lua.LVAsNumber(L.Get(index)))
	obj.Pc = Pc
	return 0
}

// registerDbgCall 注册 DbgCall 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDbgCall(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.DbgCall")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToDbgCall(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				return lua_DbgCall_Name_getter(L, obj)
			case "Pc":
				return lua_DbgCall_Pc_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToDbgCall(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				return lua_DbgCall_Name_setter(L, obj, 3)
			case "Pc":
				return lua_DbgCall_Pc_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *lua.DbgCall { return new(lua.DbgCall) }
	convertFunc := DbgCallToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("DbgCall"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("DbgCall", tb)
}

// ============================================================
//
// # DbgLocalInfo - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.DbgLocalInfo
// Lua 类型: DbgLocalInfo
// Metatable 名称: lua.DbgLocalInfo
// LuaValueToDbgLocalInfo 将 Lua 值转换为 Go *lua.DbgLocalInfo 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.DbgLocalInfo: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToDbgLocalInfo(L *lua.LState, lv lua.LValue) *lua.DbgLocalInfo {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.DbgLocalInfo)
	if !ok {
		L.ArgError(1, "is not '*lua.DbgLocalInfo'")
		return nil
	}
	return obj
}

// DbgLocalInfoToLuaValue 将 Go *lua.DbgLocalInfo 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DbgLocalInfoToLuaValue(L *lua.LState, obj *lua.DbgLocalInfo) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.DbgLocalInfo")
}

// lua_DbgLocalInfo_Name_getter 获取 DbgLocalInfo.Name 字段值
// Lua 用法: local value = obj.Name
func lua_DbgLocalInfo_Name_getter(L *lua.LState, obj *lua.DbgLocalInfo) int {
	var Name = lua.LString(obj.Name)
	L.Push(Name)
	return 1
}

// lua_DbgLocalInfo_Name_setter 设置 DbgLocalInfo.Name 字段值
// Lua 用法: obj.Name = value
func lua_DbgLocalInfo_Name_setter(L *lua.LState, obj *lua.DbgLocalInfo, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_DbgLocalInfo_StartPc_getter 获取 DbgLocalInfo.StartPc 字段值
// Lua 用法: local value = obj.StartPc
func lua_DbgLocalInfo_StartPc_getter(L *lua.LState, obj *lua.DbgLocalInfo) int {
	var StartPc = lua.LNumber(obj.StartPc)
	L.Push(StartPc)
	return 1
}

// lua_DbgLocalInfo_StartPc_setter 设置 DbgLocalInfo.StartPc 字段值
// Lua 用法: obj.StartPc = value
func lua_DbgLocalInfo_StartPc_setter(L *lua.LState, obj *lua.DbgLocalInfo, index int) int {
	var StartPc = (int)(lua.LVAsNumber(L.Get(index)))
	obj.StartPc = StartPc
	return 0
}

// lua_DbgLocalInfo_EndPc_getter 获取 DbgLocalInfo.EndPc 字段值
// Lua 用法: local value = obj.EndPc
func lua_DbgLocalInfo_EndPc_getter(L *lua.LState, obj *lua.DbgLocalInfo) int {
	var EndPc = lua.LNumber(obj.EndPc)
	L.Push(EndPc)
	return 1
}

// lua_DbgLocalInfo_EndPc_setter 设置 DbgLocalInfo.EndPc 字段值
// Lua 用法: obj.EndPc = value
func lua_DbgLocalInfo_EndPc_setter(L *lua.LState, obj *lua.DbgLocalInfo, index int) int {
	var EndPc = (int)(lua.LVAsNumber(L.Get(index)))
	obj.EndPc = EndPc
	return 0
}

// registerDbgLocalInfo 注册 DbgLocalInfo 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDbgLocalInfo(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.DbgLocalInfo")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToDbgLocalInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				return lua_DbgLocalInfo_Name_getter(L, obj)
			case "StartPc":
				return lua_DbgLocalInfo_StartPc_getter(L, obj)
			case "EndPc":
				return lua_DbgLocalInfo_EndPc_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToDbgLocalInfo(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				return lua_DbgLocalInfo_Name_setter(L, obj, 3)
			case "StartPc":
				return lua_DbgLocalInfo_StartPc_setter(L, obj, 3)
			case "EndPc":
				return lua_DbgLocalInfo_EndPc_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *lua.DbgLocalInfo { return new(lua.DbgLocalInfo) }
	convertFunc := DbgLocalInfoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("DbgLocalInfo"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("DbgLocalInfo", tb)
}

// ============================================================
//
// # Debug - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.Debug
// Lua 类型: Debug
// Metatable 名称: lua.Debug
// LuaValueToDebug 将 Lua 值转换为 Go *lua.Debug 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.Debug: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToDebug(L *lua.LState, lv lua.LValue) *lua.Debug {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.Debug)
	if !ok {
		L.ArgError(1, "is not '*lua.Debug'")
		return nil
	}
	return obj
}

// DebugToLuaValue 将 Go *lua.Debug 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DebugToLuaValue(L *lua.LState, obj *lua.Debug) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.Debug")
}

// lua_Debug_Name_getter 获取 Debug.Name 字段值
// Lua 用法: local value = obj.Name
func lua_Debug_Name_getter(L *lua.LState, obj *lua.Debug) int {
	var Name = lua.LString(obj.Name)
	L.Push(Name)
	return 1
}

// lua_Debug_Name_setter 设置 Debug.Name 字段值
// Lua 用法: obj.Name = value
func lua_Debug_Name_setter(L *lua.LState, obj *lua.Debug, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_Debug_What_getter 获取 Debug.What 字段值
// Lua 用法: local value = obj.What
func lua_Debug_What_getter(L *lua.LState, obj *lua.Debug) int {
	var What = lua.LString(obj.What)
	L.Push(What)
	return 1
}

// lua_Debug_What_setter 设置 Debug.What 字段值
// Lua 用法: obj.What = value
func lua_Debug_What_setter(L *lua.LState, obj *lua.Debug, index int) int {
	var What = (string)(lua.LVAsString(L.Get(index)))
	obj.What = What
	return 0
}

// lua_Debug_Source_getter 获取 Debug.Source 字段值
// Lua 用法: local value = obj.Source
func lua_Debug_Source_getter(L *lua.LState, obj *lua.Debug) int {
	var Source = lua.LString(obj.Source)
	L.Push(Source)
	return 1
}

// lua_Debug_Source_setter 设置 Debug.Source 字段值
// Lua 用法: obj.Source = value
func lua_Debug_Source_setter(L *lua.LState, obj *lua.Debug, index int) int {
	var Source = (string)(lua.LVAsString(L.Get(index)))
	obj.Source = Source
	return 0
}

// lua_Debug_CurrentLine_getter 获取 Debug.CurrentLine 字段值
// Lua 用法: local value = obj.CurrentLine
func lua_Debug_CurrentLine_getter(L *lua.LState, obj *lua.Debug) int {
	var CurrentLine = lua.LNumber(obj.CurrentLine)
	L.Push(CurrentLine)
	return 1
}

// lua_Debug_CurrentLine_setter 设置 Debug.CurrentLine 字段值
// Lua 用法: obj.CurrentLine = value
func lua_Debug_CurrentLine_setter(L *lua.LState, obj *lua.Debug, index int) int {
	var CurrentLine = (int)(lua.LVAsNumber(L.Get(index)))
	obj.CurrentLine = CurrentLine
	return 0
}

// lua_Debug_NUpvalues_getter 获取 Debug.NUpvalues 字段值
// Lua 用法: local value = obj.NUpvalues
func lua_Debug_NUpvalues_getter(L *lua.LState, obj *lua.Debug) int {
	var NUpvalues = lua.LNumber(obj.NUpvalues)
	L.Push(NUpvalues)
	return 1
}

// lua_Debug_NUpvalues_setter 设置 Debug.NUpvalues 字段值
// Lua 用法: obj.NUpvalues = value
func lua_Debug_NUpvalues_setter(L *lua.LState, obj *lua.Debug, index int) int {
	var NUpvalues = (int)(lua.LVAsNumber(L.Get(index)))
	obj.NUpvalues = NUpvalues
	return 0
}

// lua_Debug_LineDefined_getter 获取 Debug.LineDefined 字段值
// Lua 用法: local value = obj.LineDefined
func lua_Debug_LineDefined_getter(L *lua.LState, obj *lua.Debug) int {
	var LineDefined = lua.LNumber(obj.LineDefined)
	L.Push(LineDefined)
	return 1
}

// lua_Debug_LineDefined_setter 设置 Debug.LineDefined 字段值
// Lua 用法: obj.LineDefined = value
func lua_Debug_LineDefined_setter(L *lua.LState, obj *lua.Debug, index int) int {
	var LineDefined = (int)(lua.LVAsNumber(L.Get(index)))
	obj.LineDefined = LineDefined
	return 0
}

// lua_Debug_LastLineDefined_getter 获取 Debug.LastLineDefined 字段值
// Lua 用法: local value = obj.LastLineDefined
func lua_Debug_LastLineDefined_getter(L *lua.LState, obj *lua.Debug) int {
	var LastLineDefined = lua.LNumber(obj.LastLineDefined)
	L.Push(LastLineDefined)
	return 1
}

// lua_Debug_LastLineDefined_setter 设置 Debug.LastLineDefined 字段值
// Lua 用法: obj.LastLineDefined = value
func lua_Debug_LastLineDefined_setter(L *lua.LState, obj *lua.Debug, index int) int {
	var LastLineDefined = (int)(lua.LVAsNumber(L.Get(index)))
	obj.LastLineDefined = LastLineDefined
	return 0
}

// registerDebug 注册 Debug 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDebug(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.Debug")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToDebug(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				return lua_Debug_Name_getter(L, obj)
			case "What":
				return lua_Debug_What_getter(L, obj)
			case "Source":
				return lua_Debug_Source_getter(L, obj)
			case "CurrentLine":
				return lua_Debug_CurrentLine_getter(L, obj)
			case "NUpvalues":
				return lua_Debug_NUpvalues_getter(L, obj)
			case "LineDefined":
				return lua_Debug_LineDefined_getter(L, obj)
			case "LastLineDefined":
				return lua_Debug_LastLineDefined_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToDebug(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				return lua_Debug_Name_setter(L, obj, 3)
			case "What":
				return lua_Debug_What_setter(L, obj, 3)
			case "Source":
				return lua_Debug_Source_setter(L, obj, 3)
			case "CurrentLine":
				return lua_Debug_CurrentLine_setter(L, obj, 3)
			case "NUpvalues":
				return lua_Debug_NUpvalues_setter(L, obj, 3)
			case "LineDefined":
				return lua_Debug_LineDefined_setter(L, obj, 3)
			case "LastLineDefined":
				return lua_Debug_LastLineDefined_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *lua.Debug { return new(lua.Debug) }
	convertFunc := DebugToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Debug"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Debug", tb)
}

// ============================================================
//
// # FunctionProto - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.FunctionProto
// Lua 类型: FunctionProto
// Metatable 名称: lua.FunctionProto
// LuaValueToFunctionProto 将 Lua 值转换为 Go *lua.FunctionProto 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.FunctionProto: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFunctionProto(L *lua.LState, lv lua.LValue) *lua.FunctionProto {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.FunctionProto)
	if !ok {
		L.ArgError(1, "is not '*lua.FunctionProto'")
		return nil
	}
	return obj
}

// FunctionProtoToLuaValue 将 Go *lua.FunctionProto 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FunctionProtoToLuaValue(L *lua.LState, obj *lua.FunctionProto) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.FunctionProto")
}

// lua_FunctionProto_SourceName_getter 获取 FunctionProto.SourceName 字段值
// Lua 用法: local value = obj.SourceName
func lua_FunctionProto_SourceName_getter(L *lua.LState, obj *lua.FunctionProto) int {
	var SourceName = lua.LString(obj.SourceName)
	L.Push(SourceName)
	return 1
}

// lua_FunctionProto_SourceName_setter 设置 FunctionProto.SourceName 字段值
// Lua 用法: obj.SourceName = value
func lua_FunctionProto_SourceName_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var SourceName = (string)(lua.LVAsString(L.Get(index)))
	obj.SourceName = SourceName
	return 0
}

// lua_FunctionProto_LineDefined_getter 获取 FunctionProto.LineDefined 字段值
// Lua 用法: local value = obj.LineDefined
func lua_FunctionProto_LineDefined_getter(L *lua.LState, obj *lua.FunctionProto) int {
	var LineDefined = lua.LNumber(obj.LineDefined)
	L.Push(LineDefined)
	return 1
}

// lua_FunctionProto_LineDefined_setter 设置 FunctionProto.LineDefined 字段值
// Lua 用法: obj.LineDefined = value
func lua_FunctionProto_LineDefined_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var LineDefined = (int)(lua.LVAsNumber(L.Get(index)))
	obj.LineDefined = LineDefined
	return 0
}

// lua_FunctionProto_LastLineDefined_getter 获取 FunctionProto.LastLineDefined 字段值
// Lua 用法: local value = obj.LastLineDefined
func lua_FunctionProto_LastLineDefined_getter(L *lua.LState, obj *lua.FunctionProto) int {
	var LastLineDefined = lua.LNumber(obj.LastLineDefined)
	L.Push(LastLineDefined)
	return 1
}

// lua_FunctionProto_LastLineDefined_setter 设置 FunctionProto.LastLineDefined 字段值
// Lua 用法: obj.LastLineDefined = value
func lua_FunctionProto_LastLineDefined_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var LastLineDefined = (int)(lua.LVAsNumber(L.Get(index)))
	obj.LastLineDefined = LastLineDefined
	return 0
}

// lua_FunctionProto_NumUpvalues_getter 获取 FunctionProto.NumUpvalues 字段值
// Lua 用法: local value = obj.NumUpvalues
func lua_FunctionProto_NumUpvalues_getter(L *lua.LState, obj *lua.FunctionProto) int {
	var NumUpvalues = lua.LNumber(obj.NumUpvalues)
	L.Push(NumUpvalues)
	return 1
}

// lua_FunctionProto_NumUpvalues_setter 设置 FunctionProto.NumUpvalues 字段值
// Lua 用法: obj.NumUpvalues = value
func lua_FunctionProto_NumUpvalues_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var NumUpvalues = (uint8)(lua.LVAsNumber(L.Get(index)))
	obj.NumUpvalues = NumUpvalues
	return 0
}

// lua_FunctionProto_NumParameters_getter 获取 FunctionProto.NumParameters 字段值
// Lua 用法: local value = obj.NumParameters
func lua_FunctionProto_NumParameters_getter(L *lua.LState, obj *lua.FunctionProto) int {
	var NumParameters = lua.LNumber(obj.NumParameters)
	L.Push(NumParameters)
	return 1
}

// lua_FunctionProto_NumParameters_setter 设置 FunctionProto.NumParameters 字段值
// Lua 用法: obj.NumParameters = value
func lua_FunctionProto_NumParameters_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var NumParameters = (uint8)(lua.LVAsNumber(L.Get(index)))
	obj.NumParameters = NumParameters
	return 0
}

// lua_FunctionProto_IsVarArg_getter 获取 FunctionProto.IsVarArg 字段值
// Lua 用法: local value = obj.IsVarArg
func lua_FunctionProto_IsVarArg_getter(L *lua.LState, obj *lua.FunctionProto) int {
	var IsVarArg = lua.LNumber(obj.IsVarArg)
	L.Push(IsVarArg)
	return 1
}

// lua_FunctionProto_IsVarArg_setter 设置 FunctionProto.IsVarArg 字段值
// Lua 用法: obj.IsVarArg = value
func lua_FunctionProto_IsVarArg_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var IsVarArg = (uint8)(lua.LVAsNumber(L.Get(index)))
	obj.IsVarArg = IsVarArg
	return 0
}

// lua_FunctionProto_NumUsedRegisters_getter 获取 FunctionProto.NumUsedRegisters 字段值
// Lua 用法: local value = obj.NumUsedRegisters
func lua_FunctionProto_NumUsedRegisters_getter(L *lua.LState, obj *lua.FunctionProto) int {
	var NumUsedRegisters = lua.LNumber(obj.NumUsedRegisters)
	L.Push(NumUsedRegisters)
	return 1
}

// lua_FunctionProto_NumUsedRegisters_setter 设置 FunctionProto.NumUsedRegisters 字段值
// Lua 用法: obj.NumUsedRegisters = value
func lua_FunctionProto_NumUsedRegisters_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var NumUsedRegisters = (uint8)(lua.LVAsNumber(L.Get(index)))
	obj.NumUsedRegisters = NumUsedRegisters
	return 0
}

// lua_FunctionProto_Code_getter 获取 FunctionProto.Code 字段值
// Lua 用法: local value = obj.Code
func lua_FunctionProto_Code_getter(L *lua.LState, obj *lua.FunctionProto) int {
	var Code = L.NewTable()
	if len(obj.Code) > 0 {
		for _, gv := range obj.Code {
			var Code_item = lua.LNumber(gv)
			Code.Append(Code_item)
		}
	}
	L.Push(Code)
	return 1
}

// lua_FunctionProto_Code_setter 设置 FunctionProto.Code 字段值
// Lua 用法: obj.Code = value
func lua_FunctionProto_Code_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var Code = []uint32{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (uint32)(lua.LVAsNumber(tb.RawGetInt(i)))
			Code = append(Code, gv)
		}
	}
	obj.Code = Code
	return 0
}

// lua_FunctionProto_Constants_getter 获取 FunctionProto.Constants 字段值
// Lua 用法: local value = obj.Constants
func lua_FunctionProto_Constants_getter(L *lua.LState, obj *lua.FunctionProto) int {
	var Constants = L.NewTable()
	if len(obj.Constants) > 0 {
		for _, gv := range obj.Constants {
			var Constants_item = gv
			Constants.Append(Constants_item)
		}
	}
	L.Push(Constants)
	return 1
}

// lua_FunctionProto_Constants_setter 设置 FunctionProto.Constants 字段值
// Lua 用法: obj.Constants = value
func lua_FunctionProto_Constants_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var Constants = []lua.LValue{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = tb.RawGetInt(i)
			Constants = append(Constants, gv)
		}
	}
	obj.Constants = Constants
	return 0
}

// lua_FunctionProto_FunctionPrototypes_getter 获取 FunctionProto.FunctionPrototypes 字段值
// Lua 用法: local value = obj.FunctionPrototypes
func lua_FunctionProto_FunctionPrototypes_getter(L *lua.LState, obj *lua.FunctionProto) int {
	var FunctionPrototypes = L.NewTable()
	if len(obj.FunctionPrototypes) > 0 {
		for _, gv := range obj.FunctionPrototypes {
			var FunctionPrototypes_item = FunctionProtoToLuaValue(L, gv)
			FunctionPrototypes.Append(FunctionPrototypes_item)
		}
	}
	L.Push(FunctionPrototypes)
	return 1
}

// lua_FunctionProto_FunctionPrototypes_setter 设置 FunctionProto.FunctionPrototypes 字段值
// Lua 用法: obj.FunctionPrototypes = value
func lua_FunctionProto_FunctionPrototypes_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var FunctionPrototypes = []*lua.FunctionProto{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *lua.FunctionProto
			if value := LuaValueToFunctionProto(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			FunctionPrototypes = append(FunctionPrototypes, gv)
		}
	}
	obj.FunctionPrototypes = FunctionPrototypes
	return 0
}

// lua_FunctionProto_DbgSourcePositions_getter 获取 FunctionProto.DbgSourcePositions 字段值
// Lua 用法: local value = obj.DbgSourcePositions
func lua_FunctionProto_DbgSourcePositions_getter(L *lua.LState, obj *lua.FunctionProto) int {
	var DbgSourcePositions = L.NewTable()
	if len(obj.DbgSourcePositions) > 0 {
		for _, gv := range obj.DbgSourcePositions {
			var DbgSourcePositions_item = lua.LNumber(gv)
			DbgSourcePositions.Append(DbgSourcePositions_item)
		}
	}
	L.Push(DbgSourcePositions)
	return 1
}

// lua_FunctionProto_DbgSourcePositions_setter 设置 FunctionProto.DbgSourcePositions 字段值
// Lua 用法: obj.DbgSourcePositions = value
func lua_FunctionProto_DbgSourcePositions_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var DbgSourcePositions = []int{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (int)(lua.LVAsNumber(tb.RawGetInt(i)))
			DbgSourcePositions = append(DbgSourcePositions, gv)
		}
	}
	obj.DbgSourcePositions = DbgSourcePositions
	return 0
}

// lua_FunctionProto_DbgLocals_getter 获取 FunctionProto.DbgLocals 字段值
// Lua 用法: local value = obj.DbgLocals
func lua_FunctionProto_DbgLocals_getter(L *lua.LState, obj *lua.FunctionProto) int {
	var DbgLocals = L.NewTable()
	if len(obj.DbgLocals) > 0 {
		for _, gv := range obj.DbgLocals {
			var DbgLocals_item = DbgLocalInfoToLuaValue(L, gv)
			DbgLocals.Append(DbgLocals_item)
		}
	}
	L.Push(DbgLocals)
	return 1
}

// lua_FunctionProto_DbgLocals_setter 设置 FunctionProto.DbgLocals 字段值
// Lua 用法: obj.DbgLocals = value
func lua_FunctionProto_DbgLocals_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var DbgLocals = []*lua.DbgLocalInfo{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *lua.DbgLocalInfo
			if value := LuaValueToDbgLocalInfo(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			DbgLocals = append(DbgLocals, gv)
		}
	}
	obj.DbgLocals = DbgLocals
	return 0
}

// lua_FunctionProto_DbgCalls_getter 获取 FunctionProto.DbgCalls 字段值
// Lua 用法: local value = obj.DbgCalls
func lua_FunctionProto_DbgCalls_getter(L *lua.LState, obj *lua.FunctionProto) int {
	var DbgCalls = L.NewTable()
	if len(obj.DbgCalls) > 0 {
		for _, gv := range obj.DbgCalls {
			var DbgCalls_item = DbgCallToLuaValue(L, &gv)
			DbgCalls.Append(DbgCalls_item)
		}
	}
	L.Push(DbgCalls)
	return 1
}

// lua_FunctionProto_DbgCalls_setter 设置 FunctionProto.DbgCalls 字段值
// Lua 用法: obj.DbgCalls = value
func lua_FunctionProto_DbgCalls_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var DbgCalls = []lua.DbgCall{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv lua.DbgCall
			if value := LuaValueToDbgCall(L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			DbgCalls = append(DbgCalls, gv)
		}
	}
	obj.DbgCalls = DbgCalls
	return 0
}

// lua_FunctionProto_DbgUpvalues_getter 获取 FunctionProto.DbgUpvalues 字段值
// Lua 用法: local value = obj.DbgUpvalues
func lua_FunctionProto_DbgUpvalues_getter(L *lua.LState, obj *lua.FunctionProto) int {
	var DbgUpvalues = L.NewTable()
	if len(obj.DbgUpvalues) > 0 {
		for _, gv := range obj.DbgUpvalues {
			var DbgUpvalues_item = lua.LString(gv)
			DbgUpvalues.Append(DbgUpvalues_item)
		}
	}
	L.Push(DbgUpvalues)
	return 1
}

// lua_FunctionProto_DbgUpvalues_setter 设置 FunctionProto.DbgUpvalues 字段值
// Lua 用法: obj.DbgUpvalues = value
func lua_FunctionProto_DbgUpvalues_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var DbgUpvalues = []string{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
			DbgUpvalues = append(DbgUpvalues, gv)
		}
	}
	obj.DbgUpvalues = DbgUpvalues
	return 0
}

func lua_FunctionProto_String(L *lua.LState) int {
	if obj := LuaValueToFunctionProto(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerFunctionProto 注册 FunctionProto 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFunctionProto(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.FunctionProto")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFunctionProto(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_FunctionProto_String))
				return 1
			case "SourceName":
				return lua_FunctionProto_SourceName_getter(L, obj)
			case "LineDefined":
				return lua_FunctionProto_LineDefined_getter(L, obj)
			case "LastLineDefined":
				return lua_FunctionProto_LastLineDefined_getter(L, obj)
			case "NumUpvalues":
				return lua_FunctionProto_NumUpvalues_getter(L, obj)
			case "NumParameters":
				return lua_FunctionProto_NumParameters_getter(L, obj)
			case "IsVarArg":
				return lua_FunctionProto_IsVarArg_getter(L, obj)
			case "NumUsedRegisters":
				return lua_FunctionProto_NumUsedRegisters_getter(L, obj)
			case "Code":
				return lua_FunctionProto_Code_getter(L, obj)
			case "Constants":
				return lua_FunctionProto_Constants_getter(L, obj)
			case "FunctionPrototypes":
				return lua_FunctionProto_FunctionPrototypes_getter(L, obj)
			case "DbgSourcePositions":
				return lua_FunctionProto_DbgSourcePositions_getter(L, obj)
			case "DbgLocals":
				return lua_FunctionProto_DbgLocals_getter(L, obj)
			case "DbgCalls":
				return lua_FunctionProto_DbgCalls_getter(L, obj)
			case "DbgUpvalues":
				return lua_FunctionProto_DbgUpvalues_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFunctionProto(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "SourceName":
				return lua_FunctionProto_SourceName_setter(L, obj, 3)
			case "LineDefined":
				return lua_FunctionProto_LineDefined_setter(L, obj, 3)
			case "LastLineDefined":
				return lua_FunctionProto_LastLineDefined_setter(L, obj, 3)
			case "NumUpvalues":
				return lua_FunctionProto_NumUpvalues_setter(L, obj, 3)
			case "NumParameters":
				return lua_FunctionProto_NumParameters_setter(L, obj, 3)
			case "IsVarArg":
				return lua_FunctionProto_IsVarArg_setter(L, obj, 3)
			case "NumUsedRegisters":
				return lua_FunctionProto_NumUsedRegisters_setter(L, obj, 3)
			case "Code":
				return lua_FunctionProto_Code_setter(L, obj, 3)
			case "Constants":
				return lua_FunctionProto_Constants_setter(L, obj, 3)
			case "FunctionPrototypes":
				return lua_FunctionProto_FunctionPrototypes_setter(L, obj, 3)
			case "DbgSourcePositions":
				return lua_FunctionProto_DbgSourcePositions_setter(L, obj, 3)
			case "DbgLocals":
				return lua_FunctionProto_DbgLocals_setter(L, obj, 3)
			case "DbgCalls":
				return lua_FunctionProto_DbgCalls_setter(L, obj, 3)
			case "DbgUpvalues":
				return lua_FunctionProto_DbgUpvalues_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *lua.FunctionProto { return new(lua.FunctionProto) }
	convertFunc := FunctionProtoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FunctionProto"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("FunctionProto", tb)
}

// ============================================================
//
// # Global - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.Global
// Lua 类型: Global
// Metatable 名称: lua.Global
// LuaValueToGlobal 将 Lua 值转换为 Go *lua.Global 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.Global: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToGlobal(L *lua.LState, lv lua.LValue) *lua.Global {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.Global)
	if !ok {
		L.ArgError(1, "is not '*lua.Global'")
		return nil
	}
	return obj
}

// GlobalToLuaValue 将 Go *lua.Global 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func GlobalToLuaValue(L *lua.LState, obj *lua.Global) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.Global")
}

// lua_Global_MainThread_getter 获取 Global.MainThread 字段值
// Lua 用法: local value = obj.MainThread
func lua_Global_MainThread_getter(L *lua.LState, obj *lua.Global) int {
	var MainThread = LStateToLuaValue(L, obj.MainThread)
	L.Push(MainThread)
	return 1
}

// lua_Global_MainThread_setter 设置 Global.MainThread 字段值
// Lua 用法: obj.MainThread = value
func lua_Global_MainThread_setter(L *lua.LState, obj *lua.Global, index int) int {
	var MainThread *lua.LState
	if value := LuaValueToLState(L, L.Get(index)); value != nil {
		MainThread = value
	}
	obj.MainThread = MainThread
	return 0
}

// lua_Global_CurrentThread_getter 获取 Global.CurrentThread 字段值
// Lua 用法: local value = obj.CurrentThread
func lua_Global_CurrentThread_getter(L *lua.LState, obj *lua.Global) int {
	var CurrentThread = LStateToLuaValue(L, obj.CurrentThread)
	L.Push(CurrentThread)
	return 1
}

// lua_Global_CurrentThread_setter 设置 Global.CurrentThread 字段值
// Lua 用法: obj.CurrentThread = value
func lua_Global_CurrentThread_setter(L *lua.LState, obj *lua.Global, index int) int {
	var CurrentThread *lua.LState
	if value := LuaValueToLState(L, L.Get(index)); value != nil {
		CurrentThread = value
	}
	obj.CurrentThread = CurrentThread
	return 0
}

// lua_Global_Registry_getter 获取 Global.Registry 字段值
// Lua 用法: local value = obj.Registry
func lua_Global_Registry_getter(L *lua.LState, obj *lua.Global) int {
	var Registry = obj.Registry
	L.Push(Registry)
	return 1
}

// lua_Global_Registry_setter 设置 Global.Registry 字段值
// Lua 用法: obj.Registry = value
func lua_Global_Registry_setter(L *lua.LState, obj *lua.Global, index int) int {
	var Registry = L.Get(index).(*lua.LTable)
	obj.Registry = Registry
	return 0
}

// lua_Global_Global_getter 获取 Global.Global 字段值
// Lua 用法: local value = obj.Global
func lua_Global_Global_getter(L *lua.LState, obj *lua.Global) int {
	var Global = obj.Global
	L.Push(Global)
	return 1
}

// lua_Global_Global_setter 设置 Global.Global 字段值
// Lua 用法: obj.Global = value
func lua_Global_Global_setter(L *lua.LState, obj *lua.Global, index int) int {
	var Global = L.Get(index).(*lua.LTable)
	obj.Global = Global
	return 0
}

// registerGlobal 注册 Global 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerGlobal(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.Global")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToGlobal(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "MainThread":
				return lua_Global_MainThread_getter(L, obj)
			case "CurrentThread":
				return lua_Global_CurrentThread_getter(L, obj)
			case "Registry":
				return lua_Global_Registry_getter(L, obj)
			case "Global":
				return lua_Global_Global_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToGlobal(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "MainThread":
				return lua_Global_MainThread_setter(L, obj, 3)
			case "CurrentThread":
				return lua_Global_CurrentThread_setter(L, obj, 3)
			case "Registry":
				return lua_Global_Registry_setter(L, obj, 3)
			case "Global":
				return lua_Global_Global_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *lua.Global { return new(lua.Global) }
	convertFunc := GlobalToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Global"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Global", tb)
}

// ============================================================
//
// # LBool - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.LBool
// Lua 类型: LBool
// Metatable 名称: lua.LBool
// LuaValueToLBool 将 Lua 值转换为 Go *lua.LBool 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.LBool: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLBool(L *lua.LState, lv lua.LValue) *lua.LBool {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.LBool)
	if !ok {
		L.ArgError(1, "is not '*lua.LBool'")
		return nil
	}
	return obj
}

// LBoolToLuaValue 将 Go *lua.LBool 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LBoolToLuaValue(L *lua.LState, obj *lua.LBool) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.LBool")
}

func lua_LBool_String(L *lua.LState) int {
	if obj := LuaValueToLBool(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_LBool_Type(L *lua.LState) int {
	if obj := LuaValueToLBool(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerLBool 注册 LBool 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLBool(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.LBool")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLBool(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_LBool_String))
				return 1
			case "Type":
				L.Push(L.NewFunction(lua_LBool_Type))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLBool(L, L.Get(1))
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
	creatorFunc := func() *lua.LBool { return new(lua.LBool) }
	convertFunc := LBoolToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LBool"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("LBool", tb)
}

// ============================================================
//
// # LFunction - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.LFunction
// Lua 类型: LFunction
// Metatable 名称: lua.LFunction
// LuaValueToLFunction 将 Lua 值转换为 Go *lua.LFunction 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.LFunction: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLFunction(L *lua.LState, lv lua.LValue) *lua.LFunction {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.LFunction)
	if !ok {
		L.ArgError(1, "is not '*lua.LFunction'")
		return nil
	}
	return obj
}

// LFunctionToLuaValue 将 Go *lua.LFunction 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LFunctionToLuaValue(L *lua.LState, obj *lua.LFunction) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.LFunction")
}

// lua_LFunction_IsG_getter 获取 LFunction.IsG 字段值
// Lua 用法: local value = obj.IsG
func lua_LFunction_IsG_getter(L *lua.LState, obj *lua.LFunction) int {
	var IsG = lua.LBool(obj.IsG)
	L.Push(IsG)
	return 1
}

// lua_LFunction_IsG_setter 设置 LFunction.IsG 字段值
// Lua 用法: obj.IsG = value
func lua_LFunction_IsG_setter(L *lua.LState, obj *lua.LFunction, index int) int {
	var IsG = (bool)(lua.LVAsBool(L.Get(index)))
	obj.IsG = IsG
	return 0
}

// lua_LFunction_Env_getter 获取 LFunction.Env 字段值
// Lua 用法: local value = obj.Env
func lua_LFunction_Env_getter(L *lua.LState, obj *lua.LFunction) int {
	var Env = obj.Env
	L.Push(Env)
	return 1
}

// lua_LFunction_Env_setter 设置 LFunction.Env 字段值
// Lua 用法: obj.Env = value
func lua_LFunction_Env_setter(L *lua.LState, obj *lua.LFunction, index int) int {
	var Env = L.Get(index).(*lua.LTable)
	obj.Env = Env
	return 0
}

// lua_LFunction_Proto_getter 获取 LFunction.Proto 字段值
// Lua 用法: local value = obj.Proto
func lua_LFunction_Proto_getter(L *lua.LState, obj *lua.LFunction) int {
	var Proto = FunctionProtoToLuaValue(L, obj.Proto)
	L.Push(Proto)
	return 1
}

// lua_LFunction_Proto_setter 设置 LFunction.Proto 字段值
// Lua 用法: obj.Proto = value
func lua_LFunction_Proto_setter(L *lua.LState, obj *lua.LFunction, index int) int {
	var Proto *lua.FunctionProto
	if value := LuaValueToFunctionProto(L, L.Get(index)); value != nil {
		Proto = value
	}
	obj.Proto = Proto
	return 0
}

// lua_LFunction_GFunction_getter 获取 LFunction.GFunction 字段值
// Lua 用法: local value = obj.GFunction
func lua_LFunction_GFunction_getter(L *lua.LState, obj *lua.LFunction) int {
	var GFunction = L.NewFunction(func(L *lua.LState) int {
		var arg1 *lua.LState
		if value := LuaValueToLState(L, L.Get(1)); value != nil {
			arg1 = value
		}

		result1 := obj.GFunction(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	})
	L.Push(GFunction)
	return 1
}

// lua_LFunction_GFunction_setter 设置 LFunction.GFunction 字段值
// Lua 用法: obj.GFunction = value
func lua_LFunction_GFunction_setter(L *lua.LState, obj *lua.LFunction, index int) int {
	var GFunction lua.LGFunction
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		GFunction = func(a1 *lua.LState) int {
			luaArgs := []lua.LValue{}
			var arg1 = LStateToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = (int)(lua.LVAsNumber(L.Get(-1)))
			L.Pop(1)
			return r1
		}
	}
	obj.GFunction = GFunction
	return 0
}

// lua_LFunction_Upvalues_getter 获取 LFunction.Upvalues 字段值
// Lua 用法: local value = obj.Upvalues
func lua_LFunction_Upvalues_getter(L *lua.LState, obj *lua.LFunction) int {
	var Upvalues = L.NewTable()
	if len(obj.Upvalues) > 0 {
		for _, gv := range obj.Upvalues {
			var Upvalues_item = UpvalueToLuaValue(L, gv)
			Upvalues.Append(Upvalues_item)
		}
	}
	L.Push(Upvalues)
	return 1
}

// lua_LFunction_Upvalues_setter 设置 LFunction.Upvalues 字段值
// Lua 用法: obj.Upvalues = value
func lua_LFunction_Upvalues_setter(L *lua.LState, obj *lua.LFunction, index int) int {
	var Upvalues = []*lua.Upvalue{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *lua.Upvalue
			if value := LuaValueToUpvalue(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			Upvalues = append(Upvalues, gv)
		}
	}
	obj.Upvalues = Upvalues
	return 0
}

func lua_LFunction_String(L *lua.LState) int {
	if obj := LuaValueToLFunction(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_LFunction_Type(L *lua.LState) int {
	if obj := LuaValueToLFunction(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

func lua_LFunction_LocalName(L *lua.LState) int {
	if obj := LuaValueToLFunction(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1, result2 := obj.LocalName(arg1, arg2)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LocalName'")
	return 0
}

// registerLFunction 注册 LFunction 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLFunction(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.LFunction")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLFunction(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_LFunction_String))
				return 1
			case "Type":
				L.Push(L.NewFunction(lua_LFunction_Type))
				return 1
			case "LocalName":
				L.Push(L.NewFunction(lua_LFunction_LocalName))
				return 1
			case "IsG":
				return lua_LFunction_IsG_getter(L, obj)
			case "Env":
				return lua_LFunction_Env_getter(L, obj)
			case "Proto":
				return lua_LFunction_Proto_getter(L, obj)
			case "GFunction":
				return lua_LFunction_GFunction_getter(L, obj)
			case "Upvalues":
				return lua_LFunction_Upvalues_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLFunction(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "IsG":
				return lua_LFunction_IsG_setter(L, obj, 3)
			case "Env":
				return lua_LFunction_Env_setter(L, obj, 3)
			case "Proto":
				return lua_LFunction_Proto_setter(L, obj, 3)
			case "GFunction":
				return lua_LFunction_GFunction_setter(L, obj, 3)
			case "Upvalues":
				return lua_LFunction_Upvalues_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *lua.LFunction { return new(lua.LFunction) }
	convertFunc := LFunctionToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LFunction"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("LFunction", tb)
}

// ============================================================
//
// # LNilType - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.LNilType
// Lua 类型: LNilType
// Metatable 名称: lua.LNilType
// LuaValueToLNilType 将 Lua 值转换为 Go *lua.LNilType 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.LNilType: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLNilType(L *lua.LState, lv lua.LValue) *lua.LNilType {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.LNilType)
	if !ok {
		L.ArgError(1, "is not '*lua.LNilType'")
		return nil
	}
	return obj
}

// LNilTypeToLuaValue 将 Go *lua.LNilType 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LNilTypeToLuaValue(L *lua.LState, obj *lua.LNilType) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.LNilType")
}

func lua_LNilType_String(L *lua.LState) int {
	if obj := LuaValueToLNilType(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_LNilType_Type(L *lua.LState) int {
	if obj := LuaValueToLNilType(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerLNilType 注册 LNilType 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLNilType(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.LNilType")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLNilType(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_LNilType_String))
				return 1
			case "Type":
				L.Push(L.NewFunction(lua_LNilType_Type))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLNilType(L, L.Get(1))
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
	creatorFunc := func() *lua.LNilType { return new(lua.LNilType) }
	convertFunc := LNilTypeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LNilType"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("LNilType", tb)
}

// ============================================================
//
// # LNumber - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.LNumber
// Lua 类型: LNumber
// Metatable 名称: lua.LNumber
// LuaValueToLNumber 将 Lua 值转换为 Go *lua.LNumber 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.LNumber: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLNumber(L *lua.LState, lv lua.LValue) *lua.LNumber {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.LNumber)
	if !ok {
		L.ArgError(1, "is not '*lua.LNumber'")
		return nil
	}
	return obj
}

// LNumberToLuaValue 将 Go *lua.LNumber 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LNumberToLuaValue(L *lua.LState, obj *lua.LNumber) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.LNumber")
} // registerLNumber 注册 LNumber 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLNumber(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.LNumber")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLNumber(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLNumber(L, L.Get(1))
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
	creatorFunc := func() *lua.LNumber { return new(lua.LNumber) }
	convertFunc := LNumberToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LNumber"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("LNumber", tb)
}

// ============================================================
//
// # LState - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.LState
// Lua 类型: LState
// Metatable 名称: lua.LState
// LuaValueToLState 将 Lua 值转换为 Go *lua.LState 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.LState: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLState(L *lua.LState, lv lua.LValue) *lua.LState {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.LState)
	if !ok {
		L.ArgError(1, "is not '*lua.LState'")
		return nil
	}
	return obj
}

// LStateToLuaValue 将 Go *lua.LState 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LStateToLuaValue(L *lua.LState, obj *lua.LState) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.LState")
}

// lua_LState_G_getter 获取 LState.G 字段值
// Lua 用法: local value = obj.G
func lua_LState_G_getter(L *lua.LState, obj *lua.LState) int {
	var G = GlobalToLuaValue(L, obj.G)
	L.Push(G)
	return 1
}

// lua_LState_G_setter 设置 LState.G 字段值
// Lua 用法: obj.G = value
func lua_LState_G_setter(L *lua.LState, obj *lua.LState, index int) int {
	var G *lua.Global
	if value := LuaValueToGlobal(L, L.Get(index)); value != nil {
		G = value
	}
	obj.G = G
	return 0
}

// lua_LState_Parent_getter 获取 LState.Parent 字段值
// Lua 用法: local value = obj.Parent
func lua_LState_Parent_getter(L *lua.LState, obj *lua.LState) int {
	var Parent = LStateToLuaValue(L, obj.Parent)
	L.Push(Parent)
	return 1
}

// lua_LState_Parent_setter 设置 LState.Parent 字段值
// Lua 用法: obj.Parent = value
func lua_LState_Parent_setter(L *lua.LState, obj *lua.LState, index int) int {
	var Parent *lua.LState
	if value := LuaValueToLState(L, L.Get(index)); value != nil {
		Parent = value
	}
	obj.Parent = Parent
	return 0
}

// lua_LState_Env_getter 获取 LState.Env 字段值
// Lua 用法: local value = obj.Env
func lua_LState_Env_getter(L *lua.LState, obj *lua.LState) int {
	var Env = obj.Env
	L.Push(Env)
	return 1
}

// lua_LState_Env_setter 设置 LState.Env 字段值
// Lua 用法: obj.Env = value
func lua_LState_Env_setter(L *lua.LState, obj *lua.LState, index int) int {
	var Env = L.Get(index).(*lua.LTable)
	obj.Env = Env
	return 0
}

// lua_LState_Panic_getter 获取 LState.Panic 字段值
// Lua 用法: local value = obj.Panic
func lua_LState_Panic_getter(L *lua.LState, obj *lua.LState) int {
	var Panic = L.NewFunction(func(L *lua.LState) int {
		var arg1 *lua.LState
		if value := LuaValueToLState(L, L.Get(1)); value != nil {
			arg1 = value
		}

		obj.Panic(arg1)

		return 0
	})
	L.Push(Panic)
	return 1
}

// lua_LState_Panic_setter 设置 LState.Panic 字段值
// Lua 用法: obj.Panic = value
func lua_LState_Panic_setter(L *lua.LState, obj *lua.LState, index int) int {
	var Panic func(*lua.LState)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		Panic = func(a1 *lua.LState) {
			luaArgs := []lua.LValue{}
			var arg1 = LStateToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 0, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			L.Pop(0)
			return
		}
	}
	obj.Panic = Panic
	return 0
}

// lua_LState_Dead_getter 获取 LState.Dead 字段值
// Lua 用法: local value = obj.Dead
func lua_LState_Dead_getter(L *lua.LState, obj *lua.LState) int {
	var Dead = lua.LBool(obj.Dead)
	L.Push(Dead)
	return 1
}

// lua_LState_Dead_setter 设置 LState.Dead 字段值
// Lua 用法: obj.Dead = value
func lua_LState_Dead_setter(L *lua.LState, obj *lua.LState, index int) int {
	var Dead = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Dead = Dead
	return 0
}

// lua_LState_Options_getter 获取 LState.Options 字段值
// Lua 用法: local value = obj.Options
func lua_LState_Options_getter(L *lua.LState, obj *lua.LState) int {
	var Options = OptionsToLuaValue(L, &obj.Options)
	L.Push(Options)
	return 1
}

// lua_LState_Options_setter 设置 LState.Options 字段值
// Lua 用法: obj.Options = value
func lua_LState_Options_setter(L *lua.LState, obj *lua.LState, index int) int {
	var Options lua.Options
	if value := LuaValueToOptions(L, L.Get(index)); value != nil {
		Options = *value
	}
	obj.Options = Options
	return 0
}

func lua_LState_String(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_LState_Type(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

func lua_LState_CheckAny(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.CheckAny(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CheckAny'")
	return 0
}

func lua_LState_CheckInt(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.CheckInt(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CheckInt'")
	return 0
}

func lua_LState_CheckInt64(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.CheckInt64(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CheckInt64'")
	return 0
}

func lua_LState_CheckNumber(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.CheckNumber(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CheckNumber'")
	return 0
}

func lua_LState_CheckString(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.CheckString(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CheckString'")
	return 0
}

func lua_LState_CheckBool(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.CheckBool(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CheckBool'")
	return 0
}

func lua_LState_CheckTable(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.CheckTable(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CheckTable'")
	return 0
}

func lua_LState_CheckFunction(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.CheckFunction(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CheckFunction'")
	return 0
}

func lua_LState_CheckUserData(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.CheckUserData(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CheckUserData'")
	return 0
}

func lua_LState_CheckThread(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.CheckThread(arg1)

		var lresult1 = LStateToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CheckThread'")
	return 0
}

func lua_LState_CheckType(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (lua.LValueType)(lua.LVAsNumber(L.Get(3)))

		obj.CheckType(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'CheckType'")
	return 0
}

func lua_LState_CheckTypes(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = []lua.LValueType{}
		for i, top := 3, L.GetTop(); i <= top; i++ {
			var gv = (lua.LValueType)(lua.LVAsNumber(L.Get(i)))
			arg2 = append(arg2, gv)
		}

		obj.CheckTypes(arg1, arg2...)

		return 0
	}
	L.ArgError(1, "does not 'CheckTypes'")
	return 0
}

func lua_LState_CheckOption(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = []string{}
		if tb, ok := (L.Get(3)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
				arg2 = append(arg2, gv)
			}
		}

		result1 := obj.CheckOption(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CheckOption'")
	return 0
}

func lua_LState_OptInt(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.OptInt(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OptInt'")
	return 0
}

func lua_LState_OptInt64(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (int64)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.OptInt64(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OptInt64'")
	return 0
}

func lua_LState_OptNumber(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (lua.LNumber)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.OptNumber(arg1, arg2)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OptNumber'")
	return 0
}

func lua_LState_OptString(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1 := obj.OptString(arg1, arg2)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OptString'")
	return 0
}

func lua_LState_OptBool(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (bool)(lua.LVAsBool(L.Get(3)))

		result1 := obj.OptBool(arg1, arg2)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OptBool'")
	return 0
}

func lua_LState_OptTable(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = L.Get(3).(*lua.LTable)

		result1 := obj.OptTable(arg1, arg2)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OptTable'")
	return 0
}

func lua_LState_OptFunction(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = L.Get(3).(*lua.LFunction)

		result1 := obj.OptFunction(arg1, arg2)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OptFunction'")
	return 0
}

func lua_LState_OptUserData(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = L.Get(3).(*lua.LUserData)

		result1 := obj.OptUserData(arg1, arg2)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OptUserData'")
	return 0
}

func lua_LState_ArgError(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		obj.ArgError(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'ArgError'")
	return 0
}

func lua_LState_TypeError(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (lua.LValueType)(lua.LVAsNumber(L.Get(3)))

		obj.TypeError(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'TypeError'")
	return 0
}

func lua_LState_Where(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Where(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Where'")
	return 0
}

func lua_LState_FindTable(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2).(*lua.LTable)
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (int)(lua.LVAsNumber(L.Get(4)))

		result1 := obj.FindTable(arg1, arg2, arg3)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'FindTable'")
	return 0
}

func lua_LState_RegisterModule(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = converter.LuaValueToGoAny(L, L.Get(3)).(map[string]lua.LGFunction)

		result1 := obj.RegisterModule(arg1, arg2)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RegisterModule'")
	return 0
}

func lua_LState_SetFuncs(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2).(*lua.LTable)
		var arg2 = converter.LuaValueToGoAny(L, L.Get(3)).(map[string]lua.LGFunction)
		var arg3 = []lua.LValue{}
		for i, top := 4, L.GetTop(); i <= top; i++ {
			var gv = L.Get(i)
			arg3 = append(arg3, gv)
		}

		result1 := obj.SetFuncs(arg1, arg2, arg3...)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetFuncs'")
	return 0
}

func lua_LState_NewTypeMetatable(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.NewTypeMetatable(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NewTypeMetatable'")
	return 0
}

func lua_LState_GetMetaField(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1 := obj.GetMetaField(arg1, arg2)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GetMetaField'")
	return 0
}

func lua_LState_GetTypeMetatable(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.GetTypeMetatable(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GetTypeMetatable'")
	return 0
}

func lua_LState_CallMeta(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1 := obj.CallMeta(arg1, arg2)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CallMeta'")
	return 0
}

func lua_LState_LoadFile(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.LoadFile(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LoadFile'")
	return 0
}

func lua_LState_LoadString(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.LoadString(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'LoadString'")
	return 0
}

func lua_LState_DoFile(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.DoFile(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'DoFile'")
	return 0
}

func lua_LState_DoString(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.DoString(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'DoString'")
	return 0
}

func lua_LState_ToStringMeta(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)

		result1 := obj.ToStringMeta(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToStringMeta'")
	return 0
}

func lua_LState_PreloadModule(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 lua.LGFunction
		if value, ok := (L.Get(3)).(*lua.LFunction); ok {
			arg2 = func(a1 *lua.LState) int {
				luaArgs := []lua.LValue{}
				var arg1 = LStateToLuaValue(L, a1)
				luaArgs = append(luaArgs, arg1)
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (int)(lua.LVAsNumber(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		obj.PreloadModule(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'PreloadModule'")
	return 0
}

func lua_LState_CheckChannel(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.CheckChannel(arg1)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CheckChannel'")
	return 0
}

func lua_LState_OptChannel(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = L.Get(3).(lua.LChannel)

		result1 := obj.OptChannel(arg1, arg2)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OptChannel'")
	return 0
}

func lua_LState_OpenLibs(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		obj.OpenLibs()

		return 0
	}
	L.ArgError(1, "does not 'OpenLibs'")
	return 0
}

func lua_LState_IsClosed(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		result1 := obj.IsClosed()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsClosed'")
	return 0
}

func lua_LState_Close(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		obj.Close()

		return 0
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_LState_GetTop(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		result1 := obj.GetTop()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GetTop'")
	return 0
}

func lua_LState_SetTop(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.SetTop(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetTop'")
	return 0
}

func lua_LState_Replace(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = L.Get(3)

		obj.Replace(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Replace'")
	return 0
}

func lua_LState_Get(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Get(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Get'")
	return 0
}

func lua_LState_Push(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)

		obj.Push(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Push'")
	return 0
}

func lua_LState_Pop(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.Pop(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Pop'")
	return 0
}

func lua_LState_Insert(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		obj.Insert(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Insert'")
	return 0
}

func lua_LState_Remove(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.Remove(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Remove'")
	return 0
}

func lua_LState_NewTable(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		result1 := obj.NewTable()

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NewTable'")
	return 0
}

func lua_LState_CreateTable(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.CreateTable(arg1, arg2)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CreateTable'")
	return 0
}

func lua_LState_NewThread(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		result1, result2 := obj.NewThread()

		var lresult1 = LStateToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = L.NewFunction(func(L *lua.LState) int {

			result2()

			return 0
		})
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'NewThread'")
	return 0
}

func lua_LState_NewFunctionFromProto(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 *lua.FunctionProto
		if value := LuaValueToFunctionProto(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.NewFunctionFromProto(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NewFunctionFromProto'")
	return 0
}

func lua_LState_NewUserData(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		result1 := obj.NewUserData()

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NewUserData'")
	return 0
}

func lua_LState_NewFunction(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 lua.LGFunction
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			arg1 = func(a1 *lua.LState) int {
				luaArgs := []lua.LValue{}
				var arg1 = LStateToLuaValue(L, a1)
				luaArgs = append(luaArgs, arg1)
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (int)(lua.LVAsNumber(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		result1 := obj.NewFunction(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NewFunction'")
	return 0
}

func lua_LState_NewClosure(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 lua.LGFunction
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			arg1 = func(a1 *lua.LState) int {
				luaArgs := []lua.LValue{}
				var arg1 = LStateToLuaValue(L, a1)
				luaArgs = append(luaArgs, arg1)
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (int)(lua.LVAsNumber(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}
		var arg2 = []lua.LValue{}
		for i, top := 3, L.GetTop(); i <= top; i++ {
			var gv = L.Get(i)
			arg2 = append(arg2, gv)
		}

		result1 := obj.NewClosure(arg1, arg2...)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NewClosure'")
	return 0
}

func lua_LState_ToBool(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToBool(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToBool'")
	return 0
}

func lua_LState_ToInt(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToInt(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToInt'")
	return 0
}

func lua_LState_ToInt64(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToInt64(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToInt64'")
	return 0
}

func lua_LState_ToNumber(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToNumber(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToNumber'")
	return 0
}

func lua_LState_ToString(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToString(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToString'")
	return 0
}

func lua_LState_ToTable(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToTable(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToTable'")
	return 0
}

func lua_LState_ToFunction(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToFunction(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToFunction'")
	return 0
}

func lua_LState_ToUserData(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToUserData(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToUserData'")
	return 0
}

func lua_LState_ToThread(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToThread(arg1)

		var lresult1 = LStateToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToThread'")
	return 0
}

func lua_LState_RaiseError(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = []any{}
		for i, top := 3, L.GetTop(); i <= top; i++ {
			var gv = converter.LuaValueToGoAny(L, L.Get(i))
			arg2 = append(arg2, gv)
		}

		obj.RaiseError(arg1, arg2...)

		return 0
	}
	L.ArgError(1, "does not 'RaiseError'")
	return 0
}

func lua_LState_Error(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		obj.Error(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

func lua_LState_GetInfo(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 *lua.Debug
		if value := LuaValueToDebug(L, L.Get(3)); value != nil {
			arg2 = value
		}
		var arg3 = L.Get(4)

		result1, result2 := obj.GetInfo(arg1, arg2, arg3)

		var lresult1 = result1
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'GetInfo'")
	return 0
}

func lua_LState_GetStack(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1, result2 := obj.GetStack(arg1)

		var lresult1 = DebugToLuaValue(L, result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'GetStack'")
	return 0
}

func lua_LState_GetLocal(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 *lua.Debug
		if value := LuaValueToDebug(L, L.Get(2)); value != nil {
			arg1 = value
		}
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1, result2 := obj.GetLocal(arg1, arg2)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = result2
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'GetLocal'")
	return 0
}

func lua_LState_SetLocal(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 *lua.Debug
		if value := LuaValueToDebug(L, L.Get(2)); value != nil {
			arg1 = value
		}
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))
		var arg3 = L.Get(4)

		result1 := obj.SetLocal(arg1, arg2, arg3)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetLocal'")
	return 0
}

func lua_LState_GetUpvalue(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2).(*lua.LFunction)
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1, result2 := obj.GetUpvalue(arg1, arg2)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = result2
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'GetUpvalue'")
	return 0
}

func lua_LState_SetUpvalue(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2).(*lua.LFunction)
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))
		var arg3 = L.Get(4)

		result1 := obj.SetUpvalue(arg1, arg2, arg3)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'SetUpvalue'")
	return 0
}

func lua_LState_GetFEnv(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)

		result1 := obj.GetFEnv(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GetFEnv'")
	return 0
}

func lua_LState_SetFEnv(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)
		var arg2 = L.Get(3)

		obj.SetFEnv(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'SetFEnv'")
	return 0
}

func lua_LState_RawGet(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2).(*lua.LTable)
		var arg2 = L.Get(3)

		result1 := obj.RawGet(arg1, arg2)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RawGet'")
	return 0
}

func lua_LState_RawGetInt(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2).(*lua.LTable)
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.RawGetInt(arg1, arg2)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RawGetInt'")
	return 0
}

func lua_LState_GetField(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1 := obj.GetField(arg1, arg2)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GetField'")
	return 0
}

func lua_LState_GetTable(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)
		var arg2 = L.Get(3)

		result1 := obj.GetTable(arg1, arg2)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GetTable'")
	return 0
}

func lua_LState_RawSet(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2).(*lua.LTable)
		var arg2 = L.Get(3)
		var arg3 = L.Get(4)

		obj.RawSet(arg1, arg2, arg3)

		return 0
	}
	L.ArgError(1, "does not 'RawSet'")
	return 0
}

func lua_LState_RawSetInt(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2).(*lua.LTable)
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))
		var arg3 = L.Get(4)

		obj.RawSetInt(arg1, arg2, arg3)

		return 0
	}
	L.ArgError(1, "does not 'RawSetInt'")
	return 0
}

func lua_LState_SetField(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = L.Get(4)

		obj.SetField(arg1, arg2, arg3)

		return 0
	}
	L.ArgError(1, "does not 'SetField'")
	return 0
}

func lua_LState_SetTable(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)
		var arg2 = L.Get(3)
		var arg3 = L.Get(4)

		obj.SetTable(arg1, arg2, arg3)

		return 0
	}
	L.ArgError(1, "does not 'SetTable'")
	return 0
}

func lua_LState_ForEach(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2).(*lua.LTable)
		var arg2 func(lua.LValue, lua.LValue)
		if value, ok := (L.Get(3)).(*lua.LFunction); ok {
			arg2 = func(a1 lua.LValue, a2 lua.LValue) {
				luaArgs := []lua.LValue{}
				var arg1 = a1
				luaArgs = append(luaArgs, arg1)
				var arg2 = a2
				luaArgs = append(luaArgs, arg2)
				var err = L.CallByParam(lua.P{Fn: value, NRet: 0, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				L.Pop(0)
				return
			}
		}

		obj.ForEach(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'ForEach'")
	return 0
}

func lua_LState_GetGlobal(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.GetGlobal(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GetGlobal'")
	return 0
}

func lua_LState_SetGlobal(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = L.Get(3)

		obj.SetGlobal(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'SetGlobal'")
	return 0
}

func lua_LState_Next(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2).(*lua.LTable)
		var arg2 = L.Get(3)

		result1, result2 := obj.Next(arg1, arg2)

		var lresult1 = result1
		L.Push(lresult1)
		var lresult2 = result2
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Next'")
	return 0
}

func lua_LState_ObjLen(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)

		result1 := obj.ObjLen(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ObjLen'")
	return 0
}

func lua_LState_Concat(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = []lua.LValue{}
		for i, top := 2, L.GetTop(); i <= top; i++ {
			var gv = L.Get(i)
			arg1 = append(arg1, gv)
		}

		result1 := obj.Concat(arg1...)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Concat'")
	return 0
}

func lua_LState_LessThan(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)
		var arg2 = L.Get(3)

		result1 := obj.LessThan(arg1, arg2)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'LessThan'")
	return 0
}

func lua_LState_Equal(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)
		var arg2 = L.Get(3)

		result1 := obj.Equal(arg1, arg2)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Equal'")
	return 0
}

func lua_LState_RawEqual(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)
		var arg2 = L.Get(3)

		result1 := obj.RawEqual(arg1, arg2)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RawEqual'")
	return 0
}

func lua_LState_Register(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 lua.LGFunction
		if value, ok := (L.Get(3)).(*lua.LFunction); ok {
			arg2 = func(a1 *lua.LState) int {
				luaArgs := []lua.LValue{}
				var arg1 = LStateToLuaValue(L, a1)
				luaArgs = append(luaArgs, arg1)
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (int)(lua.LVAsNumber(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		obj.Register(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Register'")
	return 0
}

func lua_LState_Load(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(io.Reader)
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1, result2 := obj.Load(arg1, arg2)

		var lresult1 = result1
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Load'")
	return 0
}

func lua_LState_Call(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		obj.Call(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Call'")
	return 0
}

func lua_LState_PCall(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))
		var arg3 = L.Get(4).(*lua.LFunction)

		result1 := obj.PCall(arg1, arg2, arg3)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'PCall'")
	return 0
}

func lua_LState_GPCall(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 lua.LGFunction
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			arg1 = func(a1 *lua.LState) int {
				luaArgs := []lua.LValue{}
				var arg1 = LStateToLuaValue(L, a1)
				luaArgs = append(luaArgs, arg1)
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (int)(lua.LVAsNumber(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}
		var arg2 = L.Get(3)

		result1 := obj.GPCall(arg1, arg2)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GPCall'")
	return 0
}

func lua_LState_CallByParam(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 lua.P
		if value := LuaValueToP(L, L.Get(2)); value != nil {
			arg1 = *value
		}
		var arg2 = []lua.LValue{}
		for i, top := 3, L.GetTop(); i <= top; i++ {
			var gv = L.Get(i)
			arg2 = append(arg2, gv)
		}

		result1 := obj.CallByParam(arg1, arg2...)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CallByParam'")
	return 0
}

func lua_LState_GetMetatable(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)

		result1 := obj.GetMetatable(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GetMetatable'")
	return 0
}

func lua_LState_SetMetatable(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)
		var arg2 = L.Get(3)

		obj.SetMetatable(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'SetMetatable'")
	return 0
}

func lua_LState_Status(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 *lua.LState
		if value := LuaValueToLState(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.Status(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Status'")
	return 0
}

func lua_LState_Resume(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 *lua.LState
		if value := LuaValueToLState(L, L.Get(2)); value != nil {
			arg1 = value
		}
		var arg2 = L.Get(3).(*lua.LFunction)
		var arg3 = []lua.LValue{}
		for i, top := 4, L.GetTop(); i <= top; i++ {
			var gv = L.Get(i)
			arg3 = append(arg3, gv)
		}

		result1, result2, result3 := obj.Resume(arg1, arg2, arg3...)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		var lresult3 = L.NewTable()
		if len(result3) > 0 {
			for _, gv := range result3 {
				var lresult3_item = gv
				lresult3.Append(lresult3_item)
			}
		}
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'Resume'")
	return 0
}

func lua_LState_Yield(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = []lua.LValue{}
		for i, top := 2, L.GetTop(); i <= top; i++ {
			var gv = L.Get(i)
			arg1 = append(arg1, gv)
		}

		result1 := obj.Yield(arg1...)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Yield'")
	return 0
}

func lua_LState_XMoveTo(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 *lua.LState
		if value := LuaValueToLState(L, L.Get(2)); value != nil {
			arg1 = value
		}
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))

		obj.XMoveTo(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'XMoveTo'")
	return 0
}

func lua_LState_SetMx(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.SetMx(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetMx'")
	return 0
}

func lua_LState_SetContext(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(context.Context)

		obj.SetContext(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetContext'")
	return 0
}

func lua_LState_Context(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		result1 := obj.Context()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Context'")
	return 0
}

func lua_LState_RemoveContext(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		result1 := obj.RemoveContext()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RemoveContext'")
	return 0
}

func lua_LState_ToChannel(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToChannel(arg1)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToChannel'")
	return 0
}

func lua_LState_RemoveCallerFrame(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		result1 := obj.RemoveCallerFrame()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RemoveCallerFrame'")
	return 0
}

// registerLState 注册 LState 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLState(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.LState")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLState(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_LState_String))
				return 1
			case "Type":
				L.Push(L.NewFunction(lua_LState_Type))
				return 1
			case "CheckAny":
				L.Push(L.NewFunction(lua_LState_CheckAny))
				return 1
			case "CheckInt":
				L.Push(L.NewFunction(lua_LState_CheckInt))
				return 1
			case "CheckInt64":
				L.Push(L.NewFunction(lua_LState_CheckInt64))
				return 1
			case "CheckNumber":
				L.Push(L.NewFunction(lua_LState_CheckNumber))
				return 1
			case "CheckString":
				L.Push(L.NewFunction(lua_LState_CheckString))
				return 1
			case "CheckBool":
				L.Push(L.NewFunction(lua_LState_CheckBool))
				return 1
			case "CheckTable":
				L.Push(L.NewFunction(lua_LState_CheckTable))
				return 1
			case "CheckFunction":
				L.Push(L.NewFunction(lua_LState_CheckFunction))
				return 1
			case "CheckUserData":
				L.Push(L.NewFunction(lua_LState_CheckUserData))
				return 1
			case "CheckThread":
				L.Push(L.NewFunction(lua_LState_CheckThread))
				return 1
			case "CheckType":
				L.Push(L.NewFunction(lua_LState_CheckType))
				return 1
			case "CheckTypes":
				L.Push(L.NewFunction(lua_LState_CheckTypes))
				return 1
			case "CheckOption":
				L.Push(L.NewFunction(lua_LState_CheckOption))
				return 1
			case "OptInt":
				L.Push(L.NewFunction(lua_LState_OptInt))
				return 1
			case "OptInt64":
				L.Push(L.NewFunction(lua_LState_OptInt64))
				return 1
			case "OptNumber":
				L.Push(L.NewFunction(lua_LState_OptNumber))
				return 1
			case "OptString":
				L.Push(L.NewFunction(lua_LState_OptString))
				return 1
			case "OptBool":
				L.Push(L.NewFunction(lua_LState_OptBool))
				return 1
			case "OptTable":
				L.Push(L.NewFunction(lua_LState_OptTable))
				return 1
			case "OptFunction":
				L.Push(L.NewFunction(lua_LState_OptFunction))
				return 1
			case "OptUserData":
				L.Push(L.NewFunction(lua_LState_OptUserData))
				return 1
			case "ArgError":
				L.Push(L.NewFunction(lua_LState_ArgError))
				return 1
			case "TypeError":
				L.Push(L.NewFunction(lua_LState_TypeError))
				return 1
			case "Where":
				L.Push(L.NewFunction(lua_LState_Where))
				return 1
			case "FindTable":
				L.Push(L.NewFunction(lua_LState_FindTable))
				return 1
			case "RegisterModule":
				L.Push(L.NewFunction(lua_LState_RegisterModule))
				return 1
			case "SetFuncs":
				L.Push(L.NewFunction(lua_LState_SetFuncs))
				return 1
			case "NewTypeMetatable":
				L.Push(L.NewFunction(lua_LState_NewTypeMetatable))
				return 1
			case "GetMetaField":
				L.Push(L.NewFunction(lua_LState_GetMetaField))
				return 1
			case "GetTypeMetatable":
				L.Push(L.NewFunction(lua_LState_GetTypeMetatable))
				return 1
			case "CallMeta":
				L.Push(L.NewFunction(lua_LState_CallMeta))
				return 1
			case "LoadFile":
				L.Push(L.NewFunction(lua_LState_LoadFile))
				return 1
			case "LoadString":
				L.Push(L.NewFunction(lua_LState_LoadString))
				return 1
			case "DoFile":
				L.Push(L.NewFunction(lua_LState_DoFile))
				return 1
			case "DoString":
				L.Push(L.NewFunction(lua_LState_DoString))
				return 1
			case "ToStringMeta":
				L.Push(L.NewFunction(lua_LState_ToStringMeta))
				return 1
			case "PreloadModule":
				L.Push(L.NewFunction(lua_LState_PreloadModule))
				return 1
			case "CheckChannel":
				L.Push(L.NewFunction(lua_LState_CheckChannel))
				return 1
			case "OptChannel":
				L.Push(L.NewFunction(lua_LState_OptChannel))
				return 1
			case "OpenLibs":
				L.Push(L.NewFunction(lua_LState_OpenLibs))
				return 1
			case "IsClosed":
				L.Push(L.NewFunction(lua_LState_IsClosed))
				return 1
			case "Close":
				L.Push(L.NewFunction(lua_LState_Close))
				return 1
			case "GetTop":
				L.Push(L.NewFunction(lua_LState_GetTop))
				return 1
			case "SetTop":
				L.Push(L.NewFunction(lua_LState_SetTop))
				return 1
			case "Replace":
				L.Push(L.NewFunction(lua_LState_Replace))
				return 1
			case "Get":
				L.Push(L.NewFunction(lua_LState_Get))
				return 1
			case "Push":
				L.Push(L.NewFunction(lua_LState_Push))
				return 1
			case "Pop":
				L.Push(L.NewFunction(lua_LState_Pop))
				return 1
			case "Insert":
				L.Push(L.NewFunction(lua_LState_Insert))
				return 1
			case "Remove":
				L.Push(L.NewFunction(lua_LState_Remove))
				return 1
			case "NewTable":
				L.Push(L.NewFunction(lua_LState_NewTable))
				return 1
			case "CreateTable":
				L.Push(L.NewFunction(lua_LState_CreateTable))
				return 1
			case "NewThread":
				L.Push(L.NewFunction(lua_LState_NewThread))
				return 1
			case "NewFunctionFromProto":
				L.Push(L.NewFunction(lua_LState_NewFunctionFromProto))
				return 1
			case "NewUserData":
				L.Push(L.NewFunction(lua_LState_NewUserData))
				return 1
			case "NewFunction":
				L.Push(L.NewFunction(lua_LState_NewFunction))
				return 1
			case "NewClosure":
				L.Push(L.NewFunction(lua_LState_NewClosure))
				return 1
			case "ToBool":
				L.Push(L.NewFunction(lua_LState_ToBool))
				return 1
			case "ToInt":
				L.Push(L.NewFunction(lua_LState_ToInt))
				return 1
			case "ToInt64":
				L.Push(L.NewFunction(lua_LState_ToInt64))
				return 1
			case "ToNumber":
				L.Push(L.NewFunction(lua_LState_ToNumber))
				return 1
			case "ToString":
				L.Push(L.NewFunction(lua_LState_ToString))
				return 1
			case "ToTable":
				L.Push(L.NewFunction(lua_LState_ToTable))
				return 1
			case "ToFunction":
				L.Push(L.NewFunction(lua_LState_ToFunction))
				return 1
			case "ToUserData":
				L.Push(L.NewFunction(lua_LState_ToUserData))
				return 1
			case "ToThread":
				L.Push(L.NewFunction(lua_LState_ToThread))
				return 1
			case "RaiseError":
				L.Push(L.NewFunction(lua_LState_RaiseError))
				return 1
			case "Error":
				L.Push(L.NewFunction(lua_LState_Error))
				return 1
			case "GetInfo":
				L.Push(L.NewFunction(lua_LState_GetInfo))
				return 1
			case "GetStack":
				L.Push(L.NewFunction(lua_LState_GetStack))
				return 1
			case "GetLocal":
				L.Push(L.NewFunction(lua_LState_GetLocal))
				return 1
			case "SetLocal":
				L.Push(L.NewFunction(lua_LState_SetLocal))
				return 1
			case "GetUpvalue":
				L.Push(L.NewFunction(lua_LState_GetUpvalue))
				return 1
			case "SetUpvalue":
				L.Push(L.NewFunction(lua_LState_SetUpvalue))
				return 1
			case "GetFEnv":
				L.Push(L.NewFunction(lua_LState_GetFEnv))
				return 1
			case "SetFEnv":
				L.Push(L.NewFunction(lua_LState_SetFEnv))
				return 1
			case "RawGet":
				L.Push(L.NewFunction(lua_LState_RawGet))
				return 1
			case "RawGetInt":
				L.Push(L.NewFunction(lua_LState_RawGetInt))
				return 1
			case "GetField":
				L.Push(L.NewFunction(lua_LState_GetField))
				return 1
			case "GetTable":
				L.Push(L.NewFunction(lua_LState_GetTable))
				return 1
			case "RawSet":
				L.Push(L.NewFunction(lua_LState_RawSet))
				return 1
			case "RawSetInt":
				L.Push(L.NewFunction(lua_LState_RawSetInt))
				return 1
			case "SetField":
				L.Push(L.NewFunction(lua_LState_SetField))
				return 1
			case "SetTable":
				L.Push(L.NewFunction(lua_LState_SetTable))
				return 1
			case "ForEach":
				L.Push(L.NewFunction(lua_LState_ForEach))
				return 1
			case "GetGlobal":
				L.Push(L.NewFunction(lua_LState_GetGlobal))
				return 1
			case "SetGlobal":
				L.Push(L.NewFunction(lua_LState_SetGlobal))
				return 1
			case "Next":
				L.Push(L.NewFunction(lua_LState_Next))
				return 1
			case "ObjLen":
				L.Push(L.NewFunction(lua_LState_ObjLen))
				return 1
			case "Concat":
				L.Push(L.NewFunction(lua_LState_Concat))
				return 1
			case "LessThan":
				L.Push(L.NewFunction(lua_LState_LessThan))
				return 1
			case "Equal":
				L.Push(L.NewFunction(lua_LState_Equal))
				return 1
			case "RawEqual":
				L.Push(L.NewFunction(lua_LState_RawEqual))
				return 1
			case "Register":
				L.Push(L.NewFunction(lua_LState_Register))
				return 1
			case "Load":
				L.Push(L.NewFunction(lua_LState_Load))
				return 1
			case "Call":
				L.Push(L.NewFunction(lua_LState_Call))
				return 1
			case "PCall":
				L.Push(L.NewFunction(lua_LState_PCall))
				return 1
			case "GPCall":
				L.Push(L.NewFunction(lua_LState_GPCall))
				return 1
			case "CallByParam":
				L.Push(L.NewFunction(lua_LState_CallByParam))
				return 1
			case "GetMetatable":
				L.Push(L.NewFunction(lua_LState_GetMetatable))
				return 1
			case "SetMetatable":
				L.Push(L.NewFunction(lua_LState_SetMetatable))
				return 1
			case "Status":
				L.Push(L.NewFunction(lua_LState_Status))
				return 1
			case "Resume":
				L.Push(L.NewFunction(lua_LState_Resume))
				return 1
			case "Yield":
				L.Push(L.NewFunction(lua_LState_Yield))
				return 1
			case "XMoveTo":
				L.Push(L.NewFunction(lua_LState_XMoveTo))
				return 1
			case "SetMx":
				L.Push(L.NewFunction(lua_LState_SetMx))
				return 1
			case "SetContext":
				L.Push(L.NewFunction(lua_LState_SetContext))
				return 1
			case "Context":
				L.Push(L.NewFunction(lua_LState_Context))
				return 1
			case "RemoveContext":
				L.Push(L.NewFunction(lua_LState_RemoveContext))
				return 1
			case "ToChannel":
				L.Push(L.NewFunction(lua_LState_ToChannel))
				return 1
			case "RemoveCallerFrame":
				L.Push(L.NewFunction(lua_LState_RemoveCallerFrame))
				return 1
			case "G":
				return lua_LState_G_getter(L, obj)
			case "Parent":
				return lua_LState_Parent_getter(L, obj)
			case "Env":
				return lua_LState_Env_getter(L, obj)
			case "Panic":
				return lua_LState_Panic_getter(L, obj)
			case "Dead":
				return lua_LState_Dead_getter(L, obj)
			case "Options":
				return lua_LState_Options_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLState(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "G":
				return lua_LState_G_setter(L, obj, 3)
			case "Parent":
				return lua_LState_Parent_setter(L, obj, 3)
			case "Env":
				return lua_LState_Env_setter(L, obj, 3)
			case "Panic":
				return lua_LState_Panic_setter(L, obj, 3)
			case "Dead":
				return lua_LState_Dead_setter(L, obj, 3)
			case "Options":
				return lua_LState_Options_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *lua.LState { return new(lua.LState) }
	convertFunc := LStateToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LState"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("LState", tb)
}

// ============================================================
//
// # LString - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.LString
// Lua 类型: LString
// Metatable 名称: lua.LString
// LuaValueToLString 将 Lua 值转换为 Go *lua.LString 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.LString: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLString(L *lua.LState, lv lua.LValue) *lua.LString {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.LString)
	if !ok {
		L.ArgError(1, "is not '*lua.LString'")
		return nil
	}
	return obj
}

// LStringToLuaValue 将 Go *lua.LString 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LStringToLuaValue(L *lua.LState, obj *lua.LString) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.LString")
}

func lua_LString_String(L *lua.LState) int {
	if obj := LuaValueToLString(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_LString_Type(L *lua.LState) int {
	if obj := LuaValueToLString(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

func lua_LString_Format(L *lua.LState) int {
	if obj := LuaValueToLString(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(fmt.State)
		var arg2 = (rune)(lua.LVAsNumber(L.Get(3)))

		obj.Format(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Format'")
	return 0
}

// registerLString 注册 LString 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLString(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.LString")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLString(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_LString_String))
				return 1
			case "Type":
				L.Push(L.NewFunction(lua_LString_Type))
				return 1
			case "Format":
				L.Push(L.NewFunction(lua_LString_Format))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLString(L, L.Get(1))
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
	creatorFunc := func() *lua.LString { return new(lua.LString) }
	convertFunc := LStringToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LString"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("LString", tb)
}

// ============================================================
//
// # LTable - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.LTable
// Lua 类型: LTable
// Metatable 名称: lua.LTable
// LuaValueToLTable 将 Lua 值转换为 Go *lua.LTable 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.LTable: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLTable(L *lua.LState, lv lua.LValue) *lua.LTable {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.LTable)
	if !ok {
		L.ArgError(1, "is not '*lua.LTable'")
		return nil
	}
	return obj
}

// LTableToLuaValue 将 Go *lua.LTable 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LTableToLuaValue(L *lua.LState, obj *lua.LTable) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.LTable")
}

// lua_LTable_Metatable_getter 获取 LTable.Metatable 字段值
// Lua 用法: local value = obj.Metatable
func lua_LTable_Metatable_getter(L *lua.LState, obj *lua.LTable) int {
	var Metatable = obj.Metatable
	L.Push(Metatable)
	return 1
}

// lua_LTable_Metatable_setter 设置 LTable.Metatable 字段值
// Lua 用法: obj.Metatable = value
func lua_LTable_Metatable_setter(L *lua.LState, obj *lua.LTable, index int) int {
	var Metatable = L.Get(index)
	obj.Metatable = Metatable
	return 0
}

func lua_LTable_String(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_LTable_Type(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

func lua_LTable_Len(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {

		result1 := obj.Len()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Len'")
	return 0
}

func lua_LTable_Append(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)

		obj.Append(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Append'")
	return 0
}

func lua_LTable_Insert(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = L.Get(3)

		obj.Insert(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Insert'")
	return 0
}

func lua_LTable_MaxN(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {

		result1 := obj.MaxN()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'MaxN'")
	return 0
}

func lua_LTable_Remove(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Remove(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Remove'")
	return 0
}

func lua_LTable_RawSet(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)
		var arg2 = L.Get(3)

		obj.RawSet(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'RawSet'")
	return 0
}

func lua_LTable_RawSetInt(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = L.Get(3)

		obj.RawSetInt(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'RawSetInt'")
	return 0
}

func lua_LTable_RawSetString(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = L.Get(3)

		obj.RawSetString(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'RawSetString'")
	return 0
}

func lua_LTable_RawSetH(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)
		var arg2 = L.Get(3)

		obj.RawSetH(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'RawSetH'")
	return 0
}

func lua_LTable_RawGet(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)

		result1 := obj.RawGet(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RawGet'")
	return 0
}

func lua_LTable_RawGetInt(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.RawGetInt(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RawGetInt'")
	return 0
}

func lua_LTable_RawGetH(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)

		result1 := obj.RawGetH(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RawGetH'")
	return 0
}

func lua_LTable_RawGetString(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.RawGetString(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RawGetString'")
	return 0
}

func lua_LTable_ForEach(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {
		var arg1 func(lua.LValue, lua.LValue)
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			arg1 = func(a1 lua.LValue, a2 lua.LValue) {
				luaArgs := []lua.LValue{}
				var arg1 = a1
				luaArgs = append(luaArgs, arg1)
				var arg2 = a2
				luaArgs = append(luaArgs, arg2)
				var err = L.CallByParam(lua.P{Fn: value, NRet: 0, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				L.Pop(0)
				return
			}
		}

		obj.ForEach(arg1)

		return 0
	}
	L.ArgError(1, "does not 'ForEach'")
	return 0
}

func lua_LTable_Next(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)

		result1, result2 := obj.Next(arg1)

		var lresult1 = result1
		L.Push(lresult1)
		var lresult2 = result2
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Next'")
	return 0
}

// registerLTable 注册 LTable 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLTable(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.LTable")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLTable(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_LTable_String))
				return 1
			case "Type":
				L.Push(L.NewFunction(lua_LTable_Type))
				return 1
			case "Len":
				L.Push(L.NewFunction(lua_LTable_Len))
				return 1
			case "Append":
				L.Push(L.NewFunction(lua_LTable_Append))
				return 1
			case "Insert":
				L.Push(L.NewFunction(lua_LTable_Insert))
				return 1
			case "MaxN":
				L.Push(L.NewFunction(lua_LTable_MaxN))
				return 1
			case "Remove":
				L.Push(L.NewFunction(lua_LTable_Remove))
				return 1
			case "RawSet":
				L.Push(L.NewFunction(lua_LTable_RawSet))
				return 1
			case "RawSetInt":
				L.Push(L.NewFunction(lua_LTable_RawSetInt))
				return 1
			case "RawSetString":
				L.Push(L.NewFunction(lua_LTable_RawSetString))
				return 1
			case "RawSetH":
				L.Push(L.NewFunction(lua_LTable_RawSetH))
				return 1
			case "RawGet":
				L.Push(L.NewFunction(lua_LTable_RawGet))
				return 1
			case "RawGetInt":
				L.Push(L.NewFunction(lua_LTable_RawGetInt))
				return 1
			case "RawGetH":
				L.Push(L.NewFunction(lua_LTable_RawGetH))
				return 1
			case "RawGetString":
				L.Push(L.NewFunction(lua_LTable_RawGetString))
				return 1
			case "ForEach":
				L.Push(L.NewFunction(lua_LTable_ForEach))
				return 1
			case "Next":
				L.Push(L.NewFunction(lua_LTable_Next))
				return 1
			case "Metatable":
				return lua_LTable_Metatable_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLTable(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Metatable":
				return lua_LTable_Metatable_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *lua.LTable { return new(lua.LTable) }
	convertFunc := LTableToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LTable"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("LTable", tb)
}

// ============================================================
//
// # LUserData - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.LUserData
// Lua 类型: LUserData
// Metatable 名称: lua.LUserData
// LuaValueToLUserData 将 Lua 值转换为 Go *lua.LUserData 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.LUserData: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLUserData(L *lua.LState, lv lua.LValue) *lua.LUserData {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "is not '*lua.LUserData'")
		return nil
	}
	return obj
}

// LUserDataToLuaValue 将 Go *lua.LUserData 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LUserDataToLuaValue(L *lua.LState, obj *lua.LUserData) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.LUserData")
}

// lua_LUserData_Value_getter 获取 LUserData.Value 字段值
// Lua 用法: local value = obj.Value
func lua_LUserData_Value_getter(L *lua.LState, obj *lua.LUserData) int {
	var Value = converter.GoAnyToLuaValue(L, obj.Value)
	L.Push(Value)
	return 1
}

// lua_LUserData_Value_setter 设置 LUserData.Value 字段值
// Lua 用法: obj.Value = value
func lua_LUserData_Value_setter(L *lua.LState, obj *lua.LUserData, index int) int {
	var Value = converter.LuaValueToGoAny(L, L.Get(index)).(any)
	obj.Value = Value
	return 0
}

// lua_LUserData_Env_getter 获取 LUserData.Env 字段值
// Lua 用法: local value = obj.Env
func lua_LUserData_Env_getter(L *lua.LState, obj *lua.LUserData) int {
	var Env = obj.Env
	L.Push(Env)
	return 1
}

// lua_LUserData_Env_setter 设置 LUserData.Env 字段值
// Lua 用法: obj.Env = value
func lua_LUserData_Env_setter(L *lua.LState, obj *lua.LUserData, index int) int {
	var Env = L.Get(index).(*lua.LTable)
	obj.Env = Env
	return 0
}

// lua_LUserData_Metatable_getter 获取 LUserData.Metatable 字段值
// Lua 用法: local value = obj.Metatable
func lua_LUserData_Metatable_getter(L *lua.LState, obj *lua.LUserData) int {
	var Metatable = obj.Metatable
	L.Push(Metatable)
	return 1
}

// lua_LUserData_Metatable_setter 设置 LUserData.Metatable 字段值
// Lua 用法: obj.Metatable = value
func lua_LUserData_Metatable_setter(L *lua.LState, obj *lua.LUserData, index int) int {
	var Metatable = L.Get(index)
	obj.Metatable = Metatable
	return 0
}

func lua_LUserData_String(L *lua.LState) int {
	if obj := LuaValueToLUserData(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_LUserData_Type(L *lua.LState) int {
	if obj := LuaValueToLUserData(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerLUserData 注册 LUserData 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLUserData(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.LUserData")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLUserData(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_LUserData_String))
				return 1
			case "Type":
				L.Push(L.NewFunction(lua_LUserData_Type))
				return 1
			case "Value":
				return lua_LUserData_Value_getter(L, obj)
			case "Env":
				return lua_LUserData_Env_getter(L, obj)
			case "Metatable":
				return lua_LUserData_Metatable_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLUserData(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Value":
				return lua_LUserData_Value_setter(L, obj, 3)
			case "Env":
				return lua_LUserData_Env_setter(L, obj, 3)
			case "Metatable":
				return lua_LUserData_Metatable_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *lua.LUserData { return new(lua.LUserData) }
	convertFunc := LUserDataToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LUserData"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("LUserData", tb)
}

// ============================================================
//
// # LValue - Lua 类型绑定
//
// ============================================================

// Go 类型: lua.LValue
// Lua 类型: LValue
// Metatable 名称: lua.LValue
// LuaValueToLValue 将 Lua 值转换为 Go lua.LValue 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - lua.LValue: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLValue(L *lua.LState, lv lua.LValue) lua.LValue {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(lua.LValue)
	if !ok {
		L.ArgError(1, "is not 'lua.LValue'")
		return nil
	}
	return obj
}

// LValueToLuaValue 将 Go lua.LValue 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LValueToLuaValue(L *lua.LState, obj lua.LValue) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.LValue")
}

func lua_LValue_String(L *lua.LState) int {
	if obj := LuaValueToLValue(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_LValue_Type(L *lua.LState) int {
	if obj := LuaValueToLValue(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerLValue 注册 LValue 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLValue(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.LValue")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLValue(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_LValue_String))
				return 1
			case "Type":
				L.Push(L.NewFunction(lua_LValue_Type))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLValue(L, L.Get(1))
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
	creatorFunc := func() lua.LValue { return nil }
	convertFunc := LValueToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LValue"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("LValue", tb)
}

// ============================================================
//
// # LValueType - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.LValueType
// Lua 类型: LValueType
// Metatable 名称: lua.LValueType
// LuaValueToLValueType 将 Lua 值转换为 Go *lua.LValueType 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.LValueType: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLValueType(L *lua.LState, lv lua.LValue) *lua.LValueType {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.LValueType)
	if !ok {
		L.ArgError(1, "is not '*lua.LValueType'")
		return nil
	}
	return obj
}

// LValueTypeToLuaValue 将 Go *lua.LValueType 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LValueTypeToLuaValue(L *lua.LState, obj *lua.LValueType) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.LValueType")
}

func lua_LValueType_String(L *lua.LState) int {
	if obj := LuaValueToLValueType(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerLValueType 注册 LValueType 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLValueType(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.LValueType")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLValueType(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_LValueType_String))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToLValueType(L, L.Get(1))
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
	creatorFunc := func() *lua.LValueType { return new(lua.LValueType) }
	convertFunc := LValueTypeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LValueType"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("LValueType", tb)
}

// ============================================================
//
// # Options - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.Options
// Lua 类型: Options
// Metatable 名称: lua.Options
// LuaValueToOptions 将 Lua 值转换为 Go *lua.Options 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.Options: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToOptions(L *lua.LState, lv lua.LValue) *lua.Options {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.Options)
	if !ok {
		L.ArgError(1, "is not '*lua.Options'")
		return nil
	}
	return obj
}

// OptionsToLuaValue 将 Go *lua.Options 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func OptionsToLuaValue(L *lua.LState, obj *lua.Options) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.Options")
}

// lua_Options_CallStackSize_getter 获取 Options.CallStackSize 字段值
// Lua 用法: local value = obj.CallStackSize
func lua_Options_CallStackSize_getter(L *lua.LState, obj *lua.Options) int {
	var CallStackSize = lua.LNumber(obj.CallStackSize)
	L.Push(CallStackSize)
	return 1
}

// lua_Options_CallStackSize_setter 设置 Options.CallStackSize 字段值
// Lua 用法: obj.CallStackSize = value
func lua_Options_CallStackSize_setter(L *lua.LState, obj *lua.Options, index int) int {
	var CallStackSize = (int)(lua.LVAsNumber(L.Get(index)))
	obj.CallStackSize = CallStackSize
	return 0
}

// lua_Options_RegistrySize_getter 获取 Options.RegistrySize 字段值
// Lua 用法: local value = obj.RegistrySize
func lua_Options_RegistrySize_getter(L *lua.LState, obj *lua.Options) int {
	var RegistrySize = lua.LNumber(obj.RegistrySize)
	L.Push(RegistrySize)
	return 1
}

// lua_Options_RegistrySize_setter 设置 Options.RegistrySize 字段值
// Lua 用法: obj.RegistrySize = value
func lua_Options_RegistrySize_setter(L *lua.LState, obj *lua.Options, index int) int {
	var RegistrySize = (int)(lua.LVAsNumber(L.Get(index)))
	obj.RegistrySize = RegistrySize
	return 0
}

// lua_Options_RegistryMaxSize_getter 获取 Options.RegistryMaxSize 字段值
// Lua 用法: local value = obj.RegistryMaxSize
func lua_Options_RegistryMaxSize_getter(L *lua.LState, obj *lua.Options) int {
	var RegistryMaxSize = lua.LNumber(obj.RegistryMaxSize)
	L.Push(RegistryMaxSize)
	return 1
}

// lua_Options_RegistryMaxSize_setter 设置 Options.RegistryMaxSize 字段值
// Lua 用法: obj.RegistryMaxSize = value
func lua_Options_RegistryMaxSize_setter(L *lua.LState, obj *lua.Options, index int) int {
	var RegistryMaxSize = (int)(lua.LVAsNumber(L.Get(index)))
	obj.RegistryMaxSize = RegistryMaxSize
	return 0
}

// lua_Options_RegistryGrowStep_getter 获取 Options.RegistryGrowStep 字段值
// Lua 用法: local value = obj.RegistryGrowStep
func lua_Options_RegistryGrowStep_getter(L *lua.LState, obj *lua.Options) int {
	var RegistryGrowStep = lua.LNumber(obj.RegistryGrowStep)
	L.Push(RegistryGrowStep)
	return 1
}

// lua_Options_RegistryGrowStep_setter 设置 Options.RegistryGrowStep 字段值
// Lua 用法: obj.RegistryGrowStep = value
func lua_Options_RegistryGrowStep_setter(L *lua.LState, obj *lua.Options, index int) int {
	var RegistryGrowStep = (int)(lua.LVAsNumber(L.Get(index)))
	obj.RegistryGrowStep = RegistryGrowStep
	return 0
}

// lua_Options_SkipOpenLibs_getter 获取 Options.SkipOpenLibs 字段值
// Lua 用法: local value = obj.SkipOpenLibs
func lua_Options_SkipOpenLibs_getter(L *lua.LState, obj *lua.Options) int {
	var SkipOpenLibs = lua.LBool(obj.SkipOpenLibs)
	L.Push(SkipOpenLibs)
	return 1
}

// lua_Options_SkipOpenLibs_setter 设置 Options.SkipOpenLibs 字段值
// Lua 用法: obj.SkipOpenLibs = value
func lua_Options_SkipOpenLibs_setter(L *lua.LState, obj *lua.Options, index int) int {
	var SkipOpenLibs = (bool)(lua.LVAsBool(L.Get(index)))
	obj.SkipOpenLibs = SkipOpenLibs
	return 0
}

// lua_Options_IncludeGoStackTrace_getter 获取 Options.IncludeGoStackTrace 字段值
// Lua 用法: local value = obj.IncludeGoStackTrace
func lua_Options_IncludeGoStackTrace_getter(L *lua.LState, obj *lua.Options) int {
	var IncludeGoStackTrace = lua.LBool(obj.IncludeGoStackTrace)
	L.Push(IncludeGoStackTrace)
	return 1
}

// lua_Options_IncludeGoStackTrace_setter 设置 Options.IncludeGoStackTrace 字段值
// Lua 用法: obj.IncludeGoStackTrace = value
func lua_Options_IncludeGoStackTrace_setter(L *lua.LState, obj *lua.Options, index int) int {
	var IncludeGoStackTrace = (bool)(lua.LVAsBool(L.Get(index)))
	obj.IncludeGoStackTrace = IncludeGoStackTrace
	return 0
}

// lua_Options_MinimizeStackMemory_getter 获取 Options.MinimizeStackMemory 字段值
// Lua 用法: local value = obj.MinimizeStackMemory
func lua_Options_MinimizeStackMemory_getter(L *lua.LState, obj *lua.Options) int {
	var MinimizeStackMemory = lua.LBool(obj.MinimizeStackMemory)
	L.Push(MinimizeStackMemory)
	return 1
}

// lua_Options_MinimizeStackMemory_setter 设置 Options.MinimizeStackMemory 字段值
// Lua 用法: obj.MinimizeStackMemory = value
func lua_Options_MinimizeStackMemory_setter(L *lua.LState, obj *lua.Options, index int) int {
	var MinimizeStackMemory = (bool)(lua.LVAsBool(L.Get(index)))
	obj.MinimizeStackMemory = MinimizeStackMemory
	return 0
}

// registerOptions 注册 Options 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerOptions(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.Options")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToOptions(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "CallStackSize":
				return lua_Options_CallStackSize_getter(L, obj)
			case "RegistrySize":
				return lua_Options_RegistrySize_getter(L, obj)
			case "RegistryMaxSize":
				return lua_Options_RegistryMaxSize_getter(L, obj)
			case "RegistryGrowStep":
				return lua_Options_RegistryGrowStep_getter(L, obj)
			case "SkipOpenLibs":
				return lua_Options_SkipOpenLibs_getter(L, obj)
			case "IncludeGoStackTrace":
				return lua_Options_IncludeGoStackTrace_getter(L, obj)
			case "MinimizeStackMemory":
				return lua_Options_MinimizeStackMemory_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToOptions(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "CallStackSize":
				return lua_Options_CallStackSize_setter(L, obj, 3)
			case "RegistrySize":
				return lua_Options_RegistrySize_setter(L, obj, 3)
			case "RegistryMaxSize":
				return lua_Options_RegistryMaxSize_setter(L, obj, 3)
			case "RegistryGrowStep":
				return lua_Options_RegistryGrowStep_setter(L, obj, 3)
			case "SkipOpenLibs":
				return lua_Options_SkipOpenLibs_setter(L, obj, 3)
			case "IncludeGoStackTrace":
				return lua_Options_IncludeGoStackTrace_setter(L, obj, 3)
			case "MinimizeStackMemory":
				return lua_Options_MinimizeStackMemory_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *lua.Options { return new(lua.Options) }
	convertFunc := OptionsToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Options"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Options", tb)
}

// ============================================================
//
// # P - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.P
// Lua 类型: P
// Metatable 名称: lua.P
// LuaValueToP 将 Lua 值转换为 Go *lua.P 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.P: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToP(L *lua.LState, lv lua.LValue) *lua.P {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.P)
	if !ok {
		L.ArgError(1, "is not '*lua.P'")
		return nil
	}
	return obj
}

// PToLuaValue 将 Go *lua.P 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PToLuaValue(L *lua.LState, obj *lua.P) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.P")
}

// lua_P_Fn_getter 获取 P.Fn 字段值
// Lua 用法: local value = obj.Fn
func lua_P_Fn_getter(L *lua.LState, obj *lua.P) int {
	var Fn = obj.Fn
	L.Push(Fn)
	return 1
}

// lua_P_Fn_setter 设置 P.Fn 字段值
// Lua 用法: obj.Fn = value
func lua_P_Fn_setter(L *lua.LState, obj *lua.P, index int) int {
	var Fn = L.Get(index)
	obj.Fn = Fn
	return 0
}

// lua_P_NRet_getter 获取 P.NRet 字段值
// Lua 用法: local value = obj.NRet
func lua_P_NRet_getter(L *lua.LState, obj *lua.P) int {
	var NRet = lua.LNumber(obj.NRet)
	L.Push(NRet)
	return 1
}

// lua_P_NRet_setter 设置 P.NRet 字段值
// Lua 用法: obj.NRet = value
func lua_P_NRet_setter(L *lua.LState, obj *lua.P, index int) int {
	var NRet = (int)(lua.LVAsNumber(L.Get(index)))
	obj.NRet = NRet
	return 0
}

// lua_P_Protect_getter 获取 P.Protect 字段值
// Lua 用法: local value = obj.Protect
func lua_P_Protect_getter(L *lua.LState, obj *lua.P) int {
	var Protect = lua.LBool(obj.Protect)
	L.Push(Protect)
	return 1
}

// lua_P_Protect_setter 设置 P.Protect 字段值
// Lua 用法: obj.Protect = value
func lua_P_Protect_setter(L *lua.LState, obj *lua.P, index int) int {
	var Protect = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Protect = Protect
	return 0
}

// lua_P_Handler_getter 获取 P.Handler 字段值
// Lua 用法: local value = obj.Handler
func lua_P_Handler_getter(L *lua.LState, obj *lua.P) int {
	var Handler = obj.Handler
	L.Push(Handler)
	return 1
}

// lua_P_Handler_setter 设置 P.Handler 字段值
// Lua 用法: obj.Handler = value
func lua_P_Handler_setter(L *lua.LState, obj *lua.P, index int) int {
	var Handler = L.Get(index).(*lua.LFunction)
	obj.Handler = Handler
	return 0
}

// registerP 注册 P 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerP(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.P")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToP(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Fn":
				return lua_P_Fn_getter(L, obj)
			case "NRet":
				return lua_P_NRet_getter(L, obj)
			case "Protect":
				return lua_P_Protect_getter(L, obj)
			case "Handler":
				return lua_P_Handler_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToP(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Fn":
				return lua_P_Fn_setter(L, obj, 3)
			case "NRet":
				return lua_P_NRet_setter(L, obj, 3)
			case "Protect":
				return lua_P_Protect_setter(L, obj, 3)
			case "Handler":
				return lua_P_Handler_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *lua.P { return new(lua.P) }
	convertFunc := PToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("P"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("P", tb)
}

// ============================================================
//
// # ResumeState - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.ResumeState
// Lua 类型: ResumeState
// Metatable 名称: lua.ResumeState
// LuaValueToResumeState 将 Lua 值转换为 Go *lua.ResumeState 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.ResumeState: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToResumeState(L *lua.LState, lv lua.LValue) *lua.ResumeState {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.ResumeState)
	if !ok {
		L.ArgError(1, "is not '*lua.ResumeState'")
		return nil
	}
	return obj
}

// ResumeStateToLuaValue 将 Go *lua.ResumeState 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ResumeStateToLuaValue(L *lua.LState, obj *lua.ResumeState) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.ResumeState")
} // registerResumeState 注册 ResumeState 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerResumeState(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.ResumeState")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToResumeState(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToResumeState(L, L.Get(1))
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
	creatorFunc := func() *lua.ResumeState { return new(lua.ResumeState) }
	convertFunc := ResumeStateToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ResumeState"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ResumeState", tb)
}

// ============================================================
//
// # Upvalue - Lua 类型绑定
//
// ============================================================

// Go 类型: *lua.Upvalue
// Lua 类型: Upvalue
// Metatable 名称: lua.Upvalue
// LuaValueToUpvalue 将 Lua 值转换为 Go *lua.Upvalue 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *lua.Upvalue: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToUpvalue(L *lua.LState, lv lua.LValue) *lua.Upvalue {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*lua.Upvalue)
	if !ok {
		L.ArgError(1, "is not '*lua.Upvalue'")
		return nil
	}
	return obj
}

// UpvalueToLuaValue 将 Go *lua.Upvalue 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UpvalueToLuaValue(L *lua.LState, obj *lua.Upvalue) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "lua.Upvalue")
}

func lua_Upvalue_Value(L *lua.LState) int {
	if obj := LuaValueToUpvalue(L, L.Get(1)); obj != nil {

		result1 := obj.Value()

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Value'")
	return 0
}

func lua_Upvalue_SetValue(L *lua.LState) int {
	if obj := LuaValueToUpvalue(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)

		obj.SetValue(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetValue'")
	return 0
}

func lua_Upvalue_Close(L *lua.LState) int {
	if obj := LuaValueToUpvalue(L, L.Get(1)); obj != nil {

		obj.Close()

		return 0
	}
	L.ArgError(1, "does not 'Close'")
	return 0
}

func lua_Upvalue_IsClosed(L *lua.LState) int {
	if obj := LuaValueToUpvalue(L, L.Get(1)); obj != nil {

		result1 := obj.IsClosed()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsClosed'")
	return 0
}

// registerUpvalue 注册 Upvalue 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerUpvalue(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("lua.Upvalue")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToUpvalue(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Value":
				L.Push(L.NewFunction(lua_Upvalue_Value))
				return 1
			case "SetValue":
				L.Push(L.NewFunction(lua_Upvalue_SetValue))
				return 1
			case "Close":
				L.Push(L.NewFunction(lua_Upvalue_Close))
				return 1
			case "IsClosed":
				L.Push(L.NewFunction(lua_Upvalue_IsClosed))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToUpvalue(L, L.Get(1))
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
	creatorFunc := func() *lua.Upvalue { return new(lua.Upvalue) }
	convertFunc := UpvalueToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Upvalue"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Upvalue", tb)
}

func lua_Compile(L *lua.LState) int {
	var arg1 = []ast.Stmt{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv = converter.LuaValueToGoAny(L, tb.RawGetInt(i)).(ast.Stmt)
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := lua.Compile(arg1, arg2)

	var lresult1 = FunctionProtoToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_LVAsBool(L *lua.LState) int {
	var arg1 = L.Get(1)

	result1 := lua.LVAsBool(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_LVAsNumber(L *lua.LState) int {
	var arg1 = L.Get(1)

	result1 := lua.LVAsNumber(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_LVAsString(L *lua.LState) int {
	var arg1 = L.Get(1)

	result1 := lua.LVAsString(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_LVCanConvToString(L *lua.LState) int {
	var arg1 = L.Get(1)

	result1 := lua.LVCanConvToString(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_LVIsFalse(L *lua.LState) int {
	var arg1 = L.Get(1)

	result1 := lua.LVIsFalse(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_NewState(L *lua.LState) int {
	var arg1 = []lua.Options{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv lua.Options
		if value := LuaValueToOptions(L, L.Get(i)); value != nil {
			gv = *value
		}
		arg1 = append(arg1, gv)
	}

	result1 := lua.NewState(arg1...)

	var lresult1 = LStateToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenBase(L *lua.LState) int {
	var arg1 *lua.LState
	if value := LuaValueToLState(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := lua.OpenBase(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenChannel(L *lua.LState) int {
	var arg1 *lua.LState
	if value := LuaValueToLState(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := lua.OpenChannel(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenCoroutine(L *lua.LState) int {
	var arg1 *lua.LState
	if value := LuaValueToLState(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := lua.OpenCoroutine(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenDebug(L *lua.LState) int {
	var arg1 *lua.LState
	if value := LuaValueToLState(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := lua.OpenDebug(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenIo(L *lua.LState) int {
	var arg1 *lua.LState
	if value := LuaValueToLState(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := lua.OpenIo(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenMath(L *lua.LState) int {
	var arg1 *lua.LState
	if value := LuaValueToLState(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := lua.OpenMath(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenOs(L *lua.LState) int {
	var arg1 *lua.LState
	if value := LuaValueToLState(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := lua.OpenOs(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenPackage(L *lua.LState) int {
	var arg1 *lua.LState
	if value := LuaValueToLState(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := lua.OpenPackage(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenString(L *lua.LState) int {
	var arg1 *lua.LState
	if value := LuaValueToLState(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := lua.OpenString(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenTable(L *lua.LState) int {
	var arg1 *lua.LState
	if value := LuaValueToLState(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1 := lua.OpenTable(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_UpvalueIndex(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))

	result1 := lua.UpvalueIndex(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

// lua_CallStackSize_getter 获取 CallStackSize 字段值
// Lua 用法: local value = obj.CallStackSize
func lua_CallStackSize_getter(L *lua.LState) int {
	var CallStackSize = lua.LNumber(lua.CallStackSize)
	L.Push(CallStackSize)
	return 1
}

// lua_CallStackSize_setter 设置 CallStackSize 字段值
// Lua 用法: obj.CallStackSize = value
func lua_CallStackSize_setter(L *lua.LState, index int) int {
	var CallStackSize = (int)(lua.LVAsNumber(L.Get(index)))
	lua.CallStackSize = CallStackSize
	return 0
}

// lua_CompatVarArg_getter 获取 CompatVarArg 字段值
// Lua 用法: local value = obj.CompatVarArg
func lua_CompatVarArg_getter(L *lua.LState) int {
	var CompatVarArg = lua.LBool(lua.CompatVarArg)
	L.Push(CompatVarArg)
	return 1
}

// lua_CompatVarArg_setter 设置 CompatVarArg 字段值
// Lua 用法: obj.CompatVarArg = value
func lua_CompatVarArg_setter(L *lua.LState, index int) int {
	var CompatVarArg = (bool)(lua.LVAsBool(L.Get(index)))
	lua.CompatVarArg = CompatVarArg
	return 0
}

// lua_FieldsPerFlush_getter 获取 FieldsPerFlush 字段值
// Lua 用法: local value = obj.FieldsPerFlush
func lua_FieldsPerFlush_getter(L *lua.LState) int {
	var FieldsPerFlush = lua.LNumber(lua.FieldsPerFlush)
	L.Push(FieldsPerFlush)
	return 1
}

// lua_FieldsPerFlush_setter 设置 FieldsPerFlush 字段值
// Lua 用法: obj.FieldsPerFlush = value
func lua_FieldsPerFlush_setter(L *lua.LState, index int) int {
	var FieldsPerFlush = (int)(lua.LVAsNumber(L.Get(index)))
	lua.FieldsPerFlush = FieldsPerFlush
	return 0
}

// lua_LFalse_getter 获取 LFalse 字段值
// Lua 用法: local value = obj.LFalse
func lua_LFalse_getter(L *lua.LState) int {
	var LFalse = lua.LFalse
	L.Push(LFalse)
	return 1
}

// lua_LFalse_setter 设置 LFalse 字段值
// Lua 用法: obj.LFalse = value
func lua_LFalse_setter(L *lua.LState, index int) int {
	var LFalse = (lua.LBool)(lua.LVAsBool(L.Get(index)))
	lua.LFalse = LFalse
	return 0
}

// lua_LNil_getter 获取 LNil 字段值
// Lua 用法: local value = obj.LNil
func lua_LNil_getter(L *lua.LState) int {
	var LNil = lua.LNil
	L.Push(LNil)
	return 1
}

// lua_LNil_setter 设置 LNil 字段值
// Lua 用法: obj.LNil = value
func lua_LNil_setter(L *lua.LState, index int) int {
	var LNil = L.Get(index)
	lua.LNil = LNil
	return 0
}

// lua_LTrue_getter 获取 LTrue 字段值
// Lua 用法: local value = obj.LTrue
func lua_LTrue_getter(L *lua.LState) int {
	var LTrue = lua.LTrue
	L.Push(LTrue)
	return 1
}

// lua_LTrue_setter 设置 LTrue 字段值
// Lua 用法: obj.LTrue = value
func lua_LTrue_setter(L *lua.LState, index int) int {
	var LTrue = (lua.LBool)(lua.LVAsBool(L.Get(index)))
	lua.LTrue = LTrue
	return 0
}

// lua_LuaDirSep_getter 获取 LuaDirSep 字段值
// Lua 用法: local value = obj.LuaDirSep
func lua_LuaDirSep_getter(L *lua.LState) int {
	var LuaDirSep = lua.LString(lua.LuaDirSep)
	L.Push(LuaDirSep)
	return 1
}

// lua_LuaDirSep_setter 设置 LuaDirSep 字段值
// Lua 用法: obj.LuaDirSep = value
func lua_LuaDirSep_setter(L *lua.LState, index int) int {
	var LuaDirSep = (string)(lua.LVAsString(L.Get(index)))
	lua.LuaDirSep = LuaDirSep
	return 0
}

// lua_LuaExecDir_getter 获取 LuaExecDir 字段值
// Lua 用法: local value = obj.LuaExecDir
func lua_LuaExecDir_getter(L *lua.LState) int {
	var LuaExecDir = lua.LString(lua.LuaExecDir)
	L.Push(LuaExecDir)
	return 1
}

// lua_LuaExecDir_setter 设置 LuaExecDir 字段值
// Lua 用法: obj.LuaExecDir = value
func lua_LuaExecDir_setter(L *lua.LState, index int) int {
	var LuaExecDir = (string)(lua.LVAsString(L.Get(index)))
	lua.LuaExecDir = LuaExecDir
	return 0
}

// lua_LuaIgMark_getter 获取 LuaIgMark 字段值
// Lua 用法: local value = obj.LuaIgMark
func lua_LuaIgMark_getter(L *lua.LState) int {
	var LuaIgMark = lua.LString(lua.LuaIgMark)
	L.Push(LuaIgMark)
	return 1
}

// lua_LuaIgMark_setter 设置 LuaIgMark 字段值
// Lua 用法: obj.LuaIgMark = value
func lua_LuaIgMark_setter(L *lua.LState, index int) int {
	var LuaIgMark = (string)(lua.LVAsString(L.Get(index)))
	lua.LuaIgMark = LuaIgMark
	return 0
}

// lua_LuaLDir_getter 获取 LuaLDir 字段值
// Lua 用法: local value = obj.LuaLDir
func lua_LuaLDir_getter(L *lua.LState) int {
	var LuaLDir = lua.LString(lua.LuaLDir)
	L.Push(LuaLDir)
	return 1
}

// lua_LuaLDir_setter 设置 LuaLDir 字段值
// Lua 用法: obj.LuaLDir = value
func lua_LuaLDir_setter(L *lua.LState, index int) int {
	var LuaLDir = (string)(lua.LVAsString(L.Get(index)))
	lua.LuaLDir = LuaLDir
	return 0
}

// lua_LuaOS_getter 获取 LuaOS 字段值
// Lua 用法: local value = obj.LuaOS
func lua_LuaOS_getter(L *lua.LState) int {
	var LuaOS = lua.LString(lua.LuaOS)
	L.Push(LuaOS)
	return 1
}

// lua_LuaOS_setter 设置 LuaOS 字段值
// Lua 用法: obj.LuaOS = value
func lua_LuaOS_setter(L *lua.LState, index int) int {
	var LuaOS = (string)(lua.LVAsString(L.Get(index)))
	lua.LuaOS = LuaOS
	return 0
}

// lua_LuaPath_getter 获取 LuaPath 字段值
// Lua 用法: local value = obj.LuaPath
func lua_LuaPath_getter(L *lua.LState) int {
	var LuaPath = lua.LString(lua.LuaPath)
	L.Push(LuaPath)
	return 1
}

// lua_LuaPath_setter 设置 LuaPath 字段值
// Lua 用法: obj.LuaPath = value
func lua_LuaPath_setter(L *lua.LState, index int) int {
	var LuaPath = (string)(lua.LVAsString(L.Get(index)))
	lua.LuaPath = LuaPath
	return 0
}

// lua_LuaPathDefault_getter 获取 LuaPathDefault 字段值
// Lua 用法: local value = obj.LuaPathDefault
func lua_LuaPathDefault_getter(L *lua.LState) int {
	var LuaPathDefault = lua.LString(lua.LuaPathDefault)
	L.Push(LuaPathDefault)
	return 1
}

// lua_LuaPathDefault_setter 设置 LuaPathDefault 字段值
// Lua 用法: obj.LuaPathDefault = value
func lua_LuaPathDefault_setter(L *lua.LState, index int) int {
	var LuaPathDefault = (string)(lua.LVAsString(L.Get(index)))
	lua.LuaPathDefault = LuaPathDefault
	return 0
}

// lua_LuaPathMark_getter 获取 LuaPathMark 字段值
// Lua 用法: local value = obj.LuaPathMark
func lua_LuaPathMark_getter(L *lua.LState) int {
	var LuaPathMark = lua.LString(lua.LuaPathMark)
	L.Push(LuaPathMark)
	return 1
}

// lua_LuaPathMark_setter 设置 LuaPathMark 字段值
// Lua 用法: obj.LuaPathMark = value
func lua_LuaPathMark_setter(L *lua.LState, index int) int {
	var LuaPathMark = (string)(lua.LVAsString(L.Get(index)))
	lua.LuaPathMark = LuaPathMark
	return 0
}

// lua_LuaPathSep_getter 获取 LuaPathSep 字段值
// Lua 用法: local value = obj.LuaPathSep
func lua_LuaPathSep_getter(L *lua.LState) int {
	var LuaPathSep = lua.LString(lua.LuaPathSep)
	L.Push(LuaPathSep)
	return 1
}

// lua_LuaPathSep_setter 设置 LuaPathSep 字段值
// Lua 用法: obj.LuaPathSep = value
func lua_LuaPathSep_setter(L *lua.LState, index int) int {
	var LuaPathSep = (string)(lua.LVAsString(L.Get(index)))
	lua.LuaPathSep = LuaPathSep
	return 0
}

// lua_MaxArrayIndex_getter 获取 MaxArrayIndex 字段值
// Lua 用法: local value = obj.MaxArrayIndex
func lua_MaxArrayIndex_getter(L *lua.LState) int {
	var MaxArrayIndex = lua.LNumber(lua.MaxArrayIndex)
	L.Push(MaxArrayIndex)
	return 1
}

// lua_MaxArrayIndex_setter 设置 MaxArrayIndex 字段值
// Lua 用法: obj.MaxArrayIndex = value
func lua_MaxArrayIndex_setter(L *lua.LState, index int) int {
	var MaxArrayIndex = (int)(lua.LVAsNumber(L.Get(index)))
	lua.MaxArrayIndex = MaxArrayIndex
	return 0
}

// lua_MaxTableGetLoop_getter 获取 MaxTableGetLoop 字段值
// Lua 用法: local value = obj.MaxTableGetLoop
func lua_MaxTableGetLoop_getter(L *lua.LState) int {
	var MaxTableGetLoop = lua.LNumber(lua.MaxTableGetLoop)
	L.Push(MaxTableGetLoop)
	return 1
}

// lua_MaxTableGetLoop_setter 设置 MaxTableGetLoop 字段值
// Lua 用法: obj.MaxTableGetLoop = value
func lua_MaxTableGetLoop_setter(L *lua.LState, index int) int {
	var MaxTableGetLoop = (int)(lua.LVAsNumber(L.Get(index)))
	lua.MaxTableGetLoop = MaxTableGetLoop
	return 0
}

// lua_RegistryGrowStep_getter 获取 RegistryGrowStep 字段值
// Lua 用法: local value = obj.RegistryGrowStep
func lua_RegistryGrowStep_getter(L *lua.LState) int {
	var RegistryGrowStep = lua.LNumber(lua.RegistryGrowStep)
	L.Push(RegistryGrowStep)
	return 1
}

// lua_RegistryGrowStep_setter 设置 RegistryGrowStep 字段值
// Lua 用法: obj.RegistryGrowStep = value
func lua_RegistryGrowStep_setter(L *lua.LState, index int) int {
	var RegistryGrowStep = (int)(lua.LVAsNumber(L.Get(index)))
	lua.RegistryGrowStep = RegistryGrowStep
	return 0
}

// lua_RegistrySize_getter 获取 RegistrySize 字段值
// Lua 用法: local value = obj.RegistrySize
func lua_RegistrySize_getter(L *lua.LState) int {
	var RegistrySize = lua.LNumber(lua.RegistrySize)
	L.Push(RegistrySize)
	return 1
}

// lua_RegistrySize_setter 设置 RegistrySize 字段值
// Lua 用法: obj.RegistrySize = value
func lua_RegistrySize_setter(L *lua.LState, index int) int {
	var RegistrySize = (int)(lua.LVAsNumber(L.Get(index)))
	lua.RegistrySize = RegistrySize
	return 0
}

// lua_ApiErrorError_getter 获取常量 ApiErrorError 的值
// Lua 用法: local value = mypkg.ApiErrorError
// 注意: 常量只读，无 setter
func lua_ApiErrorError_getter(L *lua.LState) int {
	var ApiErrorError = lua.LNumber(lua.ApiErrorError)
	L.Push(ApiErrorError)
	return 1
}

// lua_ApiErrorFile_getter 获取常量 ApiErrorFile 的值
// Lua 用法: local value = mypkg.ApiErrorFile
// 注意: 常量只读，无 setter
func lua_ApiErrorFile_getter(L *lua.LState) int {
	var ApiErrorFile = lua.LNumber(lua.ApiErrorFile)
	L.Push(ApiErrorFile)
	return 1
}

// lua_ApiErrorPanic_getter 获取常量 ApiErrorPanic 的值
// Lua 用法: local value = mypkg.ApiErrorPanic
// 注意: 常量只读，无 setter
func lua_ApiErrorPanic_getter(L *lua.LState) int {
	var ApiErrorPanic = lua.LNumber(lua.ApiErrorPanic)
	L.Push(ApiErrorPanic)
	return 1
}

// lua_ApiErrorRun_getter 获取常量 ApiErrorRun 的值
// Lua 用法: local value = mypkg.ApiErrorRun
// 注意: 常量只读，无 setter
func lua_ApiErrorRun_getter(L *lua.LState) int {
	var ApiErrorRun = lua.LNumber(lua.ApiErrorRun)
	L.Push(ApiErrorRun)
	return 1
}

// lua_ApiErrorSyntax_getter 获取常量 ApiErrorSyntax 的值
// Lua 用法: local value = mypkg.ApiErrorSyntax
// 注意: 常量只读，无 setter
func lua_ApiErrorSyntax_getter(L *lua.LState) int {
	var ApiErrorSyntax = lua.LNumber(lua.ApiErrorSyntax)
	L.Push(ApiErrorSyntax)
	return 1
}

// lua_BaseLibName_getter 获取常量 BaseLibName 的值
// Lua 用法: local value = mypkg.BaseLibName
// 注意: 常量只读，无 setter
func lua_BaseLibName_getter(L *lua.LState) int {
	var BaseLibName = lua.LString(lua.BaseLibName)
	L.Push(BaseLibName)
	return 1
}

// lua_ChannelLibName_getter 获取常量 ChannelLibName 的值
// Lua 用法: local value = mypkg.ChannelLibName
// 注意: 常量只读，无 setter
func lua_ChannelLibName_getter(L *lua.LState) int {
	var ChannelLibName = lua.LString(lua.ChannelLibName)
	L.Push(ChannelLibName)
	return 1
}

// lua_CoroutineLibName_getter 获取常量 CoroutineLibName 的值
// Lua 用法: local value = mypkg.CoroutineLibName
// 注意: 常量只读，无 setter
func lua_CoroutineLibName_getter(L *lua.LState) int {
	var CoroutineLibName = lua.LString(lua.CoroutineLibName)
	L.Push(CoroutineLibName)
	return 1
}

// lua_DebugLibName_getter 获取常量 DebugLibName 的值
// Lua 用法: local value = mypkg.DebugLibName
// 注意: 常量只读，无 setter
func lua_DebugLibName_getter(L *lua.LState) int {
	var DebugLibName = lua.LString(lua.DebugLibName)
	L.Push(DebugLibName)
	return 1
}

// lua_EnvironIndex_getter 获取常量 EnvironIndex 的值
// Lua 用法: local value = mypkg.EnvironIndex
// 注意: 常量只读，无 setter
func lua_EnvironIndex_getter(L *lua.LState) int {
	var EnvironIndex = lua.LNumber(lua.EnvironIndex)
	L.Push(EnvironIndex)
	return 1
}

// lua_FramesPerSegment_getter 获取常量 FramesPerSegment 的值
// Lua 用法: local value = mypkg.FramesPerSegment
// 注意: 常量只读，无 setter
func lua_FramesPerSegment_getter(L *lua.LState) int {
	var FramesPerSegment = lua.LNumber(lua.FramesPerSegment)
	L.Push(FramesPerSegment)
	return 1
}

// lua_GlobalsIndex_getter 获取常量 GlobalsIndex 的值
// Lua 用法: local value = mypkg.GlobalsIndex
// 注意: 常量只读，无 setter
func lua_GlobalsIndex_getter(L *lua.LState) int {
	var GlobalsIndex = lua.LNumber(lua.GlobalsIndex)
	L.Push(GlobalsIndex)
	return 1
}

// lua_IoLibName_getter 获取常量 IoLibName 的值
// Lua 用法: local value = mypkg.IoLibName
// 注意: 常量只读，无 setter
func lua_IoLibName_getter(L *lua.LState) int {
	var IoLibName = lua.LString(lua.IoLibName)
	L.Push(IoLibName)
	return 1
}

// lua_LNumberBit_getter 获取常量 LNumberBit 的值
// Lua 用法: local value = mypkg.LNumberBit
// 注意: 常量只读，无 setter
func lua_LNumberBit_getter(L *lua.LState) int {
	var LNumberBit = lua.LNumber(lua.LNumberBit)
	L.Push(LNumberBit)
	return 1
}

// lua_LNumberScanFormat_getter 获取常量 LNumberScanFormat 的值
// Lua 用法: local value = mypkg.LNumberScanFormat
// 注意: 常量只读，无 setter
func lua_LNumberScanFormat_getter(L *lua.LState) int {
	var LNumberScanFormat = lua.LString(lua.LNumberScanFormat)
	L.Push(LNumberScanFormat)
	return 1
}

// lua_LTBool_getter 获取常量 LTBool 的值
// Lua 用法: local value = mypkg.LTBool
// 注意: 常量只读，无 setter
func lua_LTBool_getter(L *lua.LState) int {
	var LTBool = lua.LNumber(lua.LTBool)
	L.Push(LTBool)
	return 1
}

// lua_LTChannel_getter 获取常量 LTChannel 的值
// Lua 用法: local value = mypkg.LTChannel
// 注意: 常量只读，无 setter
func lua_LTChannel_getter(L *lua.LState) int {
	var LTChannel = lua.LNumber(lua.LTChannel)
	L.Push(LTChannel)
	return 1
}

// lua_LTFunction_getter 获取常量 LTFunction 的值
// Lua 用法: local value = mypkg.LTFunction
// 注意: 常量只读，无 setter
func lua_LTFunction_getter(L *lua.LState) int {
	var LTFunction = lua.LNumber(lua.LTFunction)
	L.Push(LTFunction)
	return 1
}

// lua_LTNil_getter 获取常量 LTNil 的值
// Lua 用法: local value = mypkg.LTNil
// 注意: 常量只读，无 setter
func lua_LTNil_getter(L *lua.LState) int {
	var LTNil = lua.LNumber(lua.LTNil)
	L.Push(LTNil)
	return 1
}

// lua_LTNumber_getter 获取常量 LTNumber 的值
// Lua 用法: local value = mypkg.LTNumber
// 注意: 常量只读，无 setter
func lua_LTNumber_getter(L *lua.LState) int {
	var LTNumber = lua.LNumber(lua.LTNumber)
	L.Push(LTNumber)
	return 1
}

// lua_LTString_getter 获取常量 LTString 的值
// Lua 用法: local value = mypkg.LTString
// 注意: 常量只读，无 setter
func lua_LTString_getter(L *lua.LState) int {
	var LTString = lua.LNumber(lua.LTString)
	L.Push(LTString)
	return 1
}

// lua_LTTable_getter 获取常量 LTTable 的值
// Lua 用法: local value = mypkg.LTTable
// 注意: 常量只读，无 setter
func lua_LTTable_getter(L *lua.LState) int {
	var LTTable = lua.LNumber(lua.LTTable)
	L.Push(LTTable)
	return 1
}

// lua_LTThread_getter 获取常量 LTThread 的值
// Lua 用法: local value = mypkg.LTThread
// 注意: 常量只读，无 setter
func lua_LTThread_getter(L *lua.LState) int {
	var LTThread = lua.LNumber(lua.LTThread)
	L.Push(LTThread)
	return 1
}

// lua_LTUserData_getter 获取常量 LTUserData 的值
// Lua 用法: local value = mypkg.LTUserData
// 注意: 常量只读，无 setter
func lua_LTUserData_getter(L *lua.LState) int {
	var LTUserData = lua.LNumber(lua.LTUserData)
	L.Push(LTUserData)
	return 1
}

// lua_LoadLibName_getter 获取常量 LoadLibName 的值
// Lua 用法: local value = mypkg.LoadLibName
// 注意: 常量只读，无 setter
func lua_LoadLibName_getter(L *lua.LState) int {
	var LoadLibName = lua.LString(lua.LoadLibName)
	L.Push(LoadLibName)
	return 1
}

// lua_LuaVersion_getter 获取常量 LuaVersion 的值
// Lua 用法: local value = mypkg.LuaVersion
// 注意: 常量只读，无 setter
func lua_LuaVersion_getter(L *lua.LState) int {
	var LuaVersion = lua.LString(lua.LuaVersion)
	L.Push(LuaVersion)
	return 1
}

// lua_MathLibName_getter 获取常量 MathLibName 的值
// Lua 用法: local value = mypkg.MathLibName
// 注意: 常量只读，无 setter
func lua_MathLibName_getter(L *lua.LState) int {
	var MathLibName = lua.LString(lua.MathLibName)
	L.Push(MathLibName)
	return 1
}

// lua_MultRet_getter 获取常量 MultRet 的值
// Lua 用法: local value = mypkg.MultRet
// 注意: 常量只读，无 setter
func lua_MultRet_getter(L *lua.LState) int {
	var MultRet = lua.LNumber(lua.MultRet)
	L.Push(MultRet)
	return 1
}

// lua_OP_ADD_getter 获取常量 OP_ADD 的值
// Lua 用法: local value = mypkg.OP_ADD
// 注意: 常量只读，无 setter
func lua_OP_ADD_getter(L *lua.LState) int {
	var OP_ADD = lua.LNumber(lua.OP_ADD)
	L.Push(OP_ADD)
	return 1
}

// lua_OP_CALL_getter 获取常量 OP_CALL 的值
// Lua 用法: local value = mypkg.OP_CALL
// 注意: 常量只读，无 setter
func lua_OP_CALL_getter(L *lua.LState) int {
	var OP_CALL = lua.LNumber(lua.OP_CALL)
	L.Push(OP_CALL)
	return 1
}

// lua_OP_CLOSE_getter 获取常量 OP_CLOSE 的值
// Lua 用法: local value = mypkg.OP_CLOSE
// 注意: 常量只读，无 setter
func lua_OP_CLOSE_getter(L *lua.LState) int {
	var OP_CLOSE = lua.LNumber(lua.OP_CLOSE)
	L.Push(OP_CLOSE)
	return 1
}

// lua_OP_CLOSURE_getter 获取常量 OP_CLOSURE 的值
// Lua 用法: local value = mypkg.OP_CLOSURE
// 注意: 常量只读，无 setter
func lua_OP_CLOSURE_getter(L *lua.LState) int {
	var OP_CLOSURE = lua.LNumber(lua.OP_CLOSURE)
	L.Push(OP_CLOSURE)
	return 1
}

// lua_OP_CONCAT_getter 获取常量 OP_CONCAT 的值
// Lua 用法: local value = mypkg.OP_CONCAT
// 注意: 常量只读，无 setter
func lua_OP_CONCAT_getter(L *lua.LState) int {
	var OP_CONCAT = lua.LNumber(lua.OP_CONCAT)
	L.Push(OP_CONCAT)
	return 1
}

// lua_OP_DIV_getter 获取常量 OP_DIV 的值
// Lua 用法: local value = mypkg.OP_DIV
// 注意: 常量只读，无 setter
func lua_OP_DIV_getter(L *lua.LState) int {
	var OP_DIV = lua.LNumber(lua.OP_DIV)
	L.Push(OP_DIV)
	return 1
}

// lua_OP_EQ_getter 获取常量 OP_EQ 的值
// Lua 用法: local value = mypkg.OP_EQ
// 注意: 常量只读，无 setter
func lua_OP_EQ_getter(L *lua.LState) int {
	var OP_EQ = lua.LNumber(lua.OP_EQ)
	L.Push(OP_EQ)
	return 1
}

// lua_OP_FORLOOP_getter 获取常量 OP_FORLOOP 的值
// Lua 用法: local value = mypkg.OP_FORLOOP
// 注意: 常量只读，无 setter
func lua_OP_FORLOOP_getter(L *lua.LState) int {
	var OP_FORLOOP = lua.LNumber(lua.OP_FORLOOP)
	L.Push(OP_FORLOOP)
	return 1
}

// lua_OP_FORPREP_getter 获取常量 OP_FORPREP 的值
// Lua 用法: local value = mypkg.OP_FORPREP
// 注意: 常量只读，无 setter
func lua_OP_FORPREP_getter(L *lua.LState) int {
	var OP_FORPREP = lua.LNumber(lua.OP_FORPREP)
	L.Push(OP_FORPREP)
	return 1
}

// lua_OP_GETGLOBAL_getter 获取常量 OP_GETGLOBAL 的值
// Lua 用法: local value = mypkg.OP_GETGLOBAL
// 注意: 常量只读，无 setter
func lua_OP_GETGLOBAL_getter(L *lua.LState) int {
	var OP_GETGLOBAL = lua.LNumber(lua.OP_GETGLOBAL)
	L.Push(OP_GETGLOBAL)
	return 1
}

// lua_OP_GETTABLE_getter 获取常量 OP_GETTABLE 的值
// Lua 用法: local value = mypkg.OP_GETTABLE
// 注意: 常量只读，无 setter
func lua_OP_GETTABLE_getter(L *lua.LState) int {
	var OP_GETTABLE = lua.LNumber(lua.OP_GETTABLE)
	L.Push(OP_GETTABLE)
	return 1
}

// lua_OP_GETTABLEKS_getter 获取常量 OP_GETTABLEKS 的值
// Lua 用法: local value = mypkg.OP_GETTABLEKS
// 注意: 常量只读，无 setter
func lua_OP_GETTABLEKS_getter(L *lua.LState) int {
	var OP_GETTABLEKS = lua.LNumber(lua.OP_GETTABLEKS)
	L.Push(OP_GETTABLEKS)
	return 1
}

// lua_OP_GETUPVAL_getter 获取常量 OP_GETUPVAL 的值
// Lua 用法: local value = mypkg.OP_GETUPVAL
// 注意: 常量只读，无 setter
func lua_OP_GETUPVAL_getter(L *lua.LState) int {
	var OP_GETUPVAL = lua.LNumber(lua.OP_GETUPVAL)
	L.Push(OP_GETUPVAL)
	return 1
}

// lua_OP_JMP_getter 获取常量 OP_JMP 的值
// Lua 用法: local value = mypkg.OP_JMP
// 注意: 常量只读，无 setter
func lua_OP_JMP_getter(L *lua.LState) int {
	var OP_JMP = lua.LNumber(lua.OP_JMP)
	L.Push(OP_JMP)
	return 1
}

// lua_OP_LE_getter 获取常量 OP_LE 的值
// Lua 用法: local value = mypkg.OP_LE
// 注意: 常量只读，无 setter
func lua_OP_LE_getter(L *lua.LState) int {
	var OP_LE = lua.LNumber(lua.OP_LE)
	L.Push(OP_LE)
	return 1
}

// lua_OP_LEN_getter 获取常量 OP_LEN 的值
// Lua 用法: local value = mypkg.OP_LEN
// 注意: 常量只读，无 setter
func lua_OP_LEN_getter(L *lua.LState) int {
	var OP_LEN = lua.LNumber(lua.OP_LEN)
	L.Push(OP_LEN)
	return 1
}

// lua_OP_LOADBOOL_getter 获取常量 OP_LOADBOOL 的值
// Lua 用法: local value = mypkg.OP_LOADBOOL
// 注意: 常量只读，无 setter
func lua_OP_LOADBOOL_getter(L *lua.LState) int {
	var OP_LOADBOOL = lua.LNumber(lua.OP_LOADBOOL)
	L.Push(OP_LOADBOOL)
	return 1
}

// lua_OP_LOADK_getter 获取常量 OP_LOADK 的值
// Lua 用法: local value = mypkg.OP_LOADK
// 注意: 常量只读，无 setter
func lua_OP_LOADK_getter(L *lua.LState) int {
	var OP_LOADK = lua.LNumber(lua.OP_LOADK)
	L.Push(OP_LOADK)
	return 1
}

// lua_OP_LOADNIL_getter 获取常量 OP_LOADNIL 的值
// Lua 用法: local value = mypkg.OP_LOADNIL
// 注意: 常量只读，无 setter
func lua_OP_LOADNIL_getter(L *lua.LState) int {
	var OP_LOADNIL = lua.LNumber(lua.OP_LOADNIL)
	L.Push(OP_LOADNIL)
	return 1
}

// lua_OP_LT_getter 获取常量 OP_LT 的值
// Lua 用法: local value = mypkg.OP_LT
// 注意: 常量只读，无 setter
func lua_OP_LT_getter(L *lua.LState) int {
	var OP_LT = lua.LNumber(lua.OP_LT)
	L.Push(OP_LT)
	return 1
}

// lua_OP_MOD_getter 获取常量 OP_MOD 的值
// Lua 用法: local value = mypkg.OP_MOD
// 注意: 常量只读，无 setter
func lua_OP_MOD_getter(L *lua.LState) int {
	var OP_MOD = lua.LNumber(lua.OP_MOD)
	L.Push(OP_MOD)
	return 1
}

// lua_OP_MOVE_getter 获取常量 OP_MOVE 的值
// Lua 用法: local value = mypkg.OP_MOVE
// 注意: 常量只读，无 setter
func lua_OP_MOVE_getter(L *lua.LState) int {
	var OP_MOVE = lua.LNumber(lua.OP_MOVE)
	L.Push(OP_MOVE)
	return 1
}

// lua_OP_MOVEN_getter 获取常量 OP_MOVEN 的值
// Lua 用法: local value = mypkg.OP_MOVEN
// 注意: 常量只读，无 setter
func lua_OP_MOVEN_getter(L *lua.LState) int {
	var OP_MOVEN = lua.LNumber(lua.OP_MOVEN)
	L.Push(OP_MOVEN)
	return 1
}

// lua_OP_MUL_getter 获取常量 OP_MUL 的值
// Lua 用法: local value = mypkg.OP_MUL
// 注意: 常量只读，无 setter
func lua_OP_MUL_getter(L *lua.LState) int {
	var OP_MUL = lua.LNumber(lua.OP_MUL)
	L.Push(OP_MUL)
	return 1
}

// lua_OP_NEWTABLE_getter 获取常量 OP_NEWTABLE 的值
// Lua 用法: local value = mypkg.OP_NEWTABLE
// 注意: 常量只读，无 setter
func lua_OP_NEWTABLE_getter(L *lua.LState) int {
	var OP_NEWTABLE = lua.LNumber(lua.OP_NEWTABLE)
	L.Push(OP_NEWTABLE)
	return 1
}

// lua_OP_NOP_getter 获取常量 OP_NOP 的值
// Lua 用法: local value = mypkg.OP_NOP
// 注意: 常量只读，无 setter
func lua_OP_NOP_getter(L *lua.LState) int {
	var OP_NOP = lua.LNumber(lua.OP_NOP)
	L.Push(OP_NOP)
	return 1
}

// lua_OP_NOT_getter 获取常量 OP_NOT 的值
// Lua 用法: local value = mypkg.OP_NOT
// 注意: 常量只读，无 setter
func lua_OP_NOT_getter(L *lua.LState) int {
	var OP_NOT = lua.LNumber(lua.OP_NOT)
	L.Push(OP_NOT)
	return 1
}

// lua_OP_POW_getter 获取常量 OP_POW 的值
// Lua 用法: local value = mypkg.OP_POW
// 注意: 常量只读，无 setter
func lua_OP_POW_getter(L *lua.LState) int {
	var OP_POW = lua.LNumber(lua.OP_POW)
	L.Push(OP_POW)
	return 1
}

// lua_OP_RETURN_getter 获取常量 OP_RETURN 的值
// Lua 用法: local value = mypkg.OP_RETURN
// 注意: 常量只读，无 setter
func lua_OP_RETURN_getter(L *lua.LState) int {
	var OP_RETURN = lua.LNumber(lua.OP_RETURN)
	L.Push(OP_RETURN)
	return 1
}

// lua_OP_SELF_getter 获取常量 OP_SELF 的值
// Lua 用法: local value = mypkg.OP_SELF
// 注意: 常量只读，无 setter
func lua_OP_SELF_getter(L *lua.LState) int {
	var OP_SELF = lua.LNumber(lua.OP_SELF)
	L.Push(OP_SELF)
	return 1
}

// lua_OP_SETGLOBAL_getter 获取常量 OP_SETGLOBAL 的值
// Lua 用法: local value = mypkg.OP_SETGLOBAL
// 注意: 常量只读，无 setter
func lua_OP_SETGLOBAL_getter(L *lua.LState) int {
	var OP_SETGLOBAL = lua.LNumber(lua.OP_SETGLOBAL)
	L.Push(OP_SETGLOBAL)
	return 1
}

// lua_OP_SETLIST_getter 获取常量 OP_SETLIST 的值
// Lua 用法: local value = mypkg.OP_SETLIST
// 注意: 常量只读，无 setter
func lua_OP_SETLIST_getter(L *lua.LState) int {
	var OP_SETLIST = lua.LNumber(lua.OP_SETLIST)
	L.Push(OP_SETLIST)
	return 1
}

// lua_OP_SETTABLE_getter 获取常量 OP_SETTABLE 的值
// Lua 用法: local value = mypkg.OP_SETTABLE
// 注意: 常量只读，无 setter
func lua_OP_SETTABLE_getter(L *lua.LState) int {
	var OP_SETTABLE = lua.LNumber(lua.OP_SETTABLE)
	L.Push(OP_SETTABLE)
	return 1
}

// lua_OP_SETTABLEKS_getter 获取常量 OP_SETTABLEKS 的值
// Lua 用法: local value = mypkg.OP_SETTABLEKS
// 注意: 常量只读，无 setter
func lua_OP_SETTABLEKS_getter(L *lua.LState) int {
	var OP_SETTABLEKS = lua.LNumber(lua.OP_SETTABLEKS)
	L.Push(OP_SETTABLEKS)
	return 1
}

// lua_OP_SETUPVAL_getter 获取常量 OP_SETUPVAL 的值
// Lua 用法: local value = mypkg.OP_SETUPVAL
// 注意: 常量只读，无 setter
func lua_OP_SETUPVAL_getter(L *lua.LState) int {
	var OP_SETUPVAL = lua.LNumber(lua.OP_SETUPVAL)
	L.Push(OP_SETUPVAL)
	return 1
}

// lua_OP_SUB_getter 获取常量 OP_SUB 的值
// Lua 用法: local value = mypkg.OP_SUB
// 注意: 常量只读，无 setter
func lua_OP_SUB_getter(L *lua.LState) int {
	var OP_SUB = lua.LNumber(lua.OP_SUB)
	L.Push(OP_SUB)
	return 1
}

// lua_OP_TAILCALL_getter 获取常量 OP_TAILCALL 的值
// Lua 用法: local value = mypkg.OP_TAILCALL
// 注意: 常量只读，无 setter
func lua_OP_TAILCALL_getter(L *lua.LState) int {
	var OP_TAILCALL = lua.LNumber(lua.OP_TAILCALL)
	L.Push(OP_TAILCALL)
	return 1
}

// lua_OP_TEST_getter 获取常量 OP_TEST 的值
// Lua 用法: local value = mypkg.OP_TEST
// 注意: 常量只读，无 setter
func lua_OP_TEST_getter(L *lua.LState) int {
	var OP_TEST = lua.LNumber(lua.OP_TEST)
	L.Push(OP_TEST)
	return 1
}

// lua_OP_TESTSET_getter 获取常量 OP_TESTSET 的值
// Lua 用法: local value = mypkg.OP_TESTSET
// 注意: 常量只读，无 setter
func lua_OP_TESTSET_getter(L *lua.LState) int {
	var OP_TESTSET = lua.LNumber(lua.OP_TESTSET)
	L.Push(OP_TESTSET)
	return 1
}

// lua_OP_TFORLOOP_getter 获取常量 OP_TFORLOOP 的值
// Lua 用法: local value = mypkg.OP_TFORLOOP
// 注意: 常量只读，无 setter
func lua_OP_TFORLOOP_getter(L *lua.LState) int {
	var OP_TFORLOOP = lua.LNumber(lua.OP_TFORLOOP)
	L.Push(OP_TFORLOOP)
	return 1
}

// lua_OP_UNM_getter 获取常量 OP_UNM 的值
// Lua 用法: local value = mypkg.OP_UNM
// 注意: 常量只读，无 setter
func lua_OP_UNM_getter(L *lua.LState) int {
	var OP_UNM = lua.LNumber(lua.OP_UNM)
	L.Push(OP_UNM)
	return 1
}

// lua_OP_VARARG_getter 获取常量 OP_VARARG 的值
// Lua 用法: local value = mypkg.OP_VARARG
// 注意: 常量只读，无 setter
func lua_OP_VARARG_getter(L *lua.LState) int {
	var OP_VARARG = lua.LNumber(lua.OP_VARARG)
	L.Push(OP_VARARG)
	return 1
}

// lua_OsLibName_getter 获取常量 OsLibName 的值
// Lua 用法: local value = mypkg.OsLibName
// 注意: 常量只读，无 setter
func lua_OsLibName_getter(L *lua.LState) int {
	var OsLibName = lua.LString(lua.OsLibName)
	L.Push(OsLibName)
	return 1
}

// lua_PackageAuthors_getter 获取常量 PackageAuthors 的值
// Lua 用法: local value = mypkg.PackageAuthors
// 注意: 常量只读，无 setter
func lua_PackageAuthors_getter(L *lua.LState) int {
	var PackageAuthors = lua.LString(lua.PackageAuthors)
	L.Push(PackageAuthors)
	return 1
}

// lua_PackageCopyRight_getter 获取常量 PackageCopyRight 的值
// Lua 用法: local value = mypkg.PackageCopyRight
// 注意: 常量只读，无 setter
func lua_PackageCopyRight_getter(L *lua.LState) int {
	var PackageCopyRight = lua.LString(lua.PackageCopyRight)
	L.Push(PackageCopyRight)
	return 1
}

// lua_PackageName_getter 获取常量 PackageName 的值
// Lua 用法: local value = mypkg.PackageName
// 注意: 常量只读，无 setter
func lua_PackageName_getter(L *lua.LState) int {
	var PackageName = lua.LString(lua.PackageName)
	L.Push(PackageName)
	return 1
}

// lua_PackageVersion_getter 获取常量 PackageVersion 的值
// Lua 用法: local value = mypkg.PackageVersion
// 注意: 常量只读，无 setter
func lua_PackageVersion_getter(L *lua.LState) int {
	var PackageVersion = lua.LString(lua.PackageVersion)
	L.Push(PackageVersion)
	return 1
}

// lua_RegistryIndex_getter 获取常量 RegistryIndex 的值
// Lua 用法: local value = mypkg.RegistryIndex
// 注意: 常量只读，无 setter
func lua_RegistryIndex_getter(L *lua.LState) int {
	var RegistryIndex = lua.LNumber(lua.RegistryIndex)
	L.Push(RegistryIndex)
	return 1
}

// lua_ResumeError_getter 获取常量 ResumeError 的值
// Lua 用法: local value = mypkg.ResumeError
// 注意: 常量只读，无 setter
func lua_ResumeError_getter(L *lua.LState) int {
	var ResumeError = lua.LNumber(lua.ResumeError)
	L.Push(ResumeError)
	return 1
}

// lua_ResumeOK_getter 获取常量 ResumeOK 的值
// Lua 用法: local value = mypkg.ResumeOK
// 注意: 常量只读，无 setter
func lua_ResumeOK_getter(L *lua.LState) int {
	var ResumeOK = lua.LNumber(lua.ResumeOK)
	L.Push(ResumeOK)
	return 1
}

// lua_ResumeYield_getter 获取常量 ResumeYield 的值
// Lua 用法: local value = mypkg.ResumeYield
// 注意: 常量只读，无 setter
func lua_ResumeYield_getter(L *lua.LState) int {
	var ResumeYield = lua.LNumber(lua.ResumeYield)
	L.Push(ResumeYield)
	return 1
}

// lua_StringLibName_getter 获取常量 StringLibName 的值
// Lua 用法: local value = mypkg.StringLibName
// 注意: 常量只读，无 setter
func lua_StringLibName_getter(L *lua.LState) int {
	var StringLibName = lua.LString(lua.StringLibName)
	L.Push(StringLibName)
	return 1
}

// lua_TabLibName_getter 获取常量 TabLibName 的值
// Lua 用法: local value = mypkg.TabLibName
// 注意: 常量只读，无 setter
func lua_TabLibName_getter(L *lua.LState) int {
	var TabLibName = lua.LString(lua.TabLibName)
	L.Push(TabLibName)
	return 1
}

// lua_VarArgHasArg_getter 获取常量 VarArgHasArg 的值
// Lua 用法: local value = mypkg.VarArgHasArg
// 注意: 常量只读，无 setter
func lua_VarArgHasArg_getter(L *lua.LState) int {
	var VarArgHasArg = lua.LNumber(lua.VarArgHasArg)
	L.Push(VarArgHasArg)
	return 1
}

// lua_VarArgIsVarArg_getter 获取常量 VarArgIsVarArg 的值
// Lua 用法: local value = mypkg.VarArgIsVarArg
// 注意: 常量只读，无 setter
func lua_VarArgIsVarArg_getter(L *lua.LState) int {
	var VarArgIsVarArg = lua.LNumber(lua.VarArgIsVarArg)
	L.Push(VarArgIsVarArg)
	return 1
}

// lua_VarArgNeedsArg_getter 获取常量 VarArgNeedsArg 的值
// Lua 用法: local value = mypkg.VarArgNeedsArg
// 注意: 常量只读，无 setter
func lua_VarArgNeedsArg_getter(L *lua.LState) int {
	var VarArgNeedsArg = lua.LNumber(lua.VarArgNeedsArg)
	L.Push(VarArgNeedsArg)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("lua") 时执行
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
			case "CallStackSize":
				return lua_CallStackSize_getter(L)
			case "CompatVarArg":
				return lua_CompatVarArg_getter(L)
			case "FieldsPerFlush":
				return lua_FieldsPerFlush_getter(L)
			case "LFalse":
				return lua_LFalse_getter(L)
			case "LNil":
				return lua_LNil_getter(L)
			case "LTrue":
				return lua_LTrue_getter(L)
			case "LuaDirSep":
				return lua_LuaDirSep_getter(L)
			case "LuaExecDir":
				return lua_LuaExecDir_getter(L)
			case "LuaIgMark":
				return lua_LuaIgMark_getter(L)
			case "LuaLDir":
				return lua_LuaLDir_getter(L)
			case "LuaOS":
				return lua_LuaOS_getter(L)
			case "LuaPath":
				return lua_LuaPath_getter(L)
			case "LuaPathDefault":
				return lua_LuaPathDefault_getter(L)
			case "LuaPathMark":
				return lua_LuaPathMark_getter(L)
			case "LuaPathSep":
				return lua_LuaPathSep_getter(L)
			case "MaxArrayIndex":
				return lua_MaxArrayIndex_getter(L)
			case "MaxTableGetLoop":
				return lua_MaxTableGetLoop_getter(L)
			case "RegistryGrowStep":
				return lua_RegistryGrowStep_getter(L)
			case "RegistrySize":
				return lua_RegistrySize_getter(L)
			case "ApiErrorError":
				return lua_ApiErrorError_getter(L)
			case "ApiErrorFile":
				return lua_ApiErrorFile_getter(L)
			case "ApiErrorPanic":
				return lua_ApiErrorPanic_getter(L)
			case "ApiErrorRun":
				return lua_ApiErrorRun_getter(L)
			case "ApiErrorSyntax":
				return lua_ApiErrorSyntax_getter(L)
			case "BaseLibName":
				return lua_BaseLibName_getter(L)
			case "ChannelLibName":
				return lua_ChannelLibName_getter(L)
			case "CoroutineLibName":
				return lua_CoroutineLibName_getter(L)
			case "DebugLibName":
				return lua_DebugLibName_getter(L)
			case "EnvironIndex":
				return lua_EnvironIndex_getter(L)
			case "FramesPerSegment":
				return lua_FramesPerSegment_getter(L)
			case "GlobalsIndex":
				return lua_GlobalsIndex_getter(L)
			case "IoLibName":
				return lua_IoLibName_getter(L)
			case "LNumberBit":
				return lua_LNumberBit_getter(L)
			case "LNumberScanFormat":
				return lua_LNumberScanFormat_getter(L)
			case "LTBool":
				return lua_LTBool_getter(L)
			case "LTChannel":
				return lua_LTChannel_getter(L)
			case "LTFunction":
				return lua_LTFunction_getter(L)
			case "LTNil":
				return lua_LTNil_getter(L)
			case "LTNumber":
				return lua_LTNumber_getter(L)
			case "LTString":
				return lua_LTString_getter(L)
			case "LTTable":
				return lua_LTTable_getter(L)
			case "LTThread":
				return lua_LTThread_getter(L)
			case "LTUserData":
				return lua_LTUserData_getter(L)
			case "LoadLibName":
				return lua_LoadLibName_getter(L)
			case "LuaVersion":
				return lua_LuaVersion_getter(L)
			case "MathLibName":
				return lua_MathLibName_getter(L)
			case "MultRet":
				return lua_MultRet_getter(L)
			case "OP_ADD":
				return lua_OP_ADD_getter(L)
			case "OP_CALL":
				return lua_OP_CALL_getter(L)
			case "OP_CLOSE":
				return lua_OP_CLOSE_getter(L)
			case "OP_CLOSURE":
				return lua_OP_CLOSURE_getter(L)
			case "OP_CONCAT":
				return lua_OP_CONCAT_getter(L)
			case "OP_DIV":
				return lua_OP_DIV_getter(L)
			case "OP_EQ":
				return lua_OP_EQ_getter(L)
			case "OP_FORLOOP":
				return lua_OP_FORLOOP_getter(L)
			case "OP_FORPREP":
				return lua_OP_FORPREP_getter(L)
			case "OP_GETGLOBAL":
				return lua_OP_GETGLOBAL_getter(L)
			case "OP_GETTABLE":
				return lua_OP_GETTABLE_getter(L)
			case "OP_GETTABLEKS":
				return lua_OP_GETTABLEKS_getter(L)
			case "OP_GETUPVAL":
				return lua_OP_GETUPVAL_getter(L)
			case "OP_JMP":
				return lua_OP_JMP_getter(L)
			case "OP_LE":
				return lua_OP_LE_getter(L)
			case "OP_LEN":
				return lua_OP_LEN_getter(L)
			case "OP_LOADBOOL":
				return lua_OP_LOADBOOL_getter(L)
			case "OP_LOADK":
				return lua_OP_LOADK_getter(L)
			case "OP_LOADNIL":
				return lua_OP_LOADNIL_getter(L)
			case "OP_LT":
				return lua_OP_LT_getter(L)
			case "OP_MOD":
				return lua_OP_MOD_getter(L)
			case "OP_MOVE":
				return lua_OP_MOVE_getter(L)
			case "OP_MOVEN":
				return lua_OP_MOVEN_getter(L)
			case "OP_MUL":
				return lua_OP_MUL_getter(L)
			case "OP_NEWTABLE":
				return lua_OP_NEWTABLE_getter(L)
			case "OP_NOP":
				return lua_OP_NOP_getter(L)
			case "OP_NOT":
				return lua_OP_NOT_getter(L)
			case "OP_POW":
				return lua_OP_POW_getter(L)
			case "OP_RETURN":
				return lua_OP_RETURN_getter(L)
			case "OP_SELF":
				return lua_OP_SELF_getter(L)
			case "OP_SETGLOBAL":
				return lua_OP_SETGLOBAL_getter(L)
			case "OP_SETLIST":
				return lua_OP_SETLIST_getter(L)
			case "OP_SETTABLE":
				return lua_OP_SETTABLE_getter(L)
			case "OP_SETTABLEKS":
				return lua_OP_SETTABLEKS_getter(L)
			case "OP_SETUPVAL":
				return lua_OP_SETUPVAL_getter(L)
			case "OP_SUB":
				return lua_OP_SUB_getter(L)
			case "OP_TAILCALL":
				return lua_OP_TAILCALL_getter(L)
			case "OP_TEST":
				return lua_OP_TEST_getter(L)
			case "OP_TESTSET":
				return lua_OP_TESTSET_getter(L)
			case "OP_TFORLOOP":
				return lua_OP_TFORLOOP_getter(L)
			case "OP_UNM":
				return lua_OP_UNM_getter(L)
			case "OP_VARARG":
				return lua_OP_VARARG_getter(L)
			case "OsLibName":
				return lua_OsLibName_getter(L)
			case "PackageAuthors":
				return lua_PackageAuthors_getter(L)
			case "PackageCopyRight":
				return lua_PackageCopyRight_getter(L)
			case "PackageName":
				return lua_PackageName_getter(L)
			case "PackageVersion":
				return lua_PackageVersion_getter(L)
			case "RegistryIndex":
				return lua_RegistryIndex_getter(L)
			case "ResumeError":
				return lua_ResumeError_getter(L)
			case "ResumeOK":
				return lua_ResumeOK_getter(L)
			case "ResumeYield":
				return lua_ResumeYield_getter(L)
			case "StringLibName":
				return lua_StringLibName_getter(L)
			case "TabLibName":
				return lua_TabLibName_getter(L)
			case "VarArgHasArg":
				return lua_VarArgHasArg_getter(L)
			case "VarArgIsVarArg":
				return lua_VarArgIsVarArg_getter(L)
			case "VarArgNeedsArg":
				return lua_VarArgNeedsArg_getter(L)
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
			case "CallStackSize":
				return lua_CallStackSize_setter(L, 3)
			case "CompatVarArg":
				return lua_CompatVarArg_setter(L, 3)
			case "FieldsPerFlush":
				return lua_FieldsPerFlush_setter(L, 3)
			case "LFalse":
				return lua_LFalse_setter(L, 3)
			case "LNil":
				return lua_LNil_setter(L, 3)
			case "LTrue":
				return lua_LTrue_setter(L, 3)
			case "LuaDirSep":
				return lua_LuaDirSep_setter(L, 3)
			case "LuaExecDir":
				return lua_LuaExecDir_setter(L, 3)
			case "LuaIgMark":
				return lua_LuaIgMark_setter(L, 3)
			case "LuaLDir":
				return lua_LuaLDir_setter(L, 3)
			case "LuaOS":
				return lua_LuaOS_setter(L, 3)
			case "LuaPath":
				return lua_LuaPath_setter(L, 3)
			case "LuaPathDefault":
				return lua_LuaPathDefault_setter(L, 3)
			case "LuaPathMark":
				return lua_LuaPathMark_setter(L, 3)
			case "LuaPathSep":
				return lua_LuaPathSep_setter(L, 3)
			case "MaxArrayIndex":
				return lua_MaxArrayIndex_setter(L, 3)
			case "MaxTableGetLoop":
				return lua_MaxTableGetLoop_setter(L, 3)
			case "RegistryGrowStep":
				return lua_RegistryGrowStep_setter(L, 3)
			case "RegistrySize":
				return lua_RegistrySize_setter(L, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("Compile", L.NewFunction(lua_Compile))
	tb.RawSetString("LVAsBool", L.NewFunction(lua_LVAsBool))
	tb.RawSetString("LVAsNumber", L.NewFunction(lua_LVAsNumber))
	tb.RawSetString("LVAsString", L.NewFunction(lua_LVAsString))
	tb.RawSetString("LVCanConvToString", L.NewFunction(lua_LVCanConvToString))
	tb.RawSetString("LVIsFalse", L.NewFunction(lua_LVIsFalse))
	tb.RawSetString("NewState", L.NewFunction(lua_NewState))
	tb.RawSetString("OpenBase", L.NewFunction(lua_OpenBase))
	tb.RawSetString("OpenChannel", L.NewFunction(lua_OpenChannel))
	tb.RawSetString("OpenCoroutine", L.NewFunction(lua_OpenCoroutine))
	tb.RawSetString("OpenDebug", L.NewFunction(lua_OpenDebug))
	tb.RawSetString("OpenIo", L.NewFunction(lua_OpenIo))
	tb.RawSetString("OpenMath", L.NewFunction(lua_OpenMath))
	tb.RawSetString("OpenOs", L.NewFunction(lua_OpenOs))
	tb.RawSetString("OpenPackage", L.NewFunction(lua_OpenPackage))
	tb.RawSetString("OpenString", L.NewFunction(lua_OpenString))
	tb.RawSetString("OpenTable", L.NewFunction(lua_OpenTable))
	tb.RawSetString("UpvalueIndex", L.NewFunction(lua_UpvalueIndex))

	// 注册所有类型
	registerApiError(L, tb)
	registerApiErrorType(L, tb)
	registerCompileError(L, tb)
	registerDbgCall(L, tb)
	registerDbgLocalInfo(L, tb)
	registerDebug(L, tb)
	registerFunctionProto(L, tb)
	registerGlobal(L, tb)
	registerLBool(L, tb)
	registerLFunction(L, tb)
	registerLNilType(L, tb)
	registerLNumber(L, tb)
	registerLState(L, tb)
	registerLString(L, tb)
	registerLTable(L, tb)
	registerLUserData(L, tb)
	registerLValue(L, tb)
	registerLValueType(L, tb)
	registerOptions(L, tb)
	registerP(L, tb)
	registerResumeState(L, tb)
	registerUpvalue(L, tb)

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
//	local mypkg = require("lua")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
