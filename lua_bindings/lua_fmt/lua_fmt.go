package lua_fmt

import (
	"fmt"
	"io"
	"luacodegenerator/pkg/converter"

	lua "github.com/yuin/gopher-lua"
)

var LuaPackageName = "fmt"

// ============================================================
//
// # Formatter - Lua 类型绑定
//
// ============================================================

// Go 类型: fmt.Formatter
// Lua 类型: Formatter
// Metatable 名称: fmt.Formatter
// LuaValueToFormatter 将 Lua 值转换为 Go fmt.Formatter 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - fmt.Formatter: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToFormatter(L *lua.LState, lv lua.LValue) fmt.Formatter {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(fmt.Formatter)
	if !ok {
		L.ArgError(1, "is not 'fmt.Formatter'")
		return nil
	}
	return obj
}

// FormatterToLuaValue 将 Go fmt.Formatter 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func FormatterToLuaValue(L *lua.LState, obj fmt.Formatter) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "fmt.Formatter")
}

func lua_Formatter_Format(L *lua.LState) int {
	if obj := LuaValueToFormatter(L, L.Get(1)); obj != nil {
		var arg1 fmt.State
		if value := LuaValueToState(L, L.Get(2)); value != nil {
			arg1 = value
		}
		var arg2 = (rune)(lua.LVAsNumber(L.Get(3)))

		obj.Format(arg1, arg2)

		return 0
	}
	L.ArgError(1, "does not 'Format'")
	return 0
}

// registerFormatter 注册 Formatter 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerFormatter(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("fmt.Formatter")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFormatter(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Format":
				L.Push(L.NewFunction(lua_Formatter_Format))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToFormatter(L, L.Get(1))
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
	creatorFunc := func() fmt.Formatter { return nil }
	convertFunc := FormatterToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Formatter"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Formatter", tb)
}

// ============================================================
//
// # GoStringer - Lua 类型绑定
//
// ============================================================

// Go 类型: fmt.GoStringer
// Lua 类型: GoStringer
// Metatable 名称: fmt.GoStringer
// LuaValueToGoStringer 将 Lua 值转换为 Go fmt.GoStringer 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - fmt.GoStringer: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToGoStringer(L *lua.LState, lv lua.LValue) fmt.GoStringer {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(fmt.GoStringer)
	if !ok {
		L.ArgError(1, "is not 'fmt.GoStringer'")
		return nil
	}
	return obj
}

// GoStringerToLuaValue 将 Go fmt.GoStringer 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func GoStringerToLuaValue(L *lua.LState, obj fmt.GoStringer) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "fmt.GoStringer")
}

func lua_GoStringer_GoString(L *lua.LState) int {
	if obj := LuaValueToGoStringer(L, L.Get(1)); obj != nil {

		result1 := obj.GoString()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GoString'")
	return 0
}

// registerGoStringer 注册 GoStringer 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerGoStringer(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("fmt.GoStringer")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToGoStringer(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "GoString":
				L.Push(L.NewFunction(lua_GoStringer_GoString))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToGoStringer(L, L.Get(1))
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
	creatorFunc := func() fmt.GoStringer { return nil }
	convertFunc := GoStringerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("GoStringer"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("GoStringer", tb)
}

// ============================================================
//
// # ScanState - Lua 类型绑定
//
// ============================================================

// Go 类型: fmt.ScanState
// Lua 类型: ScanState
// Metatable 名称: fmt.ScanState
// LuaValueToScanState 将 Lua 值转换为 Go fmt.ScanState 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - fmt.ScanState: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToScanState(L *lua.LState, lv lua.LValue) fmt.ScanState {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(fmt.ScanState)
	if !ok {
		L.ArgError(1, "is not 'fmt.ScanState'")
		return nil
	}
	return obj
}

// ScanStateToLuaValue 将 Go fmt.ScanState 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ScanStateToLuaValue(L *lua.LState, obj fmt.ScanState) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "fmt.ScanState")
}

func lua_ScanState_ReadRune(L *lua.LState) int {
	if obj := LuaValueToScanState(L, L.Get(1)); obj != nil {

		result1, result2, result3 := obj.ReadRune()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		var lresult3 = converter.GoErrorToLuaValue(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'ReadRune'")
	return 0
}

func lua_ScanState_UnreadRune(L *lua.LState) int {
	if obj := LuaValueToScanState(L, L.Get(1)); obj != nil {

		result1 := obj.UnreadRune()

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnreadRune'")
	return 0
}

func lua_ScanState_SkipSpace(L *lua.LState) int {
	if obj := LuaValueToScanState(L, L.Get(1)); obj != nil {

		obj.SkipSpace()

		return 0
	}
	L.ArgError(1, "does not 'SkipSpace'")
	return 0
}

func lua_ScanState_Token(L *lua.LState) int {
	if obj := LuaValueToScanState(L, L.Get(1)); obj != nil {
		var arg1 = (bool)(lua.LVAsBool(L.Get(2)))
		var arg2 func(rune) bool
		if value, ok := (L.Get(3)).(*lua.LFunction); ok {
			arg2 = func(a1 rune) bool {
				luaArgs := []lua.LValue{}
				var arg1 = lua.LNumber(a1)
				luaArgs = append(luaArgs, arg1)
				var err = L.CallByParam(lua.P{Fn: value, NRet: 1, Protect: true}, luaArgs...)
				if err != nil {
					L.RaiseError("CallByParam Err %s\n", err.Error())
				}
				var r1 = (bool)(lua.LVAsBool(L.Get(-1)))
				L.Pop(1)
				return r1
			}
		}

		result1, result2 := obj.Token(arg1, arg2)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Token'")
	return 0
}

func lua_ScanState_Width(L *lua.LState) int {
	if obj := LuaValueToScanState(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Width()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Width'")
	return 0
}

func lua_ScanState_Read(L *lua.LState) int {
	if obj := LuaValueToScanState(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Read(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Read'")
	return 0
}

// registerScanState 注册 ScanState 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerScanState(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("fmt.ScanState")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToScanState(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "ReadRune":
				L.Push(L.NewFunction(lua_ScanState_ReadRune))
				return 1
			case "UnreadRune":
				L.Push(L.NewFunction(lua_ScanState_UnreadRune))
				return 1
			case "SkipSpace":
				L.Push(L.NewFunction(lua_ScanState_SkipSpace))
				return 1
			case "Token":
				L.Push(L.NewFunction(lua_ScanState_Token))
				return 1
			case "Width":
				L.Push(L.NewFunction(lua_ScanState_Width))
				return 1
			case "Read":
				L.Push(L.NewFunction(lua_ScanState_Read))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToScanState(L, L.Get(1))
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
	creatorFunc := func() fmt.ScanState { return nil }
	convertFunc := ScanStateToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ScanState"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ScanState", tb)
}

// ============================================================
//
// # Scanner - Lua 类型绑定
//
// ============================================================

// Go 类型: fmt.Scanner
// Lua 类型: Scanner
// Metatable 名称: fmt.Scanner
// LuaValueToScanner 将 Lua 值转换为 Go fmt.Scanner 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - fmt.Scanner: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToScanner(L *lua.LState, lv lua.LValue) fmt.Scanner {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(fmt.Scanner)
	if !ok {
		L.ArgError(1, "is not 'fmt.Scanner'")
		return nil
	}
	return obj
}

// ScannerToLuaValue 将 Go fmt.Scanner 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ScannerToLuaValue(L *lua.LState, obj fmt.Scanner) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "fmt.Scanner")
}

func lua_Scanner_Scan(L *lua.LState) int {
	if obj := LuaValueToScanner(L, L.Get(1)); obj != nil {
		var arg1 fmt.ScanState
		if value := LuaValueToScanState(L, L.Get(2)); value != nil {
			arg1 = value
		}
		var arg2 = (rune)(lua.LVAsNumber(L.Get(3)))

		result1 := obj.Scan(arg1, arg2)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Scan'")
	return 0
}

// registerScanner 注册 Scanner 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerScanner(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("fmt.Scanner")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToScanner(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Scan":
				L.Push(L.NewFunction(lua_Scanner_Scan))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToScanner(L, L.Get(1))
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
	creatorFunc := func() fmt.Scanner { return nil }
	convertFunc := ScannerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Scanner"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Scanner", tb)
}

// ============================================================
//
// # State - Lua 类型绑定
//
// ============================================================

// Go 类型: fmt.State
// Lua 类型: State
// Metatable 名称: fmt.State
// LuaValueToState 将 Lua 值转换为 Go fmt.State 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - fmt.State: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToState(L *lua.LState, lv lua.LValue) fmt.State {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(fmt.State)
	if !ok {
		L.ArgError(1, "is not 'fmt.State'")
		return nil
	}
	return obj
}

// StateToLuaValue 将 Go fmt.State 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StateToLuaValue(L *lua.LState, obj fmt.State) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "fmt.State")
}

func lua_State_Write(L *lua.LState) int {
	if obj := LuaValueToState(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.Write(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Write'")
	return 0
}

func lua_State_Width(L *lua.LState) int {
	if obj := LuaValueToState(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Width()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Width'")
	return 0
}

func lua_State_Precision(L *lua.LState) int {
	if obj := LuaValueToState(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Precision()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LBool(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Precision'")
	return 0
}

func lua_State_Flag(L *lua.LState) int {
	if obj := LuaValueToState(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Flag(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Flag'")
	return 0
}

// registerState 注册 State 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerState(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("fmt.State")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToState(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "Write":
				L.Push(L.NewFunction(lua_State_Write))
				return 1
			case "Width":
				L.Push(L.NewFunction(lua_State_Width))
				return 1
			case "Precision":
				L.Push(L.NewFunction(lua_State_Precision))
				return 1
			case "Flag":
				L.Push(L.NewFunction(lua_State_Flag))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToState(L, L.Get(1))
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
	creatorFunc := func() fmt.State { return nil }
	convertFunc := StateToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("State"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("State", tb)
}

// ============================================================
//
// # Stringer - Lua 类型绑定
//
// ============================================================

// Go 类型: fmt.Stringer
// Lua 类型: Stringer
// Metatable 名称: fmt.Stringer
// LuaValueToStringer 将 Lua 值转换为 Go fmt.Stringer 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - fmt.Stringer: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToStringer(L *lua.LState, lv lua.LValue) fmt.Stringer {
	ud, ok := lv.(*lua.LUserData)
	if !ok {
		L.ArgError(1, "not 'userdata'")
		return nil
	}
	obj, ok := ud.Value.(fmt.Stringer)
	if !ok {
		L.ArgError(1, "is not 'fmt.Stringer'")
		return nil
	}
	return obj
}

// StringerToLuaValue 将 Go fmt.Stringer 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func StringerToLuaValue(L *lua.LState, obj fmt.Stringer) lua.LValue {
	return converter.GoAnyToLuaValueWithMetatable(L, obj, "fmt.Stringer")
}

func lua_Stringer_String(L *lua.LState) int {
	if obj := LuaValueToStringer(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerStringer 注册 Stringer 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerStringer(L *lua.LState, module *lua.LTable) {
	mt := L.NewTypeMetatable("fmt.Stringer")
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToStringer(L, L.Get(1))
		key := L.CheckString(2)
		if obj != nil && len(key) > 0 {
			switch key {
			case "String":
				L.Push(L.NewFunction(lua_Stringer_String))
				return 1
			default:
				L.ArgError(2, "'"+key+"' does not exist.")
			}
		}
		return 0
	}))
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(func(L *lua.LState) int {
		obj := LuaValueToStringer(L, L.Get(1))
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
	creatorFunc := func() fmt.Stringer { return nil }
	convertFunc := StringerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Stringer"))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Stringer", tb)
}

func lua_Append(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = []any{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg2 = append(arg2, gv)
	}

	result1 := fmt.Append(arg1, arg2...)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Appendf(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = []any{}
	for i, top := 3, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg3 = append(arg3, gv)
	}

	result1 := fmt.Appendf(arg1, arg2, arg3...)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Appendln(L *lua.LState) int {
	var arg1 = ([]byte)(lua.LVAsString(L.Get(1)))
	var arg2 = []any{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg2 = append(arg2, gv)
	}

	result1 := fmt.Appendln(arg1, arg2...)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Errorf(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = []any{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg2 = append(arg2, gv)
	}

	result1 := fmt.Errorf(arg1, arg2...)

	var lresult1 = converter.GoErrorToLuaValue(result1)
	L.Push(lresult1)
	return 1
}

func lua_FormatString(L *lua.LState) int {
	var arg1 fmt.State
	if value := LuaValueToState(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (rune)(lua.LVAsNumber(L.Get(2)))

	result1 := fmt.FormatString(arg1, arg2)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Fprint(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(io.Writer)
	var arg2 = []any{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg2 = append(arg2, gv)
	}

	result1, result2 := fmt.Fprint(arg1, arg2...)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Fprintf(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(io.Writer)
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = []any{}
	for i, top := 3, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg3 = append(arg3, gv)
	}

	result1, result2 := fmt.Fprintf(arg1, arg2, arg3...)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Fprintln(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(io.Writer)
	var arg2 = []any{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg2 = append(arg2, gv)
	}

	result1, result2 := fmt.Fprintln(arg1, arg2...)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Fscan(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(io.Reader)
	var arg2 = []any{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg2 = append(arg2, gv)
	}

	result1, result2 := fmt.Fscan(arg1, arg2...)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Fscanf(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(io.Reader)
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = []any{}
	for i, top := 3, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg3 = append(arg3, gv)
	}

	result1, result2 := fmt.Fscanf(arg1, arg2, arg3...)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Fscanln(L *lua.LState) int {
	var arg1 = converter.LuaValueToGoAny(L, L.Get(1)).(io.Reader)
	var arg2 = []any{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg2 = append(arg2, gv)
	}

	result1, result2 := fmt.Fscanln(arg1, arg2...)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Print(L *lua.LState) int {
	var arg1 = []any{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg1 = append(arg1, gv)
	}

	result1, result2 := fmt.Print(arg1...)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Printf(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = []any{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg2 = append(arg2, gv)
	}

	result1, result2 := fmt.Printf(arg1, arg2...)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Println(L *lua.LState) int {
	var arg1 = []any{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg1 = append(arg1, gv)
	}

	result1, result2 := fmt.Println(arg1...)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Scan(L *lua.LState) int {
	var arg1 = []any{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg1 = append(arg1, gv)
	}

	result1, result2 := fmt.Scan(arg1...)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Scanf(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = []any{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg2 = append(arg2, gv)
	}

	result1, result2 := fmt.Scanf(arg1, arg2...)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Scanln(L *lua.LState) int {
	var arg1 = []any{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg1 = append(arg1, gv)
	}

	result1, result2 := fmt.Scanln(arg1...)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Sprint(L *lua.LState) int {
	var arg1 = []any{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg1 = append(arg1, gv)
	}

	result1 := fmt.Sprint(arg1...)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Sprintf(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = []any{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg2 = append(arg2, gv)
	}

	result1 := fmt.Sprintf(arg1, arg2...)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Sprintln(L *lua.LState) int {
	var arg1 = []any{}
	for i, top := 1, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg1 = append(arg1, gv)
	}

	result1 := fmt.Sprintln(arg1...)

	var lresult1 = lua.LString(result1)
	L.Push(lresult1)
	return 1
}

func lua_Sscan(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = []any{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg2 = append(arg2, gv)
	}

	result1, result2 := fmt.Sscan(arg1, arg2...)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Sscanf(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 = []any{}
	for i, top := 3, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg3 = append(arg3, gv)
	}

	result1, result2 := fmt.Sscanf(arg1, arg2, arg3...)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Sscanln(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = []any{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv = converter.LuaValueToGoAny(L, L.Get(i))
		arg2 = append(arg2, gv)
	}

	result1, result2 := fmt.Sscanln(arg1, arg2...)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

// loader 模块加载函数
// 当 Lua 调用 require("fmt") 时执行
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
	tb.RawSetString("Append", L.NewFunction(lua_Append))
	tb.RawSetString("Appendf", L.NewFunction(lua_Appendf))
	tb.RawSetString("Appendln", L.NewFunction(lua_Appendln))
	tb.RawSetString("Errorf", L.NewFunction(lua_Errorf))
	tb.RawSetString("FormatString", L.NewFunction(lua_FormatString))
	tb.RawSetString("Fprint", L.NewFunction(lua_Fprint))
	tb.RawSetString("Fprintf", L.NewFunction(lua_Fprintf))
	tb.RawSetString("Fprintln", L.NewFunction(lua_Fprintln))
	tb.RawSetString("Fscan", L.NewFunction(lua_Fscan))
	tb.RawSetString("Fscanf", L.NewFunction(lua_Fscanf))
	tb.RawSetString("Fscanln", L.NewFunction(lua_Fscanln))
	tb.RawSetString("Print", L.NewFunction(lua_Print))
	tb.RawSetString("Printf", L.NewFunction(lua_Printf))
	tb.RawSetString("Println", L.NewFunction(lua_Println))
	tb.RawSetString("Scan", L.NewFunction(lua_Scan))
	tb.RawSetString("Scanf", L.NewFunction(lua_Scanf))
	tb.RawSetString("Scanln", L.NewFunction(lua_Scanln))
	tb.RawSetString("Sprint", L.NewFunction(lua_Sprint))
	tb.RawSetString("Sprintf", L.NewFunction(lua_Sprintf))
	tb.RawSetString("Sprintln", L.NewFunction(lua_Sprintln))
	tb.RawSetString("Sscan", L.NewFunction(lua_Sscan))
	tb.RawSetString("Sscanf", L.NewFunction(lua_Sscanf))
	tb.RawSetString("Sscanln", L.NewFunction(lua_Sscanln))

	// 注册所有类型
	registerFormatter(L, tb)
	registerGoStringer(L, tb)
	registerScanState(L, tb)
	registerScanner(L, tb)
	registerState(L, tb)
	registerStringer(L, tb)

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
//	local mypkg = require("fmt")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
