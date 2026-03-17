package lua_flag

import (
	"encoding"
	"flag"
	"io"
	"luacodegenerator/pkg/converter"
	"time"

	lua "github.com/yuin/gopher-lua"
)

var LuaPackageName = "flag"

// ============================================================
//
// # ErrorHandling - Lua 类型绑定
//
// ============================================================

// Go 类型: *flag.ErrorHandling
// Lua 类型: ErrorHandling
// Metatable 名称: flag.ErrorHandling
// LuaValueToErrorHandling 将 Lua 值转换为 Go *flag.ErrorHandling 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *flag.ErrorHandling: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToErrorHandling(L *lua.LState, lv lua.LValue) *flag.ErrorHandling {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*flag.ErrorHandling)
	if !ok {
		L.ArgError(1, "is not '*flag.ErrorHandling'")
		return nil
	}
	return obj
}

// ErrorHandlingToLuaValue 将 Go *flag.ErrorHandling 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ErrorHandlingToLuaValue(L *lua.LState, obj *flag.ErrorHandling) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "flag.ErrorHandling")
} // registerErrorHandling 注册 ErrorHandling 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerErrorHandling(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("flag.ErrorHandling")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToErrorHandling(L, L.Get(1))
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
		obj := LuaValueToErrorHandling(L, L.Get(1))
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
	creatorFunc := func() *flag.ErrorHandling { return new(flag.ErrorHandling) }
	convertFunc := ErrorHandlingToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ErrorHandling"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ErrorHandling", tb)
}

// ============================================================
//
// # Flag - Lua 类型绑定
//
// ============================================================

// Go 类型: *flag.Flag
// Lua 类型: Flag
// Metatable 名称: flag.Flag
// LuaValueToFlag 将 Lua 值转换为 Go *flag.Flag 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *flag.Flag: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFlag(L *lua.LState, lv lua.LValue) *flag.Flag {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*flag.Flag)
	if !ok {
		L.ArgError(1, "is not '*flag.Flag'")
		return nil
	}
	return obj
}

// FlagToLuaValue 将 Go *flag.Flag 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FlagToLuaValue(L *lua.LState, obj *flag.Flag) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "flag.Flag")
}

// lua_Flag_Name_getter 获取 Flag.Name 字段值
// Lua 用法: local value = obj.Name
func lua_Flag_Name_getter(L *lua.LState, obj *flag.Flag) int {
	var Name = lua.LString(obj.Name)
	L.Push(Name)
	return 1
}

// lua_Flag_Name_setter 设置 Flag.Name 字段值
// Lua 用法: obj.Name = value
func lua_Flag_Name_setter(L *lua.LState, obj *flag.Flag, index int) int {
	var Name = (string)(lua.LVAsString(L.Get(index)))
	obj.Name = Name
	return 0
}

// lua_Flag_Usage_getter 获取 Flag.Usage 字段值
// Lua 用法: local value = obj.Usage
func lua_Flag_Usage_getter(L *lua.LState, obj *flag.Flag) int {
	var Usage = lua.LString(obj.Usage)
	L.Push(Usage)
	return 1
}

// lua_Flag_Usage_setter 设置 Flag.Usage 字段值
// Lua 用法: obj.Usage = value
func lua_Flag_Usage_setter(L *lua.LState, obj *flag.Flag, index int) int {
	var Usage = (string)(lua.LVAsString(L.Get(index)))
	obj.Usage = Usage
	return 0
}

// lua_Flag_Value_getter 获取 Flag.Value 字段值
// Lua 用法: local value = obj.Value
func lua_Flag_Value_getter(L *lua.LState, obj *flag.Flag) int {
	var Value = ValueToLuaValue(L, obj.Value)
	L.Push(Value)
	return 1
}

// lua_Flag_Value_setter 设置 Flag.Value 字段值
// Lua 用法: obj.Value = value
func lua_Flag_Value_setter(L *lua.LState, obj *flag.Flag, index int) int {
	var Value flag.Value
	if value := LuaValueToValue(L, L.Get(index)); value != nil {
		Value = value
	}
	obj.Value = Value
	return 0
}

// lua_Flag_DefValue_getter 获取 Flag.DefValue 字段值
// Lua 用法: local value = obj.DefValue
func lua_Flag_DefValue_getter(L *lua.LState, obj *flag.Flag) int {
	var DefValue = lua.LString(obj.DefValue)
	L.Push(DefValue)
	return 1
}

// lua_Flag_DefValue_setter 设置 Flag.DefValue 字段值
// Lua 用法: obj.DefValue = value
func lua_Flag_DefValue_setter(L *lua.LState, obj *flag.Flag, index int) int {
	var DefValue = (string)(lua.LVAsString(L.Get(index)))
	obj.DefValue = DefValue
	return 0
}

// registerFlag 注册 Flag 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFlag(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("flag.Flag")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFlag(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				return lua_Flag_Name_getter(L, obj)
			case "Usage":
				return lua_Flag_Usage_getter(L, obj)
			case "Value":
				return lua_Flag_Value_getter(L, obj)
			case "DefValue":
				return lua_Flag_DefValue_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFlag(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Name":
				return lua_Flag_Name_setter(L, obj, 3)
			case "Usage":
				return lua_Flag_Usage_setter(L, obj, 3)
			case "Value":
				return lua_Flag_Value_setter(L, obj, 3)
			case "DefValue":
				return lua_Flag_DefValue_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *flag.Flag { return new(flag.Flag) }
	convertFunc := FlagToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Flag"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Flag", tb)
}

// ============================================================
//
// # FlagSet - Lua 类型绑定
//
// ============================================================

// Go 类型: *flag.FlagSet
// Lua 类型: FlagSet
// Metatable 名称: flag.FlagSet
// LuaValueToFlagSet 将 Lua 值转换为 Go *flag.FlagSet 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *flag.FlagSet: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFlagSet(L *lua.LState, lv lua.LValue) *flag.FlagSet {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(*flag.FlagSet)
	if !ok {
		L.ArgError(1, "is not '*flag.FlagSet'")
		return nil
	}
	return obj
}

// FlagSetToLuaValue 将 Go *flag.FlagSet 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FlagSetToLuaValue(L *lua.LState, obj *flag.FlagSet) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "flag.FlagSet")
}

// lua_FlagSet_Usage_getter 获取 FlagSet.Usage 字段值
// Lua 用法: local value = obj.Usage
func lua_FlagSet_Usage_getter(L *lua.LState, obj *flag.FlagSet) int {
	var Usage = L.NewFunction(func(L *lua.LState) int {

		obj.Usage()

		return 0
	})
	L.Push(Usage)
	return 1
}

// lua_FlagSet_Usage_setter 设置 FlagSet.Usage 字段值
// Lua 用法: obj.Usage = value
func lua_FlagSet_Usage_setter(L *lua.LState, obj *flag.FlagSet, index int) int {
	var Usage func()
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		Usage = func() {
			luaArgs := []lua.LValue{}
			var err = L.CallByParam(lua.P{Fn: value, NRet: 0, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			L.Pop(0)
			return
		}
	}
	obj.Usage = Usage
	return 0
}

func lua_FlagSet_Output(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {

		result1 := obj.Output()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Output'")
	return 0
}

func lua_FlagSet_Name(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {

		result1 := obj.Name()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Name'")
	return 0
}

func lua_FlagSet_ErrorHandling(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {

		result1 := obj.ErrorHandling()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ErrorHandling'")
	return 0
}

func lua_FlagSet_SetOutput(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(io.Writer)

		obj.SetOutput(arg1)

		return 0
	}
	L.ArgError(1, "does not 'SetOutput'")
	return 0
}

func lua_FlagSet_VisitAll(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 func(*flag.Flag)
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			arg1 = func(a1 *flag.Flag) {
				luaArgs := []lua.LValue{}
				var arg1 = FlagToLuaValue(L, a1)
				luaArgs = append(luaArgs, arg1)
				var err = L.CallByParam(lua.P{Fn: value, NRet: 0, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				L.Pop(0)
				return
			}
		}

		obj.VisitAll(arg1)

		return 0
	}
	L.ArgError(1, "does not 'VisitAll'")
	return 0
}

func lua_FlagSet_Visit(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 func(*flag.Flag)
		if value, ok := (L.Get(2)).(*lua.LFunction); ok {
			arg1 = func(a1 *flag.Flag) {
				luaArgs := []lua.LValue{}
				var arg1 = FlagToLuaValue(L, a1)
				luaArgs = append(luaArgs, arg1)
				var err = L.CallByParam(lua.P{Fn: value, NRet: 0, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				L.Pop(0)
				return
			}
		}

		obj.Visit(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Visit'")
	return 0
}

func lua_FlagSet_Lookup(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.Lookup(arg1)

		var lresult1 = FlagToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Lookup'")
	return 0
}

func lua_FlagSet_Set(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1 := obj.Set(arg1, arg2)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Set'")
	return 0
}

func lua_FlagSet_PrintDefaults(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {

		obj.PrintDefaults()

		return 0
	}
	L.ArgError(1, "does not 'PrintDefaults'")
	return 0
}

func lua_FlagSet_NFlag(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {

		result1 := obj.NFlag()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NFlag'")
	return 0
}

func lua_FlagSet_Arg(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Arg(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Arg'")
	return 0
}

func lua_FlagSet_NArg(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {

		result1 := obj.NArg()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'NArg'")
	return 0
}

func lua_FlagSet_Args(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {

		result1 := obj.Args()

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
	L.ArgError(1, "does not 'Args'")
	return 0
}

func lua_FlagSet_BoolVar(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(*bool)
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (bool)(lua.LVAsBool(L.Get(4)))
		var arg4 = (string)(lua.LVAsString(L.Get(5)))

		obj.BoolVar(arg1, arg2, arg3, arg4)

		return 0
	}
	L.ArgError(1, "does not 'BoolVar'")
	return 0
}

func lua_FlagSet_Bool(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (bool)(lua.LVAsBool(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))

		result1 := obj.Bool(arg1, arg2, arg3)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Bool'")
	return 0
}

func lua_FlagSet_IntVar(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(*int)
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (int)(lua.LVAsNumber(L.Get(4)))
		var arg4 = (string)(lua.LVAsString(L.Get(5)))

		obj.IntVar(arg1, arg2, arg3, arg4)

		return 0
	}
	L.ArgError(1, "does not 'IntVar'")
	return 0
}

func lua_FlagSet_Int(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))

		result1 := obj.Int(arg1, arg2, arg3)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Int'")
	return 0
}

func lua_FlagSet_Int64Var(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(*int64)
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (int64)(lua.LVAsNumber(L.Get(4)))
		var arg4 = (string)(lua.LVAsString(L.Get(5)))

		obj.Int64Var(arg1, arg2, arg3, arg4)

		return 0
	}
	L.ArgError(1, "does not 'Int64Var'")
	return 0
}

func lua_FlagSet_Int64(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (int64)(lua.LVAsNumber(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))

		result1 := obj.Int64(arg1, arg2, arg3)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Int64'")
	return 0
}

func lua_FlagSet_UintVar(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(*uint)
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (uint)(lua.LVAsNumber(L.Get(4)))
		var arg4 = (string)(lua.LVAsString(L.Get(5)))

		obj.UintVar(arg1, arg2, arg3, arg4)

		return 0
	}
	L.ArgError(1, "does not 'UintVar'")
	return 0
}

func lua_FlagSet_Uint(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (uint)(lua.LVAsNumber(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))

		result1 := obj.Uint(arg1, arg2, arg3)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Uint'")
	return 0
}

func lua_FlagSet_Uint64Var(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(*uint64)
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (uint64)(lua.LVAsNumber(L.Get(4)))
		var arg4 = (string)(lua.LVAsString(L.Get(5)))

		obj.Uint64Var(arg1, arg2, arg3, arg4)

		return 0
	}
	L.ArgError(1, "does not 'Uint64Var'")
	return 0
}

func lua_FlagSet_Uint64(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (uint64)(lua.LVAsNumber(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))

		result1 := obj.Uint64(arg1, arg2, arg3)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Uint64'")
	return 0
}

func lua_FlagSet_StringVar(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(*string)
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))
		var arg4 = (string)(lua.LVAsString(L.Get(5)))

		obj.StringVar(arg1, arg2, arg3, arg4)

		return 0
	}
	L.ArgError(1, "does not 'StringVar'")
	return 0
}

func lua_FlagSet_String(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))

		result1 := obj.String(arg1, arg2, arg3)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_FlagSet_Float64Var(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(*float64)
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (float64)(lua.LVAsNumber(L.Get(4)))
		var arg4 = (string)(lua.LVAsString(L.Get(5)))

		obj.Float64Var(arg1, arg2, arg3, arg4)

		return 0
	}
	L.ArgError(1, "does not 'Float64Var'")
	return 0
}

func lua_FlagSet_Float64(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (float64)(lua.LVAsNumber(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))

		result1 := obj.Float64(arg1, arg2, arg3)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Float64'")
	return 0
}

func lua_FlagSet_DurationVar(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(*time.Duration)
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (time.Duration)(lua.LVAsNumber(L.Get(4)))
		var arg4 = (string)(lua.LVAsString(L.Get(5)))

		obj.DurationVar(arg1, arg2, arg3, arg4)

		return 0
	}
	L.ArgError(1, "does not 'DurationVar'")
	return 0
}

func lua_FlagSet_Duration(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (time.Duration)(lua.LVAsNumber(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))

		result1 := obj.Duration(arg1, arg2, arg3)

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Duration'")
	return 0
}

func lua_FlagSet_TextVar(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = converter.LuaValueToGoAny(L, L.Get(2)).(encoding.TextUnmarshaler)
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = converter.LuaValueToGoAny(L, L.Get(4)).(encoding.TextMarshaler)
		var arg4 = (string)(lua.LVAsString(L.Get(5)))

		obj.TextVar(arg1, arg2, arg3, arg4)

		return 0
	}
	L.ArgError(1, "does not 'TextVar'")
	return 0
}

func lua_FlagSet_Func(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 func(string) error
		if value, ok := (L.Get(4)).(*lua.LFunction); ok {
			arg3 = func(a1 string) error {
				luaArgs := []lua.LValue{}
				var arg1 = lua.LString(a1)
				luaArgs = append(luaArgs, arg1)
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = converter.LuaValueToGoError(L, L.Get(-1))
				L.Pop(1)
				return r1
			}
		}

		obj.Func(arg1, arg2, arg3)

		return 0
	}
	L.ArgError(1, "does not 'Func'")
	return 0
}

func lua_FlagSet_BoolFunc(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 func(string) error
		if value, ok := (L.Get(4)).(*lua.LFunction); ok {
			arg3 = func(a1 string) error {
				luaArgs := []lua.LValue{}
				var arg1 = lua.LString(a1)
				luaArgs = append(luaArgs, arg1)
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = converter.LuaValueToGoError(L, L.Get(-1))
				L.Pop(1)
				return r1
			}
		}

		obj.BoolFunc(arg1, arg2, arg3)

		return 0
	}
	L.ArgError(1, "does not 'BoolFunc'")
	return 0
}

func lua_FlagSet_Var(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 flag.Value
		if value := LuaValueToValue(L, L.Get(2)); value != nil {
			arg1 = value
		}
		var arg2 = (string)(lua.LVAsString(L.Get(3)))
		var arg3 = (string)(lua.LVAsString(L.Get(4)))

		obj.Var(arg1, arg2, arg3)

		return 0
	}
	L.ArgError(1, "does not 'Var'")
	return 0
}

func lua_FlagSet_Parse(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = []string{}
		if tb, ok := (L.Get(2)).(*lua.LTable); ok {
			for i, len := 1, tb.Len(); i <= len; i++ {
				var gv = (string)(lua.LVAsString(tb.RawGetInt(i)))
				arg1 = append(arg1, gv)
			}
		}

		result1 := obj.Parse(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Parse'")
	return 0
}

func lua_FlagSet_Parsed(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {

		result1 := obj.Parsed()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Parsed'")
	return 0
}

func lua_FlagSet_Init(L *lua.LState) int {
	if obj := LuaValueToFlagSet(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))
		var arg2 = (flag.ErrorHandling)(lua.LVAsNumber(L.Get(3)))

		obj.Init(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Init'")
	return 0
}

// registerFlagSet 注册 FlagSet 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFlagSet(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("flag.FlagSet")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFlagSet(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Output":
				L.Push(L.NewFunction(lua_FlagSet_Output))
				return 1
			case "Name":
				L.Push(L.NewFunction(lua_FlagSet_Name))
				return 1
			case "ErrorHandling":
				L.Push(L.NewFunction(lua_FlagSet_ErrorHandling))
				return 1
			case "SetOutput":
				L.Push(L.NewFunction(lua_FlagSet_SetOutput))
				return 1
			case "VisitAll":
				L.Push(L.NewFunction(lua_FlagSet_VisitAll))
				return 1
			case "Visit":
				L.Push(L.NewFunction(lua_FlagSet_Visit))
				return 1
			case "Lookup":
				L.Push(L.NewFunction(lua_FlagSet_Lookup))
				return 1
			case "Set":
				L.Push(L.NewFunction(lua_FlagSet_Set))
				return 1
			case "PrintDefaults":
				L.Push(L.NewFunction(lua_FlagSet_PrintDefaults))
				return 1
			case "NFlag":
				L.Push(L.NewFunction(lua_FlagSet_NFlag))
				return 1
			case "Arg":
				L.Push(L.NewFunction(lua_FlagSet_Arg))
				return 1
			case "NArg":
				L.Push(L.NewFunction(lua_FlagSet_NArg))
				return 1
			case "Args":
				L.Push(L.NewFunction(lua_FlagSet_Args))
				return 1
			case "BoolVar":
				L.Push(L.NewFunction(lua_FlagSet_BoolVar))
				return 1
			case "Bool":
				L.Push(L.NewFunction(lua_FlagSet_Bool))
				return 1
			case "IntVar":
				L.Push(L.NewFunction(lua_FlagSet_IntVar))
				return 1
			case "Int":
				L.Push(L.NewFunction(lua_FlagSet_Int))
				return 1
			case "Int64Var":
				L.Push(L.NewFunction(lua_FlagSet_Int64Var))
				return 1
			case "Int64":
				L.Push(L.NewFunction(lua_FlagSet_Int64))
				return 1
			case "UintVar":
				L.Push(L.NewFunction(lua_FlagSet_UintVar))
				return 1
			case "Uint":
				L.Push(L.NewFunction(lua_FlagSet_Uint))
				return 1
			case "Uint64Var":
				L.Push(L.NewFunction(lua_FlagSet_Uint64Var))
				return 1
			case "Uint64":
				L.Push(L.NewFunction(lua_FlagSet_Uint64))
				return 1
			case "StringVar":
				L.Push(L.NewFunction(lua_FlagSet_StringVar))
				return 1
			case "String":
				L.Push(L.NewFunction(lua_FlagSet_String))
				return 1
			case "Float64Var":
				L.Push(L.NewFunction(lua_FlagSet_Float64Var))
				return 1
			case "Float64":
				L.Push(L.NewFunction(lua_FlagSet_Float64))
				return 1
			case "DurationVar":
				L.Push(L.NewFunction(lua_FlagSet_DurationVar))
				return 1
			case "Duration":
				L.Push(L.NewFunction(lua_FlagSet_Duration))
				return 1
			case "TextVar":
				L.Push(L.NewFunction(lua_FlagSet_TextVar))
				return 1
			case "Func":
				L.Push(L.NewFunction(lua_FlagSet_Func))
				return 1
			case "BoolFunc":
				L.Push(L.NewFunction(lua_FlagSet_BoolFunc))
				return 1
			case "Var":
				L.Push(L.NewFunction(lua_FlagSet_Var))
				return 1
			case "Parse":
				L.Push(L.NewFunction(lua_FlagSet_Parse))
				return 1
			case "Parsed":
				L.Push(L.NewFunction(lua_FlagSet_Parsed))
				return 1
			case "Init":
				L.Push(L.NewFunction(lua_FlagSet_Init))
				return 1
			case "Usage":
				return lua_FlagSet_Usage_getter(L, obj)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFlagSet(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Usage":
				return lua_FlagSet_Usage_setter(L, obj, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))

	// 注册构造方法
	creatorFunc := func() *flag.FlagSet { return new(flag.FlagSet) }
	convertFunc := FlagSetToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("FlagSet"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("FlagSet", tb)
}

// ============================================================
//
// # Getter - Lua 类型绑定
//
// ============================================================

// Go 类型: flag.Getter
// Lua 类型: Getter
// Metatable 名称: flag.Getter
// LuaValueToGetter 将 Lua 值转换为 Go flag.Getter 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - flag.Getter: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToGetter(L *lua.LState, lv lua.LValue) flag.Getter {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(flag.Getter)
	if !ok {
		L.ArgError(1, "is not 'flag.Getter'")
		return nil
	}
	return obj
}

// GetterToLuaValue 将 Go flag.Getter 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func GetterToLuaValue(L *lua.LState, obj flag.Getter) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "flag.Getter")
}

func lua_Getter_Get(L *lua.LState) int {
	if obj := LuaValueToGetter(L, L.Get(1)); obj != nil {

		result1 := obj.Get()

		var lresult1 = converter.GoAnyToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Get'")
	return 0
}

// registerGetter 注册 Getter 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerGetter(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("flag.Getter")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToGetter(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Get":
				L.Push(L.NewFunction(lua_Getter_Get))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToGetter(L, L.Get(1))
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
	creatorFunc := func() flag.Getter { return nil }
	convertFunc := GetterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Getter"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Getter", tb)
}

// ============================================================
//
// # Value - Lua 类型绑定
//
// ============================================================

// Go 类型: flag.Value
// Lua 类型: Value
// Metatable 名称: flag.Value
// LuaValueToValue 将 Lua 值转换为 Go flag.Value 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - flag.Value: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToValue(L *lua.LState, lv lua.LValue) flag.Value {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(flag.Value)
	if !ok {
		L.ArgError(1, "is not 'flag.Value'")
		return nil
	}
	return obj
}

// ValueToLuaValue 将 Go flag.Value 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ValueToLuaValue(L *lua.LState, obj flag.Value) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "flag.Value")
}

func lua_Value_String(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Value_Set(L *lua.LState) int {
	if obj := LuaValueToValue(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.Set(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Set'")
	return 0
}

// registerValue 注册 Value 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerValue(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("flag.Value")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToValue(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_Value_String))
				return 1
			case "Set":
				L.Push(L.NewFunction(lua_Value_Set))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToValue(L, L.Get(1))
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
	creatorFunc := func() flag.Value { return nil }
	convertFunc := ValueToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Value"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Value", tb)
}

func lua_Arg(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))

	result1 := flag.Arg(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Args(L *lua.LState) int {

	result1 := flag.Args()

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

func lua_Bool(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (bool)(lua.LVAsBool(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))

	result1 := flag.Bool(arg1, arg2, arg3)

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_BoolFunc(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 func(string) error
	if value, ok := (L.Get(3)).(*lua.LFunction); ok {
		arg3 = func(a1 string) error {
			luaArgs := []lua.LValue{}
			var arg1 = lua.LString(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(1)
			return r1
		}
	}

	flag.BoolFunc(arg1, arg2, arg3)

	return 0
}

func lua_BoolVar(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(*bool)
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (bool)(lua.LVAsBool(L.Get(3)))
	var arg4 = (string)(lua.LVAsString(L.Get(4)))

	flag.BoolVar(arg1, arg2, arg3, arg4)

	return 0
}

func lua_Duration(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (time.Duration)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))

	result1 := flag.Duration(arg1, arg2, arg3)

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_DurationVar(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(*time.Duration)
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (time.Duration)(lua.LVAsNumber(L.Get(3)))
	var arg4 = (string)(lua.LVAsString(L.Get(4)))

	flag.DurationVar(arg1, arg2, arg3, arg4)

	return 0
}

func lua_Float64(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (float64)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))

	result1 := flag.Float64(arg1, arg2, arg3)

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Float64Var(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(*float64)
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (float64)(lua.LVAsNumber(L.Get(3)))
	var arg4 = (string)(lua.LVAsString(L.Get(4)))

	flag.Float64Var(arg1, arg2, arg3, arg4)

	return 0
}

func lua_Func(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 func(string) error
	if value, ok := (L.Get(3)).(*lua.LFunction); ok {
		arg3 = func(a1 string) error {
			luaArgs := []lua.LValue{}
			var arg1 = lua.LString(a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			var r1 = converter.LuaValueToGoError(L, L.Get(-1))
			L.Pop(1)
			return r1
		}
	}

	flag.Func(arg1, arg2, arg3)

	return 0
}

func lua_Int(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))

	result1 := flag.Int(arg1, arg2, arg3)

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Int64(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (int64)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))

	result1 := flag.Int64(arg1, arg2, arg3)

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Int64Var(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(*int64)
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (int64)(lua.LVAsNumber(L.Get(3)))
	var arg4 = (string)(lua.LVAsString(L.Get(4)))

	flag.Int64Var(arg1, arg2, arg3, arg4)

	return 0
}

func lua_IntVar(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(*int)
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))
	var arg4 = (string)(lua.LVAsString(L.Get(4)))

	flag.IntVar(arg1, arg2, arg3, arg4)

	return 0
}

func lua_Lookup(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1 := flag.Lookup(arg1)

	var lresult1 = FlagToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NArg(L *lua.LState) int {

	result1 := flag.NArg()

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_NFlag(L *lua.LState) int {

	result1 := flag.NFlag()

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_NewFlagSet(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (flag.ErrorHandling)(lua.LVAsNumber(L.Get(2)))

	result1 := flag.NewFlagSet(arg1, arg2)

	var lresult1 = FlagSetToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Parse(L *lua.LState) int {

	flag.Parse()

	return 0
}

func lua_Parsed(L *lua.LState) int {

	result1 := flag.Parsed()

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_PrintDefaults(L *lua.LState) int {

	flag.PrintDefaults()

	return 0
}

func lua_Set(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1 := flag.Set(arg1, arg2)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_String(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))

	result1 := flag.String(arg1, arg2, arg3)

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_StringVar(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(*string)
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))
	var arg4 = (string)(lua.LVAsString(L.Get(4)))

	flag.StringVar(arg1, arg2, arg3, arg4)

	return 0
}

func lua_TextVar(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(encoding.TextUnmarshaler)
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = converter.LuaValueToGoAny(L, L.Get(3)).(encoding.TextMarshaler)
	var arg4 = (string)(lua.LVAsString(L.Get(4)))

	flag.TextVar(arg1, arg2, arg3, arg4)

	return 0
}

func lua_Uint(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (uint)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))

	result1 := flag.Uint(arg1, arg2, arg3)

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Uint64(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (uint64)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))

	result1 := flag.Uint64(arg1, arg2, arg3)

	var lresult1 = converter.GoAnyToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Uint64Var(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(*uint64)
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (uint64)(lua.LVAsNumber(L.Get(3)))
	var arg4 = (string)(lua.LVAsString(L.Get(4)))

	flag.Uint64Var(arg1, arg2, arg3, arg4)

	return 0
}

func lua_UintVar(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(*uint)
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (uint)(lua.LVAsNumber(L.Get(3)))
	var arg4 = (string)(lua.LVAsString(L.Get(4)))

	flag.UintVar(arg1, arg2, arg3, arg4)

	return 0
}

func lua_UnquoteUsage(L *lua.LState) int {
	var arg1 *flag.Flag
	if value := LuaValueToFlag(L, L.Get(1)); value != nil {
		arg1 = value
	}

	result1, result2 := flag.UnquoteUsage(arg1)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	var lresult2 = lua.LString(result2)
	L.Push(lresult2)
	return 2
}

func lua_Var(L *lua.LState) int {
	var arg1 flag.Value
	if value := LuaValueToValue(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = (string)(lua.LVAsString(L.Get(3)))

	flag.Var(arg1, arg2, arg3)

	return 0
}

func lua_Visit(L *lua.LState) int {
	var arg1 func(*flag.Flag)
	if value, ok := (L.Get(1)).(*lua.LFunction); ok {
		arg1 = func(a1 *flag.Flag) {
			luaArgs := []lua.LValue{}
			var arg1 = FlagToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 0, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			L.Pop(0)
			return
		}
	}

	flag.Visit(arg1)

	return 0
}

func lua_VisitAll(L *lua.LState) int {
	var arg1 func(*flag.Flag)
	if value, ok := (L.Get(1)).(*lua.LFunction); ok {
		arg1 = func(a1 *flag.Flag) {
			luaArgs := []lua.LValue{}
			var arg1 = FlagToLuaValue(L, a1)
			luaArgs = append(luaArgs, arg1)
			var err = L.CallByParam(lua.P{Fn: value, NRet: 0, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			L.Pop(0)
			return
		}
	}

	flag.VisitAll(arg1)

	return 0
}

// lua_CommandLine_getter 获取 CommandLine 字段值
// Lua 用法: local value = obj.CommandLine
func lua_CommandLine_getter(L *lua.LState) int {
	var CommandLine = FlagSetToLuaValue(L, flag.CommandLine)
	L.Push(CommandLine)
	return 1
}

// lua_CommandLine_setter 设置 CommandLine 字段值
// Lua 用法: obj.CommandLine = value
func lua_CommandLine_setter(L *lua.LState, index int) int {
	var CommandLine *flag.FlagSet
	if value := LuaValueToFlagSet(L, L.Get(index)); value != nil {
		CommandLine = value
	}
	flag.CommandLine = CommandLine
	return 0
}

// lua_ErrHelp_getter 获取 ErrHelp 字段值
// Lua 用法: local value = obj.ErrHelp
func lua_ErrHelp_getter(L *lua.LState) int {
	var ErrHelp = converter.GoErrorToLuaValue(flag.ErrHelp)
	L.Push(ErrHelp)
	return 1
}

// lua_ErrHelp_setter 设置 ErrHelp 字段值
// Lua 用法: obj.ErrHelp = value
func lua_ErrHelp_setter(L *lua.LState, index int) int {
	var ErrHelp = converter.LuaValueToGoError(L, L.Get(index))
	flag.ErrHelp = ErrHelp
	return 0
}

// lua_Usage_getter 获取 Usage 字段值
// Lua 用法: local value = obj.Usage
func lua_Usage_getter(L *lua.LState) int {
	var Usage = L.NewFunction(func(L *lua.LState) int {

		flag.Usage()

		return 0
	})
	L.Push(Usage)
	return 1
}

// lua_Usage_setter 设置 Usage 字段值
// Lua 用法: obj.Usage = value
func lua_Usage_setter(L *lua.LState, index int) int {
	var Usage func()
	if value, ok := (L.Get(index)).(*lua.LFunction); ok {
		Usage = func() {
			luaArgs := []lua.LValue{}
			var err = L.CallByParam(lua.P{Fn: value, NRet: 0, Protect: true}, luaArgs...)
			if err != nil {
				L.RaiseError("CallByParam Err %s\n", err.Error())
			}
			L.Pop(0)
			return
		}
	}
	flag.Usage = Usage
	return 0
}

// lua_ContinueOnError_getter 获取常量 ContinueOnError 的值
// Lua 用法: local value = mypkg.ContinueOnError
// 注意: 常量只读，无 setter
func lua_ContinueOnError_getter(L *lua.LState) int {
	var ContinueOnError = lua.LNumber(flag.ContinueOnError)
	L.Push(ContinueOnError)
	return 1
}

// lua_ExitOnError_getter 获取常量 ExitOnError 的值
// Lua 用法: local value = mypkg.ExitOnError
// 注意: 常量只读，无 setter
func lua_ExitOnError_getter(L *lua.LState) int {
	var ExitOnError = lua.LNumber(flag.ExitOnError)
	L.Push(ExitOnError)
	return 1
}

// lua_PanicOnError_getter 获取常量 PanicOnError 的值
// Lua 用法: local value = mypkg.PanicOnError
// 注意: 常量只读，无 setter
func lua_PanicOnError_getter(L *lua.LState) int {
	var PanicOnError = lua.LNumber(flag.PanicOnError)
	L.Push(PanicOnError)
	return 1
}

// loader 模块加载函数
// 当 Lua 调用 require("flag") 时执行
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
			case "CommandLine":
				return lua_CommandLine_getter(L)
			case "ErrHelp":
				return lua_ErrHelp_getter(L)
			case "Usage":
				return lua_Usage_getter(L)
			case "ContinueOnError":
				return lua_ContinueOnError_getter(L)
			case "ExitOnError":
				return lua_ExitOnError_getter(L)
			case "PanicOnError":
				return lua_PanicOnError_getter(L)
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
			case "CommandLine":
				return lua_CommandLine_setter(L, 3)
			case "ErrHelp":
				return lua_ErrHelp_setter(L, 3)
			case "Usage":
				return lua_Usage_setter(L, 3)
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("Arg", L.NewFunction(lua_Arg))
	tb.RawSetString("Args", L.NewFunction(lua_Args))
	tb.RawSetString("Bool", L.NewFunction(lua_Bool))
	tb.RawSetString("BoolFunc", L.NewFunction(lua_BoolFunc))
	tb.RawSetString("BoolVar", L.NewFunction(lua_BoolVar))
	tb.RawSetString("Duration", L.NewFunction(lua_Duration))
	tb.RawSetString("DurationVar", L.NewFunction(lua_DurationVar))
	tb.RawSetString("Float64", L.NewFunction(lua_Float64))
	tb.RawSetString("Float64Var", L.NewFunction(lua_Float64Var))
	tb.RawSetString("Func", L.NewFunction(lua_Func))
	tb.RawSetString("Int", L.NewFunction(lua_Int))
	tb.RawSetString("Int64", L.NewFunction(lua_Int64))
	tb.RawSetString("Int64Var", L.NewFunction(lua_Int64Var))
	tb.RawSetString("IntVar", L.NewFunction(lua_IntVar))
	tb.RawSetString("Lookup", L.NewFunction(lua_Lookup))
	tb.RawSetString("NArg", L.NewFunction(lua_NArg))
	tb.RawSetString("NFlag", L.NewFunction(lua_NFlag))
	tb.RawSetString("NewFlagSet", L.NewFunction(lua_NewFlagSet))
	tb.RawSetString("Parse", L.NewFunction(lua_Parse))
	tb.RawSetString("Parsed", L.NewFunction(lua_Parsed))
	tb.RawSetString("PrintDefaults", L.NewFunction(lua_PrintDefaults))
	tb.RawSetString("Set", L.NewFunction(lua_Set))
	tb.RawSetString("String", L.NewFunction(lua_String))
	tb.RawSetString("StringVar", L.NewFunction(lua_StringVar))
	tb.RawSetString("TextVar", L.NewFunction(lua_TextVar))
	tb.RawSetString("Uint", L.NewFunction(lua_Uint))
	tb.RawSetString("Uint64", L.NewFunction(lua_Uint64))
	tb.RawSetString("Uint64Var", L.NewFunction(lua_Uint64Var))
	tb.RawSetString("UintVar", L.NewFunction(lua_UintVar))
	tb.RawSetString("UnquoteUsage", L.NewFunction(lua_UnquoteUsage))
	tb.RawSetString("Var", L.NewFunction(lua_Var))
	tb.RawSetString("Visit", L.NewFunction(lua_Visit))
	tb.RawSetString("VisitAll", L.NewFunction(lua_VisitAll))

	// 注册所有类型
	registerErrorHandling(L, tb)
	registerFlag(L, tb)
	registerFlagSet(L, tb)
	registerGetter(L, tb)
	registerValue(L, tb)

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
//	local mypkg = require("flag")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
