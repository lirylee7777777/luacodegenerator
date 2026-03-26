package lua_lua

import (
	"context"
	"fmt"
	"io"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
	"github.com/yuin/gopher-lua/ast"
)

// require的包名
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
	return converter.LuaValueToGoGeneric[*lua.ApiError](L, lv)
}

// ApiErrorToLuaValue 将 Go *lua.ApiError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ApiErrorToLuaValue(L *lua.LState, obj *lua.ApiError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ApiError_Cause_getter 获取 ApiError.Cause 字段值
// Lua 用法: local value = obj.Cause
func lua_ApiError_Cause_getter(L *lua.LState, obj *lua.ApiError) lua.LValue {
	var Cause = converter.GoErrorToLuaValue(obj.Cause)
	return Cause
}

// lua_ApiError_Cause_setter 设置 ApiError.Cause 字段值
// Lua 用法: obj.Cause = value
func lua_ApiError_Cause_setter(L *lua.LState, obj *lua.ApiError, index int) int {
	var Cause = converter.LuaValueToGoError(L, L.Get(index))
	obj.Cause = Cause
	return 0
}

// lua_ApiError_Object_getter 获取 ApiError.Object 字段值
// Lua 用法: local value = obj.Object
func lua_ApiError_Object_getter(L *lua.LState, obj *lua.ApiError) lua.LValue {
	var Object = obj.Object
	return Object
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
func lua_ApiError_StackTrace_getter(L *lua.LState, obj *lua.ApiError) lua.LValue {
	var StackTrace = lua.LString(obj.StackTrace)
	return StackTrace
}

// lua_ApiError_StackTrace_setter 设置 ApiError.StackTrace 字段值
// Lua 用法: obj.StackTrace = value
func lua_ApiError_StackTrace_setter(L *lua.LState, obj *lua.ApiError, index int) int {
	var StackTrace = (string)(lua.LVAsString(L.Get(index)))
	obj.StackTrace = StackTrace
	return 0
}

// lua_ApiError_Type_getter 获取 ApiError.Type 字段值
// Lua 用法: local value = obj.Type
func lua_ApiError_Type_getter(L *lua.LState, obj *lua.ApiError) lua.LValue {
	var Type = lua.LNumber(obj.Type)
	return Type
}

// lua_ApiError_Type_setter 设置 ApiError.Type 字段值
// Lua 用法: obj.Type = value
func lua_ApiError_Type_setter(L *lua.LState, obj *lua.ApiError, index int) int {
	var Type = (lua.ApiErrorType)(lua.LVAsNumber(L.Get(index)))
	obj.Type = Type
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

	mt := converter.RegisterTypeMetatable[*lua.ApiError](L)
	L.SetField(mt, "__metatable", lua.LString("lua.ApiError"))
	getter := map[string]func(L *lua.LState, obj *lua.ApiError) lua.LValue{
		"Cause":      lua_ApiError_Cause_getter,
		"Object":     lua_ApiError_Object_getter,
		"StackTrace": lua_ApiError_StackTrace_getter,
		"Type":       lua_ApiError_Type_getter,
		"Error":      func(L *lua.LState, obj *lua.ApiError) lua.LValue { return L.NewFunction(lua_ApiError_Error) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToApiError)))

	setter := map[string]func(L *lua.LState, obj *lua.ApiError, idx int) int{
		"Cause":      lua_ApiError_Cause_setter,
		"Object":     lua_ApiError_Object_setter,
		"StackTrace": lua_ApiError_StackTrace_setter,
		"Type":       lua_ApiError_Type_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToApiError)))

	// 注册构造方法
	creatorFunc := func() *lua.ApiError { return new(lua.ApiError) }
	convertFunc := ApiErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ApiError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.ApiError](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.ApiErrorType](L, lv)
}

// ApiErrorTypeToLuaValue 将 Go *lua.ApiErrorType 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ApiErrorTypeToLuaValue(L *lua.LState, obj *lua.ApiErrorType) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// registerApiErrorType 注册 ApiErrorType 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerApiErrorType(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*lua.ApiErrorType](L)
	L.SetField(mt, "__metatable", lua.LString("lua.ApiErrorType"))
	getter := map[string]func(L *lua.LState, obj *lua.ApiErrorType) lua.LValue{}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToApiErrorType)))

	setter := map[string]func(L *lua.LState, obj *lua.ApiErrorType, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToApiErrorType)))

	// 注册构造方法
	creatorFunc := func() *lua.ApiErrorType { return new(lua.ApiErrorType) }
	convertFunc := ApiErrorTypeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ApiErrorType"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.ApiErrorType](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.CompileError](L, lv)
}

// CompileErrorToLuaValue 将 Go *lua.CompileError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CompileErrorToLuaValue(L *lua.LState, obj *lua.CompileError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_CompileError_Line_getter 获取 CompileError.Line 字段值
// Lua 用法: local value = obj.Line
func lua_CompileError_Line_getter(L *lua.LState, obj *lua.CompileError) lua.LValue {
	var Line = lua.LNumber(obj.Line)
	return Line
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
func lua_CompileError_Message_getter(L *lua.LState, obj *lua.CompileError) lua.LValue {
	var Message = lua.LString(obj.Message)
	return Message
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

	mt := converter.RegisterTypeMetatable[*lua.CompileError](L)
	L.SetField(mt, "__metatable", lua.LString("lua.CompileError"))
	getter := map[string]func(L *lua.LState, obj *lua.CompileError) lua.LValue{
		"Line":    lua_CompileError_Line_getter,
		"Message": lua_CompileError_Message_getter,
		"Error":   func(L *lua.LState, obj *lua.CompileError) lua.LValue { return L.NewFunction(lua_CompileError_Error) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToCompileError)))

	setter := map[string]func(L *lua.LState, obj *lua.CompileError, idx int) int{
		"Line":    lua_CompileError_Line_setter,
		"Message": lua_CompileError_Message_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToCompileError)))

	// 注册构造方法
	creatorFunc := func() *lua.CompileError { return new(lua.CompileError) }
	convertFunc := CompileErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("CompileError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.CompileError](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.DbgCall](L, lv)
}

// DbgCallToLuaValue 将 Go *lua.DbgCall 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DbgCallToLuaValue(L *lua.LState, obj *lua.DbgCall) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_DbgCall_Name_getter 获取 DbgCall.Name 字段值
// Lua 用法: local value = obj.Name
func lua_DbgCall_Name_getter(L *lua.LState, obj *lua.DbgCall) lua.LValue {
	var Name = lua.LString(obj.Name)
	return Name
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
func lua_DbgCall_Pc_getter(L *lua.LState, obj *lua.DbgCall) lua.LValue {
	var Pc = lua.LNumber(obj.Pc)
	return Pc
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

	mt := converter.RegisterTypeMetatable[*lua.DbgCall](L)
	L.SetField(mt, "__metatable", lua.LString("lua.DbgCall"))
	getter := map[string]func(L *lua.LState, obj *lua.DbgCall) lua.LValue{
		"Name": lua_DbgCall_Name_getter,
		"Pc":   lua_DbgCall_Pc_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToDbgCall)))

	setter := map[string]func(L *lua.LState, obj *lua.DbgCall, idx int) int{
		"Name": lua_DbgCall_Name_setter,
		"Pc":   lua_DbgCall_Pc_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToDbgCall)))

	// 注册构造方法
	creatorFunc := func() *lua.DbgCall { return new(lua.DbgCall) }
	convertFunc := DbgCallToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("DbgCall"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.DbgCall](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.DbgLocalInfo](L, lv)
}

// DbgLocalInfoToLuaValue 将 Go *lua.DbgLocalInfo 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DbgLocalInfoToLuaValue(L *lua.LState, obj *lua.DbgLocalInfo) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_DbgLocalInfo_EndPc_getter 获取 DbgLocalInfo.EndPc 字段值
// Lua 用法: local value = obj.EndPc
func lua_DbgLocalInfo_EndPc_getter(L *lua.LState, obj *lua.DbgLocalInfo) lua.LValue {
	var EndPc = lua.LNumber(obj.EndPc)
	return EndPc
}

// lua_DbgLocalInfo_EndPc_setter 设置 DbgLocalInfo.EndPc 字段值
// Lua 用法: obj.EndPc = value
func lua_DbgLocalInfo_EndPc_setter(L *lua.LState, obj *lua.DbgLocalInfo, index int) int {
	var EndPc = (int)(lua.LVAsNumber(L.Get(index)))
	obj.EndPc = EndPc
	return 0
}

// lua_DbgLocalInfo_Name_getter 获取 DbgLocalInfo.Name 字段值
// Lua 用法: local value = obj.Name
func lua_DbgLocalInfo_Name_getter(L *lua.LState, obj *lua.DbgLocalInfo) lua.LValue {
	var Name = lua.LString(obj.Name)
	return Name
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
func lua_DbgLocalInfo_StartPc_getter(L *lua.LState, obj *lua.DbgLocalInfo) lua.LValue {
	var StartPc = lua.LNumber(obj.StartPc)
	return StartPc
}

// lua_DbgLocalInfo_StartPc_setter 设置 DbgLocalInfo.StartPc 字段值
// Lua 用法: obj.StartPc = value
func lua_DbgLocalInfo_StartPc_setter(L *lua.LState, obj *lua.DbgLocalInfo, index int) int {
	var StartPc = (int)(lua.LVAsNumber(L.Get(index)))
	obj.StartPc = StartPc
	return 0
}

// registerDbgLocalInfo 注册 DbgLocalInfo 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDbgLocalInfo(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*lua.DbgLocalInfo](L)
	L.SetField(mt, "__metatable", lua.LString("lua.DbgLocalInfo"))
	getter := map[string]func(L *lua.LState, obj *lua.DbgLocalInfo) lua.LValue{
		"EndPc":   lua_DbgLocalInfo_EndPc_getter,
		"Name":    lua_DbgLocalInfo_Name_getter,
		"StartPc": lua_DbgLocalInfo_StartPc_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToDbgLocalInfo)))

	setter := map[string]func(L *lua.LState, obj *lua.DbgLocalInfo, idx int) int{
		"EndPc":   lua_DbgLocalInfo_EndPc_setter,
		"Name":    lua_DbgLocalInfo_Name_setter,
		"StartPc": lua_DbgLocalInfo_StartPc_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToDbgLocalInfo)))

	// 注册构造方法
	creatorFunc := func() *lua.DbgLocalInfo { return new(lua.DbgLocalInfo) }
	convertFunc := DbgLocalInfoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("DbgLocalInfo"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.DbgLocalInfo](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.Debug](L, lv)
}

// DebugToLuaValue 将 Go *lua.Debug 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DebugToLuaValue(L *lua.LState, obj *lua.Debug) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Debug_CurrentLine_getter 获取 Debug.CurrentLine 字段值
// Lua 用法: local value = obj.CurrentLine
func lua_Debug_CurrentLine_getter(L *lua.LState, obj *lua.Debug) lua.LValue {
	var CurrentLine = lua.LNumber(obj.CurrentLine)
	return CurrentLine
}

// lua_Debug_CurrentLine_setter 设置 Debug.CurrentLine 字段值
// Lua 用法: obj.CurrentLine = value
func lua_Debug_CurrentLine_setter(L *lua.LState, obj *lua.Debug, index int) int {
	var CurrentLine = (int)(lua.LVAsNumber(L.Get(index)))
	obj.CurrentLine = CurrentLine
	return 0
}

// lua_Debug_LastLineDefined_getter 获取 Debug.LastLineDefined 字段值
// Lua 用法: local value = obj.LastLineDefined
func lua_Debug_LastLineDefined_getter(L *lua.LState, obj *lua.Debug) lua.LValue {
	var LastLineDefined = lua.LNumber(obj.LastLineDefined)
	return LastLineDefined
}

// lua_Debug_LastLineDefined_setter 设置 Debug.LastLineDefined 字段值
// Lua 用法: obj.LastLineDefined = value
func lua_Debug_LastLineDefined_setter(L *lua.LState, obj *lua.Debug, index int) int {
	var LastLineDefined = (int)(lua.LVAsNumber(L.Get(index)))
	obj.LastLineDefined = LastLineDefined
	return 0
}

// lua_Debug_LineDefined_getter 获取 Debug.LineDefined 字段值
// Lua 用法: local value = obj.LineDefined
func lua_Debug_LineDefined_getter(L *lua.LState, obj *lua.Debug) lua.LValue {
	var LineDefined = lua.LNumber(obj.LineDefined)
	return LineDefined
}

// lua_Debug_LineDefined_setter 设置 Debug.LineDefined 字段值
// Lua 用法: obj.LineDefined = value
func lua_Debug_LineDefined_setter(L *lua.LState, obj *lua.Debug, index int) int {
	var LineDefined = (int)(lua.LVAsNumber(L.Get(index)))
	obj.LineDefined = LineDefined
	return 0
}

// lua_Debug_NUpvalues_getter 获取 Debug.NUpvalues 字段值
// Lua 用法: local value = obj.NUpvalues
func lua_Debug_NUpvalues_getter(L *lua.LState, obj *lua.Debug) lua.LValue {
	var NUpvalues = lua.LNumber(obj.NUpvalues)
	return NUpvalues
}

// lua_Debug_NUpvalues_setter 设置 Debug.NUpvalues 字段值
// Lua 用法: obj.NUpvalues = value
func lua_Debug_NUpvalues_setter(L *lua.LState, obj *lua.Debug, index int) int {
	var NUpvalues = (int)(lua.LVAsNumber(L.Get(index)))
	obj.NUpvalues = NUpvalues
	return 0
}

// lua_Debug_Name_getter 获取 Debug.Name 字段值
// Lua 用法: local value = obj.Name
func lua_Debug_Name_getter(L *lua.LState, obj *lua.Debug) lua.LValue {
	var Name = lua.LString(obj.Name)
	return Name
}

// lua_Debug_Name_setter 设置 Debug.Name 字段值
// Lua 用法: obj.Name = value
func lua_Debug_Name_setter(L *lua.LState, obj *lua.Debug, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_Debug_Source_getter 获取 Debug.Source 字段值
// Lua 用法: local value = obj.Source
func lua_Debug_Source_getter(L *lua.LState, obj *lua.Debug) lua.LValue {
	var Source = lua.LString(obj.Source)
	return Source
}

// lua_Debug_Source_setter 设置 Debug.Source 字段值
// Lua 用法: obj.Source = value
func lua_Debug_Source_setter(L *lua.LState, obj *lua.Debug, index int) int {
	var Source = (string)(lua.LVAsString(L.Get(index)))
	obj.Source = Source
	return 0
}

// lua_Debug_What_getter 获取 Debug.What 字段值
// Lua 用法: local value = obj.What
func lua_Debug_What_getter(L *lua.LState, obj *lua.Debug) lua.LValue {
	var What = lua.LString(obj.What)
	return What
}

// lua_Debug_What_setter 设置 Debug.What 字段值
// Lua 用法: obj.What = value
func lua_Debug_What_setter(L *lua.LState, obj *lua.Debug, index int) int {
	var What = (string)(lua.LVAsString(L.Get(index)))
	obj.What = What
	return 0
}

// registerDebug 注册 Debug 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDebug(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*lua.Debug](L)
	L.SetField(mt, "__metatable", lua.LString("lua.Debug"))
	getter := map[string]func(L *lua.LState, obj *lua.Debug) lua.LValue{
		"CurrentLine":     lua_Debug_CurrentLine_getter,
		"LastLineDefined": lua_Debug_LastLineDefined_getter,
		"LineDefined":     lua_Debug_LineDefined_getter,
		"NUpvalues":       lua_Debug_NUpvalues_getter,
		"Name":            lua_Debug_Name_getter,
		"Source":          lua_Debug_Source_getter,
		"What":            lua_Debug_What_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToDebug)))

	setter := map[string]func(L *lua.LState, obj *lua.Debug, idx int) int{
		"CurrentLine":     lua_Debug_CurrentLine_setter,
		"LastLineDefined": lua_Debug_LastLineDefined_setter,
		"LineDefined":     lua_Debug_LineDefined_setter,
		"NUpvalues":       lua_Debug_NUpvalues_setter,
		"Name":            lua_Debug_Name_setter,
		"Source":          lua_Debug_Source_setter,
		"What":            lua_Debug_What_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToDebug)))

	// 注册构造方法
	creatorFunc := func() *lua.Debug { return new(lua.Debug) }
	convertFunc := DebugToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Debug"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.Debug](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.FunctionProto](L, lv)
}

// FunctionProtoToLuaValue 将 Go *lua.FunctionProto 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FunctionProtoToLuaValue(L *lua.LState, obj *lua.FunctionProto) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_FunctionProto_Code_getter 获取 FunctionProto.Code 字段值
// Lua 用法: local value = obj.Code
func lua_FunctionProto_Code_getter(L *lua.LState, obj *lua.FunctionProto) lua.LValue {
	var Code = L.NewTable()
	if len(obj.Code) > 0 {
		for _, gv := range obj.Code {
			var Code_item = lua.LNumber(gv)
			Code.Append(Code_item)
		}
	}
	return Code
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
func lua_FunctionProto_Constants_getter(L *lua.LState, obj *lua.FunctionProto) lua.LValue {
	var Constants = L.NewTable()
	if len(obj.Constants) > 0 {
		for _, gv := range obj.Constants {
			var Constants_item = gv
			Constants.Append(Constants_item)
		}
	}
	return Constants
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

// lua_FunctionProto_DbgCalls_getter 获取 FunctionProto.DbgCalls 字段值
// Lua 用法: local value = obj.DbgCalls
func lua_FunctionProto_DbgCalls_getter(L *lua.LState, obj *lua.FunctionProto) lua.LValue {
	var DbgCalls = L.NewTable()
	if len(obj.DbgCalls) > 0 {
		for _, gv := range obj.DbgCalls {
			var DbgCalls_item = DbgCallToLuaValue(L, &gv)
			DbgCalls.Append(DbgCalls_item)
		}
	}
	return DbgCalls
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

// lua_FunctionProto_DbgLocals_getter 获取 FunctionProto.DbgLocals 字段值
// Lua 用法: local value = obj.DbgLocals
func lua_FunctionProto_DbgLocals_getter(L *lua.LState, obj *lua.FunctionProto) lua.LValue {
	var DbgLocals = L.NewTable()
	if len(obj.DbgLocals) > 0 {
		for _, gv := range obj.DbgLocals {
			var DbgLocals_item = DbgLocalInfoToLuaValue(L, gv)
			DbgLocals.Append(DbgLocals_item)
		}
	}
	return DbgLocals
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

// lua_FunctionProto_DbgSourcePositions_getter 获取 FunctionProto.DbgSourcePositions 字段值
// Lua 用法: local value = obj.DbgSourcePositions
func lua_FunctionProto_DbgSourcePositions_getter(L *lua.LState, obj *lua.FunctionProto) lua.LValue {
	var DbgSourcePositions = L.NewTable()
	if len(obj.DbgSourcePositions) > 0 {
		for _, gv := range obj.DbgSourcePositions {
			var DbgSourcePositions_item = lua.LNumber(gv)
			DbgSourcePositions.Append(DbgSourcePositions_item)
		}
	}
	return DbgSourcePositions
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

// lua_FunctionProto_DbgUpvalues_getter 获取 FunctionProto.DbgUpvalues 字段值
// Lua 用法: local value = obj.DbgUpvalues
func lua_FunctionProto_DbgUpvalues_getter(L *lua.LState, obj *lua.FunctionProto) lua.LValue {
	var DbgUpvalues = L.NewTable()
	if len(obj.DbgUpvalues) > 0 {
		for _, gv := range obj.DbgUpvalues {
			var DbgUpvalues_item = lua.LString(gv)
			DbgUpvalues.Append(DbgUpvalues_item)
		}
	}
	return DbgUpvalues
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

// lua_FunctionProto_FunctionPrototypes_getter 获取 FunctionProto.FunctionPrototypes 字段值
// Lua 用法: local value = obj.FunctionPrototypes
func lua_FunctionProto_FunctionPrototypes_getter(L *lua.LState, obj *lua.FunctionProto) lua.LValue {
	var FunctionPrototypes = L.NewTable()
	if len(obj.FunctionPrototypes) > 0 {
		for _, gv := range obj.FunctionPrototypes {
			var FunctionPrototypes_item = FunctionProtoToLuaValue(L, gv)
			FunctionPrototypes.Append(FunctionPrototypes_item)
		}
	}
	return FunctionPrototypes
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

// lua_FunctionProto_IsVarArg_getter 获取 FunctionProto.IsVarArg 字段值
// Lua 用法: local value = obj.IsVarArg
func lua_FunctionProto_IsVarArg_getter(L *lua.LState, obj *lua.FunctionProto) lua.LValue {
	var IsVarArg = lua.LNumber(obj.IsVarArg)
	return IsVarArg
}

// lua_FunctionProto_IsVarArg_setter 设置 FunctionProto.IsVarArg 字段值
// Lua 用法: obj.IsVarArg = value
func lua_FunctionProto_IsVarArg_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var IsVarArg = (uint8)(lua.LVAsNumber(L.Get(index)))
	obj.IsVarArg = IsVarArg
	return 0
}

// lua_FunctionProto_LastLineDefined_getter 获取 FunctionProto.LastLineDefined 字段值
// Lua 用法: local value = obj.LastLineDefined
func lua_FunctionProto_LastLineDefined_getter(L *lua.LState, obj *lua.FunctionProto) lua.LValue {
	var LastLineDefined = lua.LNumber(obj.LastLineDefined)
	return LastLineDefined
}

// lua_FunctionProto_LastLineDefined_setter 设置 FunctionProto.LastLineDefined 字段值
// Lua 用法: obj.LastLineDefined = value
func lua_FunctionProto_LastLineDefined_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var LastLineDefined = (int)(lua.LVAsNumber(L.Get(index)))
	obj.LastLineDefined = LastLineDefined
	return 0
}

// lua_FunctionProto_LineDefined_getter 获取 FunctionProto.LineDefined 字段值
// Lua 用法: local value = obj.LineDefined
func lua_FunctionProto_LineDefined_getter(L *lua.LState, obj *lua.FunctionProto) lua.LValue {
	var LineDefined = lua.LNumber(obj.LineDefined)
	return LineDefined
}

// lua_FunctionProto_LineDefined_setter 设置 FunctionProto.LineDefined 字段值
// Lua 用法: obj.LineDefined = value
func lua_FunctionProto_LineDefined_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var LineDefined = (int)(lua.LVAsNumber(L.Get(index)))
	obj.LineDefined = LineDefined
	return 0
}

// lua_FunctionProto_NumParameters_getter 获取 FunctionProto.NumParameters 字段值
// Lua 用法: local value = obj.NumParameters
func lua_FunctionProto_NumParameters_getter(L *lua.LState, obj *lua.FunctionProto) lua.LValue {
	var NumParameters = lua.LNumber(obj.NumParameters)
	return NumParameters
}

// lua_FunctionProto_NumParameters_setter 设置 FunctionProto.NumParameters 字段值
// Lua 用法: obj.NumParameters = value
func lua_FunctionProto_NumParameters_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var NumParameters = (uint8)(lua.LVAsNumber(L.Get(index)))
	obj.NumParameters = NumParameters
	return 0
}

// lua_FunctionProto_NumUpvalues_getter 获取 FunctionProto.NumUpvalues 字段值
// Lua 用法: local value = obj.NumUpvalues
func lua_FunctionProto_NumUpvalues_getter(L *lua.LState, obj *lua.FunctionProto) lua.LValue {
	var NumUpvalues = lua.LNumber(obj.NumUpvalues)
	return NumUpvalues
}

// lua_FunctionProto_NumUpvalues_setter 设置 FunctionProto.NumUpvalues 字段值
// Lua 用法: obj.NumUpvalues = value
func lua_FunctionProto_NumUpvalues_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var NumUpvalues = (uint8)(lua.LVAsNumber(L.Get(index)))
	obj.NumUpvalues = NumUpvalues
	return 0
}

// lua_FunctionProto_NumUsedRegisters_getter 获取 FunctionProto.NumUsedRegisters 字段值
// Lua 用法: local value = obj.NumUsedRegisters
func lua_FunctionProto_NumUsedRegisters_getter(L *lua.LState, obj *lua.FunctionProto) lua.LValue {
	var NumUsedRegisters = lua.LNumber(obj.NumUsedRegisters)
	return NumUsedRegisters
}

// lua_FunctionProto_NumUsedRegisters_setter 设置 FunctionProto.NumUsedRegisters 字段值
// Lua 用法: obj.NumUsedRegisters = value
func lua_FunctionProto_NumUsedRegisters_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var NumUsedRegisters = (uint8)(lua.LVAsNumber(L.Get(index)))
	obj.NumUsedRegisters = NumUsedRegisters
	return 0
}

// lua_FunctionProto_SourceName_getter 获取 FunctionProto.SourceName 字段值
// Lua 用法: local value = obj.SourceName
func lua_FunctionProto_SourceName_getter(L *lua.LState, obj *lua.FunctionProto) lua.LValue {
	var SourceName = lua.LString(obj.SourceName)
	return SourceName
}

// lua_FunctionProto_SourceName_setter 设置 FunctionProto.SourceName 字段值
// Lua 用法: obj.SourceName = value
func lua_FunctionProto_SourceName_setter(L *lua.LState, obj *lua.FunctionProto, index int) int {
	var SourceName = (string)(lua.LVAsString(L.Get(index)))
	obj.SourceName = SourceName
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

	mt := converter.RegisterTypeMetatable[*lua.FunctionProto](L)
	L.SetField(mt, "__metatable", lua.LString("lua.FunctionProto"))
	getter := map[string]func(L *lua.LState, obj *lua.FunctionProto) lua.LValue{
		"Code":               lua_FunctionProto_Code_getter,
		"Constants":          lua_FunctionProto_Constants_getter,
		"DbgCalls":           lua_FunctionProto_DbgCalls_getter,
		"DbgLocals":          lua_FunctionProto_DbgLocals_getter,
		"DbgSourcePositions": lua_FunctionProto_DbgSourcePositions_getter,
		"DbgUpvalues":        lua_FunctionProto_DbgUpvalues_getter,
		"FunctionPrototypes": lua_FunctionProto_FunctionPrototypes_getter,
		"IsVarArg":           lua_FunctionProto_IsVarArg_getter,
		"LastLineDefined":    lua_FunctionProto_LastLineDefined_getter,
		"LineDefined":        lua_FunctionProto_LineDefined_getter,
		"NumParameters":      lua_FunctionProto_NumParameters_getter,
		"NumUpvalues":        lua_FunctionProto_NumUpvalues_getter,
		"NumUsedRegisters":   lua_FunctionProto_NumUsedRegisters_getter,
		"SourceName":         lua_FunctionProto_SourceName_getter,
		"String":             func(L *lua.LState, obj *lua.FunctionProto) lua.LValue { return L.NewFunction(lua_FunctionProto_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToFunctionProto)))

	setter := map[string]func(L *lua.LState, obj *lua.FunctionProto, idx int) int{
		"Code":               lua_FunctionProto_Code_setter,
		"Constants":          lua_FunctionProto_Constants_setter,
		"DbgCalls":           lua_FunctionProto_DbgCalls_setter,
		"DbgLocals":          lua_FunctionProto_DbgLocals_setter,
		"DbgSourcePositions": lua_FunctionProto_DbgSourcePositions_setter,
		"DbgUpvalues":        lua_FunctionProto_DbgUpvalues_setter,
		"FunctionPrototypes": lua_FunctionProto_FunctionPrototypes_setter,
		"IsVarArg":           lua_FunctionProto_IsVarArg_setter,
		"LastLineDefined":    lua_FunctionProto_LastLineDefined_setter,
		"LineDefined":        lua_FunctionProto_LineDefined_setter,
		"NumParameters":      lua_FunctionProto_NumParameters_setter,
		"NumUpvalues":        lua_FunctionProto_NumUpvalues_setter,
		"NumUsedRegisters":   lua_FunctionProto_NumUsedRegisters_setter,
		"SourceName":         lua_FunctionProto_SourceName_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToFunctionProto)))

	// 注册构造方法
	creatorFunc := func() *lua.FunctionProto { return new(lua.FunctionProto) }
	convertFunc := FunctionProtoToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FunctionProto"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.FunctionProto](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.Global](L, lv)
}

// GlobalToLuaValue 将 Go *lua.Global 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func GlobalToLuaValue(L *lua.LState, obj *lua.Global) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Global_CurrentThread_getter 获取 Global.CurrentThread 字段值
// Lua 用法: local value = obj.CurrentThread
func lua_Global_CurrentThread_getter(L *lua.LState, obj *lua.Global) lua.LValue {
	var CurrentThread = LStateToLuaValue(L, obj.CurrentThread)
	return CurrentThread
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

// lua_Global_Global_getter 获取 Global.Global 字段值
// Lua 用法: local value = obj.Global
func lua_Global_Global_getter(L *lua.LState, obj *lua.Global) lua.LValue {
	var Global = obj.Global
	return Global
}

// lua_Global_Global_setter 设置 Global.Global 字段值
// Lua 用法: obj.Global = value
func lua_Global_Global_setter(L *lua.LState, obj *lua.Global, index int) int {
	var Global = L.Get(index).(*lua.LTable)
	obj.Global = Global
	return 0
}

// lua_Global_MainThread_getter 获取 Global.MainThread 字段值
// Lua 用法: local value = obj.MainThread
func lua_Global_MainThread_getter(L *lua.LState, obj *lua.Global) lua.LValue {
	var MainThread = LStateToLuaValue(L, obj.MainThread)
	return MainThread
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

// lua_Global_Registry_getter 获取 Global.Registry 字段值
// Lua 用法: local value = obj.Registry
func lua_Global_Registry_getter(L *lua.LState, obj *lua.Global) lua.LValue {
	var Registry = obj.Registry
	return Registry
}

// lua_Global_Registry_setter 设置 Global.Registry 字段值
// Lua 用法: obj.Registry = value
func lua_Global_Registry_setter(L *lua.LState, obj *lua.Global, index int) int {
	var Registry = L.Get(index).(*lua.LTable)
	obj.Registry = Registry
	return 0
}

// registerGlobal 注册 Global 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerGlobal(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*lua.Global](L)
	L.SetField(mt, "__metatable", lua.LString("lua.Global"))
	getter := map[string]func(L *lua.LState, obj *lua.Global) lua.LValue{
		"CurrentThread": lua_Global_CurrentThread_getter,
		"Global":        lua_Global_Global_getter,
		"MainThread":    lua_Global_MainThread_getter,
		"Registry":      lua_Global_Registry_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToGlobal)))

	setter := map[string]func(L *lua.LState, obj *lua.Global, idx int) int{
		"CurrentThread": lua_Global_CurrentThread_setter,
		"Global":        lua_Global_Global_setter,
		"MainThread":    lua_Global_MainThread_setter,
		"Registry":      lua_Global_Registry_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToGlobal)))

	// 注册构造方法
	creatorFunc := func() *lua.Global { return new(lua.Global) }
	convertFunc := GlobalToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Global"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.Global](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.LBool](L, lv)
}

// LBoolToLuaValue 将 Go *lua.LBool 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LBoolToLuaValue(L *lua.LState, obj *lua.LBool) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[*lua.LBool](L)
	L.SetField(mt, "__metatable", lua.LString("lua.LBool"))
	getter := map[string]func(L *lua.LState, obj *lua.LBool) lua.LValue{
		"String": func(L *lua.LState, obj *lua.LBool) lua.LValue { return L.NewFunction(lua_LBool_String) },
		"Type":   func(L *lua.LState, obj *lua.LBool) lua.LValue { return L.NewFunction(lua_LBool_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLBool)))

	setter := map[string]func(L *lua.LState, obj *lua.LBool, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLBool)))

	// 注册构造方法
	creatorFunc := func() *lua.LBool { return new(lua.LBool) }
	convertFunc := LBoolToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LBool"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.LBool](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.LFunction](L, lv)
}

// LFunctionToLuaValue 将 Go *lua.LFunction 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LFunctionToLuaValue(L *lua.LState, obj *lua.LFunction) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_LFunction_Env_getter 获取 LFunction.Env 字段值
// Lua 用法: local value = obj.Env
func lua_LFunction_Env_getter(L *lua.LState, obj *lua.LFunction) lua.LValue {
	var Env = obj.Env
	return Env
}

// lua_LFunction_Env_setter 设置 LFunction.Env 字段值
// Lua 用法: obj.Env = value
func lua_LFunction_Env_setter(L *lua.LState, obj *lua.LFunction, index int) int {
	var Env = L.Get(index).(*lua.LTable)
	obj.Env = Env
	return 0
}

// lua_LFunction_GFunction_getter 获取 LFunction.GFunction 字段值
// Lua 用法: local value = obj.GFunction
func lua_LFunction_GFunction_getter(L *lua.LState, obj *lua.LFunction) lua.LValue {
	var GFunction = L.NewFunction(func(L *lua.LState) int {

		result1 := obj.GFunction(L)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	})
	return GFunction
}

// lua_LFunction_GFunction_setter 设置 LFunction.GFunction 字段值
// Lua 用法: obj.GFunction = value
func lua_LFunction_GFunction_setter(L *lua.LState, obj *lua.LFunction, index int) int {
	var GFunction lua.LGFunction
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		GFunction = func(a1 *lua.LState) int {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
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

// lua_LFunction_IsG_getter 获取 LFunction.IsG 字段值
// Lua 用法: local value = obj.IsG
func lua_LFunction_IsG_getter(L *lua.LState, obj *lua.LFunction) lua.LValue {
	var IsG = lua.LBool(obj.IsG)
	return IsG
}

// lua_LFunction_IsG_setter 设置 LFunction.IsG 字段值
// Lua 用法: obj.IsG = value
func lua_LFunction_IsG_setter(L *lua.LState, obj *lua.LFunction, index int) int {
	var IsG = (bool)(lua.LVAsBool(L.Get(index)))
	obj.IsG = IsG
	return 0
}

// lua_LFunction_Proto_getter 获取 LFunction.Proto 字段值
// Lua 用法: local value = obj.Proto
func lua_LFunction_Proto_getter(L *lua.LState, obj *lua.LFunction) lua.LValue {
	var Proto = FunctionProtoToLuaValue(L, obj.Proto)
	return Proto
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

// lua_LFunction_Upvalues_getter 获取 LFunction.Upvalues 字段值
// Lua 用法: local value = obj.Upvalues
func lua_LFunction_Upvalues_getter(L *lua.LState, obj *lua.LFunction) lua.LValue {
	var Upvalues = L.NewTable()
	if len(obj.Upvalues) > 0 {
		for _, gv := range obj.Upvalues {
			var Upvalues_item = UpvalueToLuaValue(L, gv)
			Upvalues.Append(Upvalues_item)
		}
	}
	return Upvalues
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

// registerLFunction 注册 LFunction 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLFunction(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*lua.LFunction](L)
	L.SetField(mt, "__metatable", lua.LString("lua.LFunction"))
	getter := map[string]func(L *lua.LState, obj *lua.LFunction) lua.LValue{
		"Env":       lua_LFunction_Env_getter,
		"GFunction": lua_LFunction_GFunction_getter,
		"IsG":       lua_LFunction_IsG_getter,
		"Proto":     lua_LFunction_Proto_getter,
		"Upvalues":  lua_LFunction_Upvalues_getter,
		"LocalName": func(L *lua.LState, obj *lua.LFunction) lua.LValue { return L.NewFunction(lua_LFunction_LocalName) },
		"String":    func(L *lua.LState, obj *lua.LFunction) lua.LValue { return L.NewFunction(lua_LFunction_String) },
		"Type":      func(L *lua.LState, obj *lua.LFunction) lua.LValue { return L.NewFunction(lua_LFunction_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLFunction)))

	setter := map[string]func(L *lua.LState, obj *lua.LFunction, idx int) int{
		"Env":       lua_LFunction_Env_setter,
		"GFunction": lua_LFunction_GFunction_setter,
		"IsG":       lua_LFunction_IsG_setter,
		"Proto":     lua_LFunction_Proto_setter,
		"Upvalues":  lua_LFunction_Upvalues_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLFunction)))

	// 注册构造方法
	creatorFunc := func() *lua.LFunction { return new(lua.LFunction) }
	convertFunc := LFunctionToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LFunction"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.LFunction](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.LNilType](L, lv)
}

// LNilTypeToLuaValue 将 Go *lua.LNilType 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LNilTypeToLuaValue(L *lua.LState, obj *lua.LNilType) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[*lua.LNilType](L)
	L.SetField(mt, "__metatable", lua.LString("lua.LNilType"))
	getter := map[string]func(L *lua.LState, obj *lua.LNilType) lua.LValue{
		"String": func(L *lua.LState, obj *lua.LNilType) lua.LValue { return L.NewFunction(lua_LNilType_String) },
		"Type":   func(L *lua.LState, obj *lua.LNilType) lua.LValue { return L.NewFunction(lua_LNilType_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLNilType)))

	setter := map[string]func(L *lua.LState, obj *lua.LNilType, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLNilType)))

	// 注册构造方法
	creatorFunc := func() *lua.LNilType { return new(lua.LNilType) }
	convertFunc := LNilTypeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LNilType"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.LNilType](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.LNumber](L, lv)
}

// LNumberToLuaValue 将 Go *lua.LNumber 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LNumberToLuaValue(L *lua.LState, obj *lua.LNumber) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_LNumber_Format(L *lua.LState) int {
	if obj := LuaValueToLNumber(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[fmt.State](L, L.Get(2))
		var arg2 = (rune)(lua.LVAsNumber(L.Get(3)))

		obj.Format(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Format'")
	return 0
}

func lua_LNumber_String(L *lua.LState) int {
	if obj := LuaValueToLNumber(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_LNumber_Type(L *lua.LState) int {
	if obj := LuaValueToLNumber(L, L.Get(1)); obj != nil {

		result1 := obj.Type()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Type'")
	return 0
}

// registerLNumber 注册 LNumber 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLNumber(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*lua.LNumber](L)
	L.SetField(mt, "__metatable", lua.LString("lua.LNumber"))
	getter := map[string]func(L *lua.LState, obj *lua.LNumber) lua.LValue{
		"Format": func(L *lua.LState, obj *lua.LNumber) lua.LValue { return L.NewFunction(lua_LNumber_Format) },
		"String": func(L *lua.LState, obj *lua.LNumber) lua.LValue { return L.NewFunction(lua_LNumber_String) },
		"Type":   func(L *lua.LState, obj *lua.LNumber) lua.LValue { return L.NewFunction(lua_LNumber_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLNumber)))

	setter := map[string]func(L *lua.LState, obj *lua.LNumber, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLNumber)))

	// 注册构造方法
	creatorFunc := func() *lua.LNumber { return new(lua.LNumber) }
	convertFunc := LNumberToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LNumber"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.LNumber](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.LState](L, lv)
}

// LStateToLuaValue 将 Go *lua.LState 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LStateToLuaValue(L *lua.LState, obj *lua.LState) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_LState_Dead_getter 获取 LState.Dead 字段值
// Lua 用法: local value = obj.Dead
func lua_LState_Dead_getter(L *lua.LState, obj *lua.LState) lua.LValue {
	var Dead = lua.LBool(obj.Dead)
	return Dead
}

// lua_LState_Dead_setter 设置 LState.Dead 字段值
// Lua 用法: obj.Dead = value
func lua_LState_Dead_setter(L *lua.LState, obj *lua.LState, index int) int {
	var Dead = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Dead = Dead
	return 0
}

// lua_LState_Env_getter 获取 LState.Env 字段值
// Lua 用法: local value = obj.Env
func lua_LState_Env_getter(L *lua.LState, obj *lua.LState) lua.LValue {
	var Env = obj.Env
	return Env
}

// lua_LState_Env_setter 设置 LState.Env 字段值
// Lua 用法: obj.Env = value
func lua_LState_Env_setter(L *lua.LState, obj *lua.LState, index int) int {
	var Env = L.Get(index).(*lua.LTable)
	obj.Env = Env
	return 0
}

// lua_LState_G_getter 获取 LState.G 字段值
// Lua 用法: local value = obj.G
func lua_LState_G_getter(L *lua.LState, obj *lua.LState) lua.LValue {
	var G = GlobalToLuaValue(L, obj.G)
	return G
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

// lua_LState_Options_getter 获取 LState.Options 字段值
// Lua 用法: local value = obj.Options
func lua_LState_Options_getter(L *lua.LState, obj *lua.LState) lua.LValue {
	var Options = OptionsToLuaValue(L, &obj.Options)
	return Options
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

// lua_LState_Panic_getter 获取 LState.Panic 字段值
// Lua 用法: local value = obj.Panic
func lua_LState_Panic_getter(L *lua.LState, obj *lua.LState) lua.LValue {
	var Panic = L.NewFunction(func(L *lua.LState) int {

		obj.Panic(L)

		return 0
	})
	return Panic
}

// lua_LState_Panic_setter 设置 LState.Panic 字段值
// Lua 用法: obj.Panic = value
func lua_LState_Panic_setter(L *lua.LState, obj *lua.LState, index int) int {
	var Panic func(*lua.LState)
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		isAsync := converter.IsAsyncFunction(value)
		Panic = func(a1 *lua.LState) {
			L, value := L, value
			if isAsync {
				main, thread := L, converter.GetLState(L)
				threadFn := converter.NewFunction(L, value)
				defer converter.PutLState(main, thread)
				L, value = thread, threadFn
			}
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

// lua_LState_Parent_getter 获取 LState.Parent 字段值
// Lua 用法: local value = obj.Parent
func lua_LState_Parent_getter(L *lua.LState, obj *lua.LState) lua.LValue {
	var Parent = LStateToLuaValue(L, obj.Parent)
	return Parent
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

func lua_LState_CheckChannel(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.CheckChannel(arg1)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'CheckChannel'")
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

func lua_LState_Close(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		obj.Close()

		return 0
	}
	L.ArgError(1, "does not 'Close'")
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

func lua_LState_Context(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		result1 := obj.Context()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Context'")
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

func lua_LState_ForEach(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2).(*lua.LTable)
		var arg2 func(lua.LValue, lua.LValue)
		if value, ok := (L.Get(3)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg2 = func(a1 lua.LValue, a2 lua.LValue) {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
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

func lua_LState_GPCall(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 lua.LGFunction
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 *lua.LState) int {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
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

func lua_LState_Load(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[io.Reader](L, L.Get(2))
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

func lua_LState_NewClosure(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 lua.LGFunction
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 *lua.LState) int {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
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

func lua_LState_NewFunction(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 lua.LGFunction
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 *lua.LState) int {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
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

func lua_LState_OpenLibs(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		obj.OpenLibs()

		return 0
	}
	L.ArgError(1, "does not 'OpenLibs'")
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

func lua_LState_OptChannel(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = L.Get(3).(lua.LChannel)

		result1 := obj.OptChannel(arg1, arg2)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'OptChannel'")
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

func lua_LState_Pop(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.Pop(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Pop'")
	return 0
}

func lua_LState_PreloadModule(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 lua.LGFunction
		if value, ok := (L.Get(3)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg2 = func(a1 *lua.LState) int {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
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

func lua_LState_Push(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)

		obj.Push(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Push'")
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

func lua_LState_Register(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 lua.LGFunction
		if value, ok := (L.Get(3)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg2 = func(a1 *lua.LState) int {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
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

func lua_LState_RegisterModule(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = converter.LuaValueToGoGeneric[map[string]lua.LGFunction](L, L.Get(3))

		result1 := obj.RegisterModule(arg1, arg2)

		var lresult1 = result1
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RegisterModule'")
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

func lua_LState_RemoveCallerFrame(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		result1 := obj.RemoveCallerFrame()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RemoveCallerFrame'")
	return 0
}

func lua_LState_RemoveContext(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		result1 := obj.RemoveContext()

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'RemoveContext'")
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

func lua_LState_Resume(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg2 = L.Get(2).(*lua.LFunction)
		var arg3 = []lua.LValue{}
		for i, top := 3, L.GetTop(); i <= top; i++ {
			var gv = L.Get(i)
			arg3 = append(arg3, gv)
		}

		result1, result2, result3 := obj.Resume(L, arg2, arg3...)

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

func lua_LState_SetContext(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[context.Context](L, L.Get(2))

		obj.SetContext(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetContext'")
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

func lua_LState_SetFuncs(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2).(*lua.LTable)
		var arg2 = converter.LuaValueToGoGeneric[map[string]lua.LGFunction](L, L.Get(3))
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

func lua_LState_SetMx(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.SetMx(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetMx'")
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

func lua_LState_SetTop(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.SetTop(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetTop'")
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

func lua_LState_Status(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {

		result1 := obj.Status(L)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Status'")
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

func lua_LState_ToChannel(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToChannel(arg1)

		var lresult1 = converter.GoGenericToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToChannel'")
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

func lua_LState_XMoveTo(L *lua.LState) int {
	if obj := LuaValueToLState(L, L.Get(1)); obj != nil {
		var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

		obj.XMoveTo(L, arg2)

		return 0
	}
	L.ArgError(1, "does not 'XMoveTo'")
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

// registerLState 注册 LState 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLState(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*lua.LState](L)
	L.SetField(mt, "__metatable", lua.LString("lua.LState"))
	getter := map[string]func(L *lua.LState, obj *lua.LState) lua.LValue{
		"Dead":                 lua_LState_Dead_getter,
		"Env":                  lua_LState_Env_getter,
		"G":                    lua_LState_G_getter,
		"Options":              lua_LState_Options_getter,
		"Panic":                lua_LState_Panic_getter,
		"Parent":               lua_LState_Parent_getter,
		"ArgError":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_ArgError) },
		"Call":                 func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Call) },
		"CallByParam":          func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CallByParam) },
		"CallMeta":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CallMeta) },
		"CheckAny":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CheckAny) },
		"CheckBool":            func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CheckBool) },
		"CheckChannel":         func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CheckChannel) },
		"CheckFunction":        func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CheckFunction) },
		"CheckInt":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CheckInt) },
		"CheckInt64":           func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CheckInt64) },
		"CheckNumber":          func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CheckNumber) },
		"CheckOption":          func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CheckOption) },
		"CheckString":          func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CheckString) },
		"CheckTable":           func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CheckTable) },
		"CheckThread":          func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CheckThread) },
		"CheckType":            func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CheckType) },
		"CheckTypes":           func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CheckTypes) },
		"CheckUserData":        func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CheckUserData) },
		"Close":                func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Close) },
		"Concat":               func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Concat) },
		"Context":              func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Context) },
		"CreateTable":          func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_CreateTable) },
		"DoFile":               func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_DoFile) },
		"DoString":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_DoString) },
		"Equal":                func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Equal) },
		"Error":                func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Error) },
		"FindTable":            func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_FindTable) },
		"ForEach":              func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_ForEach) },
		"GPCall":               func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_GPCall) },
		"Get":                  func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Get) },
		"GetFEnv":              func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_GetFEnv) },
		"GetField":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_GetField) },
		"GetGlobal":            func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_GetGlobal) },
		"GetInfo":              func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_GetInfo) },
		"GetLocal":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_GetLocal) },
		"GetMetaField":         func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_GetMetaField) },
		"GetMetatable":         func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_GetMetatable) },
		"GetStack":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_GetStack) },
		"GetTable":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_GetTable) },
		"GetTop":               func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_GetTop) },
		"GetTypeMetatable":     func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_GetTypeMetatable) },
		"GetUpvalue":           func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_GetUpvalue) },
		"Insert":               func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Insert) },
		"IsClosed":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_IsClosed) },
		"LessThan":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_LessThan) },
		"Load":                 func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Load) },
		"LoadFile":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_LoadFile) },
		"LoadString":           func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_LoadString) },
		"NewClosure":           func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_NewClosure) },
		"NewFunction":          func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_NewFunction) },
		"NewFunctionFromProto": func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_NewFunctionFromProto) },
		"NewTable":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_NewTable) },
		"NewThread":            func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_NewThread) },
		"NewTypeMetatable":     func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_NewTypeMetatable) },
		"NewUserData":          func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_NewUserData) },
		"Next":                 func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Next) },
		"ObjLen":               func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_ObjLen) },
		"OpenLibs":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_OpenLibs) },
		"OptBool":              func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_OptBool) },
		"OptChannel":           func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_OptChannel) },
		"OptFunction":          func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_OptFunction) },
		"OptInt":               func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_OptInt) },
		"OptInt64":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_OptInt64) },
		"OptNumber":            func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_OptNumber) },
		"OptString":            func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_OptString) },
		"OptTable":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_OptTable) },
		"OptUserData":          func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_OptUserData) },
		"PCall":                func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_PCall) },
		"Pop":                  func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Pop) },
		"PreloadModule":        func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_PreloadModule) },
		"Push":                 func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Push) },
		"RaiseError":           func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_RaiseError) },
		"RawEqual":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_RawEqual) },
		"RawGet":               func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_RawGet) },
		"RawGetInt":            func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_RawGetInt) },
		"RawSet":               func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_RawSet) },
		"RawSetInt":            func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_RawSetInt) },
		"Register":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Register) },
		"RegisterModule":       func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_RegisterModule) },
		"Remove":               func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Remove) },
		"RemoveCallerFrame":    func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_RemoveCallerFrame) },
		"RemoveContext":        func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_RemoveContext) },
		"Replace":              func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Replace) },
		"Resume":               func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Resume) },
		"SetContext":           func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_SetContext) },
		"SetFEnv":              func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_SetFEnv) },
		"SetField":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_SetField) },
		"SetFuncs":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_SetFuncs) },
		"SetGlobal":            func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_SetGlobal) },
		"SetLocal":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_SetLocal) },
		"SetMetatable":         func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_SetMetatable) },
		"SetMx":                func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_SetMx) },
		"SetTable":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_SetTable) },
		"SetTop":               func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_SetTop) },
		"SetUpvalue":           func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_SetUpvalue) },
		"Status":               func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Status) },
		"String":               func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_String) },
		"ToBool":               func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_ToBool) },
		"ToChannel":            func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_ToChannel) },
		"ToFunction":           func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_ToFunction) },
		"ToInt":                func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_ToInt) },
		"ToInt64":              func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_ToInt64) },
		"ToNumber":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_ToNumber) },
		"ToString":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_ToString) },
		"ToStringMeta":         func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_ToStringMeta) },
		"ToTable":              func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_ToTable) },
		"ToThread":             func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_ToThread) },
		"ToUserData":           func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_ToUserData) },
		"Type":                 func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Type) },
		"TypeError":            func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_TypeError) },
		"Where":                func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Where) },
		"XMoveTo":              func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_XMoveTo) },
		"Yield":                func(L *lua.LState, obj *lua.LState) lua.LValue { return L.NewFunction(lua_LState_Yield) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLState)))

	setter := map[string]func(L *lua.LState, obj *lua.LState, idx int) int{
		"Dead":    lua_LState_Dead_setter,
		"Env":     lua_LState_Env_setter,
		"G":       lua_LState_G_setter,
		"Options": lua_LState_Options_setter,
		"Panic":   lua_LState_Panic_setter,
		"Parent":  lua_LState_Parent_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLState)))

	// 注册构造方法
	creatorFunc := func() *lua.LState { return new(lua.LState) }
	convertFunc := LStateToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LState"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.LState](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.LString](L, lv)
}

// LStringToLuaValue 将 Go *lua.LString 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LStringToLuaValue(L *lua.LState, obj *lua.LString) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_LString_Format(L *lua.LState) int {
	if obj := LuaValueToLString(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoGeneric[fmt.State](L, L.Get(2))
		var arg2 = (rune)(lua.LVAsNumber(L.Get(3)))

		obj.Format(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Format'")
	return 0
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

// registerLString 注册 LString 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLString(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*lua.LString](L)
	L.SetField(mt, "__metatable", lua.LString("lua.LString"))
	getter := map[string]func(L *lua.LState, obj *lua.LString) lua.LValue{
		"Format": func(L *lua.LState, obj *lua.LString) lua.LValue { return L.NewFunction(lua_LString_Format) },
		"String": func(L *lua.LState, obj *lua.LString) lua.LValue { return L.NewFunction(lua_LString_String) },
		"Type":   func(L *lua.LState, obj *lua.LString) lua.LValue { return L.NewFunction(lua_LString_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLString)))

	setter := map[string]func(L *lua.LState, obj *lua.LString, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLString)))

	// 注册构造方法
	creatorFunc := func() *lua.LString { return new(lua.LString) }
	convertFunc := LStringToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LString"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.LString](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.LTable](L, lv)
}

// LTableToLuaValue 将 Go *lua.LTable 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LTableToLuaValue(L *lua.LState, obj *lua.LTable) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_LTable_Metatable_getter 获取 LTable.Metatable 字段值
// Lua 用法: local value = obj.Metatable
func lua_LTable_Metatable_getter(L *lua.LState, obj *lua.LTable) lua.LValue {
	var Metatable = obj.Metatable
	return Metatable
}

// lua_LTable_Metatable_setter 设置 LTable.Metatable 字段值
// Lua 用法: obj.Metatable = value
func lua_LTable_Metatable_setter(L *lua.LState, obj *lua.LTable, index int) int {
	var Metatable = L.Get(index)
	obj.Metatable = Metatable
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

func lua_LTable_ForEach(L *lua.LState) int {
	if obj := LuaValueToLTable(L, L.Get(1)); obj != nil {
		var arg1 func(lua.LValue, lua.LValue)
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			isAsync := converter.IsAsyncFunction(value)
			arg1 = func(a1 lua.LValue, a2 lua.LValue) {
				L, value := L, value
				if isAsync {
					main, thread := L, converter.GetLState(L)
					threadFn := converter.NewFunction(L, value)
					defer converter.PutLState(main, thread)
					L, value = thread, threadFn
				}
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

// registerLTable 注册 LTable 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLTable(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*lua.LTable](L)
	L.SetField(mt, "__metatable", lua.LString("lua.LTable"))
	getter := map[string]func(L *lua.LState, obj *lua.LTable) lua.LValue{
		"Metatable":    lua_LTable_Metatable_getter,
		"Append":       func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_Append) },
		"ForEach":      func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_ForEach) },
		"Insert":       func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_Insert) },
		"Len":          func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_Len) },
		"MaxN":         func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_MaxN) },
		"Next":         func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_Next) },
		"RawGet":       func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_RawGet) },
		"RawGetH":      func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_RawGetH) },
		"RawGetInt":    func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_RawGetInt) },
		"RawGetString": func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_RawGetString) },
		"RawSet":       func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_RawSet) },
		"RawSetH":      func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_RawSetH) },
		"RawSetInt":    func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_RawSetInt) },
		"RawSetString": func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_RawSetString) },
		"Remove":       func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_Remove) },
		"String":       func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_String) },
		"Type":         func(L *lua.LState, obj *lua.LTable) lua.LValue { return L.NewFunction(lua_LTable_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLTable)))

	setter := map[string]func(L *lua.LState, obj *lua.LTable, idx int) int{
		"Metatable": lua_LTable_Metatable_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLTable)))

	// 注册构造方法
	creatorFunc := func() *lua.LTable { return new(lua.LTable) }
	convertFunc := LTableToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LTable"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.LTable](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.LUserData](L, lv)
}

// LUserDataToLuaValue 将 Go *lua.LUserData 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LUserDataToLuaValue(L *lua.LState, obj *lua.LUserData) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_LUserData_Env_getter 获取 LUserData.Env 字段值
// Lua 用法: local value = obj.Env
func lua_LUserData_Env_getter(L *lua.LState, obj *lua.LUserData) lua.LValue {
	var Env = obj.Env
	return Env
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
func lua_LUserData_Metatable_getter(L *lua.LState, obj *lua.LUserData) lua.LValue {
	var Metatable = obj.Metatable
	return Metatable
}

// lua_LUserData_Metatable_setter 设置 LUserData.Metatable 字段值
// Lua 用法: obj.Metatable = value
func lua_LUserData_Metatable_setter(L *lua.LState, obj *lua.LUserData, index int) int {
	var Metatable = L.Get(index)
	obj.Metatable = Metatable
	return 0
}

// lua_LUserData_Value_getter 获取 LUserData.Value 字段值
// Lua 用法: local value = obj.Value
func lua_LUserData_Value_getter(L *lua.LState, obj *lua.LUserData) lua.LValue {
	var Value = converter.GoGenericToLuaValue(L, obj.Value)
	return Value
}

// lua_LUserData_Value_setter 设置 LUserData.Value 字段值
// Lua 用法: obj.Value = value
func lua_LUserData_Value_setter(L *lua.LState, obj *lua.LUserData, index int) int {
	var Value = converter.LuaValueToGoGeneric[any](L, L.Get(index))
	obj.Value = Value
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

	mt := converter.RegisterTypeMetatable[*lua.LUserData](L)
	L.SetField(mt, "__metatable", lua.LString("lua.LUserData"))
	getter := map[string]func(L *lua.LState, obj *lua.LUserData) lua.LValue{
		"Env":       lua_LUserData_Env_getter,
		"Metatable": lua_LUserData_Metatable_getter,
		"Value":     lua_LUserData_Value_getter,
		"String":    func(L *lua.LState, obj *lua.LUserData) lua.LValue { return L.NewFunction(lua_LUserData_String) },
		"Type":      func(L *lua.LState, obj *lua.LUserData) lua.LValue { return L.NewFunction(lua_LUserData_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLUserData)))

	setter := map[string]func(L *lua.LState, obj *lua.LUserData, idx int) int{
		"Env":       lua_LUserData_Env_setter,
		"Metatable": lua_LUserData_Metatable_setter,
		"Value":     lua_LUserData_Value_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLUserData)))

	// 注册构造方法
	creatorFunc := func() *lua.LUserData { return new(lua.LUserData) }
	convertFunc := LUserDataToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LUserData"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.LUserData](L) }))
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
	return converter.LuaValueToGoGeneric[lua.LValue](L, lv)
}

// LValueToLuaValue 将 Go lua.LValue 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LValueToLuaValue(L *lua.LState, obj lua.LValue) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[lua.LValue](L)
	L.SetField(mt, "__metatable", lua.LString("lua.LValue"))
	getter := map[string]func(L *lua.LState, obj lua.LValue) lua.LValue{
		"String": func(L *lua.LState, obj lua.LValue) lua.LValue { return L.NewFunction(lua_LValue_String) },
		"Type":   func(L *lua.LState, obj lua.LValue) lua.LValue { return L.NewFunction(lua_LValue_Type) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLValue)))

	setter := map[string]func(L *lua.LState, obj lua.LValue, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLValue)))

	// 注册构造方法
	creatorFunc := func() lua.LValue { return nil }
	convertFunc := LValueToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LValue"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[lua.LValue](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.LValueType](L, lv)
}

// LValueTypeToLuaValue 将 Go *lua.LValueType 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LValueTypeToLuaValue(L *lua.LState, obj *lua.LValueType) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

	mt := converter.RegisterTypeMetatable[*lua.LValueType](L)
	L.SetField(mt, "__metatable", lua.LString("lua.LValueType"))
	getter := map[string]func(L *lua.LState, obj *lua.LValueType) lua.LValue{
		"String": func(L *lua.LState, obj *lua.LValueType) lua.LValue { return L.NewFunction(lua_LValueType_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLValueType)))

	setter := map[string]func(L *lua.LState, obj *lua.LValueType, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLValueType)))

	// 注册构造方法
	creatorFunc := func() *lua.LValueType { return new(lua.LValueType) }
	convertFunc := LValueTypeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("LValueType"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.LValueType](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.Options](L, lv)
}

// OptionsToLuaValue 将 Go *lua.Options 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func OptionsToLuaValue(L *lua.LState, obj *lua.Options) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Options_CallStackSize_getter 获取 Options.CallStackSize 字段值
// Lua 用法: local value = obj.CallStackSize
func lua_Options_CallStackSize_getter(L *lua.LState, obj *lua.Options) lua.LValue {
	var CallStackSize = lua.LNumber(obj.CallStackSize)
	return CallStackSize
}

// lua_Options_CallStackSize_setter 设置 Options.CallStackSize 字段值
// Lua 用法: obj.CallStackSize = value
func lua_Options_CallStackSize_setter(L *lua.LState, obj *lua.Options, index int) int {
	var CallStackSize = (int)(lua.LVAsNumber(L.Get(index)))
	obj.CallStackSize = CallStackSize
	return 0
}

// lua_Options_IncludeGoStackTrace_getter 获取 Options.IncludeGoStackTrace 字段值
// Lua 用法: local value = obj.IncludeGoStackTrace
func lua_Options_IncludeGoStackTrace_getter(L *lua.LState, obj *lua.Options) lua.LValue {
	var IncludeGoStackTrace = lua.LBool(obj.IncludeGoStackTrace)
	return IncludeGoStackTrace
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
func lua_Options_MinimizeStackMemory_getter(L *lua.LState, obj *lua.Options) lua.LValue {
	var MinimizeStackMemory = lua.LBool(obj.MinimizeStackMemory)
	return MinimizeStackMemory
}

// lua_Options_MinimizeStackMemory_setter 设置 Options.MinimizeStackMemory 字段值
// Lua 用法: obj.MinimizeStackMemory = value
func lua_Options_MinimizeStackMemory_setter(L *lua.LState, obj *lua.Options, index int) int {
	var MinimizeStackMemory = (bool)(lua.LVAsBool(L.Get(index)))
	obj.MinimizeStackMemory = MinimizeStackMemory
	return 0
}

// lua_Options_RegistryGrowStep_getter 获取 Options.RegistryGrowStep 字段值
// Lua 用法: local value = obj.RegistryGrowStep
func lua_Options_RegistryGrowStep_getter(L *lua.LState, obj *lua.Options) lua.LValue {
	var RegistryGrowStep = lua.LNumber(obj.RegistryGrowStep)
	return RegistryGrowStep
}

// lua_Options_RegistryGrowStep_setter 设置 Options.RegistryGrowStep 字段值
// Lua 用法: obj.RegistryGrowStep = value
func lua_Options_RegistryGrowStep_setter(L *lua.LState, obj *lua.Options, index int) int {
	var RegistryGrowStep = (int)(lua.LVAsNumber(L.Get(index)))
	obj.RegistryGrowStep = RegistryGrowStep
	return 0
}

// lua_Options_RegistryMaxSize_getter 获取 Options.RegistryMaxSize 字段值
// Lua 用法: local value = obj.RegistryMaxSize
func lua_Options_RegistryMaxSize_getter(L *lua.LState, obj *lua.Options) lua.LValue {
	var RegistryMaxSize = lua.LNumber(obj.RegistryMaxSize)
	return RegistryMaxSize
}

// lua_Options_RegistryMaxSize_setter 设置 Options.RegistryMaxSize 字段值
// Lua 用法: obj.RegistryMaxSize = value
func lua_Options_RegistryMaxSize_setter(L *lua.LState, obj *lua.Options, index int) int {
	var RegistryMaxSize = (int)(lua.LVAsNumber(L.Get(index)))
	obj.RegistryMaxSize = RegistryMaxSize
	return 0
}

// lua_Options_RegistrySize_getter 获取 Options.RegistrySize 字段值
// Lua 用法: local value = obj.RegistrySize
func lua_Options_RegistrySize_getter(L *lua.LState, obj *lua.Options) lua.LValue {
	var RegistrySize = lua.LNumber(obj.RegistrySize)
	return RegistrySize
}

// lua_Options_RegistrySize_setter 设置 Options.RegistrySize 字段值
// Lua 用法: obj.RegistrySize = value
func lua_Options_RegistrySize_setter(L *lua.LState, obj *lua.Options, index int) int {
	var RegistrySize = (int)(lua.LVAsNumber(L.Get(index)))
	obj.RegistrySize = RegistrySize
	return 0
}

// lua_Options_SkipOpenLibs_getter 获取 Options.SkipOpenLibs 字段值
// Lua 用法: local value = obj.SkipOpenLibs
func lua_Options_SkipOpenLibs_getter(L *lua.LState, obj *lua.Options) lua.LValue {
	var SkipOpenLibs = lua.LBool(obj.SkipOpenLibs)
	return SkipOpenLibs
}

// lua_Options_SkipOpenLibs_setter 设置 Options.SkipOpenLibs 字段值
// Lua 用法: obj.SkipOpenLibs = value
func lua_Options_SkipOpenLibs_setter(L *lua.LState, obj *lua.Options, index int) int {
	var SkipOpenLibs = (bool)(lua.LVAsBool(L.Get(index)))
	obj.SkipOpenLibs = SkipOpenLibs
	return 0
}

// registerOptions 注册 Options 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerOptions(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*lua.Options](L)
	L.SetField(mt, "__metatable", lua.LString("lua.Options"))
	getter := map[string]func(L *lua.LState, obj *lua.Options) lua.LValue{
		"CallStackSize":       lua_Options_CallStackSize_getter,
		"IncludeGoStackTrace": lua_Options_IncludeGoStackTrace_getter,
		"MinimizeStackMemory": lua_Options_MinimizeStackMemory_getter,
		"RegistryGrowStep":    lua_Options_RegistryGrowStep_getter,
		"RegistryMaxSize":     lua_Options_RegistryMaxSize_getter,
		"RegistrySize":        lua_Options_RegistrySize_getter,
		"SkipOpenLibs":        lua_Options_SkipOpenLibs_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToOptions)))

	setter := map[string]func(L *lua.LState, obj *lua.Options, idx int) int{
		"CallStackSize":       lua_Options_CallStackSize_setter,
		"IncludeGoStackTrace": lua_Options_IncludeGoStackTrace_setter,
		"MinimizeStackMemory": lua_Options_MinimizeStackMemory_setter,
		"RegistryGrowStep":    lua_Options_RegistryGrowStep_setter,
		"RegistryMaxSize":     lua_Options_RegistryMaxSize_setter,
		"RegistrySize":        lua_Options_RegistrySize_setter,
		"SkipOpenLibs":        lua_Options_SkipOpenLibs_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToOptions)))

	// 注册构造方法
	creatorFunc := func() *lua.Options { return new(lua.Options) }
	convertFunc := OptionsToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Options"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.Options](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.P](L, lv)
}

// PToLuaValue 将 Go *lua.P 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func PToLuaValue(L *lua.LState, obj *lua.P) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_P_Fn_getter 获取 P.Fn 字段值
// Lua 用法: local value = obj.Fn
func lua_P_Fn_getter(L *lua.LState, obj *lua.P) lua.LValue {
	var Fn = obj.Fn
	return Fn
}

// lua_P_Fn_setter 设置 P.Fn 字段值
// Lua 用法: obj.Fn = value
func lua_P_Fn_setter(L *lua.LState, obj *lua.P, index int) int {
	var Fn = L.Get(index)
	obj.Fn = Fn
	return 0
}

// lua_P_Handler_getter 获取 P.Handler 字段值
// Lua 用法: local value = obj.Handler
func lua_P_Handler_getter(L *lua.LState, obj *lua.P) lua.LValue {
	var Handler = obj.Handler
	return Handler
}

// lua_P_Handler_setter 设置 P.Handler 字段值
// Lua 用法: obj.Handler = value
func lua_P_Handler_setter(L *lua.LState, obj *lua.P, index int) int {
	var Handler = L.Get(index).(*lua.LFunction)
	obj.Handler = Handler
	return 0
}

// lua_P_NRet_getter 获取 P.NRet 字段值
// Lua 用法: local value = obj.NRet
func lua_P_NRet_getter(L *lua.LState, obj *lua.P) lua.LValue {
	var NRet = lua.LNumber(obj.NRet)
	return NRet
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
func lua_P_Protect_getter(L *lua.LState, obj *lua.P) lua.LValue {
	var Protect = lua.LBool(obj.Protect)
	return Protect
}

// lua_P_Protect_setter 设置 P.Protect 字段值
// Lua 用法: obj.Protect = value
func lua_P_Protect_setter(L *lua.LState, obj *lua.P, index int) int {
	var Protect = (bool)(lua.LVAsBool(L.Get(index)))
	obj.Protect = Protect
	return 0
}

// registerP 注册 P 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerP(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*lua.P](L)
	L.SetField(mt, "__metatable", lua.LString("lua.P"))
	getter := map[string]func(L *lua.LState, obj *lua.P) lua.LValue{
		"Fn":      lua_P_Fn_getter,
		"Handler": lua_P_Handler_getter,
		"NRet":    lua_P_NRet_getter,
		"Protect": lua_P_Protect_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToP)))

	setter := map[string]func(L *lua.LState, obj *lua.P, idx int) int{
		"Fn":      lua_P_Fn_setter,
		"Handler": lua_P_Handler_setter,
		"NRet":    lua_P_NRet_setter,
		"Protect": lua_P_Protect_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToP)))

	// 注册构造方法
	creatorFunc := func() *lua.P { return new(lua.P) }
	convertFunc := PToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("P"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.P](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.ResumeState](L, lv)
}

// ResumeStateToLuaValue 将 Go *lua.ResumeState 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ResumeStateToLuaValue(L *lua.LState, obj *lua.ResumeState) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// registerResumeState 注册 ResumeState 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerResumeState(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*lua.ResumeState](L)
	L.SetField(mt, "__metatable", lua.LString("lua.ResumeState"))
	getter := map[string]func(L *lua.LState, obj *lua.ResumeState) lua.LValue{}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToResumeState)))

	setter := map[string]func(L *lua.LState, obj *lua.ResumeState, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToResumeState)))

	// 注册构造方法
	creatorFunc := func() *lua.ResumeState { return new(lua.ResumeState) }
	convertFunc := ResumeStateToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ResumeState"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.ResumeState](L) }))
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
	return converter.LuaValueToGoGeneric[*lua.Upvalue](L, lv)
}

// UpvalueToLuaValue 将 Go *lua.Upvalue 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func UpvalueToLuaValue(L *lua.LState, obj *lua.Upvalue) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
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

func lua_Upvalue_SetValue(L *lua.LState) int {
	if obj := LuaValueToUpvalue(L, L.Get(1)); obj != nil {
		var arg1 = L.Get(2)

		obj.SetValue(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetValue'")
	return 0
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

// registerUpvalue 注册 Upvalue 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerUpvalue(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*lua.Upvalue](L)
	L.SetField(mt, "__metatable", lua.LString("lua.Upvalue"))
	getter := map[string]func(L *lua.LState, obj *lua.Upvalue) lua.LValue{
		"Close":    func(L *lua.LState, obj *lua.Upvalue) lua.LValue { return L.NewFunction(lua_Upvalue_Close) },
		"IsClosed": func(L *lua.LState, obj *lua.Upvalue) lua.LValue { return L.NewFunction(lua_Upvalue_IsClosed) },
		"SetValue": func(L *lua.LState, obj *lua.Upvalue) lua.LValue { return L.NewFunction(lua_Upvalue_SetValue) },
		"Value":    func(L *lua.LState, obj *lua.Upvalue) lua.LValue { return L.NewFunction(lua_Upvalue_Value) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToUpvalue)))

	setter := map[string]func(L *lua.LState, obj *lua.Upvalue, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToUpvalue)))

	// 注册构造方法
	creatorFunc := func() *lua.Upvalue { return new(lua.Upvalue) }
	convertFunc := UpvalueToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Upvalue"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*lua.Upvalue](L) }))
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
			var gv = converter.LuaValueToGoGeneric[ast.Stmt](L, tb.RawGetInt(i))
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

	result1 := lua.OpenBase(L)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenChannel(L *lua.LState) int {

	result1 := lua.OpenChannel(L)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenCoroutine(L *lua.LState) int {

	result1 := lua.OpenCoroutine(L)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenDebug(L *lua.LState) int {

	result1 := lua.OpenDebug(L)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenIo(L *lua.LState) int {

	result1 := lua.OpenIo(L)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenMath(L *lua.LState) int {

	result1 := lua.OpenMath(L)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenOs(L *lua.LState) int {

	result1 := lua.OpenOs(L)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenPackage(L *lua.LState) int {

	result1 := lua.OpenPackage(L)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenString(L *lua.LState) int {

	result1 := lua.OpenString(L)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_OpenTable(L *lua.LState) int {

	result1 := lua.OpenTable(L)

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
func lua_CallStackSize_getter(L *lua.LState) lua.LValue {
	var CallStackSize = lua.LNumber(lua.CallStackSize)
	return CallStackSize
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
func lua_CompatVarArg_getter(L *lua.LState) lua.LValue {
	var CompatVarArg = lua.LBool(lua.CompatVarArg)
	return CompatVarArg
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
func lua_FieldsPerFlush_getter(L *lua.LState) lua.LValue {
	var FieldsPerFlush = lua.LNumber(lua.FieldsPerFlush)
	return FieldsPerFlush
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
func lua_LFalse_getter(L *lua.LState) lua.LValue {
	var LFalse = lua.LFalse
	return LFalse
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
func lua_LNil_getter(L *lua.LState) lua.LValue {
	var LNil = lua.LNil
	return LNil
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
func lua_LTrue_getter(L *lua.LState) lua.LValue {
	var LTrue = lua.LTrue
	return LTrue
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
func lua_LuaDirSep_getter(L *lua.LState) lua.LValue {
	var LuaDirSep = lua.LString(lua.LuaDirSep)
	return LuaDirSep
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
func lua_LuaExecDir_getter(L *lua.LState) lua.LValue {
	var LuaExecDir = lua.LString(lua.LuaExecDir)
	return LuaExecDir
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
func lua_LuaIgMark_getter(L *lua.LState) lua.LValue {
	var LuaIgMark = lua.LString(lua.LuaIgMark)
	return LuaIgMark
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
func lua_LuaLDir_getter(L *lua.LState) lua.LValue {
	var LuaLDir = lua.LString(lua.LuaLDir)
	return LuaLDir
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
func lua_LuaOS_getter(L *lua.LState) lua.LValue {
	var LuaOS = lua.LString(lua.LuaOS)
	return LuaOS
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
func lua_LuaPath_getter(L *lua.LState) lua.LValue {
	var LuaPath = lua.LString(lua.LuaPath)
	return LuaPath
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
func lua_LuaPathDefault_getter(L *lua.LState) lua.LValue {
	var LuaPathDefault = lua.LString(lua.LuaPathDefault)
	return LuaPathDefault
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
func lua_LuaPathMark_getter(L *lua.LState) lua.LValue {
	var LuaPathMark = lua.LString(lua.LuaPathMark)
	return LuaPathMark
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
func lua_LuaPathSep_getter(L *lua.LState) lua.LValue {
	var LuaPathSep = lua.LString(lua.LuaPathSep)
	return LuaPathSep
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
func lua_MaxArrayIndex_getter(L *lua.LState) lua.LValue {
	var MaxArrayIndex = lua.LNumber(lua.MaxArrayIndex)
	return MaxArrayIndex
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
func lua_MaxTableGetLoop_getter(L *lua.LState) lua.LValue {
	var MaxTableGetLoop = lua.LNumber(lua.MaxTableGetLoop)
	return MaxTableGetLoop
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
func lua_RegistryGrowStep_getter(L *lua.LState) lua.LValue {
	var RegistryGrowStep = lua.LNumber(lua.RegistryGrowStep)
	return RegistryGrowStep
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
func lua_RegistrySize_getter(L *lua.LState) lua.LValue {
	var RegistrySize = lua.LNumber(lua.RegistrySize)
	return RegistrySize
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
func lua_ApiErrorError_getter(L *lua.LState) lua.LValue {
	var ApiErrorError = lua.LNumber(lua.ApiErrorError)
	return ApiErrorError
}

// lua_ApiErrorFile_getter 获取常量 ApiErrorFile 的值
// Lua 用法: local value = mypkg.ApiErrorFile
// 注意: 常量只读，无 setter
func lua_ApiErrorFile_getter(L *lua.LState) lua.LValue {
	var ApiErrorFile = lua.LNumber(lua.ApiErrorFile)
	return ApiErrorFile
}

// lua_ApiErrorPanic_getter 获取常量 ApiErrorPanic 的值
// Lua 用法: local value = mypkg.ApiErrorPanic
// 注意: 常量只读，无 setter
func lua_ApiErrorPanic_getter(L *lua.LState) lua.LValue {
	var ApiErrorPanic = lua.LNumber(lua.ApiErrorPanic)
	return ApiErrorPanic
}

// lua_ApiErrorRun_getter 获取常量 ApiErrorRun 的值
// Lua 用法: local value = mypkg.ApiErrorRun
// 注意: 常量只读，无 setter
func lua_ApiErrorRun_getter(L *lua.LState) lua.LValue {
	var ApiErrorRun = lua.LNumber(lua.ApiErrorRun)
	return ApiErrorRun
}

// lua_ApiErrorSyntax_getter 获取常量 ApiErrorSyntax 的值
// Lua 用法: local value = mypkg.ApiErrorSyntax
// 注意: 常量只读，无 setter
func lua_ApiErrorSyntax_getter(L *lua.LState) lua.LValue {
	var ApiErrorSyntax = lua.LNumber(lua.ApiErrorSyntax)
	return ApiErrorSyntax
}

// lua_BaseLibName_getter 获取常量 BaseLibName 的值
// Lua 用法: local value = mypkg.BaseLibName
// 注意: 常量只读，无 setter
func lua_BaseLibName_getter(L *lua.LState) lua.LValue {
	var BaseLibName = lua.LString(lua.BaseLibName)
	return BaseLibName
}

// lua_ChannelLibName_getter 获取常量 ChannelLibName 的值
// Lua 用法: local value = mypkg.ChannelLibName
// 注意: 常量只读，无 setter
func lua_ChannelLibName_getter(L *lua.LState) lua.LValue {
	var ChannelLibName = lua.LString(lua.ChannelLibName)
	return ChannelLibName
}

// lua_CoroutineLibName_getter 获取常量 CoroutineLibName 的值
// Lua 用法: local value = mypkg.CoroutineLibName
// 注意: 常量只读，无 setter
func lua_CoroutineLibName_getter(L *lua.LState) lua.LValue {
	var CoroutineLibName = lua.LString(lua.CoroutineLibName)
	return CoroutineLibName
}

// lua_DebugLibName_getter 获取常量 DebugLibName 的值
// Lua 用法: local value = mypkg.DebugLibName
// 注意: 常量只读，无 setter
func lua_DebugLibName_getter(L *lua.LState) lua.LValue {
	var DebugLibName = lua.LString(lua.DebugLibName)
	return DebugLibName
}

// lua_EnvironIndex_getter 获取常量 EnvironIndex 的值
// Lua 用法: local value = mypkg.EnvironIndex
// 注意: 常量只读，无 setter
func lua_EnvironIndex_getter(L *lua.LState) lua.LValue {
	var EnvironIndex = lua.LNumber(lua.EnvironIndex)
	return EnvironIndex
}

// lua_FramesPerSegment_getter 获取常量 FramesPerSegment 的值
// Lua 用法: local value = mypkg.FramesPerSegment
// 注意: 常量只读，无 setter
func lua_FramesPerSegment_getter(L *lua.LState) lua.LValue {
	var FramesPerSegment = lua.LNumber(lua.FramesPerSegment)
	return FramesPerSegment
}

// lua_GlobalsIndex_getter 获取常量 GlobalsIndex 的值
// Lua 用法: local value = mypkg.GlobalsIndex
// 注意: 常量只读，无 setter
func lua_GlobalsIndex_getter(L *lua.LState) lua.LValue {
	var GlobalsIndex = lua.LNumber(lua.GlobalsIndex)
	return GlobalsIndex
}

// lua_IoLibName_getter 获取常量 IoLibName 的值
// Lua 用法: local value = mypkg.IoLibName
// 注意: 常量只读，无 setter
func lua_IoLibName_getter(L *lua.LState) lua.LValue {
	var IoLibName = lua.LString(lua.IoLibName)
	return IoLibName
}

// lua_LNumberBit_getter 获取常量 LNumberBit 的值
// Lua 用法: local value = mypkg.LNumberBit
// 注意: 常量只读，无 setter
func lua_LNumberBit_getter(L *lua.LState) lua.LValue {
	var LNumberBit = lua.LNumber(lua.LNumberBit)
	return LNumberBit
}

// lua_LNumberScanFormat_getter 获取常量 LNumberScanFormat 的值
// Lua 用法: local value = mypkg.LNumberScanFormat
// 注意: 常量只读，无 setter
func lua_LNumberScanFormat_getter(L *lua.LState) lua.LValue {
	var LNumberScanFormat = lua.LString(lua.LNumberScanFormat)
	return LNumberScanFormat
}

// lua_LTBool_getter 获取常量 LTBool 的值
// Lua 用法: local value = mypkg.LTBool
// 注意: 常量只读，无 setter
func lua_LTBool_getter(L *lua.LState) lua.LValue {
	var LTBool = lua.LNumber(lua.LTBool)
	return LTBool
}

// lua_LTChannel_getter 获取常量 LTChannel 的值
// Lua 用法: local value = mypkg.LTChannel
// 注意: 常量只读，无 setter
func lua_LTChannel_getter(L *lua.LState) lua.LValue {
	var LTChannel = lua.LNumber(lua.LTChannel)
	return LTChannel
}

// lua_LTFunction_getter 获取常量 LTFunction 的值
// Lua 用法: local value = mypkg.LTFunction
// 注意: 常量只读，无 setter
func lua_LTFunction_getter(L *lua.LState) lua.LValue {
	var LTFunction = lua.LNumber(lua.LTFunction)
	return LTFunction
}

// lua_LTNil_getter 获取常量 LTNil 的值
// Lua 用法: local value = mypkg.LTNil
// 注意: 常量只读，无 setter
func lua_LTNil_getter(L *lua.LState) lua.LValue {
	var LTNil = lua.LNumber(lua.LTNil)
	return LTNil
}

// lua_LTNumber_getter 获取常量 LTNumber 的值
// Lua 用法: local value = mypkg.LTNumber
// 注意: 常量只读，无 setter
func lua_LTNumber_getter(L *lua.LState) lua.LValue {
	var LTNumber = lua.LNumber(lua.LTNumber)
	return LTNumber
}

// lua_LTString_getter 获取常量 LTString 的值
// Lua 用法: local value = mypkg.LTString
// 注意: 常量只读，无 setter
func lua_LTString_getter(L *lua.LState) lua.LValue {
	var LTString = lua.LNumber(lua.LTString)
	return LTString
}

// lua_LTTable_getter 获取常量 LTTable 的值
// Lua 用法: local value = mypkg.LTTable
// 注意: 常量只读，无 setter
func lua_LTTable_getter(L *lua.LState) lua.LValue {
	var LTTable = lua.LNumber(lua.LTTable)
	return LTTable
}

// lua_LTThread_getter 获取常量 LTThread 的值
// Lua 用法: local value = mypkg.LTThread
// 注意: 常量只读，无 setter
func lua_LTThread_getter(L *lua.LState) lua.LValue {
	var LTThread = lua.LNumber(lua.LTThread)
	return LTThread
}

// lua_LTUserData_getter 获取常量 LTUserData 的值
// Lua 用法: local value = mypkg.LTUserData
// 注意: 常量只读，无 setter
func lua_LTUserData_getter(L *lua.LState) lua.LValue {
	var LTUserData = lua.LNumber(lua.LTUserData)
	return LTUserData
}

// lua_LoadLibName_getter 获取常量 LoadLibName 的值
// Lua 用法: local value = mypkg.LoadLibName
// 注意: 常量只读，无 setter
func lua_LoadLibName_getter(L *lua.LState) lua.LValue {
	var LoadLibName = lua.LString(lua.LoadLibName)
	return LoadLibName
}

// lua_LuaVersion_getter 获取常量 LuaVersion 的值
// Lua 用法: local value = mypkg.LuaVersion
// 注意: 常量只读，无 setter
func lua_LuaVersion_getter(L *lua.LState) lua.LValue {
	var LuaVersion = lua.LString(lua.LuaVersion)
	return LuaVersion
}

// lua_MathLibName_getter 获取常量 MathLibName 的值
// Lua 用法: local value = mypkg.MathLibName
// 注意: 常量只读，无 setter
func lua_MathLibName_getter(L *lua.LState) lua.LValue {
	var MathLibName = lua.LString(lua.MathLibName)
	return MathLibName
}

// lua_MultRet_getter 获取常量 MultRet 的值
// Lua 用法: local value = mypkg.MultRet
// 注意: 常量只读，无 setter
func lua_MultRet_getter(L *lua.LState) lua.LValue {
	var MultRet = lua.LNumber(lua.MultRet)
	return MultRet
}

// lua_OP_ADD_getter 获取常量 OP_ADD 的值
// Lua 用法: local value = mypkg.OP_ADD
// 注意: 常量只读，无 setter
func lua_OP_ADD_getter(L *lua.LState) lua.LValue {
	var OP_ADD = lua.LNumber(lua.OP_ADD)
	return OP_ADD
}

// lua_OP_CALL_getter 获取常量 OP_CALL 的值
// Lua 用法: local value = mypkg.OP_CALL
// 注意: 常量只读，无 setter
func lua_OP_CALL_getter(L *lua.LState) lua.LValue {
	var OP_CALL = lua.LNumber(lua.OP_CALL)
	return OP_CALL
}

// lua_OP_CLOSE_getter 获取常量 OP_CLOSE 的值
// Lua 用法: local value = mypkg.OP_CLOSE
// 注意: 常量只读，无 setter
func lua_OP_CLOSE_getter(L *lua.LState) lua.LValue {
	var OP_CLOSE = lua.LNumber(lua.OP_CLOSE)
	return OP_CLOSE
}

// lua_OP_CLOSURE_getter 获取常量 OP_CLOSURE 的值
// Lua 用法: local value = mypkg.OP_CLOSURE
// 注意: 常量只读，无 setter
func lua_OP_CLOSURE_getter(L *lua.LState) lua.LValue {
	var OP_CLOSURE = lua.LNumber(lua.OP_CLOSURE)
	return OP_CLOSURE
}

// lua_OP_CONCAT_getter 获取常量 OP_CONCAT 的值
// Lua 用法: local value = mypkg.OP_CONCAT
// 注意: 常量只读，无 setter
func lua_OP_CONCAT_getter(L *lua.LState) lua.LValue {
	var OP_CONCAT = lua.LNumber(lua.OP_CONCAT)
	return OP_CONCAT
}

// lua_OP_DIV_getter 获取常量 OP_DIV 的值
// Lua 用法: local value = mypkg.OP_DIV
// 注意: 常量只读，无 setter
func lua_OP_DIV_getter(L *lua.LState) lua.LValue {
	var OP_DIV = lua.LNumber(lua.OP_DIV)
	return OP_DIV
}

// lua_OP_EQ_getter 获取常量 OP_EQ 的值
// Lua 用法: local value = mypkg.OP_EQ
// 注意: 常量只读，无 setter
func lua_OP_EQ_getter(L *lua.LState) lua.LValue {
	var OP_EQ = lua.LNumber(lua.OP_EQ)
	return OP_EQ
}

// lua_OP_FORLOOP_getter 获取常量 OP_FORLOOP 的值
// Lua 用法: local value = mypkg.OP_FORLOOP
// 注意: 常量只读，无 setter
func lua_OP_FORLOOP_getter(L *lua.LState) lua.LValue {
	var OP_FORLOOP = lua.LNumber(lua.OP_FORLOOP)
	return OP_FORLOOP
}

// lua_OP_FORPREP_getter 获取常量 OP_FORPREP 的值
// Lua 用法: local value = mypkg.OP_FORPREP
// 注意: 常量只读，无 setter
func lua_OP_FORPREP_getter(L *lua.LState) lua.LValue {
	var OP_FORPREP = lua.LNumber(lua.OP_FORPREP)
	return OP_FORPREP
}

// lua_OP_GETGLOBAL_getter 获取常量 OP_GETGLOBAL 的值
// Lua 用法: local value = mypkg.OP_GETGLOBAL
// 注意: 常量只读，无 setter
func lua_OP_GETGLOBAL_getter(L *lua.LState) lua.LValue {
	var OP_GETGLOBAL = lua.LNumber(lua.OP_GETGLOBAL)
	return OP_GETGLOBAL
}

// lua_OP_GETTABLE_getter 获取常量 OP_GETTABLE 的值
// Lua 用法: local value = mypkg.OP_GETTABLE
// 注意: 常量只读，无 setter
func lua_OP_GETTABLE_getter(L *lua.LState) lua.LValue {
	var OP_GETTABLE = lua.LNumber(lua.OP_GETTABLE)
	return OP_GETTABLE
}

// lua_OP_GETTABLEKS_getter 获取常量 OP_GETTABLEKS 的值
// Lua 用法: local value = mypkg.OP_GETTABLEKS
// 注意: 常量只读，无 setter
func lua_OP_GETTABLEKS_getter(L *lua.LState) lua.LValue {
	var OP_GETTABLEKS = lua.LNumber(lua.OP_GETTABLEKS)
	return OP_GETTABLEKS
}

// lua_OP_GETUPVAL_getter 获取常量 OP_GETUPVAL 的值
// Lua 用法: local value = mypkg.OP_GETUPVAL
// 注意: 常量只读，无 setter
func lua_OP_GETUPVAL_getter(L *lua.LState) lua.LValue {
	var OP_GETUPVAL = lua.LNumber(lua.OP_GETUPVAL)
	return OP_GETUPVAL
}

// lua_OP_JMP_getter 获取常量 OP_JMP 的值
// Lua 用法: local value = mypkg.OP_JMP
// 注意: 常量只读，无 setter
func lua_OP_JMP_getter(L *lua.LState) lua.LValue {
	var OP_JMP = lua.LNumber(lua.OP_JMP)
	return OP_JMP
}

// lua_OP_LE_getter 获取常量 OP_LE 的值
// Lua 用法: local value = mypkg.OP_LE
// 注意: 常量只读，无 setter
func lua_OP_LE_getter(L *lua.LState) lua.LValue {
	var OP_LE = lua.LNumber(lua.OP_LE)
	return OP_LE
}

// lua_OP_LEN_getter 获取常量 OP_LEN 的值
// Lua 用法: local value = mypkg.OP_LEN
// 注意: 常量只读，无 setter
func lua_OP_LEN_getter(L *lua.LState) lua.LValue {
	var OP_LEN = lua.LNumber(lua.OP_LEN)
	return OP_LEN
}

// lua_OP_LOADBOOL_getter 获取常量 OP_LOADBOOL 的值
// Lua 用法: local value = mypkg.OP_LOADBOOL
// 注意: 常量只读，无 setter
func lua_OP_LOADBOOL_getter(L *lua.LState) lua.LValue {
	var OP_LOADBOOL = lua.LNumber(lua.OP_LOADBOOL)
	return OP_LOADBOOL
}

// lua_OP_LOADK_getter 获取常量 OP_LOADK 的值
// Lua 用法: local value = mypkg.OP_LOADK
// 注意: 常量只读，无 setter
func lua_OP_LOADK_getter(L *lua.LState) lua.LValue {
	var OP_LOADK = lua.LNumber(lua.OP_LOADK)
	return OP_LOADK
}

// lua_OP_LOADNIL_getter 获取常量 OP_LOADNIL 的值
// Lua 用法: local value = mypkg.OP_LOADNIL
// 注意: 常量只读，无 setter
func lua_OP_LOADNIL_getter(L *lua.LState) lua.LValue {
	var OP_LOADNIL = lua.LNumber(lua.OP_LOADNIL)
	return OP_LOADNIL
}

// lua_OP_LT_getter 获取常量 OP_LT 的值
// Lua 用法: local value = mypkg.OP_LT
// 注意: 常量只读，无 setter
func lua_OP_LT_getter(L *lua.LState) lua.LValue {
	var OP_LT = lua.LNumber(lua.OP_LT)
	return OP_LT
}

// lua_OP_MOD_getter 获取常量 OP_MOD 的值
// Lua 用法: local value = mypkg.OP_MOD
// 注意: 常量只读，无 setter
func lua_OP_MOD_getter(L *lua.LState) lua.LValue {
	var OP_MOD = lua.LNumber(lua.OP_MOD)
	return OP_MOD
}

// lua_OP_MOVE_getter 获取常量 OP_MOVE 的值
// Lua 用法: local value = mypkg.OP_MOVE
// 注意: 常量只读，无 setter
func lua_OP_MOVE_getter(L *lua.LState) lua.LValue {
	var OP_MOVE = lua.LNumber(lua.OP_MOVE)
	return OP_MOVE
}

// lua_OP_MOVEN_getter 获取常量 OP_MOVEN 的值
// Lua 用法: local value = mypkg.OP_MOVEN
// 注意: 常量只读，无 setter
func lua_OP_MOVEN_getter(L *lua.LState) lua.LValue {
	var OP_MOVEN = lua.LNumber(lua.OP_MOVEN)
	return OP_MOVEN
}

// lua_OP_MUL_getter 获取常量 OP_MUL 的值
// Lua 用法: local value = mypkg.OP_MUL
// 注意: 常量只读，无 setter
func lua_OP_MUL_getter(L *lua.LState) lua.LValue {
	var OP_MUL = lua.LNumber(lua.OP_MUL)
	return OP_MUL
}

// lua_OP_NEWTABLE_getter 获取常量 OP_NEWTABLE 的值
// Lua 用法: local value = mypkg.OP_NEWTABLE
// 注意: 常量只读，无 setter
func lua_OP_NEWTABLE_getter(L *lua.LState) lua.LValue {
	var OP_NEWTABLE = lua.LNumber(lua.OP_NEWTABLE)
	return OP_NEWTABLE
}

// lua_OP_NOP_getter 获取常量 OP_NOP 的值
// Lua 用法: local value = mypkg.OP_NOP
// 注意: 常量只读，无 setter
func lua_OP_NOP_getter(L *lua.LState) lua.LValue {
	var OP_NOP = lua.LNumber(lua.OP_NOP)
	return OP_NOP
}

// lua_OP_NOT_getter 获取常量 OP_NOT 的值
// Lua 用法: local value = mypkg.OP_NOT
// 注意: 常量只读，无 setter
func lua_OP_NOT_getter(L *lua.LState) lua.LValue {
	var OP_NOT = lua.LNumber(lua.OP_NOT)
	return OP_NOT
}

// lua_OP_POW_getter 获取常量 OP_POW 的值
// Lua 用法: local value = mypkg.OP_POW
// 注意: 常量只读，无 setter
func lua_OP_POW_getter(L *lua.LState) lua.LValue {
	var OP_POW = lua.LNumber(lua.OP_POW)
	return OP_POW
}

// lua_OP_RETURN_getter 获取常量 OP_RETURN 的值
// Lua 用法: local value = mypkg.OP_RETURN
// 注意: 常量只读，无 setter
func lua_OP_RETURN_getter(L *lua.LState) lua.LValue {
	var OP_RETURN = lua.LNumber(lua.OP_RETURN)
	return OP_RETURN
}

// lua_OP_SELF_getter 获取常量 OP_SELF 的值
// Lua 用法: local value = mypkg.OP_SELF
// 注意: 常量只读，无 setter
func lua_OP_SELF_getter(L *lua.LState) lua.LValue {
	var OP_SELF = lua.LNumber(lua.OP_SELF)
	return OP_SELF
}

// lua_OP_SETGLOBAL_getter 获取常量 OP_SETGLOBAL 的值
// Lua 用法: local value = mypkg.OP_SETGLOBAL
// 注意: 常量只读，无 setter
func lua_OP_SETGLOBAL_getter(L *lua.LState) lua.LValue {
	var OP_SETGLOBAL = lua.LNumber(lua.OP_SETGLOBAL)
	return OP_SETGLOBAL
}

// lua_OP_SETLIST_getter 获取常量 OP_SETLIST 的值
// Lua 用法: local value = mypkg.OP_SETLIST
// 注意: 常量只读，无 setter
func lua_OP_SETLIST_getter(L *lua.LState) lua.LValue {
	var OP_SETLIST = lua.LNumber(lua.OP_SETLIST)
	return OP_SETLIST
}

// lua_OP_SETTABLE_getter 获取常量 OP_SETTABLE 的值
// Lua 用法: local value = mypkg.OP_SETTABLE
// 注意: 常量只读，无 setter
func lua_OP_SETTABLE_getter(L *lua.LState) lua.LValue {
	var OP_SETTABLE = lua.LNumber(lua.OP_SETTABLE)
	return OP_SETTABLE
}

// lua_OP_SETTABLEKS_getter 获取常量 OP_SETTABLEKS 的值
// Lua 用法: local value = mypkg.OP_SETTABLEKS
// 注意: 常量只读，无 setter
func lua_OP_SETTABLEKS_getter(L *lua.LState) lua.LValue {
	var OP_SETTABLEKS = lua.LNumber(lua.OP_SETTABLEKS)
	return OP_SETTABLEKS
}

// lua_OP_SETUPVAL_getter 获取常量 OP_SETUPVAL 的值
// Lua 用法: local value = mypkg.OP_SETUPVAL
// 注意: 常量只读，无 setter
func lua_OP_SETUPVAL_getter(L *lua.LState) lua.LValue {
	var OP_SETUPVAL = lua.LNumber(lua.OP_SETUPVAL)
	return OP_SETUPVAL
}

// lua_OP_SUB_getter 获取常量 OP_SUB 的值
// Lua 用法: local value = mypkg.OP_SUB
// 注意: 常量只读，无 setter
func lua_OP_SUB_getter(L *lua.LState) lua.LValue {
	var OP_SUB = lua.LNumber(lua.OP_SUB)
	return OP_SUB
}

// lua_OP_TAILCALL_getter 获取常量 OP_TAILCALL 的值
// Lua 用法: local value = mypkg.OP_TAILCALL
// 注意: 常量只读，无 setter
func lua_OP_TAILCALL_getter(L *lua.LState) lua.LValue {
	var OP_TAILCALL = lua.LNumber(lua.OP_TAILCALL)
	return OP_TAILCALL
}

// lua_OP_TEST_getter 获取常量 OP_TEST 的值
// Lua 用法: local value = mypkg.OP_TEST
// 注意: 常量只读，无 setter
func lua_OP_TEST_getter(L *lua.LState) lua.LValue {
	var OP_TEST = lua.LNumber(lua.OP_TEST)
	return OP_TEST
}

// lua_OP_TESTSET_getter 获取常量 OP_TESTSET 的值
// Lua 用法: local value = mypkg.OP_TESTSET
// 注意: 常量只读，无 setter
func lua_OP_TESTSET_getter(L *lua.LState) lua.LValue {
	var OP_TESTSET = lua.LNumber(lua.OP_TESTSET)
	return OP_TESTSET
}

// lua_OP_TFORLOOP_getter 获取常量 OP_TFORLOOP 的值
// Lua 用法: local value = mypkg.OP_TFORLOOP
// 注意: 常量只读，无 setter
func lua_OP_TFORLOOP_getter(L *lua.LState) lua.LValue {
	var OP_TFORLOOP = lua.LNumber(lua.OP_TFORLOOP)
	return OP_TFORLOOP
}

// lua_OP_UNM_getter 获取常量 OP_UNM 的值
// Lua 用法: local value = mypkg.OP_UNM
// 注意: 常量只读，无 setter
func lua_OP_UNM_getter(L *lua.LState) lua.LValue {
	var OP_UNM = lua.LNumber(lua.OP_UNM)
	return OP_UNM
}

// lua_OP_VARARG_getter 获取常量 OP_VARARG 的值
// Lua 用法: local value = mypkg.OP_VARARG
// 注意: 常量只读，无 setter
func lua_OP_VARARG_getter(L *lua.LState) lua.LValue {
	var OP_VARARG = lua.LNumber(lua.OP_VARARG)
	return OP_VARARG
}

// lua_OsLibName_getter 获取常量 OsLibName 的值
// Lua 用法: local value = mypkg.OsLibName
// 注意: 常量只读，无 setter
func lua_OsLibName_getter(L *lua.LState) lua.LValue {
	var OsLibName = lua.LString(lua.OsLibName)
	return OsLibName
}

// lua_PackageAuthors_getter 获取常量 PackageAuthors 的值
// Lua 用法: local value = mypkg.PackageAuthors
// 注意: 常量只读，无 setter
func lua_PackageAuthors_getter(L *lua.LState) lua.LValue {
	var PackageAuthors = lua.LString(lua.PackageAuthors)
	return PackageAuthors
}

// lua_PackageCopyRight_getter 获取常量 PackageCopyRight 的值
// Lua 用法: local value = mypkg.PackageCopyRight
// 注意: 常量只读，无 setter
func lua_PackageCopyRight_getter(L *lua.LState) lua.LValue {
	var PackageCopyRight = lua.LString(lua.PackageCopyRight)
	return PackageCopyRight
}

// lua_PackageName_getter 获取常量 PackageName 的值
// Lua 用法: local value = mypkg.PackageName
// 注意: 常量只读，无 setter
func lua_PackageName_getter(L *lua.LState) lua.LValue {
	var PackageName = lua.LString(lua.PackageName)
	return PackageName
}

// lua_PackageVersion_getter 获取常量 PackageVersion 的值
// Lua 用法: local value = mypkg.PackageVersion
// 注意: 常量只读，无 setter
func lua_PackageVersion_getter(L *lua.LState) lua.LValue {
	var PackageVersion = lua.LString(lua.PackageVersion)
	return PackageVersion
}

// lua_RegistryIndex_getter 获取常量 RegistryIndex 的值
// Lua 用法: local value = mypkg.RegistryIndex
// 注意: 常量只读，无 setter
func lua_RegistryIndex_getter(L *lua.LState) lua.LValue {
	var RegistryIndex = lua.LNumber(lua.RegistryIndex)
	return RegistryIndex
}

// lua_ResumeError_getter 获取常量 ResumeError 的值
// Lua 用法: local value = mypkg.ResumeError
// 注意: 常量只读，无 setter
func lua_ResumeError_getter(L *lua.LState) lua.LValue {
	var ResumeError = lua.LNumber(lua.ResumeError)
	return ResumeError
}

// lua_ResumeOK_getter 获取常量 ResumeOK 的值
// Lua 用法: local value = mypkg.ResumeOK
// 注意: 常量只读，无 setter
func lua_ResumeOK_getter(L *lua.LState) lua.LValue {
	var ResumeOK = lua.LNumber(lua.ResumeOK)
	return ResumeOK
}

// lua_ResumeYield_getter 获取常量 ResumeYield 的值
// Lua 用法: local value = mypkg.ResumeYield
// 注意: 常量只读，无 setter
func lua_ResumeYield_getter(L *lua.LState) lua.LValue {
	var ResumeYield = lua.LNumber(lua.ResumeYield)
	return ResumeYield
}

// lua_StringLibName_getter 获取常量 StringLibName 的值
// Lua 用法: local value = mypkg.StringLibName
// 注意: 常量只读，无 setter
func lua_StringLibName_getter(L *lua.LState) lua.LValue {
	var StringLibName = lua.LString(lua.StringLibName)
	return StringLibName
}

// lua_TabLibName_getter 获取常量 TabLibName 的值
// Lua 用法: local value = mypkg.TabLibName
// 注意: 常量只读，无 setter
func lua_TabLibName_getter(L *lua.LState) lua.LValue {
	var TabLibName = lua.LString(lua.TabLibName)
	return TabLibName
}

// lua_VarArgHasArg_getter 获取常量 VarArgHasArg 的值
// Lua 用法: local value = mypkg.VarArgHasArg
// 注意: 常量只读，无 setter
func lua_VarArgHasArg_getter(L *lua.LState) lua.LValue {
	var VarArgHasArg = lua.LNumber(lua.VarArgHasArg)
	return VarArgHasArg
}

// lua_VarArgIsVarArg_getter 获取常量 VarArgIsVarArg 的值
// Lua 用法: local value = mypkg.VarArgIsVarArg
// 注意: 常量只读，无 setter
func lua_VarArgIsVarArg_getter(L *lua.LState) lua.LValue {
	var VarArgIsVarArg = lua.LNumber(lua.VarArgIsVarArg)
	return VarArgIsVarArg
}

// lua_VarArgNeedsArg_getter 获取常量 VarArgNeedsArg 的值
// Lua 用法: local value = mypkg.VarArgNeedsArg
// 注意: 常量只读，无 setter
func lua_VarArgNeedsArg_getter(L *lua.LState) lua.LValue {
	var VarArgNeedsArg = lua.LNumber(lua.VarArgNeedsArg)
	return VarArgNeedsArg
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
	L.SetField(mt, "__name", lua.LString(LuaPackageName))
	getter := map[string]func(L *lua.LState) lua.LValue{
		"CallStackSize":     lua_CallStackSize_getter,
		"CompatVarArg":      lua_CompatVarArg_getter,
		"FieldsPerFlush":    lua_FieldsPerFlush_getter,
		"LFalse":            lua_LFalse_getter,
		"LNil":              lua_LNil_getter,
		"LTrue":             lua_LTrue_getter,
		"LuaDirSep":         lua_LuaDirSep_getter,
		"LuaExecDir":        lua_LuaExecDir_getter,
		"LuaIgMark":         lua_LuaIgMark_getter,
		"LuaLDir":           lua_LuaLDir_getter,
		"LuaOS":             lua_LuaOS_getter,
		"LuaPath":           lua_LuaPath_getter,
		"LuaPathDefault":    lua_LuaPathDefault_getter,
		"LuaPathMark":       lua_LuaPathMark_getter,
		"LuaPathSep":        lua_LuaPathSep_getter,
		"MaxArrayIndex":     lua_MaxArrayIndex_getter,
		"MaxTableGetLoop":   lua_MaxTableGetLoop_getter,
		"RegistryGrowStep":  lua_RegistryGrowStep_getter,
		"RegistrySize":      lua_RegistrySize_getter,
		"ApiErrorError":     lua_ApiErrorError_getter,
		"ApiErrorFile":      lua_ApiErrorFile_getter,
		"ApiErrorPanic":     lua_ApiErrorPanic_getter,
		"ApiErrorRun":       lua_ApiErrorRun_getter,
		"ApiErrorSyntax":    lua_ApiErrorSyntax_getter,
		"BaseLibName":       lua_BaseLibName_getter,
		"ChannelLibName":    lua_ChannelLibName_getter,
		"CoroutineLibName":  lua_CoroutineLibName_getter,
		"DebugLibName":      lua_DebugLibName_getter,
		"EnvironIndex":      lua_EnvironIndex_getter,
		"FramesPerSegment":  lua_FramesPerSegment_getter,
		"GlobalsIndex":      lua_GlobalsIndex_getter,
		"IoLibName":         lua_IoLibName_getter,
		"LNumberBit":        lua_LNumberBit_getter,
		"LNumberScanFormat": lua_LNumberScanFormat_getter,
		"LTBool":            lua_LTBool_getter,
		"LTChannel":         lua_LTChannel_getter,
		"LTFunction":        lua_LTFunction_getter,
		"LTNil":             lua_LTNil_getter,
		"LTNumber":          lua_LTNumber_getter,
		"LTString":          lua_LTString_getter,
		"LTTable":           lua_LTTable_getter,
		"LTThread":          lua_LTThread_getter,
		"LTUserData":        lua_LTUserData_getter,
		"LoadLibName":       lua_LoadLibName_getter,
		"LuaVersion":        lua_LuaVersion_getter,
		"MathLibName":       lua_MathLibName_getter,
		"MultRet":           lua_MultRet_getter,
		"OP_ADD":            lua_OP_ADD_getter,
		"OP_CALL":           lua_OP_CALL_getter,
		"OP_CLOSE":          lua_OP_CLOSE_getter,
		"OP_CLOSURE":        lua_OP_CLOSURE_getter,
		"OP_CONCAT":         lua_OP_CONCAT_getter,
		"OP_DIV":            lua_OP_DIV_getter,
		"OP_EQ":             lua_OP_EQ_getter,
		"OP_FORLOOP":        lua_OP_FORLOOP_getter,
		"OP_FORPREP":        lua_OP_FORPREP_getter,
		"OP_GETGLOBAL":      lua_OP_GETGLOBAL_getter,
		"OP_GETTABLE":       lua_OP_GETTABLE_getter,
		"OP_GETTABLEKS":     lua_OP_GETTABLEKS_getter,
		"OP_GETUPVAL":       lua_OP_GETUPVAL_getter,
		"OP_JMP":            lua_OP_JMP_getter,
		"OP_LE":             lua_OP_LE_getter,
		"OP_LEN":            lua_OP_LEN_getter,
		"OP_LOADBOOL":       lua_OP_LOADBOOL_getter,
		"OP_LOADK":          lua_OP_LOADK_getter,
		"OP_LOADNIL":        lua_OP_LOADNIL_getter,
		"OP_LT":             lua_OP_LT_getter,
		"OP_MOD":            lua_OP_MOD_getter,
		"OP_MOVE":           lua_OP_MOVE_getter,
		"OP_MOVEN":          lua_OP_MOVEN_getter,
		"OP_MUL":            lua_OP_MUL_getter,
		"OP_NEWTABLE":       lua_OP_NEWTABLE_getter,
		"OP_NOP":            lua_OP_NOP_getter,
		"OP_NOT":            lua_OP_NOT_getter,
		"OP_POW":            lua_OP_POW_getter,
		"OP_RETURN":         lua_OP_RETURN_getter,
		"OP_SELF":           lua_OP_SELF_getter,
		"OP_SETGLOBAL":      lua_OP_SETGLOBAL_getter,
		"OP_SETLIST":        lua_OP_SETLIST_getter,
		"OP_SETTABLE":       lua_OP_SETTABLE_getter,
		"OP_SETTABLEKS":     lua_OP_SETTABLEKS_getter,
		"OP_SETUPVAL":       lua_OP_SETUPVAL_getter,
		"OP_SUB":            lua_OP_SUB_getter,
		"OP_TAILCALL":       lua_OP_TAILCALL_getter,
		"OP_TEST":           lua_OP_TEST_getter,
		"OP_TESTSET":        lua_OP_TESTSET_getter,
		"OP_TFORLOOP":       lua_OP_TFORLOOP_getter,
		"OP_UNM":            lua_OP_UNM_getter,
		"OP_VARARG":         lua_OP_VARARG_getter,
		"OsLibName":         lua_OsLibName_getter,
		"PackageAuthors":    lua_PackageAuthors_getter,
		"PackageCopyRight":  lua_PackageCopyRight_getter,
		"PackageName":       lua_PackageName_getter,
		"PackageVersion":    lua_PackageVersion_getter,
		"RegistryIndex":     lua_RegistryIndex_getter,
		"ResumeError":       lua_ResumeError_getter,
		"ResumeOK":          lua_ResumeOK_getter,
		"ResumeYield":       lua_ResumeYield_getter,
		"StringLibName":     lua_StringLibName_getter,
		"TabLibName":        lua_TabLibName_getter,
		"VarArgHasArg":      lua_VarArgHasArg_getter,
		"VarArgIsVarArg":    lua_VarArgIsVarArg_getter,
		"VarArgNeedsArg":    lua_VarArgNeedsArg_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{
		"CallStackSize":    lua_CallStackSize_setter,
		"CompatVarArg":     lua_CompatVarArg_setter,
		"FieldsPerFlush":   lua_FieldsPerFlush_setter,
		"LFalse":           lua_LFalse_setter,
		"LNil":             lua_LNil_setter,
		"LTrue":            lua_LTrue_setter,
		"LuaDirSep":        lua_LuaDirSep_setter,
		"LuaExecDir":       lua_LuaExecDir_setter,
		"LuaIgMark":        lua_LuaIgMark_setter,
		"LuaLDir":          lua_LuaLDir_setter,
		"LuaOS":            lua_LuaOS_setter,
		"LuaPath":          lua_LuaPath_setter,
		"LuaPathDefault":   lua_LuaPathDefault_setter,
		"LuaPathMark":      lua_LuaPathMark_setter,
		"LuaPathSep":       lua_LuaPathSep_setter,
		"MaxArrayIndex":    lua_MaxArrayIndex_setter,
		"MaxTableGetLoop":  lua_MaxTableGetLoop_setter,
		"RegistryGrowStep": lua_RegistryGrowStep_setter,
		"RegistrySize":     lua_RegistrySize_setter,
	}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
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
//	local mypkg = require("lua")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
