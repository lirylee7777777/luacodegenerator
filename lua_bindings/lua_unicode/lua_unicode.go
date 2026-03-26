package lua_unicode

import (
	"luacodegenerator/pkg/converter"
	"unicode"

	lua "github.com/yuin/gopher-lua"
)

// require的包名
var LuaPackageName = "unicode"

// ============================================================
//
// # CaseRange - Lua 类型绑定
//
// ============================================================

// Go 类型: *unicode.CaseRange
// Lua 类型: CaseRange
// Metatable 名称: unicode.CaseRange
// LuaValueToCaseRange 将 Lua 值转换为 Go *unicode.CaseRange 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *unicode.CaseRange: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToCaseRange(L *lua.LState, lv lua.LValue) *unicode.CaseRange {
	return converter.LuaValueToGoGeneric[*unicode.CaseRange](L, lv)
}

// CaseRangeToLuaValue 将 Go *unicode.CaseRange 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func CaseRangeToLuaValue(L *lua.LState, obj *unicode.CaseRange) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_CaseRange_Hi_getter 获取 CaseRange.Hi 字段值
// Lua 用法: local value = obj.Hi
func lua_CaseRange_Hi_getter(L *lua.LState, obj *unicode.CaseRange) lua.LValue {
	var Hi = lua.LNumber(obj.Hi)
	return Hi
}

// lua_CaseRange_Hi_setter 设置 CaseRange.Hi 字段值
// Lua 用法: obj.Hi = value
func lua_CaseRange_Hi_setter(L *lua.LState, obj *unicode.CaseRange, index int) int {
	var Hi = (uint32)(lua.LVAsNumber(L.Get(index)))
	obj.Hi = Hi
	return 0
}

// lua_CaseRange_Lo_getter 获取 CaseRange.Lo 字段值
// Lua 用法: local value = obj.Lo
func lua_CaseRange_Lo_getter(L *lua.LState, obj *unicode.CaseRange) lua.LValue {
	var Lo = lua.LNumber(obj.Lo)
	return Lo
}

// lua_CaseRange_Lo_setter 设置 CaseRange.Lo 字段值
// Lua 用法: obj.Lo = value
func lua_CaseRange_Lo_setter(L *lua.LState, obj *unicode.CaseRange, index int) int {
	var Lo = (uint32)(lua.LVAsNumber(L.Get(index)))
	obj.Lo = Lo
	return 0
}

// registerCaseRange 注册 CaseRange 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerCaseRange(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*unicode.CaseRange](L)
	L.SetField(mt, "__metatable", lua.LString("unicode.CaseRange"))
	getter := map[string]func(L *lua.LState, obj *unicode.CaseRange) lua.LValue{
		"Hi": lua_CaseRange_Hi_getter,
		"Lo": lua_CaseRange_Lo_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToCaseRange)))

	setter := map[string]func(L *lua.LState, obj *unicode.CaseRange, idx int) int{
		"Hi": lua_CaseRange_Hi_setter,
		"Lo": lua_CaseRange_Lo_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToCaseRange)))

	// 注册构造方法
	creatorFunc := func() *unicode.CaseRange { return new(unicode.CaseRange) }
	convertFunc := CaseRangeToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("CaseRange"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*unicode.CaseRange](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("CaseRange", tb)
}

// ============================================================
//
// # Range16 - Lua 类型绑定
//
// ============================================================

// Go 类型: *unicode.Range16
// Lua 类型: Range16
// Metatable 名称: unicode.Range16
// LuaValueToRange16 将 Lua 值转换为 Go *unicode.Range16 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *unicode.Range16: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToRange16(L *lua.LState, lv lua.LValue) *unicode.Range16 {
	return converter.LuaValueToGoGeneric[*unicode.Range16](L, lv)
}

// Range16ToLuaValue 将 Go *unicode.Range16 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func Range16ToLuaValue(L *lua.LState, obj *unicode.Range16) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Range16_Hi_getter 获取 Range16.Hi 字段值
// Lua 用法: local value = obj.Hi
func lua_Range16_Hi_getter(L *lua.LState, obj *unicode.Range16) lua.LValue {
	var Hi = lua.LNumber(obj.Hi)
	return Hi
}

// lua_Range16_Hi_setter 设置 Range16.Hi 字段值
// Lua 用法: obj.Hi = value
func lua_Range16_Hi_setter(L *lua.LState, obj *unicode.Range16, index int) int {
	var Hi = (uint16)(lua.LVAsNumber(L.Get(index)))
	obj.Hi = Hi
	return 0
}

// lua_Range16_Lo_getter 获取 Range16.Lo 字段值
// Lua 用法: local value = obj.Lo
func lua_Range16_Lo_getter(L *lua.LState, obj *unicode.Range16) lua.LValue {
	var Lo = lua.LNumber(obj.Lo)
	return Lo
}

// lua_Range16_Lo_setter 设置 Range16.Lo 字段值
// Lua 用法: obj.Lo = value
func lua_Range16_Lo_setter(L *lua.LState, obj *unicode.Range16, index int) int {
	var Lo = (uint16)(lua.LVAsNumber(L.Get(index)))
	obj.Lo = Lo
	return 0
}

// lua_Range16_Stride_getter 获取 Range16.Stride 字段值
// Lua 用法: local value = obj.Stride
func lua_Range16_Stride_getter(L *lua.LState, obj *unicode.Range16) lua.LValue {
	var Stride = lua.LNumber(obj.Stride)
	return Stride
}

// lua_Range16_Stride_setter 设置 Range16.Stride 字段值
// Lua 用法: obj.Stride = value
func lua_Range16_Stride_setter(L *lua.LState, obj *unicode.Range16, index int) int {
	var Stride = (uint16)(lua.LVAsNumber(L.Get(index)))
	obj.Stride = Stride
	return 0
}

// registerRange16 注册 Range16 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerRange16(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*unicode.Range16](L)
	L.SetField(mt, "__metatable", lua.LString("unicode.Range16"))
	getter := map[string]func(L *lua.LState, obj *unicode.Range16) lua.LValue{
		"Hi":     lua_Range16_Hi_getter,
		"Lo":     lua_Range16_Lo_getter,
		"Stride": lua_Range16_Stride_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToRange16)))

	setter := map[string]func(L *lua.LState, obj *unicode.Range16, idx int) int{
		"Hi":     lua_Range16_Hi_setter,
		"Lo":     lua_Range16_Lo_setter,
		"Stride": lua_Range16_Stride_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToRange16)))

	// 注册构造方法
	creatorFunc := func() *unicode.Range16 { return new(unicode.Range16) }
	convertFunc := Range16ToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Range16"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*unicode.Range16](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Range16", tb)
}

// ============================================================
//
// # Range32 - Lua 类型绑定
//
// ============================================================

// Go 类型: *unicode.Range32
// Lua 类型: Range32
// Metatable 名称: unicode.Range32
// LuaValueToRange32 将 Lua 值转换为 Go *unicode.Range32 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *unicode.Range32: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToRange32(L *lua.LState, lv lua.LValue) *unicode.Range32 {
	return converter.LuaValueToGoGeneric[*unicode.Range32](L, lv)
}

// Range32ToLuaValue 将 Go *unicode.Range32 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func Range32ToLuaValue(L *lua.LState, obj *unicode.Range32) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_Range32_Hi_getter 获取 Range32.Hi 字段值
// Lua 用法: local value = obj.Hi
func lua_Range32_Hi_getter(L *lua.LState, obj *unicode.Range32) lua.LValue {
	var Hi = lua.LNumber(obj.Hi)
	return Hi
}

// lua_Range32_Hi_setter 设置 Range32.Hi 字段值
// Lua 用法: obj.Hi = value
func lua_Range32_Hi_setter(L *lua.LState, obj *unicode.Range32, index int) int {
	var Hi = (uint32)(lua.LVAsNumber(L.Get(index)))
	obj.Hi = Hi
	return 0
}

// lua_Range32_Lo_getter 获取 Range32.Lo 字段值
// Lua 用法: local value = obj.Lo
func lua_Range32_Lo_getter(L *lua.LState, obj *unicode.Range32) lua.LValue {
	var Lo = lua.LNumber(obj.Lo)
	return Lo
}

// lua_Range32_Lo_setter 设置 Range32.Lo 字段值
// Lua 用法: obj.Lo = value
func lua_Range32_Lo_setter(L *lua.LState, obj *unicode.Range32, index int) int {
	var Lo = (uint32)(lua.LVAsNumber(L.Get(index)))
	obj.Lo = Lo
	return 0
}

// lua_Range32_Stride_getter 获取 Range32.Stride 字段值
// Lua 用法: local value = obj.Stride
func lua_Range32_Stride_getter(L *lua.LState, obj *unicode.Range32) lua.LValue {
	var Stride = lua.LNumber(obj.Stride)
	return Stride
}

// lua_Range32_Stride_setter 设置 Range32.Stride 字段值
// Lua 用法: obj.Stride = value
func lua_Range32_Stride_setter(L *lua.LState, obj *unicode.Range32, index int) int {
	var Stride = (uint32)(lua.LVAsNumber(L.Get(index)))
	obj.Stride = Stride
	return 0
}

// registerRange32 注册 Range32 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerRange32(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*unicode.Range32](L)
	L.SetField(mt, "__metatable", lua.LString("unicode.Range32"))
	getter := map[string]func(L *lua.LState, obj *unicode.Range32) lua.LValue{
		"Hi":     lua_Range32_Hi_getter,
		"Lo":     lua_Range32_Lo_getter,
		"Stride": lua_Range32_Stride_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToRange32)))

	setter := map[string]func(L *lua.LState, obj *unicode.Range32, idx int) int{
		"Hi":     lua_Range32_Hi_setter,
		"Lo":     lua_Range32_Lo_setter,
		"Stride": lua_Range32_Stride_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToRange32)))

	// 注册构造方法
	creatorFunc := func() *unicode.Range32 { return new(unicode.Range32) }
	convertFunc := Range32ToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("Range32"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*unicode.Range32](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("Range32", tb)
}

// ============================================================
//
// # RangeTable - Lua 类型绑定
//
// ============================================================

// Go 类型: *unicode.RangeTable
// Lua 类型: RangeTable
// Metatable 名称: unicode.RangeTable
// LuaValueToRangeTable 将 Lua 值转换为 Go *unicode.RangeTable 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - *unicode.RangeTable: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToRangeTable(L *lua.LState, lv lua.LValue) *unicode.RangeTable {
	return converter.LuaValueToGoGeneric[*unicode.RangeTable](L, lv)
}

// RangeTableToLuaValue 将 Go *unicode.RangeTable 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func RangeTableToLuaValue(L *lua.LState, obj *unicode.RangeTable) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

// lua_RangeTable_LatinOffset_getter 获取 RangeTable.LatinOffset 字段值
// Lua 用法: local value = obj.LatinOffset
func lua_RangeTable_LatinOffset_getter(L *lua.LState, obj *unicode.RangeTable) lua.LValue {
	var LatinOffset = lua.LNumber(obj.LatinOffset)
	return LatinOffset
}

// lua_RangeTable_LatinOffset_setter 设置 RangeTable.LatinOffset 字段值
// Lua 用法: obj.LatinOffset = value
func lua_RangeTable_LatinOffset_setter(L *lua.LState, obj *unicode.RangeTable, index int) int {
	var LatinOffset = (int)(lua.LVAsNumber(L.Get(index)))
	obj.LatinOffset = LatinOffset
	return 0
}

// lua_RangeTable_R16_getter 获取 RangeTable.R16 字段值
// Lua 用法: local value = obj.R16
func lua_RangeTable_R16_getter(L *lua.LState, obj *unicode.RangeTable) lua.LValue {
	var R16 = L.NewTable()
	if len(obj.R16) > 0 {
		for _, gv := range obj.R16 {
			var R16_item = Range16ToLuaValue(L, &gv)
			R16.Append(R16_item)
		}
	}
	return R16
}

// lua_RangeTable_R16_setter 设置 RangeTable.R16 字段值
// Lua 用法: obj.R16 = value
func lua_RangeTable_R16_setter(L *lua.LState, obj *unicode.RangeTable, index int) int {
	var R16 = []unicode.Range16{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv unicode.Range16
			if value := LuaValueToRange16(L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			R16 = append(R16, gv)
		}
	}
	obj.R16 = R16
	return 0
}

// lua_RangeTable_R32_getter 获取 RangeTable.R32 字段值
// Lua 用法: local value = obj.R32
func lua_RangeTable_R32_getter(L *lua.LState, obj *unicode.RangeTable) lua.LValue {
	var R32 = L.NewTable()
	if len(obj.R32) > 0 {
		for _, gv := range obj.R32 {
			var R32_item = Range32ToLuaValue(L, &gv)
			R32.Append(R32_item)
		}
	}
	return R32
}

// lua_RangeTable_R32_setter 设置 RangeTable.R32 字段值
// Lua 用法: obj.R32 = value
func lua_RangeTable_R32_setter(L *lua.LState, obj *unicode.RangeTable, index int) int {
	var R32 = []unicode.Range32{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv unicode.Range32
			if value := LuaValueToRange32(L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			R32 = append(R32, gv)
		}
	}
	obj.R32 = R32
	return 0
}

// registerRangeTable 注册 RangeTable 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerRangeTable(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[*unicode.RangeTable](L)
	L.SetField(mt, "__metatable", lua.LString("unicode.RangeTable"))
	getter := map[string]func(L *lua.LState, obj *unicode.RangeTable) lua.LValue{
		"LatinOffset": lua_RangeTable_LatinOffset_getter,
		"R16":         lua_RangeTable_R16_getter,
		"R32":         lua_RangeTable_R32_getter,
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToRangeTable)))

	setter := map[string]func(L *lua.LState, obj *unicode.RangeTable, idx int) int{
		"LatinOffset": lua_RangeTable_LatinOffset_setter,
		"R16":         lua_RangeTable_R16_setter,
		"R32":         lua_RangeTable_R32_setter,
	}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToRangeTable)))

	// 注册构造方法
	creatorFunc := func() *unicode.RangeTable { return new(unicode.RangeTable) }
	convertFunc := RangeTableToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("RangeTable"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[*unicode.RangeTable](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("RangeTable", tb)
}

// ============================================================
//
// # SpecialCase - Lua 类型绑定
//
// ============================================================

// Go 类型: unicode.SpecialCase
// Lua 类型: SpecialCase
// Metatable 名称: unicode.SpecialCase
// LuaValueToSpecialCase 将 Lua 值转换为 Go unicode.SpecialCase 类型
// 参数:
//   - L: Lua 状态机
//   - lv: Lua 值 (必须是 LUserData 类型)
//
// 返回:
//   - unicode.SpecialCase: 转换后的 Go 对象指针或接口，类型不匹配时返回 nil
func LuaValueToSpecialCase(L *lua.LState, lv lua.LValue) unicode.SpecialCase {
	return converter.LuaValueToGoGeneric[unicode.SpecialCase](L, lv)
}

// SpecialCaseToLuaValue 将 Go unicode.SpecialCase 对象转换为 Lua 值
// 参数:
//   - L: Lua 状态机
//   - obj: Go 对象指针或接口
//
// 返回:
//   - lua.LValue: 包含 Go 对象的 LUserData
func SpecialCaseToLuaValue(L *lua.LState, obj unicode.SpecialCase) lua.LValue {
	return converter.GoGenericToLuaValue(L, obj)
}

func lua_SpecialCase_ToLower(L *lua.LState) int {
	if obj := LuaValueToSpecialCase(L, L.Get(1)); obj != nil {
		var arg1 = (rune)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToLower(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToLower'")
	return 0
}

func lua_SpecialCase_ToTitle(L *lua.LState) int {
	if obj := LuaValueToSpecialCase(L, L.Get(1)); obj != nil {
		var arg1 = (rune)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToTitle(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToTitle'")
	return 0
}

func lua_SpecialCase_ToUpper(L *lua.LState) int {
	if obj := LuaValueToSpecialCase(L, L.Get(1)); obj != nil {
		var arg1 = (rune)(lua.LVAsNumber(L.Get(2)))

		result1 := obj.ToUpper(arg1)

		var lresult1 = lua.LNumber(result1)
		L.Push(lresult1)
		return 1
	}
	L.ArgError(1, "does not 'ToUpper'")
	return 0
}

// registerSpecialCase 注册 SpecialCase 类型到 Lua
// 创建 metatable 并设置 __index 和 __newindex 元方法
func registerSpecialCase(L *lua.LState, module *lua.LTable) {

	mt := converter.RegisterTypeMetatable[unicode.SpecialCase](L)
	L.SetField(mt, "__metatable", lua.LString("unicode.SpecialCase"))
	getter := map[string]func(L *lua.LState, obj unicode.SpecialCase) lua.LValue{
		"ToLower": func(L *lua.LState, obj unicode.SpecialCase) lua.LValue { return L.NewFunction(lua_SpecialCase_ToLower) },
		"ToTitle": func(L *lua.LState, obj unicode.SpecialCase) lua.LValue { return L.NewFunction(lua_SpecialCase_ToTitle) },
		"ToUpper": func(L *lua.LState, obj unicode.SpecialCase) lua.LValue { return L.NewFunction(lua_SpecialCase_ToUpper) },
	}
	// __index 元方法: 用于读取字段
	L.SetField(mt, "__index", L.NewFunction(converter.CreateTypeMetatableIndex(getter, LuaValueToSpecialCase)))

	setter := map[string]func(L *lua.LState, obj unicode.SpecialCase, idx int) int{}
	// __newindex 元方法: 用于写入字段
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreateTypeMetatableNewIndex(setter, LuaValueToSpecialCase)))

	// 注册构造方法
	creatorFunc := func() unicode.SpecialCase { return nil }
	convertFunc := SpecialCaseToLuaValue
	tb := L.NewTable()
	tb.RawSetString("name", lua.LString("SpecialCase"))
	tb.RawSetString("Check", L.NewFunction(func(L *lua.LState) int { return converter.Check[unicode.SpecialCase](L) }))
	tb.RawSetString("New", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromAny(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromTable", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromTable(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromJson", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromJson(L, creatorFunc, convertFunc) }))
	tb.RawSetString("NewFromUserData", L.NewFunction(func(L *lua.LState) int { return converter.CreateGoTypeFromUserData(L, creatorFunc, convertFunc) }))
	module.RawSetString("SpecialCase", tb)
}

func lua_In(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))
	var arg2 = []*unicode.RangeTable{}
	for i, top := 2, L.GetTop(); i <= top; i++ {
		var gv *unicode.RangeTable
		if value := LuaValueToRangeTable(L, L.Get(i)); value != nil {
			gv = value
		}
		arg2 = append(arg2, gv)
	}

	result1 := unicode.In(arg1, arg2...)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_Is(L *lua.LState) int {
	var arg1 *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(1)); value != nil {
		arg1 = value
	}
	var arg2 = (rune)(lua.LVAsNumber(L.Get(2)))

	result1 := unicode.Is(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsControl(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsControl(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsDigit(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsDigit(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsGraphic(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsGraphic(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsLetter(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsLetter(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsLower(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsLower(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsMark(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsMark(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsNumber(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsNumber(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsOneOf(L *lua.LState) int {
	var arg1 = []*unicode.RangeTable{}
	if tb, ok := (L.Get(1)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *unicode.RangeTable
			if value := LuaValueToRangeTable(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			arg1 = append(arg1, gv)
		}
	}
	var arg2 = (rune)(lua.LVAsNumber(L.Get(2)))

	result1 := unicode.IsOneOf(arg1, arg2)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsPrint(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsPrint(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsPunct(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsPunct(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsSpace(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsSpace(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsSymbol(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsSymbol(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsTitle(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsTitle(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_IsUpper(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.IsUpper(arg1)

	var lresult1 = lua.LBool(result1)
	L.Push(lresult1)
	return 1
}

func lua_SimpleFold(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.SimpleFold(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_To(L *lua.LState) int {
	var arg1 = (int)(lua.LVAsNumber(L.Get(1)))
	var arg2 = (rune)(lua.LVAsNumber(L.Get(2)))

	result1 := unicode.To(arg1, arg2)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToLower(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.ToLower(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToTitle(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.ToTitle(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

func lua_ToUpper(L *lua.LState) int {
	var arg1 = (rune)(lua.LVAsNumber(L.Get(1)))

	result1 := unicode.ToUpper(arg1)

	var lresult1 = lua.LNumber(result1)
	L.Push(lresult1)
	return 1
}

// lua_ASCII_Hex_Digit_getter 获取 ASCII_Hex_Digit 字段值
// Lua 用法: local value = obj.ASCII_Hex_Digit
func lua_ASCII_Hex_Digit_getter(L *lua.LState) lua.LValue {
	var ASCII_Hex_Digit = RangeTableToLuaValue(L, unicode.ASCII_Hex_Digit)
	return ASCII_Hex_Digit
}

// lua_ASCII_Hex_Digit_setter 设置 ASCII_Hex_Digit 字段值
// Lua 用法: obj.ASCII_Hex_Digit = value
func lua_ASCII_Hex_Digit_setter(L *lua.LState, index int) int {
	var ASCII_Hex_Digit *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		ASCII_Hex_Digit = value
	}
	unicode.ASCII_Hex_Digit = ASCII_Hex_Digit
	return 0
}

// lua_Adlam_getter 获取 Adlam 字段值
// Lua 用法: local value = obj.Adlam
func lua_Adlam_getter(L *lua.LState) lua.LValue {
	var Adlam = RangeTableToLuaValue(L, unicode.Adlam)
	return Adlam
}

// lua_Adlam_setter 设置 Adlam 字段值
// Lua 用法: obj.Adlam = value
func lua_Adlam_setter(L *lua.LState, index int) int {
	var Adlam *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Adlam = value
	}
	unicode.Adlam = Adlam
	return 0
}

// lua_Ahom_getter 获取 Ahom 字段值
// Lua 用法: local value = obj.Ahom
func lua_Ahom_getter(L *lua.LState) lua.LValue {
	var Ahom = RangeTableToLuaValue(L, unicode.Ahom)
	return Ahom
}

// lua_Ahom_setter 设置 Ahom 字段值
// Lua 用法: obj.Ahom = value
func lua_Ahom_setter(L *lua.LState, index int) int {
	var Ahom *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Ahom = value
	}
	unicode.Ahom = Ahom
	return 0
}

// lua_Anatolian_Hieroglyphs_getter 获取 Anatolian_Hieroglyphs 字段值
// Lua 用法: local value = obj.Anatolian_Hieroglyphs
func lua_Anatolian_Hieroglyphs_getter(L *lua.LState) lua.LValue {
	var Anatolian_Hieroglyphs = RangeTableToLuaValue(L, unicode.Anatolian_Hieroglyphs)
	return Anatolian_Hieroglyphs
}

// lua_Anatolian_Hieroglyphs_setter 设置 Anatolian_Hieroglyphs 字段值
// Lua 用法: obj.Anatolian_Hieroglyphs = value
func lua_Anatolian_Hieroglyphs_setter(L *lua.LState, index int) int {
	var Anatolian_Hieroglyphs *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Anatolian_Hieroglyphs = value
	}
	unicode.Anatolian_Hieroglyphs = Anatolian_Hieroglyphs
	return 0
}

// lua_Arabic_getter 获取 Arabic 字段值
// Lua 用法: local value = obj.Arabic
func lua_Arabic_getter(L *lua.LState) lua.LValue {
	var Arabic = RangeTableToLuaValue(L, unicode.Arabic)
	return Arabic
}

// lua_Arabic_setter 设置 Arabic 字段值
// Lua 用法: obj.Arabic = value
func lua_Arabic_setter(L *lua.LState, index int) int {
	var Arabic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Arabic = value
	}
	unicode.Arabic = Arabic
	return 0
}

// lua_Armenian_getter 获取 Armenian 字段值
// Lua 用法: local value = obj.Armenian
func lua_Armenian_getter(L *lua.LState) lua.LValue {
	var Armenian = RangeTableToLuaValue(L, unicode.Armenian)
	return Armenian
}

// lua_Armenian_setter 设置 Armenian 字段值
// Lua 用法: obj.Armenian = value
func lua_Armenian_setter(L *lua.LState, index int) int {
	var Armenian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Armenian = value
	}
	unicode.Armenian = Armenian
	return 0
}

// lua_Avestan_getter 获取 Avestan 字段值
// Lua 用法: local value = obj.Avestan
func lua_Avestan_getter(L *lua.LState) lua.LValue {
	var Avestan = RangeTableToLuaValue(L, unicode.Avestan)
	return Avestan
}

// lua_Avestan_setter 设置 Avestan 字段值
// Lua 用法: obj.Avestan = value
func lua_Avestan_setter(L *lua.LState, index int) int {
	var Avestan *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Avestan = value
	}
	unicode.Avestan = Avestan
	return 0
}

// lua_AzeriCase_getter 获取 AzeriCase 字段值
// Lua 用法: local value = obj.AzeriCase
func lua_AzeriCase_getter(L *lua.LState) lua.LValue {
	var AzeriCase = L.NewTable()
	if len(unicode.AzeriCase) > 0 {
		for _, gv := range unicode.AzeriCase {
			var AzeriCase_item = CaseRangeToLuaValue(L, &gv)
			AzeriCase.Append(AzeriCase_item)
		}
	}
	return AzeriCase
}

// lua_AzeriCase_setter 设置 AzeriCase 字段值
// Lua 用法: obj.AzeriCase = value
func lua_AzeriCase_setter(L *lua.LState, index int) int {
	var AzeriCase = []unicode.CaseRange{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv unicode.CaseRange
			if value := LuaValueToCaseRange(L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			AzeriCase = append(AzeriCase, gv)
		}
	}
	unicode.AzeriCase = AzeriCase
	return 0
}

// lua_Balinese_getter 获取 Balinese 字段值
// Lua 用法: local value = obj.Balinese
func lua_Balinese_getter(L *lua.LState) lua.LValue {
	var Balinese = RangeTableToLuaValue(L, unicode.Balinese)
	return Balinese
}

// lua_Balinese_setter 设置 Balinese 字段值
// Lua 用法: obj.Balinese = value
func lua_Balinese_setter(L *lua.LState, index int) int {
	var Balinese *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Balinese = value
	}
	unicode.Balinese = Balinese
	return 0
}

// lua_Bamum_getter 获取 Bamum 字段值
// Lua 用法: local value = obj.Bamum
func lua_Bamum_getter(L *lua.LState) lua.LValue {
	var Bamum = RangeTableToLuaValue(L, unicode.Bamum)
	return Bamum
}

// lua_Bamum_setter 设置 Bamum 字段值
// Lua 用法: obj.Bamum = value
func lua_Bamum_setter(L *lua.LState, index int) int {
	var Bamum *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Bamum = value
	}
	unicode.Bamum = Bamum
	return 0
}

// lua_Bassa_Vah_getter 获取 Bassa_Vah 字段值
// Lua 用法: local value = obj.Bassa_Vah
func lua_Bassa_Vah_getter(L *lua.LState) lua.LValue {
	var Bassa_Vah = RangeTableToLuaValue(L, unicode.Bassa_Vah)
	return Bassa_Vah
}

// lua_Bassa_Vah_setter 设置 Bassa_Vah 字段值
// Lua 用法: obj.Bassa_Vah = value
func lua_Bassa_Vah_setter(L *lua.LState, index int) int {
	var Bassa_Vah *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Bassa_Vah = value
	}
	unicode.Bassa_Vah = Bassa_Vah
	return 0
}

// lua_Batak_getter 获取 Batak 字段值
// Lua 用法: local value = obj.Batak
func lua_Batak_getter(L *lua.LState) lua.LValue {
	var Batak = RangeTableToLuaValue(L, unicode.Batak)
	return Batak
}

// lua_Batak_setter 设置 Batak 字段值
// Lua 用法: obj.Batak = value
func lua_Batak_setter(L *lua.LState, index int) int {
	var Batak *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Batak = value
	}
	unicode.Batak = Batak
	return 0
}

// lua_Bengali_getter 获取 Bengali 字段值
// Lua 用法: local value = obj.Bengali
func lua_Bengali_getter(L *lua.LState) lua.LValue {
	var Bengali = RangeTableToLuaValue(L, unicode.Bengali)
	return Bengali
}

// lua_Bengali_setter 设置 Bengali 字段值
// Lua 用法: obj.Bengali = value
func lua_Bengali_setter(L *lua.LState, index int) int {
	var Bengali *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Bengali = value
	}
	unicode.Bengali = Bengali
	return 0
}

// lua_Bhaiksuki_getter 获取 Bhaiksuki 字段值
// Lua 用法: local value = obj.Bhaiksuki
func lua_Bhaiksuki_getter(L *lua.LState) lua.LValue {
	var Bhaiksuki = RangeTableToLuaValue(L, unicode.Bhaiksuki)
	return Bhaiksuki
}

// lua_Bhaiksuki_setter 设置 Bhaiksuki 字段值
// Lua 用法: obj.Bhaiksuki = value
func lua_Bhaiksuki_setter(L *lua.LState, index int) int {
	var Bhaiksuki *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Bhaiksuki = value
	}
	unicode.Bhaiksuki = Bhaiksuki
	return 0
}

// lua_Bidi_Control_getter 获取 Bidi_Control 字段值
// Lua 用法: local value = obj.Bidi_Control
func lua_Bidi_Control_getter(L *lua.LState) lua.LValue {
	var Bidi_Control = RangeTableToLuaValue(L, unicode.Bidi_Control)
	return Bidi_Control
}

// lua_Bidi_Control_setter 设置 Bidi_Control 字段值
// Lua 用法: obj.Bidi_Control = value
func lua_Bidi_Control_setter(L *lua.LState, index int) int {
	var Bidi_Control *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Bidi_Control = value
	}
	unicode.Bidi_Control = Bidi_Control
	return 0
}

// lua_Bopomofo_getter 获取 Bopomofo 字段值
// Lua 用法: local value = obj.Bopomofo
func lua_Bopomofo_getter(L *lua.LState) lua.LValue {
	var Bopomofo = RangeTableToLuaValue(L, unicode.Bopomofo)
	return Bopomofo
}

// lua_Bopomofo_setter 设置 Bopomofo 字段值
// Lua 用法: obj.Bopomofo = value
func lua_Bopomofo_setter(L *lua.LState, index int) int {
	var Bopomofo *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Bopomofo = value
	}
	unicode.Bopomofo = Bopomofo
	return 0
}

// lua_Brahmi_getter 获取 Brahmi 字段值
// Lua 用法: local value = obj.Brahmi
func lua_Brahmi_getter(L *lua.LState) lua.LValue {
	var Brahmi = RangeTableToLuaValue(L, unicode.Brahmi)
	return Brahmi
}

// lua_Brahmi_setter 设置 Brahmi 字段值
// Lua 用法: obj.Brahmi = value
func lua_Brahmi_setter(L *lua.LState, index int) int {
	var Brahmi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Brahmi = value
	}
	unicode.Brahmi = Brahmi
	return 0
}

// lua_Braille_getter 获取 Braille 字段值
// Lua 用法: local value = obj.Braille
func lua_Braille_getter(L *lua.LState) lua.LValue {
	var Braille = RangeTableToLuaValue(L, unicode.Braille)
	return Braille
}

// lua_Braille_setter 设置 Braille 字段值
// Lua 用法: obj.Braille = value
func lua_Braille_setter(L *lua.LState, index int) int {
	var Braille *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Braille = value
	}
	unicode.Braille = Braille
	return 0
}

// lua_Buginese_getter 获取 Buginese 字段值
// Lua 用法: local value = obj.Buginese
func lua_Buginese_getter(L *lua.LState) lua.LValue {
	var Buginese = RangeTableToLuaValue(L, unicode.Buginese)
	return Buginese
}

// lua_Buginese_setter 设置 Buginese 字段值
// Lua 用法: obj.Buginese = value
func lua_Buginese_setter(L *lua.LState, index int) int {
	var Buginese *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Buginese = value
	}
	unicode.Buginese = Buginese
	return 0
}

// lua_Buhid_getter 获取 Buhid 字段值
// Lua 用法: local value = obj.Buhid
func lua_Buhid_getter(L *lua.LState) lua.LValue {
	var Buhid = RangeTableToLuaValue(L, unicode.Buhid)
	return Buhid
}

// lua_Buhid_setter 设置 Buhid 字段值
// Lua 用法: obj.Buhid = value
func lua_Buhid_setter(L *lua.LState, index int) int {
	var Buhid *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Buhid = value
	}
	unicode.Buhid = Buhid
	return 0
}

// lua_C_getter 获取 C 字段值
// Lua 用法: local value = obj.C
func lua_C_getter(L *lua.LState) lua.LValue {
	var C = RangeTableToLuaValue(L, unicode.C)
	return C
}

// lua_C_setter 设置 C 字段值
// Lua 用法: obj.C = value
func lua_C_setter(L *lua.LState, index int) int {
	var C *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		C = value
	}
	unicode.C = C
	return 0
}

// lua_Canadian_Aboriginal_getter 获取 Canadian_Aboriginal 字段值
// Lua 用法: local value = obj.Canadian_Aboriginal
func lua_Canadian_Aboriginal_getter(L *lua.LState) lua.LValue {
	var Canadian_Aboriginal = RangeTableToLuaValue(L, unicode.Canadian_Aboriginal)
	return Canadian_Aboriginal
}

// lua_Canadian_Aboriginal_setter 设置 Canadian_Aboriginal 字段值
// Lua 用法: obj.Canadian_Aboriginal = value
func lua_Canadian_Aboriginal_setter(L *lua.LState, index int) int {
	var Canadian_Aboriginal *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Canadian_Aboriginal = value
	}
	unicode.Canadian_Aboriginal = Canadian_Aboriginal
	return 0
}

// lua_Carian_getter 获取 Carian 字段值
// Lua 用法: local value = obj.Carian
func lua_Carian_getter(L *lua.LState) lua.LValue {
	var Carian = RangeTableToLuaValue(L, unicode.Carian)
	return Carian
}

// lua_Carian_setter 设置 Carian 字段值
// Lua 用法: obj.Carian = value
func lua_Carian_setter(L *lua.LState, index int) int {
	var Carian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Carian = value
	}
	unicode.Carian = Carian
	return 0
}

// lua_CaseRanges_getter 获取 CaseRanges 字段值
// Lua 用法: local value = obj.CaseRanges
func lua_CaseRanges_getter(L *lua.LState) lua.LValue {
	var CaseRanges = L.NewTable()
	if len(unicode.CaseRanges) > 0 {
		for _, gv := range unicode.CaseRanges {
			var CaseRanges_item = CaseRangeToLuaValue(L, &gv)
			CaseRanges.Append(CaseRanges_item)
		}
	}
	return CaseRanges
}

// lua_CaseRanges_setter 设置 CaseRanges 字段值
// Lua 用法: obj.CaseRanges = value
func lua_CaseRanges_setter(L *lua.LState, index int) int {
	var CaseRanges = []unicode.CaseRange{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv unicode.CaseRange
			if value := LuaValueToCaseRange(L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			CaseRanges = append(CaseRanges, gv)
		}
	}
	unicode.CaseRanges = CaseRanges
	return 0
}

// lua_Categories_getter 获取 Categories 字段值
// Lua 用法: local value = obj.Categories
func lua_Categories_getter(L *lua.LState) lua.LValue {
	var Categories = converter.GoGenericToLuaValue(L, unicode.Categories)
	return Categories
}

// lua_Categories_setter 设置 Categories 字段值
// Lua 用法: obj.Categories = value
func lua_Categories_setter(L *lua.LState, index int) int {
	var Categories = converter.LuaValueToGoGeneric[map[string]*unicode.RangeTable](L, L.Get(index))
	unicode.Categories = Categories
	return 0
}

// lua_Caucasian_Albanian_getter 获取 Caucasian_Albanian 字段值
// Lua 用法: local value = obj.Caucasian_Albanian
func lua_Caucasian_Albanian_getter(L *lua.LState) lua.LValue {
	var Caucasian_Albanian = RangeTableToLuaValue(L, unicode.Caucasian_Albanian)
	return Caucasian_Albanian
}

// lua_Caucasian_Albanian_setter 设置 Caucasian_Albanian 字段值
// Lua 用法: obj.Caucasian_Albanian = value
func lua_Caucasian_Albanian_setter(L *lua.LState, index int) int {
	var Caucasian_Albanian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Caucasian_Albanian = value
	}
	unicode.Caucasian_Albanian = Caucasian_Albanian
	return 0
}

// lua_Cc_getter 获取 Cc 字段值
// Lua 用法: local value = obj.Cc
func lua_Cc_getter(L *lua.LState) lua.LValue {
	var Cc = RangeTableToLuaValue(L, unicode.Cc)
	return Cc
}

// lua_Cc_setter 设置 Cc 字段值
// Lua 用法: obj.Cc = value
func lua_Cc_setter(L *lua.LState, index int) int {
	var Cc *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cc = value
	}
	unicode.Cc = Cc
	return 0
}

// lua_Cf_getter 获取 Cf 字段值
// Lua 用法: local value = obj.Cf
func lua_Cf_getter(L *lua.LState) lua.LValue {
	var Cf = RangeTableToLuaValue(L, unicode.Cf)
	return Cf
}

// lua_Cf_setter 设置 Cf 字段值
// Lua 用法: obj.Cf = value
func lua_Cf_setter(L *lua.LState, index int) int {
	var Cf *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cf = value
	}
	unicode.Cf = Cf
	return 0
}

// lua_Chakma_getter 获取 Chakma 字段值
// Lua 用法: local value = obj.Chakma
func lua_Chakma_getter(L *lua.LState) lua.LValue {
	var Chakma = RangeTableToLuaValue(L, unicode.Chakma)
	return Chakma
}

// lua_Chakma_setter 设置 Chakma 字段值
// Lua 用法: obj.Chakma = value
func lua_Chakma_setter(L *lua.LState, index int) int {
	var Chakma *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Chakma = value
	}
	unicode.Chakma = Chakma
	return 0
}

// lua_Cham_getter 获取 Cham 字段值
// Lua 用法: local value = obj.Cham
func lua_Cham_getter(L *lua.LState) lua.LValue {
	var Cham = RangeTableToLuaValue(L, unicode.Cham)
	return Cham
}

// lua_Cham_setter 设置 Cham 字段值
// Lua 用法: obj.Cham = value
func lua_Cham_setter(L *lua.LState, index int) int {
	var Cham *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cham = value
	}
	unicode.Cham = Cham
	return 0
}

// lua_Cherokee_getter 获取 Cherokee 字段值
// Lua 用法: local value = obj.Cherokee
func lua_Cherokee_getter(L *lua.LState) lua.LValue {
	var Cherokee = RangeTableToLuaValue(L, unicode.Cherokee)
	return Cherokee
}

// lua_Cherokee_setter 设置 Cherokee 字段值
// Lua 用法: obj.Cherokee = value
func lua_Cherokee_setter(L *lua.LState, index int) int {
	var Cherokee *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cherokee = value
	}
	unicode.Cherokee = Cherokee
	return 0
}

// lua_Chorasmian_getter 获取 Chorasmian 字段值
// Lua 用法: local value = obj.Chorasmian
func lua_Chorasmian_getter(L *lua.LState) lua.LValue {
	var Chorasmian = RangeTableToLuaValue(L, unicode.Chorasmian)
	return Chorasmian
}

// lua_Chorasmian_setter 设置 Chorasmian 字段值
// Lua 用法: obj.Chorasmian = value
func lua_Chorasmian_setter(L *lua.LState, index int) int {
	var Chorasmian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Chorasmian = value
	}
	unicode.Chorasmian = Chorasmian
	return 0
}

// lua_Co_getter 获取 Co 字段值
// Lua 用法: local value = obj.Co
func lua_Co_getter(L *lua.LState) lua.LValue {
	var Co = RangeTableToLuaValue(L, unicode.Co)
	return Co
}

// lua_Co_setter 设置 Co 字段值
// Lua 用法: obj.Co = value
func lua_Co_setter(L *lua.LState, index int) int {
	var Co *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Co = value
	}
	unicode.Co = Co
	return 0
}

// lua_Common_getter 获取 Common 字段值
// Lua 用法: local value = obj.Common
func lua_Common_getter(L *lua.LState) lua.LValue {
	var Common = RangeTableToLuaValue(L, unicode.Common)
	return Common
}

// lua_Common_setter 设置 Common 字段值
// Lua 用法: obj.Common = value
func lua_Common_setter(L *lua.LState, index int) int {
	var Common *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Common = value
	}
	unicode.Common = Common
	return 0
}

// lua_Coptic_getter 获取 Coptic 字段值
// Lua 用法: local value = obj.Coptic
func lua_Coptic_getter(L *lua.LState) lua.LValue {
	var Coptic = RangeTableToLuaValue(L, unicode.Coptic)
	return Coptic
}

// lua_Coptic_setter 设置 Coptic 字段值
// Lua 用法: obj.Coptic = value
func lua_Coptic_setter(L *lua.LState, index int) int {
	var Coptic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Coptic = value
	}
	unicode.Coptic = Coptic
	return 0
}

// lua_Cs_getter 获取 Cs 字段值
// Lua 用法: local value = obj.Cs
func lua_Cs_getter(L *lua.LState) lua.LValue {
	var Cs = RangeTableToLuaValue(L, unicode.Cs)
	return Cs
}

// lua_Cs_setter 设置 Cs 字段值
// Lua 用法: obj.Cs = value
func lua_Cs_setter(L *lua.LState, index int) int {
	var Cs *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cs = value
	}
	unicode.Cs = Cs
	return 0
}

// lua_Cuneiform_getter 获取 Cuneiform 字段值
// Lua 用法: local value = obj.Cuneiform
func lua_Cuneiform_getter(L *lua.LState) lua.LValue {
	var Cuneiform = RangeTableToLuaValue(L, unicode.Cuneiform)
	return Cuneiform
}

// lua_Cuneiform_setter 设置 Cuneiform 字段值
// Lua 用法: obj.Cuneiform = value
func lua_Cuneiform_setter(L *lua.LState, index int) int {
	var Cuneiform *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cuneiform = value
	}
	unicode.Cuneiform = Cuneiform
	return 0
}

// lua_Cypriot_getter 获取 Cypriot 字段值
// Lua 用法: local value = obj.Cypriot
func lua_Cypriot_getter(L *lua.LState) lua.LValue {
	var Cypriot = RangeTableToLuaValue(L, unicode.Cypriot)
	return Cypriot
}

// lua_Cypriot_setter 设置 Cypriot 字段值
// Lua 用法: obj.Cypriot = value
func lua_Cypriot_setter(L *lua.LState, index int) int {
	var Cypriot *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cypriot = value
	}
	unicode.Cypriot = Cypriot
	return 0
}

// lua_Cypro_Minoan_getter 获取 Cypro_Minoan 字段值
// Lua 用法: local value = obj.Cypro_Minoan
func lua_Cypro_Minoan_getter(L *lua.LState) lua.LValue {
	var Cypro_Minoan = RangeTableToLuaValue(L, unicode.Cypro_Minoan)
	return Cypro_Minoan
}

// lua_Cypro_Minoan_setter 设置 Cypro_Minoan 字段值
// Lua 用法: obj.Cypro_Minoan = value
func lua_Cypro_Minoan_setter(L *lua.LState, index int) int {
	var Cypro_Minoan *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cypro_Minoan = value
	}
	unicode.Cypro_Minoan = Cypro_Minoan
	return 0
}

// lua_Cyrillic_getter 获取 Cyrillic 字段值
// Lua 用法: local value = obj.Cyrillic
func lua_Cyrillic_getter(L *lua.LState) lua.LValue {
	var Cyrillic = RangeTableToLuaValue(L, unicode.Cyrillic)
	return Cyrillic
}

// lua_Cyrillic_setter 设置 Cyrillic 字段值
// Lua 用法: obj.Cyrillic = value
func lua_Cyrillic_setter(L *lua.LState, index int) int {
	var Cyrillic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Cyrillic = value
	}
	unicode.Cyrillic = Cyrillic
	return 0
}

// lua_Dash_getter 获取 Dash 字段值
// Lua 用法: local value = obj.Dash
func lua_Dash_getter(L *lua.LState) lua.LValue {
	var Dash = RangeTableToLuaValue(L, unicode.Dash)
	return Dash
}

// lua_Dash_setter 设置 Dash 字段值
// Lua 用法: obj.Dash = value
func lua_Dash_setter(L *lua.LState, index int) int {
	var Dash *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Dash = value
	}
	unicode.Dash = Dash
	return 0
}

// lua_Deprecated_getter 获取 Deprecated 字段值
// Lua 用法: local value = obj.Deprecated
func lua_Deprecated_getter(L *lua.LState) lua.LValue {
	var Deprecated = RangeTableToLuaValue(L, unicode.Deprecated)
	return Deprecated
}

// lua_Deprecated_setter 设置 Deprecated 字段值
// Lua 用法: obj.Deprecated = value
func lua_Deprecated_setter(L *lua.LState, index int) int {
	var Deprecated *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Deprecated = value
	}
	unicode.Deprecated = Deprecated
	return 0
}

// lua_Deseret_getter 获取 Deseret 字段值
// Lua 用法: local value = obj.Deseret
func lua_Deseret_getter(L *lua.LState) lua.LValue {
	var Deseret = RangeTableToLuaValue(L, unicode.Deseret)
	return Deseret
}

// lua_Deseret_setter 设置 Deseret 字段值
// Lua 用法: obj.Deseret = value
func lua_Deseret_setter(L *lua.LState, index int) int {
	var Deseret *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Deseret = value
	}
	unicode.Deseret = Deseret
	return 0
}

// lua_Devanagari_getter 获取 Devanagari 字段值
// Lua 用法: local value = obj.Devanagari
func lua_Devanagari_getter(L *lua.LState) lua.LValue {
	var Devanagari = RangeTableToLuaValue(L, unicode.Devanagari)
	return Devanagari
}

// lua_Devanagari_setter 设置 Devanagari 字段值
// Lua 用法: obj.Devanagari = value
func lua_Devanagari_setter(L *lua.LState, index int) int {
	var Devanagari *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Devanagari = value
	}
	unicode.Devanagari = Devanagari
	return 0
}

// lua_Diacritic_getter 获取 Diacritic 字段值
// Lua 用法: local value = obj.Diacritic
func lua_Diacritic_getter(L *lua.LState) lua.LValue {
	var Diacritic = RangeTableToLuaValue(L, unicode.Diacritic)
	return Diacritic
}

// lua_Diacritic_setter 设置 Diacritic 字段值
// Lua 用法: obj.Diacritic = value
func lua_Diacritic_setter(L *lua.LState, index int) int {
	var Diacritic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Diacritic = value
	}
	unicode.Diacritic = Diacritic
	return 0
}

// lua_Digit_getter 获取 Digit 字段值
// Lua 用法: local value = obj.Digit
func lua_Digit_getter(L *lua.LState) lua.LValue {
	var Digit = RangeTableToLuaValue(L, unicode.Digit)
	return Digit
}

// lua_Digit_setter 设置 Digit 字段值
// Lua 用法: obj.Digit = value
func lua_Digit_setter(L *lua.LState, index int) int {
	var Digit *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Digit = value
	}
	unicode.Digit = Digit
	return 0
}

// lua_Dives_Akuru_getter 获取 Dives_Akuru 字段值
// Lua 用法: local value = obj.Dives_Akuru
func lua_Dives_Akuru_getter(L *lua.LState) lua.LValue {
	var Dives_Akuru = RangeTableToLuaValue(L, unicode.Dives_Akuru)
	return Dives_Akuru
}

// lua_Dives_Akuru_setter 设置 Dives_Akuru 字段值
// Lua 用法: obj.Dives_Akuru = value
func lua_Dives_Akuru_setter(L *lua.LState, index int) int {
	var Dives_Akuru *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Dives_Akuru = value
	}
	unicode.Dives_Akuru = Dives_Akuru
	return 0
}

// lua_Dogra_getter 获取 Dogra 字段值
// Lua 用法: local value = obj.Dogra
func lua_Dogra_getter(L *lua.LState) lua.LValue {
	var Dogra = RangeTableToLuaValue(L, unicode.Dogra)
	return Dogra
}

// lua_Dogra_setter 设置 Dogra 字段值
// Lua 用法: obj.Dogra = value
func lua_Dogra_setter(L *lua.LState, index int) int {
	var Dogra *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Dogra = value
	}
	unicode.Dogra = Dogra
	return 0
}

// lua_Duployan_getter 获取 Duployan 字段值
// Lua 用法: local value = obj.Duployan
func lua_Duployan_getter(L *lua.LState) lua.LValue {
	var Duployan = RangeTableToLuaValue(L, unicode.Duployan)
	return Duployan
}

// lua_Duployan_setter 设置 Duployan 字段值
// Lua 用法: obj.Duployan = value
func lua_Duployan_setter(L *lua.LState, index int) int {
	var Duployan *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Duployan = value
	}
	unicode.Duployan = Duployan
	return 0
}

// lua_Egyptian_Hieroglyphs_getter 获取 Egyptian_Hieroglyphs 字段值
// Lua 用法: local value = obj.Egyptian_Hieroglyphs
func lua_Egyptian_Hieroglyphs_getter(L *lua.LState) lua.LValue {
	var Egyptian_Hieroglyphs = RangeTableToLuaValue(L, unicode.Egyptian_Hieroglyphs)
	return Egyptian_Hieroglyphs
}

// lua_Egyptian_Hieroglyphs_setter 设置 Egyptian_Hieroglyphs 字段值
// Lua 用法: obj.Egyptian_Hieroglyphs = value
func lua_Egyptian_Hieroglyphs_setter(L *lua.LState, index int) int {
	var Egyptian_Hieroglyphs *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Egyptian_Hieroglyphs = value
	}
	unicode.Egyptian_Hieroglyphs = Egyptian_Hieroglyphs
	return 0
}

// lua_Elbasan_getter 获取 Elbasan 字段值
// Lua 用法: local value = obj.Elbasan
func lua_Elbasan_getter(L *lua.LState) lua.LValue {
	var Elbasan = RangeTableToLuaValue(L, unicode.Elbasan)
	return Elbasan
}

// lua_Elbasan_setter 设置 Elbasan 字段值
// Lua 用法: obj.Elbasan = value
func lua_Elbasan_setter(L *lua.LState, index int) int {
	var Elbasan *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Elbasan = value
	}
	unicode.Elbasan = Elbasan
	return 0
}

// lua_Elymaic_getter 获取 Elymaic 字段值
// Lua 用法: local value = obj.Elymaic
func lua_Elymaic_getter(L *lua.LState) lua.LValue {
	var Elymaic = RangeTableToLuaValue(L, unicode.Elymaic)
	return Elymaic
}

// lua_Elymaic_setter 设置 Elymaic 字段值
// Lua 用法: obj.Elymaic = value
func lua_Elymaic_setter(L *lua.LState, index int) int {
	var Elymaic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Elymaic = value
	}
	unicode.Elymaic = Elymaic
	return 0
}

// lua_Ethiopic_getter 获取 Ethiopic 字段值
// Lua 用法: local value = obj.Ethiopic
func lua_Ethiopic_getter(L *lua.LState) lua.LValue {
	var Ethiopic = RangeTableToLuaValue(L, unicode.Ethiopic)
	return Ethiopic
}

// lua_Ethiopic_setter 设置 Ethiopic 字段值
// Lua 用法: obj.Ethiopic = value
func lua_Ethiopic_setter(L *lua.LState, index int) int {
	var Ethiopic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Ethiopic = value
	}
	unicode.Ethiopic = Ethiopic
	return 0
}

// lua_Extender_getter 获取 Extender 字段值
// Lua 用法: local value = obj.Extender
func lua_Extender_getter(L *lua.LState) lua.LValue {
	var Extender = RangeTableToLuaValue(L, unicode.Extender)
	return Extender
}

// lua_Extender_setter 设置 Extender 字段值
// Lua 用法: obj.Extender = value
func lua_Extender_setter(L *lua.LState, index int) int {
	var Extender *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Extender = value
	}
	unicode.Extender = Extender
	return 0
}

// lua_FoldCategory_getter 获取 FoldCategory 字段值
// Lua 用法: local value = obj.FoldCategory
func lua_FoldCategory_getter(L *lua.LState) lua.LValue {
	var FoldCategory = converter.GoGenericToLuaValue(L, unicode.FoldCategory)
	return FoldCategory
}

// lua_FoldCategory_setter 设置 FoldCategory 字段值
// Lua 用法: obj.FoldCategory = value
func lua_FoldCategory_setter(L *lua.LState, index int) int {
	var FoldCategory = converter.LuaValueToGoGeneric[map[string]*unicode.RangeTable](L, L.Get(index))
	unicode.FoldCategory = FoldCategory
	return 0
}

// lua_FoldScript_getter 获取 FoldScript 字段值
// Lua 用法: local value = obj.FoldScript
func lua_FoldScript_getter(L *lua.LState) lua.LValue {
	var FoldScript = converter.GoGenericToLuaValue(L, unicode.FoldScript)
	return FoldScript
}

// lua_FoldScript_setter 设置 FoldScript 字段值
// Lua 用法: obj.FoldScript = value
func lua_FoldScript_setter(L *lua.LState, index int) int {
	var FoldScript = converter.LuaValueToGoGeneric[map[string]*unicode.RangeTable](L, L.Get(index))
	unicode.FoldScript = FoldScript
	return 0
}

// lua_Georgian_getter 获取 Georgian 字段值
// Lua 用法: local value = obj.Georgian
func lua_Georgian_getter(L *lua.LState) lua.LValue {
	var Georgian = RangeTableToLuaValue(L, unicode.Georgian)
	return Georgian
}

// lua_Georgian_setter 设置 Georgian 字段值
// Lua 用法: obj.Georgian = value
func lua_Georgian_setter(L *lua.LState, index int) int {
	var Georgian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Georgian = value
	}
	unicode.Georgian = Georgian
	return 0
}

// lua_Glagolitic_getter 获取 Glagolitic 字段值
// Lua 用法: local value = obj.Glagolitic
func lua_Glagolitic_getter(L *lua.LState) lua.LValue {
	var Glagolitic = RangeTableToLuaValue(L, unicode.Glagolitic)
	return Glagolitic
}

// lua_Glagolitic_setter 设置 Glagolitic 字段值
// Lua 用法: obj.Glagolitic = value
func lua_Glagolitic_setter(L *lua.LState, index int) int {
	var Glagolitic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Glagolitic = value
	}
	unicode.Glagolitic = Glagolitic
	return 0
}

// lua_Gothic_getter 获取 Gothic 字段值
// Lua 用法: local value = obj.Gothic
func lua_Gothic_getter(L *lua.LState) lua.LValue {
	var Gothic = RangeTableToLuaValue(L, unicode.Gothic)
	return Gothic
}

// lua_Gothic_setter 设置 Gothic 字段值
// Lua 用法: obj.Gothic = value
func lua_Gothic_setter(L *lua.LState, index int) int {
	var Gothic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Gothic = value
	}
	unicode.Gothic = Gothic
	return 0
}

// lua_Grantha_getter 获取 Grantha 字段值
// Lua 用法: local value = obj.Grantha
func lua_Grantha_getter(L *lua.LState) lua.LValue {
	var Grantha = RangeTableToLuaValue(L, unicode.Grantha)
	return Grantha
}

// lua_Grantha_setter 设置 Grantha 字段值
// Lua 用法: obj.Grantha = value
func lua_Grantha_setter(L *lua.LState, index int) int {
	var Grantha *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Grantha = value
	}
	unicode.Grantha = Grantha
	return 0
}

// lua_GraphicRanges_getter 获取 GraphicRanges 字段值
// Lua 用法: local value = obj.GraphicRanges
func lua_GraphicRanges_getter(L *lua.LState) lua.LValue {
	var GraphicRanges = L.NewTable()
	if len(unicode.GraphicRanges) > 0 {
		for _, gv := range unicode.GraphicRanges {
			var GraphicRanges_item = RangeTableToLuaValue(L, gv)
			GraphicRanges.Append(GraphicRanges_item)
		}
	}
	return GraphicRanges
}

// lua_GraphicRanges_setter 设置 GraphicRanges 字段值
// Lua 用法: obj.GraphicRanges = value
func lua_GraphicRanges_setter(L *lua.LState, index int) int {
	var GraphicRanges = []*unicode.RangeTable{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *unicode.RangeTable
			if value := LuaValueToRangeTable(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			GraphicRanges = append(GraphicRanges, gv)
		}
	}
	unicode.GraphicRanges = GraphicRanges
	return 0
}

// lua_Greek_getter 获取 Greek 字段值
// Lua 用法: local value = obj.Greek
func lua_Greek_getter(L *lua.LState) lua.LValue {
	var Greek = RangeTableToLuaValue(L, unicode.Greek)
	return Greek
}

// lua_Greek_setter 设置 Greek 字段值
// Lua 用法: obj.Greek = value
func lua_Greek_setter(L *lua.LState, index int) int {
	var Greek *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Greek = value
	}
	unicode.Greek = Greek
	return 0
}

// lua_Gujarati_getter 获取 Gujarati 字段值
// Lua 用法: local value = obj.Gujarati
func lua_Gujarati_getter(L *lua.LState) lua.LValue {
	var Gujarati = RangeTableToLuaValue(L, unicode.Gujarati)
	return Gujarati
}

// lua_Gujarati_setter 设置 Gujarati 字段值
// Lua 用法: obj.Gujarati = value
func lua_Gujarati_setter(L *lua.LState, index int) int {
	var Gujarati *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Gujarati = value
	}
	unicode.Gujarati = Gujarati
	return 0
}

// lua_Gunjala_Gondi_getter 获取 Gunjala_Gondi 字段值
// Lua 用法: local value = obj.Gunjala_Gondi
func lua_Gunjala_Gondi_getter(L *lua.LState) lua.LValue {
	var Gunjala_Gondi = RangeTableToLuaValue(L, unicode.Gunjala_Gondi)
	return Gunjala_Gondi
}

// lua_Gunjala_Gondi_setter 设置 Gunjala_Gondi 字段值
// Lua 用法: obj.Gunjala_Gondi = value
func lua_Gunjala_Gondi_setter(L *lua.LState, index int) int {
	var Gunjala_Gondi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Gunjala_Gondi = value
	}
	unicode.Gunjala_Gondi = Gunjala_Gondi
	return 0
}

// lua_Gurmukhi_getter 获取 Gurmukhi 字段值
// Lua 用法: local value = obj.Gurmukhi
func lua_Gurmukhi_getter(L *lua.LState) lua.LValue {
	var Gurmukhi = RangeTableToLuaValue(L, unicode.Gurmukhi)
	return Gurmukhi
}

// lua_Gurmukhi_setter 设置 Gurmukhi 字段值
// Lua 用法: obj.Gurmukhi = value
func lua_Gurmukhi_setter(L *lua.LState, index int) int {
	var Gurmukhi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Gurmukhi = value
	}
	unicode.Gurmukhi = Gurmukhi
	return 0
}

// lua_Han_getter 获取 Han 字段值
// Lua 用法: local value = obj.Han
func lua_Han_getter(L *lua.LState) lua.LValue {
	var Han = RangeTableToLuaValue(L, unicode.Han)
	return Han
}

// lua_Han_setter 设置 Han 字段值
// Lua 用法: obj.Han = value
func lua_Han_setter(L *lua.LState, index int) int {
	var Han *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Han = value
	}
	unicode.Han = Han
	return 0
}

// lua_Hangul_getter 获取 Hangul 字段值
// Lua 用法: local value = obj.Hangul
func lua_Hangul_getter(L *lua.LState) lua.LValue {
	var Hangul = RangeTableToLuaValue(L, unicode.Hangul)
	return Hangul
}

// lua_Hangul_setter 设置 Hangul 字段值
// Lua 用法: obj.Hangul = value
func lua_Hangul_setter(L *lua.LState, index int) int {
	var Hangul *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Hangul = value
	}
	unicode.Hangul = Hangul
	return 0
}

// lua_Hanifi_Rohingya_getter 获取 Hanifi_Rohingya 字段值
// Lua 用法: local value = obj.Hanifi_Rohingya
func lua_Hanifi_Rohingya_getter(L *lua.LState) lua.LValue {
	var Hanifi_Rohingya = RangeTableToLuaValue(L, unicode.Hanifi_Rohingya)
	return Hanifi_Rohingya
}

// lua_Hanifi_Rohingya_setter 设置 Hanifi_Rohingya 字段值
// Lua 用法: obj.Hanifi_Rohingya = value
func lua_Hanifi_Rohingya_setter(L *lua.LState, index int) int {
	var Hanifi_Rohingya *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Hanifi_Rohingya = value
	}
	unicode.Hanifi_Rohingya = Hanifi_Rohingya
	return 0
}

// lua_Hanunoo_getter 获取 Hanunoo 字段值
// Lua 用法: local value = obj.Hanunoo
func lua_Hanunoo_getter(L *lua.LState) lua.LValue {
	var Hanunoo = RangeTableToLuaValue(L, unicode.Hanunoo)
	return Hanunoo
}

// lua_Hanunoo_setter 设置 Hanunoo 字段值
// Lua 用法: obj.Hanunoo = value
func lua_Hanunoo_setter(L *lua.LState, index int) int {
	var Hanunoo *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Hanunoo = value
	}
	unicode.Hanunoo = Hanunoo
	return 0
}

// lua_Hatran_getter 获取 Hatran 字段值
// Lua 用法: local value = obj.Hatran
func lua_Hatran_getter(L *lua.LState) lua.LValue {
	var Hatran = RangeTableToLuaValue(L, unicode.Hatran)
	return Hatran
}

// lua_Hatran_setter 设置 Hatran 字段值
// Lua 用法: obj.Hatran = value
func lua_Hatran_setter(L *lua.LState, index int) int {
	var Hatran *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Hatran = value
	}
	unicode.Hatran = Hatran
	return 0
}

// lua_Hebrew_getter 获取 Hebrew 字段值
// Lua 用法: local value = obj.Hebrew
func lua_Hebrew_getter(L *lua.LState) lua.LValue {
	var Hebrew = RangeTableToLuaValue(L, unicode.Hebrew)
	return Hebrew
}

// lua_Hebrew_setter 设置 Hebrew 字段值
// Lua 用法: obj.Hebrew = value
func lua_Hebrew_setter(L *lua.LState, index int) int {
	var Hebrew *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Hebrew = value
	}
	unicode.Hebrew = Hebrew
	return 0
}

// lua_Hex_Digit_getter 获取 Hex_Digit 字段值
// Lua 用法: local value = obj.Hex_Digit
func lua_Hex_Digit_getter(L *lua.LState) lua.LValue {
	var Hex_Digit = RangeTableToLuaValue(L, unicode.Hex_Digit)
	return Hex_Digit
}

// lua_Hex_Digit_setter 设置 Hex_Digit 字段值
// Lua 用法: obj.Hex_Digit = value
func lua_Hex_Digit_setter(L *lua.LState, index int) int {
	var Hex_Digit *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Hex_Digit = value
	}
	unicode.Hex_Digit = Hex_Digit
	return 0
}

// lua_Hiragana_getter 获取 Hiragana 字段值
// Lua 用法: local value = obj.Hiragana
func lua_Hiragana_getter(L *lua.LState) lua.LValue {
	var Hiragana = RangeTableToLuaValue(L, unicode.Hiragana)
	return Hiragana
}

// lua_Hiragana_setter 设置 Hiragana 字段值
// Lua 用法: obj.Hiragana = value
func lua_Hiragana_setter(L *lua.LState, index int) int {
	var Hiragana *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Hiragana = value
	}
	unicode.Hiragana = Hiragana
	return 0
}

// lua_Hyphen_getter 获取 Hyphen 字段值
// Lua 用法: local value = obj.Hyphen
func lua_Hyphen_getter(L *lua.LState) lua.LValue {
	var Hyphen = RangeTableToLuaValue(L, unicode.Hyphen)
	return Hyphen
}

// lua_Hyphen_setter 设置 Hyphen 字段值
// Lua 用法: obj.Hyphen = value
func lua_Hyphen_setter(L *lua.LState, index int) int {
	var Hyphen *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Hyphen = value
	}
	unicode.Hyphen = Hyphen
	return 0
}

// lua_IDS_Binary_Operator_getter 获取 IDS_Binary_Operator 字段值
// Lua 用法: local value = obj.IDS_Binary_Operator
func lua_IDS_Binary_Operator_getter(L *lua.LState) lua.LValue {
	var IDS_Binary_Operator = RangeTableToLuaValue(L, unicode.IDS_Binary_Operator)
	return IDS_Binary_Operator
}

// lua_IDS_Binary_Operator_setter 设置 IDS_Binary_Operator 字段值
// Lua 用法: obj.IDS_Binary_Operator = value
func lua_IDS_Binary_Operator_setter(L *lua.LState, index int) int {
	var IDS_Binary_Operator *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		IDS_Binary_Operator = value
	}
	unicode.IDS_Binary_Operator = IDS_Binary_Operator
	return 0
}

// lua_IDS_Trinary_Operator_getter 获取 IDS_Trinary_Operator 字段值
// Lua 用法: local value = obj.IDS_Trinary_Operator
func lua_IDS_Trinary_Operator_getter(L *lua.LState) lua.LValue {
	var IDS_Trinary_Operator = RangeTableToLuaValue(L, unicode.IDS_Trinary_Operator)
	return IDS_Trinary_Operator
}

// lua_IDS_Trinary_Operator_setter 设置 IDS_Trinary_Operator 字段值
// Lua 用法: obj.IDS_Trinary_Operator = value
func lua_IDS_Trinary_Operator_setter(L *lua.LState, index int) int {
	var IDS_Trinary_Operator *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		IDS_Trinary_Operator = value
	}
	unicode.IDS_Trinary_Operator = IDS_Trinary_Operator
	return 0
}

// lua_Ideographic_getter 获取 Ideographic 字段值
// Lua 用法: local value = obj.Ideographic
func lua_Ideographic_getter(L *lua.LState) lua.LValue {
	var Ideographic = RangeTableToLuaValue(L, unicode.Ideographic)
	return Ideographic
}

// lua_Ideographic_setter 设置 Ideographic 字段值
// Lua 用法: obj.Ideographic = value
func lua_Ideographic_setter(L *lua.LState, index int) int {
	var Ideographic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Ideographic = value
	}
	unicode.Ideographic = Ideographic
	return 0
}

// lua_Imperial_Aramaic_getter 获取 Imperial_Aramaic 字段值
// Lua 用法: local value = obj.Imperial_Aramaic
func lua_Imperial_Aramaic_getter(L *lua.LState) lua.LValue {
	var Imperial_Aramaic = RangeTableToLuaValue(L, unicode.Imperial_Aramaic)
	return Imperial_Aramaic
}

// lua_Imperial_Aramaic_setter 设置 Imperial_Aramaic 字段值
// Lua 用法: obj.Imperial_Aramaic = value
func lua_Imperial_Aramaic_setter(L *lua.LState, index int) int {
	var Imperial_Aramaic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Imperial_Aramaic = value
	}
	unicode.Imperial_Aramaic = Imperial_Aramaic
	return 0
}

// lua_Inherited_getter 获取 Inherited 字段值
// Lua 用法: local value = obj.Inherited
func lua_Inherited_getter(L *lua.LState) lua.LValue {
	var Inherited = RangeTableToLuaValue(L, unicode.Inherited)
	return Inherited
}

// lua_Inherited_setter 设置 Inherited 字段值
// Lua 用法: obj.Inherited = value
func lua_Inherited_setter(L *lua.LState, index int) int {
	var Inherited *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Inherited = value
	}
	unicode.Inherited = Inherited
	return 0
}

// lua_Inscriptional_Pahlavi_getter 获取 Inscriptional_Pahlavi 字段值
// Lua 用法: local value = obj.Inscriptional_Pahlavi
func lua_Inscriptional_Pahlavi_getter(L *lua.LState) lua.LValue {
	var Inscriptional_Pahlavi = RangeTableToLuaValue(L, unicode.Inscriptional_Pahlavi)
	return Inscriptional_Pahlavi
}

// lua_Inscriptional_Pahlavi_setter 设置 Inscriptional_Pahlavi 字段值
// Lua 用法: obj.Inscriptional_Pahlavi = value
func lua_Inscriptional_Pahlavi_setter(L *lua.LState, index int) int {
	var Inscriptional_Pahlavi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Inscriptional_Pahlavi = value
	}
	unicode.Inscriptional_Pahlavi = Inscriptional_Pahlavi
	return 0
}

// lua_Inscriptional_Parthian_getter 获取 Inscriptional_Parthian 字段值
// Lua 用法: local value = obj.Inscriptional_Parthian
func lua_Inscriptional_Parthian_getter(L *lua.LState) lua.LValue {
	var Inscriptional_Parthian = RangeTableToLuaValue(L, unicode.Inscriptional_Parthian)
	return Inscriptional_Parthian
}

// lua_Inscriptional_Parthian_setter 设置 Inscriptional_Parthian 字段值
// Lua 用法: obj.Inscriptional_Parthian = value
func lua_Inscriptional_Parthian_setter(L *lua.LState, index int) int {
	var Inscriptional_Parthian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Inscriptional_Parthian = value
	}
	unicode.Inscriptional_Parthian = Inscriptional_Parthian
	return 0
}

// lua_Javanese_getter 获取 Javanese 字段值
// Lua 用法: local value = obj.Javanese
func lua_Javanese_getter(L *lua.LState) lua.LValue {
	var Javanese = RangeTableToLuaValue(L, unicode.Javanese)
	return Javanese
}

// lua_Javanese_setter 设置 Javanese 字段值
// Lua 用法: obj.Javanese = value
func lua_Javanese_setter(L *lua.LState, index int) int {
	var Javanese *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Javanese = value
	}
	unicode.Javanese = Javanese
	return 0
}

// lua_Join_Control_getter 获取 Join_Control 字段值
// Lua 用法: local value = obj.Join_Control
func lua_Join_Control_getter(L *lua.LState) lua.LValue {
	var Join_Control = RangeTableToLuaValue(L, unicode.Join_Control)
	return Join_Control
}

// lua_Join_Control_setter 设置 Join_Control 字段值
// Lua 用法: obj.Join_Control = value
func lua_Join_Control_setter(L *lua.LState, index int) int {
	var Join_Control *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Join_Control = value
	}
	unicode.Join_Control = Join_Control
	return 0
}

// lua_Kaithi_getter 获取 Kaithi 字段值
// Lua 用法: local value = obj.Kaithi
func lua_Kaithi_getter(L *lua.LState) lua.LValue {
	var Kaithi = RangeTableToLuaValue(L, unicode.Kaithi)
	return Kaithi
}

// lua_Kaithi_setter 设置 Kaithi 字段值
// Lua 用法: obj.Kaithi = value
func lua_Kaithi_setter(L *lua.LState, index int) int {
	var Kaithi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Kaithi = value
	}
	unicode.Kaithi = Kaithi
	return 0
}

// lua_Kannada_getter 获取 Kannada 字段值
// Lua 用法: local value = obj.Kannada
func lua_Kannada_getter(L *lua.LState) lua.LValue {
	var Kannada = RangeTableToLuaValue(L, unicode.Kannada)
	return Kannada
}

// lua_Kannada_setter 设置 Kannada 字段值
// Lua 用法: obj.Kannada = value
func lua_Kannada_setter(L *lua.LState, index int) int {
	var Kannada *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Kannada = value
	}
	unicode.Kannada = Kannada
	return 0
}

// lua_Katakana_getter 获取 Katakana 字段值
// Lua 用法: local value = obj.Katakana
func lua_Katakana_getter(L *lua.LState) lua.LValue {
	var Katakana = RangeTableToLuaValue(L, unicode.Katakana)
	return Katakana
}

// lua_Katakana_setter 设置 Katakana 字段值
// Lua 用法: obj.Katakana = value
func lua_Katakana_setter(L *lua.LState, index int) int {
	var Katakana *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Katakana = value
	}
	unicode.Katakana = Katakana
	return 0
}

// lua_Kawi_getter 获取 Kawi 字段值
// Lua 用法: local value = obj.Kawi
func lua_Kawi_getter(L *lua.LState) lua.LValue {
	var Kawi = RangeTableToLuaValue(L, unicode.Kawi)
	return Kawi
}

// lua_Kawi_setter 设置 Kawi 字段值
// Lua 用法: obj.Kawi = value
func lua_Kawi_setter(L *lua.LState, index int) int {
	var Kawi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Kawi = value
	}
	unicode.Kawi = Kawi
	return 0
}

// lua_Kayah_Li_getter 获取 Kayah_Li 字段值
// Lua 用法: local value = obj.Kayah_Li
func lua_Kayah_Li_getter(L *lua.LState) lua.LValue {
	var Kayah_Li = RangeTableToLuaValue(L, unicode.Kayah_Li)
	return Kayah_Li
}

// lua_Kayah_Li_setter 设置 Kayah_Li 字段值
// Lua 用法: obj.Kayah_Li = value
func lua_Kayah_Li_setter(L *lua.LState, index int) int {
	var Kayah_Li *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Kayah_Li = value
	}
	unicode.Kayah_Li = Kayah_Li
	return 0
}

// lua_Kharoshthi_getter 获取 Kharoshthi 字段值
// Lua 用法: local value = obj.Kharoshthi
func lua_Kharoshthi_getter(L *lua.LState) lua.LValue {
	var Kharoshthi = RangeTableToLuaValue(L, unicode.Kharoshthi)
	return Kharoshthi
}

// lua_Kharoshthi_setter 设置 Kharoshthi 字段值
// Lua 用法: obj.Kharoshthi = value
func lua_Kharoshthi_setter(L *lua.LState, index int) int {
	var Kharoshthi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Kharoshthi = value
	}
	unicode.Kharoshthi = Kharoshthi
	return 0
}

// lua_Khitan_Small_Script_getter 获取 Khitan_Small_Script 字段值
// Lua 用法: local value = obj.Khitan_Small_Script
func lua_Khitan_Small_Script_getter(L *lua.LState) lua.LValue {
	var Khitan_Small_Script = RangeTableToLuaValue(L, unicode.Khitan_Small_Script)
	return Khitan_Small_Script
}

// lua_Khitan_Small_Script_setter 设置 Khitan_Small_Script 字段值
// Lua 用法: obj.Khitan_Small_Script = value
func lua_Khitan_Small_Script_setter(L *lua.LState, index int) int {
	var Khitan_Small_Script *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Khitan_Small_Script = value
	}
	unicode.Khitan_Small_Script = Khitan_Small_Script
	return 0
}

// lua_Khmer_getter 获取 Khmer 字段值
// Lua 用法: local value = obj.Khmer
func lua_Khmer_getter(L *lua.LState) lua.LValue {
	var Khmer = RangeTableToLuaValue(L, unicode.Khmer)
	return Khmer
}

// lua_Khmer_setter 设置 Khmer 字段值
// Lua 用法: obj.Khmer = value
func lua_Khmer_setter(L *lua.LState, index int) int {
	var Khmer *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Khmer = value
	}
	unicode.Khmer = Khmer
	return 0
}

// lua_Khojki_getter 获取 Khojki 字段值
// Lua 用法: local value = obj.Khojki
func lua_Khojki_getter(L *lua.LState) lua.LValue {
	var Khojki = RangeTableToLuaValue(L, unicode.Khojki)
	return Khojki
}

// lua_Khojki_setter 设置 Khojki 字段值
// Lua 用法: obj.Khojki = value
func lua_Khojki_setter(L *lua.LState, index int) int {
	var Khojki *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Khojki = value
	}
	unicode.Khojki = Khojki
	return 0
}

// lua_Khudawadi_getter 获取 Khudawadi 字段值
// Lua 用法: local value = obj.Khudawadi
func lua_Khudawadi_getter(L *lua.LState) lua.LValue {
	var Khudawadi = RangeTableToLuaValue(L, unicode.Khudawadi)
	return Khudawadi
}

// lua_Khudawadi_setter 设置 Khudawadi 字段值
// Lua 用法: obj.Khudawadi = value
func lua_Khudawadi_setter(L *lua.LState, index int) int {
	var Khudawadi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Khudawadi = value
	}
	unicode.Khudawadi = Khudawadi
	return 0
}

// lua_L_getter 获取 L 字段值
// Lua 用法: local value = obj.L
func lua_L_getter(L *lua.LState) lua.LValue {
	var _L = RangeTableToLuaValue(L, unicode.L)
	return _L
}

// lua_L_setter 设置 L 字段值
// Lua 用法: obj.L = value
func lua_L_setter(L *lua.LState, index int) int {
	var _L *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		_L = value
	}
	unicode.L = _L
	return 0
}

// lua_Lao_getter 获取 Lao 字段值
// Lua 用法: local value = obj.Lao
func lua_Lao_getter(L *lua.LState) lua.LValue {
	var Lao = RangeTableToLuaValue(L, unicode.Lao)
	return Lao
}

// lua_Lao_setter 设置 Lao 字段值
// Lua 用法: obj.Lao = value
func lua_Lao_setter(L *lua.LState, index int) int {
	var Lao *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lao = value
	}
	unicode.Lao = Lao
	return 0
}

// lua_Latin_getter 获取 Latin 字段值
// Lua 用法: local value = obj.Latin
func lua_Latin_getter(L *lua.LState) lua.LValue {
	var Latin = RangeTableToLuaValue(L, unicode.Latin)
	return Latin
}

// lua_Latin_setter 设置 Latin 字段值
// Lua 用法: obj.Latin = value
func lua_Latin_setter(L *lua.LState, index int) int {
	var Latin *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Latin = value
	}
	unicode.Latin = Latin
	return 0
}

// lua_Lepcha_getter 获取 Lepcha 字段值
// Lua 用法: local value = obj.Lepcha
func lua_Lepcha_getter(L *lua.LState) lua.LValue {
	var Lepcha = RangeTableToLuaValue(L, unicode.Lepcha)
	return Lepcha
}

// lua_Lepcha_setter 设置 Lepcha 字段值
// Lua 用法: obj.Lepcha = value
func lua_Lepcha_setter(L *lua.LState, index int) int {
	var Lepcha *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lepcha = value
	}
	unicode.Lepcha = Lepcha
	return 0
}

// lua_Letter_getter 获取 Letter 字段值
// Lua 用法: local value = obj.Letter
func lua_Letter_getter(L *lua.LState) lua.LValue {
	var Letter = RangeTableToLuaValue(L, unicode.Letter)
	return Letter
}

// lua_Letter_setter 设置 Letter 字段值
// Lua 用法: obj.Letter = value
func lua_Letter_setter(L *lua.LState, index int) int {
	var Letter *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Letter = value
	}
	unicode.Letter = Letter
	return 0
}

// lua_Limbu_getter 获取 Limbu 字段值
// Lua 用法: local value = obj.Limbu
func lua_Limbu_getter(L *lua.LState) lua.LValue {
	var Limbu = RangeTableToLuaValue(L, unicode.Limbu)
	return Limbu
}

// lua_Limbu_setter 设置 Limbu 字段值
// Lua 用法: obj.Limbu = value
func lua_Limbu_setter(L *lua.LState, index int) int {
	var Limbu *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Limbu = value
	}
	unicode.Limbu = Limbu
	return 0
}

// lua_Linear_A_getter 获取 Linear_A 字段值
// Lua 用法: local value = obj.Linear_A
func lua_Linear_A_getter(L *lua.LState) lua.LValue {
	var Linear_A = RangeTableToLuaValue(L, unicode.Linear_A)
	return Linear_A
}

// lua_Linear_A_setter 设置 Linear_A 字段值
// Lua 用法: obj.Linear_A = value
func lua_Linear_A_setter(L *lua.LState, index int) int {
	var Linear_A *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Linear_A = value
	}
	unicode.Linear_A = Linear_A
	return 0
}

// lua_Linear_B_getter 获取 Linear_B 字段值
// Lua 用法: local value = obj.Linear_B
func lua_Linear_B_getter(L *lua.LState) lua.LValue {
	var Linear_B = RangeTableToLuaValue(L, unicode.Linear_B)
	return Linear_B
}

// lua_Linear_B_setter 设置 Linear_B 字段值
// Lua 用法: obj.Linear_B = value
func lua_Linear_B_setter(L *lua.LState, index int) int {
	var Linear_B *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Linear_B = value
	}
	unicode.Linear_B = Linear_B
	return 0
}

// lua_Lisu_getter 获取 Lisu 字段值
// Lua 用法: local value = obj.Lisu
func lua_Lisu_getter(L *lua.LState) lua.LValue {
	var Lisu = RangeTableToLuaValue(L, unicode.Lisu)
	return Lisu
}

// lua_Lisu_setter 设置 Lisu 字段值
// Lua 用法: obj.Lisu = value
func lua_Lisu_setter(L *lua.LState, index int) int {
	var Lisu *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lisu = value
	}
	unicode.Lisu = Lisu
	return 0
}

// lua_Ll_getter 获取 Ll 字段值
// Lua 用法: local value = obj.Ll
func lua_Ll_getter(L *lua.LState) lua.LValue {
	var Ll = RangeTableToLuaValue(L, unicode.Ll)
	return Ll
}

// lua_Ll_setter 设置 Ll 字段值
// Lua 用法: obj.Ll = value
func lua_Ll_setter(L *lua.LState, index int) int {
	var Ll *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Ll = value
	}
	unicode.Ll = Ll
	return 0
}

// lua_Lm_getter 获取 Lm 字段值
// Lua 用法: local value = obj.Lm
func lua_Lm_getter(L *lua.LState) lua.LValue {
	var Lm = RangeTableToLuaValue(L, unicode.Lm)
	return Lm
}

// lua_Lm_setter 设置 Lm 字段值
// Lua 用法: obj.Lm = value
func lua_Lm_setter(L *lua.LState, index int) int {
	var Lm *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lm = value
	}
	unicode.Lm = Lm
	return 0
}

// lua_Lo_getter 获取 Lo 字段值
// Lua 用法: local value = obj.Lo
func lua_Lo_getter(L *lua.LState) lua.LValue {
	var Lo = RangeTableToLuaValue(L, unicode.Lo)
	return Lo
}

// lua_Lo_setter 设置 Lo 字段值
// Lua 用法: obj.Lo = value
func lua_Lo_setter(L *lua.LState, index int) int {
	var Lo *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lo = value
	}
	unicode.Lo = Lo
	return 0
}

// lua_Logical_Order_Exception_getter 获取 Logical_Order_Exception 字段值
// Lua 用法: local value = obj.Logical_Order_Exception
func lua_Logical_Order_Exception_getter(L *lua.LState) lua.LValue {
	var Logical_Order_Exception = RangeTableToLuaValue(L, unicode.Logical_Order_Exception)
	return Logical_Order_Exception
}

// lua_Logical_Order_Exception_setter 设置 Logical_Order_Exception 字段值
// Lua 用法: obj.Logical_Order_Exception = value
func lua_Logical_Order_Exception_setter(L *lua.LState, index int) int {
	var Logical_Order_Exception *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Logical_Order_Exception = value
	}
	unicode.Logical_Order_Exception = Logical_Order_Exception
	return 0
}

// lua_Lower_getter 获取 Lower 字段值
// Lua 用法: local value = obj.Lower
func lua_Lower_getter(L *lua.LState) lua.LValue {
	var Lower = RangeTableToLuaValue(L, unicode.Lower)
	return Lower
}

// lua_Lower_setter 设置 Lower 字段值
// Lua 用法: obj.Lower = value
func lua_Lower_setter(L *lua.LState, index int) int {
	var Lower *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lower = value
	}
	unicode.Lower = Lower
	return 0
}

// lua_Lt_getter 获取 Lt 字段值
// Lua 用法: local value = obj.Lt
func lua_Lt_getter(L *lua.LState) lua.LValue {
	var Lt = RangeTableToLuaValue(L, unicode.Lt)
	return Lt
}

// lua_Lt_setter 设置 Lt 字段值
// Lua 用法: obj.Lt = value
func lua_Lt_setter(L *lua.LState, index int) int {
	var Lt *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lt = value
	}
	unicode.Lt = Lt
	return 0
}

// lua_Lu_getter 获取 Lu 字段值
// Lua 用法: local value = obj.Lu
func lua_Lu_getter(L *lua.LState) lua.LValue {
	var Lu = RangeTableToLuaValue(L, unicode.Lu)
	return Lu
}

// lua_Lu_setter 设置 Lu 字段值
// Lua 用法: obj.Lu = value
func lua_Lu_setter(L *lua.LState, index int) int {
	var Lu *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lu = value
	}
	unicode.Lu = Lu
	return 0
}

// lua_Lycian_getter 获取 Lycian 字段值
// Lua 用法: local value = obj.Lycian
func lua_Lycian_getter(L *lua.LState) lua.LValue {
	var Lycian = RangeTableToLuaValue(L, unicode.Lycian)
	return Lycian
}

// lua_Lycian_setter 设置 Lycian 字段值
// Lua 用法: obj.Lycian = value
func lua_Lycian_setter(L *lua.LState, index int) int {
	var Lycian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lycian = value
	}
	unicode.Lycian = Lycian
	return 0
}

// lua_Lydian_getter 获取 Lydian 字段值
// Lua 用法: local value = obj.Lydian
func lua_Lydian_getter(L *lua.LState) lua.LValue {
	var Lydian = RangeTableToLuaValue(L, unicode.Lydian)
	return Lydian
}

// lua_Lydian_setter 设置 Lydian 字段值
// Lua 用法: obj.Lydian = value
func lua_Lydian_setter(L *lua.LState, index int) int {
	var Lydian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Lydian = value
	}
	unicode.Lydian = Lydian
	return 0
}

// lua_M_getter 获取 M 字段值
// Lua 用法: local value = obj.M
func lua_M_getter(L *lua.LState) lua.LValue {
	var M = RangeTableToLuaValue(L, unicode.M)
	return M
}

// lua_M_setter 设置 M 字段值
// Lua 用法: obj.M = value
func lua_M_setter(L *lua.LState, index int) int {
	var M *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		M = value
	}
	unicode.M = M
	return 0
}

// lua_Mahajani_getter 获取 Mahajani 字段值
// Lua 用法: local value = obj.Mahajani
func lua_Mahajani_getter(L *lua.LState) lua.LValue {
	var Mahajani = RangeTableToLuaValue(L, unicode.Mahajani)
	return Mahajani
}

// lua_Mahajani_setter 设置 Mahajani 字段值
// Lua 用法: obj.Mahajani = value
func lua_Mahajani_setter(L *lua.LState, index int) int {
	var Mahajani *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Mahajani = value
	}
	unicode.Mahajani = Mahajani
	return 0
}

// lua_Makasar_getter 获取 Makasar 字段值
// Lua 用法: local value = obj.Makasar
func lua_Makasar_getter(L *lua.LState) lua.LValue {
	var Makasar = RangeTableToLuaValue(L, unicode.Makasar)
	return Makasar
}

// lua_Makasar_setter 设置 Makasar 字段值
// Lua 用法: obj.Makasar = value
func lua_Makasar_setter(L *lua.LState, index int) int {
	var Makasar *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Makasar = value
	}
	unicode.Makasar = Makasar
	return 0
}

// lua_Malayalam_getter 获取 Malayalam 字段值
// Lua 用法: local value = obj.Malayalam
func lua_Malayalam_getter(L *lua.LState) lua.LValue {
	var Malayalam = RangeTableToLuaValue(L, unicode.Malayalam)
	return Malayalam
}

// lua_Malayalam_setter 设置 Malayalam 字段值
// Lua 用法: obj.Malayalam = value
func lua_Malayalam_setter(L *lua.LState, index int) int {
	var Malayalam *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Malayalam = value
	}
	unicode.Malayalam = Malayalam
	return 0
}

// lua_Mandaic_getter 获取 Mandaic 字段值
// Lua 用法: local value = obj.Mandaic
func lua_Mandaic_getter(L *lua.LState) lua.LValue {
	var Mandaic = RangeTableToLuaValue(L, unicode.Mandaic)
	return Mandaic
}

// lua_Mandaic_setter 设置 Mandaic 字段值
// Lua 用法: obj.Mandaic = value
func lua_Mandaic_setter(L *lua.LState, index int) int {
	var Mandaic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Mandaic = value
	}
	unicode.Mandaic = Mandaic
	return 0
}

// lua_Manichaean_getter 获取 Manichaean 字段值
// Lua 用法: local value = obj.Manichaean
func lua_Manichaean_getter(L *lua.LState) lua.LValue {
	var Manichaean = RangeTableToLuaValue(L, unicode.Manichaean)
	return Manichaean
}

// lua_Manichaean_setter 设置 Manichaean 字段值
// Lua 用法: obj.Manichaean = value
func lua_Manichaean_setter(L *lua.LState, index int) int {
	var Manichaean *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Manichaean = value
	}
	unicode.Manichaean = Manichaean
	return 0
}

// lua_Marchen_getter 获取 Marchen 字段值
// Lua 用法: local value = obj.Marchen
func lua_Marchen_getter(L *lua.LState) lua.LValue {
	var Marchen = RangeTableToLuaValue(L, unicode.Marchen)
	return Marchen
}

// lua_Marchen_setter 设置 Marchen 字段值
// Lua 用法: obj.Marchen = value
func lua_Marchen_setter(L *lua.LState, index int) int {
	var Marchen *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Marchen = value
	}
	unicode.Marchen = Marchen
	return 0
}

// lua_Mark_getter 获取 Mark 字段值
// Lua 用法: local value = obj.Mark
func lua_Mark_getter(L *lua.LState) lua.LValue {
	var Mark = RangeTableToLuaValue(L, unicode.Mark)
	return Mark
}

// lua_Mark_setter 设置 Mark 字段值
// Lua 用法: obj.Mark = value
func lua_Mark_setter(L *lua.LState, index int) int {
	var Mark *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Mark = value
	}
	unicode.Mark = Mark
	return 0
}

// lua_Masaram_Gondi_getter 获取 Masaram_Gondi 字段值
// Lua 用法: local value = obj.Masaram_Gondi
func lua_Masaram_Gondi_getter(L *lua.LState) lua.LValue {
	var Masaram_Gondi = RangeTableToLuaValue(L, unicode.Masaram_Gondi)
	return Masaram_Gondi
}

// lua_Masaram_Gondi_setter 设置 Masaram_Gondi 字段值
// Lua 用法: obj.Masaram_Gondi = value
func lua_Masaram_Gondi_setter(L *lua.LState, index int) int {
	var Masaram_Gondi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Masaram_Gondi = value
	}
	unicode.Masaram_Gondi = Masaram_Gondi
	return 0
}

// lua_Mc_getter 获取 Mc 字段值
// Lua 用法: local value = obj.Mc
func lua_Mc_getter(L *lua.LState) lua.LValue {
	var Mc = RangeTableToLuaValue(L, unicode.Mc)
	return Mc
}

// lua_Mc_setter 设置 Mc 字段值
// Lua 用法: obj.Mc = value
func lua_Mc_setter(L *lua.LState, index int) int {
	var Mc *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Mc = value
	}
	unicode.Mc = Mc
	return 0
}

// lua_Me_getter 获取 Me 字段值
// Lua 用法: local value = obj.Me
func lua_Me_getter(L *lua.LState) lua.LValue {
	var Me = RangeTableToLuaValue(L, unicode.Me)
	return Me
}

// lua_Me_setter 设置 Me 字段值
// Lua 用法: obj.Me = value
func lua_Me_setter(L *lua.LState, index int) int {
	var Me *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Me = value
	}
	unicode.Me = Me
	return 0
}

// lua_Medefaidrin_getter 获取 Medefaidrin 字段值
// Lua 用法: local value = obj.Medefaidrin
func lua_Medefaidrin_getter(L *lua.LState) lua.LValue {
	var Medefaidrin = RangeTableToLuaValue(L, unicode.Medefaidrin)
	return Medefaidrin
}

// lua_Medefaidrin_setter 设置 Medefaidrin 字段值
// Lua 用法: obj.Medefaidrin = value
func lua_Medefaidrin_setter(L *lua.LState, index int) int {
	var Medefaidrin *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Medefaidrin = value
	}
	unicode.Medefaidrin = Medefaidrin
	return 0
}

// lua_Meetei_Mayek_getter 获取 Meetei_Mayek 字段值
// Lua 用法: local value = obj.Meetei_Mayek
func lua_Meetei_Mayek_getter(L *lua.LState) lua.LValue {
	var Meetei_Mayek = RangeTableToLuaValue(L, unicode.Meetei_Mayek)
	return Meetei_Mayek
}

// lua_Meetei_Mayek_setter 设置 Meetei_Mayek 字段值
// Lua 用法: obj.Meetei_Mayek = value
func lua_Meetei_Mayek_setter(L *lua.LState, index int) int {
	var Meetei_Mayek *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Meetei_Mayek = value
	}
	unicode.Meetei_Mayek = Meetei_Mayek
	return 0
}

// lua_Mende_Kikakui_getter 获取 Mende_Kikakui 字段值
// Lua 用法: local value = obj.Mende_Kikakui
func lua_Mende_Kikakui_getter(L *lua.LState) lua.LValue {
	var Mende_Kikakui = RangeTableToLuaValue(L, unicode.Mende_Kikakui)
	return Mende_Kikakui
}

// lua_Mende_Kikakui_setter 设置 Mende_Kikakui 字段值
// Lua 用法: obj.Mende_Kikakui = value
func lua_Mende_Kikakui_setter(L *lua.LState, index int) int {
	var Mende_Kikakui *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Mende_Kikakui = value
	}
	unicode.Mende_Kikakui = Mende_Kikakui
	return 0
}

// lua_Meroitic_Cursive_getter 获取 Meroitic_Cursive 字段值
// Lua 用法: local value = obj.Meroitic_Cursive
func lua_Meroitic_Cursive_getter(L *lua.LState) lua.LValue {
	var Meroitic_Cursive = RangeTableToLuaValue(L, unicode.Meroitic_Cursive)
	return Meroitic_Cursive
}

// lua_Meroitic_Cursive_setter 设置 Meroitic_Cursive 字段值
// Lua 用法: obj.Meroitic_Cursive = value
func lua_Meroitic_Cursive_setter(L *lua.LState, index int) int {
	var Meroitic_Cursive *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Meroitic_Cursive = value
	}
	unicode.Meroitic_Cursive = Meroitic_Cursive
	return 0
}

// lua_Meroitic_Hieroglyphs_getter 获取 Meroitic_Hieroglyphs 字段值
// Lua 用法: local value = obj.Meroitic_Hieroglyphs
func lua_Meroitic_Hieroglyphs_getter(L *lua.LState) lua.LValue {
	var Meroitic_Hieroglyphs = RangeTableToLuaValue(L, unicode.Meroitic_Hieroglyphs)
	return Meroitic_Hieroglyphs
}

// lua_Meroitic_Hieroglyphs_setter 设置 Meroitic_Hieroglyphs 字段值
// Lua 用法: obj.Meroitic_Hieroglyphs = value
func lua_Meroitic_Hieroglyphs_setter(L *lua.LState, index int) int {
	var Meroitic_Hieroglyphs *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Meroitic_Hieroglyphs = value
	}
	unicode.Meroitic_Hieroglyphs = Meroitic_Hieroglyphs
	return 0
}

// lua_Miao_getter 获取 Miao 字段值
// Lua 用法: local value = obj.Miao
func lua_Miao_getter(L *lua.LState) lua.LValue {
	var Miao = RangeTableToLuaValue(L, unicode.Miao)
	return Miao
}

// lua_Miao_setter 设置 Miao 字段值
// Lua 用法: obj.Miao = value
func lua_Miao_setter(L *lua.LState, index int) int {
	var Miao *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Miao = value
	}
	unicode.Miao = Miao
	return 0
}

// lua_Mn_getter 获取 Mn 字段值
// Lua 用法: local value = obj.Mn
func lua_Mn_getter(L *lua.LState) lua.LValue {
	var Mn = RangeTableToLuaValue(L, unicode.Mn)
	return Mn
}

// lua_Mn_setter 设置 Mn 字段值
// Lua 用法: obj.Mn = value
func lua_Mn_setter(L *lua.LState, index int) int {
	var Mn *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Mn = value
	}
	unicode.Mn = Mn
	return 0
}

// lua_Modi_getter 获取 Modi 字段值
// Lua 用法: local value = obj.Modi
func lua_Modi_getter(L *lua.LState) lua.LValue {
	var Modi = RangeTableToLuaValue(L, unicode.Modi)
	return Modi
}

// lua_Modi_setter 设置 Modi 字段值
// Lua 用法: obj.Modi = value
func lua_Modi_setter(L *lua.LState, index int) int {
	var Modi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Modi = value
	}
	unicode.Modi = Modi
	return 0
}

// lua_Mongolian_getter 获取 Mongolian 字段值
// Lua 用法: local value = obj.Mongolian
func lua_Mongolian_getter(L *lua.LState) lua.LValue {
	var Mongolian = RangeTableToLuaValue(L, unicode.Mongolian)
	return Mongolian
}

// lua_Mongolian_setter 设置 Mongolian 字段值
// Lua 用法: obj.Mongolian = value
func lua_Mongolian_setter(L *lua.LState, index int) int {
	var Mongolian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Mongolian = value
	}
	unicode.Mongolian = Mongolian
	return 0
}

// lua_Mro_getter 获取 Mro 字段值
// Lua 用法: local value = obj.Mro
func lua_Mro_getter(L *lua.LState) lua.LValue {
	var Mro = RangeTableToLuaValue(L, unicode.Mro)
	return Mro
}

// lua_Mro_setter 设置 Mro 字段值
// Lua 用法: obj.Mro = value
func lua_Mro_setter(L *lua.LState, index int) int {
	var Mro *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Mro = value
	}
	unicode.Mro = Mro
	return 0
}

// lua_Multani_getter 获取 Multani 字段值
// Lua 用法: local value = obj.Multani
func lua_Multani_getter(L *lua.LState) lua.LValue {
	var Multani = RangeTableToLuaValue(L, unicode.Multani)
	return Multani
}

// lua_Multani_setter 设置 Multani 字段值
// Lua 用法: obj.Multani = value
func lua_Multani_setter(L *lua.LState, index int) int {
	var Multani *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Multani = value
	}
	unicode.Multani = Multani
	return 0
}

// lua_Myanmar_getter 获取 Myanmar 字段值
// Lua 用法: local value = obj.Myanmar
func lua_Myanmar_getter(L *lua.LState) lua.LValue {
	var Myanmar = RangeTableToLuaValue(L, unicode.Myanmar)
	return Myanmar
}

// lua_Myanmar_setter 设置 Myanmar 字段值
// Lua 用法: obj.Myanmar = value
func lua_Myanmar_setter(L *lua.LState, index int) int {
	var Myanmar *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Myanmar = value
	}
	unicode.Myanmar = Myanmar
	return 0
}

// lua_N_getter 获取 N 字段值
// Lua 用法: local value = obj.N
func lua_N_getter(L *lua.LState) lua.LValue {
	var N = RangeTableToLuaValue(L, unicode.N)
	return N
}

// lua_N_setter 设置 N 字段值
// Lua 用法: obj.N = value
func lua_N_setter(L *lua.LState, index int) int {
	var N *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		N = value
	}
	unicode.N = N
	return 0
}

// lua_Nabataean_getter 获取 Nabataean 字段值
// Lua 用法: local value = obj.Nabataean
func lua_Nabataean_getter(L *lua.LState) lua.LValue {
	var Nabataean = RangeTableToLuaValue(L, unicode.Nabataean)
	return Nabataean
}

// lua_Nabataean_setter 设置 Nabataean 字段值
// Lua 用法: obj.Nabataean = value
func lua_Nabataean_setter(L *lua.LState, index int) int {
	var Nabataean *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Nabataean = value
	}
	unicode.Nabataean = Nabataean
	return 0
}

// lua_Nag_Mundari_getter 获取 Nag_Mundari 字段值
// Lua 用法: local value = obj.Nag_Mundari
func lua_Nag_Mundari_getter(L *lua.LState) lua.LValue {
	var Nag_Mundari = RangeTableToLuaValue(L, unicode.Nag_Mundari)
	return Nag_Mundari
}

// lua_Nag_Mundari_setter 设置 Nag_Mundari 字段值
// Lua 用法: obj.Nag_Mundari = value
func lua_Nag_Mundari_setter(L *lua.LState, index int) int {
	var Nag_Mundari *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Nag_Mundari = value
	}
	unicode.Nag_Mundari = Nag_Mundari
	return 0
}

// lua_Nandinagari_getter 获取 Nandinagari 字段值
// Lua 用法: local value = obj.Nandinagari
func lua_Nandinagari_getter(L *lua.LState) lua.LValue {
	var Nandinagari = RangeTableToLuaValue(L, unicode.Nandinagari)
	return Nandinagari
}

// lua_Nandinagari_setter 设置 Nandinagari 字段值
// Lua 用法: obj.Nandinagari = value
func lua_Nandinagari_setter(L *lua.LState, index int) int {
	var Nandinagari *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Nandinagari = value
	}
	unicode.Nandinagari = Nandinagari
	return 0
}

// lua_Nd_getter 获取 Nd 字段值
// Lua 用法: local value = obj.Nd
func lua_Nd_getter(L *lua.LState) lua.LValue {
	var Nd = RangeTableToLuaValue(L, unicode.Nd)
	return Nd
}

// lua_Nd_setter 设置 Nd 字段值
// Lua 用法: obj.Nd = value
func lua_Nd_setter(L *lua.LState, index int) int {
	var Nd *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Nd = value
	}
	unicode.Nd = Nd
	return 0
}

// lua_New_Tai_Lue_getter 获取 New_Tai_Lue 字段值
// Lua 用法: local value = obj.New_Tai_Lue
func lua_New_Tai_Lue_getter(L *lua.LState) lua.LValue {
	var New_Tai_Lue = RangeTableToLuaValue(L, unicode.New_Tai_Lue)
	return New_Tai_Lue
}

// lua_New_Tai_Lue_setter 设置 New_Tai_Lue 字段值
// Lua 用法: obj.New_Tai_Lue = value
func lua_New_Tai_Lue_setter(L *lua.LState, index int) int {
	var New_Tai_Lue *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		New_Tai_Lue = value
	}
	unicode.New_Tai_Lue = New_Tai_Lue
	return 0
}

// lua_Newa_getter 获取 Newa 字段值
// Lua 用法: local value = obj.Newa
func lua_Newa_getter(L *lua.LState) lua.LValue {
	var Newa = RangeTableToLuaValue(L, unicode.Newa)
	return Newa
}

// lua_Newa_setter 设置 Newa 字段值
// Lua 用法: obj.Newa = value
func lua_Newa_setter(L *lua.LState, index int) int {
	var Newa *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Newa = value
	}
	unicode.Newa = Newa
	return 0
}

// lua_Nko_getter 获取 Nko 字段值
// Lua 用法: local value = obj.Nko
func lua_Nko_getter(L *lua.LState) lua.LValue {
	var Nko = RangeTableToLuaValue(L, unicode.Nko)
	return Nko
}

// lua_Nko_setter 设置 Nko 字段值
// Lua 用法: obj.Nko = value
func lua_Nko_setter(L *lua.LState, index int) int {
	var Nko *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Nko = value
	}
	unicode.Nko = Nko
	return 0
}

// lua_Nl_getter 获取 Nl 字段值
// Lua 用法: local value = obj.Nl
func lua_Nl_getter(L *lua.LState) lua.LValue {
	var Nl = RangeTableToLuaValue(L, unicode.Nl)
	return Nl
}

// lua_Nl_setter 设置 Nl 字段值
// Lua 用法: obj.Nl = value
func lua_Nl_setter(L *lua.LState, index int) int {
	var Nl *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Nl = value
	}
	unicode.Nl = Nl
	return 0
}

// lua_No_getter 获取 No 字段值
// Lua 用法: local value = obj.No
func lua_No_getter(L *lua.LState) lua.LValue {
	var No = RangeTableToLuaValue(L, unicode.No)
	return No
}

// lua_No_setter 设置 No 字段值
// Lua 用法: obj.No = value
func lua_No_setter(L *lua.LState, index int) int {
	var No *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		No = value
	}
	unicode.No = No
	return 0
}

// lua_Noncharacter_Code_Point_getter 获取 Noncharacter_Code_Point 字段值
// Lua 用法: local value = obj.Noncharacter_Code_Point
func lua_Noncharacter_Code_Point_getter(L *lua.LState) lua.LValue {
	var Noncharacter_Code_Point = RangeTableToLuaValue(L, unicode.Noncharacter_Code_Point)
	return Noncharacter_Code_Point
}

// lua_Noncharacter_Code_Point_setter 设置 Noncharacter_Code_Point 字段值
// Lua 用法: obj.Noncharacter_Code_Point = value
func lua_Noncharacter_Code_Point_setter(L *lua.LState, index int) int {
	var Noncharacter_Code_Point *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Noncharacter_Code_Point = value
	}
	unicode.Noncharacter_Code_Point = Noncharacter_Code_Point
	return 0
}

// lua_Number_getter 获取 Number 字段值
// Lua 用法: local value = obj.Number
func lua_Number_getter(L *lua.LState) lua.LValue {
	var Number = RangeTableToLuaValue(L, unicode.Number)
	return Number
}

// lua_Number_setter 设置 Number 字段值
// Lua 用法: obj.Number = value
func lua_Number_setter(L *lua.LState, index int) int {
	var Number *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Number = value
	}
	unicode.Number = Number
	return 0
}

// lua_Nushu_getter 获取 Nushu 字段值
// Lua 用法: local value = obj.Nushu
func lua_Nushu_getter(L *lua.LState) lua.LValue {
	var Nushu = RangeTableToLuaValue(L, unicode.Nushu)
	return Nushu
}

// lua_Nushu_setter 设置 Nushu 字段值
// Lua 用法: obj.Nushu = value
func lua_Nushu_setter(L *lua.LState, index int) int {
	var Nushu *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Nushu = value
	}
	unicode.Nushu = Nushu
	return 0
}

// lua_Nyiakeng_Puachue_Hmong_getter 获取 Nyiakeng_Puachue_Hmong 字段值
// Lua 用法: local value = obj.Nyiakeng_Puachue_Hmong
func lua_Nyiakeng_Puachue_Hmong_getter(L *lua.LState) lua.LValue {
	var Nyiakeng_Puachue_Hmong = RangeTableToLuaValue(L, unicode.Nyiakeng_Puachue_Hmong)
	return Nyiakeng_Puachue_Hmong
}

// lua_Nyiakeng_Puachue_Hmong_setter 设置 Nyiakeng_Puachue_Hmong 字段值
// Lua 用法: obj.Nyiakeng_Puachue_Hmong = value
func lua_Nyiakeng_Puachue_Hmong_setter(L *lua.LState, index int) int {
	var Nyiakeng_Puachue_Hmong *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Nyiakeng_Puachue_Hmong = value
	}
	unicode.Nyiakeng_Puachue_Hmong = Nyiakeng_Puachue_Hmong
	return 0
}

// lua_Ogham_getter 获取 Ogham 字段值
// Lua 用法: local value = obj.Ogham
func lua_Ogham_getter(L *lua.LState) lua.LValue {
	var Ogham = RangeTableToLuaValue(L, unicode.Ogham)
	return Ogham
}

// lua_Ogham_setter 设置 Ogham 字段值
// Lua 用法: obj.Ogham = value
func lua_Ogham_setter(L *lua.LState, index int) int {
	var Ogham *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Ogham = value
	}
	unicode.Ogham = Ogham
	return 0
}

// lua_Ol_Chiki_getter 获取 Ol_Chiki 字段值
// Lua 用法: local value = obj.Ol_Chiki
func lua_Ol_Chiki_getter(L *lua.LState) lua.LValue {
	var Ol_Chiki = RangeTableToLuaValue(L, unicode.Ol_Chiki)
	return Ol_Chiki
}

// lua_Ol_Chiki_setter 设置 Ol_Chiki 字段值
// Lua 用法: obj.Ol_Chiki = value
func lua_Ol_Chiki_setter(L *lua.LState, index int) int {
	var Ol_Chiki *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Ol_Chiki = value
	}
	unicode.Ol_Chiki = Ol_Chiki
	return 0
}

// lua_Old_Hungarian_getter 获取 Old_Hungarian 字段值
// Lua 用法: local value = obj.Old_Hungarian
func lua_Old_Hungarian_getter(L *lua.LState) lua.LValue {
	var Old_Hungarian = RangeTableToLuaValue(L, unicode.Old_Hungarian)
	return Old_Hungarian
}

// lua_Old_Hungarian_setter 设置 Old_Hungarian 字段值
// Lua 用法: obj.Old_Hungarian = value
func lua_Old_Hungarian_setter(L *lua.LState, index int) int {
	var Old_Hungarian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_Hungarian = value
	}
	unicode.Old_Hungarian = Old_Hungarian
	return 0
}

// lua_Old_Italic_getter 获取 Old_Italic 字段值
// Lua 用法: local value = obj.Old_Italic
func lua_Old_Italic_getter(L *lua.LState) lua.LValue {
	var Old_Italic = RangeTableToLuaValue(L, unicode.Old_Italic)
	return Old_Italic
}

// lua_Old_Italic_setter 设置 Old_Italic 字段值
// Lua 用法: obj.Old_Italic = value
func lua_Old_Italic_setter(L *lua.LState, index int) int {
	var Old_Italic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_Italic = value
	}
	unicode.Old_Italic = Old_Italic
	return 0
}

// lua_Old_North_Arabian_getter 获取 Old_North_Arabian 字段值
// Lua 用法: local value = obj.Old_North_Arabian
func lua_Old_North_Arabian_getter(L *lua.LState) lua.LValue {
	var Old_North_Arabian = RangeTableToLuaValue(L, unicode.Old_North_Arabian)
	return Old_North_Arabian
}

// lua_Old_North_Arabian_setter 设置 Old_North_Arabian 字段值
// Lua 用法: obj.Old_North_Arabian = value
func lua_Old_North_Arabian_setter(L *lua.LState, index int) int {
	var Old_North_Arabian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_North_Arabian = value
	}
	unicode.Old_North_Arabian = Old_North_Arabian
	return 0
}

// lua_Old_Permic_getter 获取 Old_Permic 字段值
// Lua 用法: local value = obj.Old_Permic
func lua_Old_Permic_getter(L *lua.LState) lua.LValue {
	var Old_Permic = RangeTableToLuaValue(L, unicode.Old_Permic)
	return Old_Permic
}

// lua_Old_Permic_setter 设置 Old_Permic 字段值
// Lua 用法: obj.Old_Permic = value
func lua_Old_Permic_setter(L *lua.LState, index int) int {
	var Old_Permic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_Permic = value
	}
	unicode.Old_Permic = Old_Permic
	return 0
}

// lua_Old_Persian_getter 获取 Old_Persian 字段值
// Lua 用法: local value = obj.Old_Persian
func lua_Old_Persian_getter(L *lua.LState) lua.LValue {
	var Old_Persian = RangeTableToLuaValue(L, unicode.Old_Persian)
	return Old_Persian
}

// lua_Old_Persian_setter 设置 Old_Persian 字段值
// Lua 用法: obj.Old_Persian = value
func lua_Old_Persian_setter(L *lua.LState, index int) int {
	var Old_Persian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_Persian = value
	}
	unicode.Old_Persian = Old_Persian
	return 0
}

// lua_Old_Sogdian_getter 获取 Old_Sogdian 字段值
// Lua 用法: local value = obj.Old_Sogdian
func lua_Old_Sogdian_getter(L *lua.LState) lua.LValue {
	var Old_Sogdian = RangeTableToLuaValue(L, unicode.Old_Sogdian)
	return Old_Sogdian
}

// lua_Old_Sogdian_setter 设置 Old_Sogdian 字段值
// Lua 用法: obj.Old_Sogdian = value
func lua_Old_Sogdian_setter(L *lua.LState, index int) int {
	var Old_Sogdian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_Sogdian = value
	}
	unicode.Old_Sogdian = Old_Sogdian
	return 0
}

// lua_Old_South_Arabian_getter 获取 Old_South_Arabian 字段值
// Lua 用法: local value = obj.Old_South_Arabian
func lua_Old_South_Arabian_getter(L *lua.LState) lua.LValue {
	var Old_South_Arabian = RangeTableToLuaValue(L, unicode.Old_South_Arabian)
	return Old_South_Arabian
}

// lua_Old_South_Arabian_setter 设置 Old_South_Arabian 字段值
// Lua 用法: obj.Old_South_Arabian = value
func lua_Old_South_Arabian_setter(L *lua.LState, index int) int {
	var Old_South_Arabian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_South_Arabian = value
	}
	unicode.Old_South_Arabian = Old_South_Arabian
	return 0
}

// lua_Old_Turkic_getter 获取 Old_Turkic 字段值
// Lua 用法: local value = obj.Old_Turkic
func lua_Old_Turkic_getter(L *lua.LState) lua.LValue {
	var Old_Turkic = RangeTableToLuaValue(L, unicode.Old_Turkic)
	return Old_Turkic
}

// lua_Old_Turkic_setter 设置 Old_Turkic 字段值
// Lua 用法: obj.Old_Turkic = value
func lua_Old_Turkic_setter(L *lua.LState, index int) int {
	var Old_Turkic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_Turkic = value
	}
	unicode.Old_Turkic = Old_Turkic
	return 0
}

// lua_Old_Uyghur_getter 获取 Old_Uyghur 字段值
// Lua 用法: local value = obj.Old_Uyghur
func lua_Old_Uyghur_getter(L *lua.LState) lua.LValue {
	var Old_Uyghur = RangeTableToLuaValue(L, unicode.Old_Uyghur)
	return Old_Uyghur
}

// lua_Old_Uyghur_setter 设置 Old_Uyghur 字段值
// Lua 用法: obj.Old_Uyghur = value
func lua_Old_Uyghur_setter(L *lua.LState, index int) int {
	var Old_Uyghur *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Old_Uyghur = value
	}
	unicode.Old_Uyghur = Old_Uyghur
	return 0
}

// lua_Oriya_getter 获取 Oriya 字段值
// Lua 用法: local value = obj.Oriya
func lua_Oriya_getter(L *lua.LState) lua.LValue {
	var Oriya = RangeTableToLuaValue(L, unicode.Oriya)
	return Oriya
}

// lua_Oriya_setter 设置 Oriya 字段值
// Lua 用法: obj.Oriya = value
func lua_Oriya_setter(L *lua.LState, index int) int {
	var Oriya *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Oriya = value
	}
	unicode.Oriya = Oriya
	return 0
}

// lua_Osage_getter 获取 Osage 字段值
// Lua 用法: local value = obj.Osage
func lua_Osage_getter(L *lua.LState) lua.LValue {
	var Osage = RangeTableToLuaValue(L, unicode.Osage)
	return Osage
}

// lua_Osage_setter 设置 Osage 字段值
// Lua 用法: obj.Osage = value
func lua_Osage_setter(L *lua.LState, index int) int {
	var Osage *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Osage = value
	}
	unicode.Osage = Osage
	return 0
}

// lua_Osmanya_getter 获取 Osmanya 字段值
// Lua 用法: local value = obj.Osmanya
func lua_Osmanya_getter(L *lua.LState) lua.LValue {
	var Osmanya = RangeTableToLuaValue(L, unicode.Osmanya)
	return Osmanya
}

// lua_Osmanya_setter 设置 Osmanya 字段值
// Lua 用法: obj.Osmanya = value
func lua_Osmanya_setter(L *lua.LState, index int) int {
	var Osmanya *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Osmanya = value
	}
	unicode.Osmanya = Osmanya
	return 0
}

// lua_Other_getter 获取 Other 字段值
// Lua 用法: local value = obj.Other
func lua_Other_getter(L *lua.LState) lua.LValue {
	var Other = RangeTableToLuaValue(L, unicode.Other)
	return Other
}

// lua_Other_setter 设置 Other 字段值
// Lua 用法: obj.Other = value
func lua_Other_setter(L *lua.LState, index int) int {
	var Other *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other = value
	}
	unicode.Other = Other
	return 0
}

// lua_Other_Alphabetic_getter 获取 Other_Alphabetic 字段值
// Lua 用法: local value = obj.Other_Alphabetic
func lua_Other_Alphabetic_getter(L *lua.LState) lua.LValue {
	var Other_Alphabetic = RangeTableToLuaValue(L, unicode.Other_Alphabetic)
	return Other_Alphabetic
}

// lua_Other_Alphabetic_setter 设置 Other_Alphabetic 字段值
// Lua 用法: obj.Other_Alphabetic = value
func lua_Other_Alphabetic_setter(L *lua.LState, index int) int {
	var Other_Alphabetic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other_Alphabetic = value
	}
	unicode.Other_Alphabetic = Other_Alphabetic
	return 0
}

// lua_Other_Default_Ignorable_Code_Point_getter 获取 Other_Default_Ignorable_Code_Point 字段值
// Lua 用法: local value = obj.Other_Default_Ignorable_Code_Point
func lua_Other_Default_Ignorable_Code_Point_getter(L *lua.LState) lua.LValue {
	var Other_Default_Ignorable_Code_Point = RangeTableToLuaValue(L, unicode.Other_Default_Ignorable_Code_Point)
	return Other_Default_Ignorable_Code_Point
}

// lua_Other_Default_Ignorable_Code_Point_setter 设置 Other_Default_Ignorable_Code_Point 字段值
// Lua 用法: obj.Other_Default_Ignorable_Code_Point = value
func lua_Other_Default_Ignorable_Code_Point_setter(L *lua.LState, index int) int {
	var Other_Default_Ignorable_Code_Point *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other_Default_Ignorable_Code_Point = value
	}
	unicode.Other_Default_Ignorable_Code_Point = Other_Default_Ignorable_Code_Point
	return 0
}

// lua_Other_Grapheme_Extend_getter 获取 Other_Grapheme_Extend 字段值
// Lua 用法: local value = obj.Other_Grapheme_Extend
func lua_Other_Grapheme_Extend_getter(L *lua.LState) lua.LValue {
	var Other_Grapheme_Extend = RangeTableToLuaValue(L, unicode.Other_Grapheme_Extend)
	return Other_Grapheme_Extend
}

// lua_Other_Grapheme_Extend_setter 设置 Other_Grapheme_Extend 字段值
// Lua 用法: obj.Other_Grapheme_Extend = value
func lua_Other_Grapheme_Extend_setter(L *lua.LState, index int) int {
	var Other_Grapheme_Extend *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other_Grapheme_Extend = value
	}
	unicode.Other_Grapheme_Extend = Other_Grapheme_Extend
	return 0
}

// lua_Other_ID_Continue_getter 获取 Other_ID_Continue 字段值
// Lua 用法: local value = obj.Other_ID_Continue
func lua_Other_ID_Continue_getter(L *lua.LState) lua.LValue {
	var Other_ID_Continue = RangeTableToLuaValue(L, unicode.Other_ID_Continue)
	return Other_ID_Continue
}

// lua_Other_ID_Continue_setter 设置 Other_ID_Continue 字段值
// Lua 用法: obj.Other_ID_Continue = value
func lua_Other_ID_Continue_setter(L *lua.LState, index int) int {
	var Other_ID_Continue *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other_ID_Continue = value
	}
	unicode.Other_ID_Continue = Other_ID_Continue
	return 0
}

// lua_Other_ID_Start_getter 获取 Other_ID_Start 字段值
// Lua 用法: local value = obj.Other_ID_Start
func lua_Other_ID_Start_getter(L *lua.LState) lua.LValue {
	var Other_ID_Start = RangeTableToLuaValue(L, unicode.Other_ID_Start)
	return Other_ID_Start
}

// lua_Other_ID_Start_setter 设置 Other_ID_Start 字段值
// Lua 用法: obj.Other_ID_Start = value
func lua_Other_ID_Start_setter(L *lua.LState, index int) int {
	var Other_ID_Start *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other_ID_Start = value
	}
	unicode.Other_ID_Start = Other_ID_Start
	return 0
}

// lua_Other_Lowercase_getter 获取 Other_Lowercase 字段值
// Lua 用法: local value = obj.Other_Lowercase
func lua_Other_Lowercase_getter(L *lua.LState) lua.LValue {
	var Other_Lowercase = RangeTableToLuaValue(L, unicode.Other_Lowercase)
	return Other_Lowercase
}

// lua_Other_Lowercase_setter 设置 Other_Lowercase 字段值
// Lua 用法: obj.Other_Lowercase = value
func lua_Other_Lowercase_setter(L *lua.LState, index int) int {
	var Other_Lowercase *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other_Lowercase = value
	}
	unicode.Other_Lowercase = Other_Lowercase
	return 0
}

// lua_Other_Math_getter 获取 Other_Math 字段值
// Lua 用法: local value = obj.Other_Math
func lua_Other_Math_getter(L *lua.LState) lua.LValue {
	var Other_Math = RangeTableToLuaValue(L, unicode.Other_Math)
	return Other_Math
}

// lua_Other_Math_setter 设置 Other_Math 字段值
// Lua 用法: obj.Other_Math = value
func lua_Other_Math_setter(L *lua.LState, index int) int {
	var Other_Math *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other_Math = value
	}
	unicode.Other_Math = Other_Math
	return 0
}

// lua_Other_Uppercase_getter 获取 Other_Uppercase 字段值
// Lua 用法: local value = obj.Other_Uppercase
func lua_Other_Uppercase_getter(L *lua.LState) lua.LValue {
	var Other_Uppercase = RangeTableToLuaValue(L, unicode.Other_Uppercase)
	return Other_Uppercase
}

// lua_Other_Uppercase_setter 设置 Other_Uppercase 字段值
// Lua 用法: obj.Other_Uppercase = value
func lua_Other_Uppercase_setter(L *lua.LState, index int) int {
	var Other_Uppercase *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Other_Uppercase = value
	}
	unicode.Other_Uppercase = Other_Uppercase
	return 0
}

// lua_P_getter 获取 P 字段值
// Lua 用法: local value = obj.P
func lua_P_getter(L *lua.LState) lua.LValue {
	var P = RangeTableToLuaValue(L, unicode.P)
	return P
}

// lua_P_setter 设置 P 字段值
// Lua 用法: obj.P = value
func lua_P_setter(L *lua.LState, index int) int {
	var P *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		P = value
	}
	unicode.P = P
	return 0
}

// lua_Pahawh_Hmong_getter 获取 Pahawh_Hmong 字段值
// Lua 用法: local value = obj.Pahawh_Hmong
func lua_Pahawh_Hmong_getter(L *lua.LState) lua.LValue {
	var Pahawh_Hmong = RangeTableToLuaValue(L, unicode.Pahawh_Hmong)
	return Pahawh_Hmong
}

// lua_Pahawh_Hmong_setter 设置 Pahawh_Hmong 字段值
// Lua 用法: obj.Pahawh_Hmong = value
func lua_Pahawh_Hmong_setter(L *lua.LState, index int) int {
	var Pahawh_Hmong *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pahawh_Hmong = value
	}
	unicode.Pahawh_Hmong = Pahawh_Hmong
	return 0
}

// lua_Palmyrene_getter 获取 Palmyrene 字段值
// Lua 用法: local value = obj.Palmyrene
func lua_Palmyrene_getter(L *lua.LState) lua.LValue {
	var Palmyrene = RangeTableToLuaValue(L, unicode.Palmyrene)
	return Palmyrene
}

// lua_Palmyrene_setter 设置 Palmyrene 字段值
// Lua 用法: obj.Palmyrene = value
func lua_Palmyrene_setter(L *lua.LState, index int) int {
	var Palmyrene *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Palmyrene = value
	}
	unicode.Palmyrene = Palmyrene
	return 0
}

// lua_Pattern_Syntax_getter 获取 Pattern_Syntax 字段值
// Lua 用法: local value = obj.Pattern_Syntax
func lua_Pattern_Syntax_getter(L *lua.LState) lua.LValue {
	var Pattern_Syntax = RangeTableToLuaValue(L, unicode.Pattern_Syntax)
	return Pattern_Syntax
}

// lua_Pattern_Syntax_setter 设置 Pattern_Syntax 字段值
// Lua 用法: obj.Pattern_Syntax = value
func lua_Pattern_Syntax_setter(L *lua.LState, index int) int {
	var Pattern_Syntax *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pattern_Syntax = value
	}
	unicode.Pattern_Syntax = Pattern_Syntax
	return 0
}

// lua_Pattern_White_Space_getter 获取 Pattern_White_Space 字段值
// Lua 用法: local value = obj.Pattern_White_Space
func lua_Pattern_White_Space_getter(L *lua.LState) lua.LValue {
	var Pattern_White_Space = RangeTableToLuaValue(L, unicode.Pattern_White_Space)
	return Pattern_White_Space
}

// lua_Pattern_White_Space_setter 设置 Pattern_White_Space 字段值
// Lua 用法: obj.Pattern_White_Space = value
func lua_Pattern_White_Space_setter(L *lua.LState, index int) int {
	var Pattern_White_Space *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pattern_White_Space = value
	}
	unicode.Pattern_White_Space = Pattern_White_Space
	return 0
}

// lua_Pau_Cin_Hau_getter 获取 Pau_Cin_Hau 字段值
// Lua 用法: local value = obj.Pau_Cin_Hau
func lua_Pau_Cin_Hau_getter(L *lua.LState) lua.LValue {
	var Pau_Cin_Hau = RangeTableToLuaValue(L, unicode.Pau_Cin_Hau)
	return Pau_Cin_Hau
}

// lua_Pau_Cin_Hau_setter 设置 Pau_Cin_Hau 字段值
// Lua 用法: obj.Pau_Cin_Hau = value
func lua_Pau_Cin_Hau_setter(L *lua.LState, index int) int {
	var Pau_Cin_Hau *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pau_Cin_Hau = value
	}
	unicode.Pau_Cin_Hau = Pau_Cin_Hau
	return 0
}

// lua_Pc_getter 获取 Pc 字段值
// Lua 用法: local value = obj.Pc
func lua_Pc_getter(L *lua.LState) lua.LValue {
	var Pc = RangeTableToLuaValue(L, unicode.Pc)
	return Pc
}

// lua_Pc_setter 设置 Pc 字段值
// Lua 用法: obj.Pc = value
func lua_Pc_setter(L *lua.LState, index int) int {
	var Pc *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pc = value
	}
	unicode.Pc = Pc
	return 0
}

// lua_Pd_getter 获取 Pd 字段值
// Lua 用法: local value = obj.Pd
func lua_Pd_getter(L *lua.LState) lua.LValue {
	var Pd = RangeTableToLuaValue(L, unicode.Pd)
	return Pd
}

// lua_Pd_setter 设置 Pd 字段值
// Lua 用法: obj.Pd = value
func lua_Pd_setter(L *lua.LState, index int) int {
	var Pd *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pd = value
	}
	unicode.Pd = Pd
	return 0
}

// lua_Pe_getter 获取 Pe 字段值
// Lua 用法: local value = obj.Pe
func lua_Pe_getter(L *lua.LState) lua.LValue {
	var Pe = RangeTableToLuaValue(L, unicode.Pe)
	return Pe
}

// lua_Pe_setter 设置 Pe 字段值
// Lua 用法: obj.Pe = value
func lua_Pe_setter(L *lua.LState, index int) int {
	var Pe *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pe = value
	}
	unicode.Pe = Pe
	return 0
}

// lua_Pf_getter 获取 Pf 字段值
// Lua 用法: local value = obj.Pf
func lua_Pf_getter(L *lua.LState) lua.LValue {
	var Pf = RangeTableToLuaValue(L, unicode.Pf)
	return Pf
}

// lua_Pf_setter 设置 Pf 字段值
// Lua 用法: obj.Pf = value
func lua_Pf_setter(L *lua.LState, index int) int {
	var Pf *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pf = value
	}
	unicode.Pf = Pf
	return 0
}

// lua_Phags_Pa_getter 获取 Phags_Pa 字段值
// Lua 用法: local value = obj.Phags_Pa
func lua_Phags_Pa_getter(L *lua.LState) lua.LValue {
	var Phags_Pa = RangeTableToLuaValue(L, unicode.Phags_Pa)
	return Phags_Pa
}

// lua_Phags_Pa_setter 设置 Phags_Pa 字段值
// Lua 用法: obj.Phags_Pa = value
func lua_Phags_Pa_setter(L *lua.LState, index int) int {
	var Phags_Pa *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Phags_Pa = value
	}
	unicode.Phags_Pa = Phags_Pa
	return 0
}

// lua_Phoenician_getter 获取 Phoenician 字段值
// Lua 用法: local value = obj.Phoenician
func lua_Phoenician_getter(L *lua.LState) lua.LValue {
	var Phoenician = RangeTableToLuaValue(L, unicode.Phoenician)
	return Phoenician
}

// lua_Phoenician_setter 设置 Phoenician 字段值
// Lua 用法: obj.Phoenician = value
func lua_Phoenician_setter(L *lua.LState, index int) int {
	var Phoenician *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Phoenician = value
	}
	unicode.Phoenician = Phoenician
	return 0
}

// lua_Pi_getter 获取 Pi 字段值
// Lua 用法: local value = obj.Pi
func lua_Pi_getter(L *lua.LState) lua.LValue {
	var Pi = RangeTableToLuaValue(L, unicode.Pi)
	return Pi
}

// lua_Pi_setter 设置 Pi 字段值
// Lua 用法: obj.Pi = value
func lua_Pi_setter(L *lua.LState, index int) int {
	var Pi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Pi = value
	}
	unicode.Pi = Pi
	return 0
}

// lua_Po_getter 获取 Po 字段值
// Lua 用法: local value = obj.Po
func lua_Po_getter(L *lua.LState) lua.LValue {
	var Po = RangeTableToLuaValue(L, unicode.Po)
	return Po
}

// lua_Po_setter 设置 Po 字段值
// Lua 用法: obj.Po = value
func lua_Po_setter(L *lua.LState, index int) int {
	var Po *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Po = value
	}
	unicode.Po = Po
	return 0
}

// lua_Prepended_Concatenation_Mark_getter 获取 Prepended_Concatenation_Mark 字段值
// Lua 用法: local value = obj.Prepended_Concatenation_Mark
func lua_Prepended_Concatenation_Mark_getter(L *lua.LState) lua.LValue {
	var Prepended_Concatenation_Mark = RangeTableToLuaValue(L, unicode.Prepended_Concatenation_Mark)
	return Prepended_Concatenation_Mark
}

// lua_Prepended_Concatenation_Mark_setter 设置 Prepended_Concatenation_Mark 字段值
// Lua 用法: obj.Prepended_Concatenation_Mark = value
func lua_Prepended_Concatenation_Mark_setter(L *lua.LState, index int) int {
	var Prepended_Concatenation_Mark *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Prepended_Concatenation_Mark = value
	}
	unicode.Prepended_Concatenation_Mark = Prepended_Concatenation_Mark
	return 0
}

// lua_PrintRanges_getter 获取 PrintRanges 字段值
// Lua 用法: local value = obj.PrintRanges
func lua_PrintRanges_getter(L *lua.LState) lua.LValue {
	var PrintRanges = L.NewTable()
	if len(unicode.PrintRanges) > 0 {
		for _, gv := range unicode.PrintRanges {
			var PrintRanges_item = RangeTableToLuaValue(L, gv)
			PrintRanges.Append(PrintRanges_item)
		}
	}
	return PrintRanges
}

// lua_PrintRanges_setter 设置 PrintRanges 字段值
// Lua 用法: obj.PrintRanges = value
func lua_PrintRanges_setter(L *lua.LState, index int) int {
	var PrintRanges = []*unicode.RangeTable{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv *unicode.RangeTable
			if value := LuaValueToRangeTable(L, tb.RawGetInt(i)); value != nil {
				gv = value
			}
			PrintRanges = append(PrintRanges, gv)
		}
	}
	unicode.PrintRanges = PrintRanges
	return 0
}

// lua_Properties_getter 获取 Properties 字段值
// Lua 用法: local value = obj.Properties
func lua_Properties_getter(L *lua.LState) lua.LValue {
	var Properties = converter.GoGenericToLuaValue(L, unicode.Properties)
	return Properties
}

// lua_Properties_setter 设置 Properties 字段值
// Lua 用法: obj.Properties = value
func lua_Properties_setter(L *lua.LState, index int) int {
	var Properties = converter.LuaValueToGoGeneric[map[string]*unicode.RangeTable](L, L.Get(index))
	unicode.Properties = Properties
	return 0
}

// lua_Ps_getter 获取 Ps 字段值
// Lua 用法: local value = obj.Ps
func lua_Ps_getter(L *lua.LState) lua.LValue {
	var Ps = RangeTableToLuaValue(L, unicode.Ps)
	return Ps
}

// lua_Ps_setter 设置 Ps 字段值
// Lua 用法: obj.Ps = value
func lua_Ps_setter(L *lua.LState, index int) int {
	var Ps *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Ps = value
	}
	unicode.Ps = Ps
	return 0
}

// lua_Psalter_Pahlavi_getter 获取 Psalter_Pahlavi 字段值
// Lua 用法: local value = obj.Psalter_Pahlavi
func lua_Psalter_Pahlavi_getter(L *lua.LState) lua.LValue {
	var Psalter_Pahlavi = RangeTableToLuaValue(L, unicode.Psalter_Pahlavi)
	return Psalter_Pahlavi
}

// lua_Psalter_Pahlavi_setter 设置 Psalter_Pahlavi 字段值
// Lua 用法: obj.Psalter_Pahlavi = value
func lua_Psalter_Pahlavi_setter(L *lua.LState, index int) int {
	var Psalter_Pahlavi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Psalter_Pahlavi = value
	}
	unicode.Psalter_Pahlavi = Psalter_Pahlavi
	return 0
}

// lua_Punct_getter 获取 Punct 字段值
// Lua 用法: local value = obj.Punct
func lua_Punct_getter(L *lua.LState) lua.LValue {
	var Punct = RangeTableToLuaValue(L, unicode.Punct)
	return Punct
}

// lua_Punct_setter 设置 Punct 字段值
// Lua 用法: obj.Punct = value
func lua_Punct_setter(L *lua.LState, index int) int {
	var Punct *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Punct = value
	}
	unicode.Punct = Punct
	return 0
}

// lua_Quotation_Mark_getter 获取 Quotation_Mark 字段值
// Lua 用法: local value = obj.Quotation_Mark
func lua_Quotation_Mark_getter(L *lua.LState) lua.LValue {
	var Quotation_Mark = RangeTableToLuaValue(L, unicode.Quotation_Mark)
	return Quotation_Mark
}

// lua_Quotation_Mark_setter 设置 Quotation_Mark 字段值
// Lua 用法: obj.Quotation_Mark = value
func lua_Quotation_Mark_setter(L *lua.LState, index int) int {
	var Quotation_Mark *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Quotation_Mark = value
	}
	unicode.Quotation_Mark = Quotation_Mark
	return 0
}

// lua_Radical_getter 获取 Radical 字段值
// Lua 用法: local value = obj.Radical
func lua_Radical_getter(L *lua.LState) lua.LValue {
	var Radical = RangeTableToLuaValue(L, unicode.Radical)
	return Radical
}

// lua_Radical_setter 设置 Radical 字段值
// Lua 用法: obj.Radical = value
func lua_Radical_setter(L *lua.LState, index int) int {
	var Radical *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Radical = value
	}
	unicode.Radical = Radical
	return 0
}

// lua_Regional_Indicator_getter 获取 Regional_Indicator 字段值
// Lua 用法: local value = obj.Regional_Indicator
func lua_Regional_Indicator_getter(L *lua.LState) lua.LValue {
	var Regional_Indicator = RangeTableToLuaValue(L, unicode.Regional_Indicator)
	return Regional_Indicator
}

// lua_Regional_Indicator_setter 设置 Regional_Indicator 字段值
// Lua 用法: obj.Regional_Indicator = value
func lua_Regional_Indicator_setter(L *lua.LState, index int) int {
	var Regional_Indicator *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Regional_Indicator = value
	}
	unicode.Regional_Indicator = Regional_Indicator
	return 0
}

// lua_Rejang_getter 获取 Rejang 字段值
// Lua 用法: local value = obj.Rejang
func lua_Rejang_getter(L *lua.LState) lua.LValue {
	var Rejang = RangeTableToLuaValue(L, unicode.Rejang)
	return Rejang
}

// lua_Rejang_setter 设置 Rejang 字段值
// Lua 用法: obj.Rejang = value
func lua_Rejang_setter(L *lua.LState, index int) int {
	var Rejang *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Rejang = value
	}
	unicode.Rejang = Rejang
	return 0
}

// lua_Runic_getter 获取 Runic 字段值
// Lua 用法: local value = obj.Runic
func lua_Runic_getter(L *lua.LState) lua.LValue {
	var Runic = RangeTableToLuaValue(L, unicode.Runic)
	return Runic
}

// lua_Runic_setter 设置 Runic 字段值
// Lua 用法: obj.Runic = value
func lua_Runic_setter(L *lua.LState, index int) int {
	var Runic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Runic = value
	}
	unicode.Runic = Runic
	return 0
}

// lua_S_getter 获取 S 字段值
// Lua 用法: local value = obj.S
func lua_S_getter(L *lua.LState) lua.LValue {
	var S = RangeTableToLuaValue(L, unicode.S)
	return S
}

// lua_S_setter 设置 S 字段值
// Lua 用法: obj.S = value
func lua_S_setter(L *lua.LState, index int) int {
	var S *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		S = value
	}
	unicode.S = S
	return 0
}

// lua_STerm_getter 获取 STerm 字段值
// Lua 用法: local value = obj.STerm
func lua_STerm_getter(L *lua.LState) lua.LValue {
	var STerm = RangeTableToLuaValue(L, unicode.STerm)
	return STerm
}

// lua_STerm_setter 设置 STerm 字段值
// Lua 用法: obj.STerm = value
func lua_STerm_setter(L *lua.LState, index int) int {
	var STerm *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		STerm = value
	}
	unicode.STerm = STerm
	return 0
}

// lua_Samaritan_getter 获取 Samaritan 字段值
// Lua 用法: local value = obj.Samaritan
func lua_Samaritan_getter(L *lua.LState) lua.LValue {
	var Samaritan = RangeTableToLuaValue(L, unicode.Samaritan)
	return Samaritan
}

// lua_Samaritan_setter 设置 Samaritan 字段值
// Lua 用法: obj.Samaritan = value
func lua_Samaritan_setter(L *lua.LState, index int) int {
	var Samaritan *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Samaritan = value
	}
	unicode.Samaritan = Samaritan
	return 0
}

// lua_Saurashtra_getter 获取 Saurashtra 字段值
// Lua 用法: local value = obj.Saurashtra
func lua_Saurashtra_getter(L *lua.LState) lua.LValue {
	var Saurashtra = RangeTableToLuaValue(L, unicode.Saurashtra)
	return Saurashtra
}

// lua_Saurashtra_setter 设置 Saurashtra 字段值
// Lua 用法: obj.Saurashtra = value
func lua_Saurashtra_setter(L *lua.LState, index int) int {
	var Saurashtra *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Saurashtra = value
	}
	unicode.Saurashtra = Saurashtra
	return 0
}

// lua_Sc_getter 获取 Sc 字段值
// Lua 用法: local value = obj.Sc
func lua_Sc_getter(L *lua.LState) lua.LValue {
	var Sc = RangeTableToLuaValue(L, unicode.Sc)
	return Sc
}

// lua_Sc_setter 设置 Sc 字段值
// Lua 用法: obj.Sc = value
func lua_Sc_setter(L *lua.LState, index int) int {
	var Sc *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sc = value
	}
	unicode.Sc = Sc
	return 0
}

// lua_Scripts_getter 获取 Scripts 字段值
// Lua 用法: local value = obj.Scripts
func lua_Scripts_getter(L *lua.LState) lua.LValue {
	var Scripts = converter.GoGenericToLuaValue(L, unicode.Scripts)
	return Scripts
}

// lua_Scripts_setter 设置 Scripts 字段值
// Lua 用法: obj.Scripts = value
func lua_Scripts_setter(L *lua.LState, index int) int {
	var Scripts = converter.LuaValueToGoGeneric[map[string]*unicode.RangeTable](L, L.Get(index))
	unicode.Scripts = Scripts
	return 0
}

// lua_Sentence_Terminal_getter 获取 Sentence_Terminal 字段值
// Lua 用法: local value = obj.Sentence_Terminal
func lua_Sentence_Terminal_getter(L *lua.LState) lua.LValue {
	var Sentence_Terminal = RangeTableToLuaValue(L, unicode.Sentence_Terminal)
	return Sentence_Terminal
}

// lua_Sentence_Terminal_setter 设置 Sentence_Terminal 字段值
// Lua 用法: obj.Sentence_Terminal = value
func lua_Sentence_Terminal_setter(L *lua.LState, index int) int {
	var Sentence_Terminal *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sentence_Terminal = value
	}
	unicode.Sentence_Terminal = Sentence_Terminal
	return 0
}

// lua_Sharada_getter 获取 Sharada 字段值
// Lua 用法: local value = obj.Sharada
func lua_Sharada_getter(L *lua.LState) lua.LValue {
	var Sharada = RangeTableToLuaValue(L, unicode.Sharada)
	return Sharada
}

// lua_Sharada_setter 设置 Sharada 字段值
// Lua 用法: obj.Sharada = value
func lua_Sharada_setter(L *lua.LState, index int) int {
	var Sharada *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sharada = value
	}
	unicode.Sharada = Sharada
	return 0
}

// lua_Shavian_getter 获取 Shavian 字段值
// Lua 用法: local value = obj.Shavian
func lua_Shavian_getter(L *lua.LState) lua.LValue {
	var Shavian = RangeTableToLuaValue(L, unicode.Shavian)
	return Shavian
}

// lua_Shavian_setter 设置 Shavian 字段值
// Lua 用法: obj.Shavian = value
func lua_Shavian_setter(L *lua.LState, index int) int {
	var Shavian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Shavian = value
	}
	unicode.Shavian = Shavian
	return 0
}

// lua_Siddham_getter 获取 Siddham 字段值
// Lua 用法: local value = obj.Siddham
func lua_Siddham_getter(L *lua.LState) lua.LValue {
	var Siddham = RangeTableToLuaValue(L, unicode.Siddham)
	return Siddham
}

// lua_Siddham_setter 设置 Siddham 字段值
// Lua 用法: obj.Siddham = value
func lua_Siddham_setter(L *lua.LState, index int) int {
	var Siddham *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Siddham = value
	}
	unicode.Siddham = Siddham
	return 0
}

// lua_SignWriting_getter 获取 SignWriting 字段值
// Lua 用法: local value = obj.SignWriting
func lua_SignWriting_getter(L *lua.LState) lua.LValue {
	var SignWriting = RangeTableToLuaValue(L, unicode.SignWriting)
	return SignWriting
}

// lua_SignWriting_setter 设置 SignWriting 字段值
// Lua 用法: obj.SignWriting = value
func lua_SignWriting_setter(L *lua.LState, index int) int {
	var SignWriting *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		SignWriting = value
	}
	unicode.SignWriting = SignWriting
	return 0
}

// lua_Sinhala_getter 获取 Sinhala 字段值
// Lua 用法: local value = obj.Sinhala
func lua_Sinhala_getter(L *lua.LState) lua.LValue {
	var Sinhala = RangeTableToLuaValue(L, unicode.Sinhala)
	return Sinhala
}

// lua_Sinhala_setter 设置 Sinhala 字段值
// Lua 用法: obj.Sinhala = value
func lua_Sinhala_setter(L *lua.LState, index int) int {
	var Sinhala *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sinhala = value
	}
	unicode.Sinhala = Sinhala
	return 0
}

// lua_Sk_getter 获取 Sk 字段值
// Lua 用法: local value = obj.Sk
func lua_Sk_getter(L *lua.LState) lua.LValue {
	var Sk = RangeTableToLuaValue(L, unicode.Sk)
	return Sk
}

// lua_Sk_setter 设置 Sk 字段值
// Lua 用法: obj.Sk = value
func lua_Sk_setter(L *lua.LState, index int) int {
	var Sk *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sk = value
	}
	unicode.Sk = Sk
	return 0
}

// lua_Sm_getter 获取 Sm 字段值
// Lua 用法: local value = obj.Sm
func lua_Sm_getter(L *lua.LState) lua.LValue {
	var Sm = RangeTableToLuaValue(L, unicode.Sm)
	return Sm
}

// lua_Sm_setter 设置 Sm 字段值
// Lua 用法: obj.Sm = value
func lua_Sm_setter(L *lua.LState, index int) int {
	var Sm *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sm = value
	}
	unicode.Sm = Sm
	return 0
}

// lua_So_getter 获取 So 字段值
// Lua 用法: local value = obj.So
func lua_So_getter(L *lua.LState) lua.LValue {
	var So = RangeTableToLuaValue(L, unicode.So)
	return So
}

// lua_So_setter 设置 So 字段值
// Lua 用法: obj.So = value
func lua_So_setter(L *lua.LState, index int) int {
	var So *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		So = value
	}
	unicode.So = So
	return 0
}

// lua_Soft_Dotted_getter 获取 Soft_Dotted 字段值
// Lua 用法: local value = obj.Soft_Dotted
func lua_Soft_Dotted_getter(L *lua.LState) lua.LValue {
	var Soft_Dotted = RangeTableToLuaValue(L, unicode.Soft_Dotted)
	return Soft_Dotted
}

// lua_Soft_Dotted_setter 设置 Soft_Dotted 字段值
// Lua 用法: obj.Soft_Dotted = value
func lua_Soft_Dotted_setter(L *lua.LState, index int) int {
	var Soft_Dotted *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Soft_Dotted = value
	}
	unicode.Soft_Dotted = Soft_Dotted
	return 0
}

// lua_Sogdian_getter 获取 Sogdian 字段值
// Lua 用法: local value = obj.Sogdian
func lua_Sogdian_getter(L *lua.LState) lua.LValue {
	var Sogdian = RangeTableToLuaValue(L, unicode.Sogdian)
	return Sogdian
}

// lua_Sogdian_setter 设置 Sogdian 字段值
// Lua 用法: obj.Sogdian = value
func lua_Sogdian_setter(L *lua.LState, index int) int {
	var Sogdian *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sogdian = value
	}
	unicode.Sogdian = Sogdian
	return 0
}

// lua_Sora_Sompeng_getter 获取 Sora_Sompeng 字段值
// Lua 用法: local value = obj.Sora_Sompeng
func lua_Sora_Sompeng_getter(L *lua.LState) lua.LValue {
	var Sora_Sompeng = RangeTableToLuaValue(L, unicode.Sora_Sompeng)
	return Sora_Sompeng
}

// lua_Sora_Sompeng_setter 设置 Sora_Sompeng 字段值
// Lua 用法: obj.Sora_Sompeng = value
func lua_Sora_Sompeng_setter(L *lua.LState, index int) int {
	var Sora_Sompeng *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sora_Sompeng = value
	}
	unicode.Sora_Sompeng = Sora_Sompeng
	return 0
}

// lua_Soyombo_getter 获取 Soyombo 字段值
// Lua 用法: local value = obj.Soyombo
func lua_Soyombo_getter(L *lua.LState) lua.LValue {
	var Soyombo = RangeTableToLuaValue(L, unicode.Soyombo)
	return Soyombo
}

// lua_Soyombo_setter 设置 Soyombo 字段值
// Lua 用法: obj.Soyombo = value
func lua_Soyombo_setter(L *lua.LState, index int) int {
	var Soyombo *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Soyombo = value
	}
	unicode.Soyombo = Soyombo
	return 0
}

// lua_Space_getter 获取 Space 字段值
// Lua 用法: local value = obj.Space
func lua_Space_getter(L *lua.LState) lua.LValue {
	var Space = RangeTableToLuaValue(L, unicode.Space)
	return Space
}

// lua_Space_setter 设置 Space 字段值
// Lua 用法: obj.Space = value
func lua_Space_setter(L *lua.LState, index int) int {
	var Space *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Space = value
	}
	unicode.Space = Space
	return 0
}

// lua_Sundanese_getter 获取 Sundanese 字段值
// Lua 用法: local value = obj.Sundanese
func lua_Sundanese_getter(L *lua.LState) lua.LValue {
	var Sundanese = RangeTableToLuaValue(L, unicode.Sundanese)
	return Sundanese
}

// lua_Sundanese_setter 设置 Sundanese 字段值
// Lua 用法: obj.Sundanese = value
func lua_Sundanese_setter(L *lua.LState, index int) int {
	var Sundanese *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Sundanese = value
	}
	unicode.Sundanese = Sundanese
	return 0
}

// lua_Syloti_Nagri_getter 获取 Syloti_Nagri 字段值
// Lua 用法: local value = obj.Syloti_Nagri
func lua_Syloti_Nagri_getter(L *lua.LState) lua.LValue {
	var Syloti_Nagri = RangeTableToLuaValue(L, unicode.Syloti_Nagri)
	return Syloti_Nagri
}

// lua_Syloti_Nagri_setter 设置 Syloti_Nagri 字段值
// Lua 用法: obj.Syloti_Nagri = value
func lua_Syloti_Nagri_setter(L *lua.LState, index int) int {
	var Syloti_Nagri *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Syloti_Nagri = value
	}
	unicode.Syloti_Nagri = Syloti_Nagri
	return 0
}

// lua_Symbol_getter 获取 Symbol 字段值
// Lua 用法: local value = obj.Symbol
func lua_Symbol_getter(L *lua.LState) lua.LValue {
	var Symbol = RangeTableToLuaValue(L, unicode.Symbol)
	return Symbol
}

// lua_Symbol_setter 设置 Symbol 字段值
// Lua 用法: obj.Symbol = value
func lua_Symbol_setter(L *lua.LState, index int) int {
	var Symbol *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Symbol = value
	}
	unicode.Symbol = Symbol
	return 0
}

// lua_Syriac_getter 获取 Syriac 字段值
// Lua 用法: local value = obj.Syriac
func lua_Syriac_getter(L *lua.LState) lua.LValue {
	var Syriac = RangeTableToLuaValue(L, unicode.Syriac)
	return Syriac
}

// lua_Syriac_setter 设置 Syriac 字段值
// Lua 用法: obj.Syriac = value
func lua_Syriac_setter(L *lua.LState, index int) int {
	var Syriac *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Syriac = value
	}
	unicode.Syriac = Syriac
	return 0
}

// lua_Tagalog_getter 获取 Tagalog 字段值
// Lua 用法: local value = obj.Tagalog
func lua_Tagalog_getter(L *lua.LState) lua.LValue {
	var Tagalog = RangeTableToLuaValue(L, unicode.Tagalog)
	return Tagalog
}

// lua_Tagalog_setter 设置 Tagalog 字段值
// Lua 用法: obj.Tagalog = value
func lua_Tagalog_setter(L *lua.LState, index int) int {
	var Tagalog *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tagalog = value
	}
	unicode.Tagalog = Tagalog
	return 0
}

// lua_Tagbanwa_getter 获取 Tagbanwa 字段值
// Lua 用法: local value = obj.Tagbanwa
func lua_Tagbanwa_getter(L *lua.LState) lua.LValue {
	var Tagbanwa = RangeTableToLuaValue(L, unicode.Tagbanwa)
	return Tagbanwa
}

// lua_Tagbanwa_setter 设置 Tagbanwa 字段值
// Lua 用法: obj.Tagbanwa = value
func lua_Tagbanwa_setter(L *lua.LState, index int) int {
	var Tagbanwa *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tagbanwa = value
	}
	unicode.Tagbanwa = Tagbanwa
	return 0
}

// lua_Tai_Le_getter 获取 Tai_Le 字段值
// Lua 用法: local value = obj.Tai_Le
func lua_Tai_Le_getter(L *lua.LState) lua.LValue {
	var Tai_Le = RangeTableToLuaValue(L, unicode.Tai_Le)
	return Tai_Le
}

// lua_Tai_Le_setter 设置 Tai_Le 字段值
// Lua 用法: obj.Tai_Le = value
func lua_Tai_Le_setter(L *lua.LState, index int) int {
	var Tai_Le *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tai_Le = value
	}
	unicode.Tai_Le = Tai_Le
	return 0
}

// lua_Tai_Tham_getter 获取 Tai_Tham 字段值
// Lua 用法: local value = obj.Tai_Tham
func lua_Tai_Tham_getter(L *lua.LState) lua.LValue {
	var Tai_Tham = RangeTableToLuaValue(L, unicode.Tai_Tham)
	return Tai_Tham
}

// lua_Tai_Tham_setter 设置 Tai_Tham 字段值
// Lua 用法: obj.Tai_Tham = value
func lua_Tai_Tham_setter(L *lua.LState, index int) int {
	var Tai_Tham *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tai_Tham = value
	}
	unicode.Tai_Tham = Tai_Tham
	return 0
}

// lua_Tai_Viet_getter 获取 Tai_Viet 字段值
// Lua 用法: local value = obj.Tai_Viet
func lua_Tai_Viet_getter(L *lua.LState) lua.LValue {
	var Tai_Viet = RangeTableToLuaValue(L, unicode.Tai_Viet)
	return Tai_Viet
}

// lua_Tai_Viet_setter 设置 Tai_Viet 字段值
// Lua 用法: obj.Tai_Viet = value
func lua_Tai_Viet_setter(L *lua.LState, index int) int {
	var Tai_Viet *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tai_Viet = value
	}
	unicode.Tai_Viet = Tai_Viet
	return 0
}

// lua_Takri_getter 获取 Takri 字段值
// Lua 用法: local value = obj.Takri
func lua_Takri_getter(L *lua.LState) lua.LValue {
	var Takri = RangeTableToLuaValue(L, unicode.Takri)
	return Takri
}

// lua_Takri_setter 设置 Takri 字段值
// Lua 用法: obj.Takri = value
func lua_Takri_setter(L *lua.LState, index int) int {
	var Takri *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Takri = value
	}
	unicode.Takri = Takri
	return 0
}

// lua_Tamil_getter 获取 Tamil 字段值
// Lua 用法: local value = obj.Tamil
func lua_Tamil_getter(L *lua.LState) lua.LValue {
	var Tamil = RangeTableToLuaValue(L, unicode.Tamil)
	return Tamil
}

// lua_Tamil_setter 设置 Tamil 字段值
// Lua 用法: obj.Tamil = value
func lua_Tamil_setter(L *lua.LState, index int) int {
	var Tamil *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tamil = value
	}
	unicode.Tamil = Tamil
	return 0
}

// lua_Tangsa_getter 获取 Tangsa 字段值
// Lua 用法: local value = obj.Tangsa
func lua_Tangsa_getter(L *lua.LState) lua.LValue {
	var Tangsa = RangeTableToLuaValue(L, unicode.Tangsa)
	return Tangsa
}

// lua_Tangsa_setter 设置 Tangsa 字段值
// Lua 用法: obj.Tangsa = value
func lua_Tangsa_setter(L *lua.LState, index int) int {
	var Tangsa *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tangsa = value
	}
	unicode.Tangsa = Tangsa
	return 0
}

// lua_Tangut_getter 获取 Tangut 字段值
// Lua 用法: local value = obj.Tangut
func lua_Tangut_getter(L *lua.LState) lua.LValue {
	var Tangut = RangeTableToLuaValue(L, unicode.Tangut)
	return Tangut
}

// lua_Tangut_setter 设置 Tangut 字段值
// Lua 用法: obj.Tangut = value
func lua_Tangut_setter(L *lua.LState, index int) int {
	var Tangut *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tangut = value
	}
	unicode.Tangut = Tangut
	return 0
}

// lua_Telugu_getter 获取 Telugu 字段值
// Lua 用法: local value = obj.Telugu
func lua_Telugu_getter(L *lua.LState) lua.LValue {
	var Telugu = RangeTableToLuaValue(L, unicode.Telugu)
	return Telugu
}

// lua_Telugu_setter 设置 Telugu 字段值
// Lua 用法: obj.Telugu = value
func lua_Telugu_setter(L *lua.LState, index int) int {
	var Telugu *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Telugu = value
	}
	unicode.Telugu = Telugu
	return 0
}

// lua_Terminal_Punctuation_getter 获取 Terminal_Punctuation 字段值
// Lua 用法: local value = obj.Terminal_Punctuation
func lua_Terminal_Punctuation_getter(L *lua.LState) lua.LValue {
	var Terminal_Punctuation = RangeTableToLuaValue(L, unicode.Terminal_Punctuation)
	return Terminal_Punctuation
}

// lua_Terminal_Punctuation_setter 设置 Terminal_Punctuation 字段值
// Lua 用法: obj.Terminal_Punctuation = value
func lua_Terminal_Punctuation_setter(L *lua.LState, index int) int {
	var Terminal_Punctuation *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Terminal_Punctuation = value
	}
	unicode.Terminal_Punctuation = Terminal_Punctuation
	return 0
}

// lua_Thaana_getter 获取 Thaana 字段值
// Lua 用法: local value = obj.Thaana
func lua_Thaana_getter(L *lua.LState) lua.LValue {
	var Thaana = RangeTableToLuaValue(L, unicode.Thaana)
	return Thaana
}

// lua_Thaana_setter 设置 Thaana 字段值
// Lua 用法: obj.Thaana = value
func lua_Thaana_setter(L *lua.LState, index int) int {
	var Thaana *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Thaana = value
	}
	unicode.Thaana = Thaana
	return 0
}

// lua_Thai_getter 获取 Thai 字段值
// Lua 用法: local value = obj.Thai
func lua_Thai_getter(L *lua.LState) lua.LValue {
	var Thai = RangeTableToLuaValue(L, unicode.Thai)
	return Thai
}

// lua_Thai_setter 设置 Thai 字段值
// Lua 用法: obj.Thai = value
func lua_Thai_setter(L *lua.LState, index int) int {
	var Thai *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Thai = value
	}
	unicode.Thai = Thai
	return 0
}

// lua_Tibetan_getter 获取 Tibetan 字段值
// Lua 用法: local value = obj.Tibetan
func lua_Tibetan_getter(L *lua.LState) lua.LValue {
	var Tibetan = RangeTableToLuaValue(L, unicode.Tibetan)
	return Tibetan
}

// lua_Tibetan_setter 设置 Tibetan 字段值
// Lua 用法: obj.Tibetan = value
func lua_Tibetan_setter(L *lua.LState, index int) int {
	var Tibetan *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tibetan = value
	}
	unicode.Tibetan = Tibetan
	return 0
}

// lua_Tifinagh_getter 获取 Tifinagh 字段值
// Lua 用法: local value = obj.Tifinagh
func lua_Tifinagh_getter(L *lua.LState) lua.LValue {
	var Tifinagh = RangeTableToLuaValue(L, unicode.Tifinagh)
	return Tifinagh
}

// lua_Tifinagh_setter 设置 Tifinagh 字段值
// Lua 用法: obj.Tifinagh = value
func lua_Tifinagh_setter(L *lua.LState, index int) int {
	var Tifinagh *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tifinagh = value
	}
	unicode.Tifinagh = Tifinagh
	return 0
}

// lua_Tirhuta_getter 获取 Tirhuta 字段值
// Lua 用法: local value = obj.Tirhuta
func lua_Tirhuta_getter(L *lua.LState) lua.LValue {
	var Tirhuta = RangeTableToLuaValue(L, unicode.Tirhuta)
	return Tirhuta
}

// lua_Tirhuta_setter 设置 Tirhuta 字段值
// Lua 用法: obj.Tirhuta = value
func lua_Tirhuta_setter(L *lua.LState, index int) int {
	var Tirhuta *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Tirhuta = value
	}
	unicode.Tirhuta = Tirhuta
	return 0
}

// lua_Title_getter 获取 Title 字段值
// Lua 用法: local value = obj.Title
func lua_Title_getter(L *lua.LState) lua.LValue {
	var Title = RangeTableToLuaValue(L, unicode.Title)
	return Title
}

// lua_Title_setter 设置 Title 字段值
// Lua 用法: obj.Title = value
func lua_Title_setter(L *lua.LState, index int) int {
	var Title *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Title = value
	}
	unicode.Title = Title
	return 0
}

// lua_Toto_getter 获取 Toto 字段值
// Lua 用法: local value = obj.Toto
func lua_Toto_getter(L *lua.LState) lua.LValue {
	var Toto = RangeTableToLuaValue(L, unicode.Toto)
	return Toto
}

// lua_Toto_setter 设置 Toto 字段值
// Lua 用法: obj.Toto = value
func lua_Toto_setter(L *lua.LState, index int) int {
	var Toto *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Toto = value
	}
	unicode.Toto = Toto
	return 0
}

// lua_TurkishCase_getter 获取 TurkishCase 字段值
// Lua 用法: local value = obj.TurkishCase
func lua_TurkishCase_getter(L *lua.LState) lua.LValue {
	var TurkishCase = L.NewTable()
	if len(unicode.TurkishCase) > 0 {
		for _, gv := range unicode.TurkishCase {
			var TurkishCase_item = CaseRangeToLuaValue(L, &gv)
			TurkishCase.Append(TurkishCase_item)
		}
	}
	return TurkishCase
}

// lua_TurkishCase_setter 设置 TurkishCase 字段值
// Lua 用法: obj.TurkishCase = value
func lua_TurkishCase_setter(L *lua.LState, index int) int {
	var TurkishCase = []unicode.CaseRange{}
	if tb, ok := (L.Get(index)).(*lua.LTable); ok {
		for i, len := 1, tb.Len(); i <= len; i++ {
			var gv unicode.CaseRange
			if value := LuaValueToCaseRange(L, tb.RawGetInt(i)); value != nil {
				gv = *value
			}
			TurkishCase = append(TurkishCase, gv)
		}
	}
	unicode.TurkishCase = TurkishCase
	return 0
}

// lua_Ugaritic_getter 获取 Ugaritic 字段值
// Lua 用法: local value = obj.Ugaritic
func lua_Ugaritic_getter(L *lua.LState) lua.LValue {
	var Ugaritic = RangeTableToLuaValue(L, unicode.Ugaritic)
	return Ugaritic
}

// lua_Ugaritic_setter 设置 Ugaritic 字段值
// Lua 用法: obj.Ugaritic = value
func lua_Ugaritic_setter(L *lua.LState, index int) int {
	var Ugaritic *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Ugaritic = value
	}
	unicode.Ugaritic = Ugaritic
	return 0
}

// lua_Unified_Ideograph_getter 获取 Unified_Ideograph 字段值
// Lua 用法: local value = obj.Unified_Ideograph
func lua_Unified_Ideograph_getter(L *lua.LState) lua.LValue {
	var Unified_Ideograph = RangeTableToLuaValue(L, unicode.Unified_Ideograph)
	return Unified_Ideograph
}

// lua_Unified_Ideograph_setter 设置 Unified_Ideograph 字段值
// Lua 用法: obj.Unified_Ideograph = value
func lua_Unified_Ideograph_setter(L *lua.LState, index int) int {
	var Unified_Ideograph *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Unified_Ideograph = value
	}
	unicode.Unified_Ideograph = Unified_Ideograph
	return 0
}

// lua_Upper_getter 获取 Upper 字段值
// Lua 用法: local value = obj.Upper
func lua_Upper_getter(L *lua.LState) lua.LValue {
	var Upper = RangeTableToLuaValue(L, unicode.Upper)
	return Upper
}

// lua_Upper_setter 设置 Upper 字段值
// Lua 用法: obj.Upper = value
func lua_Upper_setter(L *lua.LState, index int) int {
	var Upper *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Upper = value
	}
	unicode.Upper = Upper
	return 0
}

// lua_Vai_getter 获取 Vai 字段值
// Lua 用法: local value = obj.Vai
func lua_Vai_getter(L *lua.LState) lua.LValue {
	var Vai = RangeTableToLuaValue(L, unicode.Vai)
	return Vai
}

// lua_Vai_setter 设置 Vai 字段值
// Lua 用法: obj.Vai = value
func lua_Vai_setter(L *lua.LState, index int) int {
	var Vai *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Vai = value
	}
	unicode.Vai = Vai
	return 0
}

// lua_Variation_Selector_getter 获取 Variation_Selector 字段值
// Lua 用法: local value = obj.Variation_Selector
func lua_Variation_Selector_getter(L *lua.LState) lua.LValue {
	var Variation_Selector = RangeTableToLuaValue(L, unicode.Variation_Selector)
	return Variation_Selector
}

// lua_Variation_Selector_setter 设置 Variation_Selector 字段值
// Lua 用法: obj.Variation_Selector = value
func lua_Variation_Selector_setter(L *lua.LState, index int) int {
	var Variation_Selector *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Variation_Selector = value
	}
	unicode.Variation_Selector = Variation_Selector
	return 0
}

// lua_Vithkuqi_getter 获取 Vithkuqi 字段值
// Lua 用法: local value = obj.Vithkuqi
func lua_Vithkuqi_getter(L *lua.LState) lua.LValue {
	var Vithkuqi = RangeTableToLuaValue(L, unicode.Vithkuqi)
	return Vithkuqi
}

// lua_Vithkuqi_setter 设置 Vithkuqi 字段值
// Lua 用法: obj.Vithkuqi = value
func lua_Vithkuqi_setter(L *lua.LState, index int) int {
	var Vithkuqi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Vithkuqi = value
	}
	unicode.Vithkuqi = Vithkuqi
	return 0
}

// lua_Wancho_getter 获取 Wancho 字段值
// Lua 用法: local value = obj.Wancho
func lua_Wancho_getter(L *lua.LState) lua.LValue {
	var Wancho = RangeTableToLuaValue(L, unicode.Wancho)
	return Wancho
}

// lua_Wancho_setter 设置 Wancho 字段值
// Lua 用法: obj.Wancho = value
func lua_Wancho_setter(L *lua.LState, index int) int {
	var Wancho *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Wancho = value
	}
	unicode.Wancho = Wancho
	return 0
}

// lua_Warang_Citi_getter 获取 Warang_Citi 字段值
// Lua 用法: local value = obj.Warang_Citi
func lua_Warang_Citi_getter(L *lua.LState) lua.LValue {
	var Warang_Citi = RangeTableToLuaValue(L, unicode.Warang_Citi)
	return Warang_Citi
}

// lua_Warang_Citi_setter 设置 Warang_Citi 字段值
// Lua 用法: obj.Warang_Citi = value
func lua_Warang_Citi_setter(L *lua.LState, index int) int {
	var Warang_Citi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Warang_Citi = value
	}
	unicode.Warang_Citi = Warang_Citi
	return 0
}

// lua_White_Space_getter 获取 White_Space 字段值
// Lua 用法: local value = obj.White_Space
func lua_White_Space_getter(L *lua.LState) lua.LValue {
	var White_Space = RangeTableToLuaValue(L, unicode.White_Space)
	return White_Space
}

// lua_White_Space_setter 设置 White_Space 字段值
// Lua 用法: obj.White_Space = value
func lua_White_Space_setter(L *lua.LState, index int) int {
	var White_Space *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		White_Space = value
	}
	unicode.White_Space = White_Space
	return 0
}

// lua_Yezidi_getter 获取 Yezidi 字段值
// Lua 用法: local value = obj.Yezidi
func lua_Yezidi_getter(L *lua.LState) lua.LValue {
	var Yezidi = RangeTableToLuaValue(L, unicode.Yezidi)
	return Yezidi
}

// lua_Yezidi_setter 设置 Yezidi 字段值
// Lua 用法: obj.Yezidi = value
func lua_Yezidi_setter(L *lua.LState, index int) int {
	var Yezidi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Yezidi = value
	}
	unicode.Yezidi = Yezidi
	return 0
}

// lua_Yi_getter 获取 Yi 字段值
// Lua 用法: local value = obj.Yi
func lua_Yi_getter(L *lua.LState) lua.LValue {
	var Yi = RangeTableToLuaValue(L, unicode.Yi)
	return Yi
}

// lua_Yi_setter 设置 Yi 字段值
// Lua 用法: obj.Yi = value
func lua_Yi_setter(L *lua.LState, index int) int {
	var Yi *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Yi = value
	}
	unicode.Yi = Yi
	return 0
}

// lua_Z_getter 获取 Z 字段值
// Lua 用法: local value = obj.Z
func lua_Z_getter(L *lua.LState) lua.LValue {
	var Z = RangeTableToLuaValue(L, unicode.Z)
	return Z
}

// lua_Z_setter 设置 Z 字段值
// Lua 用法: obj.Z = value
func lua_Z_setter(L *lua.LState, index int) int {
	var Z *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Z = value
	}
	unicode.Z = Z
	return 0
}

// lua_Zanabazar_Square_getter 获取 Zanabazar_Square 字段值
// Lua 用法: local value = obj.Zanabazar_Square
func lua_Zanabazar_Square_getter(L *lua.LState) lua.LValue {
	var Zanabazar_Square = RangeTableToLuaValue(L, unicode.Zanabazar_Square)
	return Zanabazar_Square
}

// lua_Zanabazar_Square_setter 设置 Zanabazar_Square 字段值
// Lua 用法: obj.Zanabazar_Square = value
func lua_Zanabazar_Square_setter(L *lua.LState, index int) int {
	var Zanabazar_Square *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Zanabazar_Square = value
	}
	unicode.Zanabazar_Square = Zanabazar_Square
	return 0
}

// lua_Zl_getter 获取 Zl 字段值
// Lua 用法: local value = obj.Zl
func lua_Zl_getter(L *lua.LState) lua.LValue {
	var Zl = RangeTableToLuaValue(L, unicode.Zl)
	return Zl
}

// lua_Zl_setter 设置 Zl 字段值
// Lua 用法: obj.Zl = value
func lua_Zl_setter(L *lua.LState, index int) int {
	var Zl *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Zl = value
	}
	unicode.Zl = Zl
	return 0
}

// lua_Zp_getter 获取 Zp 字段值
// Lua 用法: local value = obj.Zp
func lua_Zp_getter(L *lua.LState) lua.LValue {
	var Zp = RangeTableToLuaValue(L, unicode.Zp)
	return Zp
}

// lua_Zp_setter 设置 Zp 字段值
// Lua 用法: obj.Zp = value
func lua_Zp_setter(L *lua.LState, index int) int {
	var Zp *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Zp = value
	}
	unicode.Zp = Zp
	return 0
}

// lua_Zs_getter 获取 Zs 字段值
// Lua 用法: local value = obj.Zs
func lua_Zs_getter(L *lua.LState) lua.LValue {
	var Zs = RangeTableToLuaValue(L, unicode.Zs)
	return Zs
}

// lua_Zs_setter 设置 Zs 字段值
// Lua 用法: obj.Zs = value
func lua_Zs_setter(L *lua.LState, index int) int {
	var Zs *unicode.RangeTable
	if value := LuaValueToRangeTable(L, L.Get(index)); value != nil {
		Zs = value
	}
	unicode.Zs = Zs
	return 0
}

// lua_LowerCase_getter 获取常量 LowerCase 的值
// Lua 用法: local value = mypkg.LowerCase
// 注意: 常量只读，无 setter
func lua_LowerCase_getter(L *lua.LState) lua.LValue {
	var LowerCase = lua.LNumber(unicode.LowerCase)
	return LowerCase
}

// lua_MaxASCII_getter 获取常量 MaxASCII 的值
// Lua 用法: local value = mypkg.MaxASCII
// 注意: 常量只读，无 setter
func lua_MaxASCII_getter(L *lua.LState) lua.LValue {
	var MaxASCII = lua.LNumber(unicode.MaxASCII)
	return MaxASCII
}

// lua_MaxCase_getter 获取常量 MaxCase 的值
// Lua 用法: local value = mypkg.MaxCase
// 注意: 常量只读，无 setter
func lua_MaxCase_getter(L *lua.LState) lua.LValue {
	var MaxCase = lua.LNumber(unicode.MaxCase)
	return MaxCase
}

// lua_MaxLatin1_getter 获取常量 MaxLatin1 的值
// Lua 用法: local value = mypkg.MaxLatin1
// 注意: 常量只读，无 setter
func lua_MaxLatin1_getter(L *lua.LState) lua.LValue {
	var MaxLatin1 = lua.LNumber(unicode.MaxLatin1)
	return MaxLatin1
}

// lua_MaxRune_getter 获取常量 MaxRune 的值
// Lua 用法: local value = mypkg.MaxRune
// 注意: 常量只读，无 setter
func lua_MaxRune_getter(L *lua.LState) lua.LValue {
	var MaxRune = lua.LNumber(unicode.MaxRune)
	return MaxRune
}

// lua_ReplacementChar_getter 获取常量 ReplacementChar 的值
// Lua 用法: local value = mypkg.ReplacementChar
// 注意: 常量只读，无 setter
func lua_ReplacementChar_getter(L *lua.LState) lua.LValue {
	var ReplacementChar = lua.LNumber(unicode.ReplacementChar)
	return ReplacementChar
}

// lua_TitleCase_getter 获取常量 TitleCase 的值
// Lua 用法: local value = mypkg.TitleCase
// 注意: 常量只读，无 setter
func lua_TitleCase_getter(L *lua.LState) lua.LValue {
	var TitleCase = lua.LNumber(unicode.TitleCase)
	return TitleCase
}

// lua_UpperCase_getter 获取常量 UpperCase 的值
// Lua 用法: local value = mypkg.UpperCase
// 注意: 常量只读，无 setter
func lua_UpperCase_getter(L *lua.LState) lua.LValue {
	var UpperCase = lua.LNumber(unicode.UpperCase)
	return UpperCase
}

// lua_UpperLower_getter 获取常量 UpperLower 的值
// Lua 用法: local value = mypkg.UpperLower
// 注意: 常量只读，无 setter
func lua_UpperLower_getter(L *lua.LState) lua.LValue {
	var UpperLower = lua.LNumber(unicode.UpperLower)
	return UpperLower
}

// lua_Version_getter 获取常量 Version 的值
// Lua 用法: local value = mypkg.Version
// 注意: 常量只读，无 setter
func lua_Version_getter(L *lua.LState) lua.LValue {
	var Version = lua.LString(unicode.Version)
	return Version
}

// loader 模块加载函数
// 当 Lua 调用 require("unicode") 时执行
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
		"ASCII_Hex_Digit":                    lua_ASCII_Hex_Digit_getter,
		"Adlam":                              lua_Adlam_getter,
		"Ahom":                               lua_Ahom_getter,
		"Anatolian_Hieroglyphs":              lua_Anatolian_Hieroglyphs_getter,
		"Arabic":                             lua_Arabic_getter,
		"Armenian":                           lua_Armenian_getter,
		"Avestan":                            lua_Avestan_getter,
		"AzeriCase":                          lua_AzeriCase_getter,
		"Balinese":                           lua_Balinese_getter,
		"Bamum":                              lua_Bamum_getter,
		"Bassa_Vah":                          lua_Bassa_Vah_getter,
		"Batak":                              lua_Batak_getter,
		"Bengali":                            lua_Bengali_getter,
		"Bhaiksuki":                          lua_Bhaiksuki_getter,
		"Bidi_Control":                       lua_Bidi_Control_getter,
		"Bopomofo":                           lua_Bopomofo_getter,
		"Brahmi":                             lua_Brahmi_getter,
		"Braille":                            lua_Braille_getter,
		"Buginese":                           lua_Buginese_getter,
		"Buhid":                              lua_Buhid_getter,
		"C":                                  lua_C_getter,
		"Canadian_Aboriginal":                lua_Canadian_Aboriginal_getter,
		"Carian":                             lua_Carian_getter,
		"CaseRanges":                         lua_CaseRanges_getter,
		"Categories":                         lua_Categories_getter,
		"Caucasian_Albanian":                 lua_Caucasian_Albanian_getter,
		"Cc":                                 lua_Cc_getter,
		"Cf":                                 lua_Cf_getter,
		"Chakma":                             lua_Chakma_getter,
		"Cham":                               lua_Cham_getter,
		"Cherokee":                           lua_Cherokee_getter,
		"Chorasmian":                         lua_Chorasmian_getter,
		"Co":                                 lua_Co_getter,
		"Common":                             lua_Common_getter,
		"Coptic":                             lua_Coptic_getter,
		"Cs":                                 lua_Cs_getter,
		"Cuneiform":                          lua_Cuneiform_getter,
		"Cypriot":                            lua_Cypriot_getter,
		"Cypro_Minoan":                       lua_Cypro_Minoan_getter,
		"Cyrillic":                           lua_Cyrillic_getter,
		"Dash":                               lua_Dash_getter,
		"Deprecated":                         lua_Deprecated_getter,
		"Deseret":                            lua_Deseret_getter,
		"Devanagari":                         lua_Devanagari_getter,
		"Diacritic":                          lua_Diacritic_getter,
		"Digit":                              lua_Digit_getter,
		"Dives_Akuru":                        lua_Dives_Akuru_getter,
		"Dogra":                              lua_Dogra_getter,
		"Duployan":                           lua_Duployan_getter,
		"Egyptian_Hieroglyphs":               lua_Egyptian_Hieroglyphs_getter,
		"Elbasan":                            lua_Elbasan_getter,
		"Elymaic":                            lua_Elymaic_getter,
		"Ethiopic":                           lua_Ethiopic_getter,
		"Extender":                           lua_Extender_getter,
		"FoldCategory":                       lua_FoldCategory_getter,
		"FoldScript":                         lua_FoldScript_getter,
		"Georgian":                           lua_Georgian_getter,
		"Glagolitic":                         lua_Glagolitic_getter,
		"Gothic":                             lua_Gothic_getter,
		"Grantha":                            lua_Grantha_getter,
		"GraphicRanges":                      lua_GraphicRanges_getter,
		"Greek":                              lua_Greek_getter,
		"Gujarati":                           lua_Gujarati_getter,
		"Gunjala_Gondi":                      lua_Gunjala_Gondi_getter,
		"Gurmukhi":                           lua_Gurmukhi_getter,
		"Han":                                lua_Han_getter,
		"Hangul":                             lua_Hangul_getter,
		"Hanifi_Rohingya":                    lua_Hanifi_Rohingya_getter,
		"Hanunoo":                            lua_Hanunoo_getter,
		"Hatran":                             lua_Hatran_getter,
		"Hebrew":                             lua_Hebrew_getter,
		"Hex_Digit":                          lua_Hex_Digit_getter,
		"Hiragana":                           lua_Hiragana_getter,
		"Hyphen":                             lua_Hyphen_getter,
		"IDS_Binary_Operator":                lua_IDS_Binary_Operator_getter,
		"IDS_Trinary_Operator":               lua_IDS_Trinary_Operator_getter,
		"Ideographic":                        lua_Ideographic_getter,
		"Imperial_Aramaic":                   lua_Imperial_Aramaic_getter,
		"Inherited":                          lua_Inherited_getter,
		"Inscriptional_Pahlavi":              lua_Inscriptional_Pahlavi_getter,
		"Inscriptional_Parthian":             lua_Inscriptional_Parthian_getter,
		"Javanese":                           lua_Javanese_getter,
		"Join_Control":                       lua_Join_Control_getter,
		"Kaithi":                             lua_Kaithi_getter,
		"Kannada":                            lua_Kannada_getter,
		"Katakana":                           lua_Katakana_getter,
		"Kawi":                               lua_Kawi_getter,
		"Kayah_Li":                           lua_Kayah_Li_getter,
		"Kharoshthi":                         lua_Kharoshthi_getter,
		"Khitan_Small_Script":                lua_Khitan_Small_Script_getter,
		"Khmer":                              lua_Khmer_getter,
		"Khojki":                             lua_Khojki_getter,
		"Khudawadi":                          lua_Khudawadi_getter,
		"L":                                  lua_L_getter,
		"Lao":                                lua_Lao_getter,
		"Latin":                              lua_Latin_getter,
		"Lepcha":                             lua_Lepcha_getter,
		"Letter":                             lua_Letter_getter,
		"Limbu":                              lua_Limbu_getter,
		"Linear_A":                           lua_Linear_A_getter,
		"Linear_B":                           lua_Linear_B_getter,
		"Lisu":                               lua_Lisu_getter,
		"Ll":                                 lua_Ll_getter,
		"Lm":                                 lua_Lm_getter,
		"Lo":                                 lua_Lo_getter,
		"Logical_Order_Exception":            lua_Logical_Order_Exception_getter,
		"Lower":                              lua_Lower_getter,
		"Lt":                                 lua_Lt_getter,
		"Lu":                                 lua_Lu_getter,
		"Lycian":                             lua_Lycian_getter,
		"Lydian":                             lua_Lydian_getter,
		"M":                                  lua_M_getter,
		"Mahajani":                           lua_Mahajani_getter,
		"Makasar":                            lua_Makasar_getter,
		"Malayalam":                          lua_Malayalam_getter,
		"Mandaic":                            lua_Mandaic_getter,
		"Manichaean":                         lua_Manichaean_getter,
		"Marchen":                            lua_Marchen_getter,
		"Mark":                               lua_Mark_getter,
		"Masaram_Gondi":                      lua_Masaram_Gondi_getter,
		"Mc":                                 lua_Mc_getter,
		"Me":                                 lua_Me_getter,
		"Medefaidrin":                        lua_Medefaidrin_getter,
		"Meetei_Mayek":                       lua_Meetei_Mayek_getter,
		"Mende_Kikakui":                      lua_Mende_Kikakui_getter,
		"Meroitic_Cursive":                   lua_Meroitic_Cursive_getter,
		"Meroitic_Hieroglyphs":               lua_Meroitic_Hieroglyphs_getter,
		"Miao":                               lua_Miao_getter,
		"Mn":                                 lua_Mn_getter,
		"Modi":                               lua_Modi_getter,
		"Mongolian":                          lua_Mongolian_getter,
		"Mro":                                lua_Mro_getter,
		"Multani":                            lua_Multani_getter,
		"Myanmar":                            lua_Myanmar_getter,
		"N":                                  lua_N_getter,
		"Nabataean":                          lua_Nabataean_getter,
		"Nag_Mundari":                        lua_Nag_Mundari_getter,
		"Nandinagari":                        lua_Nandinagari_getter,
		"Nd":                                 lua_Nd_getter,
		"New_Tai_Lue":                        lua_New_Tai_Lue_getter,
		"Newa":                               lua_Newa_getter,
		"Nko":                                lua_Nko_getter,
		"Nl":                                 lua_Nl_getter,
		"No":                                 lua_No_getter,
		"Noncharacter_Code_Point":            lua_Noncharacter_Code_Point_getter,
		"Number":                             lua_Number_getter,
		"Nushu":                              lua_Nushu_getter,
		"Nyiakeng_Puachue_Hmong":             lua_Nyiakeng_Puachue_Hmong_getter,
		"Ogham":                              lua_Ogham_getter,
		"Ol_Chiki":                           lua_Ol_Chiki_getter,
		"Old_Hungarian":                      lua_Old_Hungarian_getter,
		"Old_Italic":                         lua_Old_Italic_getter,
		"Old_North_Arabian":                  lua_Old_North_Arabian_getter,
		"Old_Permic":                         lua_Old_Permic_getter,
		"Old_Persian":                        lua_Old_Persian_getter,
		"Old_Sogdian":                        lua_Old_Sogdian_getter,
		"Old_South_Arabian":                  lua_Old_South_Arabian_getter,
		"Old_Turkic":                         lua_Old_Turkic_getter,
		"Old_Uyghur":                         lua_Old_Uyghur_getter,
		"Oriya":                              lua_Oriya_getter,
		"Osage":                              lua_Osage_getter,
		"Osmanya":                            lua_Osmanya_getter,
		"Other":                              lua_Other_getter,
		"Other_Alphabetic":                   lua_Other_Alphabetic_getter,
		"Other_Default_Ignorable_Code_Point": lua_Other_Default_Ignorable_Code_Point_getter,
		"Other_Grapheme_Extend":              lua_Other_Grapheme_Extend_getter,
		"Other_ID_Continue":                  lua_Other_ID_Continue_getter,
		"Other_ID_Start":                     lua_Other_ID_Start_getter,
		"Other_Lowercase":                    lua_Other_Lowercase_getter,
		"Other_Math":                         lua_Other_Math_getter,
		"Other_Uppercase":                    lua_Other_Uppercase_getter,
		"P":                                  lua_P_getter,
		"Pahawh_Hmong":                       lua_Pahawh_Hmong_getter,
		"Palmyrene":                          lua_Palmyrene_getter,
		"Pattern_Syntax":                     lua_Pattern_Syntax_getter,
		"Pattern_White_Space":                lua_Pattern_White_Space_getter,
		"Pau_Cin_Hau":                        lua_Pau_Cin_Hau_getter,
		"Pc":                                 lua_Pc_getter,
		"Pd":                                 lua_Pd_getter,
		"Pe":                                 lua_Pe_getter,
		"Pf":                                 lua_Pf_getter,
		"Phags_Pa":                           lua_Phags_Pa_getter,
		"Phoenician":                         lua_Phoenician_getter,
		"Pi":                                 lua_Pi_getter,
		"Po":                                 lua_Po_getter,
		"Prepended_Concatenation_Mark":       lua_Prepended_Concatenation_Mark_getter,
		"PrintRanges":                        lua_PrintRanges_getter,
		"Properties":                         lua_Properties_getter,
		"Ps":                                 lua_Ps_getter,
		"Psalter_Pahlavi":                    lua_Psalter_Pahlavi_getter,
		"Punct":                              lua_Punct_getter,
		"Quotation_Mark":                     lua_Quotation_Mark_getter,
		"Radical":                            lua_Radical_getter,
		"Regional_Indicator":                 lua_Regional_Indicator_getter,
		"Rejang":                             lua_Rejang_getter,
		"Runic":                              lua_Runic_getter,
		"S":                                  lua_S_getter,
		"STerm":                              lua_STerm_getter,
		"Samaritan":                          lua_Samaritan_getter,
		"Saurashtra":                         lua_Saurashtra_getter,
		"Sc":                                 lua_Sc_getter,
		"Scripts":                            lua_Scripts_getter,
		"Sentence_Terminal":                  lua_Sentence_Terminal_getter,
		"Sharada":                            lua_Sharada_getter,
		"Shavian":                            lua_Shavian_getter,
		"Siddham":                            lua_Siddham_getter,
		"SignWriting":                        lua_SignWriting_getter,
		"Sinhala":                            lua_Sinhala_getter,
		"Sk":                                 lua_Sk_getter,
		"Sm":                                 lua_Sm_getter,
		"So":                                 lua_So_getter,
		"Soft_Dotted":                        lua_Soft_Dotted_getter,
		"Sogdian":                            lua_Sogdian_getter,
		"Sora_Sompeng":                       lua_Sora_Sompeng_getter,
		"Soyombo":                            lua_Soyombo_getter,
		"Space":                              lua_Space_getter,
		"Sundanese":                          lua_Sundanese_getter,
		"Syloti_Nagri":                       lua_Syloti_Nagri_getter,
		"Symbol":                             lua_Symbol_getter,
		"Syriac":                             lua_Syriac_getter,
		"Tagalog":                            lua_Tagalog_getter,
		"Tagbanwa":                           lua_Tagbanwa_getter,
		"Tai_Le":                             lua_Tai_Le_getter,
		"Tai_Tham":                           lua_Tai_Tham_getter,
		"Tai_Viet":                           lua_Tai_Viet_getter,
		"Takri":                              lua_Takri_getter,
		"Tamil":                              lua_Tamil_getter,
		"Tangsa":                             lua_Tangsa_getter,
		"Tangut":                             lua_Tangut_getter,
		"Telugu":                             lua_Telugu_getter,
		"Terminal_Punctuation":               lua_Terminal_Punctuation_getter,
		"Thaana":                             lua_Thaana_getter,
		"Thai":                               lua_Thai_getter,
		"Tibetan":                            lua_Tibetan_getter,
		"Tifinagh":                           lua_Tifinagh_getter,
		"Tirhuta":                            lua_Tirhuta_getter,
		"Title":                              lua_Title_getter,
		"Toto":                               lua_Toto_getter,
		"TurkishCase":                        lua_TurkishCase_getter,
		"Ugaritic":                           lua_Ugaritic_getter,
		"Unified_Ideograph":                  lua_Unified_Ideograph_getter,
		"Upper":                              lua_Upper_getter,
		"Vai":                                lua_Vai_getter,
		"Variation_Selector":                 lua_Variation_Selector_getter,
		"Vithkuqi":                           lua_Vithkuqi_getter,
		"Wancho":                             lua_Wancho_getter,
		"Warang_Citi":                        lua_Warang_Citi_getter,
		"White_Space":                        lua_White_Space_getter,
		"Yezidi":                             lua_Yezidi_getter,
		"Yi":                                 lua_Yi_getter,
		"Z":                                  lua_Z_getter,
		"Zanabazar_Square":                   lua_Zanabazar_Square_getter,
		"Zl":                                 lua_Zl_getter,
		"Zp":                                 lua_Zp_getter,
		"Zs":                                 lua_Zs_getter,
		"LowerCase":                          lua_LowerCase_getter,
		"MaxASCII":                           lua_MaxASCII_getter,
		"MaxCase":                            lua_MaxCase_getter,
		"MaxLatin1":                          lua_MaxLatin1_getter,
		"MaxRune":                            lua_MaxRune_getter,
		"ReplacementChar":                    lua_ReplacementChar_getter,
		"TitleCase":                          lua_TitleCase_getter,
		"UpperCase":                          lua_UpperCase_getter,
		"UpperLower":                         lua_UpperLower_getter,
		"Version":                            lua_Version_getter,
	}
	// __index 元方法: 读取变量和常量
	L.SetField(mt, "__index", L.NewFunction(converter.CreatePackageMetatableIndex(getter)))

	setter := map[string]func(L *lua.LState, idx int) int{
		"ASCII_Hex_Digit":                    lua_ASCII_Hex_Digit_setter,
		"Adlam":                              lua_Adlam_setter,
		"Ahom":                               lua_Ahom_setter,
		"Anatolian_Hieroglyphs":              lua_Anatolian_Hieroglyphs_setter,
		"Arabic":                             lua_Arabic_setter,
		"Armenian":                           lua_Armenian_setter,
		"Avestan":                            lua_Avestan_setter,
		"AzeriCase":                          lua_AzeriCase_setter,
		"Balinese":                           lua_Balinese_setter,
		"Bamum":                              lua_Bamum_setter,
		"Bassa_Vah":                          lua_Bassa_Vah_setter,
		"Batak":                              lua_Batak_setter,
		"Bengali":                            lua_Bengali_setter,
		"Bhaiksuki":                          lua_Bhaiksuki_setter,
		"Bidi_Control":                       lua_Bidi_Control_setter,
		"Bopomofo":                           lua_Bopomofo_setter,
		"Brahmi":                             lua_Brahmi_setter,
		"Braille":                            lua_Braille_setter,
		"Buginese":                           lua_Buginese_setter,
		"Buhid":                              lua_Buhid_setter,
		"C":                                  lua_C_setter,
		"Canadian_Aboriginal":                lua_Canadian_Aboriginal_setter,
		"Carian":                             lua_Carian_setter,
		"CaseRanges":                         lua_CaseRanges_setter,
		"Categories":                         lua_Categories_setter,
		"Caucasian_Albanian":                 lua_Caucasian_Albanian_setter,
		"Cc":                                 lua_Cc_setter,
		"Cf":                                 lua_Cf_setter,
		"Chakma":                             lua_Chakma_setter,
		"Cham":                               lua_Cham_setter,
		"Cherokee":                           lua_Cherokee_setter,
		"Chorasmian":                         lua_Chorasmian_setter,
		"Co":                                 lua_Co_setter,
		"Common":                             lua_Common_setter,
		"Coptic":                             lua_Coptic_setter,
		"Cs":                                 lua_Cs_setter,
		"Cuneiform":                          lua_Cuneiform_setter,
		"Cypriot":                            lua_Cypriot_setter,
		"Cypro_Minoan":                       lua_Cypro_Minoan_setter,
		"Cyrillic":                           lua_Cyrillic_setter,
		"Dash":                               lua_Dash_setter,
		"Deprecated":                         lua_Deprecated_setter,
		"Deseret":                            lua_Deseret_setter,
		"Devanagari":                         lua_Devanagari_setter,
		"Diacritic":                          lua_Diacritic_setter,
		"Digit":                              lua_Digit_setter,
		"Dives_Akuru":                        lua_Dives_Akuru_setter,
		"Dogra":                              lua_Dogra_setter,
		"Duployan":                           lua_Duployan_setter,
		"Egyptian_Hieroglyphs":               lua_Egyptian_Hieroglyphs_setter,
		"Elbasan":                            lua_Elbasan_setter,
		"Elymaic":                            lua_Elymaic_setter,
		"Ethiopic":                           lua_Ethiopic_setter,
		"Extender":                           lua_Extender_setter,
		"FoldCategory":                       lua_FoldCategory_setter,
		"FoldScript":                         lua_FoldScript_setter,
		"Georgian":                           lua_Georgian_setter,
		"Glagolitic":                         lua_Glagolitic_setter,
		"Gothic":                             lua_Gothic_setter,
		"Grantha":                            lua_Grantha_setter,
		"GraphicRanges":                      lua_GraphicRanges_setter,
		"Greek":                              lua_Greek_setter,
		"Gujarati":                           lua_Gujarati_setter,
		"Gunjala_Gondi":                      lua_Gunjala_Gondi_setter,
		"Gurmukhi":                           lua_Gurmukhi_setter,
		"Han":                                lua_Han_setter,
		"Hangul":                             lua_Hangul_setter,
		"Hanifi_Rohingya":                    lua_Hanifi_Rohingya_setter,
		"Hanunoo":                            lua_Hanunoo_setter,
		"Hatran":                             lua_Hatran_setter,
		"Hebrew":                             lua_Hebrew_setter,
		"Hex_Digit":                          lua_Hex_Digit_setter,
		"Hiragana":                           lua_Hiragana_setter,
		"Hyphen":                             lua_Hyphen_setter,
		"IDS_Binary_Operator":                lua_IDS_Binary_Operator_setter,
		"IDS_Trinary_Operator":               lua_IDS_Trinary_Operator_setter,
		"Ideographic":                        lua_Ideographic_setter,
		"Imperial_Aramaic":                   lua_Imperial_Aramaic_setter,
		"Inherited":                          lua_Inherited_setter,
		"Inscriptional_Pahlavi":              lua_Inscriptional_Pahlavi_setter,
		"Inscriptional_Parthian":             lua_Inscriptional_Parthian_setter,
		"Javanese":                           lua_Javanese_setter,
		"Join_Control":                       lua_Join_Control_setter,
		"Kaithi":                             lua_Kaithi_setter,
		"Kannada":                            lua_Kannada_setter,
		"Katakana":                           lua_Katakana_setter,
		"Kawi":                               lua_Kawi_setter,
		"Kayah_Li":                           lua_Kayah_Li_setter,
		"Kharoshthi":                         lua_Kharoshthi_setter,
		"Khitan_Small_Script":                lua_Khitan_Small_Script_setter,
		"Khmer":                              lua_Khmer_setter,
		"Khojki":                             lua_Khojki_setter,
		"Khudawadi":                          lua_Khudawadi_setter,
		"L":                                  lua_L_setter,
		"Lao":                                lua_Lao_setter,
		"Latin":                              lua_Latin_setter,
		"Lepcha":                             lua_Lepcha_setter,
		"Letter":                             lua_Letter_setter,
		"Limbu":                              lua_Limbu_setter,
		"Linear_A":                           lua_Linear_A_setter,
		"Linear_B":                           lua_Linear_B_setter,
		"Lisu":                               lua_Lisu_setter,
		"Ll":                                 lua_Ll_setter,
		"Lm":                                 lua_Lm_setter,
		"Lo":                                 lua_Lo_setter,
		"Logical_Order_Exception":            lua_Logical_Order_Exception_setter,
		"Lower":                              lua_Lower_setter,
		"Lt":                                 lua_Lt_setter,
		"Lu":                                 lua_Lu_setter,
		"Lycian":                             lua_Lycian_setter,
		"Lydian":                             lua_Lydian_setter,
		"M":                                  lua_M_setter,
		"Mahajani":                           lua_Mahajani_setter,
		"Makasar":                            lua_Makasar_setter,
		"Malayalam":                          lua_Malayalam_setter,
		"Mandaic":                            lua_Mandaic_setter,
		"Manichaean":                         lua_Manichaean_setter,
		"Marchen":                            lua_Marchen_setter,
		"Mark":                               lua_Mark_setter,
		"Masaram_Gondi":                      lua_Masaram_Gondi_setter,
		"Mc":                                 lua_Mc_setter,
		"Me":                                 lua_Me_setter,
		"Medefaidrin":                        lua_Medefaidrin_setter,
		"Meetei_Mayek":                       lua_Meetei_Mayek_setter,
		"Mende_Kikakui":                      lua_Mende_Kikakui_setter,
		"Meroitic_Cursive":                   lua_Meroitic_Cursive_setter,
		"Meroitic_Hieroglyphs":               lua_Meroitic_Hieroglyphs_setter,
		"Miao":                               lua_Miao_setter,
		"Mn":                                 lua_Mn_setter,
		"Modi":                               lua_Modi_setter,
		"Mongolian":                          lua_Mongolian_setter,
		"Mro":                                lua_Mro_setter,
		"Multani":                            lua_Multani_setter,
		"Myanmar":                            lua_Myanmar_setter,
		"N":                                  lua_N_setter,
		"Nabataean":                          lua_Nabataean_setter,
		"Nag_Mundari":                        lua_Nag_Mundari_setter,
		"Nandinagari":                        lua_Nandinagari_setter,
		"Nd":                                 lua_Nd_setter,
		"New_Tai_Lue":                        lua_New_Tai_Lue_setter,
		"Newa":                               lua_Newa_setter,
		"Nko":                                lua_Nko_setter,
		"Nl":                                 lua_Nl_setter,
		"No":                                 lua_No_setter,
		"Noncharacter_Code_Point":            lua_Noncharacter_Code_Point_setter,
		"Number":                             lua_Number_setter,
		"Nushu":                              lua_Nushu_setter,
		"Nyiakeng_Puachue_Hmong":             lua_Nyiakeng_Puachue_Hmong_setter,
		"Ogham":                              lua_Ogham_setter,
		"Ol_Chiki":                           lua_Ol_Chiki_setter,
		"Old_Hungarian":                      lua_Old_Hungarian_setter,
		"Old_Italic":                         lua_Old_Italic_setter,
		"Old_North_Arabian":                  lua_Old_North_Arabian_setter,
		"Old_Permic":                         lua_Old_Permic_setter,
		"Old_Persian":                        lua_Old_Persian_setter,
		"Old_Sogdian":                        lua_Old_Sogdian_setter,
		"Old_South_Arabian":                  lua_Old_South_Arabian_setter,
		"Old_Turkic":                         lua_Old_Turkic_setter,
		"Old_Uyghur":                         lua_Old_Uyghur_setter,
		"Oriya":                              lua_Oriya_setter,
		"Osage":                              lua_Osage_setter,
		"Osmanya":                            lua_Osmanya_setter,
		"Other":                              lua_Other_setter,
		"Other_Alphabetic":                   lua_Other_Alphabetic_setter,
		"Other_Default_Ignorable_Code_Point": lua_Other_Default_Ignorable_Code_Point_setter,
		"Other_Grapheme_Extend":              lua_Other_Grapheme_Extend_setter,
		"Other_ID_Continue":                  lua_Other_ID_Continue_setter,
		"Other_ID_Start":                     lua_Other_ID_Start_setter,
		"Other_Lowercase":                    lua_Other_Lowercase_setter,
		"Other_Math":                         lua_Other_Math_setter,
		"Other_Uppercase":                    lua_Other_Uppercase_setter,
		"P":                                  lua_P_setter,
		"Pahawh_Hmong":                       lua_Pahawh_Hmong_setter,
		"Palmyrene":                          lua_Palmyrene_setter,
		"Pattern_Syntax":                     lua_Pattern_Syntax_setter,
		"Pattern_White_Space":                lua_Pattern_White_Space_setter,
		"Pau_Cin_Hau":                        lua_Pau_Cin_Hau_setter,
		"Pc":                                 lua_Pc_setter,
		"Pd":                                 lua_Pd_setter,
		"Pe":                                 lua_Pe_setter,
		"Pf":                                 lua_Pf_setter,
		"Phags_Pa":                           lua_Phags_Pa_setter,
		"Phoenician":                         lua_Phoenician_setter,
		"Pi":                                 lua_Pi_setter,
		"Po":                                 lua_Po_setter,
		"Prepended_Concatenation_Mark":       lua_Prepended_Concatenation_Mark_setter,
		"PrintRanges":                        lua_PrintRanges_setter,
		"Properties":                         lua_Properties_setter,
		"Ps":                                 lua_Ps_setter,
		"Psalter_Pahlavi":                    lua_Psalter_Pahlavi_setter,
		"Punct":                              lua_Punct_setter,
		"Quotation_Mark":                     lua_Quotation_Mark_setter,
		"Radical":                            lua_Radical_setter,
		"Regional_Indicator":                 lua_Regional_Indicator_setter,
		"Rejang":                             lua_Rejang_setter,
		"Runic":                              lua_Runic_setter,
		"S":                                  lua_S_setter,
		"STerm":                              lua_STerm_setter,
		"Samaritan":                          lua_Samaritan_setter,
		"Saurashtra":                         lua_Saurashtra_setter,
		"Sc":                                 lua_Sc_setter,
		"Scripts":                            lua_Scripts_setter,
		"Sentence_Terminal":                  lua_Sentence_Terminal_setter,
		"Sharada":                            lua_Sharada_setter,
		"Shavian":                            lua_Shavian_setter,
		"Siddham":                            lua_Siddham_setter,
		"SignWriting":                        lua_SignWriting_setter,
		"Sinhala":                            lua_Sinhala_setter,
		"Sk":                                 lua_Sk_setter,
		"Sm":                                 lua_Sm_setter,
		"So":                                 lua_So_setter,
		"Soft_Dotted":                        lua_Soft_Dotted_setter,
		"Sogdian":                            lua_Sogdian_setter,
		"Sora_Sompeng":                       lua_Sora_Sompeng_setter,
		"Soyombo":                            lua_Soyombo_setter,
		"Space":                              lua_Space_setter,
		"Sundanese":                          lua_Sundanese_setter,
		"Syloti_Nagri":                       lua_Syloti_Nagri_setter,
		"Symbol":                             lua_Symbol_setter,
		"Syriac":                             lua_Syriac_setter,
		"Tagalog":                            lua_Tagalog_setter,
		"Tagbanwa":                           lua_Tagbanwa_setter,
		"Tai_Le":                             lua_Tai_Le_setter,
		"Tai_Tham":                           lua_Tai_Tham_setter,
		"Tai_Viet":                           lua_Tai_Viet_setter,
		"Takri":                              lua_Takri_setter,
		"Tamil":                              lua_Tamil_setter,
		"Tangsa":                             lua_Tangsa_setter,
		"Tangut":                             lua_Tangut_setter,
		"Telugu":                             lua_Telugu_setter,
		"Terminal_Punctuation":               lua_Terminal_Punctuation_setter,
		"Thaana":                             lua_Thaana_setter,
		"Thai":                               lua_Thai_setter,
		"Tibetan":                            lua_Tibetan_setter,
		"Tifinagh":                           lua_Tifinagh_setter,
		"Tirhuta":                            lua_Tirhuta_setter,
		"Title":                              lua_Title_setter,
		"Toto":                               lua_Toto_setter,
		"TurkishCase":                        lua_TurkishCase_setter,
		"Ugaritic":                           lua_Ugaritic_setter,
		"Unified_Ideograph":                  lua_Unified_Ideograph_setter,
		"Upper":                              lua_Upper_setter,
		"Vai":                                lua_Vai_setter,
		"Variation_Selector":                 lua_Variation_Selector_setter,
		"Vithkuqi":                           lua_Vithkuqi_setter,
		"Wancho":                             lua_Wancho_setter,
		"Warang_Citi":                        lua_Warang_Citi_setter,
		"White_Space":                        lua_White_Space_setter,
		"Yezidi":                             lua_Yezidi_setter,
		"Yi":                                 lua_Yi_setter,
		"Z":                                  lua_Z_setter,
		"Zanabazar_Square":                   lua_Zanabazar_Square_setter,
		"Zl":                                 lua_Zl_setter,
		"Zp":                                 lua_Zp_setter,
		"Zs":                                 lua_Zs_setter,
	}
	// __newindex 元方法: 写入变量
	L.SetField(mt, "__newindex", L.NewFunction(converter.CreatePackageMetatableNewIndex(setter)))
	L.SetMetatable(tb, mt)

	// 注册包级函数
	tb.RawSetString("In", L.NewFunction(lua_In))
	tb.RawSetString("Is", L.NewFunction(lua_Is))
	tb.RawSetString("IsControl", L.NewFunction(lua_IsControl))
	tb.RawSetString("IsDigit", L.NewFunction(lua_IsDigit))
	tb.RawSetString("IsGraphic", L.NewFunction(lua_IsGraphic))
	tb.RawSetString("IsLetter", L.NewFunction(lua_IsLetter))
	tb.RawSetString("IsLower", L.NewFunction(lua_IsLower))
	tb.RawSetString("IsMark", L.NewFunction(lua_IsMark))
	tb.RawSetString("IsNumber", L.NewFunction(lua_IsNumber))
	tb.RawSetString("IsOneOf", L.NewFunction(lua_IsOneOf))
	tb.RawSetString("IsPrint", L.NewFunction(lua_IsPrint))
	tb.RawSetString("IsPunct", L.NewFunction(lua_IsPunct))
	tb.RawSetString("IsSpace", L.NewFunction(lua_IsSpace))
	tb.RawSetString("IsSymbol", L.NewFunction(lua_IsSymbol))
	tb.RawSetString("IsTitle", L.NewFunction(lua_IsTitle))
	tb.RawSetString("IsUpper", L.NewFunction(lua_IsUpper))
	tb.RawSetString("SimpleFold", L.NewFunction(lua_SimpleFold))
	tb.RawSetString("To", L.NewFunction(lua_To))
	tb.RawSetString("ToLower", L.NewFunction(lua_ToLower))
	tb.RawSetString("ToTitle", L.NewFunction(lua_ToTitle))
	tb.RawSetString("ToUpper", L.NewFunction(lua_ToUpper))

	// 注册所有类型
	registerCaseRange(L, tb)
	registerRange16(L, tb)
	registerRange32(L, tb)
	registerRangeTable(L, tb)
	registerSpecialCase(L, tb)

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
//	local mypkg = require("unicode")
func Preload(L *lua.LState) {
	L.PreloadModule(LuaPackageName, loader)
}
