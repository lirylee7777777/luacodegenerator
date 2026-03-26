package lua_time

import (
	"luacodegenerator/pkg/converter"
	"time"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "time"

// ============================================================
//
// # Duration - Lua 类型绑定
//
// ============================================================

// Go 类型: *time.Duration
// Lua 类型: Duration
// Metatable 名称: time.Duration
// LuaValueToDuration 将 Lua 值转换为 Go *time.Duration 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *time.Duration: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToDuration(L *lua.LState, lv lua.LValue) *time.Duration {
	return converter.LuaValueToGoGeneric[*time.Duration](L, lv)
}

// DurationToLuaValue 将 Go *time.Duration 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func DurationToLuaValue(L *lua.LState, obj *time.Duration) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Duration_Abs(L *lua.LState) int {
	if obj := LuaValueToDuration(L, L.Get(1)); obj != nil {

		result1 := obj.Abs()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Abs'")
	return 0
}

func lua_Duration_Hours(L *lua.LState) int {
	if obj := LuaValueToDuration(L, L.Get(1)); obj != nil {

		result1 := obj.Hours()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Hours'")
	return 0
}

func lua_Duration_Microseconds(L *lua.LState) int {
	if obj := LuaValueToDuration(L, L.Get(1)); obj != nil {

		result1 := obj.Microseconds()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Microseconds'")
	return 0
}

func lua_Duration_Milliseconds(L *lua.LState) int {
	if obj := LuaValueToDuration(L, L.Get(1)); obj != nil {

		result1 := obj.Milliseconds()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Milliseconds'")
	return 0
}

func lua_Duration_Minutes(L *lua.LState) int {
	if obj := LuaValueToDuration(L, L.Get(1)); obj != nil {

		result1 := obj.Minutes()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Minutes'")
	return 0
}

func lua_Duration_Nanoseconds(L *lua.LState) int {
	if obj := LuaValueToDuration(L, L.Get(1)); obj != nil {

		result1 := obj.Nanoseconds()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Nanoseconds'")
	return 0
}

func lua_Duration_Round(L *lua.LState) int {
	if obj := LuaValueToDuration(L, L.Get(1)); obj != nil {
		var arg1 = (time.Duration)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Round(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Round'")
	return 0
}

func lua_Duration_Seconds(L *lua.LState) int {
	if obj := LuaValueToDuration(L, L.Get(1)); obj != nil {

		result1 := obj.Seconds()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Seconds'")
	return 0
}

func lua_Duration_String(L *lua.LState) int {
	if obj := LuaValueToDuration(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Duration_Truncate(L *lua.LState) int {
	if obj := LuaValueToDuration(L, L.Get(1)); obj != nil {
		var arg1 = (time.Duration)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Truncate(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Truncate'")
	return 0
}

// registerDuration 注册 Duration 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerDuration(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*time.Duration](L)
	L.SetField(mt, "__metatable", lua.LString("time.Duration"))
	getter := map[string]func(L *lua.LState, obj *time.Duration) lua.LValue{
		"Abs":          func(L *lua.LState, obj *time.Duration) lua.LValue { return L.NewFunction(lua_Duration_Abs) },
		"Hours":        func(L *lua.LState, obj *time.Duration) lua.LValue { return L.NewFunction(lua_Duration_Hours) },
		"Microseconds": func(L *lua.LState, obj *time.Duration) lua.LValue { return L.NewFunction(lua_Duration_Microseconds) },
		"Milliseconds": func(L *lua.LState, obj *time.Duration) lua.LValue { return L.NewFunction(lua_Duration_Milliseconds) },
		"Minutes":      func(L *lua.LState, obj *time.Duration) lua.LValue { return L.NewFunction(lua_Duration_Minutes) },
		"Nanoseconds":  func(L *lua.LState, obj *time.Duration) lua.LValue { return L.NewFunction(lua_Duration_Nanoseconds) },
		"Round":        func(L *lua.LState, obj *time.Duration) lua.LValue { return L.NewFunction(lua_Duration_Round) },
		"Seconds":      func(L *lua.LState, obj *time.Duration) lua.LValue { return L.NewFunction(lua_Duration_Seconds) },
		"String":       func(L *lua.LState, obj *time.Duration) lua.LValue { return L.NewFunction(lua_Duration_String) },
		"Truncate":     func(L *lua.LState, obj *time.Duration) lua.LValue { return L.NewFunction(lua_Duration_Truncate) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToDuration)))

	setter := map[string]func(L *lua.LState, obj *time.Duration, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToDuration)))

	// 注册构造方法
	creatorFunc := func() *time.Duration { return new(time.Duration) }
	convertFunc := DurationToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Duration"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*time.Duration](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Duration", tb)
}

// ============================================================
//
// # Location - Lua 类型绑定
//
// ============================================================

// Go 类型: *time.Location
// Lua 类型: Location
// Metatable 名称: time.Location
// LuaValueToLocation 将 Lua 值转换为 Go *time.Location 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *time.Location: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToLocation(L *lua.LState, lv lua.LValue) *time.Location {
	return converter.LuaValueToGoGeneric[*time.Location](L, lv)
}

// LocationToLuaValue 将 Go *time.Location 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func LocationToLuaValue(L *lua.LState, obj *time.Location) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Location_String(L *lua.LState) int {
	if obj := LuaValueToLocation(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerLocation 注册 Location 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerLocation(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*time.Location](L)
	L.SetField(mt, "__metatable", lua.LString("time.Location"))
	getter := map[string]func(L *lua.LState, obj *time.Location) lua.LValue{
		"String": func(L *lua.LState, obj *time.Location) lua.LValue { return L.NewFunction(lua_Location_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToLocation)))

	setter := map[string]func(L *lua.LState, obj *time.Location, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToLocation)))

	// 注册构造方法
	creatorFunc := func() *time.Location { return new(time.Location) }
	convertFunc := LocationToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Location"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*time.Location](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Location", tb)
}

// ============================================================
//
// # Month - Lua 类型绑定
//
// ============================================================

// Go 类型: *time.Month
// Lua 类型: Month
// Metatable 名称: time.Month
// LuaValueToMonth 将 Lua 值转换为 Go *time.Month 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *time.Month: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToMonth(L *lua.LState, lv lua.LValue) *time.Month {
	return converter.LuaValueToGoGeneric[*time.Month](L, lv)
}

// MonthToLuaValue 将 Go *time.Month 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func MonthToLuaValue(L *lua.LState, obj *time.Month) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Month_String(L *lua.LState) int {
	if obj := LuaValueToMonth(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerMonth 注册 Month 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerMonth(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*time.Month](L)
	L.SetField(mt, "__metatable", lua.LString("time.Month"))
	getter := map[string]func(L *lua.LState, obj *time.Month) lua.LValue{
		"String": func(L *lua.LState, obj *time.Month) lua.LValue { return L.NewFunction(lua_Month_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToMonth)))

	setter := map[string]func(L *lua.LState, obj *time.Month, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToMonth)))

	// 注册构造方法
	creatorFunc := func() *time.Month { return new(time.Month) }
	convertFunc := MonthToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Month"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*time.Month](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Month", tb)
}

// ============================================================
//
// # ParseError - Lua 类型绑定
//
// ============================================================

// Go 类型: *time.ParseError
// Lua 类型: ParseError
// Metatable 名称: time.ParseError
// LuaValueToParseError 将 Lua 值转换为 Go *time.ParseError 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *time.ParseError: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToParseError(L *lua.LState, lv lua.LValue) *time.ParseError {
	return converter.LuaValueToGoGeneric[*time.ParseError](L, lv)
}

// ParseErrorToLuaValue 将 Go *time.ParseError 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func ParseErrorToLuaValue(L *lua.LState, obj *time.ParseError) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_ParseError_Layout_getter 获取 ParseError.Layout 字段值
// Lua 用法: local value = obj.Layout
func lua_ParseError_Layout_getter(L *lua.LState, obj *time.ParseError) lua.LValue {
	var Layout = lua.LString(obj.Layout)
	return Layout
}

// lua_ParseError_Layout_setter 设置 ParseError.Layout 字段值
// Lua 用法: obj.Layout = value
func lua_ParseError_Layout_setter(L *lua.LState, obj *time.ParseError, index int) int {
	var Layout = (string)(lua.LVAsString(L.Get(index)))
	obj.Layout = Layout
	return 0
}

// lua_ParseError_LayoutElem_getter 获取 ParseError.LayoutElem 字段值
// Lua 用法: local value = obj.LayoutElem
func lua_ParseError_LayoutElem_getter(L *lua.LState, obj *time.ParseError) lua.LValue {
	var LayoutElem = lua.LString(obj.LayoutElem)
	return LayoutElem
}

// lua_ParseError_LayoutElem_setter 设置 ParseError.LayoutElem 字段值
// Lua 用法: obj.LayoutElem = value
func lua_ParseError_LayoutElem_setter(L *lua.LState, obj *time.ParseError, index int) int {
	var LayoutElem = (string)(lua.LVAsString(L.Get(index)))
	obj.LayoutElem = LayoutElem
	return 0
}

// lua_ParseError_Message_getter 获取 ParseError.Message 字段值
// Lua 用法: local value = obj.Message
func lua_ParseError_Message_getter(L *lua.LState, obj *time.ParseError) lua.LValue {
	var Message = lua.LString(obj.Message)
	return Message
}

// lua_ParseError_Message_setter 设置 ParseError.Message 字段值
// Lua 用法: obj.Message = value
func lua_ParseError_Message_setter(L *lua.LState, obj *time.ParseError, index int) int {
	var Message = (string)(lua.LVAsString(L.Get(index)))
	obj.Message = Message
	return 0
}

// lua_ParseError_Value_getter 获取 ParseError.Value 字段值
// Lua 用法: local value = obj.Value
func lua_ParseError_Value_getter(L *lua.LState, obj *time.ParseError) lua.LValue {
	var Value = lua.LString(obj.Value)
	return Value
}

// lua_ParseError_Value_setter 设置 ParseError.Value 字段值
// Lua 用法: obj.Value = value
func lua_ParseError_Value_setter(L *lua.LState, obj *time.ParseError, index int) int {
	var Value = (string)(lua.LVAsString(L.Get(index)))
	obj.Value = Value
	return 0
}

// lua_ParseError_ValueElem_getter 获取 ParseError.ValueElem 字段值
// Lua 用法: local value = obj.ValueElem
func lua_ParseError_ValueElem_getter(L *lua.LState, obj *time.ParseError) lua.LValue {
	var ValueElem = lua.LString(obj.ValueElem)
	return ValueElem
}

// lua_ParseError_ValueElem_setter 设置 ParseError.ValueElem 字段值
// Lua 用法: obj.ValueElem = value
func lua_ParseError_ValueElem_setter(L *lua.LState, obj *time.ParseError, index int) int {
	var ValueElem = (string)(lua.LVAsString(L.Get(index)))
	obj.ValueElem = ValueElem
	return 0
}

func lua_ParseError_Error(L *lua.LState) int {
	if obj := LuaValueToParseError(L, L.Get(1)); obj != nil {

		result1 := obj.Error()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Error'")
	return 0
}

// registerParseError 注册 ParseError 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerParseError(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*time.ParseError](L)
	L.SetField(mt, "__metatable", lua.LString("time.ParseError"))
	getter := map[string]func(L *lua.LState, obj *time.ParseError) lua.LValue{
		"Layout":     lua_ParseError_Layout_getter,
		"LayoutElem": lua_ParseError_LayoutElem_getter,
		"Message":    lua_ParseError_Message_getter,
		"Value":      lua_ParseError_Value_getter,
		"ValueElem":  lua_ParseError_ValueElem_getter,
		"Error":      func(L *lua.LState, obj *time.ParseError) lua.LValue { return L.NewFunction(lua_ParseError_Error) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToParseError)))

	setter := map[string]func(L *lua.LState, obj *time.ParseError, idx int) int{
		"Layout":     lua_ParseError_Layout_setter,
		"LayoutElem": lua_ParseError_LayoutElem_setter,
		"Message":    lua_ParseError_Message_setter,
		"Value":      lua_ParseError_Value_setter,
		"ValueElem":  lua_ParseError_ValueElem_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToParseError)))

	// 注册构造方法
	creatorFunc := func() *time.ParseError { return new(time.ParseError) }
	convertFunc := ParseErrorToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("ParseError"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*time.ParseError](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("ParseError", tb)
}

// ============================================================
//
// # Ticker - Lua 类型绑定
//
// ============================================================

// Go 类型: *time.Ticker
// Lua 类型: Ticker
// Metatable 名称: time.Ticker
// LuaValueToTicker 将 Lua 值转换为 Go *time.Ticker 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *time.Ticker: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTicker(L *lua.LState, lv lua.LValue) *time.Ticker {
	return converter.LuaValueToGoGeneric[*time.Ticker](L, lv)
}

// TickerToLuaValue 将 Go *time.Ticker 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TickerToLuaValue(L *lua.LState, obj *time.Ticker) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Ticker_Reset(L *lua.LState) int {
	if obj := LuaValueToTicker(L, L.Get(1)); obj != nil {
		var arg1 = (time.Duration)(lua.LVAsNumber(L.Get(2)))

		obj.Reset(arg1)

		return 0
	}
	L.ArgError(1, "does not 'Reset'")
	return 0
}

func lua_Ticker_Stop(L *lua.LState) int {
	if obj := LuaValueToTicker(L, L.Get(1)); obj != nil {

		obj.Stop()

		return 0
	}
	L.ArgError(1, "does not 'Stop'")
	return 0
}

// registerTicker 注册 Ticker 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTicker(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*time.Ticker](L)
	L.SetField(mt, "__metatable", lua.LString("time.Ticker"))
	getter := map[string]func(L *lua.LState, obj *time.Ticker) lua.LValue{
		"Reset": func(L *lua.LState, obj *time.Ticker) lua.LValue { return L.NewFunction(lua_Ticker_Reset) },
		"Stop":  func(L *lua.LState, obj *time.Ticker) lua.LValue { return L.NewFunction(lua_Ticker_Stop) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTicker)))

	setter := map[string]func(L *lua.LState, obj *time.Ticker, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTicker)))

	// 注册构造方法
	creatorFunc := func() *time.Ticker { return new(time.Ticker) }
	convertFunc := TickerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Ticker"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*time.Ticker](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Ticker", tb)
}

// ============================================================
//
// # Time - Lua 类型绑定
//
// ============================================================

// Go 类型: *time.Time
// Lua 类型: Time
// Metatable 名称: time.Time
// LuaValueToTime 将 Lua 值转换为 Go *time.Time 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *time.Time: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTime(L *lua.LState, lv lua.LValue) *time.Time {
	return converter.LuaValueToGoGeneric[*time.Time](L, lv)
}

// TimeToLuaValue 将 Go *time.Time 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TimeToLuaValue(L *lua.LState, obj *time.Time) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Time_Add(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 = (time.Duration)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Add(arg1)

		var lresult1 = TimeToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Add'")
	return 0
}

func lua_Time_AddDate(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 = (int)(lua.LVAsNumber(L.Get(2)))
		var arg2 = (int)(lua.LVAsNumber(L.Get(3)))
		var arg3 = (int)(lua.LVAsNumber(L.Get(4)))

		result1 := obj.AddDate(arg1, arg2, arg3)

		var lresult1 = TimeToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'AddDate'")
	return 0
}

func lua_Time_After(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := LuaValueToTime(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.After(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'After'")
	return 0
}

func lua_Time_AppendBinary(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.AppendBinary(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'AppendBinary'")
	return 0
}

func lua_Time_AppendFormat(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))
		var arg2 = (string)(lua.LVAsString(L.Get(3)))

		result1 := obj.AppendFormat(arg1, arg2)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'AppendFormat'")
	return 0
}

func lua_Time_AppendText(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1, result2 := obj.AppendText(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'AppendText'")
	return 0
}

func lua_Time_Before(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := LuaValueToTime(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.Before(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Before'")
	return 0
}

func lua_Time_Clock(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1, result2, result3 := obj.Clock()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		var lresult3 = lua.LNumber(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'Clock'")
	return 0
}

func lua_Time_Compare(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := LuaValueToTime(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.Compare(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Compare'")
	return 0
}

func lua_Time_Date(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1, result2, result3 := obj.Date()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		var lresult3 = lua.LNumber(result3)
		L.Push(lresult3)
		return 3
	}
	L.ArgError(1, "does not 'Date'")
	return 0
}

func lua_Time_Day(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.Day()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Day'")
	return 0
}

func lua_Time_Equal(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := LuaValueToTime(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.Equal(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Equal'")
	return 0
}

func lua_Time_Format(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 = (string)(lua.LVAsString(L.Get(2)))

		result1 := obj.Format(arg1)

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Format'")
	return 0
}

func lua_Time_GoString(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.GoString()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GoString'")
	return 0
}

func lua_Time_GobDecode(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.GobDecode(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'GobDecode'")
	return 0
}

func lua_Time_GobEncode(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1, result2 := obj.GobEncode()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'GobEncode'")
	return 0
}

func lua_Time_Hour(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.Hour()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Hour'")
	return 0
}

func lua_Time_ISOWeek(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1, result2 := obj.ISOWeek()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ISOWeek'")
	return 0
}

func lua_Time_In(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 *time.Location
		if value := LuaValueToLocation(L, L.Get(2)); value != nil {
			arg1 = value
		}

		result1 := obj.In(arg1)

		var lresult1 = TimeToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'In'")
	return 0
}

func lua_Time_IsDST(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.IsDST()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsDST'")
	return 0
}

func lua_Time_IsZero(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.IsZero()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'IsZero'")
	return 0
}

func lua_Time_Local(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.Local()

		var lresult1 = TimeToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Local'")
	return 0
}

func lua_Time_Location(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.Location()

		var lresult1 = LocationToLuaValue(L, result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Location'")
	return 0
}

func lua_Time_MarshalBinary(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1, result2 := obj.MarshalBinary()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'MarshalBinary'")
	return 0
}

func lua_Time_MarshalJSON(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1, result2 := obj.MarshalJSON()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'MarshalJSON'")
	return 0
}

func lua_Time_MarshalText(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1, result2 := obj.MarshalText()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = converter.GoErrorToLuaValue(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'MarshalText'")
	return 0
}

func lua_Time_Minute(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.Minute()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Minute'")
	return 0
}

func lua_Time_Month(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.Month()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Month'")
	return 0
}

func lua_Time_Nanosecond(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.Nanosecond()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Nanosecond'")
	return 0
}

func lua_Time_Round(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 = (time.Duration)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Round(arg1)

		var lresult1 = TimeToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Round'")
	return 0
}

func lua_Time_Second(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.Second()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Second'")
	return 0
}

func lua_Time_String(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

func lua_Time_Sub(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 time.Time
		if value := LuaValueToTime(L, L.Get(2)); value != nil {
			arg1 = *value
		}

		result1 := obj.Sub(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Sub'")
	return 0
}

func lua_Time_Truncate(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 = (time.Duration)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Truncate(arg1)

		var lresult1 = TimeToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Truncate'")
	return 0
}

func lua_Time_UTC(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.UTC()

		var lresult1 = TimeToLuaValue(L, &result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UTC'")
	return 0
}

func lua_Time_Unix(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.Unix()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Unix'")
	return 0
}

func lua_Time_UnixMicro(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.UnixMicro()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnixMicro'")
	return 0
}

func lua_Time_UnixMilli(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.UnixMilli()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnixMilli'")
	return 0
}

func lua_Time_UnixNano(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.UnixNano()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnixNano'")
	return 0
}

func lua_Time_UnmarshalBinary(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.UnmarshalBinary(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnmarshalBinary'")
	return 0
}

func lua_Time_UnmarshalJSON(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.UnmarshalJSON(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnmarshalJSON'")
	return 0
}

func lua_Time_UnmarshalText(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {
		var arg1 = ([]byte)(lua.LVAsString(L.Get(2)))

		result1 := obj.UnmarshalText(arg1)

		var lresult1 = converter.GoErrorToLuaValue(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'UnmarshalText'")
	return 0
}

func lua_Time_Weekday(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.Weekday()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Weekday'")
	return 0
}

func lua_Time_Year(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.Year()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Year'")
	return 0
}

func lua_Time_YearDay(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1 := obj.YearDay()

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'YearDay'")
	return 0
}

func lua_Time_Zone(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1, result2 := obj.Zone()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		var lresult2 = lua.LNumber(result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'Zone'")
	return 0
}

func lua_Time_ZoneBounds(L *lua.LState) int {
	if obj := LuaValueToTime(L, L.Get(1)); obj != nil {

		result1, result2 := obj.ZoneBounds()

		var lresult1 = TimeToLuaValue(L, &result1)
		L.Push(lresult1)
		var lresult2 = TimeToLuaValue(L, &result2)
		L.Push(lresult2)
		return 2
	}
	L.ArgError(1, "does not 'ZoneBounds'")
	return 0
}

// registerTime 注册 Time 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTime(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*time.Time](L)
	L.SetField(mt, "__metatable", lua.LString("time.Time"))
	getter := map[string]func(L *lua.LState, obj *time.Time) lua.LValue{
		"Add":             func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Add) },
		"AddDate":         func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_AddDate) },
		"After":           func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_After) },
		"AppendBinary":    func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_AppendBinary) },
		"AppendFormat":    func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_AppendFormat) },
		"AppendText":      func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_AppendText) },
		"Before":          func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Before) },
		"Clock":           func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Clock) },
		"Compare":         func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Compare) },
		"Date":            func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Date) },
		"Day":             func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Day) },
		"Equal":           func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Equal) },
		"Format":          func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Format) },
		"GoString":        func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_GoString) },
		"GobDecode":       func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_GobDecode) },
		"GobEncode":       func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_GobEncode) },
		"Hour":            func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Hour) },
		"ISOWeek":         func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_ISOWeek) },
		"In":              func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_In) },
		"IsDST":           func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_IsDST) },
		"IsZero":          func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_IsZero) },
		"Local":           func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Local) },
		"Location":        func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Location) },
		"MarshalBinary":   func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_MarshalBinary) },
		"MarshalJSON":     func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_MarshalJSON) },
		"MarshalText":     func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_MarshalText) },
		"Minute":          func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Minute) },
		"Month":           func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Month) },
		"Nanosecond":      func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Nanosecond) },
		"Round":           func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Round) },
		"Second":          func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Second) },
		"String":          func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_String) },
		"Sub":             func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Sub) },
		"Truncate":        func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Truncate) },
		"UTC":             func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_UTC) },
		"Unix":            func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Unix) },
		"UnixMicro":       func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_UnixMicro) },
		"UnixMilli":       func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_UnixMilli) },
		"UnixNano":        func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_UnixNano) },
		"UnmarshalBinary": func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_UnmarshalBinary) },
		"UnmarshalJSON":   func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_UnmarshalJSON) },
		"UnmarshalText":   func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_UnmarshalText) },
		"Weekday":         func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Weekday) },
		"Year":            func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Year) },
		"YearDay":         func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_YearDay) },
		"Zone":            func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_Zone) },
		"ZoneBounds":      func(L *lua.LState, obj *time.Time) lua.LValue { return L.NewFunction(lua_Time_ZoneBounds) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTime)))

	setter := map[string]func(L *lua.LState, obj *time.Time, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTime)))

	// 注册构造方法
	creatorFunc := func() *time.Time { return new(time.Time) }
	convertFunc := TimeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Time"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*time.Time](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Time", tb)
}

// ============================================================
//
// # Timer - Lua 类型绑定
//
// ============================================================

// Go 类型: *time.Timer
// Lua 类型: Timer
// Metatable 名称: time.Timer
// LuaValueToTimer 将 Lua 值转换为 Go *time.Timer 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *time.Timer: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToTimer(L *lua.LState, lv lua.LValue) *time.Timer {
	return converter.LuaValueToGoGeneric[*time.Timer](L, lv)
}

// TimerToLuaValue 将 Go *time.Timer 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func TimerToLuaValue(L *lua.LState, obj *time.Timer) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Timer_Reset(L *lua.LState) int {
	if obj := LuaValueToTimer(L, L.Get(1)); obj != nil {
		var arg1 = (time.Duration)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.Reset(arg1)

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Reset'")
	return 0
}

func lua_Timer_Stop(L *lua.LState) int {
	if obj := LuaValueToTimer(L, L.Get(1)); obj != nil {

		result1 := obj.Stop()

		var lresult1 = lua.LBool(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'Stop'")
	return 0
}

// registerTimer 注册 Timer 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerTimer(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*time.Timer](L)
	L.SetField(mt, "__metatable", lua.LString("time.Timer"))
	getter := map[string]func(L *lua.LState, obj *time.Timer) lua.LValue{
		"Reset": func(L *lua.LState, obj *time.Timer) lua.LValue { return L.NewFunction(lua_Timer_Reset) },
		"Stop":  func(L *lua.LState, obj *time.Timer) lua.LValue { return L.NewFunction(lua_Timer_Stop) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToTimer)))

	setter := map[string]func(L *lua.LState, obj *time.Timer, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToTimer)))

	// 注册构造方法
	creatorFunc := func() *time.Timer { return new(time.Timer) }
	convertFunc := TimerToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Timer"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*time.Timer](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Timer", tb)
}

// ============================================================
//
// # Weekday - Lua 类型绑定
//
// ============================================================

// Go 类型: *time.Weekday
// Lua 类型: Weekday
// Metatable 名称: time.Weekday
// LuaValueToWeekday 将 Lua 值转换为 Go *time.Weekday 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *time.Weekday: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToWeekday(L *lua.LState, lv lua.LValue) *time.Weekday {
	return converter.LuaValueToGoGeneric[*time.Weekday](L, lv)
}

// WeekdayToLuaValue 将 Go *time.Weekday 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func WeekdayToLuaValue(L *lua.LState, obj *time.Weekday) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_Weekday_String(L *lua.LState) int {
	if obj := LuaValueToWeekday(L, L.Get(1)); obj != nil {

		result1 := obj.String()

		var lresult1 = lua.LString(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'String'")
	return 0
}

// registerWeekday 注册 Weekday 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerWeekday(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*time.Weekday](L)
	L.SetField(mt, "__metatable", lua.LString("time.Weekday"))
	getter := map[string]func(L *lua.LState, obj *time.Weekday) lua.LValue{
		"String": func(L *lua.LState, obj *time.Weekday) lua.LValue { return L.NewFunction(lua_Weekday_String) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToWeekday)))

	setter := map[string]func(L *lua.LState, obj *time.Weekday, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToWeekday)))

	// 注册构造方法
	creatorFunc := func() *time.Weekday { return new(time.Weekday) }
	convertFunc := WeekdayToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Weekday"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*time.Weekday](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Weekday", tb)
}

func lua_After(L *lua.LState) int {
	var arg1 = (time.Duration)(lua.LVAsNumber(L.Get(1)))

	result1 := time.After(arg1)

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_AfterFunc(L *lua.LState) int {
	var arg1 = (time.Duration)(lua.LVAsNumber(L.Get(1)))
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

	result1 := time.AfterFunc(arg1, arg2)

	var lresult1 = TimerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Date(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (time.Month)(lua.LVAsNumber(L.Get(2)))
	var arg3 = (int)(lua.LVAsNumber(L.Get(3)))
	var arg4 = (int)(lua.LVAsNumber(L.Get(4)))
	var arg5 = (int)(lua.LVAsNumber(L.Get(5)))
	var arg6 = (int)(lua.LVAsNumber(L.Get(6)))
	var arg7 = (int)(lua.LVAsNumber(L.Get(7)))
	var arg8 *time.Location
	if value := LuaValueToLocation(L, L.Get(8)); value != nil {
		arg8 = value
	}

	result1 := time.Date(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8)

	var lresult1 = TimeToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_FixedZone(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (int)(lua.LVAsNumber(L.Get(2)))

	result1 := time.FixedZone(arg1, arg2)

	var lresult1 = LocationToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_LoadLocation(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := time.LoadLocation(arg1)

	var lresult1 = LocationToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_LoadLocationFromTZData(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = ([]byte)(lua.LVAsString(L.Get(2)))

	result1, result2 := time.LoadLocationFromTZData(arg1, arg2)

	var lresult1 = LocationToLuaValue(L, result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_NewTicker(L *lua.LState) int {
	var arg1 = (time.Duration)(lua.LVAsNumber(L.Get(1)))

	result1 := time.NewTicker(arg1)

	var lresult1 = TickerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_NewTimer(L *lua.LState) int {
	var arg1 = (time.Duration)(lua.LVAsNumber(L.Get(1)))

	result1 := time.NewTimer(arg1)

	var lresult1 = TimerToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Now(L *lua.LState) int {

	result1 := time.Now()

	var lresult1 = TimeToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_Parse(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))

	result1, result2 := time.Parse(arg1, arg2)

	var lresult1 = TimeToLuaValue(L, &result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseDuration(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))

	result1, result2 := time.ParseDuration(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_ParseInLocation(L *lua.LState) int {
	var arg1 = (string)(lua.LVAsString(L.Get(1)))
	var arg2 = (string)(lua.LVAsString(L.Get(2)))
	var arg3 *time.Location
	if value := LuaValueToLocation(L, L.Get(3)); value != nil {
		arg3 = value
	}

	result1, result2 := time.ParseInLocation(arg1, arg2, arg3)

	var lresult1 = TimeToLuaValue(L, &result1)
	L.Push(lresult1)
	var lresult2 = converter.GoErrorToLuaValue(result2)
	L.Push(lresult2)
	return 2
}

func lua_Since(L *lua.LState) int {
	var arg1 time.Time
	if value := LuaValueToTime(L, L.Get(1)); value != nil {
		arg1 = *value
	}

	result1 := time.Since(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_Sleep(L *lua.LState) int {
	var arg1 = (time.Duration)(lua.LVAsNumber(L.Get(1)))

	time.Sleep(arg1)

	return 0
}

func lua_Tick(L *lua.LState) int {
	var arg1 = (time.Duration)(lua.LVAsNumber(L.Get(1)))

	result1 := time.Tick(arg1)

	var lresult1 = converter.GoGenericToLuaValue(L, result1)
	L.Push(lresult1)
	return 1
}

func lua_Unix(L *lua.LState) int {
	var arg1 = (int64)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (int64)(lua.LVAsNumber(L.Get(2)))

	result1 := time.Unix(arg1, arg2)

	var lresult1 = TimeToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_UnixMicro(L *lua.LState) int {
	var arg1 = (int64)(lua.LVAsNumber(L.Get(1)))

	result1 := time.UnixMicro(arg1)

	var lresult1 = TimeToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_UnixMilli(L *lua.LState) int {
	var arg1 = (int64)(lua.LVAsNumber(L.Get(1)))

	result1 := time.UnixMilli(arg1)

	var lresult1 = TimeToLuaValue(L, &result1)
	L.Push(lresult1)
	return 1
}

func lua_Until(L *lua.LState) int {
	var arg1 time.Time
	if value := LuaValueToTime(L, L.Get(1)); value != nil {
		arg1 = *value
	}

	result1 := time.Until(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

// lua_Local_getter 获取 Local 字段值
// Lua 用法: local value = obj.Local
func lua_Local_getter(L *lua.LState) lua.LValue {
	var Local = LocationToLuaValue(L, time.Local)
	return Local
}

// lua_Local_setter 设置 Local 字段值
// Lua 用法: obj.Local = value
func lua_Local_setter(L *lua.LState, index int) int {
	var Local *time.Location
	if value := LuaValueToLocation(L, L.Get(index)); value != nil {
		Local = value
	}
	time.Local = Local
	return 0
}

// lua_UTC_getter 获取 UTC 字段值
// Lua 用法: local value = obj.UTC
func lua_UTC_getter(L *lua.LState) lua.LValue {
	var UTC = LocationToLuaValue(L, time.UTC)
	return UTC
}

// lua_UTC_setter 设置 UTC 字段值
// Lua 用法: obj.UTC = value
func lua_UTC_setter(L *lua.LState, index int) int {
	var UTC *time.Location
	if value := LuaValueToLocation(L, L.Get(index)); value != nil {
		UTC = value
	}
	time.UTC = UTC
	return 0
}

// lua_ANSIC_getter 获取常量 ANSIC 的值
// Lua 用法: local value = mypkg.ANSIC
// 注意: 常量只读，无 setter
func lua_ANSIC_getter(L *lua.LState) lua.LValue {
	var ANSIC = lua.LString(time.ANSIC)
	return ANSIC
}

// lua_April_getter 获取常量 April 的值
// Lua 用法: local value = mypkg.April
// 注意: 常量只读，无 setter
func lua_April_getter(L *lua.LState) lua.LValue {
	var April = lua.LNumber(time.April)
	return April
}

// lua_August_getter 获取常量 August 的值
// Lua 用法: local value = mypkg.August
// 注意: 常量只读，无 setter
func lua_August_getter(L *lua.LState) lua.LValue {
	var August = lua.LNumber(time.August)
	return August
}

// lua_DateOnly_getter 获取常量 DateOnly 的值
// Lua 用法: local value = mypkg.DateOnly
// 注意: 常量只读，无 setter
func lua_DateOnly_getter(L *lua.LState) lua.LValue {
	var DateOnly = lua.LString(time.DateOnly)
	return DateOnly
}

// lua_DateTime_getter 获取常量 DateTime 的值
// Lua 用法: local value = mypkg.DateTime
// 注意: 常量只读，无 setter
func lua_DateTime_getter(L *lua.LState) lua.LValue {
	var DateTime = lua.LString(time.DateTime)
	return DateTime
}

// lua_December_getter 获取常量 December 的值
// Lua 用法: local value = mypkg.December
// 注意: 常量只读，无 setter
func lua_December_getter(L *lua.LState) lua.LValue {
	var December = lua.LNumber(time.December)
	return December
}

// lua_February_getter 获取常量 February 的值
// Lua 用法: local value = mypkg.February
// 注意: 常量只读，无 setter
func lua_February_getter(L *lua.LState) lua.LValue {
	var February = lua.LNumber(time.February)
	return February
}

// lua_Friday_getter 获取常量 Friday 的值
// Lua 用法: local value = mypkg.Friday
// 注意: 常量只读，无 setter
func lua_Friday_getter(L *lua.LState) lua.LValue {
	var Friday = lua.LNumber(time.Friday)
	return Friday
}

// lua_Hour_getter 获取常量 Hour 的值
// Lua 用法: local value = mypkg.Hour
// 注意: 常量只读，无 setter
func lua_Hour_getter(L *lua.LState) lua.LValue {
	var Hour = lua.LNumber(time.Hour)
	return Hour
}

// lua_January_getter 获取常量 January 的值
// Lua 用法: local value = mypkg.January
// 注意: 常量只读，无 setter
func lua_January_getter(L *lua.LState) lua.LValue {
	var January = lua.LNumber(time.January)
	return January
}

// lua_July_getter 获取常量 July 的值
// Lua 用法: local value = mypkg.July
// 注意: 常量只读，无 setter
func lua_July_getter(L *lua.LState) lua.LValue {
	var July = lua.LNumber(time.July)
	return July
}

// lua_June_getter 获取常量 June 的值
// Lua 用法: local value = mypkg.June
// 注意: 常量只读，无 setter
func lua_June_getter(L *lua.LState) lua.LValue {
	var June = lua.LNumber(time.June)
	return June
}

// lua_Kitchen_getter 获取常量 Kitchen 的值
// Lua 用法: local value = mypkg.Kitchen
// 注意: 常量只读，无 setter
func lua_Kitchen_getter(L *lua.LState) lua.LValue {
	var Kitchen = lua.LString(time.Kitchen)
	return Kitchen
}

// lua_Layout_getter 获取常量 Layout 的值
// Lua 用法: local value = mypkg.Layout
// 注意: 常量只读，无 setter
func lua_Layout_getter(L *lua.LState) lua.LValue {
	var Layout = lua.LString(time.Layout)
	return Layout
}

// lua_March_getter 获取常量 March 的值
// Lua 用法: local value = mypkg.March
// 注意: 常量只读，无 setter
func lua_March_getter(L *lua.LState) lua.LValue {
	var March = lua.LNumber(time.March)
	return March
}

// lua_May_getter 获取常量 May 的值
// Lua 用法: local value = mypkg.May
// 注意: 常量只读，无 setter
func lua_May_getter(L *lua.LState) lua.LValue {
	var May = lua.LNumber(time.May)
	return May
}

// lua_Microsecond_getter 获取常量 Microsecond 的值
// Lua 用法: local value = mypkg.Microsecond
// 注意: 常量只读，无 setter
func lua_Microsecond_getter(L *lua.LState) lua.LValue {
	var Microsecond = lua.LNumber(time.Microsecond)
	return Microsecond
}

// lua_Millisecond_getter 获取常量 Millisecond 的值
// Lua 用法: local value = mypkg.Millisecond
// 注意: 常量只读，无 setter
func lua_Millisecond_getter(L *lua.LState) lua.LValue {
	var Millisecond = lua.LNumber(time.Millisecond)
	return Millisecond
}

// lua_Minute_getter 获取常量 Minute 的值
// Lua 用法: local value = mypkg.Minute
// 注意: 常量只读，无 setter
func lua_Minute_getter(L *lua.LState) lua.LValue {
	var Minute = lua.LNumber(time.Minute)
	return Minute
}

// lua_Monday_getter 获取常量 Monday 的值
// Lua 用法: local value = mypkg.Monday
// 注意: 常量只读，无 setter
func lua_Monday_getter(L *lua.LState) lua.LValue {
	var Monday = lua.LNumber(time.Monday)
	return Monday
}

// lua_Nanosecond_getter 获取常量 Nanosecond 的值
// Lua 用法: local value = mypkg.Nanosecond
// 注意: 常量只读，无 setter
func lua_Nanosecond_getter(L *lua.LState) lua.LValue {
	var Nanosecond = lua.LNumber(time.Nanosecond)
	return Nanosecond
}

// lua_November_getter 获取常量 November 的值
// Lua 用法: local value = mypkg.November
// 注意: 常量只读，无 setter
func lua_November_getter(L *lua.LState) lua.LValue {
	var November = lua.LNumber(time.November)
	return November
}

// lua_October_getter 获取常量 October 的值
// Lua 用法: local value = mypkg.October
// 注意: 常量只读，无 setter
func lua_October_getter(L *lua.LState) lua.LValue {
	var October = lua.LNumber(time.October)
	return October
}

// lua_RFC1123_getter 获取常量 RFC1123 的值
// Lua 用法: local value = mypkg.RFC1123
// 注意: 常量只读，无 setter
func lua_RFC1123_getter(L *lua.LState) lua.LValue {
	var RFC1123 = lua.LString(time.RFC1123)
	return RFC1123
}

// lua_RFC1123Z_getter 获取常量 RFC1123Z 的值
// Lua 用法: local value = mypkg.RFC1123Z
// 注意: 常量只读，无 setter
func lua_RFC1123Z_getter(L *lua.LState) lua.LValue {
	var RFC1123Z = lua.LString(time.RFC1123Z)
	return RFC1123Z
}

// lua_RFC3339_getter 获取常量 RFC3339 的值
// Lua 用法: local value = mypkg.RFC3339
// 注意: 常量只读，无 setter
func lua_RFC3339_getter(L *lua.LState) lua.LValue {
	var RFC3339 = lua.LString(time.RFC3339)
	return RFC3339
}

// lua_RFC3339Nano_getter 获取常量 RFC3339Nano 的值
// Lua 用法: local value = mypkg.RFC3339Nano
// 注意: 常量只读，无 setter
func lua_RFC3339Nano_getter(L *lua.LState) lua.LValue {
	var RFC3339Nano = lua.LString(time.RFC3339Nano)
	return RFC3339Nano
}

// lua_RFC822_getter 获取常量 RFC822 的值
// Lua 用法: local value = mypkg.RFC822
// 注意: 常量只读，无 setter
func lua_RFC822_getter(L *lua.LState) lua.LValue {
	var RFC822 = lua.LString(time.RFC822)
	return RFC822
}

// lua_RFC822Z_getter 获取常量 RFC822Z 的值
// Lua 用法: local value = mypkg.RFC822Z
// 注意: 常量只读，无 setter
func lua_RFC822Z_getter(L *lua.LState) lua.LValue {
	var RFC822Z = lua.LString(time.RFC822Z)
	return RFC822Z
}

// lua_RFC850_getter 获取常量 RFC850 的值
// Lua 用法: local value = mypkg.RFC850
// 注意: 常量只读，无 setter
func lua_RFC850_getter(L *lua.LState) lua.LValue {
	var RFC850 = lua.LString(time.RFC850)
	return RFC850
}

// lua_RubyDate_getter 获取常量 RubyDate 的值
// Lua 用法: local value = mypkg.RubyDate
// 注意: 常量只读，无 setter
func lua_RubyDate_getter(L *lua.LState) lua.LValue {
	var RubyDate = lua.LString(time.RubyDate)
	return RubyDate
}

// lua_Saturday_getter 获取常量 Saturday 的值
// Lua 用法: local value = mypkg.Saturday
// 注意: 常量只读，无 setter
func lua_Saturday_getter(L *lua.LState) lua.LValue {
	var Saturday = lua.LNumber(time.Saturday)
	return Saturday
}

// lua_Second_getter 获取常量 Second 的值
// Lua 用法: local value = mypkg.Second
// 注意: 常量只读，无 setter
func lua_Second_getter(L *lua.LState) lua.LValue {
	var Second = lua.LNumber(time.Second)
	return Second
}

// lua_September_getter 获取常量 September 的值
// Lua 用法: local value = mypkg.September
// 注意: 常量只读，无 setter
func lua_September_getter(L *lua.LState) lua.LValue {
	var September = lua.LNumber(time.September)
	return September
}

// lua_Stamp_getter 获取常量 Stamp 的值
// Lua 用法: local value = mypkg.Stamp
// 注意: 常量只读，无 setter
func lua_Stamp_getter(L *lua.LState) lua.LValue {
	var Stamp = lua.LString(time.Stamp)
	return Stamp
}

// lua_StampMicro_getter 获取常量 StampMicro 的值
// Lua 用法: local value = mypkg.StampMicro
// 注意: 常量只读，无 setter
func lua_StampMicro_getter(L *lua.LState) lua.LValue {
	var StampMicro = lua.LString(time.StampMicro)
	return StampMicro
}

// lua_StampMilli_getter 获取常量 StampMilli 的值
// Lua 用法: local value = mypkg.StampMilli
// 注意: 常量只读，无 setter
func lua_StampMilli_getter(L *lua.LState) lua.LValue {
	var StampMilli = lua.LString(time.StampMilli)
	return StampMilli
}

// lua_StampNano_getter 获取常量 StampNano 的值
// Lua 用法: local value = mypkg.StampNano
// 注意: 常量只读，无 setter
func lua_StampNano_getter(L *lua.LState) lua.LValue {
	var StampNano = lua.LString(time.StampNano)
	return StampNano
}

// lua_Sunday_getter 获取常量 Sunday 的值
// Lua 用法: local value = mypkg.Sunday
// 注意: 常量只读，无 setter
func lua_Sunday_getter(L *lua.LState) lua.LValue {
	var Sunday = lua.LNumber(time.Sunday)
	return Sunday
}

// lua_Thursday_getter 获取常量 Thursday 的值
// Lua 用法: local value = mypkg.Thursday
// 注意: 常量只读，无 setter
func lua_Thursday_getter(L *lua.LState) lua.LValue {
	var Thursday = lua.LNumber(time.Thursday)
	return Thursday
}

// lua_TimeOnly_getter 获取常量 TimeOnly 的值
// Lua 用法: local value = mypkg.TimeOnly
// 注意: 常量只读，无 setter
func lua_TimeOnly_getter(L *lua.LState) lua.LValue {
	var TimeOnly = lua.LString(time.TimeOnly)
	return TimeOnly
}

// lua_Tuesday_getter 获取常量 Tuesday 的值
// Lua 用法: local value = mypkg.Tuesday
// 注意: 常量只读，无 setter
func lua_Tuesday_getter(L *lua.LState) lua.LValue {
	var Tuesday = lua.LNumber(time.Tuesday)
	return Tuesday
}

// lua_UnixDate_getter 获取常量 UnixDate 的值
// Lua 用法: local value = mypkg.UnixDate
// 注意: 常量只读，无 setter
func lua_UnixDate_getter(L *lua.LState) lua.LValue {
	var UnixDate = lua.LString(time.UnixDate)
	return UnixDate
}

// lua_Wednesday_getter 获取常量 Wednesday 的值
// Lua 用法: local value = mypkg.Wednesday
// 注意: 常量只读，无 setter
func lua_Wednesday_getter(L *lua.LState) lua.LValue {
	var Wednesday = lua.LNumber(time.Wednesday)
	return Wednesday
}

// loader 模块加载函数
// 当 Lua 调用 require("time") 时执行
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
		"Local":       lua_Local_getter,
		"UTC":         lua_UTC_getter,
		"ANSIC":       lua_ANSIC_getter,
		"April":       lua_April_getter,
		"August":      lua_August_getter,
		"DateOnly":    lua_DateOnly_getter,
		"DateTime":    lua_DateTime_getter,
		"December":    lua_December_getter,
		"February":    lua_February_getter,
		"Friday":      lua_Friday_getter,
		"Hour":        lua_Hour_getter,
		"January":     lua_January_getter,
		"July":        lua_July_getter,
		"June":        lua_June_getter,
		"Kitchen":     lua_Kitchen_getter,
		"Layout":      lua_Layout_getter,
		"March":       lua_March_getter,
		"May":         lua_May_getter,
		"Microsecond": lua_Microsecond_getter,
		"Millisecond": lua_Millisecond_getter,
		"Minute":      lua_Minute_getter,
		"Monday":      lua_Monday_getter,
		"Nanosecond":  lua_Nanosecond_getter,
		"November":    lua_November_getter,
		"October":     lua_October_getter,
		"RFC1123":     lua_RFC1123_getter,
		"RFC1123Z":    lua_RFC1123Z_getter,
		"RFC3339":     lua_RFC3339_getter,
		"RFC3339Nano": lua_RFC3339Nano_getter,
		"RFC822":      lua_RFC822_getter,
		"RFC822Z":     lua_RFC822Z_getter,
		"RFC850":      lua_RFC850_getter,
		"RubyDate":    lua_RubyDate_getter,
		"Saturday":    lua_Saturday_getter,
		"Second":      lua_Second_getter,
		"September":   lua_September_getter,
		"Stamp":       lua_Stamp_getter,
		"StampMicro":  lua_StampMicro_getter,
		"StampMilli":  lua_StampMilli_getter,
		"StampNano":   lua_StampNano_getter,
		"Sunday":      lua_Sunday_getter,
		"Thursday":    lua_Thursday_getter,
		"TimeOnly":    lua_TimeOnly_getter,
		"Tuesday":     lua_Tuesday_getter,
		"UnixDate":    lua_UnixDate_getter,
		"Wednesday":   lua_Wednesday_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{
		"Local": lua_Local_setter,
		"UTC":   lua_UTC_setter,
	}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("After", L.NewFunction(lua_After))
	tb.RawSetString("AfterFunc", L.NewFunction(lua_AfterFunc))
	tb.RawSetString("Date", L.NewFunction(lua_Date))
	tb.RawSetString("FixedZone", L.NewFunction(lua_FixedZone))
	tb.RawSetString("LoadLocation", L.NewFunction(lua_LoadLocation))
	tb.RawSetString("LoadLocationFromTZData", L.NewFunction(lua_LoadLocationFromTZData))
	tb.RawSetString("NewTicker", L.NewFunction(lua_NewTicker))
	tb.RawSetString("NewTimer", L.NewFunction(lua_NewTimer))
	tb.RawSetString("Now", L.NewFunction(lua_Now))
	tb.RawSetString("Parse", L.NewFunction(lua_Parse))
	tb.RawSetString("ParseDuration", L.NewFunction(lua_ParseDuration))
	tb.RawSetString("ParseInLocation", L.NewFunction(lua_ParseInLocation))
	tb.RawSetString("Since", L.NewFunction(lua_Since))
	tb.RawSetString("Sleep", L.NewFunction(lua_Sleep))
	tb.RawSetString("Tick", L.NewFunction(lua_Tick))
	tb.RawSetString("Unix", L.NewFunction(lua_Unix))
	tb.RawSetString("UnixMicro", L.NewFunction(lua_UnixMicro))
	tb.RawSetString("UnixMilli", L.NewFunction(lua_UnixMilli))
	tb.RawSetString("Until", L.NewFunction(lua_Until))

	// 注册所有类型
	registerDuration(L, tb)
	registerLocation(L, tb)
	registerMonth(L, tb)
	registerParseError(L, tb)
	registerTicker(L, tb)
	registerTime(L, tb)
	registerTimer(L, tb)
	registerWeekday(L, tb)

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
//	local mypkg = require("time")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
